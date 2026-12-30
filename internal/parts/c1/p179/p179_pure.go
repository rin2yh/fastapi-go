//go:build !arm64 && !amd64

package p179

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p178"
	"unsafe"
)

func Fn308(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn303(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn300(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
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
	m.Env.PyErr_SetString(m, l, j+16442)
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
func Fn328(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn334(m *base.Module, l0 int32) int32 {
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
func Fn354(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn387(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+62937)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn388(m, l0, l0)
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
func Fn391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn394(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn431(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn429(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn430(m, l0, l1)
	a = m.M
	return i
}
func Fn517(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn518(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn519(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn520(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn535(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn564(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+62937)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn565(m, l0, l0)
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
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn646(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn639(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn636(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn647(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn648(m, l0, h, d, e)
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
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+62937)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn682(m, l0, l0)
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
func Fn685(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn807(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn798(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn795(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn809(m, l0, h, d, e)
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
func Fn833(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+62937)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn902(m, l0, l0)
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
func Fn905(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1015(m *base.Module, l0 int32) int32 {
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
func Fn1209(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+62937)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1210(m, l0, l0)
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
func Fn1213(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn1240(m, l0, l1)
	a = m.M
	g = i
	goto a
b:
	d = c
	goto c
}
func Fn1261(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn1272(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn1273(m, l0, l1)
	a = m.M
	return i
}
func Fn1355(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn1348(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn1345(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn1356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn1357(m, l0, h, d, e)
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
func Fn1386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1470(m *base.Module, l0 int32) int32 {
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
func Fn1488(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1548(m *base.Module, l0 int32) int32 {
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
func Fn1566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1623(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1624(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1625(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1626(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1627(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1633(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1634(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1635(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1636(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1666(m *base.Module, l0 int32) int32 {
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
func Fn1683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1739(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1740(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1742(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1752(m *base.Module, l0 int32) int32 {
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
func Fn1754(m *base.Module, l0 int32) int32 {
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
func Fn1755(m *base.Module, l0 int32) int32 {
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
func Fn1791(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn1930(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn1927(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn1939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn1940(m, l0, h, d, e)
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
func Fn1954(m *base.Module, l0 int32) int32 {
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
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2004(m *base.Module, l0 int32) int32 {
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
func Fn2093(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2086(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2083(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2094(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2095(m, l0, h, d, e)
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
func Fn2136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2165(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2209(m *base.Module, l0 int32) int32 {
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
func Fn2287(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2280(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2277(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2288(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2289(m, l0, h, d, e)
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
func Fn2331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2372(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2373(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2476(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2466(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2463(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2477(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2478(m, l0, h, d, e)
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
func Fn2489(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2565(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 739084
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = d
	f = Fn2585(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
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
func Fn2566(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 739296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[4]))) = d
	f = Fn2585(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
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
func Fn2567(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 739508
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[5]))) = d
	f = Fn2585(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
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
func Fn2568(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 739720
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = d
	f = Fn2585(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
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
func Fn2569(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 739932
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = d
	f = Fn2585(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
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
func Fn2612(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2603(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2600(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2613(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2614(m, l0, h, d, e)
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
func Fn2628(m *base.Module, l0 int32) int32 {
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
func Fn2667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2715(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2844(m *base.Module, l0 int32) int32 {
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
func Fn2861(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2902(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 743316
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = d
	f = Fn2918(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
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
func Fn2903(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 743528
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = d
	f = Fn2918(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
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
func Fn2943(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2936(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2933(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2945(m, l0, h, d, e)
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
func Fn2958(m *base.Module, l0 int32) int32 {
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
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2982(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3041(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 745352
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = d
	f = Fn3053(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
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
func Fn3042(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 745564
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = d
	f = Fn3053(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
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
func Fn3043(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 745776
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = d
	f = Fn3053(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12])))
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
func Fn3078(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3071(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3068(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3080(m, l0, h, d, e)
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
func Fn3099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3165(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3206(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 748228
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = d
	f = Fn3221(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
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
func Fn3207(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 748440
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = d
	f = Fn3221(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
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
func Fn3208(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 748652
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = d
	f = Fn3221(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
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
func Fn3209(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 748864
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = d
	f = Fn3221(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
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
func Fn3243(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3237(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3244(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3245(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3246(m, l0, h, d, e)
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
func Fn3273(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3237(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3244(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3274(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3246(m, f, i, d, e)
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
func Fn3277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3311(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3372(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 750736
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = d
	f = Fn3386(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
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
func Fn3373(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 750948
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = d
	f = Fn3386(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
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
func Fn3374(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 751160
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = d
	f = Fn3386(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19])))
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
func Fn3375(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 751372
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = d
	f = Fn3386(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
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
func Fn3376(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 751584
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = d
	f = Fn3386(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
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
func Fn3413(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3406(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3403(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3414(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3415(m, l0, h, d, e)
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
func Fn3426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3465(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3522(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 753560
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = d
	f = Fn3541(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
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
func Fn3523(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 753772
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = d
	f = Fn3541(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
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
func Fn3524(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 753984
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = d
	f = Fn3541(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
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
func Fn3525(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 754196
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = d
	f = Fn3541(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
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
func Fn3568(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3561(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3558(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3570(m, l0, h, d, e)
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
func Fn3583(m *base.Module, l0 int32) int32 {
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
func Fn3591(m *base.Module, l0 int32) int32 {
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
func Fn3596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3601(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3761(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 757360
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = d
	f = Fn3799(m, d)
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
func Fn3762(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 757572
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = d
	f = Fn3799(m, d)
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
func Fn3763(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 757784
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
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
func Fn3764(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 757996
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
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
func Fn3765(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 758208
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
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
func Fn3766(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 758420
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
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
func Fn3767(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 758632
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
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
func Fn3768(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 758844
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33])))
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
func Fn3769(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 759056
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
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
func Fn3770(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 759268
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35])))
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
func Fn3771(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 759480
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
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
func Fn3772(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 759692
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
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
func Fn3773(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 759904
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = d
	f = Fn3799(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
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
func Fn3819(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3813(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3820(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3822(m, l0, h, d, e)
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
func Fn3848(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3813(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3820(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3822(m, f, i, d, e)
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
func Fn3860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3867(m *base.Module, l0 int32) int32 {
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
func Fn3909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3916(m *base.Module, l0 int32) int32 {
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
func Fn3939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4057(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4052(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4058(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4060(m, l0, h, d, e)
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
func Fn4084(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4052(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4058(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn4060(m, f, i, d, e)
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
func Fn4105(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4140(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 764956
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = d
	f = Fn4153(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39])))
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
func Fn4141(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 765168
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = d
	f = Fn4153(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[40])))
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
func Fn4142(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 765380
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = d
	f = Fn4153(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41])))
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
func Fn4176(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4177(m, l0, h, d, e, 0, 1)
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
func Fn4208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn4177(m, f, i, d, e, 0, 1)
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
func Fn4216(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if d != 0 {
		goto a
	}
	e = Fn4211(m, l0)
	a = m.M
	if e != 0 {
		return 0
	}
a:
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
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
func Fn4261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4288(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4310(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 767200
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[43]))) = d
	f = Fn4328(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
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
func Fn4311(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 767412
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = d
	f = Fn4328(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[44])))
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
func Fn4312(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 767624
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = d
	f = Fn4328(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45])))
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
func Fn4313(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 767836
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = d
	f = Fn4328(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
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
func Fn4347(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4342(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4348(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4349(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4350(m, l0, h, d, e)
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
func Fn4375(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4342(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4348(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4376(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn4350(m, f, i, d, e)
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
func Fn4413(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4456(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4457(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4467(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 769652
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = d
	f = Fn4481(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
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
func Fn4468(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 769864
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = d
	f = Fn4481(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48])))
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
func Fn4508(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4501(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4498(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4510(m, l0, h, d, e)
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
func Fn4523(m *base.Module, l0 int32) int32 {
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
func Fn4530(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4588(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4665(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4666(m, l0, h, d, e, 0, 1)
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
func Fn4699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn4666(m, f, i, d, e, 0, 1)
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
func Fn4707(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if d != 0 {
		goto a
	}
	e = Fn4702(m, l0)
	a = m.M
	if e != 0 {
		return 0
	}
a:
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[49])))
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
func Fn4724(m *base.Module, l0 int32) int32 {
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
func Fn4731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4762(m *base.Module, l0 int32) int32 {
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
func Fn4778(m *base.Module, l0 int32) int32 {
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
func Fn4788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4794(m *base.Module, l0 int32) int32 {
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
func Fn4799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4824(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4932(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4968(m *base.Module, l0 int32) int32 {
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
		j = Fn4660(m, l0, i, b+12, d)
		a = m.M
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(d)
		k = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = k
	} else {
		Fn4657(m, l0)
		a = m.M
		e = c
	}
	m.G0 = b + 16
	return e
}
func Fn4981(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5134(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5145(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 782448
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = d
	f = Fn5154(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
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
func Fn5146(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 782660
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = d
	f = Fn5154(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[51])))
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
func Fn5147(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 782872
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = d
	f = Fn5154(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[52])))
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
func Fn5172(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5167(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5173(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5174(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5175(m, l0, h, d, e)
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
func Fn5201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5167(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5173(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5202(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn5175(m, f, i, d, e)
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
func Fn5205(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5389(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5384(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5390(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5391(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5392(m, l0, h, d, e)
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
func Fn5418(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5384(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5390(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn5392(m, f, i, d, e)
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
func Fn5439(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5524(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5614(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5608(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5605(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5615(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5616(m, l0, h, d, e)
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
func Fn5644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5684(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 790388
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = d
	f = Fn5699(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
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
func Fn5685(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 790600
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = d
	f = Fn5699(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[54])))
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
func Fn5686(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 790812
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = d
	f = Fn5699(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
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
func Fn5687(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 791024
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = d
	f = Fn5699(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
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
func Fn5724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5717(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5714(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5725(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5726(m, l0, h, d, e)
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
func Fn5740(m *base.Module, l0 int32) int32 {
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
func Fn5753(m *base.Module, l0 int32) int32 {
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
func Fn5775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5803(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn5804(m, l0)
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
	j = Fn5695(m, e, b+12, -2147483647)
	a = m.M
	f = j
b:
	m.G0 = b + 16
	return f
}
func Fn5844(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 792392
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = d
	f = Fn5860(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57])))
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
func Fn5845(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 792604
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = d
	f = Fn5860(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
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
func Fn5895(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5934(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 794408
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = d
	f = Fn5959(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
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
func Fn5935(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 794620
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = d
	f = Fn5959(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[60])))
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
func Fn5996(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6106(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6258(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn6259(m, l0, h, d, e, 0, 1)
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
func Fn6292(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn6259(m, f, i, d, e, 0, 1)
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
func Fn6300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, b, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if d != 0 {
		goto a
	}
	e = Fn6295(m, l0)
	a = m.M
	if e != 0 {
		return 0
	}
a:
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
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
func Fn6330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6342(m *base.Module, l0 int32) int32 {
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
func Fn6358(m *base.Module, l0 int32) int32 {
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
func Fn6384(m *base.Module, l0 int32) int32 {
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
func Fn6446(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6451(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6461(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6582(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6639(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6680(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6734(m *base.Module, l0 int32, l1 int32) int32 {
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
				h = Fn6740(m, g)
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
func Fn6847(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6848(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6849(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6850(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6970(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 817952
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = d
	f = Fn6985(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[62])))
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
func Fn6971(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 818164
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = d
	f = Fn6985(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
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
func Fn6972(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 818376
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = d
	f = Fn6985(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[64])))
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
func Fn7005(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7000(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7006(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7008(m, l0, h, d, e)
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
func Fn7032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7000(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7006(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7008(m, f, i, d, e)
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
func Fn7036(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7043(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7048(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7065(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7116(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 820336
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = d
	f = Fn7131(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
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
func Fn7117(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 820548
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = d
	f = Fn7131(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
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
func Fn7118(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 820760
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = d
	f = Fn7131(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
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
func Fn7119(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 820972
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = d
	f = Fn7131(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[68])))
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
func Fn7151(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7146(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7152(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7154(m, l0, h, d, e)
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
func Fn7178(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7146(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7152(m, d, e, 0)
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7154(m, f, i, d, e)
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
func Fn7216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7269(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 822916
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = d
	f = Fn7287(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69])))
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
func Fn7270(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 823128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = d
	f = Fn7287(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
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
func Fn7271(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 823340
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = d
	f = Fn7287(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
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
func Fn7272(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 823552
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = d
	f = Fn7287(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72])))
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
func Fn7306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7301(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7307(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7308(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7309(m, l0, h, d, e)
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
func Fn7333(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7301(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7307(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7334(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7309(m, f, i, d, e)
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
func Fn7338(m *base.Module, l0 int32) int32 {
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
func Fn7345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7372(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7445(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7451(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7453(m, l0, h, d, e)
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
func Fn7477(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7445(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7451(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7478(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7453(m, f, i, d, e)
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
func Fn7481(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7552(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7618(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7700(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7693(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7690(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7702(m, l0, h, d, e)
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
func Fn7732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7782(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 831148
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = d
	f = Fn7802(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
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
func Fn7783(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 831360
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = d
	f = Fn7802(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[74])))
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
func Fn7784(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 831572
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = d
	f = Fn7802(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[75])))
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
func Fn7785(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 831784
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = d
	f = Fn7802(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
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
func Fn7786(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 831996
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = d
	f = Fn7802(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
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
func Fn7787(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 832208
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = d
	f = Fn7802(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[78])))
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
func Fn7788(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 832420
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = d
	f = Fn7802(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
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
func Fn7824(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7818(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7825(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7827(m, l0, h, d, e)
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
func Fn7854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7818(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7825(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7855(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7827(m, f, i, d, e)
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
func Fn7859(m *base.Module, l0 int32) int32 {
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
func Fn7866(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7908(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7968(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7970(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8022(m *base.Module, l0 int32) int32 {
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
func Fn8040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8061(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
				h = Fn8066(m, g)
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
func Fn8102(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 836436
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[80])))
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
func Fn8103(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 836648
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[81])))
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
func Fn8104(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 836860
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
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
func Fn8105(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 837072
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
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
func Fn8106(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 837284
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84])))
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
func Fn8107(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 837496
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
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
func Fn8108(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 837708
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[86])))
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
func Fn8109(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 837920
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87])))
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
func Fn8110(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 838132
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[88])))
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
func Fn8111(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 838344
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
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
func Fn8112(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 838556
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[90])))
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
func Fn8113(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 838768
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[91])))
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
func Fn8114(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 838980
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = d
	f = Fn8128(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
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
func Fn8148(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8142(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8149(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8150(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8151(m, l0, h, d, e)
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
func Fn8177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8142(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8149(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8178(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, n, k+16442)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn8151(m, f, i, d, e)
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
func Fn8208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8239(m *base.Module, l0 int32) int32 {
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
func Fn8261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8315(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8403(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8396(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8393(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8404(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8405(m, l0, h, d, e)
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
func Fn8434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8492(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 843044
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = d
	f = Fn8517(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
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
func Fn8493(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 843256
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = d
	f = Fn8517(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94])))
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
func Fn8494(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 843468
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = d
	f = Fn8517(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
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
func Fn8495(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 843680
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = d
	f = Fn8517(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[96])))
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
func Fn8496(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 843892
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[97]))) = d
	f = Fn8517(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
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
func Fn8541(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8535(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8532(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8543(m, l0, h, d, e)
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
func Fn8556(m *base.Module, l0 int32) int32 {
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
func Fn8569(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8661(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8662(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, k, h, l, f, n, d, i, j int32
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
	return j
a:
	j = 0
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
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
	n = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = n
c:
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		j = 1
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
func Fn8664(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8666(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8667(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8668(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8669(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8721(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8722(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8723(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8724(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8731(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8732(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8755(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 846560
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[98])))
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
func Fn8756(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 846772
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99])))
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
func Fn8757(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 846984
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[100])))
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
func Fn8758(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 847196
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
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
func Fn8759(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 847408
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[102])))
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
func Fn8760(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 847620
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103])))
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
func Fn8761(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 847832
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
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
func Fn8762(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 848044
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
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
func Fn8763(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 848256
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[106])))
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
func Fn8764(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 848468
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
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
func Fn8765(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 848680
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108]))) = d
	f = Fn8792(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[108])))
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
func Fn8817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8812(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8809(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8818(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8819(m, l0, h, d, e)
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
func Fn8840(m *base.Module, l0 int32) int32 {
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
func Fn8852(m *base.Module, l0 int32) int32 {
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
func Fn8863(m *base.Module, l0 int32) int32 {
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
func Fn8881(m *base.Module, l0 int32) int32 {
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
func Fn8886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8915(m *base.Module, l0 int32) int32 {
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
func Fn8932(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8960(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8961(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8968(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8969(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9107(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 852296
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109])))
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
func Fn9108(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 852508
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[110]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[110])))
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
func Fn9109(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 852720
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[111]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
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
func Fn9110(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 852932
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[112])))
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
func Fn9111(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 853144
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113])))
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
func Fn9112(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 853356
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[114])))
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
func Fn9113(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 853568
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115])))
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
func Fn9114(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 853780
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[116])))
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
func Fn9115(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 853992
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[117])))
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
func Fn9116(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 854204
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118])))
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
func Fn9117(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 854416
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[119])))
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
func Fn9118(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 854628
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = d
	f = Fn9135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[120])))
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
func Fn9162(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn9153(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn9150(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn9164(m, l0, h, d, e)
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
func Fn9184(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9243(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9248(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9345(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G44
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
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
func Fn9416(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9501(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn9494(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn9491(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn9503(m, l0, h, d, e)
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
func Fn9507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9557(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G44
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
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
func Fn9571(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9572(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9573(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9574(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9587(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9588(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9589(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9590(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9603(m *base.Module, l0 int32, l1 int32) {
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
	l = m.Env.PyErr_Format(m, k, i+106368, b)
	a = m.M
	m.G0 = b + c
	return
}
func Fn9619(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 859956
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = d
	f = Fn9638(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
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
func Fn9620(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 860168
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = d
	f = Fn9638(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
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
func Fn9621(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 860380
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = d
	f = Fn9638(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[125])))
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
func Fn9667(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn9661(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn9658(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn9669(m, l0, h, d, e)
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
func Fn9692(m *base.Module, l0 int32) int32 {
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
func Fn9709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9885(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9927(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 865024
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = d
	f = Fn9956(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126])))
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
func Fn9928(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 865236
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = d
	f = Fn9956(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[127])))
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
func Fn9929(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 865448
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = d
	f = Fn9956(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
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
func Fn9930(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 865660
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = d
	f = Fn9956(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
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
func Fn9985(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn9980(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn9977(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9986(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn9987(m, l0, h, d, e)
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
func Fn10001(m *base.Module, l0 int32) int32 {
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
func Fn10018(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10035(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10072(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10110(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10111(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10112(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10113(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10124(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10125(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10126(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, k, h, l, f, n, d, i, j int32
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
	return j
a:
	j = 0
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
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
	n = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = n
c:
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		j = 1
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
func Fn10127(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10134(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10135(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10136(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10137(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10138(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10139(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10140(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10141(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10214(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 868260
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = d
	f = Fn10236(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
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
func Fn10215(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 868472
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = d
	f = Fn10236(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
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
func Fn10216(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 868684
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))) = d
	f = Fn10236(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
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
func Fn10259(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10255(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10252(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn10261(m, l0, h, d, e)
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
func Fn10282(m *base.Module, l0 int32) int32 {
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
func Fn10304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10357(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10358(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10627(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 874764
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = d
	f = Fn10666(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[133])))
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
func Fn10628(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 874976
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134]))) = d
	f = Fn10666(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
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
func Fn10629(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 875188
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135]))) = d
	f = Fn10666(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[135])))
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
func Fn10630(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 875400
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136]))) = d
	f = Fn10666(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[136])))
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
func Fn10631(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 875612
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137]))) = d
	f = Fn10666(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137])))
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
func Fn10692(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10684(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10681(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn10694(m, l0, h, d, e)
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
func Fn10708(m *base.Module, l0 int32) int32 {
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
func Fn10715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10726(m *base.Module, l0 int32) int32 {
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
func Fn10737(m *base.Module, l0 int32) int32 {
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
func Fn10748(m *base.Module, l0 int32) int32 {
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
func Fn10758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10764(m *base.Module, l0 int32) int32 {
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
func Fn10774(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10807(m *base.Module, l0 int32) int32 {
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
func Fn10817(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10891(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10892(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11042(m *base.Module, l0 int32) int32 {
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
func Fn11059(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11135(m *base.Module, l0 int32) int32 {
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
func Fn11152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11186(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 883188
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = d
	f = Fn11198(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[138])))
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
func Fn11187(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 883400
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = d
	f = Fn11198(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139])))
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
func Fn11208(m *base.Module, l0 int32) int32 {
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
func Fn11215(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11233(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11278(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 884520
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = d
	f = Fn11289(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[140])))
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
func Fn11279(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 884732
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[141]))) = d
	f = Fn11289(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141])))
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
func Fn11280(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 884944
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[142]))) = d
	f = Fn11289(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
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
func Fn11307(m *base.Module, l0 int32) int32 {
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
func Fn11313(m *base.Module, l0 int32) int32 {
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
func Fn11330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11367(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 886564
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = d
	f = Fn11380(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143])))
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
func Fn11368(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 886776
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = d
	f = Fn11380(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[144])))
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
func Fn11369(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 886988
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = d
	f = Fn11380(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[145])))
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
func Fn11370(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 887200
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = d
	f = Fn11380(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[146])))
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
func Fn11407(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11397(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11394(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn11409(m, l0, h, d, e)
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
func Fn11421(m *base.Module, l0 int32) int32 {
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
func Fn11438(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11455(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11541(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11654(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11655(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11657(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11658(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11684(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 893204
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = d
	f = Fn11721(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147])))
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
func Fn11685(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 893416
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = d
	f = Fn11721(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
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
func Fn11686(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 893628
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = d
	f = Fn11721(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[149])))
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
func Fn11687(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 893840
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = d
	f = Fn11721(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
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
func Fn11688(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 894052
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = d
	f = Fn11721(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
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
func Fn11747(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11739(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11736(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11748(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	m.Env.PyErr_SetString(m, l, j+16442)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn11749(m, l0, h, d, e)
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
func Fn11799(m *base.Module, l0 int32) int32 {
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
func Fn11804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11815(m *base.Module, l0 int32) int32 {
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
func Fn11820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11831(m *base.Module, l0 int32) int32 {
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
func Fn11837(m *base.Module, l0 int32) int32 {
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
func Fn11842(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11848(m *base.Module, l0 int32) int32 {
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
func Fn11853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11858(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11864(m *base.Module, l0 int32) int32 {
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
func Fn11886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11939(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11940(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11941(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11942(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11954(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11955(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11956(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11957(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11959(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11960(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, g, k, h, l, f, n, d, i, j int32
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
	return j
a:
	j = 0
	goto b
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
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
	n = m.Env.Memcmp(m, g, h, c)
	a = m.M
	d = n
c:
	if d != 0 {
		goto g
	}
	i = b - e
h:
	if i < 1 {
		j = 1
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
func Fn11962(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11973(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = Fn11976(m, l0)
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
	j = Fn11712(m, e, b+12, -2147483647)
	a = m.M
	f = j
b:
	m.G0 = b + 16
	return f
}
func Fn11975(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11981(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = Fn11982(m, l0, l1)
	a = m.M
	g = i
	goto a
b:
	d = c
	goto c
}
func Fn12009(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12010(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12119(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G44
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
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
func Fn12208(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12259(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 900088
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = d
	f = Fn12285(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[153])))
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
func Fn12260(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 900300
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = d
	f = Fn12285(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[154])))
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
func Fn12289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12299(m *base.Module, l0 int32) int32 {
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
func Fn12324(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
