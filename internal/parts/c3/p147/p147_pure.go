//go:build !arm64 && !amd64

package p147

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p146"
	"unsafe"
)

func Fn257(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn259(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn305(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn371(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn379(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3308))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[2])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3344))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[4])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3380))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3416))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[8])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3452))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn448(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[10])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[11])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3488))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[13])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3524))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[14])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[15])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3560))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[16])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[17])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3596))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[18])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[19]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3632))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[21])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3668))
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
func Fn486(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3740))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3776))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[26])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3812))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[29])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3848))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3884))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[33])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[33]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3920))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[34])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[35])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[35]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3956))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn521(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[36])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[37])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+3992))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[38])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+4028))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn531(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[40])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[41]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+4064))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn536(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[43])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+uint32(_consts[44])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn541(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[45])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn417(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+753684+f<<2)+uint32(_consts[47])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, e, f, l, g, n, o, p, q, r, h, s, i, t int32
	var c, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b & 32
	e = int32(uint32(b)>>2) & 7
	if e == 1 {
		goto c
	}
	if e != 2 {
		goto d
	}
	if d == 0 {
		goto e
	}
	if b&64 != 0 {
		goto f
	}
	f = 28
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0+f))))
	c = l
a:
	if c == l1 {
		j = 1
		goto h
	}
b:
	j = 0
h:
	return j
d:
	if d == 0 {
		goto i
	}
	if b&64 != 0 {
		goto j
	}
	h = 28
k:
	i = l0 + h
l:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	c = r
	goto a
c:
	if d == 0 {
		goto m
	}
	if b&64 != 0 {
		goto n
	}
	g = 28
o:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	c = n
	goto a
f:
	f = 20
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c = p
	goto a
n:
	g = 20
	goto o
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = s
	goto l
j:
	h = 20
	goto k
}
func Fn777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn817(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[48])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn818(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+757924+f<<2)+1476))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn898(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn950(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[50])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	n = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	return c
a:
	g = m.G1
	Fn956(m, g+68719, 328, g+1451)
	a = m.M
	return 0
b:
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
func Fn952(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn954(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[51])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn966(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn982(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn1006(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[53])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+759572+f<<2)+2652))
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
func Fn1017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[54])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn1006(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[55])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+759572+f<<2)+2688))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn1121(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn1235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn1244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, d, f, g, k, l, c, n, h, i int32
	_ = l
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l = Fn1252(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn1245(m, l0, c, l1)
	a = m.M
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return n
}
func Fn1254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1278(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1279(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[57]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+762676+f<<2)+2200))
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
func Fn1285(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[58])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn1279(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[59])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+762676+f<<2)+2236))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[60])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn1279(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[61])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+762676+f<<2)+2272))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn1297(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn1279(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+762676+f<<2)+2308))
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
func Fn1303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[64])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn1279(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[65])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+762676+f<<2)+2344))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn1309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn1279(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[67])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+762676+f<<2)+2380))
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
func Fn1319(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[68])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn1279(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[69]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+762676+f<<2)+2452))
		base.MemoryFill(m, b, int32(0), int32(80))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn1490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn1507(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1571(m *base.Module) int32 {
	a := m.M
	var k, b, d, l, e, f, g, h, c, n, o, i, j int32
	var p int64
	k = m.G0
	b = k - 16
	m.G0 = b
	d = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[70])))
	e = m.G5
	f = m.Env.PySlice_New(m, e, l, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[71]))) = f
	if f == 0 {
		goto a
	}
	g = m.G1
	p = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = p
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73]))) = h
	if h == 0 {
		goto a
	}
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	i = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = i
	if i != 0 {
		j = 0
		goto b
	}
a:
	j = -1
b:
	m.G0 = b + 16
	return j
}
func Fn1582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1584(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn1599(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn1687(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1690(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[77])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn1698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn1761(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn1791(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, d, i, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	if l4 != 0 {
		goto a
	}
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[78])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), l4)
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn1806(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn1808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2010(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn2050(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn2053(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[79])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn2062(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2064(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn2131(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn2133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn2142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2144(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn2202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, b, d, i, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	d = b | 4
	if l4 != 0 {
		goto a
	}
	i = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), l4)
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn2221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn2242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn2290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[82])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn2267(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[83])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 76 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+773492+f<<2)+3460))
		base.MemoryFill(m, b, int32(0), int32(76))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn2434(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G44
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+83552, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+88806, b)
	a = m.M
	goto b
}
func Fn2508(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[84])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn2520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 9635
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G13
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
	e = k + 39791
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 39791
	goto b
}
func Fn2624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, l, d, e, f, g, h, i, j, k int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, l, l0, c)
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
					if l1 == 3 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						k = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < k {
						} else {
							*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
						}
					}
				}
			}
		}
	}
	return b
}
func Fn2641(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2746(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn2750(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn2728(m, b)
	a = m.M
	h = 0
	Fn2728(m, h)
	a = m.M
	i = m.G1
	Fn2755(m, i+68789, 254, i+1948)
	a = m.M
	return h
}
func Fn2752(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[85])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn2995(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3007(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[87])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[87]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+781044+f<<2)+984))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3120(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3170(m *base.Module) int32 {
	a := m.M
	var i, b, d, j, e, c, k, l, f, n, o, g, h int32
	i = m.G0
	b = i - 16
	m.G0 = b
	d = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	e = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = e
	if e == 0 {
		goto a
	}
	c = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = f
	if f == 0 {
		goto a
	}
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = m.G1
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[92]))) = g
	if g != 0 {
		h = 0
		goto b
	}
a:
	h = -1
b:
	m.G0 = b + 16
	return h
}
func Fn3177(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, l, d, e, f, g, h, i, j, k int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, l, l0, c)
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
					if l1 == 3 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						k = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < k {
						} else {
							*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
						}
					}
				}
			}
		}
	}
	return b
}
func Fn3189(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, l, d, e, f, g, h, i, j, k int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, l, l0, c)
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
					if l1 == 3 {
					} else {
						j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
						k = *(*int32)(unsafe.Add(a, uint32(j)))
						if 1073741823 < k {
						} else {
							*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
						}
					}
				}
			}
		}
	}
	return b
}
func Fn3339(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3378(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn3379(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[94]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+783812+f<<2)+996))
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
func Fn3424(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G44
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+83552, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+88806, b)
	a = m.M
	goto b
}
func Fn3442(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, e, f, l, g, n, o, p, q, r, h, s, i, t int32
	var c, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b & 32
	e = int32(uint32(b)>>2) & 7
	if e == 1 {
		goto c
	}
	if e != 2 {
		goto d
	}
	if d == 0 {
		goto e
	}
	if b&64 != 0 {
		goto f
	}
	f = 28
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0+f))))
	c = l
a:
	if c == l1 {
		j = 1
		goto h
	}
b:
	j = 0
h:
	return j
d:
	if d == 0 {
		goto i
	}
	if b&64 != 0 {
		goto j
	}
	h = 28
k:
	i = l0 + h
l:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	c = r
	goto a
c:
	if d == 0 {
		goto m
	}
	if b&64 != 0 {
		goto n
	}
	g = 28
o:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	c = n
	goto a
f:
	f = 20
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c = p
	goto a
n:
	g = 20
	goto o
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = s
	goto l
j:
	h = 20
	goto k
}
func Fn3486(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[95])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn3490(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn3459(m, b)
	a = m.M
	h = 0
	Fn3459(m, h)
	a = m.M
	i = m.G1
	Fn3477(m, i+68809, 229, i+1979)
	a = m.M
	return h
}
func Fn3492(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn3459(m, b)
	a = m.M
	h = 0
	Fn3459(m, h)
	a = m.M
	i = m.G1
	Fn3477(m, i+68809, 883, i+1979)
	a = m.M
	return h
}
func Fn3505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3552(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[96])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3546(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+784916+f<<2)+3036))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3558(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[98])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3546(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[99]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+784916+f<<2)+3072))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3564(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[100])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3546(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+784916+f<<2)+3108))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn3546(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[103]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+784916+f<<2)+3144))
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
func Fn3582(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[104])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3546(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[105])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+784916+f<<2)+3216))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, k, l, n, d, g, h, o, i, p, q, e, r, j, s int32
	var t, b int32
	if l2 == 0 {
		goto b
	}
	c = 0
	f = m.Env.PyDict_Size(m, l2)
	a = m.M
	if f < c {
		b = c
		goto a
	}
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if l&4 != 0 {
		goto b
	}
	n = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if n == 0 {
		b = c
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		h = d
		goto c
	}
	g = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = g
c:
	o = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i {
		e = h
		goto d
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = i + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = q
d:
	r = m.G5
	if 1073741823 < e {
		b = r
		goto a
	}
	j = e + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	s = m.G5
	if j != 0 {
		b = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	t = m.G5
	b = t
a:
	return b
}
func Fn3702(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, k, l, n, d, g, h, o, i, p, q, e, r, j, s int32
	var t, b int32
	if l2 == 0 {
		goto b
	}
	c = 0
	f = m.Env.PyDict_Size(m, l2)
	a = m.M
	if f < c {
		b = c
		goto a
	}
	if f == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+87)))
	if l&4 != 0 {
		goto b
	}
	n = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if n == 0 {
		b = c
		goto a
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		h = d
		goto c
	}
	g = d + 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	h = g
c:
	o = m.G5
	i = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < i {
		e = h
		goto d
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = i + 1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = q
d:
	r = m.G5
	if 1073741823 < e {
		b = r
		goto a
	}
	j = e + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	s = m.G5
	if j != 0 {
		b = s
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	t = m.G5
	b = t
a:
	return b
}
func Fn3723(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn3781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn3821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[106])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn3822(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[107])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+788260+f<<2)+516))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn3822(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[109]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+788260+f<<2)+552))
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
func Fn3905(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn3907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[110])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn3908(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn3881(m, b)
	a = m.M
	h = 0
	Fn3881(m, h)
	a = m.M
	i = m.G1
	Fn3895(m, i+68668, 512, i+820)
	a = m.M
	return h
}
func Fn3922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4081(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[111])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn4092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4159(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn4185(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn4172(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn4218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[112])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4213(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[113])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[113]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+792116+f<<2)+524))
		base.MemoryFill(m, b, int32(0), int32(68))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn4223(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn4213(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[115]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+792116+f<<2)+560))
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
func Fn4303(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn4328(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn4316(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn4419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[116])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn4421(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4440(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn4453(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn4441(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn4478(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	l = Fn4479(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[118])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[118]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+793764+f<<2)+424))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn4545(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4548(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[119])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn4556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4641(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4643(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[120])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn4655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn4669(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn4682(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn4670(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn4709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[121])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4710(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[122])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+794900+f<<2)+2724))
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
func Fn4720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4710(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[124])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+794900+f<<2)+2796))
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
func Fn4725(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn4710(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[126]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+794900+f<<2)+2832))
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
func Fn4730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[127])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn4710(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[128])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+794900+f<<2)+2868))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn4807(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn4937(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn4940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[129])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn4946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5014(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn5016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[130])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5038(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn5050(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn5039(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn5082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[131])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn5077(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[132])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+798356+f<<2)+1148))
		base.MemoryFill(m, b, int32(0), int32(80))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5175(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn5178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[133])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn5186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[134])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn5259(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn5268(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn5294(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn5281(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn5325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if k == 60 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+800052+g<<2)+700))
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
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
func Fn5331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn5321(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[137]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+800052+f<<2)+736))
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
func Fn5427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5439(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn5453(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn5440(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn5570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5582(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn5597(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn5583(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn5625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[138])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn5626(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[139])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 68 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[139]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+801908+f<<2)+900))
		base.MemoryFill(m, b, int32(0), int32(68))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn5631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[140])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5626(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[141]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+801908+f<<2)+936))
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
func Fn5637(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn5626(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[143]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+801908+f<<2)+972))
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
func Fn5726(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn5752(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn5739(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn5824(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn5868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[144])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn5869(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[145])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	n = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	return c
a:
	g = m.G1
	Fn5875(m, g+68750, 85, g+1686)
	a = m.M
	return 0
b:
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
func Fn5871(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn5881(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn5893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn5907(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn5894(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn5967(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[146])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn5937(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[147])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[147]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+803732+f<<2)+1216))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6058(m *base.Module) int32 {
	a := m.M
	var j, b, d, k, e, f, l, g, c, n, o, h, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	d = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[148])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	e = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	g = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = h
	if h != 0 {
		i = 0
		goto b
	}
a:
	i = -1
b:
	m.G0 = b + 16
	return i
}
func Fn6071(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6083(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn6098(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn6084(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn6186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6198(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn6213(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn6199(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn6320(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn6323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[155])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn6333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn6362(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn6349(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn6390(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[156])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6391(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[157])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+806180+f<<2)+2468))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6407(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[158])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6391(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[159])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+806180+f<<2)+2576))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6452(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[160])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6391(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[161])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+806180+f<<2)+2900))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6391(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[163])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+806180+f<<2)+2972))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6468(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[164])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6391(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[165])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+806180+f<<2)+3008))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6473(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn6391(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+806180+f<<2)+3044))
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
func Fn6483(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[168])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6391(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[169])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 84 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+806180+f<<2)+3116))
		base.MemoryFill(m, b, int32(0), int32(84))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[170])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn6391(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[171])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 72 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+806180+f<<2)+3188))
		base.MemoryFill(m, b, int32(0), int32(72))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn6574(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn6649(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, d, e, f, l, g, n, o, p, q, r, h, s, i, t int32
	var c, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b & 32
	e = int32(uint32(b)>>2) & 7
	if e == 1 {
		goto c
	}
	if e != 2 {
		goto d
	}
	if d == 0 {
		goto e
	}
	if b&64 != 0 {
		goto f
	}
	f = 28
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0+f))))
	c = l
a:
	if c == 47 {
		j = 0
		goto h
	}
b:
	j = 1
h:
	return j
d:
	if d == 0 {
		goto i
	}
	if b&64 != 0 {
		goto j
	}
	h = 28
k:
	i = l0 + h
l:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	c = r
	goto a
c:
	if d == 0 {
		goto m
	}
	if b&64 != 0 {
		goto n
	}
	g = 28
o:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	c = n
	goto a
f:
	f = 20
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c = p
	goto a
n:
	g = 20
	goto o
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = s
	goto l
j:
	h = 20
	goto k
}
func Fn6672(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn6675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[172])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn6686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn6712(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn6699(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn6786(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn6839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, l, d, e, f, g, h, i, j, k int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		c = l1 << 2
		if c == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(b)+12))
			base.MemoryCopy(m, l, l0, c)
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
				if l1 == 3 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
					k = *(*int32)(unsafe.Add(a, uint32(j)))
					if 1073741823 < k {
					} else {
						*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
					}
				}
			}
		}
	}
	return b
}
func Fn6927(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn6929(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[173])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn6940(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn6955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, k, b, d, f, g, l, n, c, h, o, i, j int32
	_ = n
	e = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	l = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	n = Fn6969(m, l, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = 0
	o = Fn6956(m, l0, c, l1, h)
	a = m.M
	if c == h {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			if j != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return o
}
func Fn7037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[174])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7022(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+811844+f<<2)+1156))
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
func Fn7042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[176])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7022(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+811844+f<<2)+1192))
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
func Fn7067(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[178])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7022(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+811844+f<<2)+1372))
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
func Fn7072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[180])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7022(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+811844+f<<2)+1408))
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
func Fn7087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[182])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7022(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[183]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+811844+f<<2)+1516))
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
func Fn7208(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn7189(m, b)
	a = m.M
	h = 0
	Fn7189(m, h)
	a = m.M
	i = m.G1
	Fn7211(m, i+68879, 128, i+2436)
	a = m.M
	return h
}
func Fn7209(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn7189(m, b)
	a = m.M
	h = 0
	Fn7189(m, h)
	a = m.M
	i = m.G1
	Fn7211(m, i+68879, 148, i+2436)
	a = m.M
	return h
}
func Fn7217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7234(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn7228(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+814148+f<<2)+1048))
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
func Fn7240(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[186])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7228(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+814148+f<<2)+1084))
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
func Fn7285(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G44
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+83552, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+88806, b)
	a = m.M
	goto b
}
func Fn7355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7428(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn7496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[188])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn7508(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn7515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7569(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[189])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7557(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[190])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+817380+f<<2)+2348))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn7770(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[191])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn7808(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[192])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+819956+f<<2)+900))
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
func Fn7899(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn7933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[193])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn7935(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn7947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn7953(m *base.Module, l0 int32) int32 {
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
func Fn7964(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[194])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7958(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[195])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+820964+f<<2)+3152))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn7970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[196])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn7958(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[197])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+820964+f<<2)+3188))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn8034(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G44
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+83552, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+88806, b)
	a = m.M
	goto b
}
func Fn8209(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn8213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn8214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8290(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn8292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[198])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn8299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, d, f, g, k, l, c, n, h, i int32
	_ = l
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l = Fn8318(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn8311(m, l0, c, l1)
	a = m.M
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return n
}
func Fn8342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[199])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn8343(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[200])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 80 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+825380+f<<2)+936))
		base.MemoryFill(m, b, int32(0), int32(80))
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn8461(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn8462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8464(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn8542(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn8544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[201])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn8551(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	n = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	return c
a:
	g = m.G1
	Fn8555(m, g+68966, 627, g+2168)
	a = m.M
	return 0
b:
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
func Fn8552(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[202])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	n = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	return c
a:
	g = m.G1
	Fn8555(m, g+68966, 656, g+2168)
	a = m.M
	return 0
b:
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
func Fn8553(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, i, j, k, l, c, n, d, o, p, e, f, g int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[203])))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.Env.PyDict_SetItem(m, b, i, k)
	a = m.M
	if l < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	n = m.G5
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < d {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = d + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = p
	return c
a:
	g = m.G1
	Fn8555(m, g+68966, 769, g+2168)
	a = m.M
	return 0
b:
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
func Fn8559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn8560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8597(m *base.Module, l0 int32) int32 {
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
func Fn8611(m *base.Module, l0 int32) int32 {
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
func Fn8614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[204])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8602(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[205])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+827732+f<<2)+2904))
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
func Fn8622(m *base.Module, l0 int32) int32 {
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
func Fn8625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn8602(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[207])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+827732+f<<2)+2976))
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
func Fn8633(m *base.Module, l0 int32) int32 {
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
func Fn8636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[208])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8602(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+827732+f<<2)+3048))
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
func Fn8649(m *base.Module, l0 int32) int32 {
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
func Fn8652(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[210])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8602(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[211])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+827732+f<<2)+3156))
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
func Fn8760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, e, f, l, g, n, o, p, q, r, h, s, i, t int32
	var c, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b & 32
	e = int32(uint32(b)>>2) & 7
	if e == 1 {
		goto c
	}
	if e != 2 {
		goto d
	}
	if d == 0 {
		goto e
	}
	if b&64 != 0 {
		goto f
	}
	f = 28
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0+f))))
	c = l
a:
	if c == l1 {
		j = 2
		goto h
	}
b:
	j = 3
h:
	return base.B2i32(l2 == j)
d:
	if d == 0 {
		goto i
	}
	if b&64 != 0 {
		goto j
	}
	h = 28
k:
	i = l0 + h
l:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	c = r
	goto a
c:
	if d == 0 {
		goto m
	}
	if b&64 != 0 {
		goto n
	}
	g = 28
o:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	c = n
	goto a
f:
	f = 20
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c = p
	goto a
n:
	g = 20
	goto o
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = s
	goto l
j:
	h = 20
	goto k
}
func Fn8802(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G44
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+83552, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+88806, b)
	a = m.M
	goto b
}
func Fn8868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn8869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn8917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[212])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8912(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[213])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+830996+f<<2)+2592))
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
func Fn8927(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[214])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8912(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+830996+f<<2)+2664))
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
func Fn9123(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn9124(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn9198(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn9202(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[216])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn9211(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn9212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn9221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, j, b, d, f, g, k, l, c, n, h, i int32
	_ = l
	e = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	k = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	l = Fn9228(m, k, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = Fn9222(m, l0, c, l1)
	a = m.M
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return n
}
func Fn9249(m *base.Module, l0 int32) int32 {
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
func Fn9263(m *base.Module, l0 int32) int32 {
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
func Fn9266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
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
	n = Fn9254(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+834260+f<<2)+1608))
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
func Fn9281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[219])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9254(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[220])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+834260+f<<2)+1716))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9374(m *base.Module, l0 int32) {
	a := m.M
	var g, b, h, i, j, k, c, l, d, e, f, n, o, p int32
	_, _ = n, p
	g = m.G0
	b = g - 32
	m.G0 = b
	h = m.G5
	if l0 != h {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = m.G38
		d = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1 < c {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = 2
			o = m.G1
			p = m.Env.PyErr_Format(m, d, o+88972, b+16)
			a = m.M
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			e = m.G1
			if c == 1 {
				f = 89434
			} else {
				f = 18628
			}
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
			n = m.Env.PyErr_Format(m, d, e+37992, b)
			a = m.M
		}
	} else {
		i = m.G1
		j = m.G13
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		m.Env.PyErr_SetString(m, k, i+51979)
		a = m.M
	}
	m.G0 = b + 32
	return
}
func Fn9401(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn9176(m, b)
	a = m.M
	h = 0
	Fn9176(m, h)
	a = m.M
	i = m.G1
	Fn9206(m, i+68945, 311, i+2134)
	a = m.M
	return h
}
func Fn9473(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn9475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[221])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn9481(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn9445(m, b)
	a = m.M
	h = 0
	Fn9445(m, h)
	a = m.M
	i = m.G1
	Fn9467(m, i+69014, 1251, i+2593)
	a = m.M
	return h
}
func Fn9490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn9491(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn9544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[222])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9533(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[223])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+836212+f<<2)+uint32(_consts[224])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9561(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[225])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9533(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[226])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+836212+f<<2)+uint32(_consts[227])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9577(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[228])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9533(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[229])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+836212+f<<2)+uint32(_consts[230])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, n, d, o, e, f, b, p, c, q, g, h int32
	_ = p
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[231])))
	if l0 != j {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if k&16 == 0 {
		goto b
	}
a:
	l = Fn9533(m, l0, l1, l2, l3)
	a = m.M
	return l
b:
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[232])))
	if d < 1 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if o == 12 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+836212+f<<2)+uint32(_consts[233])))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
		p = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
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
func Fn9696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, e, f, l, g, n, o, p, q, r, h, s, i, t int32
	var c, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	d = b & 32
	e = int32(uint32(b)>>2) & 7
	if e == 1 {
		goto c
	}
	if e != 2 {
		goto d
	}
	if d == 0 {
		goto e
	}
	if b&64 != 0 {
		goto f
	}
	f = 28
g:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0+f))))
	c = l
a:
	if c == l1 {
		j = 2
		goto h
	}
b:
	j = 3
h:
	return base.B2i32(l2 == j)
d:
	if d == 0 {
		goto i
	}
	if b&64 != 0 {
		goto j
	}
	h = 28
k:
	i = l0 + h
l:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	c = t
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	c = r
	goto a
c:
	if d == 0 {
		goto m
	}
	if b&64 != 0 {
		goto n
	}
	g = 28
o:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+g))))
	c = n
	goto a
f:
	f = 20
	goto g
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	c = p
	goto a
n:
	g = 20
	goto o
i:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	i = s
	goto l
j:
	h = 20
	goto k
}
func Fn9720(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, e, f, j, k, l, n, o, p, q, r, s, d, g, h int32
	var c int32
	_ = s
	i = m.G0
	b = i - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+87)))
	if j&1 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	k = m.G1
	l = m.G44
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_WarnFormat(m, n, int32(1), k+83552, b+16)
	a = m.M
	if o != 0 {
		goto b
	}
	c = l0
a:
	m.G0 = b + 32
	return c
b:
	d = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < g {
		c = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if h != 0 {
		c = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
	c = d
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	p = m.G1
	q = m.G13
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	s = m.Env.PyErr_Format(m, r, p+88806, b)
	a = m.M
	goto b
}
func Fn9867(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[234])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn9870(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn9876(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn9877(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn9917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[235])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn9918(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+841764+f<<2)+1484))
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
func Fn10036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn10037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn10043(m *base.Module, l0 int32) int32 {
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
func Fn10045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[237])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10046(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[238])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+843396+f<<2)+304))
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
func Fn10103(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn10090(m, b)
	a = m.M
	h = 0
	Fn10090(m, h)
	a = m.M
	i = m.G1
	Fn10105(m, i+69053, 22, i+2256)
	a = m.M
	return h
}
func Fn10110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn10111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn10158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[239])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10153(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[240])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+843780+f<<2)+608))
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
func Fn10230(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn10231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn10292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[241])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn10294(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn10299(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn10300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn10434(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, d, e, k, l, f, c, n, g, o, p, h, i int32
	b = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	f = l
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	n = m.G5
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
		goto c
	}
	o = m.G5
	*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
c:
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	return c
a:
	Fn10420(m, b)
	a = m.M
	h = 0
	Fn10420(m, h)
	a = m.M
	i = m.G1
	Fn10439(m, i+68849, 92, i+2030)
	a = m.M
	return h
}
func Fn10436(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, i, b, n, d, o, p, q, r, s, e, j, g, t, c int32
	var k, l int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1 <= h {
		goto c
	}
	g = 0
d:
	t = m.G8
	if g != 0 {
		goto e
	}
	c = t
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		l = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	return c
a:
	return l
c:
	f = l0 + 16
	i = h
	b = 0
g:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	d = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if b != 0 {
		goto h
	}
	e = d
b:
	j = i + -1
	if j != 0 {
		f = f + 4
		i = j
		b = e
		goto g
	}
	g = e
	goto d
h:
	o = m.Env.PyType_IsSubtype(m, b, d)
	a = m.M
	if o != 0 {
		e = b
		goto b
	}
	p = m.Env.PyType_IsSubtype(m, d, b)
	a = m.M
	if p != 0 {
		e = d
		goto b
	}
	q = m.G1
	r = m.G13
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	m.Env.PyErr_SetString(m, s, q+16647)
	a = m.M
	l = 0
	goto a
e:
	c = g
	goto f
}
func Fn10438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, i, d, c, j, k, l, e, f, n, o, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	i = m.G1
	d = b | 4
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[242])))
	if c != j {
		goto b
	}
	e = 24
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	if f == 0 {
		goto a
	}
	n = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d, -2147483645, 0)
	a = m.M
	g = n
d:
	m.G0 = b + 16
	return g
a:
	o = m.Env.PyObject_VectorcallDict(m, l0, d, int32(-2147483645), int32(0))
	a = m.M
	g = o
	goto d
b:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c)+85)))
	if k&8 == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+28))
	e = l
	goto c
}
func Fn10443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		p = m.G13
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		r = m.Env.PyErr_Format(m, q, e+18618, b)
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
func Fn10444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, n, e, o, p, q, r, f, g, h, s int32
	var i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l2 & 2147483647
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if l&5 == 4 {
		goto a
	}
	f = l0
	g = c
	h = l1
b:
	s = m.T0[k].(func(*base.Module, int32, int32, int32, int32) int32)(m, f, h, g, l3)
	a = m.M
	i = s
c:
	m.G0 = b + 16
	return i
a:
	if c == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(b))) = n
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 6294
		o = m.G13
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		q = m.Env.PyErr_Format(m, p, e+18618, b)
		a = m.M
		i = 0
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = r
	g = c + -1
	h = l1 + 4
	goto b
}
func Fn10492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, d, p, e, f, b, q, c, r, g, h int32
	var i int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[243])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10487(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[244])))
	if d < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 16 {
		e = m.G1
		f = d + -1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244]))) = f
		b = *(*int32)(unsafe.Add(a, uint32(e+845652+f<<2)+776))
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
