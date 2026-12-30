//go:build !arm64 && !amd64

package p175

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p174"
	"unsafe"
)

func Fn260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn268(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn269(m, l0, l0)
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
func Fn271(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn269(m, l0, l0)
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
func Fn331(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn328(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn325(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn333(m, l0, h, d, e)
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
func Fn444(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn439(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn436(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn446(m, l0, h, d, e)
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
func Fn459(m *base.Module, l0 int32) int32 {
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
func Fn483(m *base.Module, l0 int32) int32 {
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
func Fn501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn502(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn513(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn514(m, l0, l0)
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
func Fn516(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn514(m, l0, l0)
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
func Fn538(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn536(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn537(m, l0, l1)
	a = m.M
	return i
}
func Fn564(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn565(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn567(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn580(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn581(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn582(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn583(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn585(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn586(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn588(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn602(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn714(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G31
	if b == 1 {
		c = h
		goto b
	}
	i = m.G31
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G30
	c = k
b:
	return c
}
func Fn716(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G31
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
	j = m.G31
	if b == 1 {
		c = j
		goto a
	}
	k = m.G31
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G30
	c = n
a:
	return c
}
func Fn966(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn958(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn955(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn967(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn968(m, l0, h, d, e)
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
func Fn982(m *base.Module, l0 int32) int32 {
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
func Fn1000(m *base.Module, l0 int32) int32 {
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
func Fn1026(m *base.Module, l0 int32) int32 {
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
func Fn1049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1050(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn1053(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1061(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1062(m, l0, l0)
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
func Fn1064(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1062(m, l0, l0)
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
func Fn1160(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1161(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1173(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1174(m, l0, l0)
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
func Fn1176(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1174(m, l0, l0)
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
func Fn1193(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G31
	if b == 1 {
		c = h
		goto b
	}
	i = m.G31
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G30
	c = k
b:
	return c
}
func Fn1195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G31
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
	j = m.G31
	if b == 1 {
		c = j
		goto a
	}
	k = m.G31
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G30
	c = n
a:
	return c
}
func Fn1218(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn1232(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn1233(m, l0, l1)
	a = m.M
	return i
}
func Fn1254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn1248(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn1245(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn1255(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn1256(m, l0, h, d, e)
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
func Fn1289(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1290(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn1293(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1301(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1302(m, l0, l0)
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
func Fn1304(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1302(m, l0, l0)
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
func Fn1401(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn1394(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn1391(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn1402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn1403(m, l0, h, d, e)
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
func Fn1418(m *base.Module, l0 int32) int32 {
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
func Fn1437(m *base.Module, l0 int32) int32 {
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
func Fn1443(m *base.Module, l0 int32) int32 {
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
func Fn1449(m *base.Module, l0 int32) int32 {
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
func Fn1455(m *base.Module, l0 int32) int32 {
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
func Fn1478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1479(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn1482(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1490(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1491(m, l0, l0)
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
func Fn1493(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1491(m, l0, l0)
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
func Fn1513(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1515(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn1528(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn1529(m, l0, l1)
	a = m.M
	return i
}
func Fn1542(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G31
	if b == 1 {
		c = h
		goto b
	}
	i = m.G31
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G30
	c = k
b:
	return c
}
func Fn1544(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G31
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
	j = m.G31
	if b == 1 {
		c = j
		goto a
	}
	k = m.G31
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G30
	c = n
a:
	return c
}
func Fn1550(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1718(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G5
	b = Fn1719(m, l0, a, 1)
	return b
}
func Fn1797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1798(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn1801(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1809(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1810(m, l0, l0)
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
func Fn1812(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1810(m, l0, l0)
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
func Fn1850(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn1845(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn1846(m, l0, l1)
	a = m.M
	return i
}
func Fn1877(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn1888(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn1889(m, l0, l1)
	a = m.M
	return i
}
func Fn1907(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn1902(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn1908(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn1909(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn1910(m, l0, h, d, e)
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
func Fn1920(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn1936(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn1902(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn1908(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn1937(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn1910(m, f, i, d, e)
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
func Fn1960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn1961(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn1964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1972(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1973(m, l0, l0)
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
func Fn1975(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn1973(m, l0, l0)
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
func Fn2052(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2047(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2053(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2054(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2055(m, l0, h, d, e)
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
func Fn2064(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[1])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn2081(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2047(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2053(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2082(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn2055(m, f, i, d, e)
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
func Fn2114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2115(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn2118(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2126(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2127(m, l0, l0)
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
func Fn2129(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2127(m, l0, l0)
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
func Fn2218(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn2210(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn2207(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn2220(m, l0, h, d, e)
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
func Fn2245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2246(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn2249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2257(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2258(m, l0, l0)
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
func Fn2260(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2258(m, l0, l0)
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
func Fn2373(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn2386(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn2387(m, l0, l1)
	a = m.M
	return i
}
func Fn2467(m *base.Module, l0 int32) int32 {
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
func Fn2585(m *base.Module, l0 int32) int32 {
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
func Fn2853(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn2854(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn2857(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2865(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2866(m, l0, l0)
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
func Fn2868(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn2866(m, l0, l0)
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
func Fn3111(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn3121(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn3122(m, l0, l1)
	a = m.M
	return i
}
func Fn3140(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3135(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3141(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3142(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3143(m, l0, h, d, e)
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
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn3170(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3135(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3141(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3143(m, f, i, d, e)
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
func Fn3194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3195(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn3198(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3206(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3207(m, l0, l0)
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
func Fn3209(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3207(m, l0, l0)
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
func Fn3276(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3271(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3277(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3278(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3279(m, l0, h, d, e)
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
func Fn3289(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn3306(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3271(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3277(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3307(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3279(m, f, i, d, e)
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
func Fn3323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3324(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3335(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3336(m, l0, l0)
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
func Fn3338(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3336(m, l0, l0)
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
func Fn3378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3379(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn3383(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3391(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3392(m, l0, l0)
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
func Fn3394(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3392(m, l0, l0)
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
func Fn3436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3437(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn3453(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn3454(m, l0, l1)
	a = m.M
	return i
}
func Fn3473(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3467(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3474(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3475(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3476(m, l0, h, d, e)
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
func Fn3486(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn3503(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3467(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3474(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3476(m, f, i, d, e)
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
func Fn3508(m *base.Module, l0 int32) int32 {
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
func Fn3618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3619(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn3622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3630(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3631(m, l0, l0)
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
func Fn3633(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3631(m, l0, l0)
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
func Fn3740(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn3749(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn3750(m, l0, l1)
	a = m.M
	return i
}
func Fn3766(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3767(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn3770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3778(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3779(m, l0, l0)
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
func Fn3781(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3779(m, l0, l0)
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
func Fn3816(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn3825(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn3826(m, l0, l1)
	a = m.M
	return i
}
func Fn3845(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3839(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3846(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn3848(m, l0, h, d, e)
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
func Fn3859(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn3875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn3839(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn3846(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn3876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn3848(m, f, i, d, e)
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
func Fn3916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn3917(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn3920(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3928(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3929(m, l0, l0)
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
func Fn3931(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn3929(m, l0, l0)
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
func Fn4031(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4025(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4032(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4034(m, l0, h, d, e)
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
func Fn4045(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn4061(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4025(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4032(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4062(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn4034(m, f, i, d, e)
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
func Fn4200(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4201(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn4204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4212(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4213(m, l0, l0)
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
func Fn4215(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4213(m, l0, l0)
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
func Fn4301(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4302(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4303(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4304(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4387(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn4399(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn4400(m, l0, l1)
	a = m.M
	return i
}
func Fn4418(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4413(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4419(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4421(m, l0, h, d, e)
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
func Fn4432(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn4449(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4413(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4419(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4450(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn4421(m, f, i, d, e)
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
func Fn4454(m *base.Module, l0 int32) int32 {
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
func Fn4494(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4495(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn4498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4506(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4507(m, l0, l0)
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
func Fn4509(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4507(m, l0, l0)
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
func Fn4539(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4540(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4542(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4624(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn4637(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn4638(m, l0, l1)
	a = m.M
	return i
}
func Fn4657(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4651(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4658(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn4660(m, l0, h, d, e)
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
func Fn4670(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn4686(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn4651(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn4658(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn4687(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn4660(m, f, i, d, e)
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
func Fn4691(m *base.Module, l0 int32) int32 {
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
func Fn4869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn4870(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn4873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4881(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4882(m, l0, l0)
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
func Fn4884(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn4882(m, l0, l0)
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
func Fn5024(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5019(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5025(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5027(m, l0, h, d, e)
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
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn5054(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5019(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5025(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn5027(m, f, i, d, e)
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
func Fn5070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5071(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn5074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5082(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5083(m, l0, l0)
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
func Fn5085(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5083(m, l0, l0)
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
func Fn5100(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G31
	if b == 1 {
		c = h
		goto b
	}
	i = m.G31
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G30
	c = k
b:
	return c
}
func Fn5102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G31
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
	j = m.G31
	if b == 1 {
		c = j
		goto a
	}
	k = m.G31
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G30
	c = n
a:
	return c
}
func Fn5144(m *base.Module, l0 int32) int32 {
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
func Fn5157(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5158(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn5161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5169(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5170(m, l0, l0)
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
func Fn5172(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5170(m, l0, l0)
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
func Fn5245(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn5256(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5257(m, l0, l1)
	a = m.M
	return i
}
func Fn5275(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5270(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5276(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5278(m, l0, h, d, e)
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
func Fn5288(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[10])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn5304(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5270(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5276(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5305(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn5278(m, f, i, d, e)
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
func Fn5309(m *base.Module, l0 int32) int32 {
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
func Fn5444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5445(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn5448(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5456(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5457(m, l0, l0)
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
func Fn5459(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5457(m, l0, l0)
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
func Fn5595(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5590(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5596(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5597(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5598(m, l0, h, d, e)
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
func Fn5607(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn5623(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5590(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5596(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5624(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn5598(m, f, i, d, e)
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
func Fn5652(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5653(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn5656(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5664(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5665(m, l0, l0)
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
func Fn5667(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5665(m, l0, l0)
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
func Fn5716(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn5729(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5730(m, l0, l1)
	a = m.M
	return i
}
func Fn5749(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5743(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5750(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5751(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn5752(m, l0, h, d, e)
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
func Fn5762(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn5778(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn5743(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn5750(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn5779(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn5752(m, f, i, d, e)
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
func Fn5783(m *base.Module, l0 int32) int32 {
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
func Fn5869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn5870(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn5873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5881(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5882(m, l0, l0)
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
func Fn5884(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn5882(m, l0, l0)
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
func Fn5977(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn5988(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn5989(m, l0, l1)
	a = m.M
	return i
}
func Fn6007(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn6002(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn6008(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn6009(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn6010(m, l0, h, d, e)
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
func Fn6020(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[13])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn6036(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn6002(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn6008(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn6037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn6010(m, f, i, d, e)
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
func Fn6105(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6106(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn6109(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6117(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6118(m, l0, l0)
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
func Fn6120(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6118(m, l0, l0)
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
func Fn6201(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn6196(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn6202(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn6203(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn6204(m, l0, h, d, e)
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
func Fn6213(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn6228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn6196(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn6202(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn6229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn6204(m, f, i, d, e)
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
func Fn6245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6246(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn6249(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6257(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6258(m, l0, l0)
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
func Fn6260(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6258(m, l0, l0)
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
func Fn6302(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn6315(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn6316(m, l0, l1)
	a = m.M
	return i
}
func Fn6330(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn6325(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn6331(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn6332(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn6333(m, l0, h, d, e)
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
func Fn6343(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn6344(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = m.G14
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
	E = m.G14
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
	F = m.G14
	b = base.B2i32(l2 == F)
	goto a
}
func Fn6359(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn6325(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn6331(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn6360(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn6333(m, f, i, d, e)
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
func Fn6398(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6399(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn6402(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6410(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6411(m, l0, l0)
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
func Fn6413(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6411(m, l0, l0)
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
func Fn6488(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6489(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn6492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6500(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6501(m, l0, l0)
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
func Fn6503(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6501(m, l0, l0)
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
func Fn6548(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn6561(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn6562(m, l0, l1)
	a = m.M
	return i
}
func Fn6577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn6571(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn6578(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn6579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn6580(m, l0, h, d, e)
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
func Fn6591(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn6608(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn6571(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn6578(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn6609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn6580(m, f, i, d, e)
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
func Fn6665(m *base.Module, l0 int32) int32 {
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
func Fn6688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6689(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn6692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6700(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6701(m, l0, l0)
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
func Fn6703(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6701(m, l0, l0)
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
func Fn6817(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn6824(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn6825(m, l0, l1)
	a = m.M
	return i
}
func Fn6844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn6838(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn6845(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn6846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn6847(m, l0, h, d, e)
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
func Fn6858(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn6875(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn6838(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn6845(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn6876(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn6847(m, f, i, d, e)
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
func Fn6880(m *base.Module, l0 int32) int32 {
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
func Fn6930(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn6931(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn6934(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6942(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6943(m, l0, l0)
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
func Fn6945(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn6943(m, l0, l0)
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
func Fn6994(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6995(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6997(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7061(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn7072(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn7073(m, l0, l1)
	a = m.M
	return i
}
func Fn7155(m *base.Module, l0 int32) int32 {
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
func Fn7296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7297(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn7300(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7308(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7309(m, l0, l0)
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
func Fn7311(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7309(m, l0, l0)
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
func Fn7355(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7360(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7397(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7398(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7400(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7442(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn7453(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn7454(m, l0, l1)
	a = m.M
	return i
}
func Fn7468(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7463(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7469(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7470(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7471(m, l0, h, d, e)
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
func Fn7481(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn7497(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7463(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7469(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7471(m, f, i, d, e)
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
func Fn7502(m *base.Module, l0 int32) int32 {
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
func Fn7529(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7530(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn7533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7541(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7542(m, l0, l0)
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
func Fn7544(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7542(m, l0, l0)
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
func Fn7634(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7629(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7635(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7637(m, l0, h, d, e)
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
func Fn7647(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn7663(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7629(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7635(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7664(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7637(m, f, i, d, e)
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
func Fn7712(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7713(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn7716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7724(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7725(m, l0, l0)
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
func Fn7727(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7725(m, l0, l0)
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
func Fn7792(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn7798(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn7799(m, l0, l1)
	a = m.M
	return i
}
func Fn7817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7812(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7818(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn7820(m, l0, h, d, e)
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
func Fn7830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[20])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn7846(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7812(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn7818(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn7847(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn7820(m, f, i, d, e)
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
func Fn7880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn7881(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn7884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7892(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7893(m, l0, l0)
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
func Fn7895(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn7893(m, l0, l0)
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
func Fn7978(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn7987(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn7988(m, l0, l1)
	a = m.M
	return i
}
func Fn8003(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7997(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8004(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8006(m, l0, h, d, e)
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
func Fn8016(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[21])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn8032(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn7997(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8004(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn8006(m, f, i, d, e)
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
func Fn8096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8097(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn8100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8108(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8109(m, l0, l0)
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
func Fn8111(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8109(m, l0, l0)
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
func Fn8191(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn8202(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn8203(m, l0, l1)
	a = m.M
	return i
}
func Fn8222(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8216(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8223(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8224(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8225(m, l0, h, d, e)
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
func Fn8236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[22])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn8252(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8216(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8223(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8253(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn8225(m, f, i, d, e)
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
func Fn8325(m *base.Module, l0 int32) int32 {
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
func Fn8343(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8344(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn8347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8355(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8356(m, l0, l0)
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
func Fn8358(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8356(m, l0, l0)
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
func Fn8438(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn8446(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn8447(m, l0, l1)
	a = m.M
	return i
}
func Fn8461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8456(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8462(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8464(m, l0, h, d, e)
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
func Fn8474(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[23])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn8490(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8456(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8462(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn8464(m, f, i, d, e)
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
func Fn8507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8508(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn8511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8519(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8520(m, l0, l0)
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
func Fn8522(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8520(m, l0, l0)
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
func Fn8617(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8611(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8618(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8619(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8620(m, l0, h, d, e)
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
func Fn8631(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[24])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn8647(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8611(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8618(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8648(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn8620(m, f, i, d, e)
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
func Fn8671(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8672(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn8675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8683(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8684(m, l0, l0)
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
func Fn8686(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8684(m, l0, l0)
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
func Fn8718(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8724(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8725(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8726(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8727(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8771(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8766(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8772(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8773(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8774(m, l0, h, d, e)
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
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[25])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn8799(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8766(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8772(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8800(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn8774(m, f, i, d, e)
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
func Fn8816(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8817(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn8820(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8828(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8829(m, l0, l0)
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
func Fn8831(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8829(m, l0, l0)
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
func Fn8900(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn8893(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn8890(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn8901(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn8902(m, l0, h, d, e)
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
func Fn8970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn8971(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn8974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8982(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8983(m, l0, l0)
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
func Fn8985(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn8983(m, l0, l0)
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
func Fn9010(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9053(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn9050(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn9051(m, l0, l1)
	a = m.M
	return i
}
func Fn9065(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G31
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G31
	if b == 1 {
		c = j
		goto a
	}
	k = m.G31
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G30
	c = n
a:
	return c
}
func Fn9115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9116(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn9120(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9128(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9129(m, l0, l0)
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
func Fn9131(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9129(m, l0, l0)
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
func Fn9232(m *base.Module, l0 int32, l1 int32) int32 {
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
		Fn9233(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn9235(m, l0, h, d, e)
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
func Fn9245(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[26])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn9247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = m.G14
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
	E = m.G14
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
	F = m.G14
	b = base.B2i32(l2 == F)
	goto a
}
func Fn9263(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn9226(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn9233(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn9235(m, f, i, d, e)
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
func Fn9268(m *base.Module, l0 int32) int32 {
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
func Fn9470(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9471(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn9474(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9482(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9483(m, l0, l0)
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
func Fn9485(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9483(m, l0, l0)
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
func Fn9498(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9597(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9629(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9630(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9631(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9632(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9647(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9648(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9649(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9650(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9657(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, d, i, j, e, f, k, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn9658(m, l0)
	a = m.M
	if i < d {
		g = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = j
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = Fn9203(m, e, b+12, -2147483647, f)
	a = m.M
	g = k
b:
	m.G0 = b + 16
	return g
}
func Fn9680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	var h float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = m.G36
		if b != c {
			e = m.G35
			if b != e {
				f = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				g = Fn9505(m, f)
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
func Fn9717(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9718(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9719(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9720(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9754(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9755(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn9758(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9766(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9767(m, l0, l0)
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
func Fn9769(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9767(m, l0, l0)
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
func Fn9844(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn9839(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn9845(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn9847(m, l0, h, d, e)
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
func Fn9858(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[27])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn9860(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = m.G14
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
	E = m.G14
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
	F = m.G14
	b = base.B2i32(l2 == F)
	goto a
}
func Fn9876(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn9839(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn9845(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn9877(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn9847(m, f, i, d, e)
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
func Fn9881(m *base.Module, l0 int32) int32 {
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
func Fn9911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn9912(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn9915(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9923(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9924(m, l0, l0)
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
func Fn9926(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn9924(m, l0, l0)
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
func Fn10041(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10042(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn10045(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10053(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10054(m, l0, l0)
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
func Fn10056(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10054(m, l0, l0)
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
func Fn10122(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10123(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn10126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10134(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10135(m, l0, l0)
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
func Fn10137(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10135(m, l0, l0)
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
func Fn10202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10203(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn10206(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10214(m *base.Module, l0 int32, l1 int32) int32 {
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
	i = Fn10215(m, l0, l0)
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
func Fn10292(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10286(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10293(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10294(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn10295(m, l0, h, d, e)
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
func Fn10305(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[28])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn10322(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10286(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10293(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10323(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn10295(m, f, i, d, e)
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
func Fn10421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10422(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn10425(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10501(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10502(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10503(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn10576(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10577(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn10580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10642(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn10645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10729(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10724(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10730(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn10732(m, l0, h, d, e)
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
func Fn10742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[29])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn10758(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10724(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10730(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10759(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn10732(m, f, i, d, e)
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
func Fn10763(m *base.Module, l0 int32) int32 {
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
func Fn10793(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10794(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn10797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10909(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10904(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10910(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10911(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn10912(m, l0, h, d, e)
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
func Fn10922(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn10938(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn10904(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn10910(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn10939(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn10912(m, f, i, d, e)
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
func Fn10955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn10956(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn10959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10995(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11072(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11066(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11073(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11074(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn11075(m, l0, h, d, e)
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
func Fn11084(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn11086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = m.G14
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
	E = m.G14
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
	F = m.G14
	b = base.B2i32(l2 == F)
	goto a
}
func Fn11101(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11066(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11073(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn11075(m, f, i, d, e)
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
func Fn11114(m *base.Module, l0 int32) int32 {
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
func Fn11177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11178(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn11181(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11313(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11314(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11315(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11316(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11383(m *base.Module, l0 int32) int32 {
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
func Fn11391(m *base.Module, l0 int32) int32 {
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
func Fn11404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11405(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn11408(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11441(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11442(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11443(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11444(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11492(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11493(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11494(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11495(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn11607(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11601(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11608(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn11610(m, l0, h, d, e)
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
func Fn11620(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[32])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn11636(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11601(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11608(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn11610(m, f, i, d, e)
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
func Fn11641(m *base.Module, l0 int32) int32 {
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
func Fn11691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11692(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn11695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11800(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11795(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11801(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11802(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn11803(m, l0, h, d, e)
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
func Fn11814(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn11831(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11795(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11801(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn11803(m, f, i, d, e)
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
func Fn11860(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn11861(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn11864(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn11977(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11971(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11978(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn11979(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn11980(m, l0, h, d, e)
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
func Fn11989(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[34])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn12006(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn11971(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn11978(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn12007(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn11980(m, f, i, d, e)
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
func Fn12011(m *base.Module, l0 int32) int32 {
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
func Fn12086(m *base.Module, l0 int32) int32 {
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
func Fn12099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn12100(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn12103(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12258(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn12253(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn12259(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn12260(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn12261(m, l0, h, d, e)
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
func Fn12271(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[35])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn12288(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn12253(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn12259(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn12289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn12261(m, f, i, d, e)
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
func Fn12305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn12306(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn12309(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12337(m *base.Module) int32 {
	a := m.M
	var g, d, b, c, h, e, f int32
	var i int64
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = i
	e = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = e
	m.G0 = b + d
	if e != 0 {
		f = 0
	} else {
		f = -1
	}
	return f
}
func Fn12372(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn12367(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn12373(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn12374(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn12375(m, l0, h, d, e)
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
func Fn12385(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[39])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn12400(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn12367(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn12373(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn12401(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn12375(m, f, i, d, e)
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
func Fn12424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn12425(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn12428(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12512(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn12513(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn12516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12584(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12585(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12586(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn12622(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn12625(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12724(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn12718(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn12725(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn12726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn12727(m, l0, h, d, e)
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
func Fn12736(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i int32
	if l2 != 0 {
		goto a
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[40])))
	if c == d {
		e = m.G1
		f = m.G6
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		m.Env.PyErr_SetString(m, g, e+79187)
		a = m.M
		return
	}
a:
	if l1 == 0 {
		goto b
	}
	h = m.G22
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, i)
	a = m.M
b:
	return
}
func Fn12738(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	D = m.G14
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
	E = m.G14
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
	F = m.G14
	b = base.B2i32(l2 == F)
	goto a
}
func Fn12753(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, h, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn12718(m, h, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn12725(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn12754(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	m.Env.PyErr_SetString(m, n, k+21297)
	a = m.M
	return 0
a:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = Fn12727(m, f, i, d, e)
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
func Fn12758(m *base.Module, l0 int32) int32 {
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
func Fn12799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn12800(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn12803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn12884(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12885(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12886(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12887(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12923(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12924(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12925(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12926(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn12997(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn13000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn13109(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn13113(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13145(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13146(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13147(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13148(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn13192(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn13196(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13263(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn13264(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn13268(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13304(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13305(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13306(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13307(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13308(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13309(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13310(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13311(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13356(m *base.Module, l0 int32) int32 {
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
func Fn13369(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn13370(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn13373(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13425(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13426(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13427(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13428(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn13489(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, g, a, d, e, f int32
	c = 0
	g = m.G0
	a = g - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	d = Fn13481(m, l0, l1, a+12)
	b = m.M
	e = *(*int32)(unsafe.Add(b, uint32(a)+12))
	if d != 1 {
		Fn13478(m, d, e, 0)
		b = m.M
		f = c
	} else {
		f = e
	}
	m.G0 = a + 16
	return f
}
func Fn13490(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn13491(m, l0, h, d, e)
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
func Fn13505(m *base.Module, l0 int32) int32 {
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
func Fn13561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn13562(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn13565(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13660(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G31
	if b == 1 {
		c = h
		goto b
	}
	i = m.G31
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G30
	c = k
b:
	return c
}
func Fn13661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G31
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G31
	if b == 1 {
		c = j
		goto a
	}
	k = m.G31
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G30
	c = n
a:
	return c
}
func Fn13662(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G31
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
	j = m.G31
	if b == 1 {
		c = j
		goto a
	}
	k = m.G31
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G30
	c = n
a:
	return c
}
func Fn13729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn13730(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn13733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13781(m *base.Module, l0 int32, l1 int32) int32 {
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
	h = m.G31
	if b == 1 {
		c = h
		goto b
	}
	i = m.G31
	j = m.Env.Memcmp(m, l0+16, d, b)
	a = m.M
	if j == 0 {
		c = i
		goto b
	}
a:
	k = m.G30
	c = k
b:
	return c
}
func Fn13782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, e, g, h, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G31
	if b == 0 {
		c = g
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h != i {
		goto b
	}
	j = m.G31
	if b == 1 {
		c = j
		goto a
	}
	k = m.G31
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G30
	c = n
a:
	return c
}
func Fn13783(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, d, g, h, e, i, j, k, l, n, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != f {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = m.G31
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
	j = m.G31
	if b == 1 {
		c = j
		goto a
	}
	k = m.G31
	l = m.Env.Memcmp(m, d, e, b)
	a = m.M
	if l == 0 {
		c = k
		goto a
	}
b:
	n = m.G30
	c = n
a:
	return c
}
func Fn13842(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn13843(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn13846(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn13927(m *base.Module, l0 int32) int32 {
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
func Fn13940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn13941(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn13944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14011(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14012(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14013(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14014(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = m.G10
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	m.Env.PyErr_SetString(m, l, j+21297)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn14090(m, l0, h, d, e, 0, 1)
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
func Fn14218(m *base.Module, l0 int32) int32 {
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
func Fn14224(m *base.Module, l0 int32) int32 {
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
func Fn14246(m *base.Module, l0 int32) int32 {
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
func Fn14300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn14301(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn14304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14486(m *base.Module, l0 int32) int32 {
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
func Fn14499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn14500(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn14504(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14523(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14533(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn14531(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn14532(m, l0, l1)
	a = m.M
	return i
}
func Fn14587(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	if l0 != 0 {
		f = m.G1
		g = m.Env.Py_EnterRecursiveCall(m, f+71956)
		a = m.M
		if g != 0 {
			b = 0
		} else {
			h = Fn14588(m, l0, l0)
			a = m.M
			m.Env.Py_LeaveRecursiveCall(m)
			a = m.M
			b = h
		}
		return b
	}
	c = m.G1
	d = m.G12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.PyErr_SetString(m, e, c+11146)
	a = m.M
	return 0
}
func Fn14591(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn14634(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn14649(m *base.Module, l0 int32, l1 int32) int32 {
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
		h = Fn14650(m, l0, l1)
		a = m.M
		return h
	}
b:
	i = Fn14651(m, l0, l1)
	a = m.M
	return i
}
