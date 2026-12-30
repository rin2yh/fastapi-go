//go:build !arm64 && !amd64

package p134

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/c1/p133"
	"unsafe"
)

func Fn337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, u, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, u, l0, c)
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
								if l1 == 6 {
								} else {
									q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
									r = *(*int32)(unsafe.Add(a, uint32(q)))
									if 1073741823 < r {
									} else {
										*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
									}
									if l1 == 7 {
									} else {
										s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
										t = *(*int32)(unsafe.Add(a, uint32(s)))
										if 1073741823 < t {
										} else {
											*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
										}
									}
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
func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn394(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+54 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+815268+e<<2+744))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn497(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn528(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+121 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[1])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+816116+e<<2+1392))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn670(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn687(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn706(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+209 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 24 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[2]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+817908+e<<2+600))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn759(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn832(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn855(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+302 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[3]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+818932+e<<2+724))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn1025(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+398 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[4])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[4]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+819892+e<<2+1856))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1030(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+400 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[5])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+819892+e<<2+1892))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1083(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn1190(m *base.Module) int32 {
	a := m.M
	var r, b, i, d, e, s, t, u, v, w, x, j, c, y, z, A int32
	var B, C, D, E, F, k, l, n, g, o, h, p, q, f int32
	r = m.G0
	b = r - 32
	m.G0 = b
	i = -1
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		f = i
		goto a
	}
	e = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[9])))
	w = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[10])))
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	j = Fn1204(m, b+12, b+16, v, w, x, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[12]))) = j
	if j == 0 {
		goto b
	}
	c = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z
	A = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[15])))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = B
	C = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = C
	D = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[9])))
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[17])))
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[18])))
	k = Fn1204(m, b+8, b+16, D, E, F, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = k
	if k == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		f = 0
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	g = 0
	if n == g {
		q = g
		goto c
	}
	f = g
a:
	m.G0 = b + 32
	return f
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	f = q
	goto a
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		f = i
		goto a
	}
	h = -1
	p = o + h
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		f = h
		goto a
	}
	q = h
	goto c
}
func Fn1221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn1235(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn1298(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn1355(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn1341(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, g, w, x, y, h, c, i, b, f, z, A int32
	var j, B, C, e, k, l, n, o, p, q, r int32
	_ = C
	s = m.G0
	d = s - 16
	m.G0 = d
	t = m.G5
	if l0 != t {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	if l2 != 0 {
		goto a
	}
e:
	u = m.G25
	v = m.G52
	if l1 != 0 {
		goto f
	}
	g = u
g:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	m.Env.PyErr_SetNone(m, w)
	a = m.M
a:
	m.G0 = d + 16
	return
d:
	x = m.G25
	y = m.G52
	if l1 != 0 {
		goto h
	}
	h = x
i:
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	i = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	b = Fn1313(m, c, d+12, -2147483647)
	a = m.M
	if b == i {
		goto a
	}
	f = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)+92))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B == 0 {
		goto l
	}
	C = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
l:
	e = *(*int32)(unsafe.Add(a, uint32(f)+88))
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = b
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		r = c
		goto c
	}
	goto a
f:
	g = v
	goto g
h:
	h = y
	goto i
c:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
j:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto a
	}
	r = b
	goto c
}
func Fn1453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn1511(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn1526(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn1607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn1663(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn1695(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+790 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[20])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+825076+e<<2+916))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn1845(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn1830(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, d, t, u, v, h, w, x, y, i, c, f, b, g, z, A int32
	var j, B, C, e, k, l, n, o, p, q, r int32
	_ = C
	s = m.G0
	d = s - 16
	m.G0 = d
	t = m.G5
	if l0 != t {
		goto d
	}
	if l1 != 0 {
		goto e
	}
	if l2 != 0 {
		goto a
	}
e:
	u = m.G25
	v = m.G52
	if l1 != 0 {
		goto f
	}
	h = u
g:
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	m.Env.PyErr_SetNone(m, w)
	a = m.M
a:
	m.G0 = d + 16
	return
d:
	x = m.G25
	y = m.G52
	if l1 != 0 {
		goto h
	}
	i = x
i:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	b = Fn1802(m, c, d+12, -2147483647, f)
	a = m.M
	if b == f {
		goto a
	}
	g = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(g)+92))
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	if A != 0 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
k:
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if B == 0 {
		goto l
	}
	C = m.Env.PyException_SetTraceback(m, b, int32(0))
	a = m.M
l:
	e = *(*int32)(unsafe.Add(a, uint32(g)+88))
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = b
	if e == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o == 0 {
		r = c
		goto c
	}
	goto a
f:
	h = v
	goto g
h:
	i = y
	goto i
c:
	m.Env.X_Py_Dealloc(m, r)
	a = m.M
	goto a
j:
	m.Env.PyErr_SetObject(m, c, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto a
	}
	r = b
	goto c
}
func Fn1896(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+867 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[21])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+826084+e<<2+3536))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1953(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+889 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[22])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+826084+e<<2+3932))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1964(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+893 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[23])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+826084+e<<2+4004))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn1989(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+903 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[24])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+826084+e<<2)+uint32(_consts[25]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn2218(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn2278(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, b, s, t, h, u, v, w, x, y, z, e, i, j, f int32
	var k, A, B, C, D, E, g, l, n, o, d int32
	var p, q float64
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = m.G34
	if s != t {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(h) {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = m.Env.PyFloat_FromDouble(m, base.F64_convert_i32_s(u*(1-h&3)))
	a = m.M
	e = v
c:
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i <= 1073741823 {
		goto g
	}
	d = 0
a:
	m.G0 = c + 16
	return d
d:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		d = g
		goto a
	}
	o = g
	goto d
h:
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 13296
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, k+24706, c)
	a = m.M
	goto b
e:
	y = m.Env.PyNumber_Check(m, b)
	a = m.M
	if y == 0 {
		goto h
	}
	z = m.Env.PyNumber_Float(m, b)
	a = m.M
	e = z
	goto c
f:
	p = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(p, float64(-1)) != 0 {
		q = p
		goto i
	}
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w != 0 {
		goto b
	}
	q = float64(-1)
i:
	x = m.Env.PyFloat_FromDouble(m, q)
	a = m.M
	e = x
	goto c
g:
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = 0
	if j == f {
		o = f
		goto d
	}
	d = f
	goto a
}
func Fn2336(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn2351(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn2370(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+1203 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[26])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[26]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+832148+e<<2+408))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2426(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn2502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G28
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13424)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G20
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G20
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn2553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn2568(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn2631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn2717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G28
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13424)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G20
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G20
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn2730(m *base.Module) int32 {
	a := m.M
	var o, b, g, p, h, c, q, r, s, t, u, i, d, v, w, j int32
	var e, x, y, k, f, z, A, l, n int32
	var B int64
	o = m.G0
	b = o - 32
	m.G0 = b
	g = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	h = m.Env.PyTuple_FromArray(m, b, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = h
	if h == 0 {
		goto a
	}
	c = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	B = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = B
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u
	i = m.Env.PyTuple_FromArray(m, b, int32(7))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[35]))) = i
	if i == 0 {
		goto a
	}
	d = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	j = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = j
	if j == 0 {
		goto a
	}
	e = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[38])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	k = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[39]))) = k
	if k == 0 {
		goto a
	}
	f = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[40])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	l = m.Env.PyTuple_FromArray(m, b, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[41]))) = l
	if l != 0 {
		n = 0
		goto b
	}
a:
	n = -1
b:
	m.G0 = b + 32
	return n
}
func Fn2739(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn2770(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn2879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn2923(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+1499 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[42])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[42]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+836948+e<<2+1976))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn3225(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[43])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyObject_HasAttrWithError(m, b, B)
	a = m.M
	if k != 0 {
		goto f
	}
	l = 6
g:
	if k == -1 {
		goto h
	}
	n = l
i:
	switch n {
	default:
		c = b
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto m
	}
	e = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = f
	y = e
	goto d
e:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	goto b
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = 0
	if p == g {
		x = b
		y = g
		goto d
	}
	c = g
	goto a
f:
	l = 0
	goto g
h:
	n = 5
	goto i
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
n:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, A, f, d, int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = j
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn3247(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn3347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn3362(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn3379(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+1740 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[44])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[44]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+841748+e<<2+592))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3386(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+1742 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[45])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[45]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+841748+e<<2+628))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3391(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+1744 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[46])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[46]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+841748+e<<2+664))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn3493(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn3508(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn3591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn3648(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn3663(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn3688(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+1921 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[47]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+843620+e<<2+780))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn3746(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn3765(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[48])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyObject_HasAttrWithError(m, b, B)
	a = m.M
	if k != 0 {
		goto f
	}
	l = 6
g:
	if k == -1 {
		goto h
	}
	n = l
i:
	switch n {
	default:
		c = b
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto m
	}
	e = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = f
	y = e
	goto d
e:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	goto b
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = 0
	if p == g {
		x = b
		y = g
		goto d
	}
	c = g
	goto a
f:
	l = 0
	goto g
h:
	n = 5
	goto i
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
n:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, A, f, d, int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = j
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn3792(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn3807(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn3824(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2010 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[49])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[49]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+844564+e<<2+432))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn4109(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn4165(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, b, f, g, h, d, w, i, j, x, y, k, z, l, n, c int32
	var o, e, p, q, r, s, A, t, u int32
	v = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if v != -1 {
		b = m.Env.PyThreadState_GetUnchecked(m)
		a = m.M
		f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if f == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(f)+20))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(g)+12))
				d = *(*int32)(unsafe.Add(a, uint32(h)+8))
				w = m.Env.PyThreadState_GetFrame(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(h)+8)) = w
				if d == 0 {
				} else {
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
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(b)+92))
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
		y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		k = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
		a = m.M
		z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+92)) = z
		l = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		if n == l {
		} else {
			c = m.Env.PyException_GetTraceback(m, n)
			a = m.M
			if c == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(c)+12))
				e = *(*int32)(unsafe.Add(a, uint32(o)+8))
				if e == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
					p = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < p {
					} else {
						q = p + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = q
						if q != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, e)
							a = m.M
						}
					}
				}
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < r {
				} else {
					s = r + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = s
					if s != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l2))) = k
		A = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		if A != -1 {
			u = 1
		} else {
			if k != 0 {
				t = 0
			} else {
				t = -1
			}
			u = t
		}
		return u
	}
	Fn4182(m, l0, l1, l3)
	a = m.M
	return -1
}
func Fn4209(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2212 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[50])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[50]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+847380+e<<2+1804))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4219(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2216 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[51])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[51]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+847380+e<<2+1876))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn4354(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, p, e, g, q, r, h, s, c, t, i, u, v, w, f, j int32
	var x, y, k, d, z, l, A, B, n, o int32
	b = m.Env.PyTuple_New(m, int32(4))
	a = m.M
	if b == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(p)+8))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < g {
		h = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = g + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	r = *(*int32)(unsafe.Add(a, uint32(q)+8))
	h = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	s = m.G5
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	if c < 1073741824 {
		goto d
	}
	t = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
b:
	v = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v
	w = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[52])))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		k = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[52])))
	k = y
e:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b
	z = m.G5
	l = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < l {
		goto f
	}
	A = m.G5
	*(*int32)(unsafe.Add(a, uint32(A))) = l + 1
f:
	B = m.G5
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = B
	return d
a:
	Fn4343(m, b)
	a = m.M
	n = 0
	Fn4343(m, n)
	a = m.M
	o = m.G1
	Fn4355(m, o+75457, 58, o+2115)
	a = m.M
	return n
d:
	i = m.G5
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(i))) = c + 1
	if c == 1073741823 {
		goto b
	}
	u = m.G5
	*(*int32)(unsafe.Add(a, uint32(u))) = c + 2
	goto b
}
func Fn4420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G28
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13424)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G20
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G20
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn4436(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyObject_HasAttrWithError(m, b, B)
	a = m.M
	if k != 0 {
		goto f
	}
	l = 6
g:
	if k == -1 {
		goto h
	}
	n = l
i:
	switch n {
	default:
		c = b
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto m
	}
	e = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = f
	y = e
	goto d
e:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	goto b
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = 0
	if p == g {
		x = b
		y = g
		goto d
	}
	c = g
	goto a
f:
	l = 0
	goto g
h:
	n = 5
	goto i
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
n:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, A, f, d, int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = j
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn4551(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2384 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[54])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[54]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+850452+e<<2+2084))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4633(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn4712(m *base.Module) int32 {
	a := m.M
	var s, b, c, t, u, f, d, v, w, g, h, x, i, j, k, y int32
	var l, n, e, z, A, o, p, B, q, r int32
	s = m.G0
	b = s - 16
	m.G0 = b
	c = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	f = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[57]))) = f
	if f == 0 {
		goto a
	}
	d = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[58])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	g = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = g
	if g == 0 {
		goto a
	}
	h = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[61])))
	i = m.G5
	j = m.Env.PySlice_New(m, i, x, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[62]))) = j
	if j == 0 {
		goto a
	}
	k = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	l = m.G5
	n = m.Env.PySlice_New(m, y, l, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[64]))) = n
	if n == 0 {
		goto a
	}
	e = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[66])))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	o = m.Env.PyTuple_FromArray(m, b+8, int32(2))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[67]))) = o
	if o == 0 {
		goto a
	}
	p = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = B
	q = m.Env.PyTuple_FromArray(m, b+8, int32(1))
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68]))) = q
	if q != 0 {
		r = 0
		goto b
	}
a:
	r = -1
b:
	m.G0 = b + 16
	return r
}
func Fn4736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn4875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn4906(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2603 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[69])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[69]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+853604+e<<2+1980))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4917(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2607 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[70])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[70]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+853604+e<<2+2052))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4922(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2609 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[71])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[71]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+853604+e<<2+2088))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn4962(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn4964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, r, e, s, t, u, f, g, v, h, w, i, x, j, y, k int32
	var c, l, z, A, n, B, o, C, D, p int32
	var q, d, E float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = m.G33
	if b != r {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(e) {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = base.F64_convert_i32_s(s * (1 - e&3))
c:
	E = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = m.Env.PyFloat_FromDouble(m, base.F64_mul(d, E))
	a = m.M
	return u
d:
	return p
b:
	p = 0
	goto d
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		goto a
	}
	v = m.G38
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	if v != h {
		p = h
		goto d
	}
	w = m.G38
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < i {
		goto a
	}
	x = m.G38
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	if j != 0 {
		goto a
	}
	y = m.G38
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if k == 0 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if c == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(l) {
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l1, z*(1-l&3))
	a = m.M
	return A
g:
	q = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(q, float64(-1)) != 0 {
		d = q
		goto c
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		goto b
	}
	d = float64(-1)
	goto c
e:
	D = m.G1
	Fn4973(m, l0, l1, D+94713, l2)
	a = m.M
	goto b
h:
	n = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if n != -1 {
		o = n
		goto i
	}
	B = m.Env.PyErr_Occurred(m)
	a = m.M
	if B != 0 {
		goto b
	}
	o = -1
i:
	C = m.T0[c].(func(*base.Module, int32, int32) int32)(m, l1, o)
	a = m.M
	return C
}
func Fn4991(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, d, s, t, u, v, e, f, g, w, x, h, y, i, z, j int32
	var A, k, l, n, B, o, C, b, D, E, F, G, p int32
	var q, c, H float64
	r = m.G5
	if l1 == r {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(d) {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = base.F64_convert_i32_s(s * (1 - d&3))
c:
	H = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	u = m.Env.PyFloat_FromDouble(m, base.F64_mul(c, H))
	a = m.M
	return u
d:
	return p
b:
	p = 0
	goto d
g:
	v = m.G5
	e = *(*int32)(unsafe.Add(a, uint32(v)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if f == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if g == 0 {
		goto a
	}
	w = m.G38
	x = m.G5
	h = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, x)
	a = m.M
	if w != h {
		p = h
		goto d
	}
	y = m.G38
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < i {
		goto a
	}
	z = m.G38
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = j
	if j != 0 {
		goto a
	}
	A = m.G38
	m.Env.X_Py_Dealloc(m, A)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 15 < uint32(n) {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = B * (1 - n&3)
f:
	D = m.G5
	E = m.T0[l].(func(*base.Module, int32, int32) int32)(m, D, b)
	a = m.M
	return E
h:
	q = m.Env.PyLong_AsDouble(m, l0)
	a = m.M
	if base.F64_ne(q, float64(-1)) != 0 {
		c = q
		goto c
	}
	t = m.Env.PyErr_Occurred(m)
	a = m.M
	if t != 0 {
		goto b
	}
	c = float64(-1)
	goto c
e:
	F = m.G1
	G = m.G5
	Fn4973(m, l0, G, F+94713, l2)
	a = m.M
	goto b
i:
	o = m.Env.PyLong_AsSsize_t(m, l0)
	a = m.M
	if o != -1 {
		b = o
		goto f
	}
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		goto b
	}
	b = -1
	goto f
}
func Fn5028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G28
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13424)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G20
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G20
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn5046(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, b, s, t, h, u, v, w, x, y, z, e, i, j, f int32
	var k, A, B, C, D, E, g, l, n, o, d int32
	var p, q float64
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = m.G34
	if s != t {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(h) {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = m.Env.PyFloat_FromDouble(m, base.F64_convert_i32_s(u*(1-h&3)))
	a = m.M
	e = v
c:
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i <= 1073741823 {
		goto g
	}
	d = 0
a:
	m.G0 = c + 16
	return d
d:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		d = g
		goto a
	}
	o = g
	goto d
h:
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 13296
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, k+24706, c)
	a = m.M
	goto b
e:
	y = m.Env.PyNumber_Check(m, b)
	a = m.M
	if y == 0 {
		goto h
	}
	z = m.Env.PyNumber_Float(m, b)
	a = m.M
	e = z
	goto c
f:
	p = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(p, float64(-1)) != 0 {
		q = p
		goto i
	}
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w != 0 {
		goto b
	}
	q = float64(-1)
i:
	x = m.Env.PyFloat_FromDouble(m, q)
	a = m.M
	e = x
	goto c
g:
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = 0
	if j == f {
		o = f
		goto d
	}
	d = f
	goto a
}
func Fn5152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn5229(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2750 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[72])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[72]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+855796+e<<2+2796))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5234(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2752 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[73])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[73]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+855796+e<<2+2832))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn5426(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G28
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13424)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G20
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G20
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn5467(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k int32
	var l, n int64
	b = m.Env.PyList_New(m, int32(4))
	a = m.M
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
		n = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(c))) = n
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
		}
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
		}
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
		}
	}
	return b
}
func Fn5493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn5527(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2951 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[74])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[74]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+858884+e<<2+1556))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5547(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2959 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[75])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[75]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+858884+e<<2+1700))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5553(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2961 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[76])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[76]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+858884+e<<2+1736))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5559(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2963 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
		goto e
	}
a:
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[77])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 24 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[77]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+858884+e<<2+1772))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5586(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2973 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[78])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[78]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+858884+e<<2+1952))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5591(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+2975 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[79])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 24 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[79]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+858884+e<<2+1988))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn5650(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn5727(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn5834(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn5946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn5972(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn5975(m *base.Module) int32 {
	a := m.M
	var i, e, j, B, k, l, f, C, D, n, o, p, q, b, E, g int32
	var F, G, r, H, h, s, t, c, u, v, w, x, y, z, d int32
	var A int64
	_ = C
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[80])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[81])))
	if j < 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if B != 16 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[81]))) = l
	f = *(*int32)(unsafe.Add(a, uint32(k+862436+l<<2)+812))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f))) = A
	C = m.Env.PyObject_Init(m, f, e)
	a = m.M
	b = f
e:
	E = m.G2
	g = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[83])))
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	h = Fn5987(m, F, E+3221, G, b, r, r, H)
	a = m.M
	if h == 0 {
		c = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = h
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = b
		z = h
		goto d
	}
	d = h
a:
	return d
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
b:
	u = m.G1
	Fn5971(m, u+31737, 21, u+3376)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 0
	if w != 0 {
		d = x
		goto a
	}
	y = c
	z = x
	goto d
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)+152))
	n = m.T0[D].(func(*base.Module, int32, int32) int32)(m, e, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		c = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	c = q
	goto b
}
func Fn5977(m *base.Module) int32 {
	a := m.M
	var i, e, j, B, k, l, f, C, D, n, o, p, q, b, E, g int32
	var F, G, r, H, h, s, t, c, u, v, w, x, y, z, d int32
	var A int64
	_ = C
	i = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[86])))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[87])))
	if j < 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if B != 16 {
		goto c
	}
	k = m.G1
	l = j + -1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[87]))) = l
	f = *(*int32)(unsafe.Add(a, uint32(k+862436+l<<2)+848))
	A = 0
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = A
	*(*int64)(unsafe.Add(a, uint32(f))) = A
	C = m.Env.PyObject_Init(m, f, e)
	a = m.M
	b = f
e:
	E = m.G2
	g = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[82])))
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[88])))
	r = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[84])))
	H = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[85])))
	h = Fn5987(m, F, E+3222, G, b, r, r, H)
	a = m.M
	if h == 0 {
		c = b
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = h
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t == 0 {
		y = b
		z = h
		goto d
	}
	d = h
a:
	return d
d:
	m.Env.X_Py_Dealloc(m, y)
	a = m.M
	d = z
	goto a
b:
	u = m.G1
	Fn5971(m, u+31737, 22, u+3376)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = 0
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = 0
	if w != 0 {
		d = x
		goto a
	}
	y = c
	z = x
	goto d
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)+152))
	n = m.T0[D].(func(*base.Module, int32, int32) int32)(m, e, 0)
	a = m.M
	if n != 0 {
		b = n
		goto e
	}
	o = m.G5
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < p {
		c = o
		goto b
	}
	q = m.G5
	*(*int32)(unsafe.Add(a, uint32(q))) = p + 1
	c = q
	goto b
}
func Fn6001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn6294(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, k, l, n, o, p, q, r, s, t, u, v, w, x, e, y int32
	var z, A, B, C, D, E, c, F, d, f, G, H, g, h, i, j int32
	b = m.Env.PyDict_New(m)
	a = m.M
	if b == 0 {
		goto b
	}
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[89])))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	o = *(*int32)(unsafe.Add(a, uint32(n)+8))
	p = m.Env.PyDict_SetItem(m, b, l, o)
	a = m.M
	if p < 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[90])))
	s = m.G5
	t = m.Env.PyDict_SetItem(m, b, r, s)
	a = m.M
	if t < 0 {
		goto a
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[91])))
	w = m.G5
	x = m.Env.PyDict_SetItem(m, b, v, w)
	a = m.M
	if x < 0 {
		goto a
	}
	e = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[92])))
	z = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[93])))
	A = m.Env.PyDict_SetItem(m, b, y, z)
	a = m.M
	if A < 0 {
		goto a
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[94])))
	D = m.G5
	E = m.Env.PyDict_SetItem(m, b, C, D)
	a = m.M
	if E < 0 {
		goto a
	}
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto a
	}
	F = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[95])))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		g = d
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[95])))
	g = H
c:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	return c
b:
	j = m.G1
	Fn6298(m, j+75198, 1521, j+1266)
	a = m.M
	return 0
a:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
}
func Fn6320(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn6361(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3395 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[96])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[96]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+882980+e<<2+2852))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn6399(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn6595(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn6748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn6887(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn6893(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, u, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t int32
	b = m.Env.PyList_New(m, l1)
	a = m.M
	if b == 0 {
	} else {
		if l1 == 0 {
		} else {
			c = l1 << 2
			if c == 0 {
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(b)+12))
				base.MemoryCopy(m, u, l0, c)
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
								if l1 == 6 {
								} else {
									q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
									r = *(*int32)(unsafe.Add(a, uint32(q)))
									if 1073741823 < r {
									} else {
										*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
									}
									if l1 == 7 {
									} else {
										s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
										t = *(*int32)(unsafe.Add(a, uint32(s)))
										if 1073741823 < t {
										} else {
											*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
										}
									}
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
func Fn7024(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn7058(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3752 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[97])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[97]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+889188+e<<2+3400))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7101(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3768 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[98])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[98]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+889188+e<<2+3688))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7117(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3774 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[99])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[99]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+889188+e<<2+3796))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7144(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3784 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[100])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[100]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+889188+e<<2+3976))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7160(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+3790 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[101])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[101]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+889188+e<<2+4084))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7209(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn7558(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4121 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[102])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[102]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+894596+e<<2+448))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7612(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn7737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn7781(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4238 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[103])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[103]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+895716+e<<2+572))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn7826(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn8079(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn8147(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4418 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[104])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[104]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+897540+e<<2)+uint32(_consts[105]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8152(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4420 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[106])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[106]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+897540+e<<2)+uint32(_consts[107]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8163(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4424 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[108])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[108]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+897540+e<<2)+uint32(_consts[109]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8168(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4426 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[110])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[110]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+897540+e<<2)+uint32(_consts[111]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8185(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4432 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[112])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[112]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+897540+e<<2)+uint32(_consts[113]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8196(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4436 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[114])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[114]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+897540+e<<2)+uint32(_consts[115]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8201(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+4438 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[116])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[116]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+897540+e<<2)+uint32(_consts[117]))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn8250(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G28
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13424)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G20
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G20
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn8261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn8611(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn8734(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn8839(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn8869(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn9024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn9047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn9277(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, b, s, t, h, u, v, w, x, y, z, e, i, j, f int32
	var k, A, B, C, D, E, g, l, n, o, d int32
	var p, q float64
	_ = E
	r = m.G0
	c = r - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	t = m.G34
	if s != t {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 15 < uint32(h) {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = m.Env.PyFloat_FromDouble(m, base.F64_convert_i32_s(u*(1-h&3)))
	a = m.M
	e = v
c:
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i <= 1073741823 {
		goto g
	}
	d = 0
a:
	m.G0 = c + 16
	return d
d:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	d = o
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	g = -1
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = g
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		d = g
		goto a
	}
	o = g
	goto d
h:
	k = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 13296
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
	C = m.G10
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = m.Env.PyErr_Format(m, D, k+24706, c)
	a = m.M
	goto b
e:
	y = m.Env.PyNumber_Check(m, b)
	a = m.M
	if y == 0 {
		goto h
	}
	z = m.Env.PyNumber_Float(m, b)
	a = m.M
	e = z
	goto c
f:
	p = m.Env.PyLong_AsDouble(m, b)
	a = m.M
	if base.F64_ne(p, float64(-1)) != 0 {
		q = p
		goto i
	}
	w = m.Env.PyErr_Occurred(m)
	a = m.M
	if w != 0 {
		goto b
	}
	q = float64(-1)
i:
	x = m.Env.PyFloat_FromDouble(m, q)
	a = m.M
	e = x
	goto c
g:
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	f = 0
	if j == f {
		o = f
		goto d
	}
	d = f
	goto a
}
func Fn9369(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn9457(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn9598(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn9695(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn9780(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn9949(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, w, d, e, f, g, h, i, j, k, l, n, o, p, q int32
	var r, s, t, u, v int32
	var x, y, z, A int64
	c = m.Env.PyList_New(m, int32(9))
	a = m.M
	if c == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(c)+12))
		w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = w
		x = *(*int64)(unsafe.Add(a, uint32(l0)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
		y = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
		z = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = z
		A = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b))) = A
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
		}
		f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		g = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
		}
		h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
		}
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		k = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		if 1073741823 < n {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
		}
		o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		p = *(*int32)(unsafe.Add(a, uint32(o)))
		if 1073741823 < p {
		} else {
			*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		if 1073741823 < r {
		} else {
			*(*int32)(unsafe.Add(a, uint32(q))) = r + 1
		}
		s = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		t = *(*int32)(unsafe.Add(a, uint32(s)))
		if 1073741823 < t {
		} else {
			*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		if 1073741823 < v {
		} else {
			*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
		}
	}
	return c
}
func Fn10131(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn10218(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn10294(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn10345(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[118])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyObject_HasAttrWithError(m, b, B)
	a = m.M
	if k != 0 {
		goto f
	}
	l = 6
g:
	if k == -1 {
		goto h
	}
	n = l
i:
	switch n {
	default:
		c = b
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto m
	}
	e = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = f
	y = e
	goto d
e:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	goto b
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = 0
	if p == g {
		x = b
		y = g
		goto d
	}
	c = g
	goto a
f:
	l = 0
	goto g
h:
	n = 5
	goto i
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
n:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, A, f, d, int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = j
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn10480(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn10695(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn10804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn10916(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn10947(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+6014 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[119])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 28 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[119]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+929940+e<<2+644))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn11005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn11051(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn11082(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+6077 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[120])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[120]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+930676+e<<2+1668))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn11156(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn11010(m, b)
	a = m.M
	Fn11010(m, i)
	a = m.M
	Fn11010(m, j)
	a = m.M
	Fn11010(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn11148(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn11147(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn11321(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn11357(m *base.Module, l0 int32) {
	a := m.M
	var o, p, q, r, s, t, u, b, f, g, c, h, i, d, j, k int32
	var v, l, e, w, n, x int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+196))
	if p == 0 {
		goto a
	}
	q = m.Env.PyObject_GC_IsFinalized(m, l0)
	a = m.M
	if q != 0 {
		goto a
	}
	r = m.G2
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+24))
	if t != r+6238 {
		goto a
	}
	u = m.Env.PyObject_CallFinalizerFromDealloc(m, l0)
	a = m.M
	if u != 0 {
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
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if c == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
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
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto d
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
d:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[121])))
	if 7 < e {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if w != 20 {
		goto f
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[121]))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(n+932868+e<<2+776))) = l0
	return
e:
	return
f:
	x = *(*int32)(unsafe.Add(a, uint32(l)+160))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto e
}
func Fn11405(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+622464+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
func Fn11406(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, i, d, j, p, q, r, s, t, u, v, f, w, x, k int32
	var l, n, y, g, z, A, h, o, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if c != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i <= 1073741823 {
		goto d
	}
	return l1
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d != 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
	return l1
b:
	return e
e:
	if !(c <= d^2147483647) {
		p = m.G1
		q = m.G28
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		m.Env.PyErr_SetString(m, r, p+13424)
		a = m.M
		return 0
	}
	if b == l1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t != -1 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = m.G20
	if u != v {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if f&3 != 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = m.G20
	if w != x {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	l = 2
	n = 7
	if uint32(int32(uint32(f)>>(uint(l)%32))&n) < uint32(int32(uint32(k)>>(uint(l)%32))&n) {
		goto a
	}
	if k&64 != 0 {
		goto f
	}
	if f&64 != 0 {
		goto a
	}
f:
	y = m.Env.PyUnicode_Resize(m, l0, d+c)
	a = m.M
	if y == 0 {
		goto g
	}
	return 0
a:
	C = m.Env.PyUnicode_Concat(m, b, l1)
	a = m.M
	e = C
	goto b
g:
	g = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = m.Env.PyUnicode_CopyCharacters(m, z, c, l1, g, d)
	a = m.M
	if A < g {
		e = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < o {
		e = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = o + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	return B
}
func Fn11411(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, c, b, k, l, n, e, v, f, d, g, o, w, p, q, x int32
	var y, z, A, B, h, i, j, r, s, t int32
	_ = z
	u = m.G0
	c = u - 16
	m.G0 = c
	b = m.Env.PyObject_GetIter(m, l0)
	a = m.M
	if b != 0 {
		goto d
	}
	k = 0
	h = l0
	i = k
	j = k
a:
	Fn11283(m, b)
	a = m.M
	Fn11283(m, i)
	a = m.M
	Fn11283(m, j)
	a = m.M
	Fn11283(m, h)
	a = m.M
	t = -1
e:
	m.G0 = c + 16
	return t
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	t = 0
	goto e
d:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, l0)
	a = m.M
c:
	e = 0
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(v)+112))
	d = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if d == e {
		o = e
		goto g
	}
	g = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	if g != 0 {
		goto h
	}
	o = 1
g:
	w = Fn11409(m)
	a = m.M
	if w != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = m.G1
	if d != 0 {
		goto j
	}
	q = 24961
k:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p + q
	x = m.G24
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = m.Env.PyErr_Format(m, y, p+48057, c)
	a = m.M
i:
	h = e
	i = d
	j = 0
	goto a
h:
	A = m.T0[f].(func(*base.Module, int32) int32)(m, b)
	a = m.M
	B = Fn11414(m, A)
	a = m.M
	if B == 0 {
		goto f
	}
	h = 0
	i = d
	j = g
	goto a
j:
	q = 95378
	goto k
}
func Fn11413(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn11553(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn11572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[122])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyObject_HasAttrWithError(m, b, B)
	a = m.M
	if k != 0 {
		goto f
	}
	l = 6
g:
	if k == -1 {
		goto h
	}
	n = l
i:
	switch n {
	default:
		c = b
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto m
	}
	e = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = f
	y = e
	goto d
e:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	goto b
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = 0
	if p == g {
		x = b
		y = g
		goto d
	}
	c = g
	goto a
f:
	l = 0
	goto g
h:
	n = 5
	goto i
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
n:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, A, f, d, int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = j
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn11620(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[123])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyObject_HasAttrWithError(m, b, B)
	a = m.M
	if k != 0 {
		goto f
	}
	l = 6
g:
	if k == -1 {
		goto h
	}
	n = l
i:
	switch n {
	default:
		c = b
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto m
	}
	e = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = f
	y = e
	goto d
e:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	goto b
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = 0
	if p == g {
		x = b
		y = g
		goto d
	}
	c = g
	goto a
f:
	l = 0
	goto g
h:
	n = 5
	goto i
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
n:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, A, f, d, int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = j
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn11768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, A, b, B, k, l, n, o, p, g, q, r, C, h, f, d int32
	var D, i, s, j, t, u, e, v, w, x, y, c int32
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[124])))
	b = m.Env.PyImport_GetModule(m, l0)
	a = m.M
	if b == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = m.Env.PyObject_HasAttrWithError(m, b, B)
	a = m.M
	if k != 0 {
		goto f
	}
	l = 6
g:
	if k == -1 {
		goto h
	}
	n = l
i:
	switch n {
	default:
		c = b
	case 1, 2, 3, 4:
		goto j
	case 5:
		goto k
	case 6:
		goto l
	}
a:
	return c
d:
	m.Env.X_Py_Dealloc(m, x)
	a = m.M
	c = y
	goto a
b:
	h = 0
	f = m.Env.PyFrozenDict_New(m, h)
	a = m.M
	if f == h {
		c = h
		goto a
	}
	d = m.Env.PyList_New(m, int32(1))
	a = m.M
	if d != 0 {
		goto m
	}
	e = 0
c:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		c = e
		goto a
	}
	x = f
	y = e
	goto d
e:
	C = m.Env.PyErr_Occurred(m)
	a = m.M
	if C != 0 {
		c = 0
		goto a
	}
	goto b
j:
	base.Wasm_trap_unreachable()
	for {
	}
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
k:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		c = 0
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = 0
	if p == g {
		x = b
		y = g
		goto d
	}
	c = g
	goto a
f:
	l = 0
	goto g
h:
	n = 5
	goto i
m:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = s + 1
n:
	j = m.Env.PyImport_ImportModuleLevelObject(m, l0, A, f, d, int32(0))
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		e = j
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		e = j
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	e = j
	goto c
}
func Fn11797(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, w, x, y, b, h, i, j, d, z, k, l, A, B, n, C int32
	var o, p, c, q, e, r, s, t, u, D, v, f int32
	g = -1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if w != g {
		goto e
	}
	if l1 == 0 {
		f = g
		goto c
	}
	x = m.G25
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	m.Env.PyErr_SetNone(m, y)
	a = m.M
	return -1
c:
	return f
e:
	b = m.Env.PyThreadState_GetUnchecked(m)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if h == 0 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	d = *(*int32)(unsafe.Add(a, uint32(j)+8))
	z = m.Env.PyThreadState_GetFrame(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = z
	if d == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	A = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l0 + 16
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, l0, b, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = C
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = o
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if p == o {
		goto b
	}
	c = m.Env.PyException_GetTraceback(m, p)
	a = m.M
	if c == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if e == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
d:
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	D = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if D != -1 {
		f = 1
		goto c
	}
	if n != 0 {
		goto f
	}
	v = -1
g:
	f = v
	goto c
f:
	v = 0
	goto g
}
func Fn11979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, h, u, b, i, c, j, k, l, n, g, o, p, q, r int32
	var d, s, t int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = 0
	if e != 0 {
		b = *(*int32)(unsafe.Add(a, uint32(e)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		c = m.Env.PyException_GetTraceback(m, e)
		a = m.M
		if c == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < j {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
		}
		l = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l1))) = b
		*(*int32)(unsafe.Add(a, uint32(l2))) = e
		*(*int32)(unsafe.Add(a, uint32(l3))) = c
		n = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		g = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = e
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
		if c == 0 {
			d = g
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				d = g
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				if r != 0 {
					d = g
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
					d = g
				}
			}
		}
	} else {
		f = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = f
		*(*int32)(unsafe.Add(a, uint32(l2))) = f
		*(*int32)(unsafe.Add(a, uint32(l3))) = f
		h = *(*int32)(unsafe.Add(a, uint32(l0)+92))
		u = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = f
		d = u
	}
	if d == 0 {
	} else {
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
	return
}
func Fn11983(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, j, g, z, b, f, k, l, A, n, o, h, p, c, d, e int32
	var i, q, B, r, s, t, C, u, v, D, E, F, w, x int32
	y = m.G1
	j = 4
	if l3 < j {
		goto e
	}
	g = j
f:
	z = *(*int32)(unsafe.Add(a, uint32(y+632128+g<<2)))
	b = m.Env.PyUnicode_New(m, l2, z)
	a = m.M
	if b == 0 {
		goto a
	}
	f = g >> 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k&32 == 0 {
		goto g
	}
	if k&64 != 0 {
		goto h
	}
	l = 28
i:
	n = b + l
j:
	o = int32(base.Ui32(int32(2147483647)) >> (uint(f) % 32))
	if o < l2 {
		goto c
	}
	h = l0
	p = l1
	c = 0
k:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	e = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if e == 0 {
		u = c
		goto l
	}
	if o-e < c {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i&32 == 0 {
		goto m
	}
	if i&64 != 0 {
		goto n
	}
	q = 28
o:
	r = d + q
p:
	if int32(uint32(i)>>2)&7 != int32(1)<<(uint(f)%32) {
		goto q
	}
	s = e << (uint(f) % 32)
	if s == 0 {
		goto b
	}
	base.MemoryCopy(m, int32(int64(n)+int64(c<<(uint(f)%32))), r, s)
b:
	u = e + c
l:
	v = p + -1
	if v != 0 {
		h = h + 4
		p = v
		c = u
		goto k
	}
	return b
a:
	return 0
e:
	g = l3
	goto f
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = A
	goto j
h:
	l = 20
	goto i
d:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
c:
	D = m.G1
	E = m.G28
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	m.Env.PyErr_SetString(m, F, D+50295)
	a = m.M
	goto d
m:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	r = B
	goto p
n:
	q = 20
	goto o
q:
	t = 0
	C = m.Env.PyUnicode_CopyCharacters(m, b, c, d, t, e)
	a = m.M
	if C < t {
		goto d
	}
	goto b
	goto b
}
