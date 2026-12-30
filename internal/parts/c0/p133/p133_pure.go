//go:build !arm64 && !amd64

package p133

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c0/p132"
	"unsafe"
)

func Fn244(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn253(m *base.Module, l0 int32) {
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
func Fn496(m *base.Module, l0 int32) {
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
func Fn564(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn429(m, l0, l1)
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
	R = Fn566(m, l0, l1)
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
	Y = Fn567(m, l0, l1)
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
	ad = Fn569(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G38
	if C != Z {
		goto b
	}
	aa = Fn568(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G37
	if D != ae {
		goto b
	}
	af = Fn570(m, l0, l1)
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
func Fn575(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 38868
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 98896
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, k+98279, b)
	a = m.M
a:
	z = m.G1
	Fn393(m, z+38857, 465, z+1936)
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
	Fn373(m, f)
	a = m.M
	w = m.G1
	Fn393(m, w+38857, 467, w+1936)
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
	D = Fn529(m, l3, l1+l2<<2, b+64, o, b+76, l2, l, C+38868, o)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 38868
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, h+98279, b+32)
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
func Fn578(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn427(m, l0, l1)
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
	R = Fn582(m, l0, l1)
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
	Y = Fn583(m, l0, l1)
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
	ad = Fn585(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G38
	if C != Z {
		goto b
	}
	aa = Fn584(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G37
	if D != ae {
		goto b
	}
	af = Fn586(m, l0, l1)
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
func Fn942(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[4])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[5])))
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
func Fn1043(m *base.Module, l0 int32) {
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
func Fn1093(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	K = *(*int64)(unsafe.Add(a, uint32(z)+uint32(_consts[6])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 736
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	H = m.G10
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, h+98279, b)
	a = m.M
a:
	x = m.G1
	Fn941(m, x+706, 51, x+825)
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
	G = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[7])))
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
	Fn941(m, s+706, 52, s+825)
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
	B = Fn1073(m, l3, l1+l2<<2, b+56, b+52, l2, j, A+736)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 736
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, e+98279, b+32)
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
func Fn1154(m *base.Module, l0 int32) {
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
func Fn1282(m *base.Module, l0 int32) {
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
func Fn1470(m *base.Module, l0 int32) {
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
func Fn1727(m *base.Module, l0 int32) {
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
func Fn1872(m *base.Module, l0 int32) {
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
func Fn2226(m *base.Module, l0 int32) {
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
func Fn2407(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn2409(m, l0, l1)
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
	R = Fn2410(m, l0, l1)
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
	Y = Fn2411(m, l0, l1)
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
	ad = Fn2413(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G38
	if C != Z {
		goto b
	}
	aa = Fn2412(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G37
	if D != ae {
		goto b
	}
	af = Fn2414(m, l0, l1)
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
func Fn2480(m *base.Module, l0 int32, l1 int32) int32 {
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
	K = Fn2288(m, l0, l1)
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
	R = Fn2479(m, l0, l1)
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
	Y = Fn2481(m, l0, l1)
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
	ad = Fn2483(m, l0, l1)
	a = m.M
	return ad
u:
	Z = m.G38
	if C != Z {
		goto b
	}
	aa = Fn2482(m, l0, l1)
	a = m.M
	return aa
v:
	ae = m.G37
	if D != ae {
		goto b
	}
	af = Fn2484(m, l0, l1)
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
func Fn2501(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[8])))
	if e != 0 {
		goto o
	}
	Q = w
p:
	i = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[9])))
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
func Fn2510(m *base.Module, l0 int32) {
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
func Fn2666(m *base.Module, l0 int32) {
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
func Fn2796(m *base.Module, l0 int32) {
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
func Fn2877(m *base.Module, l0 int32) {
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
func Fn2947(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[10])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[11])))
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
func Fn2957(m *base.Module, l0 int32) {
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
func Fn3034(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[12])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[13])))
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
func Fn3330(m *base.Module, l0 int32) {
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
func Fn3385(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[14])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[15])))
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
func Fn3395(m *base.Module, l0 int32) {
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
func Fn3471(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[16])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[17])))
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
func Fn3546(m *base.Module, l0 int32) {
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
func Fn3707(m *base.Module, l0 int32) {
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
func Fn3928(m *base.Module, l0 int32) {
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
func Fn3959(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g <= 1073741823 {
		goto h
	}
	b = l0
a:
	m.G0 = c + 16
	return b
e:
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceAnd(m, l0, l1)
	a = m.M
	b = R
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
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 38
	if l2 == 0 {
		goto j
	}
	H = 61
	*(*uint8)(unsafe.Add(a, uint32(c)+13)) = uint8(H)
j:
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = J
	N = m.G1
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	O = m.G10
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+98679, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G36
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
		goto k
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
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j <= 1073741823 {
		goto m
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
	b = l0
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i&f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	b = l1
	goto a
i:
	S = m.Env.PyNumber_And(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn4089(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[18])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 32041
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+98279, b)
	a = m.M
a:
	A = m.G1
	Fn3792(m, A+31992, 1238, A+969)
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
	Fn3792(m, u+31992, 1239, u+969)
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
	p = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[19])))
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
	E = Fn3958(m, l3, l1+l2<<2, b+64, b+76, l2, j, D+32041)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 32041
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+98279, b+32)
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
func Fn4155(m *base.Module, l0 int32) {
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
func Fn4306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[20])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 54000
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+98279, b)
	a = m.M
a:
	A = m.G1
	Fn4117(m, A+53971, 871, A+1880)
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
	Fn4117(m, u+53971, 872, u+1880)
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
	p = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[21])))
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
	E = Fn4188(m, l3, l1+l2<<2, b+64, b+76, l2, j, D+54000)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 54000
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+98279, b+32)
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
func Fn4441(m *base.Module, l0 int32) {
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
func Fn4539(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[22])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[23])))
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
func Fn4609(m *base.Module, l0 int32) {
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
func Fn4847(m *base.Module, l0 int32) {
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
func Fn5052(m *base.Module, l0 int32) {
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
func Fn5107(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[24])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[25])))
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
func Fn5170(m *base.Module, l0 int32) {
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
func Fn5258(m *base.Module, l0 int32) {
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
func Fn5358(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[26])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[27])))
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
func Fn5367(m *base.Module, l0 int32) {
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
func Fn5544(m *base.Module, l0 int32) {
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
func Fn5741(m *base.Module, l0 int32) {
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
func Fn5842(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[28])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[29])))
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
func Fn5853(m *base.Module, l0 int32) {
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
func Fn5936(m *base.Module, l0 int32) {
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
func Fn6008(m *base.Module, l0 int32) {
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
func Fn6098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn6114(m *base.Module, l0 int32) {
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
func Fn6305(m *base.Module, l0 int32) {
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
func Fn6458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[32])))
	if e != 0 {
		goto o
	}
	R = w
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[33])))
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
func Fn6469(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6473(m *base.Module, l0 int32) {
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
func Fn6574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[34])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[35])))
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
func Fn6586(m *base.Module, l0 int32) {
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
func Fn6680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6684(m *base.Module, l0 int32) {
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
func Fn6806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var X, Y, b, u, Z, v, q, w, aa, x, y, r, z, A, B, g int32
	var C, D, o, ab, E, p, F, G, h, i, H, I, s, J, K, d int32
	var t, j, e, L, ac, N, O, P, Q, R, S, c, ad, k, T, U int32
	var f, V, W, l, n int32
	X = m.G1
	Y = *(*int32)(unsafe.Add(a, uint32(X)+uint32(_consts[36])))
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
func Fn7043(m *base.Module, l0 int32) {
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
func Fn7100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[37])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[38])))
	if t < 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if T != 56 {
		goto e
	}
	u = m.G1
	v = t + -1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[38]))) = v
	b = *(*int32)(unsafe.Add(a, uint32(u+825892+v<<2)+2104))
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
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[39])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[40])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[41])))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[42])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	l = Fn7083(m, X, W+3882, Y, c, Z, aa, ab)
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
	Fn6817(m, F+33342, 107, F+2180)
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
func Fn7108(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[44])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[45])))
	if t < 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if T != 52 {
		goto e
	}
	u = m.G1
	v = t + -1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[45]))) = v
	b = *(*int32)(unsafe.Add(a, uint32(u+825892+v<<2)+2212))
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
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[48])))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[49])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	l = Fn7083(m, X, W+3884, Y, c, Z, aa, ab)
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
	Fn6817(m, F+33477, 144, F+2180)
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
func Fn7112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[50])))
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[51])))
	if t < 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if T != 52 {
		goto e
	}
	u = m.G1
	v = t + -1
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[51]))) = v
	b = *(*int32)(unsafe.Add(a, uint32(u+825892+v<<2)+2284))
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
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[52])))
	Z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[53])))
	aa = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[54])))
	ab = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[43])))
	l = Fn7083(m, X, W+3886, Y, c, Z, aa, ab)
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
	Fn6817(m, F+33619, 160, F+2180)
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
func Fn7166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[55])))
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
	Fn6817(m, F+4688, E, F+2180)
	a = m.M
	e = b
	f = 0
	goto a
j:
	D = m.G1
	Fn6817(m, D+4688, 640, D+2180)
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
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[55])))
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
		*(*int32)(unsafe.Add(a, uint32(g))) = t + 74570
		S = m.G15
		T = *(*int32)(unsafe.Add(a, uint32(S)))
		U = m.Env.PyErr_Format(m, T, t+63452, g)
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
func Fn7182(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	k = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[55])))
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
	Fn6817(m, F+4629, E, F+2180)
	a = m.M
	e = b
	f = 0
	goto a
j:
	D = m.G1
	Fn6817(m, D+4629, 771, D+2180)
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
	x = *(*int32)(unsafe.Add(a, uint32(V)+uint32(_consts[55])))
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
		*(*int32)(unsafe.Add(a, uint32(g))) = t + 74570
		S = m.G15
		T = *(*int32)(unsafe.Add(a, uint32(S)))
		U = m.Env.PyErr_Format(m, T, t+63452, g)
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
func Fn7238(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn7242(m *base.Module, l0 int32) {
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
func Fn7330(m *base.Module, l0 int32) {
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
func Fn7407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, d, o, P, j, Q, f, p, q, R, S, T, r, b, U, s int32
	var V, t, W, X, c, h, u, Y, Z, k, l, v, w, x, y, e int32
	var g, z, A, B, i, C, D, E, F, G, H, I, J, K, L, N int32
	var n int32
	O = m.G0
	d = O - 16
	m.G0 = d
	o = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[56])))
	j = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[57])))
	Q = *(*int32)(unsafe.Add(a, uint32(j)+12))
	f = m.Env.X_PyDict_GetItem_KnownHash(m, P, j, Q)
	a = m.M
	if f == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		b = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	b = f
c:
	U = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[58])))
	V = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if t == 0 {
		goto j
	}
	W = m.T0[t].(func(*base.Module, int32, int32) int32)(m, b, s)
	a = m.M
	c = W
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		goto l
	}
	if 1073741823 < h {
		goto d
	}
	u = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
d:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = m.G43
	if Y == Z {
		goto m
	}
	e = 0
	g = c
	z = d + 12
	A = -2147483648
n:
	B = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	i = Fn7319(m, g, z, A)
	a = m.M
	if e == B {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
e:
	if i == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = H
	if H != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, i)
	a = m.M
f:
	I = m.G5
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if 1073741823 < J {
		n = I
		goto g
	}
	K = m.G5
	*(*int32)(unsafe.Add(a, uint32(K))) = J + 1
	n = K
g:
	m.G0 = d + 16
	return n
a:
	N = m.G1
	Fn7320(m, N+67628, 209, N+2004)
	a = m.M
	n = 0
	goto g
i:
	q = m.Env.PyErr_Occurred(m)
	a = m.M
	if q == 0 {
		goto o
	}
	R = m.G11
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = m.Env.PyErr_GivenExceptionMatches(m, q, S)
	a = m.M
	if T == 0 {
		goto a
	}
	m.Env.PyErr_Clear(m)
	a = m.M
o:
	r = Fn7326(m, j)
	a = m.M
	if r == 0 {
		goto a
	}
	b = r
	goto c
j:
	X = m.Env.PyObject_GetAttr(m, b, s)
	a = m.M
	c = X
	goto k
l:
	if 1073741823 < h {
		goto a
	}
	L = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
m:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < v {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = v + 1
p:
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = w + 1
q:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
h:
	e = l
	g = k
	z = d + 8
	A = 1
	goto n
}
func Fn7567(m *base.Module, l0 int32) {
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
func Fn7736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	w = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[59])))
	if e != 0 {
		goto o
	}
	Q = w
p:
	i = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[60])))
	if l4 != 0 {
		goto q
	}
	R = w
r:
	j = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, d&h, int32(uint32(d)>>(uint(h)%32))&h, int32(uint32(d)>>2)&h, c, int32(0), int32(uint32(d)>>6)&1023, Q, i, i, L, i, i, l2, l3, l3, int32(uint32(d)>>16)&63, R, w)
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
func Fn7744(m *base.Module, l0 int32) {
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
func Fn7861(m *base.Module, l0 int32) {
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
func Fn8081(m *base.Module, l0 int32) {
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
func Fn8160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, A, b, B, k, l, q, n, C, D, d, e, E, F, G, f int32
	var r, c, H, s, I, t, J, g, K, L, N, u, v, O, h, o int32
	var P, w, i, x, y, z, j int32
	var Q int64
	_, _ = G, N
	p = 0
	A = m.G0
	b = A - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
	B = m.G1
	Q = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = Q
	if l3 == p {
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
		goto h
	default:
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 17289
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 98896
	K = m.G10
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, g+98279, b)
	a = m.M
a:
	z = m.G1
	Fn7966(m, z+17209, 307, z+1698)
	a = m.M
	j = 0
c:
	m.G0 = b + 80
	return j
f:
	if h == 0 {
		goto g
	}
	o = m.Env.PyList_New(m, int32(1))
	a = m.M
	if o == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(P))) = h
	i = o
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		j = i
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		j = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	j = i
	goto c
k:
	O = m.Env.PyObject_GetAttr(m, c, s)
	a = m.M
	h = O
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
	H = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[62])))
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t = *(*int32)(unsafe.Add(a, uint32(I)+72))
	if t == 0 {
		goto k
	}
	J = m.T0[t].(func(*base.Module, int32, int32) int32)(m, c, s)
	a = m.M
	h = J
	goto f
d:
	if l2 != 1 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
	c = f
	goto b
e:
	n = 0
	C = m.G1
	D = Fn8112(m, l3, l1+l2<<2, b+64, n, b+76, l2, k, C+17289, n)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if D < n {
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
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 17289
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+98279, b+32)
	a = m.M
	goto a
h:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < q {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = q + 1
m:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l
	goto e
g:
	Fn7932(m, h)
	a = m.M
	w = m.G1
	Fn7966(m, w+17209, 309, w+1698)
	a = m.M
	i = 0
	goto j
}
func Fn8518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
func Fn8648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[65])))
	if e != 0 {
		goto o
	}
	R = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[66])))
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
func Fn8659(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn8915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, A, b, B, j, k, o, l, C, D, d, e, E, F, G, f int32
	var p, c, q, r, H, I, g, s, t, u, v, w, h, J, K, L int32
	var x, y, z, i int32
	var N int64
	_, _ = G, L
	n = 0
	A = m.G0
	b = A - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	B = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 10699
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	J = m.G10
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, h+98279, b)
	a = m.M
a:
	z = m.G1
	Fn8843(m, z+10678, 79, z+1735)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
j:
	r = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = H
	I = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[69])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, I, b+56, int32(-2147483646), int32(0))
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	u = m.G1
	Fn8843(m, u+10678, 80, u+1735)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
	goto b
e:
	l = 0
	C = m.G1
	D = Fn8889(m, l3, l1+l2<<2, b+56, l, b+52, l2, j, C+10699, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D < l {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 10699
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+98279, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn9213(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	S = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[70])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 2568
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	N = m.G10
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, h+98279, b)
	a = m.M
a:
	A = m.G1
	Fn9098(m, A+2540, 170, A+1671)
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
	Fn9098(m, u+2540, 171, u+1671)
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
	p = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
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
	E = Fn9184(m, l3, l1+l2<<2, b+64, b+76, l2, j, D+2568)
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 2568
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = f + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f + 98896
	F = m.G10
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_Format(m, G, f+98279, b+32)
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
func Fn9636(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[72])))
	if e != 0 {
		goto o
	}
	Q = v
p:
	h = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[73])))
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
func Fn9910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, A, b, B, j, k, o, l, C, D, d, e, E, F, G, f int32
	var p, c, q, r, H, I, g, s, t, u, v, w, h, J, K, L int32
	var x, y, z, i int32
	var N int64
	_, _ = G, L
	n = 0
	A = m.G0
	b = A - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	B = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	J = m.G10
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, h+98279, b)
	a = m.M
a:
	z = m.G1
	Fn9771(m, z+84054, 168, z+2156)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, I, b+56, int32(-2147483647), r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	u = m.G1
	Fn9771(m, u+84054, 171, u+2156)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
	goto b
e:
	l = 0
	C = m.G1
	D = Fn9873(m, l3, l1+l2<<2, b+56, l, b+52, l2, j, C+84124, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D < l {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 84124
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+98279, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
func Fn9912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, A, b, B, j, k, o, l, C, D, d, e, E, F, G, f int32
	var p, c, q, r, H, I, g, s, t, u, v, w, h, J, K, L int32
	var x, y, z, i int32
	var N int64
	_, _ = G, L
	n = 0
	A = m.G0
	b = A - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = n
	B = m.G1
	N = *(*int64)(unsafe.Add(a, uint32(B)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = N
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
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 1
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 83206
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 98896
	J = m.G10
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	L = m.Env.PyErr_Format(m, K, h+98279, b)
	a = m.M
a:
	z = m.G1
	Fn9771(m, z+83184, 197, z+2156)
	a = m.M
	i = 0
c:
	m.G0 = b + 64
	return i
i:
	if d == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
b:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
j:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = r
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[76])))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = c
	g = m.Env.PyObject_VectorcallMethod(m, I, b+56, int32(-2147483647), r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto f
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	u = m.G1
	Fn9771(m, u+83184, 200, u+2156)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		i = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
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
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
	c = f
	goto b
e:
	l = 0
	C = m.G1
	D = Fn9873(m, l3, l1+l2<<2, b+56, l, b+52, l2, j, C+83206, l)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if D < l {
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
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e + 83206
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = e + 2478
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e + 98896
	E = m.G10
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = m.Env.PyErr_Format(m, F, e+98279, b+32)
	a = m.M
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < o {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = o + 1
l:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = k
	goto e
}
