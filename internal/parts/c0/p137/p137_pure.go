//go:build !arm64 && !amd64

package p137

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p136"
	"unsafe"
)

func Fn239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[0])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[1])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&127, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn248(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn491(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G35
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G35
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return base.B2i32(0 < i)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G36
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G36
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G36
	if r != J {
		goto b
	}
	K = Fn424(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G17
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G17
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return base.B2i32(0 < B)
n:
	Q = m.G35
	if s != Q {
		goto b
	}
	R = Fn561(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G37
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G37
	if C != X {
		goto u
	}
	Y = Fn562(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G38
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G38
	if D != ac {
		goto v
	}
	ad = Fn564(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G38
	if C != Z {
		goto b
	}
	aa = Fn563(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G37
	if D != ae {
		goto b
	}
	af = Fn565(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G31
	if b == ag {
		goto f
	}
	ah = m.G30
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G31
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, A, b, B, l, n, q, o, C, D, d, h, E, F, G, i int32
	var r, c, H, I, J, f, j, s, t, k, K, L, N, u, v, w int32
	var e, x, y, z, g int32
	var O int64
	_, _ = G, N
	p = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	B = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	if l3 == p {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 45890
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 122975
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, k+122397, b)
	a = m.M
a:
	z = m.G1
	Fn388(m, z+45879, 465, z+2351)
	a = m.M
	g = 0
b:
	m.G0 = b + 80
	return g
c:
	if c == 0 {
		g = e
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		g = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		g = e
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = e
	goto b
g:
	Fn368(m, f)
	a = m.M
	w = m.G1
	Fn388(m, w+45879, 467, w+2351)
	a = m.M
	e = 0
	goto c
j:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
d:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[3])))
	J = m.G5
	f = m.Env.PyNumber_Power(m, I, c, J)
	a = m.M
	if f == 0 {
		goto g
	}
	j = m.Env.PyNumber_Lshift(m, f, c)
	a = m.M
	if j == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		e = j
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	e = j
	goto c
e:
	if l2 != 1 {
		goto i
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		c = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
	c = i
	goto d
f:
	o = 0
	C = m.G1
	D = Fn524(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, C+45890, o)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D < o {
		goto j
	}
	if l2 != 0 {
		c = d
		goto d
	}
	if d != 0 {
		c = d
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 45890
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 122975
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, h+122397, b+32)
	a = m.M
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
k:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
}
func Fn573(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G35
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G35
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return int32(uint32(i) >> 31)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G36
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G36
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G36
	if r != J {
		goto b
	}
	K = Fn422(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G17
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G17
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return int32(uint32(B) >> 31)
n:
	Q = m.G35
	if s != Q {
		goto b
	}
	R = Fn577(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G37
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G37
	if C != X {
		goto u
	}
	Y = Fn578(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G38
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G38
	if D != ac {
		goto v
	}
	ad = Fn580(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G38
	if C != Z {
		goto b
	}
	aa = Fn579(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G37
	if D != ae {
		goto b
	}
	af = Fn581(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G31
	if b == ag {
		goto f
	}
	ah = m.G30
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G31
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, q, I, J, K, L, r, s, N, e, j, t, k, u, v int32
	var w, x, f, y, l, n, o, O, P, p, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, c, al, am, g, G, i int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G35
	if d != H {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G35
	if q != I {
		goto g
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_le(an, ao) == 0 {
		goto h
	}
	return 1
c:
	return base.B2i32(i < 1)
d:
	if g != 0 {
		goto i
	}
	return 1
j:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto d
a:
	return c
h:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	if b != 0 {
		goto k
	}
	return -1
f:
	L = m.G36
	if d != L {
		goto l
	}
	r = 1
	if l0 == l1 {
		c = r
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G36
	if s != N {
		goto m
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto n
	}
	f = int32(uint32(e) >> 3)
o:
	if f == 0 {
		c = r
		goto a
	}
	if f == 1 {
		goto j
	}
	y = f<<2 + 8
	l = l0 + y
	n = l1 + y
	o = f
p:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(n)))
	p = O - P
	if uint32(o) < 2 {
		g = p
		goto d
	}
	z = -4
	if p == 0 {
		l = l + z
		n = n + z
		o = o + -1
		goto p
	}
	g = p
	goto d
g:
	J = m.G36
	if q != J {
		goto b
	}
	K = Fn560(m, l0, l1)
	a = m.M
	return K
l:
	S = m.G17
	if d != S {
		goto q
	}
	if l0 != l1 {
		goto r
	}
	return 1
m:
	Q = m.G35
	if s != Q {
		goto b
	}
	R = Fn601(m, l0, l1)
	a = m.M
	return R
n:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto c
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto c
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto c
	}
	f = w
	goto o
q:
	W = m.G37
	if d != W {
		goto s
	}
	if l0 != l1 {
		goto t
	}
	return 1
r:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G17
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto u
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
u:
	return base.B2i32(B < 1)
s:
	ab = m.G38
	if d != ab {
		goto b
	}
	if l0 != l1 {
		goto v
	}
	return 1
t:
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G37
	if C == X {
		Y = Fn647(m, l0, l1)
		a = m.M
		return Y
	}
	Z = m.G38
	if C != Z {
		goto b
	}
	aa = Fn648(m, l0, l1)
	a = m.M
	return aa
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G38
	if D == ac {
		ad = Fn649(m, l0, l1)
		a = m.M
		return ad
	}
	ae = m.G37
	if D != ae {
		goto b
	}
	af = Fn650(m, l0, l1)
	a = m.M
	return af
k:
	ag = m.G31
	if b == ag {
		goto e
	}
	ah = m.G30
	if b == ah {
		goto e
	}
	ai = m.G5
	if b != ai {
		goto w
	}
e:
	aj = m.G31
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	if e&2 != 0 {
		goto y
	}
	G = g
z:
	i = G
	goto c
y:
	G = 0 - g
	goto z
}
func Fn894(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, E, b, F, j, k, o, l, G, H, d, f, I, J, K, g int32
	var p, c, q, r, s, L, t, N, h, O, P, Q, u, v, R, w int32
	var x, y, z, A, e, B, C, D, i int32
	var S int64
	_, _ = K, Q
	n = 0
	E = m.G0
	b = E - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	F = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(F)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == n {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, h+122397, b)
	a = m.M
a:
	D = m.G1
	Fn388(m, D+101581, 5937, D+2351)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if -1 < w {
		goto j
	}
	x = m.G1
	Fn388(m, x+101581, 5938, x+2351)
	a = m.M
	e = 0
g:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		i = e
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
k:
	R = m.Env.PyObject_SetAttr(m, c, s, r)
	a = m.M
	w = R
	goto f
l:
	if d == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	s = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[6])))
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(L)+76))
	if t == 0 {
		goto k
	}
	N = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, c, s, r)
	a = m.M
	w = N
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
	c = g
	goto b
e:
	l = 0
	G = m.G1
	H = Fn524(m, l3, l1+l2<<2, b+64, l, b+76, l2, j, G+102489, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if H < l {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 102489
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	I = m.G10
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, f+122397, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
j:
	y = m.G5
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < z {
		e = y
		goto g
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = z + 1
	e = A
	goto g
}
func Fn937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[7])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[8])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&255, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn1038(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn1088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, y, b, z, j, k, n, A, B, d, e, C, D, E, f, o int32
	var c, p, F, G, g, q, r, s, t, u, h, H, I, J, v, w int32
	var x, i int32
	var K int64
	_, _ = E, J
	l = 0
	y = m.G0
	b = y - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	z = m.G1
	K = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = K
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 690
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+122397, b)
	a = m.M
a:
	x = m.G1
	Fn936(m, x+640, 51, x+740)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[10])))
	g = m.Env.PyObject_VectorcallMethod(m, G, b+56, int32(-2147483646), int32(0))
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	s = m.G1
	Fn936(m, s+640, 52, s+740)
	a = m.M
k:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		i = g
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		i = g
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = g
	goto c
d:
	if l2 != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	c = f
	goto b
e:
	A = m.G1
	B = Fn1068(m, l3, l1+l2<<2, b+56, b+52, l2, j, A+690)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if B < 0 {
		goto i
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 690
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 122975
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+122397, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn1122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, B, b, C, l, n, p, D, E, d, g, F, G, H, h, q int32
	var c, I, r, J, s, K, i, L, N, O, t, u, P, e, j, v int32
	var w, x, f, y, z, A, k int32
	var Q int64
	_, _ = H, O
	o = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	C = m.G1
	Q = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	if l3 == o {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto a
	}
	if l == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto i
	default:
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 122975
	L = m.G10
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, i+122397, b)
	a = m.M
a:
	A = m.G1
	Fn936(m, A+104944, 144, A+740)
	a = m.M
	k = 0
c:
	m.G0 = b + 80
	return k
g:
	if e == 0 {
		goto h
	}
	j = m.Env.PyObject_Repr(m, e)
	a = m.M
	if j == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		f = j
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		f = j
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	f = j
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		k = f
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		k = f
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	k = f
	goto c
k:
	P = m.Env.PyObject_GetAttr(m, c, r)
	a = m.M
	e = P
	goto g
l:
	if d == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[11])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = *(*int32)(unsafe.Add(a, uint32(J)+72))
	if s == 0 {
		goto k
	}
	K = m.T0[s].(func(*base.Module, int32, int32) int32)(m, c, r)
	a = m.M
	e = K
	goto g
e:
	if l2 != 1 {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < q {
		c = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = q + 1
	c = h
	goto b
f:
	D = m.G1
	E = Fn1068(m, l3, l1+l2<<2, b+64, b+76, l2, l, D+106022)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g + 106022
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = g + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g + 122975
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, g+122397, b+32)
	a = m.M
	goto a
i:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = p + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	goto f
h:
	Fn912(m, e)
	a = m.M
	x = m.G1
	Fn936(m, x+104944, 145, x+740)
	a = m.M
	f = 0
	goto d
}
func Fn1149(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn1277(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn1333(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, c, l, G, d, j, n, o, e, p, H, k, I, J, b, q int32
	var r, K, L, N, O, h, P, Q, R, s, t, u, v, w, S, T int32
	var f, x, y, z, A, g, B, C, D, E, i int32
	_ = R
	F = m.G0
	c = F - 32
	m.G0 = c
	if l3 == 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if l < 0 {
		goto e
	}
	if l == 0 {
		goto d
	}
	G = m.G1
	Fn1307(m, G+111019, l3)
	a = m.M
e:
	s = m.G1
	Fn1219(m, s+110666, 347, s+2805)
	a = m.M
	i = 0
b:
	m.G0 = c + 32
	return i
c:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	if C != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		i = g
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		i = g
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	i = g
	goto b
a:
	A = m.G1
	Fn1219(m, A+110666, 348, A+2805)
	a = m.M
	g = 0
	goto c
k:
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto h
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	S = m.G31
	T = m.G30
	if u != 0 {
		goto l
	}
	f = S
m:
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < x {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = x + 1
	g = f
	goto c
n:
	t = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	if t < 0 {
		goto k
	}
	u = t
	goto g
d:
	if l2 != 2 {
		goto o
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		o = j
		goto p
	}
	n = j + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	o = n
p:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		k = o
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p + 1
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	k = H
q:
	if 1073741823 < k {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
r:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[12])))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	b = m.Env.PyObject_VectorcallMethod(m, J, c+24, int32(-2147483646), int32(0))
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto i
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = r
	if r != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
i:
	if b == 0 {
		goto a
	}
	K = m.G31
	if b == K {
		goto j
	}
	L = m.G30
	if b == L {
		goto j
	}
	N = m.G5
	if b != N {
		goto n
	}
j:
	O = m.G31
	u = base.B2i32(b == O)
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(c+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 111019
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 30144
	P = m.G10
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = m.Env.PyErr_Format(m, Q, h+122397, c)
	a = m.M
	goto e
l:
	f = T
	goto m
}
func Fn1465(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn1783(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn1879(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[14])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&255, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn1945(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn2012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, Z, o, b, v, aa, w, r, x, ab, y, z, s, A, B, C int32
	var g, D, E, p, ac, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, e, N, ad, O, P, Q, R, S, T, c, ae, k, U int32
	var V, f, W, X, l, n int32
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[15])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto c
	}
	n = 0
d:
	return n
a:
	n = l
	goto d
c:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto b
	}
	e = m.Env.PyList_New(m, l2)
	a = m.M
	if e == 0 {
		f = d
		goto e
	}
	if l2 == 0 {
		c = e
		goto b
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, ad, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
p:
	if l2 == 2 {
		c = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	c = e
b:
	if d != 0 {
		k = d
		goto q
	}
	ae = m.Env.PyImport_ImportModuleLevelObject(m, l0, Z, j, c, l4)
	a = m.M
	k = ae
q:
	if c == 0 {
		f = k
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		f = k
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		l = f
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto a
r:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto s
	}
	return 0
k:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	r = l1
	x = l2
u:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, ab)
	a = m.M
	if y != 0 {
		goto v
	}
	z = 6
w:
	if y == -1 {
		goto x
	}
	s = z
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
t:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto A
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto B
	}
	F = 0
C:
	q = F
A:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
z:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto u
	}
	n = b
	goto d
v:
	z = 0
	goto w
x:
	s = 5
	goto y
B:
	F = -1
	goto C
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn2098(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn2228(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn2835(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn3175(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn3303(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn3358(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn3597(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn3723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, Z, o, b, v, aa, w, r, x, ab, y, z, s, A, B, C int32
	var g, D, E, p, ac, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, e, N, ad, O, P, Q, R, S, T, c, ae, k, U int32
	var V, f, W, X, l, n int32
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[16])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto c
	}
	n = 0
d:
	return n
a:
	n = l
	goto d
c:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto b
	}
	e = m.Env.PyList_New(m, l2)
	a = m.M
	if e == 0 {
		f = d
		goto e
	}
	if l2 == 0 {
		c = e
		goto b
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, ad, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
p:
	if l2 == 2 {
		c = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	c = e
b:
	if d != 0 {
		k = d
		goto q
	}
	ae = m.Env.PyImport_ImportModuleLevelObject(m, l0, Z, j, c, l4)
	a = m.M
	k = ae
q:
	if c == 0 {
		f = k
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		f = k
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		l = f
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto a
r:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto s
	}
	return 0
k:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	r = l1
	x = l2
u:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, ab)
	a = m.M
	if y != 0 {
		goto v
	}
	z = 6
w:
	if y == -1 {
		goto x
	}
	s = z
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
t:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto A
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto B
	}
	F = 0
C:
	q = F
A:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
z:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto u
	}
	n = b
	goto d
v:
	z = 0
	goto w
x:
	s = 5
	goto y
B:
	F = -1
	goto C
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn3745(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn3894(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn3996(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>6) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[17])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[18])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>(uint(O)%32))&1, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>9)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>19)&1023, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn4177(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn4222(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, z, b, A, k, l, o, B, C, d, h, D, E, F, i, p int32
	var c, G, e, q, H, I, f, r, s, t, u, v, j, J, K, L int32
	var w, x, y, g int32
	var N int64
	_, _ = F, L
	n = 0
	z = m.G0
	b = z - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	A = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(A)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
	if l3 == n {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if k < 0 {
		goto a
	}
	if k == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 94073
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j + 122975
	J = m.G10
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, j+122397, b)
	a = m.M
a:
	y = m.G1
	Fn3995(m, y+93474, 123, y+2258)
	a = m.M
	g = 0
b:
	m.G0 = b + 64
	return g
i:
	if d == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
c:
	G = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[20])))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = c
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
	f = m.Env.PyObject_VectorcallMethod(m, I, b+56, int32(-2147483646), int32(0))
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	if f != 0 {
		goto k
	}
	t = m.G1
	Fn3995(m, t+93474, 124, t+2258)
	a = m.M
k:
	if c == 0 {
		g = f
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		g = f
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		g = f
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = f
	goto b
d:
	if l2 != 1 {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		c = i
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	c = i
	goto c
e:
	B = m.G1
	C = Fn4207(m, l3, l1+l2<<2, b+56, b+52, l2, k, B+94073)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if C < 0 {
		goto i
	}
	if l2 != 0 {
		c = d
		goto c
	}
	if d != 0 {
		c = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 94073
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 122975
	D = m.G10
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = m.Env.PyErr_Format(m, E, h+122397, b+32)
	a = m.M
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = l
	goto e
}
func Fn4634(m *base.Module, l0 int32) {
	a := m.M
	var b, o, p, c, q, r, d, s, t, e, u, v, f, w, x, g int32
	var y, z, h, A, B, i, C, D, j, E, F, k, G, H, l, I int32
	var J, n, K, L int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 0
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	m.Env.PyObject_ClearManagedDict(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, e)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 0
		w = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			if x != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, f)
				a = m.M
			}
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = z
			if z != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, g)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
		A = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < A {
		} else {
			B = A + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = B
			if B != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, h)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = 0
		C = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = D
			if D != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, i)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+64)) = 0
		E = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			if F != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, j)
				a = m.M
			}
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+68)) = 0
		G = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < G {
		} else {
			H = G + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = H
			if H != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, k)
				a = m.M
			}
		}
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	if l == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 0
		I = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(l))) = J
			if J != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l)
				a = m.M
			}
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
		K = *(*int32)(unsafe.Add(a, uint32(n)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(n))) = L
			if L != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, n)
				a = m.M
			}
		}
	}
	return
}
func Fn4742(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var G, h, n, H, I, k, J, g, o, p, K, L, N, q, d, O int32
	var r, P, s, Q, R, b, t, u, l, v, S, T, U, V, W, X int32
	var Y, c, Z, w, aa, x, ab, ac, y, ad, ae, af, ag, z, i, A int32
	var B, C, D, E, e, f, F, j int32
	_ = U
	G = m.G0
	h = G - 16
	m.G0 = h
	n = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	I = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22])))
	k = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23])))
	J = *(*int32)(unsafe.Add(a, uint32(k)+12))
	g = m.Env.X_PyDict_GetItem_KnownHash(m, I, k, J)
	a = m.M
	if g == 0 {
		goto h
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		d = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	d = g
c:
	O = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[24])))
	P = *(*int32)(unsafe.Add(a, uint32(d)+4))
	s = *(*int32)(unsafe.Add(a, uint32(P)+72))
	if s == 0 {
		goto i
	}
	Q = m.T0[s].(func(*base.Module, int32, int32) int32)(m, d, r)
	a = m.M
	b = Q
j:
	if b != 0 {
		goto k
	}
	e = d
	f = 0
a:
	Fn4354(m, e)
	a = m.M
	Fn4354(m, f)
	a = m.M
	F = m.G1
	Fn4407(m, F+114099, 503, F+2539)
	a = m.M
	j = 0
b:
	m.G0 = h + 16
	return j
d:
	E = 0
	e = E
	f = E
	goto a
h:
	p = m.Env.PyErr_Occurred(m)
	a = m.M
	if p == 0 {
		goto l
	}
	K = m.G11
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_GivenExceptionMatches(m, p, L)
	a = m.M
	if N == 0 {
		goto d
	}
	m.Env.PyErr_Clear(m)
	a = m.M
l:
	q = Fn4410(m, k)
	a = m.M
	if q == 0 {
		goto d
	}
	d = q
	goto c
i:
	R = m.Env.PyObject_GetAttr(m, d, r)
	a = m.M
	b = R
	goto j
k:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
e:
	l = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if l == 0 {
		v = m.G1
		*(*int32)(unsafe.Add(a, uint32(h))) = v + 25120
		S = m.G15
		T = *(*int32)(unsafe.Add(a, uint32(S)))
		U = m.Env.PyErr_Format(m, T, v+76502, h)
		a = m.M
		e = 0
		f = b
		goto a
	}
	V = m.G5
	if l == V {
		W = m.G1
		X = m.G10
		Y = *(*int32)(unsafe.Add(a, uint32(X)))
		m.Env.PyErr_SetString(m, Y, W+76398)
		a = m.M
		e = 0
		f = b
		goto a
	}
	c = m.Env.PyDict_Copy(m, l)
	a = m.M
	if c == 0 {
		e = 0
		f = b
		goto a
	}
	Z = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(Z)+uint32(_consts[25])))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	if x == 0 {
		goto m
	}
	ab = m.G1
	ac = m.Env.Py_EnterRecursiveCall(m, ab+19140)
	a = m.M
	if ac != 0 {
		e = c
		f = b
		goto a
	}
	y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, b, w, c)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if y != 0 {
		i = y
		goto f
	}
	ad = m.Env.PyErr_Occurred(m)
	a = m.M
	if ad != 0 {
		e = c
		f = b
		goto a
	}
	ae = m.G1
	af = m.G12
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	m.Env.PyErr_SetString(m, ag, ae+55227)
	a = m.M
	e = c
	f = b
	goto a
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
g:
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < C {
		j = i
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	if D != 0 {
		j = i
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto b
m:
	z = m.Env.PyObject_Call(m, b, w, c)
	a = m.M
	if z == 0 {
		e = c
		f = b
		goto a
	}
	i = z
	goto f
}
func Fn4779(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[26])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[27])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&127, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn4906(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[28])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[29])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&127, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn4917(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, e, W, X, c, Y, n, x, Z, d, y, z, A, i, j int32
	var k, B, aa, C, ab, ac, ad, o, D, E, F, p, q, ae, G, H int32
	var f, I, af, r, s, t, J, ag, K, u, L, ah, N, O, ai, aj int32
	var v, P, Q, g, R, w, l, S, T, U, h int32
	_, _ = Y, Z
	V = m.G0
	b = V - 32
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto g
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	h = X
a:
	m.G0 = b + 32
	return h
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(c <= 536870910-e) {
		Y = m.Env.PyErr_NoMemory(m)
		a = m.M
		h = 0
		goto a
	}
	n = c + e
	if n < 6 {
		d = b
		goto d
	}
	x = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if x != 0 {
		d = x
		goto d
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	y = c & 3
	if uint32(c) < 4 {
		D = 0
		goto h
	}
	z = 0
	A = z
	i = z
i:
	j = d + i
	k = l1 + i
	B = 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	C = 4
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ad
	o = A + C
	if c&2147483644 != o {
		A = o
		i = i + B
		goto i
	}
	if y == 0 {
		goto e
	}
	D = o
h:
	E = D << 2
	F = y
	p = d + E
	q = E + l1 + 16
j:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		p = p + G
		q = q + G
		goto j
	}
e:
	f = m.Env.PyTuple_New(m, e)
	a = m.M
	if f != 0 {
		goto k
	}
	g = 0
b:
	if e < 1 {
		goto l
	}
	R = c
	w = d + c<<2
m:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	U = R + 1
	if U < n {
		R = U
		w = w + 4
		goto m
	}
l:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
k:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	af = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if af == I {
		goto n
	}
	r = f + 16
	s = d + c<<2
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		K = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = ag
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		N = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = ah
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	O = 4
	ai = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ai != 0 {
		r = r + O
		s = s + O
		goto o
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	v = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = v
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = v
	goto b
}
func Fn5346(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[30])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[31])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&63, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn5720(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, I, b, f, J, K, n, L, N, O, c, o, e, i, p, P int32
	var q, j, r, Q, s, R, S, g, t, u, v, w, x, y, z, A int32
	var h, B, C, D, k, E, F, d, T, G, U, H int32
	l = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	J = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	switch J {
	case 0:
		goto h
	case 1:
		goto i
	default:
		H = l
	}
j:
	m.G0 = b + 16
	return H
d:
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = U
	goto j
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = -1
	Fn5508(m, l0)
	a = m.M
	goto d
a:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if T == 0 {
		goto b
	}
	G = m.G1
	Fn5697(m)
	a = m.M
	Fn5495(m, G+46342, d, G+1007)
	a = m.M
	goto b
k:
	k = 372
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < E {
		d = k
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		d = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto a
i:
	if l2 != 0 {
		goto l
	}
	d = 372
	goto a
h:
	K = m.G5
	if l2 == K {
		goto m
	}
	n = 370
	if l2 == 0 {
		d = n
		goto a
	}
	L = m.G1
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	m.Env.PyErr_SetString(m, O, L+77816)
	a = m.M
	d = n
	goto a
m:
	c = *(*int32)(unsafe.Add(a, uint32(f)+16))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 1
n:
	e = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if e == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(f)+8))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		q = i
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	q = P
o:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = q
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < r {
		s = j
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = Q
p:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	g = m.Env.PyObject_VectorcallMethod(m, S, b+4, int32(-2147483646), int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto e
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
f:
	x = 372
	if g == 0 {
		d = x
		goto a
	}
	y = Fn5696(m, l0, g, b+12)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = A
	if A != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
g:
	if y == 1 {
		goto q
	}
	if y != 0 {
		d = x
		goto a
	}
	goto b
q:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 1
	goto d
l:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < D {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = D + 1
r:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	goto b
}
func Fn6075(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>6) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[33])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>(uint(O)%32))&1, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>9)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>19)&255, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn6237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[36])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&127, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn7209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[37])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[38])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&255, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn7556(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[39])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[40])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&511, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn7740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[41])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[42])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&255, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn8187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, Z, o, b, v, aa, w, r, x, ab, y, z, s, A, B, C int32
	var g, D, E, p, ac, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, e, N, ad, O, P, Q, R, S, T, c, ae, k, U int32
	var V, f, W, X, l, n int32
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[43])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto c
	}
	n = 0
d:
	return n
a:
	n = l
	goto d
c:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto b
	}
	e = m.Env.PyList_New(m, l2)
	a = m.M
	if e == 0 {
		f = d
		goto e
	}
	if l2 == 0 {
		c = e
		goto b
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, ad, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
p:
	if l2 == 2 {
		c = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	c = e
b:
	if d != 0 {
		k = d
		goto q
	}
	ae = m.Env.PyImport_ImportModuleLevelObject(m, l0, Z, j, c, l4)
	a = m.M
	k = ae
q:
	if c == 0 {
		f = k
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		f = k
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		l = f
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto a
r:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto s
	}
	return 0
k:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	r = l1
	x = l2
u:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, ab)
	a = m.M
	if y != 0 {
		goto v
	}
	z = 6
w:
	if y == -1 {
		goto x
	}
	s = z
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
t:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto A
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto B
	}
	F = 0
C:
	q = F
A:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
z:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto u
	}
	n = b
	goto d
v:
	z = 0
	goto w
x:
	s = 5
	goto y
B:
	F = -1
	goto C
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var Y, Z, o, b, v, aa, w, r, x, ab, y, z, s, A, B, C int32
	var g, D, E, p, ac, F, q, G, H, h, i, I, J, t, K, L int32
	var d, u, j, e, N, ad, O, P, Q, R, S, T, c, ae, k, U int32
	var V, f, W, X, l, n int32
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[44])))
	if l3 != 0 {
		goto i
	}
	o = l0
j:
	b = m.Env.PyImport_GetModule(m, o)
	a = m.M
	if b != 0 {
		goto k
	}
	v = 0
	aa = m.Env.PyErr_Occurred(m)
	a = m.M
	if aa != 0 {
		goto l
	}
	w = v
m:
	h = v
	i = w
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto c
	}
	n = 0
d:
	return n
a:
	n = l
	goto d
c:
	u = 0
	j = m.Env.PyFrozenDict_New(m, u)
	a = m.M
	if j == u {
		l = d
		goto a
	}
	if l1 == 0 {
		c = u
		goto b
	}
	e = m.Env.PyList_New(m, l2)
	a = m.M
	if e == 0 {
		f = d
		goto e
	}
	if l2 == 0 {
		c = e
		goto b
	}
	N = l2 << 2
	if N == 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, ad, l1, N)
n:
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if 1073741823 < P {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = P + 1
o:
	if l2 == 1 {
		c = e
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	if 1073741823 < R {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = R + 1
p:
	if l2 == 2 {
		c = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if 1073741823 < T {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = T + 1
	c = e
b:
	if d != 0 {
		k = d
		goto q
	}
	ae = m.Env.PyImport_ImportModuleLevelObject(m, l0, Z, j, c, l4)
	a = m.M
	k = ae
q:
	if c == 0 {
		f = k
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < U {
		f = k
		goto e
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = V
	if V != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < W {
		l = f
		goto a
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = X
	if X != 0 {
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto a
r:
	t = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		d = t
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		d = t
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = t
	goto c
g:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if I <= 1073741823 {
		goto s
	}
	return 0
k:
	if l1 == 0 {
		goto t
	}
	if l2 == 0 {
		n = b
		goto d
	}
	r = l1
	x = l2
u:
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	y = m.Env.PyObject_HasAttrWithError(m, b, ab)
	a = m.M
	if y != 0 {
		goto v
	}
	z = 6
w:
	if y == -1 {
		goto x
	}
	s = z
y:
	if s == 0 {
		goto z
	}
	switch s + -5 {
	default:
		goto g
	case 1:
		goto r
	}
i:
	o = l3
	goto j
l:
	w = -1
	goto m
t:
	B = m.Env.PyUnicode_FindChar(m, o, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch B + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	C = 0
	g = m.Env.PyUnicode_Substring(m, o, C, B)
	a = m.M
	if g == C {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	p = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if p != 0 {
		q = 1
		goto A
	}
	ac = m.Env.PyErr_Occurred(m)
	a = m.M
	if ac != 0 {
		goto B
	}
	F = 0
C:
	q = F
A:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = p
		i = q
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		h = p
		i = q
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = p
	i = q
	goto f
z:
	A = x + -1
	if A != 0 {
		r = r + 4
		x = A
		goto u
	}
	n = b
	goto d
v:
	z = 0
	goto w
x:
	s = 5
	goto y
B:
	F = -1
	goto C
s:
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn8508(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, x, W, y, n, z, X, A, o, B, Y, C, p int32
	var D, Z, E, q, F, aa, G, r, H, ab, I, s, J, ac, K, L int32
	var N, t, ad, u, g, O, e, v, P, w, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		y = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = x + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < z {
		A = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = z + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < B {
		C = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = B + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		E = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < F {
		G = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = F + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < H {
		I = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = H + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	I = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < J {
		K = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = J + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
a:
	L = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if L != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	N = 0
	if l4 == N {
		e = N
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	O = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if O != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	v = 1
	P = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[45])))
	if e != 0 {
		goto o
	}
	Q = w
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[46])))
	if l4 != 0 {
		goto q
	}
	R = w
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&v, int32(uint32(d)>>(uint(v)%32))&v, int32(uint32(d)>>2)&3, c, int32(0), int32(uint32(d)>>7)&1023, Q, h, h, L, h, h, l2, l3, l3, int32(uint32(d)>>17)&127, R, w)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, O, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn8749(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G36
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G36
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
	Q = m.Env.PyNumber_InPlaceOr(m, l0, l1)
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
	D = m.G41
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G41
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G41
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G41
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 15740
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+122758, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G36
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
func Fn9396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G35
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G35
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_lt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return int32(uint32(i) >> 31)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(0))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G36
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G36
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G36
	if r != J {
		goto b
	}
	K = Fn9398(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G17
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G17
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return int32(uint32(B) >> 31)
n:
	Q = m.G35
	if s != Q {
		goto b
	}
	R = Fn9399(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G37
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G37
	if C != X {
		goto u
	}
	Y = Fn9400(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G38
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G38
	if D != ac {
		goto v
	}
	ad = Fn9402(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G38
	if C != Z {
		goto b
	}
	aa = Fn9401(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G37
	if D != ae {
		goto b
	}
	af = Fn9403(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G31
	if b == ag {
		goto f
	}
	ah = m.G30
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G31
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn9469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, H, r, I, J, K, L, s, N, e, j, t, k, u, v, w int32
	var x, f, l, y, n, o, p, O, P, q, z, Q, R, S, T, U int32
	var A, B, V, W, C, X, Y, Z, aa, ab, D, ac, ad, ae, af, b int32
	var ag, ah, ai, aj, ak, h, E, F, al, am, g, G, i, c int32
	var an, ao float64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = m.G35
	if d != H {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = m.G35
	if r != I {
		goto h
	}
	an = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	ao = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	if base.F64_gt(an, ao) == 0 {
		goto c
	}
	return 1
a:
	return c
d:
	return base.B2i32(0 < i)
e:
	if g == 0 {
		c = l
		goto a
	}
	if e&2 != 0 {
		goto i
	}
	G = g
j:
	i = G
	goto d
k:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = al - am
	goto e
c:
	c = 0
	goto a
b:
	b = m.Env.PyObject_RichCompare(m, l0, l1, int32(4))
	a = m.M
	if b != 0 {
		goto l
	}
	return -1
g:
	L = m.G36
	if d != L {
		goto m
	}
	if l0 == l1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = m.G36
	if s != N {
		goto n
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != j {
		goto o
	}
	f = int32(uint32(e) >> 3)
p:
	l = 0
	if f == l {
		c = l
		goto a
	}
	if f == 1 {
		goto k
	}
	y = f<<2 + 8
	n = l0 + y
	o = l1 + y
	p = f
q:
	O = *(*int32)(unsafe.Add(a, uint32(n)))
	P = *(*int32)(unsafe.Add(a, uint32(o)))
	q = O - P
	if uint32(p) < 2 {
		g = q
		goto e
	}
	z = -4
	if q == 0 {
		n = n + z
		o = o + z
		p = p + -1
		goto q
	}
	g = q
	goto e
h:
	J = m.G36
	if r != J {
		goto b
	}
	K = Fn9277(m, l0, l1)
	a = m.M
	return K
m:
	S = m.G17
	if d != S {
		goto r
	}
	if l0 == l1 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = m.G17
	if T != U {
		goto b
	}
	A = -1
	B = m.Env.PyUnicode_Compare(m, l0, l1)
	a = m.M
	if B != A {
		goto s
	}
	V = m.Env.PyErr_Occurred(m)
	a = m.M
	if V != 0 {
		c = A
		goto a
	}
s:
	return base.B2i32(0 < B)
n:
	Q = m.G35
	if s != Q {
		goto b
	}
	R = Fn9468(m, l0, l1)
	a = m.M
	return R
o:
	t = 3
	k = e & t
	u = j & t
	if !(uint32(k) <= uint32(u)) {
		i = -1
		goto d
	}
	if !(uint32(u) <= uint32(k)) {
		i = 1
		goto d
	}
	v = 3
	w = int32(uint32(e) >> (uint(v) % 32))
	x = (w - int32(uint32(j)>>(uint(v)%32))) * (1 - k)
	if x != 0 {
		i = x
		goto d
	}
	f = w
	goto p
r:
	W = m.G37
	if d != W {
		goto t
	}
	if l0 == l1 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	X = m.G37
	if C != X {
		goto u
	}
	Y = Fn9470(m, l0, l1)
	a = m.M
	return Y
t:
	ab = m.G38
	if d != ab {
		goto b
	}
	if l0 == l1 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ac = m.G38
	if D != ac {
		goto v
	}
	ad = Fn9472(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G38
	if C != Z {
		goto b
	}
	aa = Fn9471(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G37
	if D != ae {
		goto b
	}
	af = Fn9473(m, l0, l1)
	a = m.M
	return af
l:
	ag = m.G31
	if b == ag {
		goto f
	}
	ah = m.G30
	if b == ah {
		goto f
	}
	ai = m.G5
	if b != ai {
		goto w
	}
f:
	aj = m.G31
	h = base.B2i32(b == aj)
x:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		c = h
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		c = h
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return h
w:
	ak = m.Env.PyObject_IsTrue(m, b)
	a = m.M
	h = ak
	goto x
i:
	G = 0 - g
	goto j
}
func Fn9490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, n, x, W, y, o, z, X, A, p, B, Y, C, q int32
	var D, Z, E, r, F, aa, G, s, H, ab, I, t, J, ac, K, L int32
	var N, u, ad, v, g, O, e, h, P, w, Q, i, R, j, k, l int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>3) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < x {
		y = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = x + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	if c == 1 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < z {
		A = o
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = z + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A
	if c == 2 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < B {
		C = p
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = B + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	if c == 3 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		E = q
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = E
	if c == 4 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		G = r
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = F + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = G
	if c == 5 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < H {
		I = s
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = H + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	I = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = I
	if c == 6 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		K = t
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = K
a:
	L = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if L != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	N = 0
	if l4 == N {
		e = N
		goto c
	}
	u = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	v = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, u, v)
	a = m.M
	if g == u {
		f = u
		goto b
	}
	O = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if O != 0 {
		goto m
	}
	k = g
	l = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		f = l
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		f = l
		goto b
	}
	m.Env.X_Py_Dealloc(m, k)
	a = m.M
	f = l
	goto b
c:
	h = 1
	P = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[47])))
	if e != 0 {
		goto o
	}
	Q = w
p:
	i = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[48])))
	if l4 != 0 {
		goto q
	}
	R = w
r:
	j = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&h, int32(uint32(d)>>(uint(h)%32))&h, int32(uint32(d)>>2)&h, c, int32(0), int32(uint32(d)>>6)&1023, Q, i, i, L, i, i, l2, l3, l3, int32(uint32(d)>>16)&127, R, w)
	a = m.M
	if j == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(j)+120)) = 0
s:
	if e == 0 {
		f = j
		goto b
	}
	k = e
	l = j
	goto n
m:
	if v == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, O, int32(0), v)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn9636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn9936(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[49])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&63, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn10023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[51])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[52])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&1023, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn10080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn10225(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, B, b, C, j, k, n, D, E, d, f, F, G, H, g, o int32
	var c, I, p, J, q, K, L, h, N, O, P, r, s, Q, R, t int32
	var u, v, w, x, e, y, z, A, i int32
	var S int64
	_, _ = H, P
	l = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	C = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 41742
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+122397, b)
	a = m.M
a:
	A = m.G1
	Fn10022(m, A+41696, 194, A+1667)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if -1 < t {
		goto j
	}
	u = m.G1
	Fn10022(m, u+41696, 198, u+1667)
	a = m.M
	e = 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		i = e
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
k:
	Q = m.G30
	R = m.Env.PyObject_SetAttr(m, c, p, Q)
	a = m.M
	t = R
	goto f
l:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[54])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+76))
	if q == 0 {
		goto k
	}
	K = m.G30
	L = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, p, K)
	a = m.M
	t = L
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	D = m.G1
	E = Fn10194(m, l3, l1+l2<<2, b+64, b+76, l2, j, D+41742)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 41742
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+122397, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
j:
	v = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		e = v
		goto g
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	e = x
	goto g
}
func Fn10374(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[55])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[56])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&255, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn10460(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[57])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[58])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&511, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn10516(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn10857(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn11078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, B, b, C, j, k, n, D, E, d, f, F, G, H, g, o int32
	var c, I, p, J, q, K, L, h, N, O, P, r, s, Q, R, t int32
	var u, v, w, x, e, y, z, A, i int32
	var S int64
	_, _ = H, P
	l = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	C = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 36983
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+122397, b)
	a = m.M
a:
	A = m.G1
	Fn10781(m, A+36934, 1238, A+884)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if -1 < t {
		goto j
	}
	u = m.G1
	Fn10781(m, u+36934, 1239, u+884)
	a = m.M
	e = 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		i = e
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
k:
	Q = m.G5
	R = m.Env.PyObject_SetAttr(m, c, p, Q)
	a = m.M
	t = R
	goto f
l:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[60])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+76))
	if q == 0 {
		goto k
	}
	K = m.G5
	L = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, p, K)
	a = m.M
	t = L
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	D = m.G1
	E = Fn10947(m, l3, l1+l2<<2, b+64, b+76, l2, j, D+36983)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 36983
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+122397, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
j:
	v = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		e = v
		goto g
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	e = x
	goto g
}
func Fn11134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn11295(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, B, b, C, j, k, n, D, E, d, f, F, G, H, g, o int32
	var c, I, p, J, q, K, L, h, N, O, P, r, s, Q, R, t int32
	var u, v, w, x, e, y, z, A, i int32
	var S int64
	_, _ = H, P
	l = 0
	B = m.G0
	b = B - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	C = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = S
	if l3 == l {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if j < 0 {
		goto a
	}
	if j == 0 {
		goto d
	}
	switch l2 {
	case 0:
		goto e
	case 1:
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 63746
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 122975
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+122397, b)
	a = m.M
a:
	A = m.G1
	Fn11106(m, A+63717, 871, A+2201)
	a = m.M
	i = 0
c:
	m.G0 = b + 80
	return i
f:
	if -1 < t {
		goto j
	}
	u = m.G1
	Fn11106(m, u+63717, 872, u+2201)
	a = m.M
	e = 0
g:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		i = e
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		i = e
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = e
	goto c
k:
	Q = m.G31
	R = m.Env.PyObject_SetAttr(m, c, p, Q)
	a = m.M
	t = R
	goto f
l:
	if d == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	I = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[62])))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	q = *(*int32)(unsafe.Add(a, uint32(J)+76))
	if q == 0 {
		goto k
	}
	K = m.G31
	L = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, p, K)
	a = m.M
	t = L
	goto f
d:
	if l2 != 1 {
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	c = g
	goto b
e:
	D = m.G1
	E = Fn11177(m, l3, l1+l2<<2, b+64, b+76, l2, j, D+63746)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if E < 0 {
		goto l
	}
	if l2 != 0 {
		c = d
		goto b
	}
	if d != 0 {
		c = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+48))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 1
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 63746
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 3117
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 122975
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+122397, b+32)
	a = m.M
	goto a
h:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = n + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = k
	goto e
j:
	v = m.G5
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		e = v
		goto g
	}
	x = m.G5
	*(*int32)(unsafe.Add(a, uint32(x))) = w + 1
	e = x
	goto g
}
func Fn11391(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn11528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[63])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[64])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&511, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn11584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn11759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn12096(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[65])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[66])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&255, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn12150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn12347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, X, x, n, y, Y, z, o, A, Z, B, p int32
	var C, aa, D, q, E, ab, F, r, G, ac, H, s, I, ad, J, K int32
	var L, t, ae, u, g, N, e, O, P, Q, v, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>4) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 3
	P = 1
	Q = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[67])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[68])))
	if l4 != 0 {
		goto q
	}
	S = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&O, int32(uint32(d)>>2)&P, int32(uint32(d)>>(uint(O)%32))&P, c, int32(0), int32(uint32(d)>>7)&1023, R, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>17)&127, S, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn12503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn12726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, e, W, X, c, Y, n, x, Z, d, y, z, A, i, j int32
	var k, B, aa, C, ab, ac, ad, o, D, E, F, p, q, ae, G, H int32
	var f, I, af, r, s, t, J, ag, K, u, L, ah, N, O, ai, aj int32
	var v, P, Q, g, R, w, l, S, T, U, h int32
	_, _ = Y, Z
	V = m.G0
	b = V - 32
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto g
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	h = X
a:
	m.G0 = b + 32
	return h
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(c <= 536870910-e) {
		Y = m.Env.PyErr_NoMemory(m)
		a = m.M
		h = 0
		goto a
	}
	n = c + e
	if n < 6 {
		d = b
		goto d
	}
	x = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if x != 0 {
		d = x
		goto d
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	y = c & 3
	if uint32(c) < 4 {
		D = 0
		goto h
	}
	z = 0
	A = z
	i = z
i:
	j = d + i
	k = l1 + i
	B = 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	C = 4
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ad
	o = A + C
	if c&2147483644 != o {
		A = o
		i = i + B
		goto i
	}
	if y == 0 {
		goto e
	}
	D = o
h:
	E = D << 2
	F = y
	p = d + E
	q = E + l1 + 16
j:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		p = p + G
		q = q + G
		goto j
	}
e:
	f = m.Env.PyTuple_New(m, e)
	a = m.M
	if f != 0 {
		goto k
	}
	g = 0
b:
	if e < 1 {
		goto l
	}
	R = c
	w = d + c<<2
m:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	U = R + 1
	if U < n {
		R = U
		w = w + 4
		goto m
	}
l:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
k:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	af = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if af == I {
		goto n
	}
	r = f + 16
	s = d + c<<2
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		K = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = ag
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		N = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = ah
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	O = 4
	ai = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ai != 0 {
		r = r + O
		s = s + O
		goto o
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	v = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = v
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = v
	goto b
}
func Fn12831(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[69])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[70])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&127, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn13087(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[71])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[72])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&255, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn13099(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, e, W, X, c, Y, n, x, Z, d, y, z, A, i, j int32
	var k, B, aa, C, ab, ac, ad, o, D, E, F, p, q, ae, G, H int32
	var f, I, af, r, s, t, J, ag, K, u, L, ah, N, O, ai, aj int32
	var v, P, Q, g, R, w, l, S, T, U, h int32
	_, _ = Y, Z
	V = m.G0
	b = V - 32
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto g
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	h = X
a:
	m.G0 = b + 32
	return h
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(c <= 536870910-e) {
		Y = m.Env.PyErr_NoMemory(m)
		a = m.M
		h = 0
		goto a
	}
	n = c + e
	if n < 6 {
		d = b
		goto d
	}
	x = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if x != 0 {
		d = x
		goto d
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	y = c & 3
	if uint32(c) < 4 {
		D = 0
		goto h
	}
	z = 0
	A = z
	i = z
i:
	j = d + i
	k = l1 + i
	B = 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	C = 4
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ad
	o = A + C
	if c&2147483644 != o {
		A = o
		i = i + B
		goto i
	}
	if y == 0 {
		goto e
	}
	D = o
h:
	E = D << 2
	F = y
	p = d + E
	q = E + l1 + 16
j:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		p = p + G
		q = q + G
		goto j
	}
e:
	f = m.Env.PyTuple_New(m, e)
	a = m.M
	if f != 0 {
		goto k
	}
	g = 0
b:
	if e < 1 {
		goto l
	}
	R = c
	w = d + c<<2
m:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	U = R + 1
	if U < n {
		R = U
		w = w + 4
		goto m
	}
l:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
k:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	af = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if af == I {
		goto n
	}
	r = f + 16
	s = d + c<<2
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		K = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = ag
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		N = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = ah
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	O = 4
	ai = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ai != 0 {
		r = r + O
		s = s + O
		goto o
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	v = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = v
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = v
	goto b
}
func Fn13249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn13447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, x, c, b, l, y, X, z, n, A, Y, B, o, C, Z, D int32
	var p, E, aa, F, q, G, ab, H, r, I, ac, J, s, K, ad, L int32
	var N, O, t, ae, u, g, P, e, v, Q, w, R, h, S, i, j int32
	var k, T, U, f, V, W int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = 7
	c = int32(uint32(d)>>(uint(x)%32)) & x
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		z = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = X
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		B = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = Y
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < C {
		D = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = Z
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = D
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	E = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < E {
		F = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = aa
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = F
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		H = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	H = ab
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = H
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < I {
		J = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	J = ac
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = J
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < K {
		L = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = K + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	L = ad
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
a:
	N = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if N != 0 {
		goto l
	}
	f = 0
b:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < V {
		goto d
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	if W != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	O = 0
	if l4 == O {
		e = O
		goto c
	}
	t = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ae<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	P = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if P != 0 {
		goto m
	}
	j = g
	k = 0
n:
	T = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < T {
		f = k
		goto b
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = U
	if U != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	v = 3
	Q = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[73])))
	if e != 0 {
		goto o
	}
	R = w
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[74])))
	if l4 != 0 {
		goto q
	}
	S = w
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>(uint(v)%32))&v, int32(uint32(d)>>5)&v, c, int32(0), int32(uint32(d)>>10)&1023, R, h, h, N, h, h, l2, l3, l3, int32(uint32(d)>>20)&255, S, w)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, P, int32(0), u)
	e = g
	goto c
o:
	R = e
	goto p
q:
	S = l4
	goto r
}
func Fn13458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, e, W, X, c, Y, n, x, Z, d, y, z, A, i, j int32
	var k, B, aa, C, ab, ac, ad, o, D, E, F, p, q, ae, G, H int32
	var f, I, af, r, s, t, J, ag, K, u, L, ah, N, O, ai, aj int32
	var v, P, Q, g, R, w, l, S, T, U, h int32
	_, _ = Y, Z
	V = m.G0
	b = V - 32
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto g
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	h = X
a:
	m.G0 = b + 32
	return h
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(c <= 536870910-e) {
		Y = m.Env.PyErr_NoMemory(m)
		a = m.M
		h = 0
		goto a
	}
	n = c + e
	if n < 6 {
		d = b
		goto d
	}
	x = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if x != 0 {
		d = x
		goto d
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	y = c & 3
	if uint32(c) < 4 {
		D = 0
		goto h
	}
	z = 0
	A = z
	i = z
i:
	j = d + i
	k = l1 + i
	B = 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	C = 4
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ad
	o = A + C
	if c&2147483644 != o {
		A = o
		i = i + B
		goto i
	}
	if y == 0 {
		goto e
	}
	D = o
h:
	E = D << 2
	F = y
	p = d + E
	q = E + l1 + 16
j:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		p = p + G
		q = q + G
		goto j
	}
e:
	f = m.Env.PyTuple_New(m, e)
	a = m.M
	if f != 0 {
		goto k
	}
	g = 0
b:
	if e < 1 {
		goto l
	}
	R = c
	w = d + c<<2
m:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	U = R + 1
	if U < n {
		R = U
		w = w + 4
		goto m
	}
l:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
k:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	af = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if af == I {
		goto n
	}
	r = f + 16
	s = d + c<<2
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		K = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = ag
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		N = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = ah
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	O = 4
	ai = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ai != 0 {
		r = r + O
		s = s + O
		goto o
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	v = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = v
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = v
	goto b
}
func Fn13563(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var d, c, b, l, w, W, x, n, y, X, z, o, A, Y, B, p int32
	var C, Z, D, q, E, aa, F, r, G, ab, H, s, I, ac, J, K int32
	var L, t, ad, u, g, N, e, O, P, v, Q, h, R, i, j, k int32
	var S, T, f, U, V int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(uint32(d)>>5) & 7
	b = m.Env.PyTuple_New(m, c)
	a = m.M
	if b == 0 {
		return 0
	}
	if c == 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < w {
		x = l
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = W
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = x
	if c == 1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		z = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = X
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	if c == 2 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		B = o
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = A + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = Y
g:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	if c == 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < C {
		D = p
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = C + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	D = Z
h:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	if c == 4 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < E {
		F = q
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = E + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	F = aa
i:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = F
	if c == 5 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < G {
		H = r
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = G + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	H = ab
j:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = H
	if c == 6 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	I = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < I {
		J = s
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = I + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	J = ac
k:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = J
a:
	K = m.Env.PyDict_SetDefault(m, l5, b, b)
	a = m.M
	if K != 0 {
		goto l
	}
	f = 0
b:
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto d
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	return f
l:
	L = 0
	if l4 == L {
		e = L
		goto c
	}
	t = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	u = ad<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, t, u)
	a = m.M
	if g == t {
		f = t
		goto b
	}
	N = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if N != 0 {
		goto m
	}
	j = g
	k = 0
n:
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < S {
		f = k
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = T
	if T != 0 {
		f = k
		goto b
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	f = k
	goto b
c:
	O = 1
	P = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[75])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[76])))
	if l4 != 0 {
		goto q
	}
	R = v
r:
	i = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&7, int32(uint32(d)>>3)&O, int32(uint32(d)>>4)&O, c, int32(0), int32(uint32(d)>>8)&1023, Q, h, h, K, h, h, l2, l3, l3, int32(uint32(d)>>18)&127, R, v)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(i)+120)) = 0
s:
	if e == 0 {
		f = i
		goto b
	}
	j = e
	k = i
	goto n
m:
	if u == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, N, int32(0), u)
	e = g
	goto c
o:
	Q = e
	goto p
q:
	R = l4
	goto r
}
func Fn13669(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var V, b, e, W, X, c, Y, n, x, Z, d, y, z, A, i, j int32
	var k, B, aa, C, ab, ac, ad, o, D, E, F, p, q, ae, G, H int32
	var f, I, af, r, s, t, J, ag, K, u, L, ah, N, O, ai, aj int32
	var v, P, Q, g, R, w, l, S, T, U, h int32
	_, _ = Y, Z
	V = m.G0
	b = V - 32
	m.G0 = b
	if l2 == 0 {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto g
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	X = m.T0[W].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	h = X
a:
	m.G0 = b + 32
	return h
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if !(c <= 536870910-e) {
		Y = m.Env.PyErr_NoMemory(m)
		a = m.M
		h = 0
		goto a
	}
	n = c + e
	if n < 6 {
		d = b
		goto d
	}
	x = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if x != 0 {
		d = x
		goto d
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	y = c & 3
	if uint32(c) < 4 {
		D = 0
		goto h
	}
	z = 0
	A = z
	i = z
i:
	j = d + i
	k = l1 + i
	B = 16
	aa = *(*int32)(unsafe.Add(a, uint32(k+B)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aa
	C = 4
	ab = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+C))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ad
	o = A + C
	if c&2147483644 != o {
		A = o
		i = i + B
		goto i
	}
	if y == 0 {
		goto e
	}
	D = o
h:
	E = D << 2
	F = y
	p = d + E
	q = E + l1 + 16
j:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = ae
	G = 4
	H = F + -1
	if H != 0 {
		F = H
		p = p + G
		q = q + G
		goto j
	}
e:
	f = m.Env.PyTuple_New(m, e)
	a = m.M
	if f != 0 {
		goto k
	}
	g = 0
b:
	if e < 1 {
		goto l
	}
	R = c
	w = d + c<<2
m:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < S {
		goto c
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	if T != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	U = R + 1
	if U < n {
		R = U
		w = w + 4
		goto m
	}
l:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
k:
	I = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	af = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if af == I {
		goto n
	}
	r = f + 16
	s = d + c<<2
o:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < J {
		K = t
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = J + 1
	ag = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = ag
p:
	*(*int32)(unsafe.Add(a, uint32(s))) = K
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < L {
		N = u
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = ah
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = N
	O = 4
	ai = m.Env.PyDict_Next(m, l2, b+28, b+24, b+20)
	a = m.M
	if ai != 0 {
		r = r + O
		s = s + O
		goto o
	}
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	v = m.T0[aj].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < P {
		g = v
		goto b
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	if Q != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	g = v
	goto b
}
func Fn13795(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, Y, b, u, Z, v, q, w, aa, x, y, r, z, A, B, g int32
	var C, D, o, ab, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, e, L, ac, N, O, P, Q, R, S, c, ad, k, T, U int32
	var f, V, W, l, n int32
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[77])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	u = 0
	Z = m.Env.PyErr_Occurred(m)
	a = m.M
	if Z != 0 {
		goto j
	}
	v = u
k:
	h = u
	i = v
f:
	if i == 1 {
		l = h
		goto a
	}
	if i != -1 {
		d = h
		goto c
	}
	n = 0
d:
	return n
a:
	n = l
	goto d
c:
	t = 0
	j = m.Env.PyFrozenDict_New(m, t)
	a = m.M
	if j == t {
		l = d
		goto a
	}
	if l1 == 0 {
		c = t
		goto b
	}
	e = m.Env.PyList_New(m, l2)
	a = m.M
	if e == 0 {
		f = d
		goto e
	}
	if l2 == 0 {
		c = e
		goto b
	}
	L = l2 << 2
	if L == 0 {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	base.MemoryCopy(m, ac, l1, L)
l:
	N = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if 1073741823 < O {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = O + 1
m:
	if l2 == 1 {
		c = e
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < Q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = Q + 1
n:
	if l2 == 2 {
		c = e
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if 1073741823 < S {
		c = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	c = e
b:
	if d != 0 {
		k = d
		goto o
	}
	ad = m.Env.PyImport_ImportModuleLevelObject(m, l0, Y, j, c, int32(0))
	a = m.M
	k = ad
o:
	if c == 0 {
		f = k
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		f = k
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		f = k
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	f = k
e:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < V {
		l = f
		goto a
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = W
	if W != 0 {
		l = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, j)
	a = m.M
	l = f
	goto a
p:
	s = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		d = s
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		d = s
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = s
	goto c
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H <= 1073741823 {
		goto q
	}
	return 0
i:
	if l1 == 0 {
		goto r
	}
	if l2 == 0 {
		n = b
		goto d
	}
	q = l1
	w = l2
s:
	aa = *(*int32)(unsafe.Add(a, uint32(q)))
	x = m.Env.PyObject_HasAttrWithError(m, b, aa)
	a = m.M
	if x != 0 {
		goto t
	}
	y = 6
u:
	if x == -1 {
		goto v
	}
	r = y
w:
	if r == 0 {
		goto x
	}
	switch r + -5 {
	default:
		goto g
	case 1:
		goto p
	}
j:
	v = -1
	goto k
r:
	A = m.Env.PyUnicode_FindChar(m, l0, int32(46), int32(0), int32(2147483647), int32(1))
	a = m.M
	switch A + 2 {
	case 0:
		goto g
	case 1:
		n = b
		goto d
	default:
	}
	B = 0
	g = m.Env.PyUnicode_Substring(m, l0, B, A)
	a = m.M
	if g == B {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
h:
	o = m.Env.PyImport_GetModule(m, g)
	a = m.M
	if o != 0 {
		p = 1
		goto y
	}
	ab = m.Env.PyErr_Occurred(m)
	a = m.M
	if ab != 0 {
		goto z
	}
	E = 0
A:
	p = E
y:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		h = o
		i = p
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		h = o
		i = p
		goto f
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	h = o
	i = p
	goto f
x:
	z = w + -1
	if z != 0 {
		q = q + 4
		w = z
		goto s
	}
	n = b
	goto d
t:
	y = 0
	goto u
v:
	r = 5
	goto w
z:
	E = -1
	goto A
q:
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		return 0
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	return 0
}
func Fn13891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var W, b, X, c, f, x, Y, Z, n, y, aa, d, z, A, B, i int32
	var j, k, C, ab, D, ac, ad, ae, o, E, F, G, p, q, af, H int32
	var I, e, J, ag, r, s, t, K, ah, L, u, N, ai, O, P, aj int32
	var v, Q, R, g, S, w, l, T, U, V, h int32
	_, _ = Z, aa
	W = m.G0
	b = W - 32
	m.G0 = b
	if l3 != 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	x = X
g:
	Y = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2+16, x, 0)
	a = m.M
	h = Y
a:
	m.G0 = b + 32
	return h
h:
	if c <= 536870910-f {
		goto i
	}
	Z = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
f:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if f != 0 {
		goto h
	}
	x = c
	goto g
i:
	n = c + f
	if n < 6 {
		d = b
		goto d
	}
	y = m.Env.PyMem_Malloc(m, n<<2)
	a = m.M
	if y != 0 {
		d = y
		goto d
	}
	aa = m.Env.PyErr_NoMemory(m)
	a = m.M
	h = 0
	goto a
d:
	if c < 1 {
		goto e
	}
	z = c & 3
	if uint32(c) < 4 {
		E = 0
		goto j
	}
	A = 0
	B = A
	i = A
k:
	j = d + i
	k = l2 + i
	C = 16
	ab = *(*int32)(unsafe.Add(a, uint32(k+C)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ab
	D = 4
	ac = *(*int32)(unsafe.Add(a, uint32(k+20)))
	*(*int32)(unsafe.Add(a, uint32(j+D))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(k+24)))
	*(*int32)(unsafe.Add(a, uint32(j+8))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k+28)))
	*(*int32)(unsafe.Add(a, uint32(j+12))) = ae
	o = B + D
	if c&2147483644 != o {
		B = o
		i = i + C
		goto k
	}
	if z == 0 {
		goto e
	}
	E = o
j:
	F = E << 2
	G = z
	p = d + F
	q = F + l2 + 16
l:
	af = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(p))) = af
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		p = p + H
		q = q + H
		goto l
	}
e:
	e = m.Env.PyTuple_New(m, f)
	a = m.M
	if e != 0 {
		goto m
	}
	g = 0
b:
	if f < 1 {
		goto n
	}
	S = c
	w = d + c<<2
o:
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < T {
		goto c
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = U
	if U != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
c:
	V = S + 1
	if V < n {
		S = V
		w = w + 4
		goto o
	}
n:
	if d == b {
		h = g
		goto a
	}
	m.Env.PyMem_Free(m, d)
	a = m.M
	h = g
	goto a
m:
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	ag = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if ag == J {
		goto p
	}
	r = e + 16
	s = d + c<<2
q:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < K {
		L = t
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = K + 1
	ah = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = ah
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < N {
		O = u
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = N + 1
	ai = *(*int32)(unsafe.Add(a, uint32(b)+24))
	O = ai
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	P = 4
	aj = m.Env.PyDict_Next(m, l3, b+28, b+24, b+20)
	a = m.M
	if aj != 0 {
		r = r + P
		s = s + P
		goto q
	}
p:
	v = m.T0[l0].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, d, c, e)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < Q {
		g = v
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = R
	if R != 0 {
		g = v
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	g = v
	goto b
}
func Fn14089(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, o, Q, R, S, p, q, d, r, s, k, t, T, u, v, b int32
	var U, V, w, x, y, z, c, n, A, B, C, W, h, X, Y, Z int32
	var aa, ab, l, D, E, i, F, G, H, I, J, K, e, L, N, O int32
	var P, g int32
	var f int64
	_ = U
	if l2 == 0 {
		goto d
	}
	j = 0
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o < j {
		g = j
		goto a
	}
	if o == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&4 != 0 {
		goto h
	}
	S = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if S == 0 {
		g = j
		goto a
	}
h:
	p = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if p == 0 {
		g = j
		goto a
	}
	d = p
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
j:
	s = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[78])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[79])))
	if t < 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if T != 56 {
		goto e
	}
	u = m.G1
	v = t + -1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[79]))) = v
	b = *(*int32)(unsafe.Add(a, uint32(u+989924+v<<2)+2104))
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int64)(unsafe.Add(a, uint32(b))) = f
	U = m.Env.PyObject_Init(m, b, k)
	a = m.M
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	c = b
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
n:
	W = m.G2
	h = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[80])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	l = Fn14072(m, X, W+8431, Y, c, Z, aa, ab)
	a = m.M
	if l == 0 {
		i = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = l
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		J = c
		K = l
		goto f
	}
	e = l
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		g = e
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		g = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	g = e
a:
	return g
d:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		d = q
		goto i
	}
	return 0
f:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = K
	goto b
c:
	F = m.G1
	Fn13806(m, F+38585, 107, F+2690)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		e = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	I = 0
	if H != 0 {
		e = I
		goto b
	}
	J = i
	K = I
	goto f
e:
	V = *(*int32)(unsafe.Add(a, uint32(k)+152))
	w = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	if w != 0 {
		c = w
		goto k
	}
	x = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		i = x
		goto c
	}
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(z))) = y + 1
	i = z
	goto c
}
func Fn14097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, o, Q, R, S, p, q, d, r, s, k, t, T, u, v, b int32
	var U, V, w, x, y, z, c, n, A, B, C, W, h, X, Y, Z int32
	var aa, ab, l, D, E, i, F, G, H, I, J, K, e, L, N, O int32
	var P, f int32
	var g int64
	_ = U
	if l2 == 0 {
		goto d
	}
	j = 0
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o < j {
		f = j
		goto a
	}
	if o == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&4 != 0 {
		goto h
	}
	S = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if S == 0 {
		f = j
		goto a
	}
h:
	p = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if p == 0 {
		f = j
		goto a
	}
	d = p
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
j:
	s = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[85])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[86])))
	if t < 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if T != 52 {
		goto e
	}
	u = m.G1
	v = t + -1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[86]))) = v
	b = *(*int32)(unsafe.Add(a, uint32(u+989924+v<<2)+2212))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	U = m.Env.PyObject_Init(m, b, k)
	a = m.M
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	c = b
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
n:
	W = m.G2
	h = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89])))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[90])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	l = Fn14072(m, X, W+8433, Y, c, Z, aa, ab)
	a = m.M
	if l == 0 {
		i = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = l
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		J = c
		K = l
		goto f
	}
	e = l
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		f = e
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		f = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
a:
	return f
d:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		d = q
		goto i
	}
	return 0
f:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = K
	goto b
c:
	F = m.G1
	Fn13806(m, F+38720, 144, F+2690)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		e = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	I = 0
	if H != 0 {
		e = I
		goto b
	}
	J = i
	K = I
	goto f
e:
	V = *(*int32)(unsafe.Add(a, uint32(k)+152))
	w = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	if w != 0 {
		c = w
		goto k
	}
	x = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		i = x
		goto c
	}
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(z))) = y + 1
	i = z
	goto c
}
func Fn14101(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, o, Q, R, S, p, q, d, r, s, k, t, T, u, v, b int32
	var U, V, w, x, y, z, c, n, A, B, C, W, h, X, Y, Z int32
	var aa, ab, l, D, E, i, F, G, H, I, J, K, e, L, N, O int32
	var P, f int32
	var g int64
	_ = U
	if l2 == 0 {
		goto d
	}
	j = 0
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o < j {
		f = j
		goto a
	}
	if o == 0 {
		goto d
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&4 != 0 {
		goto h
	}
	S = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if S == 0 {
		f = j
		goto a
	}
h:
	p = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if p == 0 {
		f = j
		goto a
	}
	d = p
i:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
j:
	s = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[91])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[92])))
	if t < 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if T != 52 {
		goto e
	}
	u = m.G1
	v = t + -1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[92]))) = v
	b = *(*int32)(unsafe.Add(a, uint32(u+989924+v<<2)+2284))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int64)(unsafe.Add(a, uint32(b))) = g
	U = m.Env.PyObject_Init(m, b, k)
	a = m.M
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	c = b
k:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < A {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = A + 1
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = B + 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
n:
	W = m.G2
	h = m.G1
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[93])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[94])))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[95])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	l = Fn14072(m, X, W+8435, Y, c, Z, aa, ab)
	a = m.M
	if l == 0 {
		i = c
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		e = l
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E == 0 {
		J = c
		K = l
		goto f
	}
	e = l
b:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = N
	if N != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
g:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < O {
		f = e
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	if P != 0 {
		f = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = e
a:
	return f
d:
	q = m.Env.PyDict_New(m)
	a = m.M
	if q != 0 {
		d = q
		goto i
	}
	return 0
f:
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	e = K
	goto b
c:
	F = m.G1
	Fn13806(m, F+38862, 160, F+2690)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		e = 0
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	I = 0
	if H != 0 {
		e = I
		goto b
	}
	J = i
	K = I
	goto f
e:
	V = *(*int32)(unsafe.Add(a, uint32(k)+152))
	w = m.T0[V].(func(*base.Module, int32, int32) int32)(m, k, 0)
	a = m.M
	if w != 0 {
		c = w
		goto k
	}
	x = m.G5
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		i = x
		goto c
	}
	z = m.G5
	*(*int32)(unsafe.Add(a, uint32(z))) = y + 1
	i = z
	goto c
}
func Fn14155(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, g, L, j, c, d, N, k, O, l, P, Q, b, n, o, R int32
	var p, q, r, s, t, S, T, U, u, v, w, V, x, W, y, X int32
	var Y, z, A, B, C, D, i, E, F, e, f, G, H, h, I, J int32
	_ = U
	K = m.G0
	g = K - 16
	m.G0 = g
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
g:
	c = l1
	d = 0
b:
	N = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[96])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if l == 0 {
		goto h
	}
	P = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	b = P
i:
	if b == 0 {
		goto j
	}
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	R = m.G5
	if b == R {
		goto k
	}
	if b != l2 {
		goto l
	}
k:
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = b
		f = p
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = b
	f = r
a:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		h = f
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	m.G0 = g + 16
	return h
f:
	F = m.G1
	Fn13806(m, F+5127, E, F+2690)
	a = m.M
	e = b
	f = 0
	goto a
j:
	D = m.G1
	Fn13806(m, D+5127, 640, D+2690)
	a = m.M
	i = 0
	if d == i {
		h = i
		goto d
	}
	e = d
	f = i
	goto a
m:
	V = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[96])))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(W)+76))
	if y == 0 {
		goto n
	}
	X = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, x, l2)
	a = m.M
	z = X
o:
	if 0 <= z {
		goto p
	}
	E = 649
	goto f
h:
	Q = m.Env.PyObject_GetAttr(m, c, k)
	a = m.M
	b = Q
	goto i
l:
	s = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if s == 0 {
		t = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = t + 91054
		S = m.G15
		T = *(*int32)(unsafe.Add(a, uint32(S)))
		U = m.Env.PyErr_Format(m, T, t+76502, g)
		a = m.M
		E = 644
		goto f
	}
	if b == s {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		c = b
		d = b
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		c = b
		d = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = b
	d = b
	goto b
n:
	Y = m.Env.PyObject_SetAttr(m, c, x, l2)
	a = m.M
	z = Y
	goto o
p:
	A = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		e = b
		f = A
		goto a
	}
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(C))) = B + 1
	e = b
	f = C
	goto a
}
func Fn14171(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var K, g, L, j, c, d, N, k, O, l, P, Q, b, n, o, R int32
	var p, q, r, s, t, S, T, U, u, v, w, V, x, W, y, X int32
	var Y, z, A, B, C, D, i, E, F, e, f, G, H, h, I, J int32
	_ = U
	K = m.G0
	g = K - 16
	m.G0 = g
	L = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
g:
	c = l1
	d = 0
b:
	N = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[96])))
	O = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(O)+72))
	if l == 0 {
		goto h
	}
	P = m.T0[l].(func(*base.Module, int32, int32) int32)(m, c, k)
	a = m.M
	b = P
i:
	if b == 0 {
		goto j
	}
	if d == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	R = m.G5
	if b == R {
		goto k
	}
	if b != l2 {
		goto l
	}
k:
	p = m.G5
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < q {
		e = b
		f = p
		goto a
	}
	r = m.G5
	*(*int32)(unsafe.Add(a, uint32(r))) = q + 1
	e = b
	f = r
a:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		h = f
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		h = f
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	h = f
d:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
e:
	m.G0 = g + 16
	return h
f:
	F = m.G1
	Fn13806(m, F+5068, E, F+2690)
	a = m.M
	e = b
	f = 0
	goto a
j:
	D = m.G1
	Fn13806(m, D+5068, 771, D+2690)
	a = m.M
	i = 0
	if d == i {
		h = i
		goto d
	}
	e = d
	f = i
	goto a
m:
	V = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[96])))
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y = *(*int32)(unsafe.Add(a, uint32(W)+76))
	if y == 0 {
		goto n
	}
	X = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, c, x, l2)
	a = m.M
	z = X
o:
	if 0 <= z {
		goto p
	}
	E = 780
	goto f
h:
	Q = m.Env.PyObject_GetAttr(m, c, k)
	a = m.M
	b = Q
	goto i
l:
	s = *(*int32)(unsafe.Add(a, uint32(L)+32))
	if s == 0 {
		t = m.G1
		*(*int32)(unsafe.Add(a, uint32(g))) = t + 91054
		S = m.G15
		T = *(*int32)(unsafe.Add(a, uint32(S)))
		U = m.Env.PyErr_Format(m, T, t+76502, g)
		a = m.M
		E = 775
		goto f
	}
	if b == s {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = u + 1
q:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		c = b
		d = b
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		c = b
		d = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	c = b
	d = b
	goto b
n:
	Y = m.Env.PyObject_SetAttr(m, c, x, l2)
	a = m.M
	z = Y
	goto o
p:
	A = m.G5
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < B {
		e = b
		f = A
		goto a
	}
	C = m.G5
	*(*int32)(unsafe.Add(a, uint32(C))) = B + 1
	e = b
	f = C
	goto a
}
