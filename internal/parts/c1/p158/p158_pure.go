//go:build !arm64 && !amd64

package p158

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p157"
	"unsafe"
)

func Fn291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	e = h + 14149
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G16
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
	e = k + 58868
	goto b
d:
	l = m.G1
	if 0-l2 <= f {
		d = c
		goto a
	}
	e = l + 58868
	goto b
}
func Fn294(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn364(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+20 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 40 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+905140+h<<2+3232))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn465(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, p, D, h, E, F, G, q, H, I, J, K, e, i, r int32
	var j, s, L, t, u, v, f, w, k, l, n, N, O, o, x, P int32
	var Q, R, g, y, z, S, T, c, A, b, U int32
	var d float64
	B = m.G5
	if l1 == B {
		goto f
	}
	C = m.G14
	if l0 == l1 {
		b = C
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G25
	if p != D {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.G26
	if base.F64_gt(d, base.F64_convert_i32_s(E*(1-h&3))) != 0 {
		b = F
		goto a
	}
c:
	U = m.G14
	return U
a:
	return b
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	return c
b:
	T = m.G14
	c = T
	goto d
g:
	S = m.G26
	if 0 < z {
		c = S
		goto d
	}
	goto b
e:
	if g == 0 {
		goto b
	}
	if e&2 != 0 {
		goto j
	}
	y = g
k:
	z = y
	goto g
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = Q - R
	goto e
f:
	P = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	b = P
	goto a
h:
	K = m.G27
	if p != K {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != i {
		goto m
	}
	f = int32(uint32(e) >> 3)
n:
	if f == 0 {
		goto b
	}
	if f == 1 {
		goto l
	}
	w = f<<2 + 8
	k = l0 + w
	l = l1 + w
	n = f
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	o = N - O
	if uint32(n) < 2 {
		g = o
		goto e
	}
	x = -4
	if o == 0 {
		k = k + x
		l = l + x
		n = n + -1
		goto o
	}
	g = o
	goto e
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto p
	}
	G = m.G26
	if base.F64_gt(d, float64(0)) == 0 {
		goto c
	}
	b = G
	goto a
p:
	q = h & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto q
	}
	H = m.G26
	if 1 < uint32(q) {
		b = H
		goto a
	}
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		goto c
	}
r:
	J = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	return J
q:
	if q == 0 {
		goto c
	}
	I = m.G26
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		b = I
		goto a
	}
	goto r
m:
	r = 3
	j = e & r
	s = i & r
	if uint32(s) < uint32(j) {
		goto b
	}
	L = m.G26
	if uint32(j) < uint32(s) {
		c = L
		goto d
	}
	t = 3
	u = int32(uint32(e) >> (uint(t) % 32))
	v = (u - int32(uint32(i)>>(uint(t)%32))) * (1 - j)
	if v != 0 {
		z = v
		goto g
	}
	f = u
	goto n
j:
	y = 0 - g
	goto k
}
func Fn631(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn791(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn1320(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 721992
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+721992)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[2])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[4])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = T | 768
	u = m.Env.PyType_Ready(m, d+721992)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[5]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn1342(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn1455(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 723208
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[6]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+723208)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[7])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[8])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[9])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = T | 768
	u = m.Env.PyType_Ready(m, d+723208)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[6])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn1531(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 724484
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[11]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+724484)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[12])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[13])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[14])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = T | 768
	u = m.Env.PyType_Ready(m, d+724484)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[15]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[11])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn1650(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 725896
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[16]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+725896)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[17])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[18])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[19])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))) = T | 768
	u = m.Env.PyType_Ready(m, d+725896)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[16])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn1655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
g:
	if l5 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto h
	case 1:
		c = r + 791
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if e == 130 {
		goto j
	}
	if e != 642 {
		goto e
	}
	t = m.G2
	c = t + 792
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 794
	goto a
e:
	v = m.G1
	w = m.G24
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+48657)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 793
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1832(m *base.Module) int32 {
	a := m.M
	var v, b, k, c, e, w, x, y, z, A, B, l, d, C, D, E int32
	var F, G, H, I, n, f, J, K, L, N, O, P, o, g, Q, R int32
	var S, T, U, p, q, r, i, s, j, t, u, h int32
	v = m.G0
	b = v - 32
	m.G0 = b
	k = -1
	c = m.Env.PyDict_New(m)
	a = m.M
	if c == 0 {
		h = k
		goto a
	}
	e = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = w
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[25])))
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[26])))
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[27])))
	l = Fn1842(m, b+16, b+20, z, A, B, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[28]))) = l
	if l == 0 {
		goto b
	}
	d = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	E = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = F
	G = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[26])))
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[32])))
	n = Fn1842(m, b+12, b+20, G, H, I, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33]))) = n
	if n == 0 {
		goto b
	}
	f = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	K = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	O = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[26])))
	P = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	o = Fn1842(m, b+8, b+20, N, O, P, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[37]))) = o
	if o == 0 {
		goto b
	}
	g = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[22])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = Q
	R = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	S = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25])))
	T = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[39])))
	U = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[40])))
	p = Fn1842(m, b+4, b+20, S, T, U, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[41]))) = p
	if p == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		h = 0
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	i = 0
	if r == i {
		u = i
		goto c
	}
	h = i
a:
	m.G0 = b + 32
	return h
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	h = u
	goto a
b:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		h = k
		goto a
	}
	j = -1
	t = s + j
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		h = j
		goto a
	}
	u = j
	goto c
}
func Fn1910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, q, b, f, d, g, h, i, j, k, r, s, e, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[42])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l3 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = f + 1
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l2 == d {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = j + 1
g:
	if l5 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l5
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = s & 655
	switch e + -3 {
	case 0:
		goto h
	case 1:
		c = r + 920
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if e == 130 {
		goto j
	}
	if e != 642 {
		goto e
	}
	t = m.G2
	c = t + 921
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 923
	goto a
e:
	v = m.G1
	w = m.G24
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+48657)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 922
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn1925(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn2064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn2082(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn2277(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn2464(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn2570(m *base.Module) int32 {
	a := m.M
	var p, b, h, q, i, r, j, s, t, u, v, w, x, e, y, k int32
	var z, l, A, B, C, D, E, F, f, G, n, H, o, I, J, K int32
	var L, N, O, c, P, g, d int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	b = p - 48
	m.G0 = b
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[45]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[43])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[47]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[43])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[48])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				P = m.G33
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[49]))) = P
				g = m.G9
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[50]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[51]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = o
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = c + 928576
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = c + 928652
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = c + 928436
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = c + 928228
				d = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					J = m.G1
					K = m.G17
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+77365, b+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[53]))) = 0
				d = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				B = m.G1
				C = m.G17
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+77365, b+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[47]))) = 0
			d = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			t = m.G1
			u = m.G17
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+77365, b)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[45]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn2602(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn2829(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 742968
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[58]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+742968)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[59])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[60])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[61])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))) = T | 768
	u = m.Env.PyType_Ready(m, d+742968)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[62]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[58])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn2936(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn3072(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn3227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[63])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 1646
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 1647
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 1649
	goto a
e:
	v = m.G1
	w = m.G24
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+48657)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 1648
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3243(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn3409(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn3551(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn3565(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn3715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, g, l, L, n, o, h, p, q, r, i, s, t, N int32
	var j, e, c, u, O, v, w, x, y, z, A, B, C, k, D, E int32
	var d, F, G, H, I, f int32
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[64])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, L)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
e:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = I
	goto a
b:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
d:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		f = d
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		f = d
		goto a
	}
	H = e
	I = d
	goto e
f:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		H = b
		I = i
		goto e
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, O, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
c:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, K, e, c, int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		d = k
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn3795(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var p, q, b, e, f, g, h, i, j, k, r, s, d, t, u, v int32
	var w, x, l, n, y, c int32
	var o int64
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	b = m.Env.X_PyObject_GC_New(m, q)
	a = m.M
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	if l4 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = e + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l4
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	if l3 == f {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l3
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
f:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
	j = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = j + 1
g:
	if l6 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l6))) = k + 1
d:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = l6
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = s & 655
	switch d + -3 {
	case 0:
		goto h
	case 1:
		c = r + 1982
		goto a
	case 2, 3, 4:
		goto e
	case 5:
		goto i
	default:
	}
	if d == 130 {
		goto j
	}
	if d != 642 {
		goto e
	}
	t = m.G2
	c = t + 1983
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	return b
i:
	y = m.G2
	c = y + 1985
	goto a
e:
	v = m.G1
	w = m.G24
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	m.Env.PyErr_SetString(m, x, v+48657)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l <= 1073741823 {
		goto k
	}
	return 0
h:
	c = 0
	goto a
j:
	u = m.G2
	c = u + 1984
	goto a
k:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3800(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, c int32
	var ad, e, ae, af, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if b == 0 {
		goto b
	}
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[66])))
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[67])))
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[68])))
	o = m.G5
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[69])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[70])))
	w = m.G5
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[71])))
	A = m.G5
	B = m.Env.PyDict_SetItem(m, b, z, A)
	a = m.M
	if B < 0 {
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[72])))
	E = m.G26
	F = m.Env.PyDict_SetItem(m, b, D, E)
	a = m.M
	if F < 0 {
		goto a
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[73])))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	J = *(*int32)(unsafe.Add(a, uint32(I)+8))
	K = m.Env.PyDict_SetItem(m, b, H, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[74])))
	O = m.G5
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[75])))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.Env.PyDict_SetItem(m, b, R, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[76])))
	X = m.G5
	Y = m.Env.PyDict_SetItem(m, b, W, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[77])))
	ab = m.G5
	ac = m.Env.PyDict_SetItem(m, b, aa, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	ad = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e {
		goto c
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	return c
b:
	h = m.G1
	Fn3811(m, h+87408, 1593, h+1634)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn3822(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn3825(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn3826(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G36
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+76676, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn3886(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+1992 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[78])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[78]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+936756+h<<2+2348))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn4040(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 763900
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[79]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+763900)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[80])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[81])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[82])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = T | 768
	u = m.Env.PyType_Ready(m, d+763900)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[83]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn4062(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn4065(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn4066(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G36
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+76676, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn4354(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn4357(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn4358(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G36
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+76676, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn4510(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn4949(m *base.Module, l0 int32) {
	a := m.M
	var n, aB, e, Q, R, aC, b, aD, c, aE, aF, aG, aH, S, aI, T int32
	var r, U, s, t, V, W, u, X, aJ, i, Y, v, w, Z, aK, aa int32
	var x, f, aL, aM, aN, o, y, ab, z, ac, aO, ad, A, ae, aP, af int32
	var j, B, aQ, C, ag, aR, d, aS, aT, aU, aV, ah, aW, ai, D, aj int32
	var E, F, ak, al, G, am, aX, k, an, H, I, ao, aY, ap, J, g int32
	var aZ, a0, a1, p, K, aq, L, ar, a2, as, N, at, a3, au, l, O int32
	var a4, P, q, a5, a6, av, aw, ax, a7, a8, h, ay, a9, ba, az, aA int32
	n = 0
	aB = m.G0
	e = aB - 16
	m.G0 = e
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	if R == n {
		b = n
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b = aC
q:
	aD = m.G15
	c = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b == c {
		q = n
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aG&64 == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < S {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if aI&64 == 0 {
		goto k
	}
	T = 1
	if b == c {
		i = T
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= U {
		goto s
	}
	Y = 0
t:
	C = Y
l:
	if C != 0 {
		q = n
		goto h
	}
	if l0 == 0 {
		goto b
	}
	ag = 1
	aR = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b == d {
		q = ag
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if -1 < aT {
		goto j
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aU&64 == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if -1 < ah {
		goto m
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aW&64 == 0 {
		goto m
	}
	ai = 1
	if b == d {
		k = ai
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if D == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 1 <= aj {
		goto v
	}
	an = 0
w:
	P = an
n:
	if P == 0 {
		goto b
	}
	q = ag
h:
	Fn4920(m, Q, e+12, e+8, e+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn4616(m, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn4616(m, a6)
	a = m.M
	av = m.G1
	if l0 != 0 {
		goto x
	}
	aw = 49206
y:
	if q != 0 {
		goto z
	}
	ax = aw
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = av + ax
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, av+29040, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto B
	}
	Fn4616(m, ay)
	a = m.M
b:
	m.G0 = e + 16
	return
i:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	C = aQ
	goto l
k:
	if S&67108864 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= v {
		goto C
	}
	B = 0
o:
	C = B
	goto l
a:
	Y = i
	goto t
r:
	u = b
D:
	if u == 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if X != c {
		u = X
		goto D
	}
	i = T
	goto a
s:
	s = r + 16
	t = U + -1
F:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = base.B2i32(V == c)
	if V == c {
		i = W
		goto a
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto F
	}
	i = W
	goto a
E:
	aJ = m.G23
	i = base.B2i32(c == aJ)
	goto a
C:
	w = c + 16
	Z = v
G:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if b == aK {
		goto H
	}
	aa = Z + -1
	if aa != 0 {
		w = w + 4
		Z = aa
		goto G
	}
	x = 0
I:
	f = *(*int32)(unsafe.Add(a, uint32(c+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto d
	}
	o = 1
	if b == f {
		j = o
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ab < 1 {
		goto d
	}
	z = y + 16
	ac = ab
K:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		j = o
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	z = z + 4
	ac = ad
	goto K
H:
	B = 1
	goto o
e:
	B = j
	goto o
L:
	j = 0
	goto e
d:
	af = x + 1
	if af != v {
		x = af
		goto I
	}
	goto L
J:
	A = b
M:
	if A == 0 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if ae != f {
		A = ae
		goto M
	}
	j = o
	goto e
N:
	aP = m.G23
	if f == aP {
		j = o
		goto e
	}
	goto d
j:
	a4 = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	P = a4
	goto n
m:
	if ah&67108864 == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= H {
		goto O
	}
	O = 0
p:
	P = O
	goto n
c:
	an = k
	goto w
u:
	G = b
P:
	if G == 0 {
		goto Q
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if am != d {
		G = am
		goto P
	}
	k = ai
	goto c
v:
	E = D + 16
	F = aj + -1
R:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	al = base.B2i32(ak == d)
	if ak == d {
		k = al
		goto c
	}
	if F != 0 {
		E = E + 4
		F = F + -1
		goto R
	}
	k = al
	goto c
Q:
	aX = m.G23
	k = base.B2i32(d == aX)
	goto c
O:
	I = d + 16
	ao = H
S:
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if b == aY {
		goto T
	}
	ap = ao + -1
	if ap != 0 {
		I = I + 4
		ao = ap
		goto S
	}
	J = 0
U:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+J<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if a1&64 == 0 {
		goto f
	}
	p = 1
	if b == g {
		l = p
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if K == 0 {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aq < 1 {
		goto f
	}
	L = K + 16
	ar = aq
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 == g {
		l = p
		goto g
	}
	as = ar + -1
	if as == 0 {
		goto f
	}
	L = L + 4
	ar = as
	goto W
T:
	O = 1
	goto p
g:
	O = l
	goto p
X:
	l = 0
	goto g
f:
	au = J + 1
	if au != H {
		J = au
		goto U
	}
	goto X
V:
	N = b
Y:
	if N == 0 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(N)+128))
	if at != g {
		N = at
		goto Y
	}
	l = p
	goto g
Z:
	a3 = m.G23
	if g == a3 {
		l = p
		goto g
	}
	goto f
x:
	aw = 49200
	goto y
z:
	ax = 49237
	goto A
B:
	m.Env.PyException_SetCause(m, h, ay)
	a = m.M
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetObject(m, ba, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
}
func Fn5000(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, e, f, u, v, w, x, k, y, z, A, i, d, l, n int32
	var B, C, D, g, o, p, h, E, q, j, F, G, H, r, s, I int32
	var J, b int32
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch f + -128 {
	case 0:
		goto f
	case 1:
		i = f
		goto b
	case 2:
		goto g
	default:
	}
	if f != 8 {
		i = f
		goto b
	}
	u = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	b = u
a:
	m.G0 = c + 16
	return b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	E = m.G1
	q = c + 8
	j = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[84])))
	if j != F {
		goto h
	}
	r = 24
i:
	s = *(*int32)(unsafe.Add(a, uint32(h+r)))
	if s == 0 {
		goto d
	}
	I = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, q, -2147483646, 0)
	a = m.M
	b = I
	goto a
b:
	if i&1 == 0 {
		goto c
	}
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto j
	}
	b = 0
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != 0 {
		goto c
	}
	k = 0
	y = Fn4938(m, l0)
	a = m.M
	if y < k {
		b = k
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = A
	goto b
g:
	w = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, c, 1, 0)
	a = m.M
	b = w
	goto a
f:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 1)
	a = m.M
	b = v
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if B&2 == 0 {
		goto l
	}
	C = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 0)
	a = m.M
	g = C
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = g
	goto a
l:
	D = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	g = D
	goto m
d:
	J = m.Env.PyObject_VectorcallDict(m, h, q, int32(-2147483646), int32(0))
	a = m.M
	b = J
	goto a
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+85)))
	if G&8 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+28))
	r = H
	goto i
}
func Fn5182(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn5185(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn5186(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G36
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+76676, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn5384(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 787340
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[85]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+787340)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[86])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[87])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[88])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = T | 768
	u = m.Env.PyType_Ready(m, d+787340)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[85])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[85])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn5386(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, g, l, L, n, o, h, p, q, r, i, s, t, N int32
	var j, e, c, u, O, v, w, x, y, z, A, B, C, k, D, E int32
	var d, F, G, H, I, f int32
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[90])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, L)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
e:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = I
	goto a
b:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
d:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		f = d
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		f = d
		goto a
	}
	H = e
	I = d
	goto e
f:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		H = b
		I = i
		goto e
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, O, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
c:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, K, e, c, int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		d = k
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn5400(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn5403(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn5404(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G36
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+76676, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn5588(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 790312
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[91]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+790312)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[92])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[93])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[94])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))) = T | 768
	u = m.Env.PyType_Ready(m, d+790312)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[91])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn5606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn5621(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn5731(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn5980(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn6063(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, f, j, k, w, x, y, z, e, l, A, B, C, D int32
	var n, o, E, g, c, d, p, q, r, F, G, H, I, J, K, L int32
	var N, s, t, h, i int32
	_ = J
	u = m.G0
	b = u - 32
	m.G0 = b
	v = m.G5
	if l1 == v {
		goto i
	}
	f = l1
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if k&1073741824 == 0 {
		goto k
	}
	if f == 0 {
		h = l0
		i = j
		goto b
	}
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+61258)
	a = m.M
a:
	m.G0 = b + 32
	return
i:
	f = 0
	goto j
b:
	m.Env.PyErr_SetObject(m, i, h)
	a = m.M
	goto a
k:
	if -1 < k {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if z&64 == 0 {
		goto d
	}
	if f == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if l&1073741824 == 0 {
		n = l
		goto e
	}
	if e != l0 {
		goto m
	}
	h = l1
	i = l0
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
n:
	m.Env.PyErr_SetObject(m, l0, d)
	a = m.M
	goto f
d:
	K = m.G1
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+48016)
	a = m.M
	goto a
c:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto g
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if F&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	G = m.G1
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, G+96501, b)
	a = m.M
	goto f
h:
	if g == 0 {
		goto a
	}
	c = g
	goto c
e:
	if n&67108864 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		c = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	c = l1
	goto c
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	n = D
	goto e
l:
	B = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	g = B
	goto h
m:
	A = m.Env.PyObject_IsSubclass(m, e, l0)
	a = m.M
	switch A + 1 {
	case 0:
		goto a
	case 1:
		goto p
	default:
		h = l1
		i = e
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	E = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	g = E
	goto h
}
func Fn6156(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, f, j, k, w, x, y, z, e, l, A, B, C, D int32
	var n, o, E, g, c, d, p, q, r, F, G, H, I, J, K, L int32
	var N, s, t, h, i int32
	_ = J
	u = m.G0
	b = u - 32
	m.G0 = b
	v = m.G5
	if l1 == v {
		goto i
	}
	f = l1
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if k&1073741824 == 0 {
		goto k
	}
	if f == 0 {
		h = l0
		i = j
		goto b
	}
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+61258)
	a = m.M
a:
	m.G0 = b + 32
	return
i:
	f = 0
	goto j
b:
	m.Env.PyErr_SetObject(m, i, h)
	a = m.M
	goto a
k:
	if -1 < k {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if z&64 == 0 {
		goto d
	}
	if f == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if l&1073741824 == 0 {
		n = l
		goto e
	}
	if e != l0 {
		goto m
	}
	h = l1
	i = l0
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
n:
	m.Env.PyErr_SetObject(m, l0, d)
	a = m.M
	goto f
d:
	K = m.G1
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+48016)
	a = m.M
	goto a
c:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto g
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if F&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	G = m.G1
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, G+96501, b)
	a = m.M
	goto f
h:
	if g == 0 {
		goto a
	}
	c = g
	goto c
e:
	if n&67108864 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		c = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	c = l1
	goto c
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	n = D
	goto e
l:
	B = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	g = B
	goto h
m:
	A = m.Env.PyObject_IsSubclass(m, e, l0)
	a = m.M
	switch A + 1 {
	case 0:
		goto a
	case 1:
		goto p
	default:
		h = l1
		i = e
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	E = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	g = E
	goto h
}
func Fn6240(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, c int32
	var ad, e, ae, af, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if b == 0 {
		goto b
	}
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	o = m.G5
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = m.Env.PyDict_SetItem(m, b, v, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	B = m.G5
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[102])))
	F = m.G5
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[103])))
	J = m.G5
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[104])))
	O = m.G26
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.Env.PyDict_SetItem(m, b, R, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[106])))
	X = m.G5
	Y = m.Env.PyDict_SetItem(m, b, W, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	ab = m.G5
	ac = m.Env.PyDict_SetItem(m, b, aa, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	ad = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e {
		goto c
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	return c
b:
	h = m.G1
	Fn6255(m, h+87711, 1449, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn6246(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, i, j, k, l, n, o, p, q, r, s, t, u, v, w int32
	var x, y, z, A, B, C, D, E, F, G, H, I, J, K, L, N int32
	var O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab, ac, c int32
	var ad, e, ae, af, f, g, h int32
	b = m.Env.X_PyDict_NewPresized(m, int32(11))
	a = m.M
	if b == 0 {
		goto b
	}
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[96])))
	j = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[97])))
	k = m.Env.PyDict_SetItem(m, b, i, j)
	a = m.M
	if k < 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[98])))
	o = m.G5
	p = m.Env.PyDict_SetItem(m, b, n, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[99])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100])))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	y = m.Env.PyDict_SetItem(m, b, v, x)
	a = m.M
	if y < 0 {
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[101])))
	B = m.G5
	C = m.Env.PyDict_SetItem(m, b, A, B)
	a = m.M
	if C < 0 {
		goto a
	}
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[102])))
	F = m.G5
	G = m.Env.PyDict_SetItem(m, b, E, F)
	a = m.M
	if G < 0 {
		goto a
	}
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[103])))
	J = m.G5
	K = m.Env.PyDict_SetItem(m, b, I, J)
	a = m.M
	if K < 0 {
		goto a
	}
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[104])))
	O = m.G26
	P = m.Env.PyDict_SetItem(m, b, N, O)
	a = m.M
	if P < 0 {
		goto a
	}
	Q = m.G1
	R = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[105])))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	T = *(*int32)(unsafe.Add(a, uint32(S)+12))
	U = m.Env.PyDict_SetItem(m, b, R, T)
	a = m.M
	if U < 0 {
		goto a
	}
	V = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[106])))
	X = m.G5
	Y = m.Env.PyDict_SetItem(m, b, W, X)
	a = m.M
	if Y < 0 {
		goto a
	}
	Z = m.G1
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[107])))
	ab = m.G5
	ac = m.Env.PyDict_SetItem(m, b, aa, ab)
	a = m.M
	if ac < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	ad = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(ad)))
	if 1073741823 < e {
		goto c
	}
	ae = m.G5
	*(*int32)(unsafe.Add(a, uint32(ae))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	af = m.G5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	return c
b:
	h = m.G1
	Fn6255(m, h+87711, 3701, h+2714)
	a = m.M
	return 0
a:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6371(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+3398 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[108])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+958820+h<<2)+uint32(_consts[109]))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6387(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+3404 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[110])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[110]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+958820+h<<2)+uint32(_consts[111]))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6420(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	b = 0
a:
	return b
}
func Fn6456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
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
	t = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if t == 0 {
		goto j
	}
	u = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, t, l2)
	a = m.M
	if u != 0 {
		b = u
		goto a
	}
j:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if v == 0 {
		goto k
	}
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, v, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
k:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if x == 0 {
		goto l
	}
	y = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, x, l2)
	a = m.M
	if y != 0 {
		b = y
		goto a
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if z == 0 {
		goto m
	}
	A = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, z, l2)
	a = m.M
	if A != 0 {
		b = A
		goto a
	}
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B == 0 {
		goto n
	}
	C = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, B, l2)
	a = m.M
	if C != 0 {
		b = C
		goto a
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if D == 0 {
		goto o
	}
	E = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, D, l2)
	a = m.M
	if E != 0 {
		b = E
		goto a
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if F == 0 {
		goto p
	}
	G = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, F, l2)
	a = m.M
	if G != 0 {
		b = G
		goto a
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H == 0 {
		goto q
	}
	I = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if I != 0 {
		b = I
		goto a
	}
q:
	b = 0
a:
	return b
}
func Fn6526(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+3458 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[112])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 48 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[112]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+958820+h<<2)+uint32(_consts[113]))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6546(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+3466 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[114])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[114]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+958820+h<<2)+uint32(_consts[115]))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6561(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+3472 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[116])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[116]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+958820+h<<2)+uint32(_consts[117]))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6696(m *base.Module, l0 int32) {
	a := m.M
	var n, aB, e, Q, R, aC, b, aD, c, aE, aF, aG, aH, S, aI, T int32
	var r, U, s, t, V, W, u, X, aJ, i, Y, v, w, Z, aK, aa int32
	var x, f, aL, aM, aN, o, y, ab, z, ac, aO, ad, A, ae, aP, af int32
	var j, B, aQ, C, ag, aR, d, aS, aT, aU, aV, ah, aW, ai, D, aj int32
	var E, F, ak, al, G, am, aX, k, an, H, I, ao, aY, ap, J, g int32
	var aZ, a0, a1, p, K, aq, L, ar, a2, as, N, at, a3, au, l, O int32
	var a4, P, q, a5, a6, av, aw, ax, a7, a8, h, ay, a9, ba, az, aA int32
	n = 0
	aB = m.G0
	e = aB - 16
	m.G0 = e
	Q = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	if R == n {
		b = n
		goto q
	}
	aC = *(*int32)(unsafe.Add(a, uint32(R)+4))
	b = aC
q:
	aD = m.G15
	c = *(*int32)(unsafe.Add(a, uint32(aD)))
	if b == c {
		q = n
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+84))
	if -1 < aF {
		goto i
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aG&64 == 0 {
		goto i
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if -1 < S {
		goto k
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+87)))
	if aI&64 == 0 {
		goto k
	}
	T = 1
	if b == c {
		i = T
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if r == 0 {
		goto r
	}
	U = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if 1 <= U {
		goto s
	}
	Y = 0
t:
	C = Y
l:
	if C != 0 {
		q = n
		goto h
	}
	if l0 == 0 {
		goto b
	}
	ag = 1
	aR = m.G63
	d = *(*int32)(unsafe.Add(a, uint32(aR)))
	if b == d {
		q = ag
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+84))
	if -1 < aT {
		goto j
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+87)))
	if aU&64 == 0 {
		goto j
	}
	aV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(aV)+84))
	if -1 < ah {
		goto m
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+87)))
	if aW&64 == 0 {
		goto m
	}
	ai = 1
	if b == d {
		k = ai
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if D == 0 {
		goto u
	}
	aj = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if 1 <= aj {
		goto v
	}
	an = 0
w:
	P = an
n:
	if P == 0 {
		goto b
	}
	q = ag
h:
	Fn6697(m, Q, e+12, e+8, e+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn6160(m, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn6160(m, a6)
	a = m.M
	av = m.G1
	if l0 != 0 {
		goto x
	}
	aw = 49206
y:
	if q != 0 {
		goto z
	}
	ax = aw
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = av + ax
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, av+29040, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto B
	}
	Fn6160(m, ay)
	a = m.M
b:
	m.G0 = e + 16
	return
i:
	aQ = m.Env.PyErr_GivenExceptionMatches(m, b, c)
	a = m.M
	C = aQ
	goto l
k:
	if S&67108864 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 <= v {
		goto C
	}
	B = 0
o:
	C = B
	goto l
a:
	Y = i
	goto t
r:
	u = b
D:
	if u == 0 {
		goto E
	}
	X = *(*int32)(unsafe.Add(a, uint32(u)+128))
	if X != c {
		u = X
		goto D
	}
	i = T
	goto a
s:
	s = r + 16
	t = U + -1
F:
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	W = base.B2i32(V == c)
	if V == c {
		i = W
		goto a
	}
	if t != 0 {
		s = s + 4
		t = t + -1
		goto F
	}
	i = W
	goto a
E:
	aJ = m.G23
	i = base.B2i32(c == aJ)
	goto a
C:
	w = c + 16
	Z = v
G:
	aK = *(*int32)(unsafe.Add(a, uint32(w)))
	if b == aK {
		goto H
	}
	aa = Z + -1
	if aa != 0 {
		w = w + 4
		Z = aa
		goto G
	}
	x = 0
I:
	f = *(*int32)(unsafe.Add(a, uint32(c+16+x<<2)))
	aL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if -1 < aM {
		goto d
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+87)))
	if aN&64 == 0 {
		goto d
	}
	o = 1
	if b == f {
		j = o
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if y == 0 {
		goto J
	}
	ab = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ab < 1 {
		goto d
	}
	z = y + 16
	ac = ab
K:
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	if aO == f {
		j = o
		goto e
	}
	ad = ac + -1
	if ad == 0 {
		goto d
	}
	z = z + 4
	ac = ad
	goto K
H:
	B = 1
	goto o
e:
	B = j
	goto o
L:
	j = 0
	goto e
d:
	af = x + 1
	if af != v {
		x = af
		goto I
	}
	goto L
J:
	A = b
M:
	if A == 0 {
		goto N
	}
	ae = *(*int32)(unsafe.Add(a, uint32(A)+128))
	if ae != f {
		A = ae
		goto M
	}
	j = o
	goto e
N:
	aP = m.G23
	if f == aP {
		j = o
		goto e
	}
	goto d
j:
	a4 = m.Env.PyErr_GivenExceptionMatches(m, b, d)
	a = m.M
	P = a4
	goto n
m:
	if ah&67108864 == 0 {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if 1 <= H {
		goto O
	}
	O = 0
p:
	P = O
	goto n
c:
	an = k
	goto w
u:
	G = b
P:
	if G == 0 {
		goto Q
	}
	am = *(*int32)(unsafe.Add(a, uint32(G)+128))
	if am != d {
		G = am
		goto P
	}
	k = ai
	goto c
v:
	E = D + 16
	F = aj + -1
R:
	ak = *(*int32)(unsafe.Add(a, uint32(E)))
	al = base.B2i32(ak == d)
	if ak == d {
		k = al
		goto c
	}
	if F != 0 {
		E = E + 4
		F = F + -1
		goto R
	}
	k = al
	goto c
Q:
	aX = m.G23
	k = base.B2i32(d == aX)
	goto c
O:
	I = d + 16
	ao = H
S:
	aY = *(*int32)(unsafe.Add(a, uint32(I)))
	if b == aY {
		goto T
	}
	ap = ao + -1
	if ap != 0 {
		I = I + 4
		ao = ap
		goto S
	}
	J = 0
U:
	g = *(*int32)(unsafe.Add(a, uint32(d+16+J<<2)))
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+84))
	if -1 < a0 {
		goto f
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+87)))
	if a1&64 == 0 {
		goto f
	}
	p = 1
	if b == g {
		l = p
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if K == 0 {
		goto V
	}
	aq = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if aq < 1 {
		goto f
	}
	L = K + 16
	ar = aq
W:
	a2 = *(*int32)(unsafe.Add(a, uint32(L)))
	if a2 == g {
		l = p
		goto g
	}
	as = ar + -1
	if as == 0 {
		goto f
	}
	L = L + 4
	ar = as
	goto W
T:
	O = 1
	goto p
g:
	O = l
	goto p
X:
	l = 0
	goto g
f:
	au = J + 1
	if au != H {
		J = au
		goto U
	}
	goto X
V:
	N = b
Y:
	if N == 0 {
		goto Z
	}
	at = *(*int32)(unsafe.Add(a, uint32(N)+128))
	if at != g {
		N = at
		goto Y
	}
	l = p
	goto g
Z:
	a3 = m.G23
	if g == a3 {
		l = p
		goto g
	}
	goto f
x:
	aw = 49200
	goto y
z:
	ax = 49237
	goto A
B:
	m.Env.PyException_SetCause(m, h, ay)
	a = m.M
	a9 = m.G6
	ba = *(*int32)(unsafe.Add(a, uint32(a9)))
	m.Env.PyErr_SetObject(m, ba, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < az {
		goto b
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aA
	if aA != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
	goto b
}
func Fn7020(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7023(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn7024(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G36
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+76676, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn7167(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7170(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn7171(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G36
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+76676, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn7323(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7326(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn7327(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G36
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+76676, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn7447(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 827088
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[118]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+827088)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[119])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[120])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[121])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = T | 768
	u = m.Env.PyType_Ready(m, d+827088)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[122]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[118])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn7468(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7471(m *base.Module, l0 int32) {
	a := m.M
	var A, c, B, j, d, n, h, o, i, p, C, q, D, E, F, G int32
	var H, r, g, b, I, k, s, t, J, K, e, f, l, u, v, w int32
	var x, y, z int32
	_ = K
	A = m.G0
	c = A - 16
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if d == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	I = Fn7472(m, l0, c+12)
	a = m.M
	if I != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if d == 0 {
		e = g
		f = b
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if J == b {
		e = g
		f = b
		goto d
	}
	K = m.Env.PyException_SetTraceback(m, d, b)
	a = m.M
	e = g
	f = b
d:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = d
	if l == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
e:
	if e == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	m.G0 = c + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto c
k:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = m.G1
	F = m.G36
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+76676, c)
	a = m.M
	if -1 < H {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	r = 0
	e = r
	f = r
	goto d
j:
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if k == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	goto b
}
func Fn7616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, g, l, L, n, o, h, p, q, r, i, s, t, N int32
	var j, e, c, u, O, v, w, x, y, z, A, B, C, k, D, E int32
	var d, F, G, H, I, f int32
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[123])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, L)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
e:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = I
	goto a
b:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
d:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		f = d
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		f = d
		goto a
	}
	H = e
	I = d
	goto e
f:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		H = b
		I = i
		goto e
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, O, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
c:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, K, e, c, int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		d = k
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn7692(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 830580
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+830580)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[125])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[126])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[127])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128]))) = T | 768
	u = m.Env.PyType_Ready(m, d+830580)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[128]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[124])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn7694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, g, l, L, n, o, h, p, q, r, i, s, t, N int32
	var j, e, c, u, O, v, w, x, y, z, A, B, C, k, D, E int32
	var d, F, G, H, I, f int32
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[129])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, L)
	a = m.M
	if n != 0 {
		goto h
	}
	o = 6
i:
	if n == -1 {
		goto j
	}
	h = o
k:
	if h == 0 {
		goto l
	}
	switch h + -5 {
	default:
	case 1:
		goto m
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= 1073741823 {
		goto n
	}
	return 0
a:
	return f
e:
	m.Env.X_Py_Dealloc(m, H)
	a = m.M
	f = I
	goto a
b:
	j = 0
	e = m.Env.PyFrozenDict_New(m, j)
	a = m.M
	if e == j {
		f = j
		goto a
	}
	c = m.Env.PyList_New(m, l2)
	a = m.M
	if c != 0 {
		goto o
	}
	d = 0
d:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		f = d
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		f = d
		goto a
	}
	H = e
	I = d
	goto e
f:
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N == 0 {
		goto b
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
p:
	return b
l:
	p = l + -1
	if p != 0 {
		g = g + 4
		l = p
		goto g
	}
	goto p
h:
	o = 0
	goto i
j:
	h = 5
	goto k
n:
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	i = 0
	if r == i {
		H = b
		I = i
		goto e
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, O, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
c:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, K, e, c, int32(0))
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		d = k
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn7713(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn7843(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn8021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn8024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, f, t, u, v, w, x, y, z, b, A, B, g, C, D int32
	var E, F, G, h, H, I, J, i, j, K, k, L, N, O, l, P int32
	var Q, R, S, n, o, T, U, p, V, W, d, q, r, e int32
	_, _ = z, G
	s = m.G0
	c = s - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < t {
		g = f
		goto c
	}
	u = m.G8
	if l0 != u {
		goto f
	}
	v = m.G8
	w = m.Env.Py_GenericAlias(m, v, l1)
	a = m.M
	e = w
a:
	m.G0 = c + 16
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = m.G22
	if h == H {
		goto h
	}
	I = m.G22
	J = m.Env.PyType_IsSubtype(m, h, I)
	a = m.M
	if J == 0 {
		goto d
	}
h:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if j&8 == 0 {
		goto d
	}
	if j&32 != 0 {
		k = 0
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = K
i:
	L = *(*int32)(unsafe.Add(a, uint32(i)+4))
	N = m.G1
	O = m.Env.Py_EnterRecursiveCall(m, N+14034)
	a = m.M
	if O == 0 {
		goto j
	}
	d = 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		e = d
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		e = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = d
	goto a
c:
	C = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	D = m.G1
	E = m.G16
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, D+70948, c)
	a = m.M
	e = 0
	goto a
f:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[130])))
	z = m.Env.PyObject_GetOptionalAttr(m, l0, y, c+8)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b != 0 {
		goto g
	}
	A = m.Env.PyErr_Occurred(m)
	a = m.M
	if A != 0 {
		e = 0
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = B
	goto c
d:
	n = c + 12
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(o)+85)))
	if T&8 == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)+28))
	p = *(*int32)(unsafe.Add(a, uint32(b+U)))
	if p == 0 {
		goto e
	}
	V = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, n, -2147483647, 0)
	a = m.M
	d = V
	goto b
j:
	l = m.T0[L].(func(*base.Module, int32, int32) int32)(m, k, l1)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if l != 0 {
		d = l
		goto b
	}
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P != 0 {
		d = 0
		goto b
	}
	Q = m.G1
	R = m.G24
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	m.Env.PyErr_SetString(m, S, Q+53150)
	a = m.M
	d = 0
	goto b
e:
	W = m.Env.PyObject_VectorcallDict(m, b, n, int32(-2147483647), int32(0))
	a = m.M
	d = W
	goto b
}
func Fn8035(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 835640
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[131]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+835640)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[132])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[133])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[134])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135]))) = T | 768
	u = m.Env.PyType_Ready(m, d+835640)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[131])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn8170(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn8232(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+4640 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[136])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[136]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+977172+h<<2+2192))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn8423(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 843224
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[137]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+843224)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[138])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[139])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[140])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))) = T | 768
	u = m.Env.PyType_Ready(m, d+843224)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[137])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn8440(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn8523(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, n, C, h, o, D, p, b, E, F, G, H, I, f, q int32
	var r, J, g, i, s, t, u, v, w, d, x, j, k, l, K, L int32
	var y, z, N, O, c, P, Q int32
	var e float64
	A = m.G5
	if l1 != A {
		goto e
	}
	B = m.G5
	if l0 != B {
		goto c
	}
	return 1
b:
	return 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(P-Q == 0)
a:
	return c
c:
	N = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	O = Fn8524(m, N)
	a = m.M
	c = O
	goto a
e:
	if l0 == l1 {
		c = 1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G25
	if n != C {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto h
	}
	o = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(e, base.F64_convert_i32_s(D*(o-h&3))) != 0 {
		c = o
		goto a
	}
	goto b
g:
	J = m.G27
	if n != J {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != i {
		goto i
	}
	d = int32(uint32(g) >> 3)
j:
	if d == 0 {
		c = 1
		goto a
	}
	if d == 1 {
		goto f
	}
	x = d<<2 + 8
	j = l0 + x
	k = l1 + x
	l = d
k:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	y = K - L
	if uint32(l) < 2 {
		goto l
	}
	z = -4
	if y == 0 {
		j = j + z
		k = k + z
		l = l + -1
		goto k
	}
l:
	return base.B2i32(y == 0)
h:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(e)<<1) {
		goto b
	}
	p = h & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto m
	}
	if 1 < uint32(p) {
		goto b
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
n:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto o
	}
	return -1
m:
	if p == 0 {
		goto b
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto n
o:
	E = m.G26
	if b == E {
		goto d
	}
	F = m.G14
	if b == F {
		goto d
	}
	G = m.G5
	if b != G {
		goto p
	}
d:
	H = m.G26
	f = base.B2i32(b == H)
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = f
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return f
p:
	I = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	f = I
	goto q
i:
	s = 3
	t = g & s
	if t != i&s {
		return 0
	}
	u = 0
	v = 3
	w = int32(uint32(g) >> (uint(v) % 32))
	if base.B2i32(w-int32(uint32(i)>>(uint(v)%32)) != u)&base.B2i32(t != 1) != 0 {
		c = u
		goto a
	}
	d = w
	goto j
}
func Fn8556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn8580(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn8688(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, p, D, h, E, F, G, q, H, I, J, K, e, i, L int32
	var r, j, s, t, u, v, f, w, k, l, n, N, O, o, x, P int32
	var Q, R, g, y, z, S, T, c, A, b, U int32
	var d float64
	B = m.G5
	if l1 == B {
		goto f
	}
	C = m.G14
	if l0 == l1 {
		b = C
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G25
	if p != D {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.G26
	if base.F64_lt(d, base.F64_convert_i32_s(E*(1-h&3))) != 0 {
		b = F
		goto a
	}
c:
	U = m.G14
	return U
a:
	return b
d:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 1
	return c
b:
	T = m.G14
	c = T
	goto d
g:
	S = m.G26
	if z < 0 {
		c = S
		goto d
	}
	goto b
e:
	if g == 0 {
		goto b
	}
	if e&2 != 0 {
		goto j
	}
	y = g
k:
	z = y
	goto g
l:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = Q - R
	goto e
f:
	P = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	b = P
	goto a
h:
	K = m.G27
	if p != K {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != i {
		goto m
	}
	f = int32(uint32(e) >> 3)
n:
	if f == 0 {
		goto b
	}
	if f == 1 {
		goto l
	}
	w = f<<2 + 8
	k = l0 + w
	l = l1 + w
	n = f
o:
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	o = N - O
	if uint32(n) < 2 {
		g = o
		goto e
	}
	x = -4
	if o == 0 {
		k = k + x
		l = l + x
		n = n + -1
		goto o
	}
	g = o
	goto e
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto p
	}
	G = m.G26
	if base.F64_lt(d, float64(0)) == 0 {
		goto c
	}
	b = G
	goto a
p:
	q = h & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto q
	}
	if 1 < uint32(q) {
		goto c
	}
	H = m.G26
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		b = H
		goto a
	}
r:
	J = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	return J
q:
	I = m.G26
	if q == 0 {
		b = I
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto r
m:
	L = m.G26
	r = 3
	j = e & r
	s = i & r
	if uint32(s) < uint32(j) {
		c = L
		goto d
	}
	if uint32(j) < uint32(s) {
		goto b
	}
	t = 3
	u = int32(uint32(e) >> (uint(t) % 32))
	v = (u - int32(uint32(i)>>(uint(t)%32))) * (1 - j)
	if v != 0 {
		z = v
		goto g
	}
	f = u
	goto n
j:
	y = 0 - g
	goto k
}
func Fn8741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, e, f, u, v, w, x, k, y, z, A, i, d, l, n int32
	var B, C, D, g, o, p, h, E, q, j, F, G, H, r, s, I int32
	var J, b int32
	t = m.G0
	c = t - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch f + -128 {
	case 0:
		goto f
	case 1:
		i = f
		goto b
	case 2:
		goto g
	default:
	}
	if f != 8 {
		i = f
		goto b
	}
	u = m.T0[e].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	b = u
a:
	m.G0 = c + 16
	return b
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	E = m.G1
	q = c + 8
	j = *(*int32)(unsafe.Add(a, uint32(h)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[142])))
	if j != F {
		goto h
	}
	r = 24
i:
	s = *(*int32)(unsafe.Add(a, uint32(h+r)))
	if s == 0 {
		goto d
	}
	I = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, h, q, -2147483646, 0)
	a = m.M
	b = I
	goto a
b:
	if i&1 == 0 {
		goto c
	}
	d = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto j
	}
	b = 0
	goto a
e:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if x != 0 {
		goto c
	}
	k = 0
	y = Fn8745(m, l0)
	a = m.M
	if y < k {
		b = k
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if z == 0 {
		goto c
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = A
	goto b
g:
	w = m.T0[e].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, c, 1, 0)
	a = m.M
	b = w
	goto a
f:
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l1, c, 1)
	a = m.M
	b = v
	goto a
j:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l2
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if B&2 == 0 {
		goto l
	}
	C = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, 0)
	a = m.M
	g = C
m:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		b = g
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		b = g
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	b = g
	goto a
l:
	D = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l1, d)
	a = m.M
	g = D
	goto m
d:
	J = m.Env.PyObject_VectorcallDict(m, h, q, int32(-2147483646), int32(0))
	a = m.M
	b = J
	goto a
h:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j)+85)))
	if G&8 == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(j)+28))
	r = H
	goto i
}
func Fn8858(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn9184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn9200(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn9445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, v, w, x, j, y, z, A, B, C, D, c, E, F, k int32
	var G, H, I, l, J, K, L, N, n, g, h, O, P, Q, R, S int32
	var T, o, i, U, V, W, X, Y, p, e, q, Z, r, f, s, t int32
	var d int32
	_, _ = D, Y
	u = m.G0
	b = u - 32
	m.G0 = b
	if l1 == 0 {
		goto d
	}
	v = m.G5
	if l1 != v {
		goto e
	}
d:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[143])))
	c = x
f:
	E = m.G5
	F = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[144])))
	G = *(*int32)(unsafe.Add(a, uint32(k)+12))
	H = m.Env.X_PyDict_GetItem_KnownHash(m, c, k, G)
	a = m.M
	if H != 0 {
		goto g
	}
	I = m.Env.PyErr_Occurred(m)
	a = m.M
	if I == 0 {
		goto h
	}
	m.Env.PyErr_WriteUnraisable(m, int32(0))
	a = m.M
h:
	l = 0
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[144])))
	L = m.Env.PyEval_GetBuiltins(m)
	a = m.M
	N = m.Env.PyDict_SetItem(m, c, K, L)
	a = m.M
	if N < l {
		d = l
		goto a
	}
g:
	if l2 == E {
		goto i
	}
	n = l2
j:
	if l2 != 0 {
		goto k
	}
	g = c
l:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = m.G76
	if h != O {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if P < 1 {
		goto n
	}
	Q = m.G1
	R = m.G16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	m.Env.PyErr_SetString(m, S, Q+26414)
	a = m.M
b:
	d = 0
a:
	m.G0 = b + 32
	return d
c:
	q = b + 24
	Z = m.Env.PyEval_MergeCompilerFlags(m, q)
	a = m.M
	if Z != 0 {
		goto o
	}
	r = 0
p:
	f = m.Env.PyRun_StringFlags(m, p+16, int32(257), c, g, r)
	a = m.M
	if e == 0 {
		d = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < s {
		d = f
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = t
	if t != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = f
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(j)+87)))
	if y&32 != 0 {
		c = l1
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	A = m.G1
	B = m.G16
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+28678, b+16)
	a = m.M
	goto b
i:
	n = c
	goto j
k:
	g = n
	goto l
m:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 64424509440
	o = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if o&268435456 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 256
	i = m.Env.PyUnicode_AsUTF8String(m, l0)
	a = m.M
	if i == 0 {
		goto b
	}
	p = i
	e = i
	goto c
n:
	T = m.Env.PyEval_EvalCode(m, l0, c, g)
	a = m.M
	d = T
	goto a
q:
	if o&134217728 != 0 {
		p = l0
		e = 0
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	V = m.G1
	W = m.G16
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, V+28718, b)
	a = m.M
	goto b
o:
	r = q
	goto p
}
func Fn9492(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, v, f, j, k, w, x, y, z, e, l, A, B, C, D int32
	var n, o, E, g, c, d, p, q, r, F, G, H, I, J, K, L int32
	var N, s, t, h, i int32
	_ = J
	u = m.G0
	b = u - 32
	m.G0 = b
	v = m.G5
	if l1 == v {
		goto i
	}
	f = l1
j:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if k&1073741824 == 0 {
		goto k
	}
	if f == 0 {
		h = l0
		i = j
		goto b
	}
	w = m.G1
	x = m.G16
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+61258)
	a = m.M
a:
	m.G0 = b + 32
	return
i:
	f = 0
	goto j
b:
	m.Env.PyErr_SetObject(m, i, h)
	a = m.M
	goto a
k:
	if -1 < k {
		goto d
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+87)))
	if z&64 == 0 {
		goto d
	}
	if f == 0 {
		goto l
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)+84))
	if l&1073741824 == 0 {
		n = l
		goto e
	}
	if e != l0 {
		goto m
	}
	h = l1
	i = l0
	goto b
f:
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
n:
	m.Env.PyErr_SetObject(m, l0, d)
	a = m.M
	goto f
d:
	K = m.G1
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+48016)
	a = m.M
	goto a
c:
	d = m.Env.PyObject_Call(m, l0, c, int32(0))
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto g
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(r)+87)))
	if F&64 != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	G = m.G1
	H = m.G16
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, G+96501, b)
	a = m.M
	goto f
h:
	if g == 0 {
		goto a
	}
	c = g
	goto c
e:
	if n&67108864 == 0 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		c = l1
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	c = l1
	goto c
p:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+84))
	n = D
	goto e
l:
	B = m.Env.PyTuple_New(m, int32(0))
	a = m.M
	g = B
	goto h
m:
	A = m.Env.PyObject_IsSubclass(m, e, l0)
	a = m.M
	switch A + 1 {
	case 0:
		goto a
	case 1:
		goto p
	default:
		h = l1
		i = e
		goto b
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	E = m.Env.PyTuple_Pack(m, int32(1), b+16)
	a = m.M
	g = E
	goto h
}
func Fn9517(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 860632
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[145]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+860632)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[146])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[147])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[148])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))) = T | 768
	u = m.Env.PyType_Ready(m, d+860632)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[149]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[145])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn9542(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn9710(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn9914(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, b, N, j, k, l, O, n, o, p, P, q, r, s, t int32
	var u, g, v, w, Q, h, f, d, x, R, y, z, A, B, C, D int32
	var i, E, F, e, G, H, I, J, c int32
	var S int64
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[150])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = m.Env.PyObject_HasAttrWithError(m, b, N)
	a = m.M
	if j != 0 {
		goto i
	}
	k = 6
j:
	if j == -1 {
		goto k
	}
	l = k
l:
	switch l {
	default:
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = m.Env.PyObject_HasAttrWithError(m, b, O)
	a = m.M
	if n != 0 {
		goto m
	}
	o = 6
n:
	if n == -1 {
		goto o
	}
	p = o
p:
	switch p {
	default:
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = m.Env.PyObject_HasAttrWithError(m, b, P)
	a = m.M
	if q != 0 {
		goto q
	}
	r = 6
r:
	if q == -1 {
		goto s
	}
	s = r
t:
	switch s {
	default:
		c = b
	case 1, 2, 3, 4:
		goto c
	case 5:
		goto d
	case 6:
		goto e
	}
a:
	return c
g:
	m.Env.X_Py_Dealloc(m, I)
	a = m.M
	c = J
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(3))
	a = m.M
	if d != 0 {
		goto u
	}
	e = 0
f:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		c = e
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		c = e
		goto a
	}
	I = f
	J = e
	goto g
h:
	Q = m.Env.PyErr_Occurred(m)
	a = m.M
	if Q != 0 {
		c = 0
		goto a
	}
	goto b
c:
	base.Wasm_trap_unreachable()
	for {
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		c = 0
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	g = 0
	if u == g {
		I = b
		J = g
		goto g
	}
	c = g
	goto a
i:
	k = 0
	goto j
k:
	l = 5
	goto l
m:
	o = 0
	goto n
o:
	p = 5
	goto p
q:
	r = 0
	goto r
s:
	s = 5
	goto t
u:
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(x))) = S
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
v:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
w:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
x:
	i = m.Env.PyImport_ImportModuleLevelObject(m, l0, L, f, d, int32(0))
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		e = i
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		e = i
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = i
	goto f
}
func Fn10030(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn10292(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn10306(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn10447(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, B, n, C, h, o, D, p, b, E, F, G, H, I, f, q int32
	var r, J, g, i, s, t, u, v, w, d, x, j, k, l, K, L int32
	var y, z, N, O, c, P, Q int32
	var e float64
	A = m.G5
	if l1 != A {
		goto e
	}
	B = m.G5
	if l0 != B {
		goto c
	}
	return 1
b:
	return 0
f:
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	return base.B2i32(P-Q == 0)
a:
	return c
c:
	N = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	O = Fn10399(m, N)
	a = m.M
	c = O
	goto a
e:
	if l0 == l1 {
		c = 1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = m.G25
	if n != C {
		goto g
	}
	e = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto h
	}
	o = 1
	D = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if base.F64_eq(e, base.F64_convert_i32_s(D*(o-h&3))) != 0 {
		c = o
		goto a
	}
	goto b
g:
	J = m.G27
	if n != J {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if g != i {
		goto i
	}
	d = int32(uint32(g) >> 3)
j:
	if d == 0 {
		c = 1
		goto a
	}
	if d == 1 {
		goto f
	}
	x = d<<2 + 8
	j = l0 + x
	k = l1 + x
	l = d
k:
	K = *(*int32)(unsafe.Add(a, uint32(j)))
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	y = K - L
	if uint32(l) < 2 {
		goto l
	}
	z = -4
	if y == 0 {
		j = j + z
		k = k + z
		l = l + -1
		goto k
	}
l:
	return base.B2i32(y == 0)
h:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(e)<<1) {
		goto b
	}
	p = h & 3
	if base.F64_ge(e, float64(0)) == 0 {
		goto m
	}
	if 1 < uint32(p) {
		goto b
	}
	if base.F64_lt(e, float64(1.073741824e+09)) != 0 {
		goto b
	}
n:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(2))
	a = m.M
	if b != 0 {
		goto o
	}
	return -1
m:
	if p == 0 {
		goto b
	}
	if base.F64_gt(e, float64(-1.073741824e+09)) != 0 {
		goto b
	}
	goto n
o:
	E = m.G26
	if b == E {
		goto d
	}
	F = m.G14
	if b == F {
		goto d
	}
	G = m.G5
	if b != G {
		goto p
	}
d:
	H = m.G26
	f = base.B2i32(b == H)
q:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = f
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return f
p:
	I = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	f = I
	goto q
i:
	s = 3
	t = g & s
	if t != i&s {
		return 0
	}
	u = 0
	v = 3
	w = int32(uint32(g) >> (uint(v) % 32))
	if base.B2i32(w-int32(uint32(i)>>(uint(v)%32)) != u)&base.B2i32(t != 1) != 0 {
		c = u
		goto a
	}
	d = w
	goto j
}
func Fn10736(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn11017(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, c, x, y, z, A, j, k, l, n, h, B, o, C, D, E int32
	var F, G, H, I, J, K, L, N, f, p, b, q, O, P, Q, r int32
	var d, i, s, t, u, v, e, g int32
	w = m.G0
	c = w - 16
	m.G0 = c
	x = m.G26
	if l0 == x {
		goto d
	}
	y = m.G14
	if l0 == y {
		goto d
	}
	z = m.G5
	if l0 != z {
		goto h
	}
d:
	A = m.G26
	l = base.B2i32(l0 == A)
i:
	if l != 0 {
		goto j
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		g = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
	g = l0
a:
	m.G0 = c + 16
	return g
k:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e == 1073741823 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	g = d
	goto a
c:
	Fn10682(m, i)
	a = m.M
	s = 0
	Fn10682(m, s)
	a = m.M
	t = m.G1
	Fn10725(m, t+48231, 706, t+3421)
	a = m.M
	g = s
	goto a
h:
	j = 0
	k = m.Env.PyObject_IsTrue(m, l0)
	a = m.M
	if k < j {
		i = j
		goto c
	}
	l = k
	goto i
j:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = m.G33
	if h != B {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		b = l0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
	b = l0
f:
	q = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[152])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	P = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d = Fn10958(m, c+4, 3, Q+11, r<<25>>31+int32(uint32(r)>>2)&7)
	a = m.M
	if d != 0 {
		goto k
	}
	i = b
	goto c
l:
	C = m.G27
	if h != C {
		goto m
	}
	D = m.G27
	E = *(*int32)(unsafe.Add(a, uint32(D)+44))
	F = m.T0[E].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	f = F
g:
	p = 0
	if f == p {
		i = p
		goto c
	}
	b = f
	goto f
m:
	G = m.G25
	if h == G {
		H = m.G25
		I = *(*int32)(unsafe.Add(a, uint32(H)+44))
		J = m.T0[I].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		f = J
		goto g
	}
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[151])))
	N = m.Env.PyObject_Format(m, l0, L)
	a = m.M
	f = N
	goto g
}
func Fn11079(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 883336
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[154]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+883336)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[155])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[156])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[157])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))) = T | 768
	u = m.Env.PyType_Ready(m, d+883336)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[154])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[154])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn11174(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 884504
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[159]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+884504)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[160])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[161])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[162])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))) = T | 768
	u = m.Env.PyType_Ready(m, d+884504)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[163]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[159])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn11450(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn11793(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, p, d, q, r, e, s, t, f, u, v int32
	var g, w, x, h, y, z, i, A, B, j, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = p
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == p {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	return
}
func Fn11824(m *base.Module, l0 int32) {
	a := m.M
	var x, y, z, A, B, C, D, b, i, j, c, k, l, d, n, o int32
	var e, p, q, f, r, s, g, t, u, E, v, h, F, w, G int32
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)+196))
	if y == 0 {
		goto a
	}
	z = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if z != 0 {
		goto a
	}
	A = m.G2
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	C = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if C != A+6691 {
		goto a
	}
	D = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if D != 0 {
		goto h
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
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
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
e:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto g
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	E = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[164])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 40 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[164]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+1024500+h<<2+3820))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn11999(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 1073741823 {
		goto h
	}
	b = l0
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_And(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+52))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 38
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+52))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if k <= 1073741823 {
		goto i
	}
	b = l1
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 1073741823 {
		goto k
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	b = l0
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i&f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	b = l1
	goto a
}
func Fn12176(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, u, d, v, e, f, g, w, h, i, x, y, j, z int32
	var k, l, A, B, n, o, C, p, D, q, E, r, F, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = O
	s = m.G0
	c = s - 16
	m.G0 = c
	t = m.G5
	if l0 == t {
		goto e
	}
	u = m.G5
	if l1 == u {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = v * (1 - d&3)
	if e != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f <= 1073741823 {
		goto h
	}
	b = l0
a:
	m.G0 = c + 16
	return b
e:
	P = m.G5
	Q = m.Env.PyNumber_And(m, P, l1)
	a = m.M
	b = Q
	goto a
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if o == 0 {
		goto b
	}
	C = m.G39
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if C != p {
		b = p
		goto a
	}
	D = m.G39
	q = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < q {
		goto b
	}
	E = m.G39
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = r
	if r != 0 {
		goto b
	}
	F = m.G39
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 38
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	L = m.G16
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+106731, c)
	a = m.M
	b = 0
	goto a
d:
	z = m.G27
	k = *(*int32)(unsafe.Add(a, uint32(z)+48))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if l == 0 {
		goto c
	}
	A = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = A
	goto a
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if y&1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 1073741823 {
		goto i
	}
	b = l1
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = w * (1 - g&3)
	if h != 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto k
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	b = l0
	goto a
j:
	x = m.Env.PyLong_FromSsize_t(m, h&e)
	a = m.M
	b = x
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	b = l1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
}
func Fn12215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, u, v, d, w, e, f, g, x, h, i, y, z, j int32
	var A, k, l, B, C, n, o, D, p, E, q, F, r, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G27
	if t != u {
		goto e
	}
	v = m.G5
	if l1 == v {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e = w * (1 - d&3)
	if e != 0 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f <= 1073741823 {
		goto h
	}
	b = l0
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_And(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(C)+48))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+52))
	if o == 0 {
		goto b
	}
	D = m.G39
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != p {
		b = p
		goto a
	}
	E = m.G39
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < q {
		goto b
	}
	F = m.G39
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	if r != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 38
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	A = m.G27
	k = *(*int32)(unsafe.Add(a, uint32(A)+48))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+52))
	if l == 0 {
		goto c
	}
	B = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = B
	goto a
f:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if z&1 == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 1073741823 {
		goto i
	}
	b = l1
	goto a
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(g) {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	h = x * (1 - g&3)
	if h != 0 {
		goto j
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto k
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	b = l0
	goto a
j:
	y = m.Env.PyLong_FromSsize_t(m, h&e)
	a = m.M
	b = y
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	b = l1
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
}
func Fn12335(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
func Fn12447(m *base.Module) int32 {
	a := m.M
	var w, b, l, n, h, x, o, y, z, A, e, p, q, B, C, D int32
	var r, E, i, s, f, F, G, H, I, J, K, L, N, O, P, Q int32
	var R, t, d, S, T, u, U, V, j, g, v, W, X, k, Y, Z int32
	var aa, ab, c int32
	_, _, _, _ = K, R, V, X
	w = m.G0
	b = w - 32
	m.G0 = b
	l = m.G1
	n = l + 904136
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[165]))) = n
	h = n
d:
	x = *(*int32)(unsafe.Add(a, uint32(h)+168))
	if x != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if o != 0 {
		h = o
		goto d
	}
	y = m.G1
	z = m.Env.PyType_Ready(m, y+904136)
	a = m.M
	j = z
c:
	g = 0
	if g <= j {
		goto f
	}
	c = -1
a:
	m.G0 = b + 32
	return c
e:
	A = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[166])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[167])))
	if B != 0 {
		r = 0
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)+16))
	D = *(*int32)(unsafe.Add(a, uint32(C)+144))
	r = base.B2i32(D == 0)
g:
	if q < 2 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[168])))
	i = e + 20
	s = q + -1
h:
	f = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(f)+85)))
	if F&2 != 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	H = m.G1
	I = m.G16
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+66903, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169]))) = T | 768
	u = m.Env.PyType_Ready(m, d+904136)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[169]))) = U & -513
	if S == 0 {
		j = u
		goto c
	}
	V = m.Env.PyGC_Enable(m)
	a = m.M
	j = u
	goto c
i:
	if r == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if L != 0 {
		N = *(*int32)(unsafe.Add(a, uint32(f)+12))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = E
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = N
		O = m.G1
		P = m.G16
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+66942, b+16)
		a = m.M
		c = -1
		goto a
	}
j:
	t = s + -1
	if t != 0 {
		i = i + 4
		s = t
		goto h
	}
	goto b
f:
	v = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[165])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G18
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G18
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn12457(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G27
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G27
	if d != w {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = x * (1 - e&3)
	if f != 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g <= 1073741823 {
		goto h
	}
	b = l1
a:
	m.G0 = c + 16
	return b
e:
	Q = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = Q
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+60))
	if p == 0 {
		goto b
	}
	D = m.G39
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G39
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G39
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G39
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G16
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+106731, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G27
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+60))
	if n == 0 {
		goto c
	}
	C = m.T0[n].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	b = C
	goto a
f:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A&1 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k <= 1073741823 {
		goto i
	}
	b = l0
	goto a
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	i = y * (1 - h&3)
	if i != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto k
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
j:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
}
