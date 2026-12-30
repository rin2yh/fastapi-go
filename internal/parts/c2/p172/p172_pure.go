//go:build !arm64 && !amd64

package p172

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c2/p171"
	"unsafe"
)

func Fn239(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 733772
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = d
	f = Fn258(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn240(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 733984
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))) = d
	f = Fn258(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[1])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn241(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 734196
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = d
	f = Fn258(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn259(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn278(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn377(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f, g, h, i, j, k, l int32
	_ = l
	c = m.G0
	b = c - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43
	if l2 == 0 {
	} else {
		d = 61
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(d)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+122549, b)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn382(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn384(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn278(m, h, l)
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
func Fn414(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, g int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		c = l1 << 2
		if c == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)+12))
			base.MemoryCopy(m, h, l0, c)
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
		}
	}
	return b
}
func Fn495(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, g int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		c = l1 << 2
		if c == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(b)+12))
			base.MemoryCopy(m, h, l0, c)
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
		}
	}
	return b
}
func Fn566(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn618(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn625(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn648(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn728(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn752(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn809(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn817(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, j, d, k, l, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G22
	if c != e {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	i = m.G22
	if h != g {
		b = i
		goto a
	}
	if c == 1 {
		goto b
	}
	j = m.G22
	d = 16
	k = m.Env.Memcmp(m, l0+d, l1+d, c)
	a = m.M
	if k != 0 {
		b = j
		goto a
	}
b:
	l = m.G21
	b = l
a:
	return b
}
func Fn818(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G22
	if c != e {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = m.G22
	if g != h {
		b = i
		goto a
	}
	if c == 1 {
		goto b
	}
	j = m.G22
	k = m.Env.Memcmp(m, l0+16, d, c)
	a = m.M
	if k != 0 {
		b = j
		goto a
	}
b:
	l = m.G21
	b = l
a:
	return b
}
func Fn819(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, e, i, j, k, l, n, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = m.G22
	if b != f {
		c = g
		goto a
	}
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = m.G22
	if i != h {
		c = j
		goto a
	}
	if b == 1 {
		goto b
	}
	k = m.G22
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l != 0 {
		c = k
		goto a
	}
b:
	n = m.G21
	c = n
a:
	return c
}
func Fn820(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, e, i, j, k, l, n, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = m.G22
	if b != f {
		c = g
		goto a
	}
	if b == 0 {
		goto b
	}
	d = l1 + 16
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = m.G22
	if i != h {
		c = j
		goto a
	}
	if b == 1 {
		goto b
	}
	k = m.G22
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l != 0 {
		c = k
		goto a
	}
b:
	n = m.G21
	c = n
a:
	return c
}
func Fn858(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 743264
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = d
	f = Fn876(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn859(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 743476
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = d
	f = Fn876(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn877(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1033(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1099(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1180(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1230(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1258(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1328(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 750044
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = d
	f = Fn1353(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1329(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 750256
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = d
	f = Fn1353(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1330(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 750468
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = d
	f = Fn1353(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1331(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 750680
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = d
	f = Fn1353(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1332(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 750892
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = d
	f = Fn1353(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1354(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1375(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1508(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1558(m *base.Module) int32 {
	a := m.M
	var g, d, b, c, h, i, j, k, l, e, f int32
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	e = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31]))) = e
	m.G0 = b + d
	if e != 0 {
		f = 0
	} else {
		f = -1
	}
	return f
}
func Fn1560(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 753444
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[32]))) = d
	f = Fn1576(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1561(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 753656
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = d
	f = Fn1576(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1577(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[34])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1622(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1660(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn1673(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, b, e, f, g, h, i, j, k, l int32
	_ = l
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 43
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	j = m.G10
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = m.Env.PyErr_Format(m, k, i+122549, b)
	a = m.M
	m.G0 = b + c
	return
}
func Fn1690(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 756044
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = d
	f = Fn1709(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1691(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 756256
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = d
	f = Fn1709(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1710(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1731(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1757(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn1820(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn1822(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1731(m, h, l)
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
func Fn1839(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[38])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn1840(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[38])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn1696(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn1902(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1963(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 759156
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = d
	f = Fn1981(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1964(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 759368
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = d
	f = Fn1981(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1965(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 759580
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[42]))) = d
	f = Fn1981(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[42])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1971(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn1982(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2032(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2083(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2001(m, h, l)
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
func Fn2100(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 761276
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = d
	f = Fn2117(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2101(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 761488
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = d
	f = Fn2117(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2102(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 761700
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = d
	f = Fn2117(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2118(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2150(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2340(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2362(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2419(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2433(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 766788
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = d
	f = Fn2454(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2434(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 767000
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = d
	f = Fn2454(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2435(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 767212
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = d
	f = Fn2454(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2436(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 767424
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = d
	f = Fn2454(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2437(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 767636
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = d
	f = Fn2454(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2438(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 767848
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = d
	f = Fn2454(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2439(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 768060
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = d
	f = Fn2454(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2459(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2584(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G22
	if c != e {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = m.G22
	if g != h {
		b = i
		goto a
	}
	if c == 1 {
		goto b
	}
	j = m.G22
	k = m.Env.Memcmp(m, l0+16, d, c)
	a = m.M
	if k != 0 {
		b = j
		goto a
	}
b:
	l = m.G21
	b = l
a:
	return b
}
func Fn2585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, e, i, j, k, l, n, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = m.G22
	if b != f {
		c = g
		goto a
	}
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = m.G22
	if i != h {
		c = j
		goto a
	}
	if b == 1 {
		goto b
	}
	k = m.G22
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l != 0 {
		c = k
		goto a
	}
b:
	n = m.G21
	c = n
a:
	return c
}
func Fn2586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, e, i, j, k, l, n, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = m.G22
	if b != f {
		c = g
		goto a
	}
	if b == 0 {
		goto b
	}
	d = l1 + 16
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = m.G22
	if i != h {
		c = j
		goto a
	}
	if b == 1 {
		goto b
	}
	k = m.G22
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l != 0 {
		c = k
		goto a
	}
b:
	n = m.G21
	c = n
a:
	return c
}
func Fn2634(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn2670(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2477(m, h, l)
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
func Fn2696(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 771656
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = d
	f = Fn2725(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2697(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 771868
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = d
	f = Fn2725(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2698(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772080
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = d
	f = Fn2725(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[61])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2699(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772292
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = d
	f = Fn2725(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2700(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772504
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = d
	f = Fn2725(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2701(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772716
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = d
	f = Fn2725(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2702(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 772928
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = d
	f = Fn2725(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2728(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2747(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2843(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn2904(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2747(m, h, l)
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
func Fn3053(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3068(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3124(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn3174(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 777548
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = d
	f = Fn3188(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3175(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 777760
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = d
	f = Fn3188(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3193(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3208(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3272(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3208(m, h, l)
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
func Fn3383(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3472(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn3511(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3408(m, h, l)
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
func Fn3536(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3537(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3538(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3583(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G53
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[72])))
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
func Fn3584(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[73])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn3585(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[73])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn3379(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn3643(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, b, d, i, e, f, j, k, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = m.G10
	if c != h {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		g = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return b
a:
	return g
b:
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[74])))
	f = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if f != 0 {
		j = m.T0[f].(func(*base.Module, int32, int32) int32)(m, l0, e)
		a = m.M
		return j
	}
	k = m.Env.PyObject_GetAttr(m, l0, e)
	a = m.M
	g = k
	goto a
}
func Fn3697(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3738(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3743(m, h, l)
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
func Fn3743(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3755(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 784676
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = d
	f = Fn3768(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3756(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 784888
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = d
	f = Fn3768(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3760(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3769(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3769(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[79])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn3872(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3788(m, h, l)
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
func Fn3886(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G53
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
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
func Fn3888(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn3889(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[81])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn3765(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn3905(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3915(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3915(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[83])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3993(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[84])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4000(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4000(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4053(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4058(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4058(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4111(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4109(m, h, l)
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
func Fn4128(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[88])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4139(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4139(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[89])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4161(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4239(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4161(m, h, l)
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
func Fn4250(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 791400
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = d
	f = Fn4268(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4251(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 791612
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = d
	f = Fn4268(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4252(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 791824
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = d
	f = Fn4268(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4253(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 792036
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = d
	f = Fn4268(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4257(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[94])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4269(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4269(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[95])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4290(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4391(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn4398(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4290(m, h, l)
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
func Fn4437(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[96])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4446(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4446(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[97])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4503(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G53
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[98])))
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
func Fn4519(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn4520(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[99])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn4447(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn4527(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4501(m, h, l)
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
func Fn4554(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4563(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4563(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[101])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4623(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4624(m, h, l)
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
func Fn4624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4638(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 796304
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[102]))) = d
	f = Fn4657(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4639(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 796516
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[103]))) = d
	f = Fn4657(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4640(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 796728
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[104]))) = d
	f = Fn4657(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4641(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 796940
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[105]))) = d
	f = Fn4657(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4642(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 797152
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[106]))) = d
	f = Fn4657(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4643(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 797364
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[107]))) = d
	f = Fn4657(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4647(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4658(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4658(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn4778(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4677(m, h, l)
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
func Fn4791(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn4838(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[110])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4846(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4846(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[111])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4900(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 802680
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4901(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 802892
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4902(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 803104
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4903(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 803316
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4904(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 803528
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4905(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 803740
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4906(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 803952
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4907(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 804164
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4908(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 804376
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4909(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 804588
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = d
	f = Fn4946(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[121])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4910(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 804800
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = d
	f = Fn4946(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[122])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4911(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 805012
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4912(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 805224
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4913(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 805436
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4914(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 805648
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4915(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 805860
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4916(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 806072
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4917(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 806284
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[129]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4918(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 806496
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[130]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4919(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 806708
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[131]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4920(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 806920
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[132]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4921(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 807132
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133]))) = d
	f = Fn4946(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4925(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4947(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4926(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn4947(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5084(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5162(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4968(m, h, l)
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
func Fn5264(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5406(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G53
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[136])))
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
func Fn5422(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5427(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5427(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5474(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 810948
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139]))) = d
	f = Fn5490(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5475(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 811160
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = d
	f = Fn5490(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5479(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[141])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5491(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5487(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn5483(m, h, l)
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
func Fn5491(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[142])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5540(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5593(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, d int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G1
	i = m.G10
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+122452, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		if d != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, l0)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn5604(m *base.Module, l0 int32, l1 int32) int32 {
	var b, d, a, c int32
	b = m.Env.PySet_Contains(m, l1, l0)
	if -1 < b {
		a = b
	} else {
		d = Fn5609(m, l1, l0)
		a = d
	}
	if a < 0 {
		c = a
	} else {
		c = base.B2i32(a == 1)
	}
	return c
}
func Fn5623(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812504
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = d
	f = Fn5643(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5624(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812716
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = d
	f = Fn5643(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5625(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 812928
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = d
	f = Fn5643(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5626(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813140
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = d
	f = Fn5643(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5627(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813352
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[147]))) = d
	f = Fn5643(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5628(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 813564
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[148]))) = d
	f = Fn5643(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5632(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[149])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5644(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5644(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[150])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5770(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 815824
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[151]))) = d
	f = Fn5790(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5771(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 816036
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = d
	f = Fn5790(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[152])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5772(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 816248
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = d
	f = Fn5790(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5773(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 816460
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = d
	f = Fn5790(m, d)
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
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5774(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 816672
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = d
	f = Fn5790(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[155])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn5778(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[156])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5791(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5791(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5909(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn5810(m, h, l)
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
func Fn5983(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[158])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5993(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5993(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6084(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6014(m, h, l)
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
func Fn6096(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G53
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[160])))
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
func Fn6099(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[161])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn6100(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[161])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn5990(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn6109(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 820308
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))) = d
	f = Fn6127(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[162])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6110(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 820520
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))) = d
	f = Fn6127(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[163])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6111(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 820732
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[164]))) = d
	f = Fn6127(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[164])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6112(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 820944
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[165]))) = d
	f = Fn6127(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[165])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6113(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 821156
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))) = d
	f = Fn6127(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[166])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6117(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6128(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6128(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6239(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6151(m, h, l)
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
func Fn6269(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[169])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6276(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6276(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6318(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6321(m, h, l)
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
func Fn6321(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6334(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6345(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6345(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6415(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[173])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6422(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6422(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6468(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn6471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6478(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6471(m, h, l)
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
func Fn6497(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[175])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6504(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6504(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6549(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6581(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6594(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6594(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6654(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn6663(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6670(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6663(m, h, l)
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
func Fn6715(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 828884
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))) = d
	f = Fn6728(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6716(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 829096
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = d
	f = Fn6728(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[180])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6717(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 829308
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))) = d
	f = Fn6728(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6722(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6733(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6724(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn6733(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6748(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6834(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6748(m, h, l)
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
func Fn6868(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6869(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6870(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6877(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k, l, n, o int32
	_ = o
	d = 0
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(d)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, k+122549, b)
	a = m.M
	m.G0 = b + c
	return
}
func Fn6964(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[184])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6966(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6964(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6986(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[186])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6994(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6994(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7064(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7072(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7072(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7132(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 834388
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[190]))) = d
	f = Fn7161(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[190])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7133(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 834600
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[191]))) = d
	f = Fn7161(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7134(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 834812
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[192]))) = d
	f = Fn7161(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[192])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7135(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 835024
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[193]))) = d
	f = Fn7161(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[193])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7136(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 835236
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[194]))) = d
	f = Fn7161(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7137(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 835448
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[195]))) = d
	f = Fn7161(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[195])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7138(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 835660
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[196]))) = d
	f = Fn7161(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7139(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 835872
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[197]))) = d
	f = Fn7161(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7140(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 836084
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[198]))) = d
	f = Fn7161(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[198])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7146(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[199])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7164(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7164(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[200])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7169(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7186(m, h, l)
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
func Fn7186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7227(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7232(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7237(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7247(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7337(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn7363(m *base.Module, l0 int32) int32 {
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7375(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7375(m *base.Module, l0 int32) int32 {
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7447(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[203])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7460(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7460(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[204])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7524(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 840608
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[205]))) = d
	f = Fn7564(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[205])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7525(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 840820
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[206]))) = d
	f = Fn7564(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7526(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 841032
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[207]))) = d
	f = Fn7564(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[207])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7527(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 841244
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[208]))) = d
	f = Fn7564(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7528(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 841456
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[209]))) = d
	f = Fn7564(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[209])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7529(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 841668
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[210]))) = d
	f = Fn7564(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[210])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7530(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 841880
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[211]))) = d
	f = Fn7564(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[211])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7531(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 842092
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[212]))) = d
	f = Fn7564(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7532(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 842304
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[213]))) = d
	f = Fn7564(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[213])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7536(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[214])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7565(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7537(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn7565(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[215])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7585(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7697(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7585(m, h, l)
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
func Fn7788(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 845696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[216]))) = d
	f = Fn7811(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7789(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 845908
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217]))) = d
	f = Fn7811(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[217])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7790(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 846120
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218]))) = d
	f = Fn7811(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[218])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7791(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 846332
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219]))) = d
	f = Fn7811(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[219])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7792(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 846544
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220]))) = d
	f = Fn7811(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[220])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7796(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[221])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7812(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7797(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn7812(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7833(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7974(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 850416
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223]))) = d
	f = Fn8002(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[223])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7975(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 850628
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224]))) = d
	f = Fn8002(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[224])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7976(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 850840
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225]))) = d
	f = Fn8002(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[225])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7977(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 851052
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226]))) = d
	f = Fn8002(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[226])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7978(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 851264
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227]))) = d
	f = Fn8002(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[227])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7979(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 851476
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228]))) = d
	f = Fn8002(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[228])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7980(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 851688
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229]))) = d
	f = Fn8002(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[229])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7981(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 851900
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230]))) = d
	f = Fn8002(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[230])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7982(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 852112
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231]))) = d
	f = Fn8002(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[231])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7983(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 852324
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))) = d
	f = Fn8002(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[232])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7987(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[233])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8003(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8003(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8086(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8091(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8096(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8153(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn8160(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8024(m, h, l)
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
func Fn8268(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8322(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, c int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = m.G53
	if e != f {
		h = m.G1
		i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[235])))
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
func Fn8333(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k, l, n, o int32
	_ = o
	d = 0
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(d)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, k+122549, b)
	a = m.M
	m.G0 = b + c
	return
}
func Fn8373(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 855480
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236]))) = d
	f = Fn8391(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[236])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8374(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 855692
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237]))) = d
	f = Fn8391(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[237])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8378(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[238])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8392(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8392(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8459(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8452(m, h, l)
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
func Fn8461(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn8582(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[240])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8591(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8591(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8656(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[242])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8659(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8659(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8698(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn8699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8718(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 859504
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[244]))) = d
	f = Fn8734(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[244])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8719(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 859716
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[245]))) = d
	f = Fn8734(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8720(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 859928
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[246]))) = d
	f = Fn8734(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[246])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8721(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 860140
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[247]))) = d
	f = Fn8734(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[247])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8722(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 860352
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[248]))) = d
	f = Fn8734(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8726(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[249])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8735(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8735(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[250])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8783(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8788(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8843(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8756(m, h, l)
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
func Fn8868(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 863584
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[251]))) = d
	f = Fn8892(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[251])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8869(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 863796
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[252]))) = d
	f = Fn8892(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8870(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 864008
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[253]))) = d
	f = Fn8892(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[253])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8871(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 864220
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[254]))) = d
	f = Fn8892(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn8875(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[255])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8893(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8893(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[256])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8900(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8920(m, h, l)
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
func Fn8920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9017(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn9156(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[257])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9158(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9158(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9170(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[259])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9175(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9171(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn9175(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[260])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9194(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9261(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9194(m, h, l)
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
func Fn9273(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 868308
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[261]))) = d
	f = Fn9293(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[261])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9274(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 868520
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[262]))) = d
	f = Fn9293(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9275(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 868732
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[263]))) = d
	f = Fn9293(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[263])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9276(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 868944
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[264]))) = d
	f = Fn9293(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[264])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9277(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 869156
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[265]))) = d
	f = Fn9293(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9278(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 869368
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[266]))) = d
	f = Fn9293(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[266])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9279(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 869580
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[267]))) = d
	f = Fn9293(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9280(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 869792
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[268]))) = d
	f = Fn9293(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[268])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9284(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[269])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9294(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9294(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[270])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9315(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9438(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn9445(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9315(m, h, l)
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
func Fn9485(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 872244
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[271]))) = d
	f = Fn9514(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9486(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 872456
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[272]))) = d
	f = Fn9514(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[272])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9487(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 872668
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[273]))) = d
	f = Fn9514(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[273])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9488(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 872880
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[274]))) = d
	f = Fn9514(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9489(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 873092
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[275]))) = d
	f = Fn9514(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9490(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 873304
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[276]))) = d
	f = Fn9514(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[276])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9491(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 873516
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[277]))) = d
	f = Fn9514(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9492(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 873728
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[278]))) = d
	f = Fn9514(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[278])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9493(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 873940
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[279]))) = d
	f = Fn9514(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9494(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 874152
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[280]))) = d
	f = Fn9514(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[280])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9498(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[281])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9515(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9515(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[282])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9522(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9539(m, h, l)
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
func Fn9539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9580(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9590(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9695(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn9720(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[283])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9733(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9733(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[284])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9784(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn9788(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9789(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9788(m, h, l)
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
func Fn9807(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 877200
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[285]))) = d
	f = Fn9832(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9808(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 877412
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[286]))) = d
	f = Fn9832(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9809(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 877624
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[287]))) = d
	f = Fn9832(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[287])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9810(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 877836
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[288]))) = d
	f = Fn9832(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9811(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 878048
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[289]))) = d
	f = Fn9832(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[289])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9812(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 878260
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[290]))) = d
	f = Fn9832(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[290])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn9819(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[291])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9836(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9828(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn9836(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[292])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9858(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9890(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn9981(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9858(m, h, l)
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
func Fn10001(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, d int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G1
	i = m.G10
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+122452, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		if d != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, l0)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn10012(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[293])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10021(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10021(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[294])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10085(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10098(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn10099(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k, l, n, o int32
	_ = o
	d = 0
	e = m.G0
	c = 16
	b = e - c
	m.G0 = b
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(d)
	f = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	*(*uint16)(unsafe.Add(a, uint32(b)+12)) = uint16(f)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	l = m.G10
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	o = m.Env.PyErr_Format(m, n, k+122549, b)
	a = m.M
	m.G0 = b + c
	return
}
func Fn10105(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10085(m, h, l)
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
func Fn10121(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 880856
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[295]))) = d
	f = Fn10135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[295])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10122(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 881068
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[296]))) = d
	f = Fn10135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[296])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10123(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 881280
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[297]))) = d
	f = Fn10135(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[297])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10127(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[298])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10136(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10136(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[299])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10218(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10225(m, h, l)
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
func Fn10225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10259(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 883248
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[300]))) = d
	f = Fn10281(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[300])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10260(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 883460
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[301]))) = d
	f = Fn10281(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[301])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10261(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 883672
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[302]))) = d
	f = Fn10281(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[302])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10262(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 883884
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[303]))) = d
	f = Fn10281(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[303])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10263(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 884096
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[304]))) = d
	f = Fn10281(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[304])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10268(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[305])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10282(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10282(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[306])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10303(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10346(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10412(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10303(m, h, l)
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
func Fn10447(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 886036
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[307]))) = d
	f = Fn10464(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[307])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10448(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 886248
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[308]))) = d
	f = Fn10464(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[308])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10449(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 886460
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[309]))) = d
	f = Fn10464(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[309])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10450(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 886672
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[310]))) = d
	f = Fn10464(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[310])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10454(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[311])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10465(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10465(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[312])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10489(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10520(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10589(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10489(m, h, l)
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
func Fn10594(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, d int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G1
	i = m.G10
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+122452, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		if d != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, l0)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
func Fn10606(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 888628
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[313]))) = d
	f = Fn10620(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[313])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10607(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 888840
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[314]))) = d
	f = Fn10620(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[314])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10611(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[315])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10621(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10621(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[316])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10641(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10746(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 891072
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[317]))) = d
	f = Fn10773(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[317])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[317])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10747(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 891284
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[318]))) = d
	f = Fn10773(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[318])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10748(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 891496
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[319]))) = d
	f = Fn10773(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[319])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[319])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10749(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 891708
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[320]))) = d
	f = Fn10773(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[320])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10750(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 891920
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[321]))) = d
	f = Fn10773(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[321])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10751(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 892132
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[322]))) = d
	f = Fn10773(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[322])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10752(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 892344
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[323]))) = d
	f = Fn10773(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[323])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10753(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 892556
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[324]))) = d
	f = Fn10773(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[324])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn10757(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[325])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn10774(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn10774(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[326])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn10795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn10839(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn10904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, i, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = m.Env.PyDict_Pop(m, l0, l1, b+12)
	a = m.M
	if f == 0 {
		if l2 == 0 {
			h = m.G39
			i = *(*int32)(unsafe.Add(a, uint32(h)))
			m.Env.PyErr_SetObject(m, i, l1)
			a = m.M
			c = l2
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < d {
				c = l2
			} else {
				*(*int32)(unsafe.Add(a, uint32(l2))) = d + 1
				c = l2
			}
		}
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(b)+12))
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn10910(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn10795(m, h, l)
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
func Fn10918(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn10947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, f, g, d, h, i, j, k, l, b int32
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = m.G22
	if c != e {
		b = f
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	i = m.G22
	if g != h {
		b = i
		goto a
	}
	if c == 1 {
		goto b
	}
	j = m.G22
	k = m.Env.Memcmp(m, l0+16, d, c)
	a = m.M
	if k != 0 {
		b = j
		goto a
	}
b:
	l = m.G21
	b = l
a:
	return b
}
func Fn10948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, e, i, j, k, l, n, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = m.G22
	if b != f {
		c = g
		goto a
	}
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = m.G22
	if i != h {
		c = j
		goto a
	}
	if b == 1 {
		goto b
	}
	k = m.G22
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l != 0 {
		c = k
		goto a
	}
b:
	n = m.G21
	c = n
a:
	return c
}
func Fn10949(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, d, h, e, i, j, k, l, n, c int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = m.G22
	if b != f {
		c = g
		goto a
	}
	if b == 0 {
		goto b
	}
	d = l1 + 16
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	j = m.G22
	if i != h {
		c = j
		goto a
	}
	if b == 1 {
		goto b
	}
	k = m.G22
	l = m.Env.Memcmp(m, e, d, b)
	a = m.M
	if l != 0 {
		c = k
		goto a
	}
b:
	n = m.G21
	c = n
a:
	return c
}
func Fn11007(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[327])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11014(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11014(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[328])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11055(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn11066(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, q, K, r, f, s, t, g, u, L, v, h, w int32
	var N, c, x, i, j, y, O, z, k, b, P, Q, R, e, l, A int32
	var n, B, S, C, o, D, T, E, d, p, U, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < q {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	r = 1
	if l0 == l1 {
		c = r
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto i
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if t < 1 {
		c = s
		goto b
	}
	g = f + 16
	u = t
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if L == l1 {
		goto k
	}
	v = u + -1
	if v == 0 {
		c = s
		goto b
	}
	g = g + 4
	u = v
	goto j
e:
	return F
d:
	U = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = U
	goto e
f:
	if q&67108864 == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= i {
		goto l
	}
	p = 0
g:
	return p
h:
	return x
b:
	x = c
	goto h
i:
	h = l0
m:
	if h == 0 {
		goto n
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if w != l1 {
		h = w
		goto m
	}
	c = r
	goto b
k:
	x = 1
	goto h
n:
	N = m.G15
	c = base.B2i32(l1 == N)
	goto b
l:
	j = l1 + 16
	y = i
o:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if l0 == O {
		goto p
	}
	z = y + -1
	if z != 0 {
		j = j + 4
		y = z
		goto o
	}
	k = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+k<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+84))
	if -1 < Q {
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if R&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if l == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if A < 1 {
		goto a
	}
	n = l + 16
	B = A
s:
	S = *(*int32)(unsafe.Add(a, uint32(n)))
	if S == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	n = n + 4
	B = C
	goto s
p:
	p = 1
	goto g
c:
	p = d
	goto g
t:
	d = 0
	goto c
a:
	E = k + 1
	if E != i {
		k = E
		goto q
	}
	goto t
r:
	o = l0
u:
	if o == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if D != b {
		o = D
		goto u
	}
	d = e
	goto c
v:
	T = m.G15
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn11084(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn11066(m, h, l)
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
func Fn11093(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 896028
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[329]))) = d
	f = Fn11123(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[329])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[329])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11094(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 896240
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[330]))) = d
	f = Fn11123(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[330])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11095(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 896452
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[331]))) = d
	f = Fn11123(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[331])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[331])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11096(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 896664
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[332]))) = d
	f = Fn11123(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[332])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[332])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11097(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 896876
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[333]))) = d
	f = Fn11123(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[333])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[333])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11098(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 897088
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[334]))) = d
	f = Fn11123(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[334])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11099(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 897300
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[335]))) = d
	f = Fn11123(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[335])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11100(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 897512
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[336]))) = d
	f = Fn11123(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[336])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11101(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 897724
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[337]))) = d
	f = Fn11123(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[337])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11102(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 897936
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[338]))) = d
	f = Fn11123(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[338])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G12
			if j != k {
			} else {
				l = m.G12
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn11106(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[339])))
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
	i = m.G13
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn11124(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn11124(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[340])))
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
			j = m.G11
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+70190, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn11145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, H, I, J, r, K, s, f, t, g, h, u, v, i, w, L int32
	var c, x, j, k, y, N, z, l, b, O, P, Q, e, n, A, o int32
	var B, R, C, p, D, S, E, d, q, T, F int32
	if l0 == l1 {
		F = 1
		goto e
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+84))
	if -1 < H {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if I&64 == 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+84))
	if -1 < r {
		goto f
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+87)))
	if K&64 == 0 {
		goto f
	}
	s = 1
	if l0 == l1 {
		c = s
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if 1 <= t {
		goto i
	}
	x = 0
j:
	return x
e:
	return F
d:
	T = m.Env.PyErr_GivenExceptionMatches(m, l0, l1)
	a = m.M
	F = T
	goto e
f:
	if r&67108864 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 1 <= j {
		goto k
	}
	q = 0
g:
	return q
b:
	x = c
	goto j
h:
	i = l0
l:
	if i == 0 {
		goto m
	}
	w = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if w != l1 {
		i = w
		goto l
	}
	c = s
	goto b
i:
	g = f + 16
	h = t + -1
n:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	v = base.B2i32(u == l1)
	if u == l1 {
		c = v
		goto b
	}
	if h != 0 {
		g = g + 4
		h = h + -1
		goto n
	}
	c = v
	goto b
m:
	L = m.G15
	c = base.B2i32(l1 == L)
	goto b
k:
	k = l1 + 16
	y = j
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	if l0 == N {
		goto p
	}
	z = y + -1
	if z != 0 {
		k = k + 4
		y = z
		goto o
	}
	l = 0
q:
	b = *(*int32)(unsafe.Add(a, uint32(l1+16+l<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	P = *(*int32)(unsafe.Add(a, uint32(O)+84))
	if -1 < P {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if Q&64 == 0 {
		goto a
	}
	e = 1
	if l0 == b {
		d = e
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if n == 0 {
		goto r
	}
	A = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if A < 1 {
		goto a
	}
	o = n + 16
	B = A
s:
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	if R == b {
		d = e
		goto c
	}
	C = B + -1
	if C == 0 {
		goto a
	}
	o = o + 4
	B = C
	goto s
p:
	q = 1
	goto g
c:
	q = d
	goto g
t:
	d = 0
	goto c
a:
	E = l + 1
	if E != j {
		l = E
		goto q
	}
	goto t
r:
	p = l0
u:
	if p == 0 {
		goto v
	}
	D = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if D != b {
		p = D
		goto u
	}
	d = e
	goto c
v:
	S = m.G15
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn11265(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G22
	if l0 == e {
		goto a
	}
	f = m.G21
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G22
	b = base.B2i32(l0 == h)
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
		goto b
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	if d != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
b:
	return b
c:
	i = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	b = i
	goto d
}
func Fn11275(m *base.Module) int32 {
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
	k = m.G18
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn11145(m, h, l)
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
func Fn11344(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, g, h, i, j, k, c, d int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	h = m.G1
	i = m.G10
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_Format(m, j, h+122452, b)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		if d != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, l0)
			a = m.M
		}
	}
	m.G0 = b + 16
	return
}
