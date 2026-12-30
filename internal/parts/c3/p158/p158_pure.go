//go:build !arm64 && !amd64

package p158

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p157"
	"unsafe"
)

func Fn280(m *base.Module, l0 int32) {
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
func Fn356(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn366(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn516(m *base.Module) int32 {
	a := m.M
	var p, b, h, q, i, r, j, s, t, u, v, w, x, e, y, k int32
	var z, l, A, B, C, D, E, F, f, G, n, H, o, I, J, K int32
	var L, N, O, c, g, d int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	b = p - 48
	m.G0 = b
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[1])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[2]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[3])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[4]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				g = m.G11
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[7]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[8]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9]))) = o
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[10]))) = c + 877416
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = c + 877212
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = c + 877100
				d = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					J = m.G1
					K = m.G13
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+67487, b+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[9]))) = 0
				d = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				B = m.G1
				C = m.G13
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+67487, b+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[4]))) = 0
			d = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			t = m.G1
			u = m.G13
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+67487, b)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[2]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn556(m *base.Module, l0 int32) {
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
func Fn882(m *base.Module, l0 int32) {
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
func Fn1177(m *base.Module) int32 {
	a := m.M
	var p, b, h, q, i, r, j, s, t, u, v, w, x, e, y, k int32
	var z, l, A, B, C, D, E, F, f, G, n, H, o, I, J, K int32
	var L, N, O, c, g, d int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	b = p - 48
	m.G0 = b
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[13])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[14])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[15]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[17]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[13])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				g = m.G11
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = o
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = c + 884452
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = c + 884192
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = c + 883972
				d = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					J = m.G1
					K = m.G13
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+67487, b+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[22]))) = 0
				d = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				B = m.G1
				C = m.G13
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+67487, b+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[17]))) = 0
			d = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			t = m.G1
			u = m.G13
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+67487, b)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[15]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn1241(m *base.Module, l0 int32) {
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
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[26])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn1644(m *base.Module, l0 int32) {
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
func Fn1679(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[27])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn1830(m *base.Module, l0 int32) {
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
func Fn1868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[28])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn2102(m *base.Module, l0 int32) {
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
func Fn2142(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[29])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn2358(m *base.Module, l0 int32) {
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
func Fn2392(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[30])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn2451(m *base.Module, l0 int32) {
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
func Fn2487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[31])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn2676(m *base.Module, l0 int32) {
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
func Fn2712(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[32])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn2782(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, n, g, o, h, c, p, d, q, D, j, E, r, s, k int32
	var l, F, e, t, u, v, w, x, G, y, H, I, f, J, z, A int32
	var K, L, N, B, i int32
	_, _ = J, N
	C = m.G0
	b = C - 32
	m.G0 = b
	if l3 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto c
	}
	Fn2783(m, l3)
	a = m.M
d:
	B = m.G1
	Fn2648(m, B+92811, 362, B+2613)
	a = m.M
	i = 0
a:
	m.G0 = b + 32
	return i
c:
	switch l2 + -2 {
	case 0:
		h = 0
		goto b
	case 1:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 21920
	J = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto i
	}
	z = f + 5130
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l2 < 2 {
		goto k
	}
	A = 3
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b)
	a = m.M
	goto d
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
n:
	D = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	if h != 0 {
		k = h
		l = j
		goto o
	}
	E = m.G5
	if 1073741823 < j {
		e = E
		goto e
	}
	r = m.G5
	s = j + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	k = r
	l = s
o:
	if 1073741823 < l {
		e = k
		goto e
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = l + 1
	e = k
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	G = m.G5
	if 1073741823 < x {
		i = G
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	H = m.G5
	if y != 0 {
		i = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	I = m.G5
	i = I
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	h = g
	goto b
i:
	z = f + 5883
	goto j
k:
	A = 2
	goto l
}
func Fn2836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, b, n, g, o, h, c, p, d, q, D, j, E, r, s, k int32
	var l, F, e, t, u, v, w, x, G, y, H, I, f, J, z, A int32
	var K, L, N, B, i int32
	_, _ = J, N
	C = m.G0
	b = C - 32
	m.G0 = b
	if l3 == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if n < 0 {
		goto d
	}
	if n == 0 {
		goto c
	}
	Fn2783(m, l3)
	a = m.M
d:
	B = m.G1
	Fn2648(m, B+92747, 2738, B+2613)
	a = m.M
	i = 0
a:
	m.G0 = b + 32
	return i
c:
	switch l2 + -2 {
	case 0:
		h = 0
		goto b
	case 1:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 93909
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 21920
	J = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto i
	}
	z = f + 5130
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l2 < 2 {
		goto k
	}
	A = 3
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	K = m.G12
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+104287, b)
	a = m.M
	goto d
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < q {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 1
n:
	D = m.G5
	j = *(*int32)(unsafe.Add(a, uint32(D)))
	if h != 0 {
		k = h
		l = j
		goto o
	}
	E = m.G5
	if 1073741823 < j {
		e = E
		goto e
	}
	r = m.G5
	s = j + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	k = r
	l = s
o:
	if 1073741823 < l {
		e = k
		goto e
	}
	F = m.G5
	*(*int32)(unsafe.Add(a, uint32(F))) = l + 1
	e = k
e:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto f
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto g
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	G = m.G5
	if 1073741823 < x {
		i = G
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	H = m.G5
	if y != 0 {
		i = H
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	I = m.G5
	i = I
	goto a
h:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		h = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = o + 1
	h = g
	goto b
i:
	z = f + 5883
	goto j
k:
	A = 2
	goto l
}
func Fn2994(m *base.Module) int32 {
	a := m.M
	var f, d, i, u, O, o, p, q, b, v, w, x, y, z, r, P int32
	var s, g, A, e, B, C, D, t, E, j, F, k, l, n, G, H int32
	var c, I, J, h, Q, K, L, N int32
	f = m.Env.PyDict_New(m)
	a = m.M
	if f == 0 {
		return -1
	}
	d = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[33])))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[34])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[35])))
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[38])))
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[41]))) = h
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < K {
		goto d
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = L
	if L != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
d:
	if h != 0 {
		goto f
	}
	N = -1
g:
	return N
e:
	v = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = v + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
i:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	y = m.Env.PyDict_SetDefault(m, f, b, b)
	a = m.M
	if y != 0 {
		goto k
	}
	c = 0
a:
	I = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < I {
		h = c
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	if J != 0 {
		h = c
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	h = c
	goto b
k:
	z = 0
	if i == z {
		e = z
		goto c
	}
	r = 0
	P = *(*int32)(unsafe.Add(a, uint32(i)+8))
	s = P<<1&-4 + 4
	g = m.Env.PyBytes_FromStringAndSize(m, r, s)
	a = m.M
	if g == r {
		c = r
		goto a
	}
	A = m.Env.PyBytes_AsString(m, g)
	a = m.M
	if A != 0 {
		goto l
	}
	l = g
	n = 0
m:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		c = n
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		c = n
		goto a
	}
	m.Env.X_Py_Dealloc(m, l)
	a = m.M
	c = n
	goto a
c:
	B = 0
	C = 3
	D = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[39])))
	if e != 0 {
		goto n
	}
	E = t
o:
	j = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[40])))
	if i != 0 {
		goto p
	}
	F = t
q:
	k = m.Env.PyUnstable_Code_NewWithPosOnlyArgs(m, int32(2), B, int32(1), C, B, C, E, j, j, y, j, j, O, u, u, int32(10), F, t)
	a = m.M
	if k == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 0
r:
	if e == 0 {
		c = k
		goto a
	}
	l = e
	n = k
	goto m
l:
	if s == 0 {
		e = g
		goto c
	}
	base.MemoryFill(m, A, int32(0), s)
	e = g
	goto c
n:
	E = e
	goto o
p:
	F = i
	goto q
f:
	N = 0
	goto g
}
func Fn3096(m *base.Module, l0 int32) {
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
func Fn3134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[42])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	v = *(*int32)(unsafe.Add(a, uint32(l0)+48))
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)+52))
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
	z = *(*int32)(unsafe.Add(a, uint32(l0)+56))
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
	B = *(*int32)(unsafe.Add(a, uint32(l0)+60))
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
	D = *(*int32)(unsafe.Add(a, uint32(l0)+64))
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
	F = *(*int32)(unsafe.Add(a, uint32(l0)+68))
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
	H = *(*int32)(unsafe.Add(a, uint32(l0)+72))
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
func Fn3312(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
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
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
func Fn3518(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[43])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn3633(m *base.Module, l0 int32) {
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
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[44])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[45])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn4182(m *base.Module) int32 {
	a := m.M
	var q, b, h, r, i, s, j, t, u, v, w, x, y, e, z, k int32
	var A, l, B, C, D, E, F, G, f, H, n, I, o, J, K, L int32
	var N, O, P, c, Q, g, p, d int32
	_, _, _, _, _, _ = s, x, A, F, I, O
	q = m.G0
	b = q - 48
	m.G0 = b
	h = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[46])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[47])))
	s = m.Env.PyObject_GetOptionalAttr(m, r, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[48]))) = j
		z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[46])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
		A = m.Env.PyObject_GetOptionalAttr(m, z, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[50]))) = l
			H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[46])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[51])))
			I = m.Env.PyObject_GetOptionalAttr(m, H, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				Q = m.G32
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = Q
				g = m.G11
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56]))) = o
				p = c + 912412
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = p
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[58]))) = c + 912620
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[59]))) = p
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[60]))) = c + 912352
				d = 0
			} else {
				J = m.Env.PyErr_Occurred(m)
				a = m.M
				if J != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					K = m.G1
					L = m.G13
					N = *(*int32)(unsafe.Add(a, uint32(L)))
					O = m.Env.PyErr_Format(m, N, K+67487, b+32)
					a = m.M
				}
				P = m.G1
				*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[56]))) = 0
				d = -1
			}
		} else {
			B = m.Env.PyErr_Occurred(m)
			a = m.M
			if B != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				C = m.G1
				D = m.G13
				E = *(*int32)(unsafe.Add(a, uint32(D)))
				F = m.Env.PyErr_Format(m, E, C+67487, b+16)
				a = m.M
			}
			G = m.G1
			*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[50]))) = 0
			d = -1
		}
	} else {
		t = m.Env.PyErr_Occurred(m)
		a = m.M
		if t != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			u = m.G1
			v = m.G13
			w = *(*int32)(unsafe.Add(a, uint32(v)))
			x = m.Env.PyErr_Format(m, w, u+67487, b)
			a = m.M
		}
		y = m.G1
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[48]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn4215(m *base.Module, l0 int32) {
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
func Fn4248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[61])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn4364(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceOr(m, l0, l1)
	a = m.M
	b = R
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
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
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto k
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
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto m
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
i:
	S = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn4379(m *base.Module, l0 int32) {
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
func Fn4416(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[62])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn4545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, F, p, q, i, r, G, s, t, f, H, I, u, v, w int32
	var x, y, c, z, g, J, K, L, N, b, k, l, A, h, d, e int32
	var B, C, D, E, j int32
	_ = H
	if l2 == 0 {
		goto c
	}
	n = 0
	o = m.Env.PyDict_Size(m, l2)
	a = m.M
	if o < n {
		j = n
		goto a
	}
	if o == 0 {
		goto c
	}
	F = m.G1
	Fn4529(m, F+15559, l2)
	a = m.M
	return 0
a:
	return j
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p + 1
g:
	q = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[63])))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[64])))
	if r < 1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if G != 12 {
		goto d
	}
	s = m.G1
	t = r + -1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[64]))) = t
	f = *(*int32)(unsafe.Add(a, uint32(s+912836+t<<2)+3072))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	H = m.Env.PyObject_Init(m, f, i)
	a = m.M
	m.Env.PyObject_GC_Track(m, f)
	a = m.M
	c = f
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < z {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z + 1
i:
	g = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[65])))
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[66])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[67])))
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[68])))
	b = Fn4358(m, g+743296, J, c, K, L, N)
	a = m.M
	if b != 0 {
		goto j
	}
	k = c
	l = 538
e:
	A = m.G1
	Fn4346(m, A+15552, l, A+2225)
	a = m.M
	d = k
	e = 0
b:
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
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < D {
		j = e
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = E
	if E != 0 {
		j = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	j = e
	goto a
j:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= h {
		d = c
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	if h == 1073741823 {
		d = c
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		d = c
		e = b
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = c
	e = b
	goto b
d:
	I = *(*int32)(unsafe.Add(a, uint32(i)+152))
	u = m.T0[I].(func(*base.Module, int32, int32) int32)(m, i, 0)
	a = m.M
	if u != 0 {
		c = u
		goto h
	}
	v = 533
	w = m.G5
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < x {
		k = w
		l = v
		goto e
	}
	y = m.G5
	*(*int32)(unsafe.Add(a, uint32(y))) = x + 1
	k = y
	l = v
	goto e
}
func Fn4656(m *base.Module, l0 int32) {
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
func Fn4693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[69])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn4755(m *base.Module) int32 {
	a := m.M
	var p, b, h, q, i, r, j, s, t, u, v, w, x, e, y, k int32
	var z, l, A, B, C, D, E, F, f, G, n, H, o, I, J, K int32
	var L, N, O, c, P, g, d int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	b = p - 48
	m.G0 = b
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[70])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[71])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[72]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[73])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[75])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				P = m.G32
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = P
				g = m.G11
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[79]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[80]))) = o
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81]))) = c + 918240
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[82]))) = c + 918912
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[83]))) = c + 918580
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[84]))) = c + 918504
				d = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					J = m.G1
					K = m.G13
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+67487, b+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[80]))) = 0
				d = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				B = m.G1
				C = m.G13
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+67487, b+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[74]))) = 0
			d = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			t = m.G1
			u = m.G13
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+67487, b)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[72]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn4756(m *base.Module) int32 {
	a := m.M
	var z, b, f, A, g, h, B, i, j, d, C, k, D, l, e, n int32
	var E, o, F, p, G, q, H, r, s, I, t, u, J, v, w, c int32
	var x, y int32
	var K int64
	z = m.G0
	b = z - 16
	m.G0 = b
	f = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87])))
	i = m.G5
	j = m.Env.PySlice_New(m, i, B, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[88]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	K = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[90])))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	k = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[91]))) = k
	if k == 0 {
		goto a
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	l = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[92])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	n = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[93]))) = n
	if n == 0 {
		goto a
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	o = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[94])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[95]))) = p
	if p == 0 {
		goto a
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	q = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[97]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[98]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[99])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[100]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[96])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	x = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[101]))) = x
	if x != 0 {
		y = 0
		goto b
	}
a:
	y = -1
b:
	m.G0 = b + 16
	return y
}
func Fn4804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[102])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn5035(m *base.Module, l0 int32) {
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
func Fn5085(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[103])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn5262(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[104])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn5376(m *base.Module, l0 int32) {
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
func Fn5422(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[105])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn5502(m *base.Module, l0 int32) {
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
func Fn5549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[106])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn5709(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[107])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn5755(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, l, n, o, g, p, I, q, r, b, J, K, s, t, u, v int32
	var c, w, L, h, N, O, x, P, i, y, z, f, A, B, C, D int32
	var E, F, d, G, H, j int32
	var e int64
	_ = J
	if l2 == 0 {
		goto d
	}
	k = 0
	l = m.Env.PyDict_Size(m, l2)
	a = m.M
	if l < k {
		j = k
		goto a
	}
	if l == 0 {
		goto d
	}
	Fn5756(m, l2)
	a = m.M
	return 0
a:
	return j
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
g:
	o = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[108])))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[109])))
	if p < 1 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if I != 60 {
		goto e
	}
	q = m.G1
	r = p + -1
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109]))) = r
	b = *(*int32)(unsafe.Add(a, uint32(q+923956+r<<2)+512))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = e
	J = m.Env.PyObject_Init(m, b, g)
	a = m.M
	m.Env.PyObject_GC_Track(m, b)
	a = m.M
	c = b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < w {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w + 1
i:
	L = m.G2
	h = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[110])))
	O = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[111])))
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[112])))
	P = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[113])))
	i = Fn5758(m, N, L+3032, O, c, x, x, P)
	a = m.M
	if i == 0 {
		f = c
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		d = i
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z == 0 {
		E = c
		F = i
		goto f
	}
	d = i
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		j = d
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H != 0 {
		j = d
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	j = d
	goto a
f:
	m.Env.X_Py_Dealloc(m, E)
	a = m.M
	d = F
	goto b
c:
	A = m.G1
	Fn5623(m, A+51496, 16, A+752)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		d = 0
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	D = 0
	if C != 0 {
		d = D
		goto b
	}
	E = f
	F = D
	goto f
e:
	K = *(*int32)(unsafe.Add(a, uint32(g)+152))
	s = m.T0[K].(func(*base.Module, int32, int32) int32)(m, g, 0)
	a = m.M
	if s != 0 {
		c = s
		goto h
	}
	t = m.G5
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < u {
		f = t
		goto c
	}
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(v))) = u + 1
	f = v
	goto c
}
func Fn5763(m *base.Module, l0 int32) {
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
	aD = m.G23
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
	aR = m.G75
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
	Fn5762(m, Q, e+12, e+8, e+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn5605(m, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn5605(m, a6)
	a = m.M
	av = m.G1
	if l0 != 0 {
		goto x
	}
	aw = 39615
y:
	if q != 0 {
		goto z
	}
	ax = aw
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = av + ax
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, av+21920, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto B
	}
	Fn5605(m, ay)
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
	aJ = m.G18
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
	aP = m.G18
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
	aX = m.G18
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
	a3 = m.G18
	if g == a3 {
		l = p
		goto g
	}
	goto f
x:
	aw = 39609
	goto y
z:
	ax = 39646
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
func Fn5911(m *base.Module, l0 int32) {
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
func Fn5914(m *base.Module, l0 int32) {
	a := m.M
	var A, e, B, j, f, n, h, o, i, p, C, q, D, r, E, F int32
	var G, H, I, J, K, g, b, L, k, s, t, N, O, c, d, l int32
	var u, v, w, x, y, z int32
	_ = O
	A = m.G0
	e = A - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if f == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	L = Fn5915(m, l0, e+12)
	a = m.M
	if L != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if f == 0 {
		c = g
		d = b
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if N == b {
		c = g
		d = b
		goto c
	}
	O = m.Env.PyException_SetTraceback(m, f, b)
	a = m.M
	c = g
	d = b
c:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = f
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
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = e + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto d
k:
	D = m.G1
	r = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[114])))
	if E == F {
		c = r
		d = 0
		goto c
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_WarnFormat(m, J, int32(1), H+66883, e)
	a = m.M
	if -1 < K {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = r
	d = 0
	goto c
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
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
func Fn5960(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[115])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn6328(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[116])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn6330(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn6612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[117])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn6705(m *base.Module, l0 int32) {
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
	aD = m.G23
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
	aR = m.G75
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
	Fn6703(m, Q, e+12, e+8, e+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn6492(m, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn6492(m, a6)
	a = m.M
	av = m.G1
	if l0 != 0 {
		goto x
	}
	aw = 39615
y:
	if q != 0 {
		goto z
	}
	ax = aw
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = av + ax
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, av+21920, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto B
	}
	Fn6492(m, ay)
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
	aJ = m.G18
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
	aP = m.G18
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
	aX = m.G18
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
	a3 = m.G18
	if g == a3 {
		l = p
		goto g
	}
	goto f
x:
	aw = 39609
	goto y
z:
	ax = 39646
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
func Fn6749(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, b, g, l, O, n, o, h, p, q, r, i, s, t, P int32
	var j, e, c, u, Q, v, w, x, y, z, A, B, C, D, E, k int32
	var F, G, d, H, I, J, K, f int32
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[118])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, O)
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
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = K
	goto a
c:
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
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		f = d
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		f = d
		goto a
	}
	J = e
	K = d
	goto e
f:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto c
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto c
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
		J = b
		K = i
		goto e
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, Q, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
u:
	if l2 == 4 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
b:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, N, e, c, int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		d = k
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn6819(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[119])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn6908(m *base.Module) int32 {
	a := m.M
	var w, b, h, x, i, j, y, k, l, z, n, o, A, p, e, B int32
	var C, q, f, D, E, r, c, F, G, H, I, s, t, J, d, g int32
	var K, L, u, v int32
	var N, O int64
	w = m.G0
	b = w - 32
	m.G0 = b
	h = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[123]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[125]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[127]))) = p
	if p == 0 {
		goto a
	}
	e = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[132]))) = r
	if r == 0 {
		goto a
	}
	c = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	N = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[120])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = N
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[134])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	O = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = O
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	s = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[138]))) = s
	if s == 0 {
		goto a
	}
	t = m.G10
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	d = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[121])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[140])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	u = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141]))) = u
	if u != 0 {
		v = 0
		goto b
	}
a:
	v = -1
b:
	m.G0 = b + 32
	return v
}
func Fn6979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[139])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn7077(m *base.Module, l0 int32) {
	a := m.M
	var A, e, B, j, f, n, h, o, i, p, C, q, D, r, E, F int32
	var G, H, I, J, K, g, b, L, k, s, t, N, O, c, d, l int32
	var u, v, w, x, y, z int32
	_ = O
	A = m.G0
	e = A - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if f == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	L = Fn7078(m, l0, e+12)
	a = m.M
	if L != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if f == 0 {
		c = g
		d = b
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if N == b {
		c = g
		d = b
		goto c
	}
	O = m.Env.PyException_SetTraceback(m, f, b)
	a = m.M
	c = g
	d = b
c:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = f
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
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = e + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto d
k:
	D = m.G1
	r = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[142])))
	if E == F {
		c = r
		d = 0
		goto c
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_WarnFormat(m, J, int32(1), H+66883, e)
	a = m.M
	if -1 < K {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = r
	d = 0
	goto c
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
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
func Fn7126(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[143])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn7216(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, b, g, l, O, n, o, h, p, q, r, i, s, t, P int32
	var j, e, c, u, Q, v, w, x, y, z, A, B, C, D, E, k int32
	var F, G, d, H, I, J, K, f int32
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[144])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto f
	}
	g = l1
	l = l2
g:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	n = m.Env.PyObject_HasAttrWithError(m, b, O)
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
	m.Env.X_Py_Dealloc(m, J)
	a = m.M
	f = K
	goto a
c:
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
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < H {
		f = d
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = I
	if I != 0 {
		f = d
		goto a
	}
	J = e
	K = d
	goto e
f:
	P = m.Env.PyErr_Occurred(m)
	a = m.M
	if P == 0 {
		goto c
	}
	return 0
m:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto c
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
		J = b
		K = i
		goto e
	}
	f = i
	goto a
o:
	u = l2 << 2
	if u == 0 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, Q, l1, u)
q:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < w {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
r:
	if l2 == 1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
s:
	if l2 == 2 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < A {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = A + 1
t:
	if l2 == 3 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = C + 1
u:
	if l2 == 4 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < E {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = E + 1
b:
	k = m.Env.PyImport_ImportModuleLevelObject(m, l0, N, e, c, int32(0))
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		d = k
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		d = k
		goto d
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	d = k
	goto d
}
func Fn7281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[145])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn7326(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn7207(m, b)
	a = m.M
	Fn7207(m, n)
	a = m.M
	Fn7207(m, l)
	a = m.M
	Fn7207(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn7324(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 21920
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G22
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+45284, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G22
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+104371, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 104833
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G23
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn7254(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn7390(m *base.Module, l0 int32) {
	a := m.M
	var A, e, B, j, f, n, h, o, i, p, C, q, D, r, E, F int32
	var G, H, I, J, K, g, b, L, k, s, t, N, O, c, d, l int32
	var u, v, w, x, y, z int32
	_ = O
	A = m.G0
	e = A - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if B < 0 {
		goto a
	}
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	n = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = n
	if f == n {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(f)+4))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
h:
	i = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if i != 0 {
		goto i
	}
	g = h
	b = 0
d:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	L = Fn7391(m, l0, e+12)
	a = m.M
	if L != -1 {
		goto j
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
b:
	if f == 0 {
		c = g
		d = b
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if N == b {
		c = g
		d = b
		goto c
	}
	O = m.Env.PyException_SetTraceback(m, f, b)
	a = m.M
	c = g
	d = b
c:
	l = *(*int32)(unsafe.Add(a, uint32(j)+88))
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = f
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
	if c == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < w {
		goto f
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	if x != 0 {
		goto f
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
f:
	if d == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = e + 16
	return
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if C == 0 {
		goto k
	}
	q = 0
	g = q
	b = q
	goto d
i:
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		g = h
		b = i
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
	g = h
	b = i
	goto d
k:
	D = m.G1
	r = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[146])))
	if E == F {
		c = r
		d = 0
		goto c
	}
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	H = m.G1
	I = m.G26
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_WarnFormat(m, J, int32(1), H+66883, e)
	a = m.M
	if -1 < K {
		goto l
	}
	m.Env.PyErr_WriteUnraisable(m, l0)
	a = m.M
l:
	m.Env.PyObject_GC_Track(m, l0)
	a = m.M
	c = r
	d = 0
	goto c
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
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
func Fn7439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[147])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn7564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, g, l, L, n, o, h, p, q, r, i, s, t, N int32
	var j, e, c, u, O, v, w, x, y, z, A, B, C, k, D, E int32
	var d, F, G, H, I, f int32
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[148])))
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
func Fn7626(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[149])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn7680(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, g, l, L, n, o, h, p, q, r, i, s, t, N int32
	var j, e, c, u, O, v, w, x, y, z, A, B, C, k, D, E int32
	var d, F, G, H, I, f int32
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[150])))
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
func Fn7743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[151])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn7796(m *base.Module) int32 {
	a := m.M
	var p, c, h, q, i, r, j, s, t, u, v, w, x, f, y, k int32
	var z, l, A, B, C, D, E, F, g, G, n, H, o, I, J, K int32
	var L, N, O, b, d, e int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	c = p - 48
	m.G0 = c
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[152])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[153])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, c+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if j != 0 {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[154]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[152])))
		k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[155])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, c+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(c)+44))
		if l != 0 {
			g = m.G1
			*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[156]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[152])))
			n = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[157])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, c+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(c)+44))
			if o != 0 {
				b = m.G1
				d = m.G11
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[158]))) = d
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[159]))) = d
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[160]))) = d
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[161]))) = d
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[162]))) = d
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[163]))) = o
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[164]))) = b + 940672
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[165]))) = b + 940708
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[166]))) = b + 940516
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[167]))) = b + 940420
				*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[168]))) = b + 940384
				e = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
					J = m.G1
					K = m.G13
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+67487, c+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[163]))) = 0
				e = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+16)) = k
				B = m.G1
				C = m.G13
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+67487, c+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[156]))) = 0
			e = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			t = m.G1
			u = m.G13
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+67487, c)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[154]))) = 0
		e = -1
	}
	m.G0 = c + 48
	return e
}
func Fn7921(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[169])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn8037(m *base.Module, l0 int32) {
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
	aD = m.G23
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
	aR = m.G75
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
	Fn7817(m, Q, e+12, e+8, e+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn7793(m, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn7793(m, a6)
	a = m.M
	av = m.G1
	if l0 != 0 {
		goto x
	}
	aw = 39615
y:
	if q != 0 {
		goto z
	}
	ax = aw
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = av + ax
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, av+21920, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto B
	}
	Fn7793(m, ay)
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
	aJ = m.G18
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
	aP = m.G18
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
	aX = m.G18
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
	a3 = m.G18
	if g == a3 {
		l = p
		goto g
	}
	goto f
x:
	aw = 39609
	goto y
z:
	ax = 39646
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
func Fn8197(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[170])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn8346(m *base.Module, l0 int32) {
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
	aD = m.G23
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
	aR = m.G75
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
	Fn8348(m, Q, e+12, e+8, e+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn8067(m, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn8067(m, a6)
	a = m.M
	av = m.G1
	if l0 != 0 {
		goto x
	}
	aw = 39615
y:
	if q != 0 {
		goto z
	}
	ax = aw
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = av + ax
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, av+21920, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto B
	}
	Fn8067(m, ay)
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
	aJ = m.G18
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
	aP = m.G18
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
	aX = m.G18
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
	a3 = m.G18
	if g == a3 {
		l = p
		goto g
	}
	goto f
x:
	aw = 39609
	goto y
z:
	ax = 39646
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
func Fn8542(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[171])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn8891(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[172])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn9038(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, g, l, L, n, o, h, p, q, r, i, s, t, N int32
	var j, e, c, u, O, v, w, x, y, z, A, B, C, k, D, E int32
	var d, F, G, H, I, f int32
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[173])))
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
func Fn9175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[174])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn9294(m *base.Module, l0 int32) {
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
	aD = m.G23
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
	aR = m.G75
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
	Fn9300(m, Q, e+12, e+8, e+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn9053(m, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn9053(m, a6)
	a = m.M
	av = m.G1
	if l0 != 0 {
		goto x
	}
	aw = 39615
y:
	if q != 0 {
		goto z
	}
	ax = aw
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = av + ax
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, av+21920, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto B
	}
	Fn9053(m, ay)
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
	aJ = m.G18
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
	aP = m.G18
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
	aX = m.G18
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
	a3 = m.G18
	if g == a3 {
		l = p
		goto g
	}
	goto f
x:
	aw = 39609
	goto y
z:
	ax = 39646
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
func Fn9381(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[175])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn9522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[176])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn9645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceOr(m, l0, l1)
	a = m.M
	b = R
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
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
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto k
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
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto m
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
i:
	S = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn9711(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[177])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn9796(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, B, b, C, h, i, q, D, E, d, j, r, k, s, e, F int32
	var t, u, G, H, I, v, w, l, x, f, n, c, o, y, z, A int32
	var g int32
	var J int64
	_ = I
	p = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	C = m.G1
	J = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[178])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	if l3 == p {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h <= -1 {
		goto a
	}
	if h == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 30888
	F = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if -1 < l2 {
		goto i
	}
	t = e + 5883
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if -1 < l2 {
		goto k
	}
	u = e + 21920
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, e+104287, b)
	a = m.M
a:
	A = m.G1
	Fn9652(m, A+30879, 185, A+2501)
	a = m.M
	g = 0
c:
	m.G0 = b + 48
	return g
b:
	o = Fn9797(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		g = o
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		g = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = o
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	c = f
	goto b
m:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= x {
		c = l
		goto b
	}
	f = l
	n = x
	goto d
n:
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
e:
	switch l2 {
	case 0:
		goto o
	case 1:
		goto m
	default:
		goto h
	}
f:
	D = m.G1
	E = Fn9778(m, l3, l1+l2<<2, b+32, b+44, l2, h, D+30888)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E < 0 {
		goto n
	}
	if d != 0 {
		c = d
		goto b
	}
	j = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r < 1073741824 {
		f = j
		n = r
		goto d
	}
	c = j
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	goto f
o:
	k = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s < 1073741824 {
		f = k
		n = s
		goto d
	}
	c = k
	goto b
i:
	t = e + 5130
	goto j
k:
	u = e + 104833
	goto l
}
func Fn9832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, g, h, k, C, D, E, l, n, f, o, p, F, q, G, H int32
	var I, b, j, J, r, K, L, s, N, O, P, Q, t, i, u, v int32
	var d, w, e, x, y, z, A, c int32
	_ = I
	B = m.G0
	g = B - 16
	m.G0 = g
	if l2 == 0 {
		goto d
	}
	h = 0
	k = m.Env.PyDict_Size(m, l2)
	a = m.M
	if k < h {
		c = h
		goto a
	}
	if k == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+87)))
	if D&4 != 0 {
		goto g
	}
	E = m.Env.PyArg_ValidateKeywordArguments(m, l2)
	a = m.M
	if E == 0 {
		c = h
		goto a
	}
g:
	l = m.Env.PyDict_Copy(m, l2)
	a = m.M
	if l == 0 {
		c = h
		goto a
	}
	f = l
h:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
i:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	F = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if F != 0 {
		goto j
	}
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 68817
	G = m.G13
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, q+57119, g)
	a = m.M
	d = 0
b:
	Fn9627(m, d)
	a = m.M
	w = m.G1
	Fn9652(m, w+32314, 574, w+2501)
	a = m.M
	e = 0
c:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if y != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		c = e
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	c = e
a:
	m.G0 = g + 16
	return c
d:
	n = m.Env.PyDict_New(m)
	a = m.M
	if n != 0 {
		f = n
		goto h
	}
	c = 0
	goto a
j:
	b = m.Env.PyDict_Copy(m, f)
	a = m.M
	if b == 0 {
		d = 0
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(p)+8))
	J = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = *(*int32)(unsafe.Add(a, uint32(J)+64))
	if r == 0 {
		goto k
	}
	K = m.G1
	L = m.Env.Py_EnterRecursiveCall(m, K+11065)
	a = m.M
	if L != 0 {
		d = b
		goto b
	}
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, b)
	a = m.M
	m.Env.Py_LeaveRecursiveCall(m)
	a = m.M
	if s != 0 {
		i = s
		goto f
	}
	N = m.Env.PyErr_Occurred(m)
	a = m.M
	if N != 0 {
		d = b
		goto b
	}
	O = m.G1
	P = m.G19
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	m.Env.PyErr_SetString(m, Q, O+43629)
	a = m.M
	d = b
	goto b
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		e = i
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		e = i
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	e = i
	goto c
k:
	t = m.Env.PyObject_Call(m, j, l1, b)
	a = m.M
	if t == 0 {
		d = b
		goto b
	}
	i = t
	goto f
}
func Fn9963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[179])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn10055(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn9903(m, b)
	a = m.M
	Fn9903(m, n)
	a = m.M
	Fn9903(m, l)
	a = m.M
	Fn9903(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn10053(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 21920
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G22
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+45284, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G22
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+104371, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 104833
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G23
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn9940(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn10113(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[180])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn10365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var E, c, b, o, p, q, g, F, h, d, i, r, G, s, t, H int32
	var I, J, e, u, v, K, L, N, O, j, w, x, P, Q, R, f int32
	var y, z, A, B, C, k, l, n, D int32
	_, _ = J, O
	E = m.G0
	c = E - 32
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	o = 0
	k = l0
	l = o
	n = o
b:
	Fn10350(m, b)
	a = m.M
	Fn10350(m, n)
	a = m.M
	Fn10350(m, l)
	a = m.M
	Fn10350(m, k)
	a = m.M
	D = -1
g:
	m.G0 = c + 32
	return D
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	g = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	h = *(*int32)(unsafe.Add(a, uint32(F)+112))
	d = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == g {
		r = g
		goto h
	}
	i = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if i != 0 {
		goto i
	}
	r = 1
h:
	G = Fn10363(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 21920
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G22
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+45284, c)
	a = m.M
j:
	k = g
	l = 0
	n = d
	goto b
i:
	e = m.T0[h].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if e == 0 {
		goto m
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	K = m.G1
	L = m.G22
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+104371, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 104833
	goto l
m:
	j = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if w == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto a
	}
	P = m.G23
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn10403(m, x, Q)
	a = m.M
	if R == 0 {
		goto n
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+88))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = y
	if f == y {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto e
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	D = 0
	goto g
}
func Fn10499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[181])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn10658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[182])))
	c = x
f:
	E = m.G5
	F = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[183])))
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
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[183])))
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
	O = m.G80
	if h != O {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if P < 1 {
		goto n
	}
	Q = m.G1
	R = m.G12
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	m.Env.PyErr_SetString(m, S, Q+20252)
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
	B = m.G12
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+21558, b+16)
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
	W = m.G12
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, V+21598, b)
	a = m.M
	goto b
o:
	r = q
	goto p
}
func Fn10759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[184])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn11070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[185])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn11132(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceOr(m, l0, l1)
	a = m.M
	b = R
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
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
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto k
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
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto m
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
i:
	S = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn11135(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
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
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
func Fn11204(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, t, u, v, d, w, e, f, g, x, h, i, y, z, j int32
	var A, k, l, B, C, n, o, D, p, E, q, F, r, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G28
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
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceAnd(m, l0, l1)
	a = m.M
	b = R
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
	D = m.G37
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != p {
		b = p
		goto a
	}
	E = m.G37
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < q {
		goto b
	}
	F = m.G37
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	if r != 0 {
		goto b
	}
	G = m.G37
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
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+104678, c)
	a = m.M
	b = 0
	goto a
d:
	A = m.G28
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
		goto k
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
		goto l
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto m
	}
	b = l1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	b = l0
	goto a
l:
	y = m.Env.PyLong_FromSsize_t(m, h&e)
	a = m.M
	b = y
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	b = l1
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
	b = l1
	goto a
i:
	S = m.Env.PyNumber_And(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn11413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[186])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn11693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[187])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn11869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceOr(m, l0, l1)
	a = m.M
	b = R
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
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 124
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
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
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
		goto k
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
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto m
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i|f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
i:
	S = m.Env.PyNumber_Or(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn11891(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G28
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G28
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
	if l2 == 0 {
		goto i
	}
	R = m.Env.PyNumber_InPlaceXor(m, l0, l1)
	a = m.M
	b = R
	goto a
c:
	o = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if o == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o)+56))
	if p == 0 {
		goto b
	}
	D = m.G37
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G37
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G37
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G37
	m.Env.X_Py_Dealloc(m, G)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 94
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
	O = m.G12
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+104678, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G28
	l = *(*int32)(unsafe.Add(a, uint32(B)+48))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+56))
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
		goto k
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
		goto l
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j <= 1073741823 {
		goto m
	}
	b = l0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
	b = l1
	goto a
l:
	z = m.Env.PyLong_FromSsize_t(m, i^f)
	a = m.M
	b = z
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
	b = l0
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
	b = l0
	goto a
i:
	S = m.Env.PyNumber_Xor(m, l0, l1)
	a = m.M
	b = S
	goto a
}
func Fn11929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, p, D, h, E, F, G, q, H, I, J, K, e, i, L int32
	var r, j, s, t, u, v, f, N, w, k, l, n, O, P, o, x int32
	var Q, R, S, g, T, y, z, U, V, b, A, c, W int32
	var d float64
	B = m.G5
	if l1 == B {
		goto e
	}
	C = m.G9
	if l0 == l1 {
		c = C
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G29
	if p != D {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.G9
	if base.F64_le(d, base.F64_convert_i32_s(E*(1-h&3))) != 0 {
		c = F
		goto a
	}
c:
	W = m.G10
	return W
a:
	return c
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
	return b
f:
	V = m.G10
	b = V
	goto b
g:
	U = m.G9
	if z < 1 {
		b = U
		goto b
	}
	goto f
d:
	T = m.G9
	if g == 0 {
		b = T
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
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = R - S
	goto d
e:
	Q = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	c = Q
	goto a
h:
	K = m.G28
	if p != K {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != i {
		goto m
	}
	f = int32(uint32(e) >> 3)
n:
	N = m.G9
	if f == 0 {
		b = N
		goto b
	}
	if f == 1 {
		goto l
	}
	w = f<<2 + 8
	k = l1 + w
	l = l0 + w
	n = f
o:
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	o = O - P
	if uint32(n) < 2 {
		g = o
		goto d
	}
	x = -4
	if o == 0 {
		k = k + x
		l = l + x
		n = n + -1
		goto o
	}
	g = o
	goto d
i:
	if uint64(base.I64_reinterpret_f64(d)<<1) < 18437736874454810624 {
		goto p
	}
	G = m.G9
	if base.F64_le(d, float64(0)) == 0 {
		goto c
	}
	c = G
	goto a
p:
	q = h & 3
	if base.F64_ge(d, float64(0)) == 0 {
		goto q
	}
	if 1 < uint32(q) {
		goto c
	}
	H = m.G9
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = H
		goto a
	}
r:
	J = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	return J
q:
	I = m.G9
	if q == 0 {
		c = I
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto r
m:
	L = m.G9
	r = 3
	j = e & r
	s = i & r
	if uint32(s) < uint32(j) {
		b = L
		goto b
	}
	if uint32(j) < uint32(s) {
		goto f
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
func Fn12003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, B, b, C, h, i, q, D, E, d, j, r, k, s, e, F int32
	var t, u, G, H, I, v, w, l, x, f, n, c, o, y, z, A int32
	var g int32
	var J int64
	_ = I
	p = 0
	B = m.G0
	b = B - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = p
	C = m.G1
	J = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[188])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = J
	if l3 == p {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h <= -1 {
		goto a
	}
	if h == 0 {
		goto e
	}
	switch l2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l2
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 41194
	F = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if -1 < l2 {
		goto i
	}
	t = e + 5883
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if -1 < l2 {
		goto k
	}
	u = e + 21920
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	G = m.G12
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, e+104287, b)
	a = m.M
a:
	A = m.G1
	Fn11626(m, A+41154, 2369, A+2932)
	a = m.M
	g = 0
c:
	m.G0 = b + 48
	return g
b:
	o = Fn12004(m, c)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		g = o
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		g = o
		goto c
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	g = o
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	c = f
	goto b
m:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741824 <= x {
		c = l
		goto b
	}
	f = l
	n = x
	goto d
n:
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
e:
	switch l2 {
	case 0:
		goto o
	case 1:
		goto m
	default:
		goto h
	}
f:
	D = m.G1
	E = Fn11780(m, l3, l1+l2<<2, b+32, b+44, l2, h, D+41194)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if E < 0 {
		goto n
	}
	if d != 0 {
		c = d
		goto b
	}
	j = m.G5
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	if r < 1073741824 {
		f = j
		n = r
		goto d
	}
	c = j
	goto b
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
p:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = i
	goto f
o:
	k = m.G5
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	if s < 1073741824 {
		f = k
		n = s
		goto d
	}
	c = k
	goto b
i:
	t = e + 5130
	goto j
k:
	u = e + 104833
	goto l
}
func Fn12079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[189])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn12207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[190])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn12315(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[191])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn12506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[192])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
func Fn12651(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, k, u, J, K, L, N, O, p, q, h, P, Q, f, r, s int32
	var v, R, S, T, w, x, d, y, U, l, z, e, i, b, t, V int32
	var W, A, B, X, C, D, c, E, F, j, n, o, G, H, g int32
	_ = O
	I = m.G0
	k = I - 16
	m.G0 = k
	u = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	if u != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(k))) = J
	K = m.G1
	L = m.G12
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+20780, k)
	a = m.M
	g = 0
b:
	m.G0 = k + 16
	return g
h:
	p = l2 & 2147483647
	q = 0
	if l3 == q {
		d = q
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h == 0 {
		d = q
		goto c
	}
	if 8 < h {
		goto i
	}
	P = m.Env.PyDict_New(m)
	a = m.M
	f = P
j:
	if f != 0 {
		goto k
	}
	g = 0
	goto b
f:
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < G {
		g = n
		goto b
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = H
	if H != 0 {
		g = n
		goto b
	}
	m.Env.X_Py_Dealloc(m, o)
	a = m.M
	g = n
	goto b
c:
	if p == 0 {
		goto l
	}
	y = m.Env.PyTuple_FromArray(m, l1, p)
	a = m.M
	if y != 0 {
		e = y
		goto d
	}
	j = 0
e:
	if d == 0 {
		g = j
		goto b
	}
	n = j
	o = d
	goto f
i:
	Q = m.Env.X_PyDict_NewPresized(m, h)
	a = m.M
	f = Q
	goto j
k:
	if h < 1 {
		d = f
		goto c
	}
	r = l1 + p<<2
	s = l3 + 16
	v = h
m:
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	S = *(*int32)(unsafe.Add(a, uint32(r)))
	T = m.Env.PyDict_SetItem(m, f, R, S)
	a = m.M
	if T <= -1 {
		goto n
	}
	w = 4
	x = v + -1
	if x == 0 {
		d = f
		goto c
	}
	r = r + w
	s = s + w
	v = x
	goto m
n:
	n = 0
	o = f
	goto f
d:
	i = 0
	b = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, e, d)
	a = m.M
	if b == i {
		c = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t == l0 {
		A = t
		goto g
	}
	V = m.Env.PyType_IsSubtype(m, t, l0)
	a = m.M
	if V != 0 {
		goto o
	}
	c = b
a:
	E = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < E {
		j = c
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	if F != 0 {
		j = c
		goto e
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	j = c
	goto e
l:
	U = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[193])))
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		e = l
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	e = l
	goto d
g:
	B = *(*int32)(unsafe.Add(a, uint32(A)+148))
	if B != 0 {
		goto p
	}
	c = b
	goto a
o:
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = W
	goto g
p:
	X = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, b, e, d)
	a = m.M
	if !(X <= -1) {
		c = b
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		c = i
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		c = i
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = i
	goto a
}
