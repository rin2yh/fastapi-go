//go:build !arm64 && !amd64

package p160

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p159"
	"unsafe"
)

func Fn301(m *base.Module, l0 int32) int32 {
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
		l = Fn315(m, l0, k, b+12)
		a = m.M
		n = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n)
		o = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = o
	} else {
		h = m.G1
		i = m.G25
		j = *(*int32)(unsafe.Add(a, uint32(i)))
		m.Env.PyErr_SetString(m, j, h+61410)
		a = m.M
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn323(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn315(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn432(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn434(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn489(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[1])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+888548+g<<2)+uint32(_consts[2])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn566(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, c, d, e, q, r, s, t, u, v, f, g, h, i int32
	var w int32
	var x, y, j, k, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G36
	if o != p {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		f = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c + 1
	return l0
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d != 0 {
		goto e
	}
	h = g
f:
	i = base.I32_rem_s(h, l2)
	w = m.Env.PyLong_FromLong(m, i>>31&l2+i)
	a = m.M
	return w
a:
	return f
b:
	v = m.Env.PyNumber_Remainder(m, l0, l1)
	a = m.M
	f = v
	goto a
c:
	d = b & 2
	e = int32(uint32(b) >> 3)
	if e == 1 {
		goto d
	}
	if e != 2 {
		goto g
	}
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	j = x<<30 | y
	if d != 0 {
		goto h
	}
	k = j
i:
	l = base.I64_extend_i32_u(l2)
	n = base.I64_rem_s(k, l)
	q = m.Env.PyLong_FromLongLong(m, n>>63&l+n)
	a = m.M
	return q
g:
	r = m.G36
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return u
h:
	k = 0 - j
	goto i
e:
	h = 0 - g
	goto f
}
func Fn587(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var a float64
	var d, f, g, h, e, i, j, k, b, l int32
	a = *(*float64)(unsafe.Add(c, uint32(l1)+8))
	d = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if 15 < uint32(d) {
		goto d
	}
	f = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	g = m.G31
	if base.F64_ge(a, base.F64_convert_i32_s(f*(1-d&3))) != 0 {
		b = g
		goto a
	}
b:
	l = m.G30
	return l
a:
	return b
d:
	if uint64(base.I64_reinterpret_f64(a)<<1) < 18437736874454810624 {
		goto e
	}
	h = m.G31
	if base.F64_ge(a, float64(0)) == 0 {
		goto b
	}
	b = h
	goto a
e:
	e = d & 3
	if base.F64_ge(a, float64(0)) == 0 {
		goto f
	}
	i = m.G31
	if 1 < uint32(e) {
		b = i
		goto a
	}
	if base.F64_lt(a, float64(1.073741824e+09)) != 0 {
		goto b
	}
c:
	k = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	c = m.M
	b = k
	goto a
f:
	if e == 0 {
		goto b
	}
	j = m.G31
	if base.F64_gt(a, float64(-1.073741824e+09)) != 0 {
		b = j
		goto a
	}
	goto c
	goto c
}
func Fn950(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn952(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn984(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1000))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn994(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn984(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1036))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn1005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn984(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[8])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1108))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1010(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn984(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[10])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1144))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn984(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[12])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1180))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn1020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn984(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[14])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1216))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn984(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[16])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1288))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn984(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[18])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+895588+g<<2)+1324))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1090(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, i, B, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[19])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = Fn1093(m)
	a = m.M
	if y < h {
		j = h
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[20])))
	i = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = Fn961(m, i, c+12, -2147483647)
	a = m.M
	j = B
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[22])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[22])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
func Fn1239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn1241(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn1384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn1386(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn1463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[23])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn1418(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[24])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+898580+g<<2)+2744))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn1518(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn1612(m *base.Module) int32 {
	a := m.M
	var j, b, d, k, e, f, l, g, c, n, o, p, h, i int32
	var q int64
	j = m.G0
	b = j - 16
	m.G0 = b
	d = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	q = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	e = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27]))) = e
	if e == 0 {
		goto a
	}
	f = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[29]))) = g
	if g == 0 {
		goto a
	}
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	h = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = h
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
func Fn1651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn1653(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn1736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn1721(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[35])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+960))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn1741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[37])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+996))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[39])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[39]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+1104))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn1781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn1721(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[41])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+901460+g<<2)+1284))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn1843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn1897(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn1899(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn1943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[43])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+903492+g<<2)+652))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn2043(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2135(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn2196(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn2198(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn2226(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[45])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[45]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905188+g<<2)+640))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn2267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn2393(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn2395(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2438(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, e, f, n, o, g, b, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto c
	}
	k = Fn2435(m, l0)
	a = m.M
	if k != 0 {
		goto a
	}
c:
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[46])))
	if c == 0 {
		goto d
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+905908+e<<2)+uint32(_consts[48])))
	m.Env.X_Py_NewReference(m, f)
	a = m.M
	b = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
a:
	return 0
d:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47])))
	g = m.Env.X_PyObject_GC_New(m, o)
	a = m.M
	if g != 0 {
		b = g
		goto e
	}
	goto a
	goto a
}
func Fn2472(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[50])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+3460))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn2557(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[51])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[52])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+4072))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2562(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[53])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[54])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[55])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2567(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[57]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[58])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[59])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[60])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[61])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[63])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[64])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2598(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[65])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[66])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[66]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[67])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[69])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[70])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn2608(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[71])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[72])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[72]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[73])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn2713(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[75])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[76])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn2730(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2733(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[77])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[78])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[79])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2735(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2738(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[81])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[81]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[82])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[83])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[84])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[85])))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2785(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[87])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[88])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2818(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[89])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[90])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[90]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[91])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn2823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn2462(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[93])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[93]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[94])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn2833(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[96])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+905908+g<<2)+uint32(_consts[97])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn2973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn3126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn3128(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn3263(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn3301(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[99])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[99]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+913508+g<<2)+292))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3456(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn3458(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3505(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[100])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[101])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+1880))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[103])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+1916))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3515(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[105])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[105]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+1952))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3520(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[107]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+1988))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[109]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2024))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn3535(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[111])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[111]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2096))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[113])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[113]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2240))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn3560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[115])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[115]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2276))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3565(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[117])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[117]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2312))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3585(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[119])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[119]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2456))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3590(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[121])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2492))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn3595(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn3500(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[123])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+914116+g<<2)+2528))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn3633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn3665(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn3827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn3829(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn3864(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+2297 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn3884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn3871(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[125])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[125]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+917092+g<<2)+664))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn3944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49821
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+122880, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn4012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn4014(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn4272(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn4277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn4426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn4428(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[127]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+1832))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn4589(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+2444))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn4594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn4469(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[131])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+921012+g<<2)+2480))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn4793(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn4795(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn4975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, x, R, y, z, i, b, S, T, U, V, A, W, B int32
	var j, C, D, k, E, X, F, l, G, Y, d, H, n, o, I, Z int32
	var J, p, c, aa, ab, ac, f, q, K, r, L, ad, N, s, O, ae int32
	var P, e, t, af, u, Q, v int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 1 {
		v = w
		goto d
	}
	h = l1 + 16
	x = g
k:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto e
	}
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto k
	}
	z = g
	i = l1 + 16
l:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < A {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto h
	}
	B = 1
	if l0 == b {
		d = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D < 1 {
		d = C
		goto b
	}
	k = j + 16
	E = D
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == b {
		goto o
	}
	F = E + -1
	if F == 0 {
		d = C
		goto b
	}
	k = k + 4
	E = F
	goto n
d:
	return v
e:
	v = 1
	goto d
g:
	if u != 0 {
		goto e
	}
	Q = z + -1
	if Q == 0 {
		v = w
		goto d
	}
	z = Q
	i = i + 4
	goto l
f:
	af = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	u = af
	goto g
h:
	if A&67108864 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= n {
		goto p
	}
	t = 0
i:
	u = t
	goto g
j:
	u = H
	goto g
b:
	H = d
	goto j
m:
	l = l0
q:
	if l == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if G != b {
		l = G
		goto q
	}
	d = B
	goto b
o:
	H = 1
	goto j
r:
	Y = m.G14
	d = base.B2i32(b == Y)
	goto b
p:
	o = b + 16
	I = n
s:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == Z {
		goto t
	}
	J = I + -1
	if J != 0 {
		o = o + 4
		I = J
		goto s
	}
	p = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+p<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if -1 < ab {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ac&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K < 1 {
		goto a
	}
	r = q + 16
	L = K
w:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad == c {
		e = f
		goto c
	}
	N = L + -1
	if N == 0 {
		goto a
	}
	r = r + 4
	L = N
	goto w
t:
	t = 1
	goto i
c:
	t = e
	goto i
x:
	e = 0
	goto c
a:
	P = p + 1
	if P != n {
		p = P
		goto u
	}
	goto x
v:
	s = l0
y:
	if s == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if O != c {
		s = O
		goto y
	}
	e = f
	goto c
z:
	ae = m.G14
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn5043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn5045(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn5085(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[133])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+924980+g<<2)+1900))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn5110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn5085(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[135])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[135]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+924980+g<<2)+1972))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn5130(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn5085(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[137])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[137]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+924980+g<<2)+2116))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn5150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn5085(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[139])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[139]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+924980+g<<2)+2260))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn5362(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn5364(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5514(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn5516(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn5772(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn5774(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn5965(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn5967(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn6095(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6133(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn6134(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[141])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931812+g<<2)+812))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn6139(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn6134(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[143])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[143]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931812+g<<2)+848))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn6144(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[144])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[145])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[145]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+931812+g<<2)+884))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn6338(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn6340(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6427(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[147])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933348+g<<2)+2076))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[149])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+933348+g<<2)+2184))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn6497(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn6548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49821
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+122880, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn6604(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn6606(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[150])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[151])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[151]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+935620+g<<2)+1260))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn6852(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn6854(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn6899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, e, f, n, o, g, b, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto c
	}
	k = Fn6896(m, l0)
	a = m.M
	if k != 0 {
		goto a
	}
c:
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[152])))
	if c == 0 {
		goto d
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[152]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+937076+e<<2+2812)))
	m.Env.X_Py_NewReference(m, f)
	a = m.M
	b = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
a:
	return 0
d:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[153])))
	g = m.Env.X_PyObject_GC_New(m, o)
	a = m.M
	if g != 0 {
		b = g
		goto e
	}
	goto a
	goto a
}
func Fn6928(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[155])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1560))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6933(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[157])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[157]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1596))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[158])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[159])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1812))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6968(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[160])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[161])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[161]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1848))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[163]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1956))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn6988(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[165]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+1992))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn6993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[167])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[167]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2028))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn7013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6923(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[169])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2172))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn6923(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[171])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[171]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2280))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn6923(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[173])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2352))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn7044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn6923(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[175])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+937076+g<<2)+2388))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn7098(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn7227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn7229(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7339(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn7394(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn7433(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[177])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[177]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+941220+g<<2)+876))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7517(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn7574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn7576(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7614(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn7615(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[179])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[179]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+942324+g<<2)+1072))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn7682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn7687(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7758(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn7760(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn7845(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn7800(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[181])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[181]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+943588+g<<2)+1132))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn7905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn7907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn7976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn7978(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn8019(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[183])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[183]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944804+g<<2)+1448))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn8039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn8019(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[185])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[185]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944804+g<<2)+1556))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8054(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn8019(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[187])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[187]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944804+g<<2)+1664))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn8091(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[188])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[189])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[189]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+944804+g<<2)+1916))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8139(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn8165(m *base.Module) {
	a := m.M
	var o, p, d, b, q, f, e, g, c, h, i, j, k, l, n, r int32
	var s, t int32
	o = m.Env.PyThreadState_Get(m)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(o)+92))
	d = p
a:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
		goto b
	}
	q = m.G5
	if b != q {
		goto c
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if f != 0 {
		d = f
		goto a
	}
	e = 0
	k = e
	l = e
	n = e
d:
	Fn7923(m, k)
	a = m.M
	Fn7923(m, l)
	a = m.M
	Fn7923(m, n)
	a = m.M
	r = m.G1
	s = m.G6
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	m.Env.PyErr_SetString(m, t, r+73810)
	a = m.M
	return
e:
	m.Env.PyErr_Restore(m, c, b, j)
	a = m.M
	return
c:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
g:
	i = m.G5
	j = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	if c != i {
		goto e
	}
	k = i
	l = b
	n = j
	goto d
}
func Fn8215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn8217(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn8295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8320(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, i, B, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[190])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[192])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[191])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = Fn8331(m)
	a = m.M
	if y < h {
		j = h
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[191])))
	i = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = Fn8195(m, i, c+12, -2147483647)
	a = m.M
	j = B
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[193])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[193])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
func Fn8369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn8371(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8461(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, i, B, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[194])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[196])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[195])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = Fn8487(m)
	a = m.M
	if y < h {
		j = h
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[195])))
	i = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = Fn8349(m, i, c+12, -2147483647)
	a = m.M
	j = B
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[197])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[197])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
func Fn8469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn8523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn8525(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8560(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[198])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn8561(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[199])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+948836+g<<2)+412))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn8642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn8644(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn8670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn8676(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[201])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[201]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+949332+g<<2)+1836))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8687(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn8676(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[203])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+949332+g<<2)+1908))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
func Fn8698(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn8676(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[205])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[205]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+949332+g<<2)+1980))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8700(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
func Fn8703(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn8676(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[207])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+949332+g<<2)+2016))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn8788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8965(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn8981(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn8983(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn9027(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+5529 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn9043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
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
	n = Fn9026(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[209])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[209]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[210])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn9058(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	n = Fn9026(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[212])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[212]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[213])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn9068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn9026(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[215])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[215]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[216])))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn9026(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[218])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[218]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[219])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[220])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[221])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[222])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[223])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[224])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[224]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[225])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[226])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[227])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[227]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[228])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[229])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[230])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[230]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[231])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn9113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[232])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[233])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[234])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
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
	n = Fn9026(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[236])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[236]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[237])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[238])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[239])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[239]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[240])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[241])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[242])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[243])))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn9178(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[244])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[245])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[245]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[246])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[247])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[248])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[248]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[249])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9193(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[250])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[251])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[252])))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9198(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[253])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[254])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[254]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[255])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9203(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[256])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[257])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+952004+g<<2)+uint32(_consts[258])))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn9316(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn9323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49821
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+122880, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn9593(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn9595(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn9703(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49821
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+122880, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn9732(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn9741(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn9916(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, x, R, y, z, i, b, S, T, U, V, A, W, B int32
	var j, C, D, k, E, X, F, l, G, Y, d, H, n, o, I, Z int32
	var J, p, c, aa, ab, ac, f, q, K, r, L, ad, N, s, O, ae int32
	var P, e, t, af, u, Q, v int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 1 {
		v = w
		goto d
	}
	h = l1 + 16
	x = g
k:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto e
	}
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto k
	}
	z = g
	i = l1 + 16
l:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < A {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto h
	}
	B = 1
	if l0 == b {
		d = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D < 1 {
		d = C
		goto b
	}
	k = j + 16
	E = D
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == b {
		goto o
	}
	F = E + -1
	if F == 0 {
		d = C
		goto b
	}
	k = k + 4
	E = F
	goto n
d:
	return v
e:
	v = 1
	goto d
g:
	if u != 0 {
		goto e
	}
	Q = z + -1
	if Q == 0 {
		v = w
		goto d
	}
	z = Q
	i = i + 4
	goto l
f:
	af = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	u = af
	goto g
h:
	if A&67108864 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= n {
		goto p
	}
	t = 0
i:
	u = t
	goto g
j:
	u = H
	goto g
b:
	H = d
	goto j
m:
	l = l0
q:
	if l == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if G != b {
		l = G
		goto q
	}
	d = B
	goto b
o:
	H = 1
	goto j
r:
	Y = m.G14
	d = base.B2i32(b == Y)
	goto b
p:
	o = b + 16
	I = n
s:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == Z {
		goto t
	}
	J = I + -1
	if J != 0 {
		o = o + 4
		I = J
		goto s
	}
	p = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+p<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if -1 < ab {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ac&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K < 1 {
		goto a
	}
	r = q + 16
	L = K
w:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad == c {
		e = f
		goto c
	}
	N = L + -1
	if N == 0 {
		goto a
	}
	r = r + 4
	L = N
	goto w
t:
	t = 1
	goto i
c:
	t = e
	goto i
x:
	e = 0
	goto c
a:
	P = p + 1
	if P != n {
		p = P
		goto u
	}
	goto x
v:
	s = l0
y:
	if s == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if O != c {
		s = O
		goto y
	}
	e = f
	goto c
z:
	ae = m.G14
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn10041(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn10092(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[259])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[260])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[260]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1428))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[261])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[262])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[262]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1644))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn10137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[264])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1752))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[265])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[266])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1896))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10162(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[267])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[268])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+961508+g<<2)+1932))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10214(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn10220(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10476(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn10478(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn10523(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[269])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10518(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[270])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[270]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+964452+g<<2)+936))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[271])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn10518(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[272])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[272]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+964452+g<<2)+972))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn10600(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10616(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, i, B, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[273])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[275])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[274])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = Fn10619(m)
	a = m.M
	if y < h {
		j = h
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[274])))
	i = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = Fn10456(m, i, c+12, -2147483647)
	a = m.M
	j = B
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[276])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[276])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
func Fn10655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn10657(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn10735(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn10747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn10816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn10818(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn10852(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+6669 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn10875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[277])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[278])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+2864))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[279])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[280])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[280]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+2900))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[281])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[282])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[282]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+2936))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10890(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[283])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[284])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+2972))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[285])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[286])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[286]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+3008))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[287])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[288])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[288]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+3044))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[289])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[290])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[290]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+3080))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[291])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[292])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[292]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+966420+g<<2)+3152))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn10976(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn11120(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn11259(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn11350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn11352(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn11403(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[293])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11393(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[294])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[294]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971876+g<<2)+1080))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn11413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[295])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11393(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[296])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[296]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971876+g<<2)+1152))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn11418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[297])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11393(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[298])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971876+g<<2)+1188))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn11423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[299])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn11393(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[300])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[300]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+971876+g<<2)+1224))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn11492(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn11504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49821
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+122880, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn11543(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn11545(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn11596(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[301])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[302])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[302]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+973220+g<<2)+772))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn11647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn11706(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn11718(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn11720(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn11766(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[303])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[304])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[304]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2132))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn11786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[305])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[306])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[306]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2276))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn11796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[307])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[308])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[308]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2348))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn11805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[309])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[310])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[310]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2420))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn11816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[311])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[312])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[312]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2492))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn11822(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[313])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[314])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[314]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+974084+g<<2)+2528))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn11901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn11963(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49821
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+122880, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn11999(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn12001(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn12038(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[315])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn12039(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[316])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[316]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+976772+g<<2)+304))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn12112(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn12114(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn12157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[317])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn12152(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[318])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[318]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+977156+g<<2)+756))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn12315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn12320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn12462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn12464(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn12525(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[319])))
	if l0 != k {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+86)))
	if l&16 == 0 {
		goto b
	}
a:
	n = Fn12505(m, l0, l1, l2, l3)
	a = m.M
	return n
b:
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[320])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 44 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[320]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+979556+g<<2)+2632))
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn12571(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn12583(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn12598(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, c, d, l, g, h, i, n, o, p, q, j, r, s int32
	var t, u, e int32
	_, _ = l, t
	k = m.G0
	b = k - 16
	m.G0 = b
	f = -1
	c = m.Env.PyDict_Size(m, l1)
	a = m.M
	if uint32(c+f) <= 4294967293 {
		goto d
	}
	e = c
a:
	m.G0 = b + 16
	return e
d:
	d = m.Env.PyDict_Size(m, l0)
	a = m.M
	if d == -1 {
		e = f
		goto a
	}
	if d < 1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = base.B2i32(c < d)
	if c < d {
		goto e
	}
	g = l1
f:
	if c < d {
		goto g
	}
	h = l0
c:
	i = 0
	n = m.Env.PyDict_Next(m, h, b+8, b+12, i)
	a = m.M
	if n == i {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = m.Env.PyDict_Contains(m, g, o)
	a = m.M
	if p == 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 49821
	r = m.G10
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_Format(m, s, j+122880, b)
	a = m.M
	e = f
	goto a
b:
	u = m.Env.PyDict_Update(m, l0, l1)
	a = m.M
	e = u
	goto a
e:
	g = l0
	goto f
g:
	h = l1
	goto c
}
func Fn12630(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, f, c, d, g, h, q, i, j, r, s int32
	var e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = m.G83
	if b == k {
		goto a
	}
	l = m.G85
	if b == l {
		goto a
	}
	n = m.G81
	if b == n {
		goto a
	}
	o = m.G76
	if b == o {
		goto a
	}
	p = m.G84
	if b != p {
		goto c
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l1
	d = 0
	if c == d {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		e = d
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
b:
	return e
c:
	q = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[321])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j != 0 {
		r = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, l1)
		a = m.M
		return r
	}
	s = m.Env.PyObject_SetAttr(m, l0, i, l1)
	a = m.M
	e = s
	goto b
}
func Fn12705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&30 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn12710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, p, b, e, f, g, q, r, s, t, u, v, h, i, c, j int32
	var w int32
	var x, y, k, d, l, n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G36
	if o != p {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b&1 == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < e {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e + 1
	return l0
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f != 0 {
		goto e
	}
	c = i
f:
	j = base.I32_div_s(c, l2)
	w = m.Env.PyLong_FromLong(m, j-base.B2i32(c < j*l2))
	a = m.M
	return w
a:
	return h
b:
	v = m.Env.PyNumber_FloorDivide(m, l0, l1)
	a = m.M
	h = v
	goto a
c:
	f = b & 2
	g = int32(uint32(b) >> 3)
	if g == 1 {
		goto d
	}
	if g != 2 {
		goto g
	}
	x = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+16)))
	y = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	k = x<<30 | y
	if f != 0 {
		goto h
	}
	d = k
i:
	l = base.I64_extend_i32_u(l2)
	n = base.I64_div_s(d, l)
	q = m.Env.PyLong_FromLongLong(m, n-base.I64_extend_i32_u(base.B2i32(d < n*l)))
	a = m.M
	return q
g:
	r = m.G36
	s = *(*int32)(unsafe.Add(a, uint32(r)+48))
	t = *(*int32)(unsafe.Add(a, uint32(s)+116))
	u = m.T0[t].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return u
h:
	d = 0 - k
	goto i
e:
	c = 0 - i
	goto f
}
func Fn12723(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+7837 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn12761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, x, R, y, z, i, b, S, T, U, V, A, W, B int32
	var j, C, D, k, E, X, F, l, G, Y, d, H, n, o, I, Z int32
	var J, p, c, aa, ab, ac, f, q, K, r, L, ad, N, s, O, ae int32
	var P, e, t, af, u, Q, v int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 1 {
		v = w
		goto d
	}
	h = l1 + 16
	x = g
k:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto e
	}
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto k
	}
	z = g
	i = l1 + 16
l:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < A {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto h
	}
	B = 1
	if l0 == b {
		d = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D < 1 {
		d = C
		goto b
	}
	k = j + 16
	E = D
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == b {
		goto o
	}
	F = E + -1
	if F == 0 {
		d = C
		goto b
	}
	k = k + 4
	E = F
	goto n
d:
	return v
e:
	v = 1
	goto d
g:
	if u != 0 {
		goto e
	}
	Q = z + -1
	if Q == 0 {
		v = w
		goto d
	}
	z = Q
	i = i + 4
	goto l
f:
	af = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	u = af
	goto g
h:
	if A&67108864 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= n {
		goto p
	}
	t = 0
i:
	u = t
	goto g
j:
	u = H
	goto g
b:
	H = d
	goto j
m:
	l = l0
q:
	if l == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if G != b {
		l = G
		goto q
	}
	d = B
	goto b
o:
	H = 1
	goto j
r:
	Y = m.G14
	d = base.B2i32(b == Y)
	goto b
p:
	o = b + 16
	I = n
s:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == Z {
		goto t
	}
	J = I + -1
	if J != 0 {
		o = o + 4
		I = J
		goto s
	}
	p = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+p<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if -1 < ab {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ac&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K < 1 {
		goto a
	}
	r = q + 16
	L = K
w:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad == c {
		e = f
		goto c
	}
	N = L + -1
	if N == 0 {
		goto a
	}
	r = r + 4
	L = N
	goto w
t:
	t = 1
	goto i
c:
	t = e
	goto i
x:
	e = 0
	goto c
a:
	P = p + 1
	if P != n {
		p = P
		goto u
	}
	goto x
v:
	s = l0
y:
	if s == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if O != c {
		s = O
		goto y
	}
	e = f
	goto c
z:
	ae = m.G14
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn12804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn12836(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, x, R, y, z, i, b, S, T, U, V, A, W, B int32
	var j, C, D, k, E, X, F, l, G, Y, d, H, n, o, I, Z int32
	var J, p, c, aa, ab, ac, f, q, K, r, L, ad, N, s, O, ae int32
	var P, e, t, af, u, Q, v int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 1 {
		v = w
		goto d
	}
	h = l1 + 16
	x = g
k:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto e
	}
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto k
	}
	z = g
	i = l1 + 16
l:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < A {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto h
	}
	B = 1
	if l0 == b {
		d = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D < 1 {
		d = C
		goto b
	}
	k = j + 16
	E = D
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == b {
		goto o
	}
	F = E + -1
	if F == 0 {
		d = C
		goto b
	}
	k = k + 4
	E = F
	goto n
d:
	return v
e:
	v = 1
	goto d
g:
	if u != 0 {
		goto e
	}
	Q = z + -1
	if Q == 0 {
		v = w
		goto d
	}
	z = Q
	i = i + 4
	goto l
f:
	af = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	u = af
	goto g
h:
	if A&67108864 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= n {
		goto p
	}
	t = 0
i:
	u = t
	goto g
j:
	u = H
	goto g
b:
	H = d
	goto j
m:
	l = l0
q:
	if l == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if G != b {
		l = G
		goto q
	}
	d = B
	goto b
o:
	H = 1
	goto j
r:
	Y = m.G14
	d = base.B2i32(b == Y)
	goto b
p:
	o = b + 16
	I = n
s:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == Z {
		goto t
	}
	J = I + -1
	if J != 0 {
		o = o + 4
		I = J
		goto s
	}
	p = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+p<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if -1 < ab {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ac&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K < 1 {
		goto a
	}
	r = q + 16
	L = K
w:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad == c {
		e = f
		goto c
	}
	N = L + -1
	if N == 0 {
		goto a
	}
	r = r + 4
	L = N
	goto w
t:
	t = 1
	goto i
c:
	t = e
	goto i
x:
	e = 0
	goto c
a:
	P = p + 1
	if P != n {
		p = P
		goto u
	}
	goto x
v:
	s = l0
y:
	if s == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if O != c {
		s = O
		goto y
	}
	e = f
	goto c
z:
	ae = m.G14
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn12964(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, x, R, y, z, i, b, S, T, U, V, A, W, B int32
	var j, C, D, k, E, X, F, l, G, Y, d, H, n, o, I, Z int32
	var J, p, c, aa, ab, ac, f, q, K, r, L, ad, N, s, O, ae int32
	var P, e, t, af, u, Q, v int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 1 {
		v = w
		goto d
	}
	h = l1 + 16
	x = g
k:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto e
	}
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto k
	}
	z = g
	i = l1 + 16
l:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < A {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto h
	}
	B = 1
	if l0 == b {
		d = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D < 1 {
		d = C
		goto b
	}
	k = j + 16
	E = D
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == b {
		goto o
	}
	F = E + -1
	if F == 0 {
		d = C
		goto b
	}
	k = k + 4
	E = F
	goto n
d:
	return v
e:
	v = 1
	goto d
g:
	if u != 0 {
		goto e
	}
	Q = z + -1
	if Q == 0 {
		v = w
		goto d
	}
	z = Q
	i = i + 4
	goto l
f:
	af = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	u = af
	goto g
h:
	if A&67108864 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= n {
		goto p
	}
	t = 0
i:
	u = t
	goto g
j:
	u = H
	goto g
b:
	H = d
	goto j
m:
	l = l0
q:
	if l == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if G != b {
		l = G
		goto q
	}
	d = B
	goto b
o:
	H = 1
	goto j
r:
	Y = m.G14
	d = base.B2i32(b == Y)
	goto b
p:
	o = b + 16
	I = n
s:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == Z {
		goto t
	}
	J = I + -1
	if J != 0 {
		o = o + 4
		I = J
		goto s
	}
	p = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+p<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if -1 < ab {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ac&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K < 1 {
		goto a
	}
	r = q + 16
	L = K
w:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad == c {
		e = f
		goto c
	}
	N = L + -1
	if N == 0 {
		goto a
	}
	r = r + 4
	L = N
	goto w
t:
	t = 1
	goto i
c:
	t = e
	goto i
x:
	e = 0
	goto c
a:
	P = p + 1
	if P != n {
		p = P
		goto u
	}
	goto x
v:
	s = l0
y:
	if s == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if O != c {
		s = O
		goto y
	}
	e = f
	goto c
z:
	ae = m.G14
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn13217(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, b, g, o, p, q, h, d, i, j, r, e, f, k, l, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	p = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, o, l2, b+12)
	a = m.M
	if p != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		e = Fn13219(m, l0, r, l3)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == 0 {
			c = e
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < k {
				c = e
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = l
				if l != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = q
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn13256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[322])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[323])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[323]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1624))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn13261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, c, r, h, i int32
	var d int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[324])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[325])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 28 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[325]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1660))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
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
func Fn13266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[326])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[327])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 48 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[327]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1696))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn13282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[328])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[329])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 40 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[329]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1804))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn13287(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[330])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[331])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[331]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+985620+g<<2)+1840))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn13367(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, B, i, C, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[332])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[334])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[333])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = m.G1
	z = Fn13373(m, y+985776)
	a = m.M
	if z < h {
		j = h
		goto h
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[333])))
	i = B
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	C = Fn13193(m, i, c+12, -2147483647)
	a = m.M
	j = C
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[335])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[335])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
func Fn13392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn13435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn13455(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, l, n, o, b, d, e, c, f, g, p, q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+196))
	if i == 0 {
		goto a
	}
	j = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if j != 0 {
		goto a
	}
	k = m.G2
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if n != k+8214 {
		goto a
	}
	o = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if o != 0 {
		goto d
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto c
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+160))
	m.T0[q].(func(*base.Module, int32))(m, l0)
	a = m.M
d:
	return
}
func Fn13502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, x, R, y, z, i, b, S, T, U, V, A, W, B int32
	var j, C, D, k, E, X, F, l, G, Y, d, H, n, o, I, Z int32
	var J, p, c, aa, ab, ac, f, q, K, r, L, ad, N, s, O, ae int32
	var P, e, t, af, u, Q, v int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 1 {
		v = w
		goto d
	}
	h = l1 + 16
	x = g
k:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto e
	}
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto k
	}
	z = g
	i = l1 + 16
l:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < A {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto h
	}
	B = 1
	if l0 == b {
		d = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D < 1 {
		d = C
		goto b
	}
	k = j + 16
	E = D
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == b {
		goto o
	}
	F = E + -1
	if F == 0 {
		d = C
		goto b
	}
	k = k + 4
	E = F
	goto n
d:
	return v
e:
	v = 1
	goto d
g:
	if u != 0 {
		goto e
	}
	Q = z + -1
	if Q == 0 {
		v = w
		goto d
	}
	z = Q
	i = i + 4
	goto l
f:
	af = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	u = af
	goto g
h:
	if A&67108864 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= n {
		goto p
	}
	t = 0
i:
	u = t
	goto g
j:
	u = H
	goto g
b:
	H = d
	goto j
m:
	l = l0
q:
	if l == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if G != b {
		l = G
		goto q
	}
	d = B
	goto b
o:
	H = 1
	goto j
r:
	Y = m.G14
	d = base.B2i32(b == Y)
	goto b
p:
	o = b + 16
	I = n
s:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == Z {
		goto t
	}
	J = I + -1
	if J != 0 {
		o = o + 4
		I = J
		goto s
	}
	p = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+p<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if -1 < ab {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ac&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K < 1 {
		goto a
	}
	r = q + 16
	L = K
w:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad == c {
		e = f
		goto c
	}
	N = L + -1
	if N == 0 {
		goto a
	}
	r = r + 4
	L = N
	goto w
t:
	t = 1
	goto i
c:
	t = e
	goto i
x:
	e = 0
	goto c
a:
	P = p + 1
	if P != n {
		p = P
		goto u
	}
	goto x
v:
	s = l0
y:
	if s == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if O != c {
		s = O
		goto y
	}
	e = f
	goto c
z:
	ae = m.G14
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn13627(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, x, R, y, z, i, b, S, T, U, V, A, W, B int32
	var j, C, D, k, E, X, F, l, G, Y, d, H, n, o, I, Z int32
	var J, p, c, aa, ab, ac, f, q, K, r, L, ad, N, s, O, ae int32
	var P, e, t, af, u, Q, v int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 1 {
		v = w
		goto d
	}
	h = l1 + 16
	x = g
k:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto e
	}
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto k
	}
	z = g
	i = l1 + 16
l:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < A {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto h
	}
	B = 1
	if l0 == b {
		d = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D < 1 {
		d = C
		goto b
	}
	k = j + 16
	E = D
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == b {
		goto o
	}
	F = E + -1
	if F == 0 {
		d = C
		goto b
	}
	k = k + 4
	E = F
	goto n
d:
	return v
e:
	v = 1
	goto d
g:
	if u != 0 {
		goto e
	}
	Q = z + -1
	if Q == 0 {
		v = w
		goto d
	}
	z = Q
	i = i + 4
	goto l
f:
	af = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	u = af
	goto g
h:
	if A&67108864 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= n {
		goto p
	}
	t = 0
i:
	u = t
	goto g
j:
	u = H
	goto g
b:
	H = d
	goto j
m:
	l = l0
q:
	if l == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if G != b {
		l = G
		goto q
	}
	d = B
	goto b
o:
	H = 1
	goto j
r:
	Y = m.G14
	d = base.B2i32(b == Y)
	goto b
p:
	o = b + 16
	I = n
s:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == Z {
		goto t
	}
	J = I + -1
	if J != 0 {
		o = o + 4
		I = J
		goto s
	}
	p = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+p<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if -1 < ab {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ac&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K < 1 {
		goto a
	}
	r = q + 16
	L = K
w:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad == c {
		e = f
		goto c
	}
	N = L + -1
	if N == 0 {
		goto a
	}
	r = r + 4
	L = N
	goto w
t:
	t = 1
	goto i
c:
	t = e
	goto i
x:
	e = 0
	goto c
a:
	P = p + 1
	if P != n {
		p = P
		goto u
	}
	goto x
v:
	s = l0
y:
	if s == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if O != c {
		s = O
		goto y
	}
	e = f
	goto c
z:
	ae = m.G14
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn13644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn13651(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, c, p, d, e, q, r, f, g, h, i int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[336])))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = m.Env.PyDict_SetItem(m, b, k, n)
	a = m.M
	if o < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	p = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[337])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[337])))
	f = r
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	return c
a:
	i = m.G1
	Fn13657(m, i+103431, 65, i+1691)
	a = m.M
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn13655(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, j, k, l, n, o, c, p, d, e, q, r, f, g, h, i int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto a
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[338])))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	n = *(*int32)(unsafe.Add(a, uint32(l)+8))
	o = m.Env.PyDict_SetItem(m, b, k, n)
	a = m.M
	if o < 0 {
		goto b
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto b
	}
	p = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[339])))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		f = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[339])))
	f = r
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	return c
a:
	i = m.G1
	Fn13657(m, i+103431, 241, i+1691)
	a = m.M
	return 0
b:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn13735(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, g, h, x, R, y, z, i, b, S, T, U, V, A, W, B int32
	var j, C, D, k, E, X, F, l, G, Y, d, H, n, o, I, Z int32
	var J, p, c, aa, ab, ac, f, q, K, r, L, ad, N, s, O, ae int32
	var P, e, t, af, u, Q, v int32
	w = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g < 1 {
		v = w
		goto d
	}
	h = l1 + 16
	x = g
k:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto e
	}
	y = x + -1
	if y != 0 {
		h = h + 4
		x = y
		goto k
	}
	z = g
	i = l1 + 16
l:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto f
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto f
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < A {
		goto h
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto h
	}
	B = 1
	if l0 == b {
		d = B
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto m
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if D < 1 {
		d = C
		goto b
	}
	k = j + 16
	E = D
n:
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == b {
		goto o
	}
	F = E + -1
	if F == 0 {
		d = C
		goto b
	}
	k = k + 4
	E = F
	goto n
d:
	return v
e:
	v = 1
	goto d
g:
	if u != 0 {
		goto e
	}
	Q = z + -1
	if Q == 0 {
		v = w
		goto d
	}
	z = Q
	i = i + 4
	goto l
f:
	af = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	u = af
	goto g
h:
	if A&67108864 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= n {
		goto p
	}
	t = 0
i:
	u = t
	goto g
j:
	u = H
	goto g
b:
	H = d
	goto j
m:
	l = l0
q:
	if l == 0 {
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)+128))
	if G != b {
		l = G
		goto q
	}
	d = B
	goto b
o:
	H = 1
	goto j
r:
	Y = m.G14
	d = base.B2i32(b == Y)
	goto b
p:
	o = b + 16
	I = n
s:
	Z = *(*int32)(unsafe.Add(a, uint32(o)))
	if l0 == Z {
		goto t
	}
	J = I + -1
	if J != 0 {
		o = o + 4
		I = J
		goto s
	}
	p = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+p<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	if -1 < ab {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ac&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if q == 0 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if K < 1 {
		goto a
	}
	r = q + 16
	L = K
w:
	ad = *(*int32)(unsafe.Add(a, uint32(r)))
	if ad == c {
		e = f
		goto c
	}
	N = L + -1
	if N == 0 {
		goto a
	}
	r = r + 4
	L = N
	goto w
t:
	t = 1
	goto i
c:
	t = e
	goto i
x:
	e = 0
	goto c
a:
	P = p + 1
	if P != n {
		p = P
		goto u
	}
	goto x
v:
	s = l0
y:
	if s == 0 {
		goto z
	}
	O = *(*int32)(unsafe.Add(a, uint32(s)+128))
	if O != c {
		s = O
		goto y
	}
	e = f
	goto c
z:
	ae = m.G14
	if c == ae {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn13797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, e, o, b, f, g, h, i, j, d, k, l, n int32
	c = m.Env.PyList_New(m, l1)
	a = m.M
	if c == 0 {
		goto a
	}
	if l1 == 0 {
		goto a
	}
	e = l1 << 2
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, o, l0, e)
b:
	if l1 == 1 {
		k = 0
		goto c
	}
	b = l0
	f = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
f:
	d = f + 2
	if l1&14 != d {
		b = b + 8
		f = d
		goto d
	}
	if l1&1 == 0 {
		goto a
	}
	k = d
c:
	l = *(*int32)(unsafe.Add(a, uint32(l0+k<<2)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < n {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
a:
	return c
}
func Fn13824(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, b, g, p, q, r, h, d, i, j, s, k, e, f, l, n int32
	var c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	g = 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	q = m.T0[l1].(func(*base.Module, int32, int32, int32) int32)(m, p, l2, b+12)
	a = m.M
	if q != g {
		h = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = h
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		if d == h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = 0
		e = Fn13826(m, l0, s, l3, k)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if f == k {
			c = e
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < l {
				c = e
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = n
				if n != 0 {
					c = e
				} else {
					m.Env.X_Py_Dealloc(m, f)
					a = m.M
					c = e
				}
			}
		}
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		*(*int32)(unsafe.Add(a, uint32(l3))) = r
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn13870(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, c, d, e, f, n, o, g, b, h, i int32
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if j != 0 {
		goto c
	}
	k = Fn13867(m, l0)
	a = m.M
	if k != 0 {
		goto a
	}
c:
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[340])))
	if c == 0 {
		goto d
	}
	d = m.G1
	e = c + -1
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[340]))) = e
	f = *(*int32)(unsafe.Add(a, uint32(d+989924+e<<2+3248)))
	m.Env.X_Py_NewReference(m, f)
	a = m.M
	b = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
a:
	return 0
d:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[341])))
	g = m.Env.X_PyObject_GC_New(m, o)
	a = m.M
	if g != 0 {
		b = g
		goto e
	}
	goto a
	goto a
}
func Fn13914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[342])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[343])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 36 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[343]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989924+g<<2)+2068))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn14005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, l, n, o, e, p, f, g, b, q, d, r, h, i int32
	var c int64
	_ = q
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[344])))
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
	e = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[345])))
	if e < 1 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == 32 {
		f = m.G1
		g = e + -1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[345]))) = g
		b = *(*int32)(unsafe.Add(a, uint32(f+989924+g<<2)+2680))
		c = 0
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(b))) = c
		q = m.Env.PyObject_Init(m, b, l0)
		a = m.M
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
		return b
	}
c:
	d = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, d)
	a = m.M
	if h == d {
		i = d
		goto d
	}
	i = h
d:
	return i
}
func Fn14108(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, w, R, x, y, i, b, S, T, U, V, z, W, A, j int32
	var B, k, l, C, D, n, E, X, d, F, o, p, G, Y, H, q int32
	var c, Z, aa, ab, f, r, I, s, J, ac, K, t, L, ad, N, e int32
	var u, ae, v, O, P, Q int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(1 <= g) {
		return 0
	}
	h = l1 + 16
	w = g
j:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	if l0 == R {
		goto d
	}
	x = w + -1
	if x != 0 {
		h = h + 4
		w = x
		goto j
	}
	y = g
	i = l1 + 16
k:
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	if l0 == b {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if -1 < T {
		goto e
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if U&64 == 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = *(*int32)(unsafe.Add(a, uint32(V)+84))
	if -1 < z {
		goto f
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if W&64 == 0 {
		goto f
	}
	A = 1
	if l0 == b {
		d = A
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if j == 0 {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if 1 <= B {
		goto m
	}
	F = 0
n:
	v = F
g:
	if v != 0 {
		goto d
	}
	O = 0
	P = y + -1
	if P == O {
		Q = O
		goto h
	}
	y = P
	i = i + 4
	goto k
h:
	return Q
d:
	Q = 1
	goto h
e:
	ae = m.Env.PyErr_GivenExceptionMatches(m, l0, b)
	a = m.M
	v = ae
	goto g
f:
	if z&67108864 == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 <= o {
		goto o
	}
	u = 0
i:
	v = u
	goto g
b:
	F = d
	goto n
l:
	n = l0
p:
	if n == 0 {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(n)+128))
	if E != b {
		n = E
		goto p
	}
	d = A
	goto b
m:
	k = j + 16
	l = B + -1
r:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	D = base.B2i32(C == b)
	if C == b {
		d = D
		goto b
	}
	if l != 0 {
		k = k + 4
		l = l + -1
		goto r
	}
	d = D
	goto b
q:
	X = m.G14
	d = base.B2i32(b == X)
	goto b
o:
	p = b + 16
	G = o
s:
	Y = *(*int32)(unsafe.Add(a, uint32(p)))
	if l0 == Y {
		goto t
	}
	H = G + -1
	if H != 0 {
		p = p + 4
		G = H
		goto s
	}
	q = 0
u:
	c = *(*int32)(unsafe.Add(a, uint32(b+16+q<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+84))
	if -1 < aa {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if ab&64 == 0 {
		goto a
	}
	f = 1
	if l0 == c {
		e = f
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if r == 0 {
		goto v
	}
	I = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if I < 1 {
		goto a
	}
	s = r + 16
	J = I
w:
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if ac == c {
		e = f
		goto c
	}
	K = J + -1
	if K == 0 {
		goto a
	}
	s = s + 4
	J = K
	goto w
t:
	u = 1
	goto i
c:
	u = e
	goto i
x:
	e = 0
	goto c
a:
	N = q + 1
	if N != o {
		q = N
		goto u
	}
	goto x
v:
	t = l0
y:
	if t == 0 {
		goto z
	}
	L = *(*int32)(unsafe.Add(a, uint32(t)+128))
	if L != c {
		t = L
		goto y
	}
	e = f
	goto c
z:
	ad = m.G14
	if c == ad {
		e = f
		goto c
	}
	goto a
	goto a
}
func Fn14110(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, f, c, d, g, h, q, i, j, r, s int32
	var e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = m.G74
	if b == k {
		goto a
	}
	l = m.G75
	if b == l {
		goto a
	}
	n = m.G29
	if b == n {
		goto a
	}
	o = m.G70
	if b == o {
		goto a
	}
	p = m.G11
	if b != p {
		goto c
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	d = 0
	if c == d {
		e = d
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		e = d
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return 0
b:
	return e
c:
	q = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[346])))
	j = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if j != 0 {
		r = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, l0, i, l1)
		a = m.M
		return r
	}
	s = m.Env.PyObject_SetAttr(m, l0, i, l1)
	a = m.M
	e = s
	goto b
}
func Fn14111(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, q, r, g, h, i, d, j, c, k, e, l, n, o, p int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if b == 0 {
		goto c
	}
	r = m.G5
	if b != r {
		goto d
	}
c:
	g = 0
	if b == g {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
a:
	l = 0
	n = l
	o = g
	p = l
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	*(*int32)(unsafe.Add(a, uint32(l3))) = n
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c != 0 {
		goto g
	}
	e = 0
b:
	n = e
	o = b
	p = d
	goto e
g:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		e = c
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	e = c
	goto b
}
func Fn14132(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, n, f, o, e, p, q, r, s, t, u, v, w int32
	var c, x, g, h, y, z, A, i, B, j int32
	k = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[347])))
	if b == 0 {
		goto a
	}
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[349])))
	if d == 4 {
		goto b
	}
	switch d + -128 {
	case 0:
		goto c
	case 1:
		goto a
	case 2:
		goto d
	default:
	}
	switch d + -1 {
	case 0:
		goto e
	default:
	case 2:
		goto f
	}
a:
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[348])))
	if g != 0 {
		i = g
		goto g
	}
	h = 0
	y = Fn14135(m)
	a = m.M
	if y < h {
		j = h
		goto h
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[348])))
	i = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	B = Fn13804(m, i, c+12, -2147483647)
	a = m.M
	j = B
h:
	m.G0 = c + 16
	return j
e:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[350])))
	v = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, u)
	a = m.M
	return v
f:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[350])))
	s = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, r, 0)
	a = m.M
	return s
d:
	e = 0
	p = m.T0[b].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, e, e, e)
	a = m.M
	return p
c:
	f = 0
	o = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, f, f)
	a = m.M
	return o
b:
	n = m.T0[b].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	return n
}
