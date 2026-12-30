//go:build !arm64 && !amd64

package p134

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c3/p133"
	"unsafe"
)

func Fn239(m *base.Module) int32 {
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
	n = l + 595848
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0]))) = n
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
	z = m.Env.PyType_Ready(m, y+595848)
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
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[1])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[2])))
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
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[3])))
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = T | 768
	u = m.Env.PyType_Ready(m, d+595848)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[4]))) = U & -513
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn318(m *base.Module) int32 {
	a := m.M
	var p, b, h, q, i, r, j, s, t, u, v, w, x, e, y, k int32
	var z, l, A, B, C, D, E, F, f, G, n, H, o, I, J, K int32
	var L, N, O, c, g, d int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	b = p - 48
	m.G0 = b
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[5])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[6])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				g = m.G9
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[11]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[12]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = o
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15]))) = c + 756532
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = c + 756272
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17]))) = c + 756052
				d = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					J = m.G1
					K = m.G19
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+57295, b+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[14]))) = 0
				d = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				B = m.G1
				C = m.G19
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+57295, b+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[9]))) = 0
			d = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			t = m.G1
			u = m.G19
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+57295, b)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[7]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn382(m *base.Module, l0 int32) {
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
func Fn751(m *base.Module) int32 {
	a := m.M
	var p, b, h, q, i, r, j, s, t, u, v, w, x, e, y, k int32
	var z, l, A, B, C, D, E, F, f, G, n, H, o, I, J, K int32
	var L, N, O, c, g, d int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	b = p - 48
	m.G0 = b
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[19])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[20]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[18])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[22]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[23])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				g = m.G9
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = o
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = c + 759192
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = c + 759060
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30]))) = c + 758964
				d = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					J = m.G1
					K = m.G19
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+57295, b+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[27]))) = 0
				d = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				B = m.G1
				C = m.G19
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+57295, b+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[22]))) = 0
			d = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			t = m.G1
			u = m.G19
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+57295, b)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[20]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn784(m *base.Module, l0 int32) {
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
func Fn899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn748(m, b)
	a = m.M
	Fn748(m, n)
	a = m.M
	Fn748(m, l)
	a = m.M
	Fn748(m, k)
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
	G = Fn897(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 18628
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G38
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+37992, c)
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
	L = m.G38
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+88972, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 89434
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
	P = m.G37
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn795(m, x, Q)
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
func Fn969(m *base.Module, l0 int32) {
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
func Fn1028(m *base.Module, l0 int32) {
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
	if C != A+451 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[31])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 40 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[31]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+759572+h<<2+2796))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn1240(m *base.Module, l0 int32) {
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
func Fn1477(m *base.Module) int32 {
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
	n = l + 617332
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[32]))) = n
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
	z = m.Env.PyType_Ready(m, y+617332)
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
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[33])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[34])))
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
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = T | 768
	u = m.Env.PyType_Ready(m, d+617332)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = U & -513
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[32])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn1495(m *base.Module, l0 int32) {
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
func Fn1573(m *base.Module) int32 {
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
	n = l + 618804
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[37]))) = n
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
	z = m.Env.PyType_Ready(m, y+618804)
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
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[38])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[39])))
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
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[40])))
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = T | 768
	u = m.Env.PyType_Ready(m, d+618804)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[41]))) = U & -513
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[37])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn1587(m *base.Module, l0 int32) {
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
func Fn1795(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn1811(m *base.Module, l0 int32) {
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
func Fn1916(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn1917(m, l3)
	a = m.M
d:
	B = m.G1
	Fn1783(m, B+79006, 362, B+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 18628
	J = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto i
	}
	z = f + 4318
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l2 < 2 {
		goto k
	}
	A = 3
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	K = m.G13
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+88888, b)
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
	z = f + 5029
	goto j
k:
	A = 2
	goto l
}
func Fn1970(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	Fn1917(m, l3)
	a = m.M
d:
	B = m.G1
	Fn1783(m, B+78942, 2738, B+2303)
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
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 79869
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 18628
	J = base.B2i32(l2 < 2)
	if l2 < 2 {
		goto i
	}
	z = f + 4318
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	if l2 < 2 {
		goto k
	}
	A = 3
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	K = m.G13
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	N = m.Env.PyErr_Format(m, L, f+88888, b)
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
	z = f + 5029
	goto j
k:
	A = 2
	goto l
}
func Fn2011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn1768(m, b)
	a = m.M
	Fn1768(m, n)
	a = m.M
	Fn1768(m, l)
	a = m.M
	Fn1768(m, k)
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
	G = Fn2009(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 18628
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G38
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+37992, c)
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
	L = m.G38
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+88972, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 89434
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
	P = m.G37
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn1822(m, x, Q)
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
func Fn2128(m *base.Module) int32 {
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
	i = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[45])))
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[46])))
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[47])))
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b != 0 {
		goto e
	}
	h = 0
b:
	Q = m.G1
	*(*int32)(unsafe.Add(a, uint32(Q)+uint32(_consts[50]))) = h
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
	t = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[48])))
	if e != 0 {
		goto n
	}
	E = t
o:
	j = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[49])))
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
func Fn2230(m *base.Module, l0 int32) {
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
func Fn2286(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn2445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn2448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn2622(m *base.Module) int32 {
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
	n = l + 634640
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[51]))) = n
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
	z = m.Env.PyType_Ready(m, y+634640)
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
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[52])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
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
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[54])))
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = T | 768
	u = m.Env.PyType_Ready(m, d+634640)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[55]))) = U & -513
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn2686(m *base.Module, l0 int32, l1 int32) {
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
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+42199)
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
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+31874)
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
	H = m.G13
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, G+81623, b)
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
func Fn2766(m *base.Module, l0 int32) {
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
func Fn3264(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn3265(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn3314(m *base.Module) int32 {
	a := m.M
	var q, b, h, r, i, s, j, t, u, v, w, x, y, e, z, k int32
	var A, l, B, C, D, E, F, G, f, H, n, I, o, J, K, L int32
	var N, O, P, c, Q, g, p, d int32
	_, _, _, _, _, _ = s, x, A, F, I, O
	q = m.G0
	b = q - 48
	m.G0 = b
	h = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[56])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[57])))
	s = m.Env.PyObject_GetOptionalAttr(m, r, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[58]))) = j
		z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[56])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[59])))
		A = m.Env.PyObject_GetOptionalAttr(m, z, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[60]))) = l
			H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[56])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[61])))
			I = m.Env.PyObject_GetOptionalAttr(m, H, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				Q = m.G20
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[62]))) = Q
				g = m.G9
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[63]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[64]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[65]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = o
				p = c + 784492
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = p
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[68]))) = c + 784700
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[69]))) = p
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[70]))) = c + 784432
				d = 0
			} else {
				J = m.Env.PyErr_Occurred(m)
				a = m.M
				if J != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					K = m.G1
					L = m.G19
					N = *(*int32)(unsafe.Add(a, uint32(L)))
					O = m.Env.PyErr_Format(m, N, K+57295, b+32)
					a = m.M
				}
				P = m.G1
				*(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[66]))) = 0
				d = -1
			}
		} else {
			B = m.Env.PyErr_Occurred(m)
			a = m.M
			if B != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				C = m.G1
				D = m.G19
				E = *(*int32)(unsafe.Add(a, uint32(D)))
				F = m.Env.PyErr_Format(m, E, C+57295, b+16)
				a = m.M
			}
			G = m.G1
			*(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[60]))) = 0
			d = -1
		}
	} else {
		t = m.Env.PyErr_Occurred(m)
		a = m.M
		if t != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			u = m.G1
			v = m.G19
			w = *(*int32)(unsafe.Add(a, uint32(v)))
			x = m.Env.PyErr_Format(m, w, u+57295, b)
			a = m.M
		}
		y = m.G1
		*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[58]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn3317(m *base.Module) int32 {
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
	n = l + 643340
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[71]))) = n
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
	z = m.Env.PyType_Ready(m, y+643340)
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
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[72])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[73])))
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
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[74])))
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = T | 768
	u = m.Env.PyType_Ready(m, d+643340)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[75]))) = U & -513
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn3347(m *base.Module, l0 int32) {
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
func Fn3495(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn3510(m *base.Module, l0 int32) {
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
func Fn3675(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn3659(m, F+12989, l2)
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
	i = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[76])))
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[77])))
	if r < 1 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if G != 12 {
		goto d
	}
	s = m.G1
	t = r + -1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[77]))) = t
	f = *(*int32)(unsafe.Add(a, uint32(s+784916+t<<2)+3072))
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
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[78])))
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[79])))
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[80])))
	N = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[81])))
	b = Fn3489(m, g+648304, J, c, K, L, N)
	a = m.M
	if b != 0 {
		goto j
	}
	k = c
	l = 538
e:
	A = m.G1
	Fn3477(m, A+12982, l, A+1979)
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
func Fn3686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn3786(m *base.Module, l0 int32) {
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
func Fn3884(m *base.Module) int32 {
	a := m.M
	var p, b, h, q, i, r, j, s, t, u, v, w, x, e, y, k int32
	var z, l, A, B, C, D, E, F, f, G, n, H, o, I, J, K int32
	var L, N, O, c, P, g, d int32
	_, _, _, _, _, _ = r, w, z, E, H, N
	p = m.G0
	b = p - 48
	m.G0 = b
	h = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[82])))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83])))
	r = m.Env.PyObject_GetOptionalAttr(m, q, i, b+44)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if j != 0 {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[84]))) = j
		y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[82])))
		k = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[85])))
		z = m.Env.PyObject_GetOptionalAttr(m, y, k, b+44)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(b)+44))
		if l != 0 {
			f = m.G1
			*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[86]))) = l
			G = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[82])))
			n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[87])))
			H = m.Env.PyObject_GetOptionalAttr(m, G, n, b+44)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+44))
			if o != 0 {
				c = m.G1
				P = m.G20
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[88]))) = P
				g = m.G9
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[89]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[90]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[91]))) = g
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[92]))) = o
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[93]))) = c + 790320
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[94]))) = c + 790992
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[95]))) = c + 790660
				*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[96]))) = c + 790584
				d = 0
			} else {
				I = m.Env.PyErr_Occurred(m)
				a = m.M
				if I != 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
					J = m.G1
					K = m.G19
					L = *(*int32)(unsafe.Add(a, uint32(K)))
					N = m.Env.PyErr_Format(m, L, J+57295, b+32)
					a = m.M
				}
				O = m.G1
				*(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[92]))) = 0
				d = -1
			}
		} else {
			A = m.Env.PyErr_Occurred(m)
			a = m.M
			if A != 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = k
				B = m.G1
				C = m.G19
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				E = m.Env.PyErr_Format(m, D, B+57295, b+16)
				a = m.M
			}
			F = m.G1
			*(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[86]))) = 0
			d = -1
		}
	} else {
		s = m.Env.PyErr_Occurred(m)
		a = m.M
		if s != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			t = m.G1
			u = m.G19
			v = *(*int32)(unsafe.Add(a, uint32(u)))
			w = m.Env.PyErr_Format(m, v, t+57295, b)
			a = m.M
		}
		x = m.G1
		*(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[84]))) = 0
		d = -1
	}
	m.G0 = b + 48
	return d
}
func Fn3885(m *base.Module) int32 {
	a := m.M
	var z, b, f, A, g, h, B, i, j, d, C, k, D, l, e, n int32
	var E, o, F, p, G, q, H, r, s, I, t, u, J, v, w, c int32
	var x, y int32
	var K int64
	z = m.G0
	b = z - 16
	m.G0 = b
	f = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	g = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[98]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[99])))
	i = m.G5
	j = m.Env.PySlice_New(m, i, B, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[100]))) = j
	if j == 0 {
		goto a
	}
	d = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	K = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[102])))
	*(*int64)(unsafe.Add(a, uint32(b))) = K
	k = m.Env.PyTuple_FromArray(m, b, int32(3))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[103]))) = k
	if k == 0 {
		goto a
	}
	D = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	l = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[104])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	n = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[105]))) = n
	if n == 0 {
		goto a
	}
	E = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	o = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	p = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[107]))) = p
	if p == 0 {
		goto a
	}
	G = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	q = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[109]))) = r
	if r == 0 {
		goto a
	}
	s = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	t = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[110]))) = t
	if t == 0 {
		goto a
	}
	u = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(b))) = J
	v = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[112]))) = v
	if v == 0 {
		goto a
	}
	w = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	x = m.Env.PyTuple_FromArray(m, b, int32(4))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[113]))) = x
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
func Fn4164(m *base.Module, l0 int32) {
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
func Fn4167(m *base.Module, l0 int32) {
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
	I = Fn4168(m, l0, c+12)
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
	F = m.G25
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+56896, c)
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
func Fn4289(m *base.Module) int32 {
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
	n = l + 657568
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[114]))) = n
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
	z = m.Env.PyType_Ready(m, y+657568)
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
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[115])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[116])))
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
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[117])))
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))) = T | 768
	u = m.Env.PyType_Ready(m, d+657568)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[118]))) = U & -513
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn4308(m *base.Module, l0 int32) {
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
func Fn4311(m *base.Module, l0 int32) {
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
	I = Fn4312(m, l0, c+12)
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
	F = m.G25
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	H = m.Env.PyErr_WarnFormat(m, G, int32(1), E+56896, c)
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
func Fn4433(m *base.Module, l0 int32) {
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
func Fn4595(m *base.Module, l0 int32, l1 int32) {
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
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+42199)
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
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+31874)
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
	H = m.G13
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, G+81623, b)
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
func Fn4662(m *base.Module, l0 int32) {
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
func Fn4665(m *base.Module, l0 int32) {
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
	L = Fn4666(m, l0, e+12)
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
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[119])))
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
	I = m.G25
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_WarnFormat(m, J, int32(1), H+56896, e)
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
func Fn5031(m *base.Module, l0 int32) {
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
func Fn5079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
func Fn5168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, b, N, j, k, l, O, n, o, p, P, q, r, s, t int32
	var u, g, v, w, Q, h, f, d, x, R, y, z, A, B, C, D int32
	var i, E, F, e, G, H, I, J, c int32
	var S int64
	K = m.G1
	L = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[120])))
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
func Fn5252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, b, g, l, O, n, o, h, p, q, r, i, s, t, P int32
	var j, e, c, u, Q, v, w, x, y, z, A, B, C, D, E, k int32
	var F, G, d, H, I, J, K, f int32
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[121])))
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
func Fn5273(m *base.Module, l0 int32) {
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
func Fn5410(m *base.Module) int32 {
	a := m.M
	var w, b, h, x, i, j, y, k, l, z, n, o, A, p, e, B int32
	var C, q, f, D, E, r, c, F, G, H, I, s, t, J, d, g int32
	var K, L, u, v int32
	var N, O int64
	w = m.G0
	b = w - 32
	m.G0 = b
	h = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	i = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[123]))) = i
	if i == 0 {
		goto a
	}
	j = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	k = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[125]))) = k
	if k == 0 {
		goto a
	}
	l = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	n = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[127]))) = n
	if n == 0 {
		goto a
	}
	o = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	p = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[129]))) = p
	if p == 0 {
		goto a
	}
	e = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	C = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	q = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[132]))) = q
	if q == 0 {
		goto a
	}
	f = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[126])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	r = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[134]))) = r
	if r == 0 {
		goto a
	}
	c = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[135])))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	N = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[122])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = N
	G = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	H = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = H
	O = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[138])))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = O
	I = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[139])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = I
	s = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[140]))) = s
	if s == 0 {
		goto a
	}
	t = m.G12
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	J = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = t
	d = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[141])))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	K = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	L = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[142])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	u = m.Env.PyTuple_FromArray(m, b, int32(8))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[143]))) = u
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
func Fn5432(m *base.Module, l0 int32) {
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
func Fn5486(m *base.Module, l0 int32) {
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
	if C != A+2899 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[144])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[144]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+800916+h<<2+908))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn5575(m *base.Module, l0 int32) {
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
func Fn5578(m *base.Module, l0 int32) {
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
	L = Fn5579(m, l0, e+12)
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
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[145])))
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
	I = m.G25
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_WarnFormat(m, J, int32(1), H+56896, e)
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
func Fn5716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, N, b, g, l, O, n, o, h, p, q, r, i, s, t, P int32
	var j, e, c, u, Q, v, w, x, y, z, A, B, C, D, E, k int32
	var F, G, d, H, I, J, K, f int32
	L = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(L)+uint32(_consts[146])))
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
func Fn5825(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn5707(m, b)
	a = m.M
	Fn5707(m, n)
	a = m.M
	Fn5707(m, l)
	a = m.M
	Fn5707(m, k)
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
	G = Fn5823(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 18628
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G38
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+37992, c)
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
	L = m.G38
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+88972, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 89434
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
	P = m.G37
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn5754(m, x, Q)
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
func Fn5886(m *base.Module, l0 int32) {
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
func Fn5889(m *base.Module, l0 int32) {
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
	L = Fn5890(m, l0, e+12)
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
	F = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[147])))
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
	I = m.G25
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_WarnFormat(m, J, int32(1), H+56896, e)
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
func Fn5938(m *base.Module, l0 int32) {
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
	if C != A+3154 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[148])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[148]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+803732+h<<2+1036))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6060(m *base.Module) int32 {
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
	n = l + 685248
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[149]))) = n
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
	z = m.Env.PyType_Ready(m, y+685248)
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
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[150])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[151])))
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
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[152])))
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))) = T | 768
	u = m.Env.PyType_Ready(m, d+685248)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[153]))) = U & -513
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[149])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[149])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn6076(m *base.Module, l0 int32) {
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
func Fn6175(m *base.Module) int32 {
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
	n = l + 686920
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
	z = m.Env.PyType_Ready(m, y+686920)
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[158]))) = T | 768
	u = m.Env.PyType_Ready(m, d+686920)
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn6177(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, g, l, L, n, o, h, p, q, r, i, s, t, N int32
	var j, e, c, u, O, v, w, x, y, z, A, B, C, k, D, E int32
	var d, F, G, H, I, f int32
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[159])))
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
func Fn6191(m *base.Module, l0 int32) {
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
func Fn6341(m *base.Module, l0 int32) {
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
func Fn6392(m *base.Module, l0 int32) {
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
	if C != A+3402 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[160])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[160]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+806180+h<<2+2504))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6408(m *base.Module, l0 int32) {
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
	if C != A+3408 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[161])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[161]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+806180+h<<2+2612))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6428(m *base.Module, l0 int32) {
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
	if C != A+3416 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[162])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[162]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+806180+h<<2+2756))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6474(m *base.Module, l0 int32) {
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
	if C != A+3434 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[163])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[163]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+806180+h<<2+3080))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn6691(m *base.Module, l0 int32) {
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
func Fn6886(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var J, K, b, g, l, L, n, o, h, p, q, r, i, s, t, N int32
	var j, e, c, u, O, v, w, x, y, z, A, B, C, k, D, E int32
	var d, F, G, H, I, f int32
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[164])))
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
func Fn6892(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn6895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, p, q, r, d, s, t, g, u, v int32
	var w, x, y, e, h, i, c int32
	_, _ = r, y
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = *(*int32)(unsafe.Add(a, uint32(f)+84))
	if -1 < k {
		g = f
		goto b
	}
	l = m.G8
	if l0 != l {
		goto c
	}
	n = m.G8
	o = m.Env.Py_GenericAlias(m, n, l1)
	a = m.M
	c = o
a:
	m.G0 = b + 16
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	e = Fn6889(m, d, b+12)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		c = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		c = e
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	c = e
	goto a
b:
	u = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	v = m.G1
	w = m.G13
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = m.Env.PyErr_Format(m, x, v+51711, b)
	a = m.M
	c = 0
	goto a
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[165])))
	r = m.Env.PyObject_GetOptionalAttr(m, l0, q, b+8)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if d != 0 {
		goto d
	}
	s = m.Env.PyErr_Occurred(m)
	a = m.M
	if s != 0 {
		c = 0
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = t
	goto b
}
func Fn7023(m *base.Module, l0 int32) {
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
	if C != A+3767 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[166])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[166]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+811844+h<<2+1084))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn7141(m *base.Module, l0 int32) {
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
	aD = m.G37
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
	aR = m.G76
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
	Fn7147(m, Q, e+12, e+8, e+4)
	a = m.M
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn6901(m, a5)
	a = m.M
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	Fn6901(m, a6)
	a = m.M
	av = m.G1
	if l0 != 0 {
		goto x
	}
	aw = 33445
y:
	if q != 0 {
		goto z
	}
	ax = aw
A:
	*(*int32)(unsafe.Add(a, uint32(e))) = av + ax
	a7 = m.G6
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	h = m.Env.PyObject_CallFunction(m, a8, av+18628, e)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h != 0 {
		goto B
	}
	Fn6901(m, ay)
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
	aw = 33439
	goto y
z:
	ax = 33476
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
func Fn7333(m *base.Module) int32 {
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
	n = l + 707028
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[167]))) = n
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
	z = m.Env.PyType_Ready(m, y+707028)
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
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[168])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[169])))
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
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[170])))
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171]))) = T | 768
	u = m.Env.PyType_Ready(m, d+707028)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[171]))) = U & -513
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[167])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn7492(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn7522(m *base.Module, l0 int32) {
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
func Fn7575(m *base.Module, l0 int32) {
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
	if C != A+4108 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[172])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[172]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+817380+h<<2+2420))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn7581(m *base.Module, l0 int32) {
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
	if C != A+4110 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[173])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[173]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+817380+h<<2+2456))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn7642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	J = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[174])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 26125
	F = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if -1 < l2 {
		goto i
	}
	t = e + 5029
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if -1 < l2 {
		goto k
	}
	u = e + 18628
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	G = m.G13
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, e+88888, b)
	a = m.M
a:
	A = m.G1
	Fn7499(m, A+26116, 185, A+2191)
	a = m.M
	g = 0
c:
	m.G0 = b + 48
	return g
b:
	o = Fn7643(m, c)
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
	E = Fn7624(m, l3, l1+l2<<2, b+32, b+44, l2, h, D+26125)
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
	t = e + 4318
	goto j
k:
	u = e + 89434
	goto l
}
func Fn7678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 58494
	G = m.G19
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, q+48262, g)
	a = m.M
	d = 0
b:
	Fn7474(m, d)
	a = m.M
	w = m.G1
	Fn7499(m, w+27402, 574, w+2191)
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
	L = m.Env.Py_EnterRecursiveCall(m, K+9520)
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
	P = m.G16
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	m.Env.PyErr_SetString(m, Q, O+36487)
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
func Fn7689(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn7755(m *base.Module) int32 {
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
	n = l + 713508
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[175]))) = n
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
	z = m.Env.PyType_Ready(m, y+713508)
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
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[176])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[177])))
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
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[178])))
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179]))) = T | 768
	u = m.Env.PyType_Ready(m, d+713508)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[179]))) = U & -513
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[175])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn7775(m *base.Module, l0 int32) {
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
func Fn7900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn7749(m, b)
	a = m.M
	Fn7749(m, n)
	a = m.M
	Fn7749(m, l)
	a = m.M
	Fn7749(m, k)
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
	G = Fn7898(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 18628
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G38
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+37992, c)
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
	L = m.G38
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+88972, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 89434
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
	P = m.G37
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn7786(m, x, Q)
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
func Fn8051(m *base.Module, l0 int32, l1 int32) {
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
	x = m.G13
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetString(m, y, w+42199)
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
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	m.Env.PyErr_SetString(m, N, K+31874)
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
	H = m.G13
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, G+81623, b)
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
func Fn8210(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	Fn8195(m, b)
	a = m.M
	Fn8195(m, n)
	a = m.M
	Fn8195(m, l)
	a = m.M
	Fn8195(m, k)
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
	G = Fn8208(m)
	a = m.M
	if G != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	s = m.G1
	if d != 0 {
		goto k
	}
	t = 18628
l:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = s + t
	H = m.G38
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = m.Env.PyErr_Format(m, I, s+37992, c)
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
	L = m.G38
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+88972, c+16)
	a = m.M
n:
	k = 0
	l = i
	n = d
	goto b
k:
	t = 89434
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
	P = m.G37
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = Fn8248(m, x, Q)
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
func Fn8286(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn8306(m *base.Module, l0 int32) {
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
func Fn8502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[180])))
	c = x
f:
	E = m.G5
	F = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[181])))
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
	K = *(*int32)(unsafe.Add(a, uint32(J)+uint32(_consts[181])))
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
	O = m.G79
	if h != O {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if P < 1 {
		goto n
	}
	Q = m.G1
	R = m.G13
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	m.Env.PyErr_SetString(m, S, Q+17225)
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
	B = m.G13
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = m.Env.PyErr_Format(m, C, A+18272, b+16)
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
	W = m.G13
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	Y = m.Env.PyErr_Format(m, X, V+18312, b)
	a = m.M
	goto b
o:
	r = q
	goto p
}
func Fn8566(m *base.Module, l0 int32) {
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
func Fn8876(m *base.Module, l0 int32) {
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
func Fn8974(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn8977(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn9046(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, c, t, u, v, d, w, e, f, g, x, h, i, y, z, j int32
	var A, k, l, B, C, n, o, D, p, E, q, F, r, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	s = m.G0
	c = s - 16
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = m.G26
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
	D = m.G43
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != p {
		b = p
		goto a
	}
	E = m.G43
	q = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < q {
		goto b
	}
	F = m.G43
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = r
	if r != 0 {
		goto b
	}
	G = m.G43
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
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+89279, c)
	a = m.M
	b = 0
	goto a
d:
	A = m.G26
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
func Fn9217(m *base.Module, l0 int32) {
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
func Fn9496(m *base.Module, l0 int32) {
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
func Fn9550(m *base.Module, l0 int32) {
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
	if C != A+5221 {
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
	h = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[182])))
	if 7 < h {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if F != 32 {
		goto i
	}
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[182]))) = h + 1
	*(*int32)(unsafe.Add(a, uint32(w+836212+h<<2)+uint32(_consts[183]))) = l0
	return
h:
	return
i:
	G = *(*int32)(unsafe.Add(a, uint32(v)+160))
	m.T0[G].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto h
}
func Fn9709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn9710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, b int32
	_ = P
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	N = m.G13
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	P = m.Env.PyErr_Format(m, O, L+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn9731(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, c, u, v, d, w, e, x, f, g, h, y, i, j, z, A int32
	var k, B, l, n, C, o, p, D, q, E, r, F, s, G, H, I int32
	var J, K, L, N, O, P, Q, R, S, b int32
	_ = Q
	t = m.G0
	c = t - 16
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = m.G26
	if u != v {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = m.G26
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
	D = m.G43
	q = m.T0[p].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if D != q {
		b = q
		goto a
	}
	E = m.G43
	r = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < r {
		goto b
	}
	F = m.G43
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(F))) = s
	if s != 0 {
		goto b
	}
	G = m.G43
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
	O = m.G13
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	Q = m.Env.PyErr_Format(m, P, N+89279, c)
	a = m.M
	b = 0
	goto a
d:
	B = m.G26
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
func Fn9769(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, p, D, h, E, F, G, q, H, I, J, K, e, i, L int32
	var r, j, s, t, u, v, f, N, w, k, l, n, O, P, o, x int32
	var Q, R, S, g, T, y, z, U, V, b, A, c, W int32
	var d float64
	B = m.G5
	if l1 == B {
		goto e
	}
	C = m.G11
	if l0 == l1 {
		c = C
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = m.G27
	if p != D {
		goto h
	}
	d = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 15 < uint32(h) {
		goto i
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	F = m.G11
	if base.F64_le(d, base.F64_convert_i32_s(E*(1-h&3))) != 0 {
		c = F
		goto a
	}
c:
	W = m.G12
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
	V = m.G12
	b = V
	goto b
g:
	U = m.G11
	if z < 1 {
		b = U
		goto b
	}
	goto f
d:
	T = m.G11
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
	K = m.G26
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
	N = m.G11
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
	G = m.G11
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
	H = m.G11
	if base.F64_lt(d, float64(1.073741824e+09)) != 0 {
		c = H
		goto a
	}
r:
	J = m.Env.PyObject_RichCompare(m, l0, l1, int32(1))
	a = m.M
	return J
q:
	I = m.G11
	if q == 0 {
		c = I
		goto a
	}
	if base.F64_gt(d, float64(-1.073741824e+09)) != 0 {
		goto c
	}
	goto r
m:
	L = m.G11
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
func Fn9843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	J = *(*int64)(unsafe.Add(a, uint32(C)+uint32(_consts[184])))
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
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 34960
	F = base.B2i32(-1 < l2)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	if -1 < l2 {
		goto i
	}
	t = e + 5029
j:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	if -1 < l2 {
		goto k
	}
	u = e + 18628
l:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	G = m.G13
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	I = m.Env.PyErr_Format(m, H, e+88888, b)
	a = m.M
a:
	A = m.G1
	Fn9467(m, A+34942, 2369, A+2593)
	a = m.M
	g = 0
c:
	m.G0 = b + 48
	return g
b:
	o = Fn9844(m, c)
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
	E = Fn9620(m, l3, l1+l2<<2, b+32, b+44, l2, h, D+34960)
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
	t = e + 4318
	goto j
k:
	u = e + 89434
	goto l
}
func Fn9883(m *base.Module, l0 int32) {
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
func Fn10029(m *base.Module) int32 {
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
	n = l + 745560
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[185]))) = n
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
	z = m.Env.PyType_Ready(m, y+745560)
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
	e = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[186])))
	if e == 0 {
		goto b
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[187])))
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
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[188])))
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
	I = m.G13
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = m.Env.PyErr_Format(m, J, H+47886, b)
	a = m.M
	c = -1
	goto a
b:
	d = m.G1
	S = m.Env.PyGC_Disable(m)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189]))) = T | 768
	u = m.Env.PyType_Ready(m, d+745560)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[189]))) = U & -513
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
		P = m.G13
		Q = *(*int32)(unsafe.Add(a, uint32(P)))
		R = m.Env.PyErr_Format(m, Q, O+47925, b+16)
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
	W = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185])))
	X = m.Env.PyUnstable_Object_EnableDeferredRefcount(m, W)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[185])))
	Y = *(*int32)(unsafe.Add(a, uint32(k)+144))
	if Y != 0 {
		c = g
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+72))
	aa = m.G14
	if Z != aa {
		c = g
		goto a
	}
	ab = m.G14
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = ab
	c = g
	goto a
}
func Fn10046(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+17541, k)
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
func Fn10116(m *base.Module, l0 int32) {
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
func Fn10153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+17541, k)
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
func Fn10274(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, b, n, I, J, K, o, p, q, L, h, f, r, c, s, d int32
	var N, i, t, O, P, u, Q, e, v, w, x, y, g, z, A, B int32
	var R, C, D, E, j, k, l, F, G int32
	H = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[192])))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
j:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = m.G20
	if I != J {
		goto b
	}
	K = m.Env.PyUnstable_Object_IsUniquelyReferenced(m, b)
	a = m.M
	if K == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o <= 1073741823 {
		goto k
	}
	c = b
a:
	s = 0
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d == s {
		D = s
		E = c
		goto c
	}
	N = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[193])))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		u = i
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = t + 1
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[193])))
	u = P
l:
	Q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = u
	e = m.Env.PyNumber_Add(m, c, d)
	a = m.M
	if e != 0 {
		goto m
	}
	j = d
	k = c
	l = 0
d:
	Fn10211(m, j)
	a = m.M
	Fn10211(m, k)
	a = m.M
	Fn10211(m, l)
	a = m.M
	F = m.G1
	Fn10221(m, F+75006, 34, F+2375)
	a = m.M
	G = 0
n:
	return G
c:
	j = D
	k = E
	l = 0
	goto d
e:
	D = C
	E = 0
	goto c
f:
	if 1073741823 < h {
		c = f
		goto a
	}
	r = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	c = f
	goto a
b:
	q = m.Env.PySequence_List(m, b)
	a = m.M
	if q == 0 {
		C = b
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	h = L
	f = q
	goto f
k:
	p = o + 1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	h = p
	f = b
	goto f
m:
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
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto h
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
h:
	g = m.Env.PySequence_List(m, e)
	a = m.M
	if g == 0 {
		z = 0
		j = z
		k = z
		l = e
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto i
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto i
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
i:
	R = m.Env.PyList_Sort(m, g)
	a = m.M
	if -1 < R {
		G = g
		goto n
	}
	C = g
	goto e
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
func Fn10343(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+17541, k)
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
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[194])))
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
func Fn10451(m *base.Module, l0 int32) {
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
func Fn10487(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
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
	L = m.G13
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	O = m.Env.PyErr_Format(m, N, K+17541, k)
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
	l = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[195])))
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
