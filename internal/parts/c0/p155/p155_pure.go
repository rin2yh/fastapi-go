//go:build !arm64 && !amd64

package p155

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p154"
	"unsafe"
)

func Fn238(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn245(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn245(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn264(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn298(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 614676
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[2]))) = d
	f = Fn312(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn299(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 614888
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[3]))) = d
	f = Fn312(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn301(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn313(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn304(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn313(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn335(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn362(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn304(m, h, l)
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
func Fn379(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 619744
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = d
	f = Fn414(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn380(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 619956
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = d
	f = Fn414(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn381(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 620168
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = d
	f = Fn414(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn382(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 620380
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = d
	f = Fn414(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn383(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 620592
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = d
	f = Fn414(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn384(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 620804
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = d
	f = Fn414(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn387(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn415(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn415(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn428(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn445(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn446(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn507(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn558(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn445(m, h, l)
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
func Fn654(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn686(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn687(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn689(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn747(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn748(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn750(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn891(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn892(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn894(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn922(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 623876
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn923(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 624088
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn924(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 624300
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn925(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 624512
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn926(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 624724
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn927(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 624936
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn928(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 625148
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn929(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 625360
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn930(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 625572
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn931(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 625784
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn932(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 625996
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = d
	f = Fn943(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn938(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn948(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn948(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn963(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn965(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn981(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var b, c, d, a int32
	b = int32(*(*uint8)(unsafe.Add(e, uint32(l0)+60)))
	c = m.G30
	d = m.G31
	if b != 0 {
		a = d
	} else {
		a = c
	}
	return a
}
func Fn1054(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1097(m *base.Module, l0 int32) int32 {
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
	i = Fn1098(m)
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
	l = Fn966(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn1152(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1166(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1206(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 628692
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = d
	f = Fn1228(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1207(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 628904
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = d
	f = Fn1228(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1211(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1229(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1229(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1252(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1254(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1293(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1334(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn1350(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 631120
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33]))) = d
	f = Fn1377(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1351(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 631332
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34]))) = d
	f = Fn1377(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1352(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 631544
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = d
	f = Fn1377(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1353(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 631756
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[36]))) = d
	f = Fn1377(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1354(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 631968
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[37]))) = d
	f = Fn1377(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1355(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 632180
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[38]))) = d
	f = Fn1377(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1356(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 632392
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[39]))) = d
	f = Fn1377(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1357(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 632604
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[40]))) = d
	f = Fn1377(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1358(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 632816
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[41]))) = d
	f = Fn1377(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1362(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[42])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1378(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1378(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1397(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1399(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1481(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1525(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1397(m, h, l)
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
func Fn1530(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn1619(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 635208
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[44]))) = d
	f = Fn1641(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1620(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 635420
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[45]))) = d
	f = Fn1641(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1621(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 635632
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[46]))) = d
	f = Fn1641(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1622(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 635844
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[47]))) = d
	f = Fn1641(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1623(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 636056
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48]))) = d
	f = Fn1641(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1624(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 636268
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = d
	f = Fn1641(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1625(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 636480
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = d
	f = Fn1641(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1626(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 636692
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = d
	f = Fn1641(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1635(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[52])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1646(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1646(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[53])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1661(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn1663(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn1738(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1759(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn1762(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn1661(m, h, l)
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
func Fn1859(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[54])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1864(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1864(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[55])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn1884(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn1916(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 641680
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1917(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 641892
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1918(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 642104
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1919(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 642316
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1920(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 642528
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1921(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 642740
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[61]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1922(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 642952
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1923(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 643164
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1924(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 643376
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1925(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 643588
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1926(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 643800
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1927(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 644012
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1928(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 644224
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1929(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 644436
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1930(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 644648
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1931(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 644860
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[71]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1932(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 645072
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[72]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1933(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 645284
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[73]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1934(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 645496
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1935(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 645708
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[75]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1936(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 645920
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1937(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 646132
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1938(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 646344
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1939(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 646556
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1940(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 646768
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1941(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 646980
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1942(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 647192
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1943(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 647404
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1944(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 647616
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1945(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 647828
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[85]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1946(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 648040
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[86]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1947(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 648252
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[87]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1948(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 648464
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1949(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 648676
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1950(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 648888
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1951(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 649100
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1952(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 649312
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1953(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 649524
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = d
	f = Fn1975(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn1962(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn1978(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn1978(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2008(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2011(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2237(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2269(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn2340(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2008(m, h, l)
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
func Fn2498(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2506(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2506(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2521(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2547(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn2570(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 654448
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[98]))) = d
	f = Fn2588(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2571(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 654660
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[99]))) = d
	f = Fn2588(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2572(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 654872
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[100]))) = d
	f = Fn2588(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2573(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 655084
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[101]))) = d
	f = Fn2588(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn2577(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2589(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2589(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2621(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2623(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2677(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2720(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn2621(m, h, l)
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
func Fn2784(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[104])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2792(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2792(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[105])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2807(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2837(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn2839(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn2841(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2847(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[106])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2853(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2853(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[107])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2866(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2873(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2873(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2888(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn2928(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn2943(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn2949(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn2949(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn2968(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3005(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 660928
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[112]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3006(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 661140
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[113]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3007(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 661352
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[114]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3008(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 661564
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[115]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3009(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 661776
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[116]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3010(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 661988
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[117]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3011(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 662200
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3012(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 662412
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[119]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3013(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 662624
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[120]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3014(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 662836
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3015(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 663048
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[122]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3016(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 663260
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3017(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 663472
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[124]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3018(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 663684
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[125]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3019(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 663896
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[126]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3020(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 664108
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[127]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3021(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 664320
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[128]))) = d
	f = Fn3035(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3028(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[129])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3040(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3040(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3067(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3069(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3186(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3248(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn3304(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3306(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3306(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3316(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3322(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3322(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[134])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3341(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3375(m *base.Module) int32 {
	a := m.M
	var g, d, b, c, h, i, j, k, l, e, f int32
	g = m.G0
	d = 32
	b = g - d
	m.G0 = b
	c = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
	k = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	e = m.Env.PyTuple_FromArray(m, b, int32(5))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = e
	m.G0 = b + d
	if e != 0 {
		f = 0
	} else {
		f = -1
	}
	return f
}
func Fn3381(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3390(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3390(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3406(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3453(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 668528
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[143]))) = d
	f = Fn3472(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3454(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 668740
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[144]))) = d
	f = Fn3472(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3455(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 668952
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[145]))) = d
	f = Fn3472(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3456(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 669164
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[146]))) = d
	f = Fn3472(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3464(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[147])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3473(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3473(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[148])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3503(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3505(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3557(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3596(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn3597(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn3599(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b == 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn3600(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn3629(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[149])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn3630(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[149])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn3467(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn3643(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[150])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3651(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3651(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[151])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3682(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3684(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3718(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3756(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = m.G36
		if b != d {
			f = m.G35
			if b != f {
				g = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				h = Fn3759(m, g)
				a = m.M
				return h
			}
			i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(i, base.F64_convert_i32_u(l2))
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if l2 != 0 {
			if c&-6 == 8 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				return base.B2i32(e == 1)
			}
			return 0
		}
		return c & 1
	}
	return 1
}
func Fn3759(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn3776(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 674224
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[152]))) = d
	f = Fn3810(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3777(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 674436
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[153]))) = d
	f = Fn3810(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3778(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 674648
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[154]))) = d
	f = Fn3810(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3779(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 674860
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[155]))) = d
	f = Fn3810(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3780(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 675072
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[156]))) = d
	f = Fn3810(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[156])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3781(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 675284
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[157]))) = d
	f = Fn3810(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[157])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3782(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 675496
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[158]))) = d
	f = Fn3810(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[158])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3783(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 675708
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[159]))) = d
	f = Fn3810(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[159])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3784(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 675920
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[160]))) = d
	f = Fn3810(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[160])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3785(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 676132
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[161]))) = d
	f = Fn3810(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[161])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3786(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 676344
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[162]))) = d
	f = Fn3810(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3787(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 676556
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[163]))) = d
	f = Fn3810(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn3796(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn3813(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn3813(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn3843(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn3845(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn3939(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn3973(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn3843(m, h, l)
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
func Fn3988(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn4111(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 679652
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[166]))) = d
	f = Fn4130(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4112(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 679864
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[167]))) = d
	f = Fn4130(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[167])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4121(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[168])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4133(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4133(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[169])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4166(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4185(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4197(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn4300(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4305(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4185(m, h, l)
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
func Fn4323(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 682128
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[170]))) = d
	f = Fn4346(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[170])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4324(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 682340
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[171]))) = d
	f = Fn4346(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[171])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4325(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 682552
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[172]))) = d
	f = Fn4346(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[172])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4326(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 682764
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[173]))) = d
	f = Fn4346(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[173])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4327(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 682976
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[174]))) = d
	f = Fn4346(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[174])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4328(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 683188
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[175]))) = d
	f = Fn4346(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[175])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4329(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 683400
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[176]))) = d
	f = Fn4346(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[176])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4330(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 683612
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[177]))) = d
	f = Fn4346(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[177])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4334(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[178])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4347(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4347(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[179])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4378(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4380(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4452(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4482(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn4483(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = m.G36
		if b != d {
			f = m.G35
			if b != f {
				g = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				h = Fn4482(m, g)
				a = m.M
				return h
			}
			i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(i, base.F64_convert_i32_u(l2))
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if l2 != 0 {
			if c&-6 == 8 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				return base.B2i32(e == l2)
			}
			return 0
		}
		return c & 1
	}
	return 1
}
func Fn4512(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4378(m, h, l)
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
func Fn4529(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 685600
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[180]))) = d
	f = Fn4540(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4530(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 685812
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[181]))) = d
	f = Fn4540(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4531(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 686024
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[182]))) = d
	f = Fn4540(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4571(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4573(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4580(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4620(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4652(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[184])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4580(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4664(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn4678(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 688960
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[185]))) = d
	f = Fn4711(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[185])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4689(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 691292
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[186]))) = d
	f = Fn4711(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[186])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4690(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 691504
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[187]))) = d
	f = Fn4711(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[187])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4691(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 691716
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[188]))) = d
	f = Fn4711(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[188])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4692(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 691928
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[189]))) = d
	f = Fn4711(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[189])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn4696(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[190])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn4712(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn4712(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[191])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn4744(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn4747(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn4858(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn4896(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn4941(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn4744(m, h, l)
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
func Fn5026(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5028(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5035(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5063(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5099(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[193])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5109(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5109(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[194])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5138(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5139(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5181(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5243(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[195])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5253(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5253(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[196])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5269(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5332(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn5365(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[197])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5378(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5409(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn5410(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5443(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[198])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5459(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5459(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[199])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5489(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5491(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5555(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5573(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn5614(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn5489(m, h, l)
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
func Fn5718(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[200])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5731(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5731(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[201])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5752(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5781(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5784(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5803(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn5784(m, h, l)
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
func Fn5840(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[202])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5849(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5848(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5849(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[203])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5865(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5897(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn5918(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn5924(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn5919(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn5924(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn5927(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn5948(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn5974(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn6020(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6047(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	o = m.Env.PyErr_Format(m, n, k+98679, b)
	a = m.M
	m.G0 = b + c
	return
}
func Fn6050(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn6071(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[206])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = m.G36
		if b != d {
			f = m.G35
			if b != f {
				g = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				h = Fn6050(m, g)
				a = m.M
				return h
			}
			i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(i, base.F64_convert_i32_u(l2))
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if l2 != 0 {
			if c&-6 == 8 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				return base.B2i32(e == l2)
			}
			return 0
		}
		return c & 1
	}
	return 1
}
func Fn6089(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[207])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6099(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6099(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[208])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6125(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6163(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6167(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn6203(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6217(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6217(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6237(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6239(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6316(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6368(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn6395(m *base.Module, l0 int32) {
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
	k = m.Env.PyErr_Format(m, j, h+98582, b)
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
func Fn6399(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6237(m, h, l)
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
func Fn6447(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[211])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6459(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6459(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[212])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6484(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6514(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6517(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6521(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6517(m, h, l)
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
func Fn6568(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6579(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6579(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[214])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6580(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6628(m, h, l)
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
func Fn6597(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6628(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6629(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6656(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6670(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6670(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[216])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6695(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn6722(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6723(m, h, l)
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
func Fn6723(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6724(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn6738(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn6778(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 720940
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[217]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6779(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 721152
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[218]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6780(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 721364
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[219]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6781(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 721576
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[220]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6782(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 721788
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[221]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[221])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6783(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 722000
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[222]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[222])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6784(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 722212
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[223]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6785(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 722424
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[224]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6786(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 722636
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[225]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6787(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 722848
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[226]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6788(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 723060
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[227]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6789(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 723272
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[228]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6790(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 723484
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[229]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6791(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 723696
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[230]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6792(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 723908
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[231]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6793(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 724120
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[232]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6794(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 724332
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[233]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[233])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6795(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 724544
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[234]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[234])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6796(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 724756
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[235]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[235])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6797(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 724968
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[236]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6798(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 725180
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[237]))) = d
	f = Fn6819(m, d)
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
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6799(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 725392
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[238]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[238])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6800(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 725604
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[239]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[239])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6801(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 725816
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[240]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[240])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6802(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 726028
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[241]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[241])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6803(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 726240
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[242]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[242])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6804(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 726452
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[243]))) = d
	f = Fn6819(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[243])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn6809(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[244])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn6820(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn6820(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[245])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn6851(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn6856(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7054(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7102(m *base.Module, l0 int32) {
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
	k = m.Env.PyErr_Format(m, j, h+98582, b)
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
func Fn7145(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[246])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn7146(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[246])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn6815(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn7152(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn6851(m, h, l)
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
func Fn7199(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[247])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7200(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7200(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[248])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7217(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7228(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7228(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7254(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7289(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7290(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7295(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7289(m, h, l)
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
func Fn7318(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[251])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7326(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7326(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[252])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7341(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7377(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn7380(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7388(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7420(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7447(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[253])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7466(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7464(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7466(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[254])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7469(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7464(m, h, l)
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
func Fn7472(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn7495(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7578(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7697(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn7698(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn7699(m *base.Module, l0 int32, l1 int32) int32 {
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
	k = m.G31
	if b != 0 {
		goto a
	}
	g = k
b:
	return g
a:
	q = m.G30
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
	p = m.G31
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
func Fn7700(m *base.Module, l0 int32, l1 int32) int32 {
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
	j = m.G31
	if b != 0 {
		goto a
	}
	g = j
b:
	return g
a:
	p = m.G30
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
	o = m.G31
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
func Fn7755(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7797(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7809(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7809(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7829(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7831(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn7872(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn7920(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7829(m, h, l)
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
func Fn7927(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn7950(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 743892
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[257]))) = d
	f = Fn7968(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[257])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7951(m *base.Module) int32 {
	a := m.M
	var c, d, f, e, g, h, b, i, j, k, l int32
	_ = h
	c = m.G1
	d = c + 744104
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[258]))) = d
	f = Fn7968(m, d)
	a = m.M
	if 0 <= f {
		e = m.G1
		g = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
		h = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, g)
		a = m.M
		b = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[258])))
		i = *(*int32)(unsafe.Add(a, uint32(b)+144))
		if i != 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+72))
			k = m.G24
			if j != k {
			} else {
				l = m.G24
				*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
			}
		}
		return 0
	}
	return -1
}
func Fn7955(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn7969(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn7969(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7990(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn7992(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8092(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8144(m *base.Module, l0 int32) {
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
	k = m.Env.PyErr_Format(m, j, h+98582, b)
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
func Fn8148(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn8220(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn7990(m, h, l)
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
func Fn8375(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[261])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8384(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8384(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[262])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8400(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8437(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn8443(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8457(m, h, l)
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
func Fn8452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	var i float64
	if l0 != l1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = m.G36
		if b != d {
			f = m.G35
			if b != f {
				g = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
				a = m.M
				h = Fn8437(m, g)
				a = m.M
				return h
			}
			i = *(*float64)(unsafe.Add(a, uint32(l0)+8))
			return base.F64_eq(i, base.F64_convert_i32_s(l2))
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if l2 != 0 {
			if c&-6 == 10 {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
				return base.B2i32(e == 1)
			}
			return 0
		}
		return c & 1
	}
	return 1
}
func Fn8457(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8459(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8477(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[263])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn8478(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[263])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn8385(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn8510(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[264])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8519(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8519(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[265])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8538(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8540(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8573(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8601(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8538(m, h, l)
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
func Fn8645(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[266])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8653(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8653(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[267])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8675(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8720(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[268])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8727(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8727(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[269])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8753(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8791(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8792(m, h, l)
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
func Fn8792(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8793(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8817(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[270])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn8818(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[270])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn8752(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn8838(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, f, g, h, i, j, c, d int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		return 0
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[271])))
	g = m.Env.PyObject_SetItem(m, b, f, l1)
	a = m.M
	if g < 0 {
		goto b
	}
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[272])))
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
func Fn8841(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[273])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn8849(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn8849(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[274])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn8870(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8910(m *base.Module, l0 int32, l1 int32) int32 {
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
	N = m.G14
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
	T = m.G14
	if b == T {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn8911(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn8922(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn8910(m, h, l)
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
func Fn8978(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn8998(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[275])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9007(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9022(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[276])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9028(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9028(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[277])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9047(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9086(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, g int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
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
	}
	return b
}
func Fn9089(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[278])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9101(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9101(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[279])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9121(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9123(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9165(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9194(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[280])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn9195(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[280])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn9090(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn9209(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn9245(m *base.Module, l0 int32) int32 {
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9257(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9257(m *base.Module, l0 int32) int32 {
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9276(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9278(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9323(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9347(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9276(m, h, l)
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
func Fn9355(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn9400(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[283])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn9401(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[283])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn9246(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn9445(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[284])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9455(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9455(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[285])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9470(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9472(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9518(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9540(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9470(m, h, l)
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
func Fn9658(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[286])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9659(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9661(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9705(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9733(m *base.Module, l0 int32) {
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
	k = m.Env.PyErr_Format(m, j, h+98582, b)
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
func Fn9759(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, h, d, e, f, g int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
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
	}
	return b
}
func Fn9762(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, i, j, k, l, e int32
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[287])))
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
	i = m.G11
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = m.Env.PyErr_GivenExceptionMatches(m, d, j)
	a = m.M
	if k != 0 {
		goto d
	}
	return 0
b:
	l = Fn9774(m, l0)
	a = m.M
	e = l
	goto a
d:
	m.Env.PyErr_Clear(m)
	a = m.M
	goto b
}
func Fn9774(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k, l int32
	_, _ = g, l
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[288])))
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
			j = m.G15
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			l = m.Env.PyErr_Format(m, k, i+73342, b)
			a = m.M
		}
	}
	m.G0 = b + 16
	return c
}
func Fn9795(m *base.Module, l0 int32, l1 int32) int32 {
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
	L = m.G14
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
	S = m.G14
	if b == S {
		d = e
		goto c
	}
	goto a
	goto a
}
func Fn9797(m *base.Module, l0 int32, l1 int32) int32 {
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
	n = m.G14
	a = base.B2i32(l1 == n)
	goto a
}
func Fn9854(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9874(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, b, h, c, d, i, j, k, e, l, f int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[289])))
	if c != 0 {
		e = c
		goto a
	}
	d = 0
	i = Fn9880(m)
	a = m.M
	if i < d {
		f = d
		goto b
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[289])))
	e = k
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	l = Fn9763(m, e, b+12, -2147483647)
	a = m.M
	f = l
b:
	m.G0 = b + 16
	return f
}
func Fn9896(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, g, h, i, b, c, d int32
	if l0 == 0 {
		return -1
	}
	e = m.G31
	if l0 == e {
		goto a
	}
	f = m.G30
	if l0 == f {
		goto a
	}
	g = m.G5
	if l0 != g {
		goto c
	}
a:
	h = m.G31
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
func Fn9908(m *base.Module) int32 {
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
	k = m.G22
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	n = Fn9795(m, h, l)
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
func Fn9978(m *base.Module, l0 int32) {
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
	k = m.Env.PyErr_Format(m, j, h+98582, b)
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
