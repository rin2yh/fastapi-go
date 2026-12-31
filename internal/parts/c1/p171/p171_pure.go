//go:build !arm64 && !amd64

package p171

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p170"
	"unsafe"
)

func Fn262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G9
	if e == p {
		goto c
	}
	h = m.G10
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G11
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, d, l, n, o, b, p, q, c, e, g, h, i, r, s int32
	var t, u, v, f int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G27
	if j != k {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&1 == 0 {
		goto c
	}
	l = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	return l
b:
	return f
a:
	u = m.G5
	v = m.Env.PyNumber_Power(m, l0, l1, u)
	a = m.M
	f = v
	goto b
c:
	if d&2 != 0 {
		goto a
	}
	if 15 < uint32(d) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = n
e:
	if b < 0 {
		goto f
	}
	if 30 < uint32(b) {
		goto g
	}
	p = m.Env.PyLong_FromLong(m, int32(1)<<(uint(b)%32))
	a = m.M
	return p
d:
	o = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = o
	goto e
f:
	if b != -1 {
		goto a
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i == 0 {
		goto a
	}
	r = m.G20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_GivenExceptionMatches(m, i, s)
	a = m.M
	if t != 0 {
		goto h
	}
	return 0
g:
	if !(63 < uint32(b)) {
		q = m.Env.PyLong_FromUnsignedLongLong(m, int64(1)<<(uint(base.I64_extend_i32_u(b))%64))
		a = m.M
		return q
	}
	c = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if c == 0 {
		return 0
	}
	e = m.Env.PyNumber_Lshift(m, c, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		f = e
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return e
h:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn321(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+912244+d<<2+2944))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn349(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+14 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[1])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[1]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+912244+d<<2+3124))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
func Fn467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn662(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+212 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[2]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+916052+d<<2+736))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn712(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G27
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn715(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+78107)
	a = m.M
	return -1
f:
	A = Fn712(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, f, c, g, n, o, p, q, d, h, i, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G11
	if k != l {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= c {
		goto b
	}
	if c <= f>>1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n+c<<2))) = l1
a:
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, q, b+8, int32(-2147483646), int32(0))
	a = m.M
	if d != 0 {
		goto f
	}
	e = -1
	goto c
b:
	o = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	if 0 <= o {
		goto a
	}
	e = -1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[4])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G9
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G23
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn823(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+282 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+916916+d<<2)+uint32(_consts[6]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn830(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+284 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[7]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+916916+d<<2)+uint32(_consts[8]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn845(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+290 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[9]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+916916+d<<2)+uint32(_consts[10]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn850(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+292 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[11])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[11]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+916916+d<<2)+uint32(_consts[12]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn855(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+294 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[13])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+916916+d<<2)+uint32(_consts[14]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn875(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+302 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[15])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[15]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+916916+d<<2)+uint32(_consts[16]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn880(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+304 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[17])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[17]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+916916+d<<2)+uint32(_consts[18]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn885(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+306 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[19])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[19]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+916916+d<<2)+uint32(_consts[20]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn890(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+308 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[21])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[21]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+916916+d<<2)+uint32(_consts[22]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn939(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn1014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, f, i, j, p, g, d, q, r, h, k, l, s int32
	var t, u, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= o>>1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = e<<2 + -4
	if j == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, f, f+4, j)
	c = i
a:
	m.G0 = b + 16
	return c
b:
	p = m.G5
	if l1 != p {
		goto c
	}
	g = 0
	d = m.Env.PyLong_FromSsize_t(m, g)
	a = m.M
	if d == g {
		c = g
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = m.Env.PyObject_VectorcallMethod(m, r, b+8, int32(-2147483646), int32(0))
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = h
	goto a
c:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	u = m.Env.PyObject_VectorcallMethod(m, t, b+8, int32(-2147483646), int32(0))
	a = m.M
	c = u
	goto a
}
func Fn1026(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, f, c, g, n, o, p, q, d, h, i, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G11
	if k != l {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= c {
		goto b
	}
	if c <= f>>1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n+c<<2))) = l1
a:
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, q, b+8, int32(-2147483646), int32(0))
	a = m.M
	if d != 0 {
		goto f
	}
	e = -1
	goto c
b:
	o = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	if 0 <= o {
		goto a
	}
	e = -1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1039(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d float64
	var f, i, n, g, j, h, a, o, p, q, r, s, e, k, l, b int32
	d = *(*float64)(unsafe.Add(c, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	if 15 < uint32(f) {
		goto c
	}
	i = 1
	n = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if base.F64_ne(d, base.F64_convert_i32_s(n*(i-f&3))) != 0 {
		b = i
		goto a
	}
	return 0
a:
	return b
c:
	g = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		b = g
		goto a
	}
	j = f & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto d
	}
	h = 1
	if uint32(h) < uint32(j) {
		b = h
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = h
		goto a
	}
e:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	c = m.M
	if a != 0 {
		goto f
	}
	return -1
d:
	if j == 0 {
		b = g
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = g
		goto a
	}
	goto e
f:
	o = m.G26
	if a == o {
		goto b
	}
	p = m.G14
	if a == p {
		goto b
	}
	q = m.G5
	if a != q {
		goto g
	}
b:
	r = m.G26
	e = base.B2i32(a == r)
h:
	k = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < k {
		b = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(c, uint32(a))) = l
	if l != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	c = m.M
	b = e
	goto a
g:
	s = m.Env.PyObject_IsTrue(m, a)
	c = m.M
	e = s
	goto h
}
func Fn1067(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn948(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn1070(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn1074(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, k, h, a, l, n, o, p, q, d, i, j, e int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_eq(c, base.F64_convert_i32_s(k*(g-f&3))) != 0 {
		e = g
		goto b
	}
a:
	return 0
b:
	return e
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto a
	}
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto e
	}
	if 1 < uint32(h) {
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto a
	}
f:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto g
	}
	return -1
e:
	if h == 0 {
		goto a
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto f
g:
	l = m.G26
	if a == l {
		goto c
	}
	n = m.G14
	if a == n {
		goto c
	}
	o = m.G5
	if a != o {
		goto h
	}
c:
	p = m.G26
	d = base.B2i32(a == p)
i:
	i = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < i {
		e = d
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	if j != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	e = d
	goto b
h:
	q = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = q
	goto i
}
func Fn1256(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, f, c, g, n, o, p, q, d, h, i, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G11
	if k != l {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= c {
		goto b
	}
	if c <= f>>1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n+c<<2))) = l1
a:
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, q, b+8, int32(-2147483646), int32(0))
	a = m.M
	if d != 0 {
		goto f
	}
	e = -1
	goto c
b:
	o = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	if 0 <= o {
		goto a
	}
	e = -1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn1235(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn1279(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn1457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, q, d, e, f, g, h, i, j, k, l, n, o, p int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		c = l1 << 2
		if c == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(b)+12))
			base.MemoryCopy(m, q, l0, c)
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
					if l1 == 4 {
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
						n = *(*int32)(unsafe.Add(a, uint32(l)))
						if 1073741823 < n {
						} else {
							*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
						}
						if l1 == 5 {
						} else {
							o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							p = *(*int32)(unsafe.Add(a, uint32(o)))
							if 1073741823 < p {
							} else {
								*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn1713(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn1718(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn1717(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn2169(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn2168(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn2190(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn2183(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, f, i, j, p, g, d, q, r, h, k, l, s int32
	var t, u, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= o>>1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = e<<2 + -4
	if j == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, f, f+4, j)
	c = i
a:
	m.G0 = b + 16
	return c
b:
	p = m.G5
	if l1 != p {
		goto c
	}
	g = 0
	d = m.Env.PyLong_FromSsize_t(m, g)
	a = m.M
	if d == g {
		c = g
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = m.Env.PyObject_VectorcallMethod(m, r, b+8, int32(-2147483646), int32(0))
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = h
	goto a
c:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	u = m.Env.PyObject_VectorcallMethod(m, t, b+8, int32(-2147483646), int32(0))
	a = m.M
	c = u
	goto a
}
func Fn2225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn2261(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[27])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G9
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G23
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn2265(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, d, f, p, q, g, r, e, h, s, t, i, u, j, v int32
	var w, c, x, k, y, z, l, n int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	q = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = q
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(r)+12))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	i = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	u = m.G26
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j {
		goto d
	}
	v = m.G26
	*(*int32)(unsafe.Add(a, uint32(v))) = j + 1
d:
	w = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = w
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	x = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k {
		goto e
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = k + 1
e:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	return c
a:
	Fn2243(m, b)
	a = m.M
	l = 0
	Fn2243(m, l)
	a = m.M
	n = m.G1
	Fn2266(m, n+88169, 578, n+777)
	a = m.M
	return l
}
func Fn2315(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1103 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[28])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+931204+d<<2+1668))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn2387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn2435(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn2358(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn2437(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn2436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn2257(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+71789, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[29])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn2546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn2741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn2708(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn2743(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn2760(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn2803(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, e, o, f, i, j, p, g, d, q, r, h, k, l, s int32
	var t, u, c int32
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e <= o>>1 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + -1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = *(*int32)(unsafe.Add(a, uint32(f)))
	j = e<<2 + -4
	if j == 0 {
		c = i
		goto a
	}
	base.MemoryCopy(m, f, f+4, j)
	c = i
a:
	m.G0 = b + 16
	return c
b:
	p = m.G5
	if l1 != p {
		goto c
	}
	g = 0
	d = m.Env.PyLong_FromSsize_t(m, g)
	a = m.M
	if d == g {
		c = g
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	h = m.Env.PyObject_VectorcallMethod(m, r, b+8, int32(-2147483646), int32(0))
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = h
	goto a
c:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	u = m.Env.PyObject_VectorcallMethod(m, t, b+8, int32(-2147483646), int32(0))
	a = m.M
	c = u
	goto a
}
func Fn2831(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, q, d, e, f, g, h, i, j, k, l, n, o, p int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		c = l1 << 2
		if c == 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(b)+12))
			base.MemoryCopy(m, q, l0, c)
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
					if l1 == 4 {
					} else {
						l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
						n = *(*int32)(unsafe.Add(a, uint32(l)))
						if 1073741823 < n {
						} else {
							*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
						}
						if l1 == 5 {
						} else {
							o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
							p = *(*int32)(unsafe.Add(a, uint32(o)))
							if 1073741823 < p {
							} else {
								*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn3017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn3020(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn3019(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn3114(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1563 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[31])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+937716+d<<2+1428))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3166(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn3171(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d float64
	var f, i, n, g, j, h, a, o, p, q, r, s, e, k, l, b int32
	d = *(*float64)(unsafe.Add(c, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if 15 < uint32(f) {
		goto c
	}
	i = 1
	n = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if base.F64_ne(d, base.F64_convert_i32_s(n*(i-f&3))) != 0 {
		b = i
		goto a
	}
	return 0
a:
	return b
c:
	g = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		b = g
		goto a
	}
	j = f & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto d
	}
	h = 1
	if uint32(h) < uint32(j) {
		b = h
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = h
		goto a
	}
e:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	c = m.M
	if a != 0 {
		goto f
	}
	return -1
d:
	if j == 0 {
		b = g
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = g
		goto a
	}
	goto e
f:
	o = m.G26
	if a == o {
		goto b
	}
	p = m.G14
	if a == p {
		goto b
	}
	q = m.G5
	if a != q {
		goto g
	}
b:
	r = m.G26
	e = base.B2i32(a == r)
h:
	k = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < k {
		b = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(c, uint32(a))) = l
	if l != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	c = m.M
	b = e
	goto a
g:
	s = m.Env.PyObject_IsTrue(m, a)
	c = m.M
	e = s
	goto h
}
func Fn3187(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn3182(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn3190(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn3235(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn3305(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1656 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[32])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+939508+d<<2+708))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3350(m *base.Module, l0 int32) {
	a := m.M
	var f, o, b, g, p, q, r, h, i, s, t, d, j, u, c, k int32
	var v, w, x, e, l, n int32
	_ = x
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if p&4 == f {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+52))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 12283
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, k+107855, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	s = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if s == i {
		goto a
	}
	t = m.Env.PyDict_Next(m, l0, b+8, b+12, int32(0))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 1 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = u
	goto b
}
func Fn3401(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn3445(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1746 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[33])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+940532+d<<2+760))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3450(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1748 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[34])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[34]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+940532+d<<2+796))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3455(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1750 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[35])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[35]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+940532+d<<2+832))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3460(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1752 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[36]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+940532+d<<2+868))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3560(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn3651(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn3699(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn3561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn3548(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+71789, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[37])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn3675(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn3679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G9
	if e == p {
		goto b
	}
	h = m.G10
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G11
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn3874(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, d, i, j int32
	var s, t int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+1988 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
e:
	return
}
func Fn3935(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2010 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+943860+d<<2+2672))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn3990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn4183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, g, k, c, l, n, o, p, q, r, s, t, d int32
	var u, v, w, e, x, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	Fn4184(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	k = Fn4185(m, l0, g, l1, l2)
	a = m.M
	e = k
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	l = m.G5
	if l1 != l {
		goto c
	}
	n = m.Env.PyIter_Check(m, c)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = q
g:
	if d != 0 {
		goto h
	}
	u = Fn4186(m, l0, l2)
	a = m.M
	e = u
	goto b
f:
	w = Fn4187(m, l0, l1, l2, 0)
	a = m.M
	e = w
	goto b
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = m.Env.PyObject_VectorcallMethod(m, s, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	f = 1
	goto a
}
func Fn4396(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2323 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[40])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[40]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+948516+d<<2+728))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4403(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2325 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[41])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[41]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+948516+d<<2+764))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4408(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2327 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[42])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[42]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+948516+d<<2+800))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4451(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn4505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn4591(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn4590(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn4675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, g, k, c, l, n, o, p, q, r, s, t, d int32
	var u, v, w, e, x, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	Fn4676(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	k = Fn4677(m, l0, g, l1, l2)
	a = m.M
	e = k
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	l = m.G5
	if l1 != l {
		goto c
	}
	n = m.Env.PyIter_Check(m, c)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = q
g:
	if d != 0 {
		goto h
	}
	u = Fn4678(m, l0, l2)
	a = m.M
	e = u
	goto b
f:
	w = Fn4679(m, l0, l1, l2, 0)
	a = m.M
	e = w
	goto b
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = m.Env.PyObject_VectorcallMethod(m, s, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	f = 1
	goto a
}
func Fn4755(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2498 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[44]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+950452+d<<2+3572))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4770(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2504 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[45]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+950452+d<<2+3680))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4776(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	b = 0
a:
	return b
}
func Fn4829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	b = 0
a:
	return b
}
func Fn4853(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2536 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[46])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[46]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+950452+d<<2)+uint32(_consts[47]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4858(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2538 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[48]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+950452+d<<2)+uint32(_consts[49]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4863(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2540 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+950452+d<<2)+uint32(_consts[51]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4868(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2542 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[52])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[52]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+950452+d<<2)+uint32(_consts[53]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4873(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2544 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[54])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[54]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+950452+d<<2)+uint32(_consts[55]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4878(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2546 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[56])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[56]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+950452+d<<2)+uint32(_consts[57]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4883(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2548 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[58])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[58]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+950452+d<<2)+uint32(_consts[59]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn4943(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn4959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G9
	if e == p {
		goto b
	}
	h = m.G10
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l4))) = q
	if e == h {
		goto c
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l3))) = f
	if l2 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l2, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G11
	if j != t {
		goto f
	}
	b = c
	goto a
c:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn4973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn4965(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn4976(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn4974(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn4655(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+71789, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[60])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn4983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, f, c, g, n, o, p, q, d, h, i, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G11
	if k != l {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= c {
		goto b
	}
	if c <= f>>1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n+c<<2))) = l1
a:
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, q, b+8, int32(-2147483646), int32(0))
	a = m.M
	if d != 0 {
		goto f
	}
	e = -1
	goto c
b:
	o = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	if 0 <= o {
		goto a
	}
	e = -1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn5143(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G9
	if e == p {
		goto c
	}
	h = m.G10
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G11
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn5232(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2835 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[62])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[62]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+956516+d<<2+444))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5237(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+2837 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[63])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[63]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+956516+d<<2+480))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn5275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn5518(m *base.Module) int32 {
	a := m.M
	var l, b, c, n, o, f, d, p, q, g, e, r, s, h, i, t int32
	var j, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = f
	if f == 0 {
		goto a
	}
	d = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	g = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[69]))) = g
	if g == 0 {
		goto a
	}
	e = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = s
	h = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = h
	if h == 0 {
		goto a
	}
	i = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	j = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74]))) = j
	if j != 0 {
		k = 0
		goto b
	}
a:
	k = -1
b:
	m.G0 = b + 16
	return k
}
func Fn5617(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn5607(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+71789, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[75])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn5704(m *base.Module) int32 {
	a := m.M
	var j, c, e, k, f, l, g, n, o, p, q, r, s, b, d, t int32
	var h, i int32
	_, _ = l, r
	j = m.G0
	c = j - 16
	m.G0 = c
	e = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[76])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[77])))
	l = m.Env.PyObject_GetOptionalAttr(m, k, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[78]))) = d
		t = m.G11
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[79]))) = t
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[80]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[81]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[82]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[83]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[84]))) = b + 963068
		h = b + 962788
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[85]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[86]))) = b + 963092
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[87]))) = h
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[88]))) = b + 962576
		i = 0
	} else {
		n = m.Env.PyErr_Occurred(m)
		a = m.M
		if n != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			o = m.G1
			p = m.G17
			q = *(*int32)(unsafe.Add(a, uint32(p)))
			r = m.Env.PyErr_Format(m, q, o+78280, c)
			a = m.M
		}
		s = m.G1
		*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[83]))) = 0
		i = -1
	}
	m.G0 = c + 16
	return i
}
func Fn5714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, q, d, e, f, g, h, i, j, k, l, n, o, p int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, q, l0, c)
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
						if l1 == 4 {
						} else {
							l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
							n = *(*int32)(unsafe.Add(a, uint32(l)))
							if 1073741823 < n {
							} else {
								*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
							}
							if l1 == 5 {
							} else {
								o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
								p = *(*int32)(unsafe.Add(a, uint32(o)))
								if 1073741823 < p {
								} else {
									*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
								}
							}
						}
					}
				}
			}
		}
	}
	return b
}
func Fn5821(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn5858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn5839(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn5860(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn6259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn6682(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn6681(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn6260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn6235(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+71789, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[89])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn6273(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, g, k, c, l, n, o, p, q, r, s, t, d int32
	var u, v, w, e, x, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	Fn6274(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	k = Fn6275(m, l0, g, l1, l2)
	a = m.M
	e = k
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	l = m.G5
	if l1 != l {
		goto c
	}
	n = m.Env.PyIter_Check(m, c)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = q
g:
	if d != 0 {
		goto h
	}
	u = Fn6276(m, l0, l2)
	a = m.M
	e = u
	goto b
f:
	w = Fn6277(m, l0, l1, l2, 0)
	a = m.M
	e = w
	goto b
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[90])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = m.Env.PyObject_VectorcallMethod(m, s, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	f = 1
	goto a
}
func Fn6354(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, d, i, j int32
	var s, t int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3392 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto d
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+160))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
e:
	return
}
func Fn6413(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3414 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+965924+d<<2)+uint32(_consts[92]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6429(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3420 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[93])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[93]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+965924+d<<2)+uint32(_consts[94]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6492(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6536(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3462 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[95])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[95]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+965924+d<<2)+uint32(_consts[96]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6542(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	b = 0
a:
	return b
}
func Fn6631(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6645(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+3504 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[97])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[97]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+965924+d<<2)+uint32(_consts[98]))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn6695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn6737(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G9
	if e == p {
		goto c
	}
	h = m.G10
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G11
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn6789(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d float64
	var f, i, n, g, j, h, a, o, p, q, r, s, e, k, l, b int32
	d = *(*float64)(unsafe.Add(c, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	if 15 < uint32(f) {
		goto c
	}
	i = 1
	n = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if base.F64_ne(d, base.F64_convert_i32_s(n*(i-f&3))) != 0 {
		b = i
		goto a
	}
	return 0
a:
	return b
c:
	g = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		b = g
		goto a
	}
	j = f & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto d
	}
	h = 1
	if uint32(h) < uint32(j) {
		b = h
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = h
		goto a
	}
e:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	c = m.M
	if a != 0 {
		goto f
	}
	return -1
d:
	if j == 0 {
		b = g
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = g
		goto a
	}
	goto e
f:
	o = m.G26
	if a == o {
		goto b
	}
	p = m.G14
	if a == p {
		goto b
	}
	q = m.G5
	if a != q {
		goto g
	}
b:
	r = m.G26
	e = base.B2i32(a == r)
h:
	k = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < k {
		b = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(c, uint32(a))) = l
	if l != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	c = m.M
	b = e
	goto a
g:
	s = m.Env.PyObject_IsTrue(m, a)
	c = m.M
	e = s
	goto h
}
func Fn6921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, f, c, g, n, o, p, q, d, h, i, e int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = m.G11
	if k != l {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if f <= c {
		goto b
	}
	if c <= f>>1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(n+c<<2))) = l1
a:
	e = 0
c:
	m.G0 = b + 16
	return e
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	d = m.Env.PyObject_VectorcallMethod(m, q, b+8, int32(-2147483646), int32(0))
	a = m.M
	if d != 0 {
		goto f
	}
	e = -1
	goto c
b:
	o = m.Env.PyList_Append(m, l0, l1)
	a = m.M
	if 0 <= o {
		goto a
	}
	e = -1
	goto c
f:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn6986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[100])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn6983(m, k)
	a = m.M
	Fn6983(m, j)
	a = m.M
	Fn6983(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7119(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn7132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[101])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7130(m, k)
	a = m.M
	Fn7130(m, j)
	a = m.M
	Fn7130(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7270(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn7428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn7450(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[102])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7442(m, k)
	a = m.M
	Fn7442(m, j)
	a = m.M
	Fn7442(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7684(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[103])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn7681(m, k)
	a = m.M
	Fn7681(m, j)
	a = m.M
	Fn7681(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn7809(m *base.Module) int32 {
	a := m.M
	var i, c, e, j, f, k, g, l, n, o, p, q, r, b, d, h int32
	_, _ = k, q
	i = m.G0
	c = i - 16
	m.G0 = c
	e = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[104])))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
	k = m.Env.PyObject_GetOptionalAttr(m, j, f, c+12)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if g != 0 {
		b = m.G1
		d = m.G9
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))) = g
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))) = b + 982788
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))) = b + 982528
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))) = b + 982380
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))) = b + 982308
		h = 0
	} else {
		l = m.Env.PyErr_Occurred(m)
		a = m.M
		if l != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			n = m.G1
			o = m.G17
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			q = m.Env.PyErr_Format(m, p, n+78280, c)
			a = m.M
		}
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[110]))) = 0
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn7834(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn7957(m, l0, f)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn7956(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn7902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	b = 0
a:
	return b
}
func Fn7916(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4479 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[115])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[115]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+981204+d<<2+1948))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7921(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4481 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[116])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[116]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+981204+d<<2+1984))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn7975(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn8017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[117])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn8014(m, k)
	a = m.M
	Fn8014(m, j)
	a = m.M
	Fn8014(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn8033(m *base.Module) int32 {
	a := m.M
	var l, b, c, n, o, p, f, e, q, g, h, r, i, d, s, t int32
	var u, j, k int32
	var v int64
	l = m.G0
	b = l - 16
	m.G0 = b
	c = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	f = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = f
	if f == 0 {
		goto a
	}
	e = m.G1
	v = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = v
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	g = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[125])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	i = m.Env.PyTuple_FromArray(m, b+4, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[126]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[127])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	j = m.Env.PyTuple_FromArray(m, b+4, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[130]))) = j
	if j != 0 {
		k = 0
		goto b
	}
a:
	k = -1
b:
	m.G0 = b + 16
	return k
}
func Fn8091(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, g, b, h, o, i, p, q, r, s, c, t, j, k, l int32
	var y, z, n, u, A, B, C, D, d, v, e, f int32
	w = m.G5
	if l0 == w {
		goto c
	}
	x = m.G5
	if l1 == x {
		goto c
	}
	g = 0
	if l0 == l1 {
		f = g
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b != h {
		goto e
	}
	c = int32(uint32(b) >> 3)
f:
	if c == 0 {
		f = g
		goto a
	}
	if c == 1 {
		goto g
	}
	t = c<<2 + 8
	j = l0 + t
	k = l1 + t
	l = c
h:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	n = y - z
	if uint32(l) < 2 {
		d = n
		goto d
	}
	u = -4
	if n == 0 {
		j = j + u
		k = k + u
		l = l + -1
		goto h
	}
	d = n
d:
	if d == 0 {
		f = g
		goto a
	}
	if b&2 != 0 {
		goto i
	}
	v = d
j:
	e = v
b:
	return int32(uint32(e) >> 31)
a:
	return f
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = C - D
	goto d
c:
	A = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	B = Fn8097(m, A)
	a = m.M
	f = B
	goto a
e:
	o = 3
	i = b & o
	p = h & o
	if !(uint32(i) <= uint32(p)) {
		e = -1
		goto b
	}
	if !(uint32(p) <= uint32(i)) {
		e = 1
		goto b
	}
	q = 3
	r = int32(uint32(b) >> (uint(q) % 32))
	s = (r - int32(uint32(h)>>(uint(q)%32))) * (1 - i)
	if s != 0 {
		e = s
		goto b
	}
	c = r
	goto f
i:
	v = 0 - d
	goto j
}
func Fn8124(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[131])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn8121(m, k)
	a = m.M
	Fn8121(m, j)
	a = m.M
	Fn8121(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn8183(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, g, k, c, l, n, o, p, q, r, s, t, d int32
	var u, v, w, e, x, f int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j)
	if i == 0 {
		goto d
	}
	Fn8184(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	f = -1
a:
	m.G0 = b + 16
	return f
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		goto e
	}
	k = Fn8185(m, l0, g, l1, l2)
	a = m.M
	e = k
b:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(x)
	f = e
	goto a
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto f
	}
	l = m.G5
	if l1 != l {
		goto c
	}
	n = m.Env.PyIter_Check(m, c)
	a = m.M
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+112))
	q = m.T0[p].(func(*base.Module, int32) int32)(m, c)
	a = m.M
	d = q
g:
	if d != 0 {
		goto h
	}
	u = Fn8186(m, l0, l2)
	a = m.M
	e = u
	goto b
f:
	w = Fn8187(m, l0, l1, l2, 0)
	a = m.M
	e = w
	goto b
c:
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[132])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	t = m.Env.PyObject_VectorcallMethod(m, s, b+8, int32(-2147483646), int32(0))
	a = m.M
	d = t
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(v)
	f = 1
	goto a
}
func Fn8262(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4638 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[133])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[133]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+984276+d<<2+2652))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8298(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	b = 0
a:
	return b
}
func Fn8323(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4662 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[134])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[134]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+984276+d<<2+3084))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8334(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4666 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[135])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[135]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+984276+d<<2+3156))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8368(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4678 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[136])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[136]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+984276+d<<2+3372))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8428(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn8437(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, r, s, g, h, t, b, u, v int32
	var w, x, y, d, i, j, c int32
	k = m.G5
	if l1 != k {
		goto e
	}
	l = m.G5
	if l0 != l {
		goto b
	}
	return 1
a:
	return c
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto f
	}
	return -1
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = m.G25
	if e == n {
		goto b
	}
	o = m.G27
	if e != o {
		goto g
	}
	if l0 != l1 {
		goto b
	}
	return 1
g:
	p = m.G42
	if e != p {
		goto b
	}
	if l0 == l1 {
		return 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != q {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r != s {
		goto c
	}
	g = 1
	if f == g {
		c = g
		goto a
	}
	h = 16
	t = m.Env.Memcmp(m, l0+h, l1+h, f)
	a = m.M
	if t == 0 {
		c = g
		goto a
	}
c:
	return 0
f:
	u = m.G26
	if b == u {
		goto d
	}
	v = m.G14
	if b == v {
		goto d
	}
	w = m.G5
	if b != w {
		goto h
	}
d:
	x = m.G26
	d = base.B2i32(b == x)
i:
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
h:
	y = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	d = y
	goto i
}
func Fn8441(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G9
	if e == p {
		goto c
	}
	h = m.G10
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G11
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn8498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn8488(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn8501(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn8499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn8160(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+71789, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[137])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn8578(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+4907 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[138])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[138]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+988404+d<<2+628))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn8629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn8635(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn8643(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn8668(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[139])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G9
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G23
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn8743(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn8797(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, p, d, q, e, f, r, s, g, h, t, i, u, j, v, k int32
	var w, l, x, n int32
	var o, b, y float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = m.G25
	if c != p {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = q * (1 - d&3)
	if e != 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 1073741823 {
		goto f
	}
	return l1
c:
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	t = m.G39
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if t != i {
		n = i
		goto g
	}
	u = m.G39
	j = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < j {
		goto a
	}
	v = m.G39
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	if k != 0 {
		goto a
	}
	w = m.G39
	m.Env.X_Py_Dealloc(m, w)
	a = m.M
a:
	l = 0
	x = m.G1
	Fn8792(m, l0, l1, x+107193, l)
	a = m.M
	n = l
g:
	return n
b:
	y = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	s = m.Env.PyFloat_FromDouble(m, base.F64_add(b, y))
	a = m.M
	return s
e:
	b = base.F64_convert_i32_s(e)
	goto b
d:
	o = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(o, float64(-1)) != 0 {
		b = o
		goto b
	}
	r = m.Env.PyErr_Occurred(m)
	a = m.M
	if r == 0 {
		b = float64(-1)
		goto b
	}
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	return l1
}
func Fn8799(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, b, p, c, d, e, q, f, g, r, s, h, t, i int32
	var j, u, v, w, x, k int32
	l = m.G5
	if l0 == l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.G27
	if n != o {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(b) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = p * (1 - b&3)
	if c != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		k = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
b:
	return k
d:
	w = m.G5
	x = m.Env.PyNumber_Add(m, w, l1)
	a = m.M
	k = x
	goto b
a:
	v = Fn8797(m, l0, l1)
	a = m.M
	return v
c:
	t = m.G27
	i = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto a
	}
	u = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return u
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto g
	}
	return l0
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(e) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = q * (1 - e&3)
	if f != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 1073741823 {
		goto i
	}
	return l0
h:
	r = m.Env.PyLong_FromSsize_t(m, f+c)
	a = m.M
	return r
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	return l0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	return l0
}
func Fn8801(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, k, h, a, l, n, o, p, q, d, i, j, e int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	k = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_eq(c, base.F64_convert_i32_s(k*(g-f&3))) != 0 {
		e = g
		goto b
	}
a:
	return 0
b:
	return e
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto a
	}
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto e
	}
	if 1 < uint32(h) {
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto a
	}
f:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto g
	}
	return -1
e:
	if h == 0 {
		goto a
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto f
g:
	l = m.G26
	if a == l {
		goto c
	}
	n = m.G14
	if a == n {
		goto c
	}
	o = m.G5
	if a != o {
		goto h
	}
c:
	p = m.G26
	d = base.B2i32(a == p)
i:
	i = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < i {
		e = d
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	if j != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	e = d
	goto b
h:
	q = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = q
	goto i
}
func Fn8818(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, n, b, g, o, p, q, h, i, r, s, d, j, t, c, u int32
	var v, w, x, e, k, l int32
	_ = x
	f = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if o&4 == f {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)+52))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	h = m.T0[q].(func(*base.Module, int32, int32) int32)(m, l1, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	u = m.G1
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, u+107855, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	r = m.Env.PyArg_ValidateKeywordArguments(m, l1)
	a = m.M
	if r == i {
		goto a
	}
	s = m.Env.PyDict_Next(m, l1, b+8, b+12, int32(0))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s != 1 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = t
	goto b
}
func Fn8828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn8851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn8948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[140])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G9
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G23
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn9031(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5113 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[141])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[141]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+991316+d<<2+2688))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9056(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9066(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5125 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[142])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[142]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+991316+d<<2+2904))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9071(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5127 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[143])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[143]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+991316+d<<2+2940))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn9145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn9151(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9150(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn9177(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn9187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn9370(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9376(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9382(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn9460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn9498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn9488(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9500(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn9750(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn9724(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9757(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn9809(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn9985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn9983(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn9992(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn9991(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G27
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn9993(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+78107)
	a = m.M
	return -1
f:
	A = Fn9991(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn10001(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G9
	if e == p {
		goto c
	}
	h = m.G10
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G11
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn10008(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G27
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn10012(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+78107)
	a = m.M
	return -1
f:
	A = Fn10008(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn10026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[144])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G9
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G23
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn10103(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, e, p, h, q, f, i, c, j, r, s, k, t, g, l int32
	var n, u, b int32
	o = m.G0
	d = o - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = m.G9
	if e == p {
		goto c
	}
	h = m.G10
	q = base.B2i32(e == h)
	*(*int32)(unsafe.Add(a, uint32(l3))) = q
	if e == h {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	if l1 == f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	c = m.Env.PyObject_VectorcallMethod(m, l1, d+12, int32(-2147483647), i)
	a = m.M
	if c == i {
		b = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r = m.G13
	if j != r {
		goto e
	}
	b = c
a:
	m.G0 = d + 16
	return b
d:
	u = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	b = u
	goto a
e:
	t = m.G11
	if j != t {
		goto f
	}
	b = c
	goto a
b:
	s = m.Env.PyDict_Size(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto g
	}
	b = l0
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
f:
	g = m.Env.PyObject_GetIter(m, c)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = g
	goto a
}
func Fn10112(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, e, f, o, p, g, b, q, r, s, t, d, h, i, j int32
	var k, l int32
	c = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(n)+8))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		g = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = p
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[145])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto b
	}
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	return d
a:
	l = m.G1
	Fn10121(m, l+88244, 258, l+1036)
	a = m.M
	return 0
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn10175(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5764 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[146])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[146]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1018500+d<<2+2780))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10244(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, e, n, o, p, f, q, r, s, g, h, t, b, u, v int32
	var w, x, y, d, i, j, c int32
	k = m.G5
	if l1 != k {
		goto e
	}
	l = m.G5
	if l0 != l {
		goto b
	}
	return 1
a:
	return c
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto f
	}
	return -1
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = m.G25
	if e == n {
		goto b
	}
	o = m.G27
	if e != o {
		goto g
	}
	if l0 != l1 {
		goto b
	}
	return 1
g:
	p = m.G42
	if e != p {
		goto b
	}
	if l0 == l1 {
		return 1
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if f != q {
		goto c
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if r != s {
		goto c
	}
	g = 1
	if f == g {
		c = g
		goto a
	}
	h = 16
	t = m.Env.Memcmp(m, l0+h, l1+h, f)
	a = m.M
	if t == 0 {
		c = g
		goto a
	}
c:
	return 0
f:
	u = m.G26
	if b == u {
		goto d
	}
	v = m.G14
	if b == v {
		goto d
	}
	w = m.G5
	if b != w {
		goto h
	}
d:
	x = m.G26
	d = base.B2i32(b == x)
i:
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
h:
	y = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	d = y
	goto i
}
func Fn10254(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn10261(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d float64
	var f, i, n, g, j, h, a, o, p, q, r, s, e, k, l, b int32
	d = *(*float64)(unsafe.Add(c, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l1)+8))
	if 15 < uint32(f) {
		goto c
	}
	i = 1
	n = *(*int32)(unsafe.Add(c, uint32(l1)+12))
	if base.F64_ne(d, base.F64_convert_i32_s(n*(i-f&3))) != 0 {
		b = i
		goto a
	}
	return 0
a:
	return b
c:
	g = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		b = g
		goto a
	}
	j = f & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto d
	}
	h = 1
	if uint32(h) < uint32(j) {
		b = h
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = h
		goto a
	}
e:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	c = m.M
	if a != 0 {
		goto f
	}
	return -1
d:
	if j == 0 {
		b = g
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = g
		goto a
	}
	goto e
f:
	o = m.G26
	if a == o {
		goto b
	}
	p = m.G14
	if a == p {
		goto b
	}
	q = m.G5
	if a != q {
		goto g
	}
b:
	r = m.G26
	e = base.B2i32(a == r)
h:
	k = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < k {
		b = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(c, uint32(a))) = l
	if l != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	c = m.M
	b = e
	goto a
g:
	s = m.Env.PyObject_IsTrue(m, a)
	c = m.M
	e = s
	goto h
}
func Fn10266(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn10277(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn10301(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn10331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn10358(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn10336(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn10284(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn10359(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn10105(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+71789, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[147])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn10455(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+5910 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[148])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[148]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1021476+d<<2+1644))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10491(m *base.Module, l0 int32) {
	a := m.M
	var f, o, b, g, p, q, r, h, i, s, t, d, j, u, c, k int32
	var v, w, x, e, l, n int32
	_ = x
	f = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if p&4 == f {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)+52))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	h = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	c = h
b:
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 41355
	v = m.G16
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_Format(m, w, k+107855, b)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	m.G0 = b + 16
	return
c:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	s = m.Env.PyArg_ValidateKeywordArguments(m, l0)
	a = m.M
	if s == i {
		goto a
	}
	t = m.Env.PyDict_Next(m, l0, b+8, b+12, int32(0))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != 1 {
		c = d
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = u
	goto b
}
func Fn10501(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G27
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn10505(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+78107)
	a = m.M
	return -1
f:
	A = Fn10501(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn10510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn10500(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn10515(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn10554(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn10574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[149])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10560(m, k)
	a = m.M
	Fn10560(m, j)
	a = m.M
	Fn10560(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10633(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn10632(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn10640(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn10649(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[150])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn10643(m, k)
	a = m.M
	Fn10643(m, j)
	a = m.M
	Fn10643(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn10830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[151])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G9
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G23
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn10948(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6151 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[152])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[152]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1024708+d<<2+3832))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn10954(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6153 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[153])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[153]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1024708+d<<2+3868))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn11146(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn11092(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn11150(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn11147(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, o, p, q, r, s, d, t, u, g, v, w int32
	var x, y, z, h, e, i, j, c int32
	_, _ = s, z
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < l {
		g = f
		goto b
	}
	n = m.G8
	if l0 != n {
		goto c
	}
	o = m.G8
	p = m.Env.Py_GenericAlias(m, o, l1)
	a = m.M
	c = p
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	e = Fn10825(m, d, b+12, -2147483647, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		c = e
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, w+71789, b)
	a = m.M
	c = 0
	goto a
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[154])))
	s = m.Env.PyObject_GetOptionalAttr(m, l0, r, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		c = 0
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = u
	goto b
}
func Fn11199(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, e, c, f, j, g, k, r, l, h, n, s, b, t, u, v int32
	var w, d, o, p, x, y, z, A, i int32
	q = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[155])))
	if e == c {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+172))
	if f == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if j < 1 {
		goto b
	}
	g = f + 16
	k = j
e:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if r == c {
		goto a
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	g = g + 4
	k = l
	goto e
c:
	return i
b:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = m.G9
	if x != y {
		goto f
	}
	z = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	return z
a:
	b = m.Env.PyStaticMethod_New(m, l2)
	a = m.M
	if b != 0 {
		goto g
	}
	return -1
d:
	h = e
h:
	if h == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if n != c {
		h = n
		goto h
	}
	goto a
i:
	s = m.G23
	if c != s {
		goto b
	}
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G9
	if t != u {
		goto j
	}
	v = m.Env.PyDict_SetItem(m, l0, l1, b)
	a = m.M
	d = v
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		i = d
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		i = d
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return d
j:
	w = m.Env.PyObject_SetItem(m, l0, l1, b)
	a = m.M
	d = w
	goto k
f:
	A = m.Env.PyObject_SetItem(m, l0, l1, l2)
	a = m.M
	i = A
	goto c
}
func Fn11386(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, f, r, g, h, c, i, j, s, k, l, d, n, o, t int32
	var p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
	} else {
		r = m.G5
		*(*int32)(unsafe.Add(a, uint32(r))) = f + 1
	}
	if b == 0 {
	} else {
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
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < j {
	} else {
		s = m.G5
		*(*int32)(unsafe.Add(a, uint32(s))) = j + 1
	}
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n = m.G5
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = n
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < o {
	} else {
		t = m.G5
		*(*int32)(unsafe.Add(a, uint32(t))) = o + 1
	}
	if d == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	return 0
}
func Fn11467(m *base.Module, l0 int32) {
	a := m.M
	var k, l, n, o, p, q, r, b, e, f, c, g, h, s, i, d int32
	var t, j, u int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+196))
	if l == 0 {
		goto a
	}
	n = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if n != 0 {
		goto a
	}
	o = m.G2
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if q != o+6549 {
		goto a
	}
	r = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if r != 0 {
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
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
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
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
c:
	s = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[156])))
	if 7 < d {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if t != 16 {
		goto e
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[156]))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(j+1030644+d<<2+444))) = l0
	return
d:
	return
e:
	u = *(*int32)(unsafe.Add(a, uint32(i)+160))
	m.T0[u].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto d
}
func Fn11646(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn11843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[157])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn11840(m, k)
	a = m.M
	Fn11840(m, j)
	a = m.M
	Fn11840(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn11887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, d, l, n, o, b, p, q, c, e, g, h, i, r, s int32
	var t, u, v, f int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = m.G27
	if j != k {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&1 == 0 {
		goto c
	}
	l = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	return l
b:
	return f
a:
	u = m.G5
	v = m.Env.PyNumber_Power(m, l0, l1, u)
	a = m.M
	f = v
	goto b
c:
	if d&2 != 0 {
		goto a
	}
	if 15 < uint32(d) {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	b = n
e:
	if b < 0 {
		goto f
	}
	if 30 < uint32(b) {
		goto g
	}
	p = m.Env.PyLong_FromLong(m, int32(1)<<(uint(b)%32))
	a = m.M
	return p
d:
	o = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = o
	goto e
f:
	if b != -1 {
		goto a
	}
	i = m.Env.PyErr_Occurred(m)
	a = m.M
	if i == 0 {
		goto a
	}
	r = m.G20
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = m.Env.PyErr_GivenExceptionMatches(m, i, s)
	a = m.M
	if t != 0 {
		goto h
	}
	return 0
g:
	if !(63 < uint32(b)) {
		q = m.Env.PyLong_FromUnsignedLongLong(m, int64(1)<<(uint(base.I64_extend_i32_u(b))%64))
		a = m.M
		return q
	}
	c = m.Env.PyLong_FromLong(m, int32(1))
	a = m.M
	if c == 0 {
		return 0
	}
	e = m.Env.PyNumber_Lshift(m, c, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		f = e
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		f = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return e
h:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto a
}
func Fn11940(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	b = 0
a:
	return b
}
func Fn11945(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	b = 0
a:
	return b
}
func Fn11965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var b int32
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if p == 0 {
		goto h
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		b = q
		goto a
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if r == 0 {
		goto i
	}
	s = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, r, l2)
	a = m.M
	if s != 0 {
		b = s
		goto a
	}
i:
	b = 0
a:
	return b
}
func Fn12095(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i int64
	b = m.Env.X_PyObject_GC_New(m, l0)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		if l3 == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l3)))
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l3))) = d + 1
			}
		}
		c = 0
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
		*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(c)
		i = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
		if l5 == c {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l5)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l5))) = e + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = l5
		if l4 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l4)))
			if 1073741823 < f {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l4))) = f + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = l4
		if l6 == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(l6)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l6))) = g + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = l6
		if l2 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+52)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = l2
		m.Env.PyObject_GC_Track(m, b)
		a = m.M
	}
	return b
}
func Fn12100(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var d float64
	var f, i, n, g, j, h, a, o, p, q, r, s, e, k, l, b int32
	d = *(*float64)(unsafe.Add(c, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(c, uint32(l0)+8))
	if 15 < uint32(f) {
		goto c
	}
	i = 1
	n = *(*int32)(unsafe.Add(c, uint32(l0)+12))
	if base.F64_ne(d, base.F64_convert_i32_s(n*(i-f&3))) != 0 {
		b = i
		goto a
	}
	return 0
a:
	return b
c:
	g = 1
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(d)<<1) {
		b = g
		goto a
	}
	j = f & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto d
	}
	h = 1
	if uint32(h) < uint32(j) {
		b = h
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = h
		goto a
	}
e:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	c = m.M
	if a != 0 {
		goto f
	}
	return -1
d:
	if j == 0 {
		b = g
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = g
		goto a
	}
	goto e
f:
	o = m.G26
	if a == o {
		goto b
	}
	p = m.G14
	if a == p {
		goto b
	}
	q = m.G5
	if a != q {
		goto g
	}
b:
	r = m.G26
	e = base.B2i32(a == r)
h:
	k = *(*int32)(unsafe.Add(c, uint32(a)))
	if 1073741823 < k {
		b = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(c, uint32(a))) = l
	if l != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	c = m.M
	b = e
	goto a
g:
	s = m.Env.PyObject_IsTrue(m, a)
	c = m.M
	e = s
	goto h
}
func Fn12124(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_gt(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_gt(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn12130(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn12136(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, o, d, p, e, f, q, r, g, h, s, i, t, j, u, k int32
	var v, w, l int32
	var n, b, x float64
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.G25
	if c != o {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = p * (1 - d&3)
	if e != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f <= 1073741823 {
		goto h
	}
	return l1
c:
	return l
d:
	l = 0
	goto c
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto a
	}
	s = m.G39
	i = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if s != i {
		l = i
		goto c
	}
	t = m.G39
	j = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < j {
		goto a
	}
	u = m.G39
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = k
	if k != 0 {
		goto a
	}
	v = m.G39
	m.Env.X_Py_Dealloc(m, v)
	a = m.M
a:
	w = m.G1
	Fn12115(m, l0, l1, w+107193, l2)
	a = m.M
	goto d
b:
	x = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	r = m.Env.PyFloat_FromDouble(m, base.F64_add(b, x))
	a = m.M
	return r
g:
	b = base.F64_convert_i32_s(e)
	goto b
f:
	n = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(n, float64(-1)) != 0 {
		b = n
		goto b
	}
	q = m.Env.PyErr_Occurred(m)
	a = m.M
	if q == 0 {
		b = float64(-1)
		goto b
	}
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
	return l1
}
func Fn12137(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, k, h, a, l, n, o, p, q, d, i, j, e int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	k = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_eq(c, base.F64_convert_i32_s(k*(g-f&3))) != 0 {
		e = g
		goto b
	}
a:
	return 0
b:
	return e
d:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto a
	}
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto e
	}
	if 1 < uint32(h) {
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto a
	}
f:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	b = m.M
	if a != 0 {
		goto g
	}
	return -1
e:
	if h == 0 {
		goto a
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) != 0 {
		goto a
	}
	goto f
g:
	l = m.G26
	if a == l {
		goto c
	}
	n = m.G14
	if a == n {
		goto c
	}
	o = m.G5
	if a != o {
		goto h
	}
c:
	p = m.G26
	d = base.B2i32(a == p)
i:
	i = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < i {
		e = d
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = j
	if j != 0 {
		e = d
		goto b
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	e = d
	goto b
h:
	q = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	d = q
	goto i
}
func Fn12146(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(5))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn12162(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, k, w, c, e, l, n, o, p, q, b, r, s, f, g int32
	var h, x, y, i, t, z, A, B, C, d, D, E, j int32
	u = m.G5
	if l0 != u {
		goto d
	}
	v = m.G5
	if l1 != v {
		goto c
	}
	return 0
b:
	return base.B2i32(j != 0)
e:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = D - E
	goto b
a:
	return d
c:
	B = m.Env.PyObject_RichCompare(m, l0, l1, int32(3))
	a = m.M
	C = Fn12105(m, B)
	a = m.M
	d = C
	goto a
d:
	if l0 == l1 {
		d = 0
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if k != w {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if c != e {
		goto g
	}
	b = int32(uint32(c) >> 3)
h:
	r = 0
	if b == r {
		d = r
		goto a
	}
	if b == 1 {
		goto e
	}
	s = b<<2 + 8
	f = l0 + s
	g = l1 + s
	h = b
i:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	i = x - y
	if uint32(h) < 2 {
		j = i
		goto b
	}
	t = -4
	if i == 0 {
		f = f + t
		g = g + t
		h = h + -1
		goto i
	}
	j = i
	goto b
f:
	z = m.G25
	if k != z {
		goto c
	}
	A = Fn12100(m, l0, l1)
	a = m.M
	return A
g:
	l = 3
	n = c & l
	if n != e&l {
		return 1
	}
	o = 1
	p = 3
	q = int32(uint32(c) >> (uint(p) % 32))
	if base.B2i32(q-int32(uint32(e)>>(uint(p)%32)) != 0)&base.B2i32(n != o) != 0 {
		d = o
		goto a
	}
	b = q
	goto h
}
func Fn12190(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, o, b, p, c, d, e, q, f, g, r, s, h, t, i int32
	var j, u, v, w, x, k int32
	l = m.G5
	if l0 == l {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.G27
	if n != o {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(b) {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = p * (1 - b&3)
	if c != 0 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < d {
		k = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
	return l1
b:
	return k
d:
	w = m.G5
	x = m.Env.PyNumber_Add(m, w, l1)
	a = m.M
	k = x
	goto b
a:
	v = Fn12136(m, l0, l1, 0)
	a = m.M
	return v
c:
	t = m.G27
	i = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto a
	}
	u = m.T0[j].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	return u
e:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if s&1 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h <= 1073741823 {
		goto g
	}
	return l0
f:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(e) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = q * (1 - e&3)
	if f != 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 1073741823 {
		goto i
	}
	return l0
h:
	r = m.Env.PyLong_FromSsize_t(m, f+c)
	a = m.M
	return r
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	return l0
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
	return l0
}
func Fn12251(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, i, j, k, l, t, c, e, n, o, b, p, f int32
	var u, g, v, w, x, y, z, A, B, C, D, h int32
	_ = D
	q = m.G0
	d = q - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if s&1 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = int32(uint32(i) >> 3)
	switch j {
	case 0:
		f = j
		goto b
	case 1:
		goto e
	default:
	}
	t = m.Env.PyLong_AsSsize_t(m, l1)
	a = m.M
	b = t
a:
	if b != -1 {
		f = b
		goto b
	}
f:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p != 0 {
		goto g
	}
	f = -1
b:
	u = Fn12172(m, l0, f, 1)
	a = m.M
	h = u
c:
	m.G0 = d + 16
	return h
g:
	g = 0
	v = m.G40
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_GivenExceptionMatches(m, p, w)
	a = m.M
	if x == g {
		h = g
		goto c
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	A = m.G1
	B = m.G19
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+43713, d)
	a = m.M
	h = g
	goto c
d:
	c = m.Env.PyNumber_Index(m, l1)
	a = m.M
	if c == 0 {
		goto f
	}
	e = Fn12254(m, c)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		b = e
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		b = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	b = e
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if i&2 != 0 {
		goto h
	}
	l = k
i:
	b = l
	goto a
h:
	l = 0 - k
	goto i
}
func Fn12354(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[158])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn12346(m, k)
	a = m.M
	Fn12346(m, j)
	a = m.M
	Fn12346(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
func Fn12452(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, f, p, q, r, d, g, s, t, h, u, e, i, v, w int32
	var j, c, x, k, y, z, l, n int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	o = m.G26
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f {
		goto b
	}
	p = m.G26
	*(*int32)(unsafe.Add(a, uint32(p))) = f + 1
b:
	q = m.G26
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	x = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k {
		goto e
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = k + 1
e:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	return c
a:
	Fn12425(m, b)
	a = m.M
	l = 0
	Fn12425(m, l)
	a = m.M
	n = m.G1
	Fn12438(m, n+88633, 70, n+2383)
	a = m.M
	return l
}
func Fn12453(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, o, f, p, q, r, d, g, s, t, h, u, e, i, v, w int32
	var j, c, x, k, y, z, l, n int32
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto a
	}
	o = m.G5
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < f {
		goto b
	}
	p = m.G5
	*(*int32)(unsafe.Add(a, uint32(p))) = f + 1
b:
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	r = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	d = *(*int32)(unsafe.Add(a, uint32(r)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		h = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	h = t
c:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(u)+12))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	x = m.G5
	k = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < k {
		goto e
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = k + 1
e:
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	return c
a:
	Fn12425(m, b)
	a = m.M
	l = 0
	Fn12425(m, l)
	a = m.M
	n = m.G1
	Fn12438(m, n+88633, 137, n+2383)
	a = m.M
	return l
}
func Fn12535(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, q, i, j, k, e, r, l, h, s, t, u, v, w, b, f int32
	var x, n, y, z, A, c, o, p, g int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if q&1 == 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		b = l0
		f = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	b = l0
	f = d
a:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if x&1 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(n) {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = y * (1 - n&3)
d:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		g = c
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		g = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	g = c
b:
	return g
e:
	j = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if k == 0 {
		goto c
	}
	e = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if e == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)+4))
	l = m.G27
	if r == l {
		b = e
		f = l
		goto a
	}
	h = Fn12518(m, e)
	a = m.M
	if h == 0 {
		return -1
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b = h
	f = w
	goto a
c:
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		g = -1
		goto b
	}
	t = m.G1
	u = m.G16
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	m.Env.PyErr_SetString(m, v, t+78107)
	a = m.M
	return -1
f:
	A = Fn12535(m, b)
	a = m.M
	c = A
	goto d
g:
	z = m.Env.PyLong_AsLong(m, b)
	a = m.M
	c = z
	goto d
}
func Fn12538(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c float64
	var f, g, l, h, i, a, n, o, p, q, r, e, j, k, d int32
	c = *(*float64)(unsafe.Add(b, uint32(l1)+8))
	f = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if 15 < uint32(f) {
		goto d
	}
	g = 1
	l = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	if base.F64_ge(c, base.F64_convert_i32_s(l*(g-f&3))) != 0 {
		d = g
		goto a
	}
b:
	return 0
a:
	return d
d:
	if uint64(base.I64_reinterpret_f64(c)<<1) < 18437736874454810624 {
		goto e
	}
	if base.F64_ge(c, float64(0)) == 0 {
		goto b
	}
	return 1
e:
	h = f & 3
	if base.F64_ge(c, float64(0)) == 0 {
		goto f
	}
	i = 1
	if uint32(i) < uint32(h) {
		d = i
		goto a
	}
	if base.F64_lt(c, float64(1.073741824e+09)) != 0 {
		goto b
	}
g:
	a = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	b = m.M
	if a != 0 {
		goto h
	}
	return -1
f:
	if h == 0 {
		goto b
	}
	if base.F64_gt(c, float64(-1.073741824e+09)) == 0 {
		goto g
	}
	return 1
h:
	n = m.G26
	if a == n {
		goto c
	}
	o = m.G14
	if a == o {
		goto c
	}
	p = m.G5
	if a != p {
		goto i
	}
c:
	q = m.G26
	e = base.B2i32(a == q)
j:
	j = *(*int32)(unsafe.Add(b, uint32(a)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(b, uint32(a))) = k
	if k != 0 {
		d = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, a)
	b = m.M
	d = e
	goto a
i:
	r = m.Env.PyObject_IsTrue(m, a)
	b = m.M
	e = r
	goto j
}
func Fn12559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, n, t, u, f, v, w, x, g, o, b, y, z, d int32
	var h, A, p, q, i, e, j, k, B, C, D, E, l int32
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n == 0 {
		goto e
	}
	t = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	f = t
f:
	if f != 0 {
		l = f
		goto a
	}
	v = m.G4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = m.Env.PyErr_ExceptionMatches(m, w)
	a = m.M
	if x == 0 {
		goto g
	}
	m.Env.PyErr_Clear(m)
	a = m.M
	g = 0
	o = m.Env.PyModule_GetName(m, l0)
	a = m.M
	if o == g {
		goto b
	}
	b = m.Env.PyUnicode_FromString(m, o)
	a = m.M
	if b == 0 {
		goto b
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[159])))
	d = m.Env.PyUnicode_Concat(m, b, z)
	a = m.M
	if d == 0 {
		p = b
		goto c
	}
	h = m.Env.PyUnicode_Concat(m, d, l1)
	a = m.M
	if h != 0 {
		goto h
	}
	i = b
	e = g
	j = d
	k = 0
d:
	Fn12551(m, k)
	a = m.M
	Fn12551(m, j)
	a = m.M
	Fn12551(m, i)
	a = m.M
	if e != 0 {
		l = e
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	B = m.G1
	C = m.G3
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, B+97427, c)
	a = m.M
	l = 0
a:
	m.G0 = c + 16
	return l
e:
	u = m.Env.PyObject_GetAttr(m, l0, l1)
	a = m.M
	f = u
	goto f
c:
	q = 0
	i = p
	e = g
	j = q
	k = q
	goto d
b:
	p = 0
	goto c
h:
	A = m.Env.PyImport_GetModule(m, h)
	a = m.M
	i = b
	e = A
	j = d
	k = h
	goto d
}
