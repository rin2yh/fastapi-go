//go:build !arm64 && !amd64

package p61

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p60"
	"unsafe"
)

func Fn218(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 604380
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn219(m, c+604376, b+16, c+493172)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return
}
func Fn224(m *base.Module, l0 int32) {
	a := m.M
	var u, d, k, l, n, o, g, v, e, h, w, b, p, x, q, i int32
	var r, y, z, A, B, f, C, s, D, j, E, c, F, t int32
	u = m.G0
	d = u - 16
	m.G0 = d
	k = m.G1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[2]))))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[2]))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(l)
	if l == n {
		goto b
	}
	o = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[3])))
	v = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[4])))
	if g != v {
		goto a
	}
	e = m.G1
	h = 4
	w = m.G0
	b = w - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4])))
	x = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5])))
	q = p << 1
	if uint32(h) < uint32(q) {
		goto c
	}
	i = h
d:
	r = 4
	Fn3040(m, b+h, p, x, i, r, r)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 1 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, z, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = m.G1
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 39091
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 15
	F = m.G1
	t = F + 595224
	Fn784(m, 0, c+8, t, c+12, t, j+474870, 65, j+595640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(C+g<<2))) = l0
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))) = uint8(s)
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[2]))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[3]))) = g + s
	m.G0 = d + 16
	return
c:
	i = q
	goto d
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[4]))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[5]))) = B
	m.G0 = b + 16
	goto a
}
func Fn245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, c, g, o, p, q, r, d, h, i, s, t, e, u int32
	var j, f, k int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if c <= -1 {
		t = m.G0
		e = t - 16
		m.G0 = e
		if c != -1 {
			k = m.G1
			Fn217(m, k+205496, 125, k+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			u = m.G2
			j = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(u+j)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+j, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = c + 1
		o = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[1]))))
		if o == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		p = m.G1
		q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[6])))
		if q == 2 {
		} else {
			Fn215(m, b+15)
			a = m.M
		}
		r = m.G1
		d = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
		}
		i = m.G1
		s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
		*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = s + -1
		m.G0 = b + 16
		return d
	}
}
func Fn246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, n, o, p, q, c, g, r, s, h, i, t, u, d int32
	var v, j, e, k, w, x int32
	l = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if b <= -1 {
		u = m.G0
		d = u - 16
		m.G0 = d
		if b != -1 {
			k = m.G1
			Fn217(m, k+205496, 125, k+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			v = m.G2
			j = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(v+j)<<32 | base.I64_extend_i32_u(e+525876)
			Fn217(m, e+3861, d+j, e+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = b + 1
		n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
		if n == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		o = m.G1
		p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[6])))
		if p != 2 {
			w = m.G1
			x = m.G1
			Fn296(m, x+76355, 43, w+497472)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			q = m.G1
			c = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[7])))
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741824 <= g {
				h = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
				r = m.G1
				s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
				h = s
			}
			i = m.G1
			t = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = t + -1
			return h
		}
	}
}
func Fn267(m *base.Module) int32 {
	a := m.M
	var d, k, b, e, c, f, g, h, i, l, j int32
	d = m.Env.Malloc(m, int32(4))
	a = m.M
	if d == 0 {
		j = 4
		Fn2748(m, j, j)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(d))) = k + 202584
		b = m.Env.Malloc(m, int32(8))
		a = m.M
		if b == 0 {
			Fn2748(m, 8, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			e = m.G1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 523940
			c = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8])))
			if c != 0 {
				f = c
			} else {
				f = b
			}
			*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[8]))) = f
			if c != 0 {
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				h = *(*int32)(unsafe.Add(a, uint32(b)+4))
				i = *(*int32)(unsafe.Add(a, uint32(h)))
				if i == 0 {
				} else {
					m.T0[i].(func(*base.Module, int32))(m, g)
					a = m.M
				}
				l = *(*int32)(unsafe.Add(a, uint32(h)+4))
				if l == 0 {
				} else {
					m.Env.Free(m, g)
					a = m.M
				}
				m.Env.Free(m, b)
				a = m.M
				return c
			}
			return b
		}
	}
}
func Fn284(m *base.Module, l0 int32) {
	a := m.M
	var b, c, g, d, h, i, j, k, l, e, n, f, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 8 < uint32(b) {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if l == 0 {
		} else {
			e = k
			n = l
			for {
				f = *(*int32)(unsafe.Add(a, uint32(e)))
				o = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < o {
				} else {
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = p
					if p != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, f)
						a = m.M
					}
				}
				q = n + -1
				if q != 0 {
					e = e + 4
					n = q
					continue
				}
				break
				break
			}
		}
		m.Env.Free(m, k)
		a = m.M
	} else {
		if b == 0 {
		} else {
			c = l0 + 4
			g = b
			for {
				d = *(*int32)(unsafe.Add(a, uint32(c)))
				h = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < h {
				} else {
					i = h + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = i
					if i != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, d)
						a = m.M
					}
				}
				j = g + -1
				if j != 0 {
					c = c + 4
					g = j
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn290(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, k, d, l, n, o, p, q, e, g, r, h, b, s, f int32
	var t, u, v, w, x, y, z, A, i int64
	j = m.G0
	c = j - 48
	m.G0 = c
	k = m.Env.PyDict_SetItem(m, l1, l2, l3)
	a = m.M
	if -1 < k {
		i = 0
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto d
	}
	e = c + 8
	g = 0
	r = m.G0
	h = 48
	b = r - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + h
e:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	i = 1
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 48
	return
d:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn189(m, c+8)
	a = m.M
	goto e
}
func Fn294(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c, j int32
	var k, l int64
	d = m.G0
	b = d - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 4
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	Fn219(m, l0, b+32, f+493292)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+20))
		i = *(*int32)(unsafe.Add(a, uint32(b)+24))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 48
	return
}
func Fn299(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, g, l, n, o, h, c, d, p, q, r, i, e, j, f int32
	var s, t int32
	k = m.G0
	b = k - 48
	m.G0 = b
	g = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[11]))))
	if n != 3 {
		goto a
	}
	i = g + 508956
b:
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 1
c:
	f = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if f != 0 {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 48
		return
	}
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = m.G1
	Fn225(m, b+16, s+41686, 22)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G0
	h = 16
	c = o - h
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 509876
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 508900
	p = m.G2
	Fn196(m, b+8, d+508916, p+36, d+41686, 22, c+4)
	a = m.M
	m.G0 = c + h
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = r
	goto b
}
func Fn325(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, c, n, o, p int32
	d = m.G0
	b = d - 16
	m.G0 = b
	switch l2 + -3 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	case 3:
		goto e
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	l = m.G2
	c = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(l+c)<<32 | base.I64_extend_i32_u(b)
	n = m.G1
	Fn975(m, l0+c, n+33930, b+c)
	a = m.M
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
b:
	m.G0 = b + 16
	return
f:
	p = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(p)
	goto b
c:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	if (j^25960|(k^120))&65535 == 0 {
		goto f
	}
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if g^1702060386|(h^13366) != 0 {
		goto a
	}
	i = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(i)
	goto b
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != 946238581 {
		goto a
	}
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(f)
	goto b
}
func Fn328(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 604440
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn219(m, c+604576, b+16, c+493352)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return
}
func Fn347(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, c, h, i, j, d, k, e, f int32
	var l, n, o, p, q int64
	g = m.G0
	b = g - 48
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == -1 {
		goto a
	}
	Fn459(m, b+8, l1)
	a = m.M
	if c == 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, h)
	a = m.M
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = j
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	f = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 48
	return
c:
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	f = 1
	goto e
a:
	l = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	d = m.Env.PyLong_FromLongLong(m, l)
	a = m.M
	if d != 0 {
		e = d
		goto d
	}
	k = m.G1
	Fn167(m, k+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, d, n, o, p, q, r, e, s int32
	var t, c int32
	f = m.G0
	b = f - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == -1 {
		d = b + 8
		n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn426(m, d, n)
		a = m.M
		o = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(o+47)<<32 | base.I64_extend_i32_u(d)
		p = m.G1
		q = *(*int32)(unsafe.Add(a, uint32(l1)))
		r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		e = Fn306(m, q, r, p+3861, b+24)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if s < 1 {
			c = e
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(b)+12))
			m.Env.Free(m, t)
			a = m.M
			c = e
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
		h = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(h+46)<<32 | base.I64_extend_i32_u(b+24)
		i = m.G1
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		l = Fn306(m, j, k, i+3861, b+8)
		a = m.M
		c = l
	}
	m.G0 = b + 32
	return c
}
func Fn351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, d, j, k, e, f, g int32
	var l int64
	h = m.G0
	b = h - 16
	m.G0 = b
	if l2&1 == 0 {
		goto a
	}
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l2) >> 1)
	i = m.G1
	e = i + 493664
	f = c
c:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	m.G0 = b + 16
	return
d:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn214(m, b+4, l1, l2)
	a = m.M
	d = m.Env.Malloc(m, int32(12))
	a = m.M
	if d == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	l = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	k = m.G1
	e = k + 493136
	f = d
	goto c
}
func Fn361(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, j, c, k, l, d, n, e, f, o int32
	var p, q, r, s int64
	g = m.G0
	b = g - 48
	m.G0 = b
	h = m.Env.PyByteArray_AsString(m, l1)
	a = m.M
	i = m.Env.PyByteArray_Size(m, l1)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	Fn358(m, b+8, j, h, i)
	a = m.M
	c = 1
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if k != c {
		goto a
	}
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	f = c
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 48
	return
c:
	o = m.G1
	Fn167(m, o+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = m.Env.PyUnicode_FromStringAndSize(m, d, n)
	a = m.M
	if e == 0 {
		goto c
	}
	if l < 1 {
		goto d
	}
	m.Env.Free(m, d)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	f = 0
	goto b
}
func Fn362(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, c, b, h, i, j, d, e int32
	var f int64
	g = m.G0
	c = g - 16
	m.G0 = c
	f = base.I64_extend_i32_u(l2) * base.I64_extend_i32_u(l1)
	if base.I32_wrap_i64(int64(uint64(f)>>32)) != 0 {
		goto a
	}
	b = base.I32_wrap_i64(f)
	if 2147483644 < uint32(b) {
		goto a
	}
	if b != 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 17179869184
d:
	e = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = c + 16
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = 1
	goto b
c:
	if 3 < uint32(b) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	h = m.Env.Posix_memalign(m, c+12, int32(4), b)
	a = m.M
	if h != 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = i
g:
	if d != 0 {
		goto h
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 4
	e = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto d
e:
	j = m.Env.Malloc(m, b)
	a = m.M
	d = j
	goto g
}
func Fn372(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyObject_Size(m, l1)
	a = m.M
	if -1 < g {
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto d
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
e:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
d:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
	goto f
b:
	Fn189(m, c+8)
	a = m.M
	goto e
}
func Fn379(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, o, d, g, e, p, c, h, i, q int32
	var r, s, t, u, j int64
	k = m.G0
	b = k - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = Fn338(m, f)
	a = m.M
	if l != 0 {
		goto a
	}
	Fn450(m, b+8)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
d:
	m.G0 = b + 80
	return
b:
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	e = m.G1
	p = m.G0
	c = p - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 206064
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	h = m.G2
	j = 32
	i = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(h+28)<<(uint(j)%64) | base.I64_extend_i32_u(c+i)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(h+i)<<(uint(j)%64) | base.I64_extend_i32_u(c)
	q = m.G1
	Fn217(m, q+3518, c+16, e+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto d
}
func Fn381(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, o, d, g, e, p, c, h, i, q int32
	var r, s, t, u, j int64
	k = m.G0
	b = k - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = Fn339(m, f)
	a = m.M
	if l != 0 {
		goto a
	}
	Fn450(m, b+8)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
d:
	m.G0 = b + 80
	return
b:
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	e = m.G1
	p = m.G0
	c = p - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 206064
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	h = m.G2
	j = 32
	i = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(h+28)<<(uint(j)%64) | base.I64_extend_i32_u(c+i)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(h+i)<<(uint(j)%64) | base.I64_extend_i32_u(c)
	q = m.G1
	Fn217(m, q+3518, c+16, e+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto d
}
func Fn383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, o, d, g, e, p, c, h, i, q int32
	var r, s, t, u, j int64
	k = m.G0
	b = k - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = Fn340(m, f)
	a = m.M
	if l != 0 {
		goto a
	}
	Fn450(m, b+8)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(o)+8))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
d:
	m.G0 = b + 80
	return
b:
	r = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = u
	e = m.G1
	p = m.G0
	c = p - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 206064
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	h = m.G2
	j = 32
	i = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(h+28)<<(uint(j)%64) | base.I64_extend_i32_u(c+i)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(h+i)<<(uint(j)%64) | base.I64_extend_i32_u(c)
	q = m.G1
	Fn217(m, q+3518, c+16, e+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto d
}
func Fn387(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, i, j, d, e, k, l int32
	var n, o, p, q int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn451(m, b+8, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if c == 0 {
			k = *(*int32)(unsafe.Add(a, uint32(l1)))
			l = *(*int32)(unsafe.Add(a, uint32(k+4)))
			Fn396(m, l0+8, l)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l2)+204))
			i = *(*int32)(unsafe.Add(a, uint32(c)+72))
			*(*int32)(unsafe.Add(a, uint32(l2)+204)) = i
			j = *(*int32)(unsafe.Add(a, uint32(c)+64))
			Fn452(m, l0, j+8, l1, l2)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l2)+204)) = h
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < d {
			} else {
				e = d + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = e
				if e != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, c)
					a = m.M
				}
			}
		}
	} else {
		n = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = p
		q = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 48
	return
}
func Fn389(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyObject_GetAttr(m, l1, l2)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto c
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto e
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
f:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
	goto b
e:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn395(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyObject_CallOneArg(m, l2, l1)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
c:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto e
	}
	Fn187(m, c+47)
	a = m.M
e:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto c
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
f:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
	goto b
d:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn401(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyFrozenDict_New(m, l1)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto c
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto e
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
f:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
	goto b
e:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn410(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyObject_GetIter(m, l1)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
c:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto e
	}
	Fn187(m, c+47)
	a = m.M
e:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto c
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
f:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
	goto b
d:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn411(m *base.Module, l0 int32) {
	a := m.M
	var b, f, g, c, h, i, o, d, e, j, k, l, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, c)
				a = m.M
			}
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if o == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if e == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < j {
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = k
				if k != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, e)
					a = m.M
				}
			}
		}
		if d == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < l {
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = n
				if n != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, d)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, h, d, p, i, j, q, k, r, e, s, c, l, f, g int32
	var n, t int32
	o = m.G0
	b = o - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if h != d {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = 1
	j = d + i
	Fn2750(m, b+4, d, p, j)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == i {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(r)
	f = k
	g = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 16
	return
d:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == 0 {
		goto e
	}
	Fn194(m, n, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d))) = uint8(s)
	c = d + 1
	if uint32(h) <= uint32(c) {
		f = e
		g = c
		goto a
	}
	if c == 0 {
		m.Env.Free(m, e)
		a = m.M
		f = 1
		g = c
		goto a
	}
	l = m.Env.Realloc(m, e, c)
	a = m.M
	if l == 0 {
		goto d
	}
	f = l
	g = c
	goto a
e:
	Fn256(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, d, i, e, f, j, k, l, n, g, o int32
	var p, q, r, s int64
	h = m.G0
	b = h - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = Fn442(m)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	e = m.Env.PyObject_Str(m, i)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		f = 0
	} else {
		Fn239(m, b+48)
		a = m.M
		p = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = p
		q = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
		f = 1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = Fn425(m, j, b, k, l)
	a = m.M
	if d == 2 {
	} else {
		m.Env.PyGILState_Release(m, d)
		a = m.M
	}
	g = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = o + -1
	m.G0 = b + 80
	return n
}
func Fn430(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, n, o, g, c, d, p, q, r, h, e, i, s, j int32
	var t, k, u, v int32
	l = m.G0
	b = l - 48
	m.G0 = b
	f = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))))
	if n != 3 {
		goto a
	}
	h = f + 512684
b:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = m.Env.PyUnicode_FromStringAndSize(m, j, t)
	a = m.M
	if k == 0 {
		goto d
	}
	if s == 0 {
		goto e
	}
	m.Env.Free(m, j)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 48
	return
d:
	v = m.G1
	Fn167(m, v+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = m.G1
	Fn225(m, b+16, u+41872, 26)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G0
	g = 16
	c = o - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 513056
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 68004
	p = m.G2
	Fn196(m, b+8, d+512644, p+19, d+41872, 26, c+4)
	a = m.M
	m.G0 = c + g
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = r
	goto b
}
func Fn440(m *base.Module, l0 int32) {
	a := m.M
	var j, c, e, f, k, b, d, g, l, n, o, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		m.Env.X_Py_Dealloc(m, c)
		a = m.M
		return
	}
a:
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto d
	}
	m.T0[g].(func(*base.Module, int32))(m, d)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto a
	}
	m.Env.Free(m, d)
	a = m.M
	return
c:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if !(0 < o) {
		Fn224(m, b)
		a = m.M
		return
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
	goto a
}
func Fn498(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, d, e, k, c, l, f, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch h {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	i = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if 0 < j {
		goto c
	}
	Fn224(m, b)
	a = m.M
	return
a:
	return
b:
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
	if 0 < l {
		goto d
	}
	Fn224(m, c)
	a = m.M
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	return
}
func Fn499(m *base.Module, l0 int32) {
	a := m.M
	var k, d, e, f, c, g, h, l, b, n, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 2 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(d) {
		goto c
	}
	if d != 0 {
		Fn510(m, l0+4)
		a = m.M
		return
	}
a:
	return
b:
	l = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if 0 < n {
		goto d
	}
	Fn224(m, b)
	a = m.M
	return
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto e
	}
	c = e
	g = f
f:
	Fn510(m, c)
	a = m.M
	h = g + -1
	if h != 0 {
		c = c + 24
		g = h
		goto f
	}
e:
	m.Env.Free(m, e)
	a = m.M
	return
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn522(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, k, d, l, b, e, n, f, o, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if k != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l3)+180))
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = *(*int32)(unsafe.Add(a, uint32(l)+4))
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		n = Fn318(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn319(m, d, l2)
			a = m.M
			g = o & 255
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		Fn320(m, l0, g, l2, l3)
		a = m.M
	} else {
		Fn452(m, l0, l1, l2, l3)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn541(m *base.Module, l0 int32) {
	a := m.M
	var g, l, c, h, d, n, o, p, q, r, e, i, s, j, b, t int32
	var f, k int32
	var u, v, w, x, y, z, A, B int64
	g = 0
	l = m.G0
	c = l - 48
	m.G0 = c
	h = m.Env.PySet_New(m, g)
	a = m.M
	if h == g {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	k = g
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 48
	return
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto c
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if p == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if o == r {
		goto e
	}
	e = c + 8
	i = 0
	s = m.G0
	j = 48
	b = s - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	m.G0 = b + j
f:
	f = c + 8
	y = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	k = 1
	goto b
e:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn542(m *base.Module, l0 int32) {
	a := m.M
	var g, l, c, h, d, n, o, p, q, r, e, i, s, j, b, t int32
	var f, k int32
	var u, v, w, x, y, z, A, B int64
	g = 0
	l = m.G0
	c = l - 48
	m.G0 = c
	h = m.Env.PyFrozenSet_New(m, g)
	a = m.M
	if h != 0 {
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto b
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[9])))
	if p == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[10])))
	if o == r {
		goto d
	}
	e = c + 8
	i = 0
	s = m.G0
	j = 48
	b = s - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	u = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = x
	m.G0 = b + j
e:
	f = c + 8
	y = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	k = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 48
	return
d:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	k = g
	goto f
b:
	Fn189(m, c+8)
	a = m.M
	goto e
}
func Fn546(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, k, d, l, b, e, n, f, o, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+198)))
	if k != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l3)+180))
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = *(*int32)(unsafe.Add(a, uint32(l)+4))
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		n = Fn318(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn319(m, d, l2)
			a = m.M
			g = o & 255
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		Fn773(m, l0, g, l2, l3)
		a = m.M
	} else {
		Fn772(m, l0, l1, l2, l3)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, g, h, d, e, i int32
	var j, k, l int64
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	c = m.Env.PyUnicode_AsUTF8AndSize(m, l1, b+44)
	a = m.M
	if c != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	} else {
		Fn239(m, b+8)
		a = m.M
		g = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
		j = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = l
		h = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = h
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
	}
	m.G0 = b + 48
	return
}
func Fn575(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, c, d, l, n, e, o, f, p, g int32
	var q int64
	h = m.G0
	b = h - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	i = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(i+46)<<32 | base.I64_extend_i32_u(b+12)
	j = m.G1
	Fn214(m, b+52, j+30066, b+16)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
		e = c
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
		l = *(*int32)(unsafe.Add(a, uint32(b)+12))
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		e = n
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	Fn775(m, b+32, o)
	a = m.M
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	q = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = q
	p = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = p
	g = b + 16
	Fn548(m, l0, g)
	a = m.M
	Fn422(m, g)
	a = m.M
	m.G0 = b + 64
	return
}
func Fn589(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, d, i, c, j, e, k int32
	var f, l int64
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	h = m.G2
	f = base.I64_extend_i32_u(h+32) << 32
	d = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+d)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	i = m.G1
	Fn214(m, b+36, i+1768, b+16)
	a = m.M
	c = m.Env.Malloc(m, d)
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(e)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k + 526300
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
		m.G0 = b + 48
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn594(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, d, k, f, e, g, l, h, q, r, b, i, n, s, o, j int32
	var t, u, v, w, x, c int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if p == 0 {
		goto a
	}
	if l1 != 0 {
		goto e
	}
	f = 0
b:
	if l3 != 0 {
		goto f
	}
	g = 1
c:
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741824 <= l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l + 1
g:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != q {
		goto d
	}
	r = m.G0
	b = r - 16
	m.G0 = b
	i = 4
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n << 1
	if uint32(i) < uint32(o) {
		goto h
	}
	j = i
i:
	Fn259(m, b+i, n, s, j, 4, 36)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != 1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, u, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
e:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= k {
		f = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 1
	f = d
	goto b
f:
	e = m.Env.Malloc(m, l3)
	a = m.M
	if e == 0 {
		goto k
	}
	if l3 == 0 {
		g = e
		goto c
	}
	base.MemoryCopy(m, e, l2, l3)
	g = e
	goto c
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = x + h*36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 2
	goto a
h:
	j = o
	goto i
j:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	m.G0 = b + 16
	goto d
}
func Fn596(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, d, e, l, n, c, o, p, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h < 1 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.Env.Free(m, i)
	a = m.M
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto a
	}
	j = m.G1
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if 0 < k {
		goto d
	}
	Fn224(m, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l < 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.Env.Free(m, n)
	a = m.M
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if 0 < p {
		goto f
	}
	Fn224(m, c)
	a = m.M
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
b:
	return
f:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn602(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, c, f, o, g, p, h, q, i, r, s, d, t, j int32
	var e, k, u int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if c <= -1 {
		s = m.G0
		d = s - 16
		m.G0 = d
		if c != -1 {
			k = m.G1
			Fn217(m, k+205496, 125, k+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			t = m.G2
			j = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(t+j)<<32 | base.I64_extend_i32_u(e+525876)
			Fn217(m, e+3861, d+j, e+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = c + 1
		o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
		if o == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn419(m, b+4, l0+36)
		a = m.M
		g = *(*int32)(unsafe.Add(a, uint32(b)+8))
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		h = m.Env.PyUnicode_FromStringAndSize(m, g, p)
		a = m.M
		if h == 0 {
			u = m.G1
			Fn167(m, u+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if q == 0 {
			} else {
				m.Env.Free(m, g)
				a = m.M
			}
			i = m.G1
			r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = r + -1
			m.G0 = b + 16
			return h
		}
	}
}
func Fn612(m *base.Module, l0 int32) {
	a := m.M
	var j, c, e, f, k, b, d, g, l, n, o, h, i int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f == 0 {
		m.Env.X_Py_Dealloc(m, c)
		a = m.M
		return
	}
a:
	return
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto d
	}
	m.T0[g].(func(*base.Module, int32))(m, d)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if l == 0 {
		goto a
	}
	m.Env.Free(m, d)
	a = m.M
	return
c:
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if !(0 < o) {
		Fn224(m, b)
		a = m.M
		return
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
	goto a
}
func Fn628(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, h, i, c, d, j, e int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	h = m.G15
	if l4 == h {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	} else {
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+216)))
		if i&255 != 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
			d = m.G1
			*(*int32)(unsafe.Add(a, uint32(b))) = d + 54873
			j = m.G2
			e = 8
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(j+e)<<32 | base.I64_extend_i32_u(b)
			Fn214(m, l0, d+3861, b+e)
			a = m.M
		} else {
			if g != 0 {
				c = l1 + 212
			} else {
				c = 0
			}
			Fn594(m, l1+144, c, l2, l3, l4)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		}
	}
	m.G0 = b + 16
	return
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c, k, d, l, b, e, n, f, o, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if k != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l4)+180))
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = *(*int32)(unsafe.Add(a, uint32(l)+4))
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		n = Fn318(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn319(m, d, l2)
			a = m.M
			g = o & 255
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		Fn635(m, l0, g, l2, l3, l4)
		a = m.M
	} else {
		Fn618(m, l0, l1, l2, l3, l4)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn632(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, d, o, p, E, b, e, q, r, F, s, t, f, g, G, H int32
	var I, J, K, h, L, u, v, N, O, P, i, w, x, Q, c, j int32
	var y, z, R, A, B, k, l, S, T, U, V, W, n, X, C int32
	if l2 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 4 < uint32(D-d) {
		h = d
		goto a
	}
	o = 5
	p = 1
	E = m.G0
	b = E - 16
	m.G0 = b
	e = o + d
	if uint32(o) <= uint32(e) {
		goto e
	}
	q = 0
	Fn257(m, q, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	return
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(P-i) {
		n = i
		goto c
	}
	w = 4
	x = 1
	Q = m.G0
	c = Q - 16
	m.G0 = c
	j = w + i
	if uint32(w) <= uint32(j) {
		goto f
	}
	y = 0
	Fn257(m, y, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = L + h
	v = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(O)
	C = h + 5
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = K
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = 8
	t = r << 1
	if uint32(e) < uint32(t) {
		goto h
	}
	f = e
i:
	if uint32(f) < uint32(s) {
		goto j
	}
	g = f
k:
	Fn259(m, b+4, r, F, g, p, p)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G != 1 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, H, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f = t
	goto i
j:
	g = s
	goto k
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	m.G0 = b + 16
	goto g
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(X+n))) = 1702195828
	C = n + 4
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = W
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = 8
	B = z << 1
	if uint32(j) < uint32(B) {
		goto n
	}
	k = j
o:
	if uint32(k) < uint32(A) {
		goto p
	}
	l = k
q:
	Fn259(m, c+4, z, R, l, x, x)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 1 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = B
	goto o
p:
	l = A
	goto q
r:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = V
	m.G0 = c + 16
	goto m
}
func Fn636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e, f, g, h, i int32
	var j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c = m.Env.PyUnicode_AsUTF8AndSize(m, l2, b+48)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+48))
		Fn647(m, b+8, l1, c, g)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if h == -1 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)+16))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
			n = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0))) = n
		}
	} else {
		Fn239(m, b+16)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)+16))
		f = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
		j = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		Fn626(m, l0, b+48)
		a = m.M
	}
	m.G0 = b + 80
	return
}
func Fn644(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyMapping_Items(m, l1)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto c
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto e
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
f:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
	goto b
e:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn665(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, f, d, t, c, g, k, l, u, n, o, h, i int32
	var v, w, x, y, z, j, A, B, C, D, E, F, G, H, p, I int32
	var J, e, K, L int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r == 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != f {
		j = f
		goto b
	}
	d = 1
	t = m.G0
	c = t - 16
	m.G0 = c
	g = d + f
	if uint32(d) <= uint32(g) {
		goto d
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = m.G1
	J = m.G0
	e = J - 16
	m.G0 = e
	K = m.G2
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(K+69)<<32 | base.I64_extend_i32_u(e+15)
	L = m.G1
	Fn217(m, L+3861, e, I+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = m.G1
	Fn217(m, p+211340, 81, p+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -1
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn618(m, l0, E, F, b, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H + 1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = 44
	*(*uint8)(unsafe.Add(a, uint32(A+j))) = uint8(B)
	goto a
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = z
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 8
	o = l << 1
	if uint32(g) < uint32(o) {
		goto g
	}
	h = g
h:
	if uint32(h) < uint32(n) {
		goto i
	}
	i = h
j:
	Fn259(m, c+4, l, u, i, d, d)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 1 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, w, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = o
	goto h
i:
	i = n
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	m.G0 = c + 16
	goto f
}
func Fn669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c, k, d, l, b, e, n, f, o, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if k != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l4)+180))
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = *(*int32)(unsafe.Add(a, uint32(l)+4))
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		n = Fn318(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn319(m, d, l2)
			a = m.M
			g = o & 255
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		Fn671(m, l0, g, l2, l3, l4)
		a = m.M
	} else {
		Fn620(m, l0, l1, l2, l3, l4)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e, f, g, h, i int32
	var j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c = m.Env.PyUnicode_AsUTF8AndSize(m, l2, b+48)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+48))
		Fn676(m, b+8, l1, c, g)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if h == -1 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)+16))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
			n = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0))) = n
		}
	} else {
		Fn239(m, b+16)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)+16))
		f = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
		j = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		Fn626(m, l0, b+48)
		a = m.M
	}
	m.G0 = b + 80
	return
}
func Fn677(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, f, d, s, c, g, k, l, t, n, o, h, i, u int32
	var v, w, x, y, j, z, A, B, C, D, E, F, p, G, H, e int32
	var I, J int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q == 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != f {
		j = f
		goto a
	}
	d = 1
	s = m.G0
	c = s - 16
	m.G0 = c
	g = d + f
	if uint32(d) <= uint32(g) {
		goto c
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = m.G1
	H = m.G0
	e = H - 16
	m.G0 = e
	I = m.G2
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(I+69)<<32 | base.I64_extend_i32_u(e+15)
	J = m.G1
	Fn217(m, J+3861, e, G+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = m.G1
	Fn217(m, p+211340, 81, p+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 58
	*(*uint8)(unsafe.Add(a, uint32(z+j))) = uint8(A)
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if B != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -1
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	E = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn620(m, l0, C, D, b, E)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = F + 1
	return
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = y
	goto a
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 8
	o = l << 1
	if uint32(g) < uint32(o) {
		goto f
	}
	h = g
g:
	if uint32(h) < uint32(n) {
		goto h
	}
	i = h
i:
	Fn259(m, c+4, l, t, i, d, d)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, v, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = o
	goto g
h:
	i = n
	goto i
j:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	m.G0 = c + 16
	goto e
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, b, r, s, f, d, t, c, g, k, l, u, n, o, h, i int32
	var v, w, x, y, z, j, A, B, C, D, E, F, G, H, p, I int32
	var J, e, K, L int32
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if r == 1 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != f {
		j = f
		goto b
	}
	d = 1
	t = m.G0
	c = t - 16
	m.G0 = c
	g = d + f
	if uint32(d) <= uint32(g) {
		goto d
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = m.G1
	J = m.G0
	e = J - 16
	m.G0 = e
	K = m.G2
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(K+69)<<32 | base.I64_extend_i32_u(e+15)
	L = m.G1
	Fn217(m, L+3861, e, I+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = m.G1
	Fn217(m, p+211340, 81, p+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	C = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(C)
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -1
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn620(m, l0, E, F, b, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H + 1
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	A = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = 44
	*(*uint8)(unsafe.Add(a, uint32(A+j))) = uint8(B)
	goto a
f:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = z
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 8
	o = l << 1
	if uint32(g) < uint32(o) {
		goto g
	}
	h = g
h:
	if uint32(h) < uint32(n) {
		goto i
	}
	i = h
j:
	Fn259(m, c+4, l, u, i, d, d)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v != 1 {
		goto k
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, w, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = o
	goto h
i:
	i = n
	goto j
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	m.G0 = c + 16
	goto f
}
func Fn693(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c, k, d, l, b, e, n, f, o, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if k != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l4)+180))
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = *(*int32)(unsafe.Add(a, uint32(l)+4))
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		n = Fn318(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn319(m, d, l2)
			a = m.M
			g = o & 255
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		Fn698(m, l0, g, l2, l3, l4)
		a = m.M
	} else {
		Fn621(m, l0, l1, l2, l3, l4)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn696(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var D, d, o, p, E, b, e, q, r, F, s, t, f, g, G, H int32
	var I, J, K, h, L, u, v, N, O, P, i, w, x, Q, c, j int32
	var y, z, R, A, B, k, l, S, T, U, V, W, n, X, C int32
	if l2 != 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 4 < uint32(D-d) {
		h = d
		goto a
	}
	o = 5
	p = 1
	E = m.G0
	b = E - 16
	m.G0 = b
	e = o + d
	if uint32(o) <= uint32(e) {
		goto e
	}
	q = 0
	Fn257(m, q, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	return
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(P-i) {
		n = i
		goto c
	}
	w = 4
	x = 1
	Q = m.G0
	c = Q - 16
	m.G0 = c
	j = w + i
	if uint32(w) <= uint32(j) {
		goto f
	}
	y = 0
	Fn257(m, y, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = L + h
	v = m.G1
	N = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v)+uint32(_consts[14]))))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(O)
	C = h + 5
	goto b
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = K
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = 8
	t = r << 1
	if uint32(e) < uint32(t) {
		goto h
	}
	f = e
i:
	if uint32(f) < uint32(s) {
		goto j
	}
	g = f
k:
	Fn259(m, b+4, r, F, g, p, p)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if G != 1 {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, H, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	f = t
	goto i
j:
	g = s
	goto k
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = J
	m.G0 = b + 16
	goto g
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(X+n))) = 1702195828
	C = n + 4
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = W
	goto c
f:
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = 8
	B = z << 1
	if uint32(j) < uint32(B) {
		goto n
	}
	k = j
o:
	if uint32(k) < uint32(A) {
		goto p
	}
	l = k
q:
	Fn259(m, c+4, z, R, l, x, x)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 1 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = B
	goto o
p:
	l = A
	goto q
r:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = V
	m.G0 = c + 16
	goto m
}
func Fn699(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e, f, g, h, i int32
	var j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c = m.Env.PyUnicode_AsUTF8AndSize(m, l2, b+48)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+48))
		Fn718(m, b+8, l1, c, g)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if h == -1 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)+16))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
			n = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0))) = n
		}
	} else {
		Fn239(m, b+16)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)+16))
		f = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
		j = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		Fn626(m, l0, b+48)
		a = m.M
	}
	m.G0 = b + 80
	return
}
func Fn709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, e, j, k, u, c, f, l, n, v, o, p, g, h int32
	var w, x, y, z, A, i, B, C, D, q, E, F, G, H, I, J int32
	var r, K, L, d, N, O int32
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s == 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(t-e) {
		i = e
		goto a
	}
	j = 2
	k = 1
	u = m.G0
	c = u - 16
	m.G0 = c
	f = j + e
	if uint32(j) <= uint32(f) {
		goto c
	}
	l = 0
	Fn257(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G1
	L = m.G0
	d = L - 16
	m.G0 = d
	N = m.G2
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(N+69)<<32 | base.I64_extend_i32_u(d+15)
	O = m.G1
	Fn217(m, O+3861, d, K+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G1
	Fn217(m, r+211340, 81, r+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 2
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = 8250
	*(*uint16)(unsafe.Add(a, uint32(B+i))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D != 0 {
		goto d
	}
	q = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn621(m, l0, E, F, b, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != q {
		goto e
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(J)
e:
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = A
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 8
	p = n << 1
	if uint32(f) < uint32(p) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(o) {
		goto i
	}
	h = g
j:
	Fn259(m, c+4, n, v, h, k, k)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 1 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = p
	goto h
i:
	h = o
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	m.G0 = c + 16
	goto f
}
func Fn724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var j, c, k, d, l, b, e, n, f, o, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+198)))
	if k != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(l4)+180))
		l = *(*int32)(unsafe.Add(a, uint32(l2)))
		b = *(*int32)(unsafe.Add(a, uint32(l)+4))
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		n = Fn318(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn319(m, d, l2)
			a = m.M
			g = o & 255
		}
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		Fn726(m, l0, g, l2, l3, l4)
		a = m.M
	} else {
		Fn622(m, l0, l1, l2, l3, l4)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, c, e, f, g, h, i int32
	var j, k, l, n int64
	d = m.G0
	b = d - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	c = m.Env.PyUnicode_AsUTF8AndSize(m, l2, b+48)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+48))
		Fn745(m, b+8, l1, c, g)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if h == -1 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)+16))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
			n = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0))) = n
		}
	} else {
		Fn239(m, b+16)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)+16))
		f = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = f
		j = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = j
		k = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+48)) = e
		Fn626(m, l0, b+48)
		a = m.M
	}
	m.G0 = b + 80
	return
}
func Fn737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, t, e, j, k, u, c, f, l, n, v, o, p, g, h int32
	var w, x, y, z, A, i, B, C, D, q, E, F, G, H, I, J int32
	var r, K, L, d, N, O int32
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s == 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(t-e) {
		i = e
		goto a
	}
	j = 2
	k = 1
	u = m.G0
	c = u - 16
	m.G0 = c
	f = j + e
	if uint32(j) <= uint32(f) {
		goto c
	}
	l = 0
	Fn257(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G1
	L = m.G0
	d = L - 16
	m.G0 = d
	N = m.G2
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(N+69)<<32 | base.I64_extend_i32_u(d+15)
	O = m.G1
	Fn217(m, O+3861, d, K+494288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = m.G1
	Fn217(m, r+211340, 81, r+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + 2
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = 8250
	*(*uint16)(unsafe.Add(a, uint32(B+i))) = uint16(C)
	D = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if D != 0 {
		goto d
	}
	q = -1
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = q
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	F = *(*int32)(unsafe.Add(a, uint32(l2)))
	G = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn622(m, l0, E, F, b, G)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = H + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I != q {
		goto e
	}
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(J)
e:
	return
f:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = A
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = 8
	p = n << 1
	if uint32(f) < uint32(p) {
		goto g
	}
	g = f
h:
	if uint32(g) < uint32(o) {
		goto i
	}
	h = g
j:
	Fn259(m, c+4, n, v, h, k, k)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 1 {
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = p
	goto h
i:
	h = o
	goto j
k:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	m.G0 = c + 16
	goto f
}
func Fn751(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, d, j, k, e, f, g int32
	var l int64
	h = m.G0
	b = h - 16
	m.G0 = b
	if l2&1 == 0 {
		goto a
	}
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l2) >> 1)
	i = m.G1
	e = i + 493712
	f = c
c:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	m.G0 = b + 16
	return
d:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn214(m, b+4, l1, l2)
	a = m.M
	d = m.Env.Malloc(m, int32(12))
	a = m.M
	if d == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	l = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	k = m.G1
	e = k + 493424
	f = d
	goto c
}
func Fn752(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, d, l, e int32
	var n, o, p, q, r int64
	f = m.G0
	b = f - 32
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if g == 3 {
		goto b
	}
	h = Fn615(m, l0)
	a = m.M
	c = h
c:
	n = *(*int64)(unsafe.Add(a, uint32(l1)))
	if n != 1 {
		d = 0
		goto d
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	k = Fn1888(m, b)
	a = m.M
	d = k
d:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.PyException_SetCause(m, l, d)
	a = m.M
	m.G0 = b + 32
	return
a:
	e = m.G1
	Fn217(m, e+211340, 81, e+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if i != 1 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j != 0 {
		goto a
	}
	c = l0 + 24
	goto c
}
func Fn810(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, d, j, k, e, f, g int32
	var l int64
	h = m.G0
	b = h - 16
	m.G0 = b
	if l2&1 == 0 {
		goto a
	}
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l2) >> 1)
	i = m.G1
	e = i + 493680
	f = c
c:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	m.G0 = b + 16
	return
d:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn214(m, b+4, l1, l2)
	a = m.M
	d = m.Env.Malloc(m, int32(12))
	a = m.M
	if d == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	l = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	k = m.G1
	e = k + 493696
	f = d
	goto c
}
func Fn820(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyDict_Copy(m, l1)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto c
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto e
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
f:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
	goto b
e:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn844(m *base.Module, l0 int32) {
	a := m.M
	var d, e, j, c, k, f, g, b, l, n, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
	if e != 1 {
		goto c
	}
	Fn489(m, l0+56)
	a = m.M
c:
	j = m.G1
	Fn848(m, l0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
	if 0 < k {
		goto d
	}
	Fn224(m, c)
	a = m.M
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if b == 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if 0 < n {
		goto e
	}
	Fn224(m, b)
	a = m.M
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
a:
	return
e:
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
	goto a
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var q, c, r, i, j, a int64
	var d, e, f, k, g, l, n, h, o, s, p int32
	q = *(*int64)(unsafe.Add(b, uint32(l0)))
	d = l0
	e = l1
	f = l0 + 8
	c = (q ^ -1) & -9187201950435737472
b:
	if e != 0 {
		goto c
	}
	return 0
a:
	return p
c:
	if c != 0 {
		h = d
		o = f
		a = c
		goto d
	}
	k = d
	g = f
e:
	l = g + 8
	n = k + -128
	r = *(*int64)(unsafe.Add(b, uint32(g)))
	i = -9187201950435737472
	j = r & i
	if j == i {
		k = n
		g = l
		goto e
	}
	h = n
	o = l
	a = j ^ -9187201950435737472
d:
	s = *(*int32)(unsafe.Add(b, uint32(h-base.I32_wrap_i64(base.I64_ctz(a))<<1&240+-4)))
	p = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, s, l3)
	b = m.M
	if p == 0 {
		d = h
		e = e + -1
		f = o
		c = (a + -1) & a
		goto b
	}
	goto a
	goto a
}
func Fn861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, e, a, c, d, f, h int32
	g = m.G0
	e = 64
	a = g - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 493456
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515756
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 516084
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 72
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 518452
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 92
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 518436
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 80
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 518420
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 76
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 6
	h = Fn947(m, l1, c+67615, 23, c+518468, f, a+12, f)
	b = m.M
	m.G0 = a + e
	return h
}
func Fn881(m *base.Module, l0 int32, l1 int32) int32 {
	h := m.M
	var i, d, b, c, a, e, f, g, j int32
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	c = m.G2
	a = m.G1
	*(*int32)(unsafe.Add(h, uint32(b)+12)) = l0
	e = 12
	f = 10
	g = c + 95
	j = Fn938(m, l1, a+64149, 15, a+51596, 5, l0+e, c+89, a+62883, f, l0+d, c+83, a+64164, 9, l0+20, g, a+57135, f, l0+21, g, a+480022, 4, b+e, c+94)
	h = m.M
	m.G0 = b + d
	return j
}
func Fn965(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, k, b, d, e, l, n, o, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(i+60)<<32 | base.I64_extend_i32_u(l1)
	j = m.G1
	Fn975(m, l0, j+3648, c+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		if d == 0 {
			n = m.G1
			o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
			if 0 < o {
				f = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < f {
				} else {
					g = f + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = g
					if g != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			} else {
				Fn224(m, b)
				a = m.M
			}
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if e == 0 {
			} else {
				m.T0[e].(func(*base.Module, int32))(m, d)
				a = m.M
			}
			l = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if l == 0 {
			} else {
				m.Env.Free(m, d)
				a = m.M
			}
		}
	}
	m.G0 = c + 16
	return
}
func Fn967(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, c, i, j, k, b, d, e, l, n, o, f, g int32
	h = m.G0
	c = h - 16
	m.G0 = c
	i = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(i+60)<<32 | base.I64_extend_i32_u(l1)
	j = m.G1
	Fn975(m, l0, j+3600, c+8)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if k == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
		d = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		if d == 0 {
			n = m.G1
			o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
			if 0 < o {
				f = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < f {
				} else {
					g = f + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = g
					if g != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			} else {
				Fn224(m, b)
				a = m.M
			}
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			if e == 0 {
			} else {
				m.T0[e].(func(*base.Module, int32))(m, d)
				a = m.M
			}
			l = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if l == 0 {
			} else {
				m.Env.Free(m, d)
				a = m.M
			}
		}
	}
	m.G0 = c + 16
	return
}
func Fn975(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, d, j, k, e, f, g int32
	var l int64
	h = m.G0
	b = h - 16
	m.G0 = b
	if l2&1 == 0 {
		goto a
	}
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l2) >> 1)
	i = m.G1
	e = i + 493600
	f = c
c:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	m.G0 = b + 16
	return
d:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn214(m, b+4, l1, l2)
	a = m.M
	d = m.Env.Malloc(m, int32(12))
	a = m.M
	if d == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	l = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	k = m.G1
	e = k + 493616
	f = d
	goto c
}
func Fn976(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, n, o, g, c, d, p, q, r, h, e, i, s, j int32
	var t, k, u, v int32
	l = m.G0
	b = l - 48
	m.G0 = b
	f = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))))
	if n != 3 {
		goto a
	}
	h = f + 509752
b:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	k = m.Env.PyUnicode_FromStringAndSize(m, j, t)
	a = m.M
	if k == 0 {
		goto d
	}
	if s == 0 {
		goto e
	}
	m.Env.Free(m, j)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 48
	return
d:
	v = m.G1
	Fn167(m, v+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = m.G1
	Fn225(m, b+16, u+41659, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G0
	g = 16
	c = o - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 511720
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 68004
	p = m.G2
	Fn196(m, b+8, d+509712, p+23, d+41659, 11, c+4)
	a = m.M
	m.G0 = c + g
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = r
	goto b
}
func Fn980(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, j, k, c, l, g, h, i, n int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		b = d + 44
		for {
			Fn981(m, b+-44)
			a = m.M
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			if j == -1 {
			} else {
				Fn982(m, b)
				a = m.M
			}
			k = m.G1
			c = *(*int32)(unsafe.Add(a, uint32(b+-4)))
			l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0])))
			if 0 < l {
				g = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = h
					if h != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			} else {
				Fn224(m, c)
				a = m.M
			}
			i = f + -1
			if i != 0 {
				f = i
				b = b + 56
				continue
			}
			break
			break
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
	} else {
		m.Env.Free(m, d)
		a = m.M
	}
	return
}
func Fn982(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, j, k, l, n, c, o, g, h, i, p int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		b = d
		for {
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			switch j {
			case 0:
				k = *(*int32)(unsafe.Add(a, uint32(b+4)))
				if k == 0 {
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(b+8)))
					m.Env.Free(m, l)
					a = m.M
				}
			case 1:
				n = m.G1
				c = *(*int32)(unsafe.Add(a, uint32(b+4)))
				o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
				if 0 < o {
					g = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < g {
					} else {
						h = g + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = h
						if h != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			default:
			}
			i = f + -1
			if i != 0 {
				f = i
				b = b + 16
				continue
			}
			break
			break
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
	} else {
		m.Env.Free(m, d)
		a = m.M
	}
	return
}
func Fn994(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500740
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn219(m, c+500736, b+16, c+493372)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return
}
func Fn1015(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500932
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn219(m, c+500928, b+16, c+493312)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return
}
func Fn1016(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 500724
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn219(m, c+500720, b+16, c+493332)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return
}
func Fn1017(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, i, b, g, c, j, k, l, h, n, o, p, d, q, r, s int32
	var e, t int32
	var u int64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.Env.PyEval_RestoreThread(m, l)
	a = m.M
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0]))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[1]))))
	if n == f {
	} else {
		Fn186(m)
		a = m.M
	}
	o = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(o+33)<<32 | base.I64_extend_i32_u(j)
	p = m.G1
	Fn214(m, b+12, p+31097, b+24)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q < 1 {
		e = d
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(d)+4))
		m.Env.Free(m, r)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(g)))
		e = s
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	m.G0 = b + 32
	return 1
}
func Fn1018(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, i, b, c, j, k, l, g, n, o, p, h, d, q, r, s int32
	var e, t int32
	var u int64
	f = 0
	i = m.G0
	b = i - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.Env.PyEval_RestoreThread(m, l)
	a = m.M
	g = m.G1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[1]))))
	if n == f {
	} else {
		Fn186(m)
		a = m.M
	}
	o = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(o+33)<<32 | base.I64_extend_i32_u(j)
	p = m.G1
	Fn214(m, b+12, p+31097, b+24)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q < 1 {
		e = d
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(d)+4))
		m.Env.Free(m, r)
		a = m.M
		s = *(*int32)(unsafe.Add(a, uint32(h)))
		e = s
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(e))) = u
	m.G0 = b + 32
	return 1
}
func Fn1037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, k, d, l, n, o, p, q, e, g, r, h, b, s, f int32
	var t, u, v, w, x, y, z, A, i int64
	j = m.G0
	c = j - 48
	m.G0 = c
	k = m.Env.PyDict_Update(m, l1, l2)
	a = m.M
	if -1 < k {
		i = 0
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto d
	}
	e = c + 8
	g = 0
	r = m.G0
	h = 48
	b = r - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + h
e:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	i = 1
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 48
	return
d:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn189(m, c+8)
	a = m.M
	goto e
}
func Fn1045(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 604684
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn219(m, c+604680, b+16, c+493272)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return
}
func Fn1046(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, k, l, f, n, g, h, o, b, p, q, i, j, r int32
	var s int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.Env.PyEval_RestoreThread(m, l)
	a = m.M
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
	if n == d {
	} else {
		Fn186(m)
		a = m.M
	}
	g = 0
	h = m.Env.PyTuple_New(m, g)
	a = m.M
	if h == g {
		s = m.G1
		Fn167(m, s+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		b = *(*int32)(unsafe.Add(a, uint32(o)))
		if b == 0 {
		} else {
			p = m.G1
			q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
			if 0 < q {
				i = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < i {
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = j
					if j != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			} else {
				Fn224(m, b)
				a = m.M
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(r))) = h
		return 1
	}
}
func Fn1047(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, k, l, e, n, f, g, h, o, b, p, q, i, j, r int32
	var s int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	k = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.Env.PyEval_RestoreThread(m, l)
	a = m.M
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = k
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))))
	if n == d {
	} else {
		Fn186(m)
		a = m.M
	}
	f = 0
	g = m.Env.PyTuple_New(m, f)
	a = m.M
	if g == f {
		s = m.G1
		Fn167(m, s+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		o = *(*int32)(unsafe.Add(a, uint32(h)))
		b = *(*int32)(unsafe.Add(a, uint32(o)))
		if b == 0 {
		} else {
			p = m.G1
			q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
			if 0 < q {
				i = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < i {
				} else {
					j = i + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = j
					if j != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
					}
				}
			} else {
				Fn224(m, b)
				a = m.M
			}
		}
		r = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(r))) = g
		return 1
	}
}
func Fn1048(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, o, p, g, c, d, q, r, s, h, e, i int32
	var j, t, u int32
	k = m.G0
	b = k - 48
	m.G0 = b
	f = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[15]))))
	if o != 3 {
		goto a
	}
	h = f + 509752
b:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
c:
	j = m.Env.PyUnicode_FromStringAndSize(m, n, l)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 48
		return
	}
	u = m.G1
	Fn167(m, u+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = m.G1
	Fn225(m, b+16, t+41659, 11)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G0
	g = 16
	c = p - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 511720
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 68004
	q = m.G2
	Fn196(m, b+8, d+509712, q+23, d+41659, 11, c+4)
	a = m.M
	m.G0 = c + g
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = s
	goto b
}
func Fn1057(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, i, d, j, k, e, f, g int32
	var l int64
	h = m.G0
	b = h - 16
	m.G0 = b
	if l2&1 == 0 {
		goto a
	}
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l2) >> 1)
	i = m.G1
	e = i + 493632
	f = c
c:
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	m.G0 = b + 16
	return
d:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn214(m, b+4, l1, l2)
	a = m.M
	d = m.Env.Malloc(m, int32(12))
	a = m.M
	if d == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	l = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = l
	k = m.G1
	e = k + 493648
	f = d
	goto c
}
func Fn1078(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h, c, i, e int32
	var j, k, l, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn1052(m, b+8, l1, 3)
	a = m.M
	d = 1
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if g != d {
		goto a
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = k
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 48
	return
c:
	Fn2748(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = m.Env.Malloc(m, int32(112))
	a = m.M
	if c == 0 {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(h)
	i = 34
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	e = 0
	goto b
}
func Fn1188(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, d, e, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, v, c int32
	f = m.G0
	b = f - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d < 0 {
		e = d ^ -2147483648
	} else {
		e = 2
	}
	switch e {
	default:
		g = m.G1
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		j = *(*int32)(unsafe.Add(a, uint32(i)+12))
		k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, h, g+43211, 6)
		a = m.M
		c = k
	case 1:
		l = m.G1
		n = *(*int32)(unsafe.Add(a, uint32(l1)))
		o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		p = *(*int32)(unsafe.Add(a, uint32(o)+12))
		q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, l+49911, 4)
		a = m.M
		c = q
	case 2:
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		r = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(r+46)<<32 | base.I64_extend_i32_u(b+4)
		s = m.G1
		t = *(*int32)(unsafe.Add(a, uint32(l1)))
		u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		v = Fn306(m, t, u, s+3861, b+8)
		a = m.M
		c = v
	}
	m.G0 = b + 16
	return c
}
func Fn1213(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, f, n, o, g, c, d, p, q, r, h, e, i, j, k int32
	var s, t int32
	l = m.G0
	b = l - 48
	m.G0 = b
	f = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))))
	if n != 3 {
		goto a
	}
	h = f + 509500
b:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
c:
	j = 0
	k = m.Env.PyTuple_New(m, j)
	a = m.M
	if k != j {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 48
		return
	}
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = m.G1
	Fn225(m, b+16, s+41940, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	o = m.G0
	g = 16
	c = o - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 511536
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 68004
	p = m.G2
	Fn196(m, b+8, d+509460, p+18, d+41940, 12, c+4)
	a = m.M
	m.G0 = c + g
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = r
	goto b
}
func Fn1219(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, f, l, n, o, p, g, c, d, q, r, s, h, e, i int32
	var j, t, u int32
	k = m.G0
	b = k - 48
	m.G0 = b
	f = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[12]))))
	if o != 3 {
		goto a
	}
	h = f + 512684
b:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
c:
	j = m.Env.PyUnicode_FromStringAndSize(m, n, l)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 48
		return
	}
	u = m.G1
	Fn167(m, u+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = m.G1
	Fn225(m, b+16, t+41872, 26)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G0
	g = 16
	c = p - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 513056
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 68004
	q = m.G2
	Fn196(m, b+8, d+512644, q+19, d+41872, 26, c+4)
	a = m.M
	m.G0 = c + g
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = s
	goto b
}
func Fn1267(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, b, d, e int32
	var l, f, g, h, i, j int64
	k = m.G0
	c = k - 48
	m.G0 = c
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = d + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		e = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		l = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
		f = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
		g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
		h = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
		i = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
		j = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = g
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = c + 48
		return
	}
}
func Fn1268(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, g, k, l, n, c, o, h, i, j, p int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if e == 0 {
	} else {
		f = e
		b = d
		for {
			Fn981(m, b+16)
			a = m.M
			g = b + 56
			k = *(*int32)(unsafe.Add(a, uint32(g)))
			if k == -1 {
			} else {
				Fn982(m, g)
				a = m.M
			}
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			if l != -1 {
				Fn1269(m, b)
				a = m.M
			} else {
				n = m.G1
				c = *(*int32)(unsafe.Add(a, uint32(b+4)))
				o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
				if 0 < o {
					h = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < h {
					} else {
						i = h + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = i
						if i != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			}
			j = f + -1
			if j != 0 {
				f = j
				b = b + 72
				continue
			}
			break
			break
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
	} else {
		m.Env.Free(m, d)
		a = m.M
	}
	return
}
func Fn1275(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, c, g, e, k, f, l, h, n, o, i, p, q, r, d int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+16))
	k = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, 39)
	a = m.M
	if k != 0 {
		d = 1
		goto a
	}
	f = 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2787(m, b, l, f, 0)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if uint32(h) < 129 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	o = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, n)
	a = m.M
	if o == 0 {
		goto b
	}
	d = f
a:
	m.G0 = b + 16
	return d
b:
	r = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, 39)
	a = m.M
	d = r
	goto a
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, c, b+i, h-i)
	a = m.M
	if q != 0 {
		d = f
		goto a
	}
	goto b
	goto b
}
func Fn1285(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var e, b, f, d, g, h, i, j, k, l, n, c, o, p, q int32
	e = m.G0
	b = e - 16
	m.G0 = b
	switch l2 + -4 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	n = m.G2
	c = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(n+c)<<32 | base.I64_extend_i32_u(b)
	o = m.G1
	Fn810(m, l0+c, o+3084, b+c)
	a = m.M
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
a:
	m.G0 = b + 16
	return
e:
	q = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(q)
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if k^1769108595|(l^26478) == 0 {
		goto e
	}
	goto b
c:
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 1852797802 {
		goto b
	}
	j = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(j)
	goto a
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = l1 + 4
	g = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if f^1752463728|(g^28271) != 0 {
		goto f
	}
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(h)
	goto a
}
func Fn1287(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, c, f, p, g, q, h, r, i, s, j, t, u, d int32
	var v, k, e, l, w int32
	n = m.G0
	b = n - 16
	m.G0 = b
	o = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if c <= -1 {
		u = m.G0
		d = u - 16
		m.G0 = d
		if c != -1 {
			l = m.G1
			Fn217(m, l+205496, 125, l+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			v = m.G2
			k = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(v+k)<<32 | base.I64_extend_i32_u(e+525876)
			Fn217(m, e+3861, d+k, e+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = c + 1
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
		if p == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		g = 0
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
		Fn988(m, b+4, l0+36, g, q)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = m.Env.PyUnicode_FromStringAndSize(m, h, r)
		a = m.M
		if i == g {
			w = m.G1
			Fn167(m, w+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if s == 0 {
			} else {
				m.Env.Free(m, h)
				a = m.M
			}
			j = m.G1
			t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = t + -1
			m.G0 = b + 16
			return i
		}
	}
}
func Fn1288(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, c, f, p, g, q, h, r, i, s, j, t, u, d int32
	var v, k, e, l, w int32
	n = m.G0
	b = n - 16
	m.G0 = b
	o = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
	if c <= -1 {
		u = m.G0
		d = u - 16
		m.G0 = d
		if c != -1 {
			l = m.G1
			Fn217(m, l+205496, 125, l+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			v = m.G2
			k = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(v+k)<<32 | base.I64_extend_i32_u(e+525876)
			Fn217(m, e+3861, d+k, e+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = c + 1
		p = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
		if p == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		g = 0
		q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+52)))
		Fn988(m, b+4, l0+36, g, q)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		r = *(*int32)(unsafe.Add(a, uint32(b)+12))
		i = m.Env.PyUnicode_FromStringAndSize(m, h, r)
		a = m.M
		if i == g {
			w = m.G1
			Fn167(m, w+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if s == 0 {
			} else {
				m.Env.Free(m, h)
				a = m.M
			}
			j = m.G1
			t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = t + -1
			m.G0 = b + 16
			return i
		}
	}
}
func Fn1306(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, r, s, b, t, d, i, j, u, c, e, k, l, v, n, o int32
	var f, g, w, x, y, z, A, h, B, C, D, E, p int32
	q = m.G1
	Fn708(m, l0, l1, q+42339, 3)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != -1 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if s == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(t-d) {
		h = d
		goto b
	}
	i = 2
	j = 1
	u = m.G0
	c = u - 16
	m.G0 = c
	e = i + d
	if uint32(i) <= uint32(e) {
		goto d
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = m.G1
	Fn217(m, p+211340, 81, p+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + 2
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	C = 8250
	*(*uint16)(unsafe.Add(a, uint32(B+h))) = uint16(C)
	Fn718(m, l0, b, l2, l3)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D != -1 {
		goto a
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(E)
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = A
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 8
	o = l << 1
	if uint32(e) < uint32(o) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(n) {
		goto h
	}
	g = f
i:
	Fn259(m, c+4, l, v, g, j, j)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 1 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = o
	goto g
h:
	g = n
	goto i
j:
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	m.G0 = c + 16
	goto e
}
func Fn1310(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, j, k, l, n, o, p, q, r, d int32
	var e int64
	f = m.G0
	b = f - 32
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if g != 1 {
		n = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(n+32)<<32 | base.I64_extend_i32_u(l0)
		o = m.G1
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		r = Fn306(m, p, q, o+643, b+16)
		a = m.M
		d = r
	} else {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
		c = m.G2
		e = 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(c+32)<<(uint(e)%64) | base.I64_extend_i32_u(l0)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(c+64)<<(uint(e)%64) | base.I64_extend_i32_u(b+15)
		i = m.G1
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		l = Fn306(m, j, k, i+594, b+16)
		a = m.M
		d = l
	}
	m.G0 = b + 32
	return d
}
func Fn1329(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, c, f, g, h, d, i int32
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = 1
	c = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 604624
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 31
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a
	Fn219(m, c+604672, a+16, c+493152)
	b = m.M
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		h = *(*int32)(unsafe.Add(b, uint32(a)+8))
		m.Env.PyEval_RestoreThread(m, h)
		b = m.M
		d = m.G1
		*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[0]))) = g
		i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[1]))))
		if i == 0 {
		} else {
			Fn186(m)
			b = m.M
		}
	}
	m.G0 = a + 32
	return
}
func Fn1339(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, c, f, o, p, g, q, h, r, i, s, t, d, u int32
	var j, e, k, v int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if c <= -1 {
		t = m.G0
		d = t - 16
		m.G0 = d
		if c != -1 {
			k = m.G1
			Fn217(m, k+205496, 125, k+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			u = m.G2
			j = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(u+j)<<32 | base.I64_extend_i32_u(e+525876)
			Fn217(m, e+3861, d+j, e+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = c + 1
		o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
		if o == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn1340(m, b+4, p)
		a = m.M
		g = *(*int32)(unsafe.Add(a, uint32(b)+8))
		q = *(*int32)(unsafe.Add(a, uint32(b)+12))
		h = m.Env.PyUnicode_FromStringAndSize(m, g, q)
		a = m.M
		if h == 0 {
			v = m.G1
			Fn167(m, v+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if r == 0 {
			} else {
				m.Env.Free(m, g)
				a = m.M
			}
			i = m.G1
			s = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = s + -1
			m.G0 = b + 16
			return h
		}
	}
}
func Fn1418(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, k, l, f, g, b, h, n, i, o, p, j int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if c == 255 {
	} else {
		if c == 2 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
			e = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
			if e != 1 {
			} else {
				k = *(*int32)(unsafe.Add(a, uint32(l0)+56))
				l = *(*int32)(unsafe.Add(a, uint32(l0+60)))
				Fn3133(m, k, l)
				a = m.M
			}
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if g == 0 {
	} else {
		b = f
		h = g
		for {
			n = *(*int32)(unsafe.Add(a, uint32(b)))
			m.Env.Free(m, n)
			a = m.M
			i = h + -1
			if i != 0 {
				b = b + 4
				h = i
				continue
			}
			break
			break
		}
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if o == 0 {
	} else {
		m.Env.Free(m, f)
		a = m.M
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	m.Env.Free(m, p)
	a = m.M
	if l0 == -1 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j + -1
		if j != 1 {
		} else {
			m.Env.Free(m, l0)
			a = m.M
		}
	}
	return
}
func Fn1441(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, e, a, c, d, f, g, h, j int32
	i = m.G0
	e = 64
	a = i - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 493440
	f = c + 515908
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 30
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 29
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 516756
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515364
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 24
	g = 12
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + g
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	h = 6
	j = Fn947(m, l1, c+64997, 19, c+516772, h, a+g, h)
	b = m.M
	m.G0 = a + e
	return j
}
func Fn1445(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, f, a, d, i, c, e, g, j int32
	h = m.G0
	f = 64
	a = h - f
	m.G0 = a
	d = m.G1
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d + 516836
	e = d + 516820
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 80
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	j = Fn947(m, l1, d+65025, 23, d+515692, g, a+12, g)
	b = m.M
	m.G0 = a + f
	return j
}
func Fn1448(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, f, a, d, c, e, g, h, j int32
	i = m.G0
	f = 64
	a = i - f
	m.G0 = a
	d = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d + 517292
	e = d + 517276
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	g = d + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 81
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 80
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	h = 7
	j = Fn947(m, l1, d+65320, 25, d+517308, h, a+4, h)
	b = m.M
	m.G0 = a + f
	return j
}
func Fn1450(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, f, a, d, c, e, g, h, j int32
	i = m.G0
	f = 64
	a = i - f
	m.G0 = a
	d = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d + 515676
	e = d + 515548
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	g = 12
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + g
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 4
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	h = 6
	j = Fn947(m, l1, d+62765, 17, d+515692, h, a+g, h)
	b = m.M
	m.G0 = a + f
	return j
}
func Fn1451(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 515436
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515484
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 20
	f = c + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 515420
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 36
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 37
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	i = Fn947(m, l1, c+64006, 13, c+515500, g, a+12, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1452(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 515436
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515484
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 20
	f = c + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 515420
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 36
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 37
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	i = Fn947(m, l1, c+62615, 14, c+515500, g, a+12, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1453(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, e, a, c, d, f, g, h, j int32
	i = m.G0
	e = 64
	a = i - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 515436
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 16
	f = c + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 515404
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 32
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 33
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 12
	h = 6
	j = Fn947(m, l1, c+63615, g, c+515500, h, a+g, h)
	b = m.M
	m.G0 = a + e
	return j
}
func Fn1460(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, e, a, c, d, f, g, h, j int32
	i = m.G0
	e = 64
	a = i - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 515436
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 516420
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d
	f = c + 515332
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 20
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515404
	g = 12
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + g
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	h = 6
	j = Fn947(m, l1, c+65612, 23, c+517828, h, a+g, h)
	b = m.M
	m.G0 = a + e
	return j
}
func Fn1461(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, e, a, c, d, f, g, h, j int32
	i = m.G0
	e = 64
	a = i - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 515436
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 516420
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 24
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d
	f = c + 515332
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 20
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515404
	g = 12
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + g
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	h = 6
	j = Fn947(m, l1, c+67166, 22, c+517828, h, a+g, h)
	b = m.M
	m.G0 = a + e
	return j
}
func Fn1462(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var j, e, c, b, d, a, g, h, i, k int32
	j = m.G0
	e = 16
	c = j - e
	m.G0 = c
	b = *(*int32)(unsafe.Add(f, uint32(l0)))
	*(*int32)(unsafe.Add(f, uint32(c)+12)) = b + 24
	d = m.G2
	a = m.G1
	g = 4
	h = 12
	i = d + 89
	k = Fn938(m, l1, a+67695, 22, a+56908, g, b+h, i, a+210005, 6, b+e, i, a+480022, g, b, d+119, a+52564, 10, b+20, d+238, a+56635, 8, c+h, d+90)
	f = m.M
	m.G0 = c + e
	return k
}
func Fn1478(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 515436
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 16
	f = c + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 515404
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 32
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 33
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	i = Fn947(m, l1, c+63723, 18, c+515500, g, a+12, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1484(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 516268
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515908
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 18
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 515892
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 17
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 16
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 516660
	f = 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d + f
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 517500
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 19
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	i = Fn947(m, l1, c+65420, 20, c+517516, g, a+f, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1488(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = m.G1
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = c + 515436
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = c + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = d + 32
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = c + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = d + 16
	f = c + 515468
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = d + 8
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c + 515420
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 28
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = d + 33
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	i = Fn947(m, l1, c+64087, 18, c+516004, g, a+12, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn1551(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var k, g, c, b, d, a, h, i, e, j, l int32
	k = m.G0
	g = 16
	c = k - g
	m.G0 = c
	b = *(*int32)(unsafe.Add(f, uint32(l0)))
	*(*int32)(unsafe.Add(f, uint32(c)+12)) = b
	d = m.G2
	a = m.G1
	h = 4
	i = 12
	e = d + 271
	j = 6
	l = Fn938(m, l1, a+64537, h, a+56587, h, b+i, e, a+56564, j, b+13, e, a+56570, j, b+14, e, a+56576, 11, b+8, d+39, a+64541, 9, c+i, d+267)
	f = m.M
	m.G0 = c + g
	return l
}
func Fn1606(m *base.Module, l0 int32, l1 int32) int32 {
	f := m.M
	var h, e, c, b, d, a, g, i int32
	h = m.G0
	e = 16
	c = h - e
	m.G0 = c
	b = *(*int32)(unsafe.Add(f, uint32(l0)))
	*(*int32)(unsafe.Add(f, uint32(c)+12)) = b + 48
	d = m.G2
	a = m.G1
	g = d + 286
	i = Fn938(m, l1, a+67964, e, a+56268, 6, b+96, g, a+67980, 11, b+112, d+39, a+67991, 8, b+104, g, a+67999, 3, b, d+282, a+52875, 4, c+12, d+287)
	f = m.M
	m.G0 = c + e
	return i
}
func Fn1696(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, c, d, e, f, i, j, k, g, l int32
	var n, o, p, q int64
	h = m.G0
	b = h - 80
	m.G0 = b
	c = Fn442(m)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = m.Env.PyObject_Str(m, d)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		f = 0
	} else {
		Fn239(m, b+48)
		a = m.M
		n = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
		p = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
		q = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
		f = 1
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = Fn425(m, d, b, i, j)
	a = m.M
	if c == 2 {
	} else {
		m.Env.PyGILState_Release(m, c)
		a = m.M
	}
	g = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = l + -1
	m.G0 = b + 80
	return k
}
func Fn1763(m *base.Module) int32 {
	a := m.M
	var d, f, b, g, e, h, c int32
	var i, j int64
	d = m.Env.Malloc(m, int32(14))
	a = m.M
	if d == 0 {
		Fn194(m, 1, 14)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = m.G1
		i = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(d)+6)) = i
		j = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		b = m.Env.Malloc(m, int32(120))
		a = m.M
		if b == 0 {
			Fn2748(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(g)
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(g)
			e = 0
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(e)
			h = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967282
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = m.Env.Malloc(m, int32(112))
			a = m.M
			if c == e {
				Fn2748(m, 112, 8)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = 62
				*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
				return c
			}
		}
	}
}
func Fn1764(m *base.Module) int32 {
	a := m.M
	var d, f, b, e, h, g, c int32
	var i, j int64
	d = m.Env.Malloc(m, int32(14))
	a = m.M
	if d == 0 {
		Fn194(m, 1, 14)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = m.G1
		i = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(d)+6)) = i
		j = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		b = m.Env.Malloc(m, int32(120))
		a = m.M
		if b == 0 {
			Fn2748(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(e)
			h = 1
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(h)
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(e)
			g = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967282
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = m.Env.Malloc(m, int32(112))
			a = m.M
			if c == e {
				Fn2748(m, 112, 8)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = 62
				*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
				return c
			}
		}
	}
}
func Fn1765(m *base.Module) int32 {
	a := m.M
	var d, f, b, h, e, g, c int32
	var i, j int64
	d = m.Env.Malloc(m, int32(14))
	a = m.M
	if d == 0 {
		Fn194(m, 1, 14)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = m.G1
		i = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(d)+6)) = i
		j = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		b = m.Env.Malloc(m, int32(120))
		a = m.M
		if b == 0 {
			Fn2748(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			h = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(h)
			e = 0
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(e)
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(e)
			g = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967282
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = m.Env.Malloc(m, int32(112))
			a = m.M
			if c == e {
				Fn2748(m, 112, 8)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = 62
				*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
				return c
			}
		}
	}
}
func Fn1766(m *base.Module) int32 {
	a := m.M
	var e, f, b, c, g, d int32
	var h, i int64
	e = m.Env.Malloc(m, int32(14))
	a = m.M
	if e == 0 {
		Fn194(m, 1, 14)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = m.G1
		h = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[17])))
		*(*int64)(unsafe.Add(a, uint32(e)+6)) = h
		i = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[18])))
		*(*int64)(unsafe.Add(a, uint32(e))) = i
		b = m.Env.Malloc(m, int32(120))
		a = m.M
		if b == 0 {
			Fn2748(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			c = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(c)
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(c)
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(c)
			g = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967282
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			d = m.Env.Malloc(m, int32(112))
			a = m.M
			if d == c {
				Fn2748(m, 112, 8)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = 62
				*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
				return d
			}
		}
	}
}
func Fn1767(m *base.Module) int32 {
	a := m.M
	var d, f, i, j, b, g, e, h, c int32
	d = m.Env.Malloc(m, int32(3))
	a = m.M
	if d == 0 {
		Fn194(m, 1, 3)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = m.G1
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(i)
		j = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
		b = m.Env.Malloc(m, int32(120))
		a = m.M
		if b == 0 {
			Fn2748(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			g = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(g)
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(g)
			e = 0
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(e)
			h = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967293
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = m.Env.Malloc(m, int32(112))
			a = m.M
			if c == e {
				Fn2748(m, 112, 8)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = 61
				*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
				return c
			}
		}
	}
}
func Fn1768(m *base.Module) int32 {
	a := m.M
	var d, f, h, i, b, e, j, g, c int32
	d = m.Env.Malloc(m, int32(3))
	a = m.M
	if d == 0 {
		Fn194(m, 1, 3)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = m.G1
		h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(h)
		i = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
		b = m.Env.Malloc(m, int32(120))
		a = m.M
		if b == 0 {
			Fn2748(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(e)
			j = 1
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(j)
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(e)
			g = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967293
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = m.Env.Malloc(m, int32(112))
			a = m.M
			if c == e {
				Fn2748(m, 112, 8)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = 61
				*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
				return c
			}
		}
	}
}
func Fn1769(m *base.Module) int32 {
	a := m.M
	var d, f, h, i, b, j, e, g, c int32
	d = m.Env.Malloc(m, int32(3))
	a = m.M
	if d == 0 {
		Fn194(m, 1, 3)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = m.G1
		h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(h)
		i = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
		b = m.Env.Malloc(m, int32(120))
		a = m.M
		if b == 0 {
			Fn2748(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			j = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(j)
			e = 0
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(e)
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(e)
			g = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967293
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = m.Env.Malloc(m, int32(112))
			a = m.M
			if c == e {
				Fn2748(m, 112, 8)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = 61
				*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
				return c
			}
		}
	}
}
func Fn1770(m *base.Module) int32 {
	a := m.M
	var e, f, h, i, b, c, g, d int32
	e = m.Env.Malloc(m, int32(3))
	a = m.M
	if e == 0 {
		Fn194(m, 1, 3)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = m.G1
		h = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[19]))))
		*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(h)
		i = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[20]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
		b = m.Env.Malloc(m, int32(120))
		a = m.M
		if b == 0 {
			Fn2748(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			c = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(c)
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(c)
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(c)
			g = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967293
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = e
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = c
			d = m.Env.Malloc(m, int32(112))
			a = m.M
			if d == c {
				Fn2748(m, 112, 8)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
				*(*int32)(unsafe.Add(a, uint32(d)+8)) = 61
				*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
				return d
			}
		}
	}
}
func Fn1774(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, d, g, h, b, e, f int32
	c = m.G1
	d = l2 & 255
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+490316+d))))
	h = *(*int32)(unsafe.Add(a, uint32(c+597712+d<<2)))
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
		}
		f = -1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = -2147483566
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
}
func Fn1778(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyLong_AsLong(m, l1)
	a = m.M
	if g != -1 {
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto b
	}
	Fn187(m, c+47)
	a = m.M
b:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto c
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
c:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
	goto d
}
func Fn1779(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, d, l, n, o, p, q, e, g, r, h, b, s, f int32
	var i, t, u, v, w, x, y, z, A, j int64
	k = m.G0
	c = k - 48
	m.G0 = c
	i = m.Env.PyLong_AsLongLong(m, l1)
	a = m.M
	if i != -1 {
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto a
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n != q {
		goto d
	}
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
d:
	e = c + 8
	g = 0
	r = m.G0
	h = 48
	b = r - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + h
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
	goto b
a:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	j = 0
	goto b
}
func Fn1797(m *base.Module, l0 int32) {
	a := m.M
	var f, d, b, g, c, e, h, i, n, o, j, k, l, p, q int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == d {
	} else {
		b = d
		g = int32(uint32(f-d) >> 3)
		for {
			c = *(*int32)(unsafe.Add(a, uint32(b+4)))
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			h = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = i
				if i != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, e)
					a = m.M
				}
			}
			n = m.G1
			o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
			if 0 < o {
				j = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < j {
				} else {
					k = j + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = k
					if k != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			} else {
				Fn224(m, c)
				a = m.M
			}
			l = g + -1
			if l != 0 {
				b = b + 8
				g = l
				continue
			}
			break
			break
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if p == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.Env.Free(m, q)
		a = m.M
	}
	return
}
func Fn1886(m *base.Module, l0 int32) {
	a := m.M
	var e, d, k, f, b, g, l, n, o, c, p, h, i, j int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 34359738368
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = 34359738376
	k = base.I32_div_u_s(e-d, int32(72))
	if e == d {
	} else {
		f = k
		b = d
		for {
			Fn981(m, b+16)
			a = m.M
			g = b + 56
			l = *(*int32)(unsafe.Add(a, uint32(g)))
			if l == -1 {
			} else {
				Fn982(m, g)
				a = m.M
			}
			n = *(*int32)(unsafe.Add(a, uint32(b)))
			if n != -1 {
				Fn1269(m, b)
				a = m.M
			} else {
				o = m.G1
				c = *(*int32)(unsafe.Add(a, uint32(b+4)))
				p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
				if 0 < p {
					h = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < h {
					} else {
						i = h + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = i
						if i != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			}
			j = f + -1
			if j != 0 {
				f = j
				b = b + 72
				continue
			}
			break
			break
		}
	}
	return
}
func Fn1887(m *base.Module, l0 int32) {
	a := m.M
	var e, d, k, b, f, g, l, n, o, c, p, h, i, j, q, r int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = base.I32_div_u_s(e-d, int32(72))
	if e == d {
	} else {
		b = d
		f = k
		for {
			Fn981(m, b+16)
			a = m.M
			g = b + 56
			l = *(*int32)(unsafe.Add(a, uint32(g)))
			if l == -1 {
			} else {
				Fn982(m, g)
				a = m.M
			}
			n = *(*int32)(unsafe.Add(a, uint32(b)))
			if n != -1 {
				Fn1269(m, b)
				a = m.M
			} else {
				o = m.G1
				c = *(*int32)(unsafe.Add(a, uint32(b+4)))
				p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[0])))
				if 0 < p {
					h = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < h {
					} else {
						i = h + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = i
						if i != 0 {
						} else {
							m.Env.X_Py_Dealloc(m, c)
							a = m.M
						}
					}
				} else {
					Fn224(m, c)
					a = m.M
				}
			}
			j = f + -1
			if j != 0 {
				b = b + 72
				f = j
				continue
			}
			break
			break
		}
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(l0)))
		m.Env.Free(m, r)
		a = m.M
	}
	return
}
func Fn1905(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, d, e, i, f, j, k, l, n, c, g int32
	var o, p, q, r, s int64
	h = m.G0
	b = h - 48
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if d == 2 {
		goto c
	}
	e = d
d:
	Fn1697(m, b+8, l2, e&1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == -1 {
		goto e
	}
	o = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
f:
	m.G0 = b + 48
	return
c:
	e = l1
	goto d
e:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	switch k {
	default:
	case 1:
		goto g
	case 2:
		goto a
	}
b:
	l = m.G31
	n = m.G19
	if j&1 != 0 {
		goto h
	}
	c = l
i:
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto f
a:
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(f)
	goto b
g:
	if f&255 != 0 {
		goto b
	}
	goto a
h:
	c = n
	goto i
}
func Fn1926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, c, d, g, e, h, i int32
	f = m.G28
	if l1 == f {
		g = m.G28
		e = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < e {
		} else {
			h = m.G28
			*(*int32)(unsafe.Add(a, uint32(h))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		i = m.G28
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		return
	}
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		Fn2748(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < c {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
		}
		d = -1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2147483711
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
}
func Fn1945(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, d, h, e, i, j, k, l, n, o, p int32
	f = m.G0
	b = f - 48
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if c == 2 {
		goto c
	}
	d = c
d:
	if d&1 != 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if h == 255 {
		goto a
	}
	e = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1891(m, b+e, i+e, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != -1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
b:
	m.G0 = b + 48
	return
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1891(m, l0, p+8, l2, l3)
	a = m.M
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1891(m, l0, o+8, l2, l3)
	a = m.M
	goto b
c:
	d = g
	goto d
f:
	Fn1261(m, b+8)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((l+-1)&255) {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(n)
	goto a
}
func Fn1979(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, d, e, b, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != -2 {
		Fn2084(m, l0, l1, l2)
		a = m.M
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if c != 0 {
		goto b
	}
	e = 1
a:
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
d:
	g = -1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483560
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
c:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	d = m.Env.Malloc(m, c)
	a = m.M
	if d == 0 {
		goto e
	}
	if c == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, i, c)
	e = d
	goto a
}
func Fn1999(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyObject_Dir(m, l1)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto c
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto e
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
f:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
	goto b
e:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn2070(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, r, b, c, d, e, l, n, o, f, g, h, i, p, q, j int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if r != 0 {
		goto b
	}
	if k&1 != 0 {
		j = 255
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == c {
		goto c
	}
	return base.B2i32(uint32(c) < uint32(b)) - base.B2i32(uint32(b) < uint32(c))
a:
	return j
b:
	o = 1
	if k&o == 0 {
		j = o
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f == g {
		goto d
	}
	return base.B2i32(uint32(g) < uint32(f)) - base.B2i32(uint32(f) < uint32(g))
c:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != e {
		return base.B2i32(uint32(e) < uint32(d)) - base.B2i32(uint32(d) < uint32(e))
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = base.B2i32(uint32(n) < uint32(l)) - base.B2i32(uint32(l) < uint32(n))
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if h != i {
		return base.B2i32(uint32(i) < uint32(h)) - base.B2i32(uint32(h) < uint32(i))
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	return base.B2i32(uint32(q) < uint32(p)) - base.B2i32(uint32(p) < uint32(q))
}
func Fn2076(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, c, g, n, h, d, e, i, f, j, o, k int32
	var p, q, r, s int64
	l = m.G0
	b = l - 80
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(g) <= uint32(c) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = c
	d = c<<2 + n + 16
b:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
c:
	f = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn2388(m, b, l2, b+40)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == -1 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = s
	k = j
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = b + 80
	return
a:
	k = -1
	goto e
d:
	if g != f {
		h = f
		d = d + 4
		goto b
	}
	goto a
	goto a
}
func Fn2097(m *base.Module, l0 int32) {
	a := m.M
	var k, l, d, e, n, b, o, p, q, f, g, h, c, i, r, s int32
	var j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, l)
	a = m.M
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if uint32(d) < 2 {
		goto a
	}
	switch d + -2 {
	default:
	case 1:
		goto d
	}
	e = m.G1
	n = m.G0
	b = n - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e + 474617
	o = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(o)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e + 595524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if f == -1 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if h == 0 {
		goto e
	}
	c = g + 20
	i = h
f:
	r = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	if r == 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	m.Env.Free(m, s)
	a = m.M
g:
	j = i + -1
	if j != 0 {
		c = c + 72
		i = j
		goto f
	}
e:
	if f == 0 {
		goto b
	}
	m.Env.Free(m, g)
	a = m.M
b:
	return
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	m.Env.Free(m, q)
	a = m.M
	goto a
}
func Fn2102(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 604404
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn219(m, c+604400, b+16, c+493192)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return
}
func Fn2103(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, j, k, f, l, n, g, o, p, b, q, r, h, i int32
	var s, t int32
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.Env.PyEval_RestoreThread(m, k)
	a = m.M
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
	if l == d {
	} else {
		Fn186(m)
		a = m.M
	}
	n = m.G24
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < g {
	} else {
		o = m.G24
		*(*int32)(unsafe.Add(a, uint32(o))) = g + 1
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == 0 {
	} else {
		q = m.G1
		r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
		if 0 < r {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = i
				if i != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, b)
					a = m.M
				}
			}
		} else {
			Fn224(m, b)
			a = m.M
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = m.G24
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	return 1
}
func Fn2104(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, c, j, k, e, l, n, f, o, g, p, b, q, r, h, i int32
	var s, t int32
	d = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.Env.PyEval_RestoreThread(m, k)
	a = m.M
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = j
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))))
	if l == d {
	} else {
		Fn186(m)
		a = m.M
	}
	n = m.G24
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < f {
	} else {
		o = m.G24
		*(*int32)(unsafe.Add(a, uint32(o))) = f + 1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	if b == 0 {
	} else {
		q = m.G1
		r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
		if 0 < r {
			h = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = i
				if i != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, b)
					a = m.M
				}
			}
		} else {
			Fn224(m, b)
			a = m.M
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = m.G24
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	return 1
}
func Fn2158(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, c int32
	var d, e, f, g, o, p, q, r int64
	h = m.G0
	b = h - 80
	m.G0 = b
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+38)))
	if i != 2 {
	} else {
		j = 1
		*(*uint8)(unsafe.Add(a, uint32(l2)+38)) = uint8(j)
	}
	Fn2187(m, b+40, l1)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if k == 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
		c = -1
	} else {
		d = *(*int64)(unsafe.Add(a, uint32(b)+72))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
		e = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
		f = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
		g = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = g
		*(*int64)(unsafe.Add(a, uint32(b)+44)) = g
		o = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = o
		*(*int64)(unsafe.Add(a, uint32(b)+52)) = f
		p = *(*int64)(unsafe.Add(a, uint32(b)+48))
		*(*int64)(unsafe.Add(a, uint32(l0)+12)) = p
		*(*int64)(unsafe.Add(a, uint32(b)+60)) = e
		q = *(*int64)(unsafe.Add(a, uint32(b)+56))
		*(*int64)(unsafe.Add(a, uint32(l0)+20)) = q
		*(*int64)(unsafe.Add(a, uint32(b)+68)) = d
		r = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+28)) = r
		l = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l
		c = 1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	m.G0 = b + 80
	return
}
func Fn2166(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, e, i, d, f, g int32
	var j int64
	h = m.G0
	b = h - 96
	m.G0 = b
	c = m.Env.Malloc(m, int32(10))
	a = m.M
	if c == 0 {
		Fn194(m, 1, 10)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = m.G1
		i = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[21]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(i)
		j = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[22])))
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		d = m.Env.Malloc(m, int32(72))
		a = m.M
		if d == 0 {
			Fn2748(m, 72, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			f = b + 80
			Fn2183(m, f, l1)
			a = m.M
			g = b + 8
			Fn2184(m, g, f)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
			*(*int64)(unsafe.Add(a, uint32(b)+36)) = 10
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45097156611
			base.MemoryCopy(m, d, g, int32(72))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
			*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
			m.G0 = b + 96
			return
		}
	}
}
func Fn2167(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, c, e, i, d, f, g int32
	var j int64
	h = m.G0
	b = h - 96
	m.G0 = b
	c = m.Env.Malloc(m, int32(10))
	a = m.M
	if c == 0 {
		Fn194(m, 1, 10)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = m.G1
		i = int32(*(*uint16)(unsafe.Add(a, uint32(e)+uint32(_consts[23]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(i)
		j = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[24])))
		*(*int64)(unsafe.Add(a, uint32(c))) = j
		d = m.Env.Malloc(m, int32(72))
		a = m.M
		if d == 0 {
			Fn2748(m, 72, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			f = b + 80
			Fn2183(m, f, l1)
			a = m.M
			g = b + 8
			Fn2184(m, g, f)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
			*(*int64)(unsafe.Add(a, uint32(b)+36)) = 10
			*(*int32)(unsafe.Add(a, uint32(b)+32)) = c
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = 45097156611
			base.MemoryCopy(m, d, g, int32(72))
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
			*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
			m.G0 = b + 96
			return
		}
	}
}
func Fn2168(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, e, f, c int32
	var j, k, l, n, o int64
	g = m.G0
	b = g - 96
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+38)))
	if 253 < uint32((h+-1)&255) {
	} else {
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(l2)+38)) = uint8(i)
	}
	d = m.Env.Malloc(m, int32(72))
	a = m.M
	if d != 0 {
		e = b + 80
		Fn2183(m, e, l1)
		a = m.M
		f = b + 8
		Fn2184(m, f, e)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
		c = m.G1
		j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
		k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
		l = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
		n = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
		o = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
		base.MemoryCopy(m, d, f, int32(72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = b + 96
		return
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2173(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, d, h, e, i, j, k, l, n, o, p int32
	f = m.G0
	b = f - 48
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if c == 2 {
		goto c
	}
	d = c
d:
	if d&1 != 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if h == 255 {
		goto a
	}
	e = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1873(m, b+e, i+e, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != -1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
b:
	m.G0 = b + 48
	return
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1873(m, l0, p+8, l2, l3)
	a = m.M
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1873(m, l0, o+8, l2, l3)
	a = m.M
	goto b
c:
	d = g
	goto d
f:
	Fn1261(m, b+8)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((l+-1)&255) {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(n)
	goto a
}
func Fn2180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, c, d, e, h, i, j, k, l, f, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	c = g
b:
	if c == 0 {
		goto a
	}
	if c <= -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == c {
		goto d
	}
	e = d
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d != c {
		c = d
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if h != 3 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1873(m, l0, i+8, k, l)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
	if f != 1 {
		goto f
	}
	Fn1378(m, b)
	a = m.M
f:
	return
a:
	p = m.G1
	q = m.G1
	Fn296(m, q+76355, 43, p+494656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = m.G1
	o = m.G1
	Fn217(m, o+69374, 41, n+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = c + 1
	goto e
}
func Fn2186(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, k, h, f, o, b, i, l, p, n, j, q, r, s, t int32
	var u, g, c int32
	if l3 != 0 {
		goto d
	}
	e = 1
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if k == -1 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if h != k {
		goto b
	}
	f = l1 + 56
	o = m.G0
	b = o - 16
	m.G0 = b
	i = 4
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	p = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = l << 1
	if uint32(i) < uint32(n) {
		goto f
	}
	j = i
g:
	Fn259(m, b+i, l, p, j, 8, 16)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 1 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, r, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn194(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = m.Env.Malloc(m, l3)
	a = m.M
	if d == 0 {
		goto j
	}
	if l3 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l2, l3)
	e = d
	goto a
c:
	base.MemoryCopy(m, l0, l1, int32(72))
	return
e:
	c = m.Env.Malloc(m, int32(48))
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = c
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 3
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = h + 1
	u = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	g = u + h<<4
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto c
f:
	j = n
	goto g
h:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = t
	m.G0 = b + 16
	goto b
}
func Fn2195(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, k, d, l, n, o, p, q, e, g, r, h, b, s, f int32
	var t, u, v, w, x, y, z, A, i int64
	j = m.G0
	c = j - 48
	m.G0 = c
	k = m.Env.PyObject_GenericSetAttr(m, l1, l2, l3)
	a = m.M
	if k != -1 {
		i = 0
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto b
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto c
	}
	Fn187(m, c+47)
	a = m.M
c:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto d
	}
	e = c + 8
	g = 0
	r = m.G0
	h = 48
	b = r - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(g)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + h
e:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	i = 1
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 48
	return
d:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn189(m, c+8)
	a = m.M
	goto e
}
func Fn2201(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, f, g, c, k, d, e, h, l, n, o, i, p, q int32
	var r, s int64
	j = m.G0
	b = j - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 < f {
		goto c
	}
	g = 44
d:
	switch g {
	default:
	case 2, 12:
		goto e
	case 52:
		goto f
	case 58, 59:
		goto g
	case 61:
		goto h
	}
	Fn2377(m, l0, l2)
	a = m.M
a:
	m.G0 = b + 32
	return
h:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	r = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 31
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)+4))
	if c == -1 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	d = k
i:
	if d == 0 {
		goto b
	}
	if d <= -1 {
		goto j
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == d {
		goto k
	}
	h = e
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if e != d {
		d = e
		goto i
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if l != 3 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn2201(m, l0, n+8, b, o)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = i + -1
	if i != 1 {
		goto m
	}
	Fn1378(m, c)
	a = m.M
m:
	goto a
g:
	Fn2374(m, l0, l2)
	a = m.M
	goto a
f:
	Fn2375(m, l0, l1+4, l2, l3)
	a = m.M
	goto a
e:
	Fn2374(m, l0, l2)
	a = m.M
	goto a
c:
	g = f + -3
	goto d
b:
	q = m.G1
	Fn247(m, q+494640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	p = m.G1
	Fn552(m, p+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	h = d + 1
	goto l
}
func Fn2204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, d, e int32
	var g, h, i, j, k int64
	f = m.G0
	b = f - 96
	m.G0 = b
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c != 0 {
		d = b + 80
		Fn2183(m, d, l2)
		a = m.M
		e = b + 8
		Fn2184(m, e, d)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
		g = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
		h = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
		i = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
		j = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
		k = *(*int64)(unsafe.Add(a, uint32(l1)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = k
		base.MemoryCopy(m, c, e, int32(72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = b + 96
		return
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, d, e, i, j, c, f, g int32
	h = m.G0
	b = h - 96
	m.G0 = b
	d = m.G1
	e = l2 & 255
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d+490596+e))))
	j = *(*int32)(unsafe.Add(a, uint32(d+598832+e<<2)))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c != 0 {
		f = b + 80
		Fn2183(m, f, l1)
		a = m.M
		g = b + 8
		Fn2184(m, g, f)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+64)) = -1
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = -2147483566
		base.MemoryCopy(m, c, g, int32(72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		m.G0 = b + 96
		return
	}
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2253(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, c, d, e, h, i, j, k, l, f, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	c = g
b:
	if c == 0 {
		goto a
	}
	if c <= -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == c {
		goto d
	}
	e = d
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d != c {
		c = d
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if h != 3 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn1965(m, l0, i+8, j, k, l)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
	if f != 1 {
		goto f
	}
	Fn1378(m, b)
	a = m.M
f:
	return
a:
	p = m.G1
	q = m.G1
	Fn296(m, q+76355, 43, p+494640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = m.G1
	o = m.G1
	Fn217(m, o+69374, 41, n+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = c + 1
	goto e
}
func Fn2292(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, d, h, i, j, k, c, e int32
	var l, n, o, p, q int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn2349(m, b+8, l2, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == -1 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
d:
	m.G0 = b + 48
	return
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch i {
	default:
	case 1:
		goto e
	case 2:
		goto a
	}
b:
	j = m.G31
	k = m.G19
	if h&1 != 0 {
		goto f
	}
	c = j
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto d
a:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(d)
	goto b
e:
	if d&255 != 0 {
		goto b
	}
	goto a
f:
	c = k
	goto g
}
func Fn2297(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, c int32
	var h, i, j, k, l int64
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(f)
	c = m.G1
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[33])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[34])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2298(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, c int32
	var f, g, h, i, j int64
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	c = m.G1
	f = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[35])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[36])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[37])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[38])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[39])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2299(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, c int32
	var h, i, j, k, l int64
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(f)
	c = m.G1
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[42])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[43])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[44])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, d, e, f, h, c int32
	var i, j, k, l, n int64
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(g)
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == g {
		goto b
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	h = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(f)
	c = m.G1
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[45])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[46])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[47])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[49])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2301(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, c int32
	var h, i, j, k, l int64
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(f)
	c = m.G1
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[50])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[51])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[54])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2302(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, c int32
	var h, i, j, k, l int64
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(f)
	c = m.G1
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[55])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[56])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[57])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[58])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, c int32
	var h, i, j, k, l int64
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(f)
	c = m.G1
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[61])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[62])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[63])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[64])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2304(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, c int32
	var f, g, h, i, j int64
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	c = m.G1
	f = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[65])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[68])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[69])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2323(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, b, d, e int32
	var h int64
	c = m.Env.Malloc(m, int32(10))
	a = m.M
	if c == 0 {
		goto b
	}
	f = m.G1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[21]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(g)
	h = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto c
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto d
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45097156611
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
d:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2324(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, b, d, e int32
	var h int64
	c = m.Env.Malloc(m, int32(10))
	a = m.M
	if c == 0 {
		goto b
	}
	f = m.G1
	g = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[23]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(g)
	h = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(c))) = h
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto c
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto d
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 10
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45097156611
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
d:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn194(m, 1, 10)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2325(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, g, b, d, e, c int32
	var h, i, j, k, l int64
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((f+-1)&255) {
		goto b
	}
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(g)
b:
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto c
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto d
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	c = m.G1
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	return
d:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, d, e, c int32
	var g, h, i, j, k int64
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(f)
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == f {
		goto b
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	c = m.G1
	g = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[70])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[71])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[72])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[73])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[74])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2330(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, c, d, h, e, i, j, k, l, n, o, p int32
	f = m.G0
	b = f - 48
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if c == 2 {
		goto c
	}
	d = c
d:
	if d&1 != 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if h == 255 {
		goto a
	}
	e = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2216(m, b+e, i+e, l2, l3, l4)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != -1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
b:
	m.G0 = b + 48
	return
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn2216(m, l0, p+8, l2, l3, l4)
	a = m.M
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn2216(m, l0, o+8, l2, l3, l4)
	a = m.M
	goto b
c:
	d = g
	goto d
f:
	Fn1261(m, b+8)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((l+-1)&255) {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(n)
	goto a
}
func Fn2337(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, h, c, d, e, i, j, f, k, l, n, g, o, p, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	c = h
b:
	if c == 0 {
		goto a
	}
	if c <= -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == c {
		goto d
	}
	e = d
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d != c {
		c = d
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if i != 3 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	l = *(*int32)(unsafe.Add(a, uint32(f)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn2216(m, l0, j+8, k, l, n)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + -1
	if g != 1 {
		goto f
	}
	Fn1378(m, b)
	a = m.M
f:
	return
a:
	q = m.G1
	r = m.G1
	Fn296(m, r+76355, 43, q+494656)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = m.G1
	p = m.G1
	Fn217(m, p+69374, 41, o+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = c + 1
	goto e
}
func Fn2339(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, c int32
	var f, g, h, i, j int64
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		e = 1
		goto a
	}
	d = m.Env.Malloc(m, l2)
	a = m.M
	if d == 0 {
		goto c
	}
	if l2 == 0 {
		e = d
		goto a
	}
	base.MemoryCopy(m, d, l1, l2)
	e = d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	c = m.G1
	f = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[75])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[79])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	var f, g, h, i, j int64
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto b
	}
	if l3 == 0 {
		d = 1
		goto a
	}
	c = m.Env.Malloc(m, l3)
	a = m.M
	if c == 0 {
		goto c
	}
	if l3 == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, l2, l3)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	f = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
	g = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = g
	h = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	i = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = i
	j = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
c:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2372(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, g, c, d, e, h, i, j, k, l, f, n, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	c = g
b:
	if c == 0 {
		goto a
	}
	if c <= -1 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == c {
		goto d
	}
	e = d
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d != c {
		c = d
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if h != 3 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	k = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn2215(m, l0, i+8, j, k, l)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
	if f != 1 {
		goto f
	}
	Fn1378(m, b)
	a = m.M
f:
	return
a:
	p = m.G1
	q = m.G1
	Fn296(m, q+76355, 43, p+494640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = m.G1
	o = m.G1
	Fn217(m, o+69374, 41, n+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = c + 1
	goto e
}
func Fn2376(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, l, d, e, g, n, f, h, o, c, i, j, k, p, q, r int32
	var s int32
	var t, u int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	d = l
c:
	if d == 0 {
		goto b
	}
	if d <= -1 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == d {
		goto e
	}
	g = e
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if e != d {
		d = e
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if n != 3 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	o = m.G0
	c = o - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if 2 < i {
		goto g
	}
	j = 44
h:
	switch j {
	default:
	case 2, 12:
		goto i
	case 52:
		goto j
	case 58, 59:
		goto k
	case 61:
		goto l
	}
	Fn2377(m, l0, l2)
	a = m.M
a:
	m.G0 = c + 32
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + -1
	if k != 1 {
		goto m
	}
	Fn1378(m, b)
	a = m.M
m:
	return
b:
	r = m.G1
	s = m.G1
	Fn296(m, s+76355, 43, r+494640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = m.G1
	q = m.G1
	Fn217(m, q+69374, 41, p+502176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = d + 1
	goto f
l:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	t = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = t
	u = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 31
	Fn2376(m, l0, f+12, c)
	a = m.M
	goto a
k:
	Fn2374(m, l0, l2)
	a = m.M
	goto a
j:
	Fn2375(m, l0, f+12, l2, h)
	a = m.M
	goto a
i:
	Fn2374(m, l0, l2)
	a = m.M
	goto a
g:
	j = i + -3
	goto h
}
func Fn2404(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, d, n, e, f, o, g, p, h, c, q, i, r, j int32
	var s int64
	_ = n
	k = m.G0
	b = k - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	n = base.B2i32(d == -1)
	if d == -1 {
		e = 10
	} else {
		e = l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	f = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d == -1 {
		g = f + 53013
	} else {
		g = o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	p = m.G2
	h = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(p+h)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, f+1454, b+h)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
		s = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = s
		i = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(i)
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = r + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		j = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(i)
		*(*int32)(unsafe.Add(a, uint32(l0))) = j
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2405(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, d, i, c, j, e, k, f int32
	var l int64
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = m.G2
	d = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(h+d)<<32 | base.I64_extend_i32_u(b)
	i = m.G1
	Fn214(m, b+20, i+1454, b+d)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		f = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2406(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, d, i, c, j, e, k, f int32
	var l int64
	g = m.G0
	b = g - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	h = m.G2
	d = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(h+d)<<32 | base.I64_extend_i32_u(b)
	i = m.G1
	Fn214(m, b+20, i+1454, b+d)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		f = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2411(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 52851
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2412(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 62672
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2413(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 203457
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2414(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 63600
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2415(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 205062
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2416(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 203292
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2417(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 63666
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2418(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 203044
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2419(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, e, i, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 52843
	i = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+d)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, e+1454, b+d)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2422(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 203212
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2426(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, e, i, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 52993
	i = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+d)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, e+1454, b+d)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2427(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 225600
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2428(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 461677
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2429(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 62570
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2430(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 52871
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2431(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 51170
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2432(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, e, i, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 52854
	i = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+d)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, e+1454, b+d)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2433(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 52862
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2434(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, e, i, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	d = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 53075
	i = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+d)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, e+1454, b+d)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2435(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 205566
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2436(m *base.Module, l0 int32) {
	a := m.M
	var i, b, d, e, j, f, c, k, g, l, h int32
	var n int64
	i = m.G0
	b = i - 32
	m.G0 = b
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = e + 54169
	j = m.G2
	f = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(j+f)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, e+1454, b+f)
	a = m.M
	c = m.Env.Malloc(m, d)
	a = m.M
	if c != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		n = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = n
		g = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(g)
		l = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = l + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2437(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 43161
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2439(m *base.Module, l0 int32) {
	a := m.M
	var h, b, d, i, e, c, j, f, k, g int32
	var l int64
	h = m.G0
	b = h - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 53006
	i = m.G2
	e = 8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(i+e)<<32 | base.I64_extend_i32_u(b)
	Fn214(m, b+20, d+1454, b+e)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		l = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = l
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0))) = g
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, d, h, i, c, j, e, k, f int32
	var l, n int64
	g = m.G0
	b = g - 48
	m.G0 = b
	d = 8
	Fn1429(m, b+d, l1+d)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	h = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(h+d)<<32 | base.I64_extend_i32_u(b+16)
	i = m.G1
	Fn214(m, b+36, i+1454, b+24)
	a = m.M
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+44))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		n = *(*int64)(unsafe.Add(a, uint32(b)+36))
		*(*int64)(unsafe.Add(a, uint32(c))) = n
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = k + 493136
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		f = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 48
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2453(m *base.Module, l0 int32) {
	a := m.M
	var i, b, j, d, k, e, l, f, n, c, g, h int32
	i = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if 0 < j {
		goto d
	}
	Fn224(m, b)
	a = m.M
a:
	l = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if 0 < n {
		c = f
		goto b
	}
	Fn224(m, f)
	a = m.M
c:
	Fn2044(m, l0)
	a = m.M
	return
b:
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
	Fn2044(m, l0)
	a = m.M
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(d < 1073741824) {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		c = k
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn2470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var f, b, g, d, h, i, j, k, c, e int32
	var l, n, o, p, q int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn2529(m, b+8, l2, l3)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == -1 {
		goto c
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
d:
	m.G0 = b + 48
	return
c:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch i {
	default:
	case 1:
		goto e
	case 2:
		goto a
	}
b:
	j = m.G31
	k = m.G19
	if h&1 != 0 {
		goto f
	}
	c = j
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto d
a:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(d)
	goto b
e:
	if d&255 != 0 {
		goto b
	}
	goto a
f:
	c = k
	goto g
}
func Fn2503(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, g, b, e, f int32
	var h int64
	c = m.Env.Malloc(m, int32(10))
	a = m.M
	if c == 0 {
		Fn194(m, 1, 10)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = m.G1
		g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(g)
		h = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[22])))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		b = m.Env.Malloc(m, int32(72))
		a = m.M
		if b == 0 {
			Fn2748(m, 72, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
			}
			f = -1
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+28)) = 10
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45097156611
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
			*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
			return
		}
	}
}
func Fn2504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, g, b, e, f int32
	var h int64
	c = m.Env.Malloc(m, int32(10))
	a = m.M
	if c == 0 {
		Fn194(m, 1, 10)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = m.G1
		g = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[23]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(g)
		h = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		b = m.Env.Malloc(m, int32(72))
		a = m.M
		if b == 0 {
			Fn2748(m, 72, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < e {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
			}
			f = -1
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+28)) = 10
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45097156611
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
			*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
			return
		}
	}
}
func Fn2510(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, g, c, d, h, e, i, j, k, l, n, o, p int32
	f = m.G0
	b = f - 48
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if c == 2 {
		goto c
	}
	d = c
d:
	if d&1 != 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if h == 255 {
		goto a
	}
	e = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1876(m, b+e, i+e, l2, l3)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != -1 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
b:
	m.G0 = b + 48
	return
a:
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1876(m, l0, p+8, l2, l3)
	a = m.M
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn1876(m, l0, o+8, l2, l3)
	a = m.M
	goto b
c:
	d = g
	goto d
f:
	Fn1261(m, b+8)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((l+-1)&255) {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(n)
	goto a
}
func Fn2532(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, k, g, h, d, e, l, i, j int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == -2 {
		goto a
	}
	if f != -1 {
		goto e
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k != 0 {
		goto f
	}
	if 1073741823 < c {
		goto b
	}
	g = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g == 0 {
		goto d
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l != 0 {
		goto g
	}
	if 1073741823 < e {
		goto a
	}
	i = e + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i == 0 {
		goto c
	}
a:
	return
e:
	Fn1261(m, l0)
	a = m.M
	goto a
d:
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto b
f:
	if 1073741823 < c {
		goto b
	}
	h = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto b
	}
	goto d
c:
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	return
g:
	if 1073741823 < e {
		goto a
	}
	j = e + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	goto c
	goto c
}
func Fn2542(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, c, g, d, l, n, o, p, q, e, h, r, i, b, s, f int32
	var j int32
	var t, u, v, w, x, y, z, A int64
	k = m.G0
	c = k - 48
	m.G0 = c
	g = m.Env.PyType_GetQualName(m, l1)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	j = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
a:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto c
	}
	l = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(d)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[9])))
	if o == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[10])))
	if n == q {
		goto e
	}
	e = c + 8
	h = 0
	r = m.G0
	i = 48
	b = r - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(s)
	Fn3039(m, b+36, b+47)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = w
	m.G0 = b + i
f:
	f = c + 8
	x = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	j = 1
	goto b
e:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
}
func Fn2547(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, n, o, e, p, f, d, q, c, g, h, r, s int32
	var i int64
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = k + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	n = Fn1001(m, l, b+12)
	a = m.M
	if n != 0 {
		d = m.G1
		q = m.G0
		c = q - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = d + 461977
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 495508
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
		g = m.G2
		i = 32
		h = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+h)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(g+h)<<(uint(i)%64) | base.I64_extend_i32_u(c)
		r = m.G1
		Fn217(m, r+3518, c+16, d+594668)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		e = *(*int32)(unsafe.Add(a, uint32(b)+4))
		p = *(*int32)(unsafe.Add(a, uint32(b)+8))
		f = m.Env.PyUnicode_FromStringAndSize(m, e, p)
		a = m.M
		if f == 0 {
			s = m.G1
			Fn167(m, s+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if o == 0 {
			} else {
				m.Env.Free(m, e)
				a = m.M
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
			m.G0 = b + 32
			return
		}
	}
}
func Fn2572(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, d, e, c, b, g, h, i, l, n, j, o, f, p int32
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if k == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(c) < uint32(b) {
		goto a
	}
	if uint32(d) < uint32(c) {
		goto a
	}
	if b == d {
		goto c
	}
	if b != 0 {
		goto e
	}
f:
	if c == d {
		goto c
	}
	n = int32(*(*int8)(unsafe.Add(a, uint32(e+c))))
	if n <= -65 {
		goto a
	}
c:
	j = m.Env.PyUnicode_FromStringAndSize(m, e+b, c-b)
	a = m.M
	if j != 0 {
		f = j
		goto b
	}
	o = m.G1
	Fn167(m, o+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = m.G1
	Fn2785(m, e, d, b, c, p+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	return
e:
	l = int32(*(*int8)(unsafe.Add(a, uint32(e+b))))
	if l <= -65 {
		goto a
	}
	goto f
d:
	g = m.G15
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		f = g
		goto b
	}
	i = m.G15
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	f = i
	goto b
}
func Fn2583(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, c, d, k, b, l, f, n, g, h, i, e, o int32
	j = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if j != 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	b = k + 1
	if b == 0 {
		goto a
	}
	if uint32(b) < uint32(c) {
		goto d
	}
	if c == b {
		goto a
	}
e:
	o = m.G1
	Fn2785(m, d, c, b, c, o+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	return
c:
	g = m.G15
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < h {
		e = g
		goto b
	}
	i = m.G15
	*(*int32)(unsafe.Add(a, uint32(i))) = h + 1
	e = i
	goto b
a:
	f = m.Env.PyUnicode_FromStringAndSize(m, d+b, c-b)
	a = m.M
	if f != 0 {
		e = f
		goto b
	}
	n = m.G1
	Fn167(m, n+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = int32(*(*int8)(unsafe.Add(a, uint32(d+b))))
	if l <= -65 {
		goto e
	}
	goto a
	goto a
}
func Fn2590(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, j, k, l, d, n, o, p, q, e int32
	var r int64
	f = m.G0
	b = f - 32
	m.G0 = b
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if g != 0 {
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d + 64260
		r = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
		n = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n+318)<<32 | base.I64_extend_i32_u(b+8)
		o = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		q = Fn306(m, o, p, d+3861, b+24)
		a = m.M
		e = q
	} else {
		h = m.G2
		c = 8
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(h+c)<<32 | base.I64_extend_i32_u(l0)
		i = m.G1
		j = *(*int32)(unsafe.Add(a, uint32(l1)))
		k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		l = Fn306(m, j, k, i+3861, b+c)
		a = m.M
		e = l
	}
	m.G0 = b + 32
	return e
}
func Fn2594(m *base.Module, l0 int32, l1 int32) {
	var i, b, c, g, d, a, e, f, h int32
	i = m.G0
	b = i - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 1000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 513 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto a
	}
	e = a << 3
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = m.Env.Malloc(m, e)
	if f == 0 {
		goto g
	}
	Fn2844(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	m.Env.Free(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn194(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G1
	Fn217(m, h+202154, 35, h+521508)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2844(m, l0, l1, b, 512, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn2603(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, i, j, k, f, d, g, e, l int32
	var n int64
	h = m.G0
	b = h - 16
	m.G0 = b
	c = m.G1
	n = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[80])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = n
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[81])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	if i != 2 {
		j = m.G1
		k = Fn272(m, j+502344, b)
		a = m.M
		f = k
	} else {
		f = c + 502348
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	}
	e = m.Env.PyTuple_New(m, int32(1))
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		m.G0 = b + 16
		return
	}
	l = m.G1
	Fn167(m, l+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2607(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, c, f, o, g, p, h, q, i, r, s, d, t, j int32
	var e, k, u int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if c <= -1 {
		s = m.G0
		d = s - 16
		m.G0 = d
		if c != -1 {
			k = m.G1
			Fn217(m, k+205496, 125, k+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			t = m.G2
			j = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(t+j)<<32 | base.I64_extend_i32_u(e+525876)
			Fn217(m, e+3861, d+j, e+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = c + 1
		o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
		if o == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn568(m, b+4, l0+8)
		a = m.M
		g = *(*int32)(unsafe.Add(a, uint32(b)+8))
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		h = m.Env.PyUnicode_FromStringAndSize(m, g, p)
		a = m.M
		if h == 0 {
			u = m.G1
			Fn167(m, u+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if q < 1 {
			} else {
				m.Env.Free(m, g)
				a = m.M
			}
			i = m.G1
			r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = r + -1
			m.G0 = b + 16
			return h
		}
	}
}
func Fn2614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, c, f, o, g, p, h, q, i, r, s, d, t, j int32
	var e, k, u int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0])))
	if c <= -1 {
		s = m.G0
		d = s - 16
		m.G0 = d
		if c != -1 {
			k = m.G1
			Fn217(m, k+205496, 125, k+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			t = m.G2
			j = 8
			e = m.G1
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(t+j)<<32 | base.I64_extend_i32_u(e+525876)
			Fn217(m, e+3861, d+j, e+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		f = m.G1
		*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[0]))) = c + 1
		o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[1]))))
		if o == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn2610(m, b+4, l0+8)
		a = m.M
		g = *(*int32)(unsafe.Add(a, uint32(b)+8))
		p = *(*int32)(unsafe.Add(a, uint32(b)+12))
		h = m.Env.PyUnicode_FromStringAndSize(m, g, p)
		a = m.M
		if h == 0 {
			u = m.G1
			Fn167(m, u+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(b)+4))
			if q < 1 {
			} else {
				m.Env.Free(m, g)
				a = m.M
			}
			i = m.G1
			r = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
			*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = r + -1
			m.G0 = b + 16
			return h
		}
	}
}
func Fn2640(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var i, b, c, g, d, a, e, f, h int32
	i = m.G0
	b = i - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 2000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 1025 {
		goto f
	}
	if 1073741823 < uint32(c) {
		goto a
	}
	e = a << 2
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = m.Env.Malloc(m, e)
	if f == 0 {
		goto g
	}
	Fn2641(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65), l2)
	m.Env.Free(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn194(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G1
	Fn217(m, h+202154, 35, h+521508)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2641(m, l0, l1, b, 1024, base.B2i32(uint32(l1) < 65), l2)
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn2647(m *base.Module, l0 int32, l1 int32) {
	var i, b, c, g, d, a, e, f, h int32
	i = m.G0
	b = i - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 2000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 1025 {
		goto f
	}
	if 1073741823 < uint32(c) {
		goto a
	}
	e = a << 2
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = m.Env.Malloc(m, e)
	if f == 0 {
		goto g
	}
	Fn2648(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	m.Env.Free(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn194(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G1
	Fn217(m, h+202154, 35, h+521508)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2648(m, l0, l1, b, 1024, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn2655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, c, e, i, b, o, p, q, r, d, j, k, f, g, h int32
	var l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	e = 1
	i = 4
	l = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(l)>>32)) == 0 {
		goto d
	}
	f = 0
	g = e
	h = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+h))) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 16
	return
d:
	b = base.I32_wrap_i64(l)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		f = 0
		g = e
		h = i
		goto a
	}
	if l1 == 0 {
		goto e
	}
	o = m.Env.Realloc(m, l2, b)
	a = m.M
	d = o
b:
	if d != 0 {
		j = d
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	k = e
g:
	f = b
	g = k
	h = 8
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	k = 0
	goto g
e:
	if b == 0 {
		j = l4
		goto c
	}
	if uint32(l4) <= uint32(b) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	p = m.Env.Posix_memalign(m, c+12, int32(4), b)
	a = m.M
	if p != 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = q
	goto b
h:
	r = m.Env.Malloc(m, b)
	a = m.M
	d = r
	goto b
}
func Fn2662(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, d, e, f, g, h, t, i, j, k, l, c, n, u, o, p int32
	var q, r, s int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(l2) < uint32(b) {
		goto a
	}
	if b != 0 {
		goto b
	}
c:
	p = l2
	q = 0
d:
	r = p
	s = q
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = b + -1
	c = k - j
	if uint32(l) < uint32(c) {
		goto f
	}
	n = k
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = n
	if uint32(c) <= uint32(l) {
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = u + b
h:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = o
	p = c
	q = o
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + (l2 ^ -1)
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = d + l2
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = f - d
	if uint32(l2) < uint32(g) {
		goto i
	}
	h = f
j:
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	if uint32(g) <= uint32(l2) {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = t + l2
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i + 1
	r = i
	s = e
	goto e
i:
	h = e + 1
	goto j
f:
	n = j + b
	goto g
}
func Fn2686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ae, c, af, ag, ah, E, s, g, f, F, ai, n, aj, o, ak, p int32
	var t, i, u, G, v, H, I, J, K, L, N, O, P, Q, w, j int32
	var x, R, S, y, T, k, z, U, V, W, X, Y, Z, A, h, B int32
	var l, C, aa, D, d, e, al, am, q, an, b, ao, ap, aq, ar, as int32
	var at, au, av, ab int32
	var r, ac, ad int64
	ae = m.G0
	c = ae - 32
	m.G0 = c
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(af)
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(ag)
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(ah)
	if uint32(l5) < uint32(l4) {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 19
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 18
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 17
	E = c + 8
	s = c + 20
	g = l2 + l4
	f = l2 + l5
	F = 0
	if uint32(g) < uint32(f) {
		goto f
	}
	d = g
	e = F
a:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(E))) = e
	al = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if al&1 != 0 {
		goto g
	}
	ab = 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = c + 32
	return
g:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = av - g + l4
	ab = 2
	goto h
c:
	am = m.G1
	q = am + 521444
	an = m.G0
	b = an - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto i
	}
	if uint32(l3) < uint32(l5) {
		goto j
	}
	ao = m.G2
	r = base.I64_extend_i32_u(ao+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	ap = m.G1
	Fn217(m, ap+1206, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ai = *(*int32)(unsafe.Add(a, uint32(s)+8))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	aj = *(*int32)(unsafe.Add(a, uint32(s)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ak = *(*int32)(unsafe.Add(a, uint32(s)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if 3 < uint32(f-g) {
		goto l
	}
	t = 1
	i = g
m:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if n == u {
		d = i
		e = t
		goto a
	}
	if p == u {
		d = i
		e = t
		goto a
	}
	if o == u {
		d = i
		e = t
		goto a
	}
	G = i + 1
	if G != f {
		i = G
		goto m
	}
	D = f + -1
d:
	d = D
	e = 0
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	H = p * 16843009
	I = v ^ H
	J = -2139062144
	if (16843008-I|I)&J != J {
		goto e
	}
	K = o * 16843009
	L = v ^ K
	N = -2139062144
	if (16843008-L|L)&N != N {
		goto e
	}
	O = n * 16843009
	P = v ^ O
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		goto n
	}
e:
	w = 1
	j = g
o:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if n == x {
		d = j
		e = w
		goto a
	}
	if p == x {
		d = j
		e = w
		goto a
	}
	if o == x {
		d = j
		e = w
		goto a
	}
	R = j + 1
	if R != f {
		j = R
		goto o
	}
	D = f + -1
	goto d
n:
	S = -4
	y = g&S + 4
	T = f + S
	if uint32(T) < uint32(y) {
		h = y
		goto b
	}
	k = y
p:
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	U = z ^ H
	V = -2139062144
	if (16843008-U|U)&V != V {
		h = k
		goto b
	}
	W = z ^ K
	X = -2139062144
	if (16843008-W|W)&X != X {
		h = k
		goto b
	}
	Y = z ^ O
	Z = -2139062144
	if (16843008-Y|Y)&Z != Z {
		h = k
		goto b
	}
	A = k + 4
	if uint32(A) <= uint32(T) {
		k = A
		goto p
	}
	h = A
b:
	if !(uint32(h) < uint32(f)) {
		d = h
		e = F
		goto a
	}
	B = 1
	l = h
q:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if n == C {
		d = l
		e = B
		goto a
	}
	if p == C {
		d = l
		e = B
		goto a
	}
	if o == C {
		d = l
		e = B
		goto a
	}
	aa = l + 1
	if aa != f {
		l = aa
		goto q
	}
	D = f + -1
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	au = m.G1
	Fn217(m, au+1881, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	as = m.G2
	ad = base.I64_extend_i32_u(as+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad | base.I64_extend_i32_u(b+8)
	at = m.G1
	Fn217(m, at+1881, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	aq = m.G2
	ac = base.I64_extend_i32_u(aq+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac | base.I64_extend_i32_u(b+8)
	ar = m.G1
	Fn217(m, ar+1824, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2687(m *base.Module, l0 int32) {
	a := m.M
	var d, f, e, g, h, i, b, j, n, o, k, p, c, l, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f + -1
	if f != 1 {
	} else {
		Fn2670(m, d)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g + -1
	if g != 1 {
	} else {
		Fn2670(m, e)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
	} else {
		b = h
		j = i
		for {
			n = *(*int32)(unsafe.Add(a, uint32(b)))
			if n == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(b+4)))
				m.Env.Free(m, o)
				a = m.M
			}
			k = j + -1
			if k != 0 {
				b = b + 12
				j = k
				continue
			}
			break
			break
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
	} else {
		m.Env.Free(m, h)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = l + -1
		if l != 1 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			Fn1417(m, c, q)
			a = m.M
		}
	}
	return
}
func Fn2689(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var i, f, d, b, c, a, g, h, j int32
	i = m.G0
	f = 16
	d = i - f
	m.G0 = d
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	*(*int32)(unsafe.Add(e, uint32(d)+12)) = b + 36
	c = m.G2
	a = m.G1
	g = 8
	h = 5
	j = Fn938(m, l1, a+209355, g, a+462150, 4, b+40, c+330, a+209363, h, b+g, c+331, a+209368, h, b+20, c+332, a+208865, 11, b+32, c+39, a+209373, 19, d+12, c+113)
	e = m.M
	m.G0 = d + f
	return j
}
func Fn2739(m *base.Module, l0 int32) {
	a := m.M
	var f, k, v, g, h, j, l, w, i, e, n, x, y, z, o, b int32
	var A, B, C, D, p, c, E, F, q, G, H, r, d, I, J int32
	var s, t, u int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if uint32(k) <= uint32(f) {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	g = *(*int32)(unsafe.Add(a, uint32(v+f*20)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if uint32(h) <= uint32(g) {
		q = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	l = j + g*9
	w = *(*int32)(unsafe.Add(a, uint32(l)+1))
	if w != 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+1)) = f
e:
	i = g
c:
	if uint32(h) <= uint32(i) {
		goto f
	}
	e = *(*int32)(unsafe.Add(a, uint32(j+i*9)+5))
	if e == 0 {
		goto a
	}
	if uint32(h) <= uint32(e) {
		q = e
		goto b
	}
	n = j + e*9
	x = *(*int32)(unsafe.Add(a, uint32(n)+1))
	if x != 1 {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+1)) = f
	i = e
	goto c
b:
	G = m.G1
	H = m.G0
	r = 32
	d = H - r
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	I = m.G2
	u = base.I64_extend_i32_u(I+r) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = u | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = u | base.I64_extend_i32_u(d+12)
	J = m.G1
	Fn217(m, J+1375, d+16, G+520344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	C = m.G1
	D = m.G0
	p = 32
	c = D - p
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	E = m.G2
	t = base.I64_extend_i32_u(E+p) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t | base.I64_extend_i32_u(c+12)
	F = m.G1
	Fn217(m, F+1375, c+16, C+520984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G1
	z = m.G0
	o = 32
	b = z - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	A = m.G2
	s = base.I64_extend_i32_u(A+o) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+12)
	B = m.G1
	Fn217(m, B+1375, b+16, y+520968)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2745(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, d, q, e, r, s, c, g, k, t, l, h, u, v, w, x int32
	var y, f, i, j, z, b, n, A int32
	var o int64
	p = m.G0
	d = p - 16
	m.G0 = d
	if 2147483646 < uint32(l2) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != r {
		goto a
	}
	s = m.G0
	c = s - 16
	m.G0 = c
	g = 4
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = k << 1
	if uint32(g) < uint32(l) {
		goto c
	}
	h = g
d:
	Fn2655(m, c+g, k, t, h, 4, 20)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, v, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(l2)
	i = m.G1
	j = 8
	z = m.G0
	b = z - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 68933
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 520600
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + j
	n = m.G2
	o = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n+28)<<(uint(o)%64) | base.I64_extend_i32_u(b+j)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(n+j)<<(uint(o)%64) | base.I64_extend_i32_u(b)
	A = m.G1
	Fn217(m, A+3518, b+16, i+520616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + 1
	y = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = y + e*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.G0 = d + 16
	return
c:
	h = l
	goto d
e:
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = x
	m.G0 = c + 16
	goto a
}
func Fn2755(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, c, w, d, x, e, l, y, n, o, p, f, g, z, h, A int32
	var q, r, B, i, s, t, b, C, D, u, j, k int32
	v = m.G1
	c = v + 81068
	w = base.B2i32(8071 < uint32(l0))
	if 8071 < uint32(l0) {
		goto c
	}
	d = 1
d:
	x = *(*int32)(unsafe.Add(a, uint32(c+d<<2)))
	if uint32(l0) < uint32(x&2097151) {
		goto e
	}
	e = d
f:
	l = 2
	y = *(*int32)(unsafe.Add(a, uint32(c+e<<(uint(l)%32))))
	n = 11
	o = y << (uint(n) % 32)
	p = l0 << (uint(n) % 32)
	f = e + base.B2i32(uint32(o) < uint32(p)) + base.B2i32(o == p)
	g = c + f<<(uint(l)%32)
	z = *(*int32)(unsafe.Add(a, uint32(g)))
	h = int32(uint32(z) >> 21)
	if 1 < uint32(f) {
		r = 21
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = int32(uint32(A) >> 21)
	if f != 0 {
		r = q
		goto a
	}
	i = q
	s = 0
g:
	if i+(h^-1) == 0 {
		k = h
		goto b
	}
	t = 0
	b = h
h:
	C = m.G1
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+74568+b))))
	u = t + D
	if uint32(l0-s) < uint32(u) {
		k = b
		goto b
	}
	j = b + 1
	if i+-1 != j {
		t = u
		b = j
		goto h
	}
	k = j
b:
	return k & 1
c:
	d = 2
	goto d
e:
	e = w
	goto f
a:
	B = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	i = r
	s = B & 2097151
	goto g
}
func Fn2824(m *base.Module, l0 int32) {
	f := m.M
	var as, g, at, au int32
	var n, a, b, c, o, p, q, r, s, t, u, v, d, w, x, y int64
	var z, A, B, C, h, e, D, E, F, G, H, I, J, K, i, L int64
	var N, O, P, Q, R, S, T, j, U, V, W, X, Y, Z, aa, ab int64
	var k, ac, ad, ae, af, ag, ah, ai, aj, l, ak, al, am, an, ao, ap int64
	var aq, ar int64
	as = m.G0
	g = as - 16
	m.G0 = g
	n = base.I64_extend_i32_u(g + 8)
	a = 3193202383
	b = 32
	c = 887688300
	o = base.I64_rotl(n*a, b) ^ n*c
	at = m.G2
	p = base.I64_extend_i32_u(base.I32_wrap_i64(o) ^ (at + 296))
	q = int64(uint64(o) >> (uint(b) % 64))
	r = p*c ^ q*a ^ base.I64_rotl(p*a^q*c, b)
	au = m.G1
	s = base.I64_extend_i32_u(base.I32_wrap_i64(r) ^ (au + 604752))
	t = int64(uint64(r) >> (uint(b) % 64))
	u = s*c ^ t*a ^ base.I64_rotl(s*a^t*c, b)
	v = int64(uint64(u) >> (uint(b) % 64))
	d = 4294967295
	w = u & d
	x = v*a ^ w*c ^ base.I64_rotl(v*c^w*a, b)
	y = int64(uint64(x) >> (uint(b) % 64))
	z = x & d
	A = y*a ^ z*c ^ base.I64_rotl(y*c^z*a, b)
	B = int64(uint64(A) >> (uint(b) % 64))
	C = A & d
	h = B*a ^ C*c ^ base.I64_rotl(B*c^C*a, b)
	e = -9223372034707292159
	*(*int64)(unsafe.Add(f, uint32(l0))) = h | e
	D = int64(uint64(h) >> (uint(b) % 64))
	E = h & d
	F = D*a ^ E*c ^ base.I64_rotl(D*c^E*a, b)
	G = int64(uint64(F) >> (uint(b) % 64))
	H = F & d
	I = G*a ^ H*c ^ base.I64_rotl(G*c^H*a, b)
	J = int64(uint64(I) >> (uint(b) % 64))
	K = I & d
	i = J*a ^ K*c ^ base.I64_rotl(J*c^K*a, b)
	*(*int64)(unsafe.Add(f, uint32(l0)+8)) = i | e
	L = int64(uint64(i) >> (uint(b) % 64))
	N = i & d
	O = L*a ^ N*c ^ base.I64_rotl(L*c^N*a, b)
	P = int64(uint64(O) >> (uint(b) % 64))
	Q = O & d
	R = P*a ^ Q*c ^ base.I64_rotl(P*c^Q*a, b)
	S = int64(uint64(R) >> (uint(b) % 64))
	T = R & d
	j = S*a ^ T*c ^ base.I64_rotl(S*c^T*a, b)
	*(*int64)(unsafe.Add(f, uint32(l0)+16)) = j | e
	U = int64(uint64(j) >> (uint(b) % 64))
	V = j & d
	W = U*a ^ V*c ^ base.I64_rotl(U*c^V*a, b)
	X = int64(uint64(W) >> (uint(b) % 64))
	Y = W & d
	Z = X*a ^ Y*c ^ base.I64_rotl(X*c^Y*a, b)
	aa = int64(uint64(Z) >> (uint(b) % 64))
	ab = Z & d
	k = aa*a ^ ab*c ^ base.I64_rotl(aa*c^ab*a, b)
	*(*int64)(unsafe.Add(f, uint32(l0)+24)) = k | e
	ac = int64(uint64(k) >> (uint(b) % 64))
	ad = k & d
	ae = ac*a ^ ad*c ^ base.I64_rotl(ac*c^ad*a, b)
	af = int64(uint64(ae) >> (uint(b) % 64))
	ag = ae & d
	ah = af*a ^ ag*c ^ base.I64_rotl(af*c^ag*a, b)
	ai = int64(uint64(ah) >> (uint(b) % 64))
	aj = ah & d
	l = ai*a ^ aj*c ^ base.I64_rotl(ai*c^aj*a, b)
	*(*int64)(unsafe.Add(f, uint32(l0)+32)) = l | e
	ak = int64(uint64(l) >> (uint(b) % 64))
	al = l & d
	am = ak*a ^ al*c ^ base.I64_rotl(ak*c^al*a, b)
	an = int64(uint64(am) >> (uint(b) % 64))
	ao = am & d
	ap = an*a ^ ao*c ^ base.I64_rotl(an*c^ao*a, b)
	aq = int64(uint64(ap) >> (uint(b) % 64))
	ar = ap & d
	*(*int64)(unsafe.Add(f, uint32(l0)+40)) = aq*a ^ ar*c ^ base.I64_rotl(aq*c^ar*a, b) | e
	m.G0 = g + 16
	return
}
func Fn2830(m *base.Module, l0 int32, l1 int32) {
	var i, b, c, g, d, a, e, f, h int32
	i = m.G0
	b = i - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 2000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 1025 {
		goto f
	}
	if 1073741823 < uint32(c) {
		goto a
	}
	e = a << 2
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = m.Env.Malloc(m, e)
	if f == 0 {
		goto g
	}
	Fn2831(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	m.Env.Free(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn194(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G1
	Fn217(m, h+202154, 35, h+521508)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2831(m, l0, l1, b, 1024, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn2836(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, B, k, C, l, D, E, F, G, H, I, J, n, o, e int32
	var K, f, L, p, N, h, q, r, s, t, O, P, i, Q, u, v int32
	var R, w, j, S, T, x, c, U, d, V, W, y, z, A int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(g) < 4278190080 {
		goto d
	}
	b = g & 16777215
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if B != 0 {
		goto e
	}
	k = 65535
f:
	if uint32(b) <= uint32(k) {
		goto g
	}
	if uint32(b) < 1114112 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = C + -1
b:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if uint32(d) < uint32(W) {
		goto i
	}
	y = l1
j:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z&-256 == 55296 {
		goto k
	}
	A = 0
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A | b
d:
	return
h:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(H) <= uint32(b) {
		goto m
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	if I != 0 {
		goto n
	}
	n = 1020
o:
	o = int32(uint32(b)>>14) + n
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(o) < uint32(e) {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = K + -1
a:
	d = c
	goto b
g:
	l = int32(uint32(b) >> 6)
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l) < uint32(D) {
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = E + -1
	goto b
e:
	k = 4095
	goto f
q:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F+l<<1))))
	d = g&63 + G
	goto b
m:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = U + -2
	goto b
c:
	c = x + b&15
	goto a
r:
	j = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(f+i<<(uint(j)%32)))))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(f+v<<(uint(j)%32)))))
	x = S<<(uint(u<<(uint(j)%32)+2)%32)&196608 | T
	goto c
s:
	w = m.G1
	Fn296(m, w+201183, 93, w+523624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if uint32(J) <= uint32(b) {
		goto s
	}
	n = 64
	goto o
p:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(f+o<<1))))
	p = int32(uint32(b)>>9)&31 + L
	if !(uint32(p) < uint32(e)) {
		N = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		c = N + -1
		goto a
	}
	h = int32(uint32(b) >> 4)
	q = h & 31
	r = int32(*(*int16)(unsafe.Add(a, uint32(f+p<<1))))
	s = r & 65535
	if r < 0 {
		goto t
	}
	t = q + s
	if uint32(t) < uint32(e) {
		goto u
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = O + -1
	goto a
t:
	i = int32(uint32(q)>>3) | h&24 + s&32767
	if uint32(i) < uint32(e) {
		goto v
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = Q + -1
	goto a
u:
	P = int32(*(*uint16)(unsafe.Add(a, uint32(f+t<<1))))
	x = P
	goto c
v:
	u = h & 7
	v = u + i + 1
	if uint32(v) < uint32(e) {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	c = R + -1
	goto a
i:
	y = V + d<<2
	goto j
k:
	A = z << 24
	goto l
}
func Fn2838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, A, j, B, C, D, k, l, c, E, d, F, n, G, f, o int32
	var p, q, r, H, I, g, J, s, t, K, u, h, L, N, v, b int32
	var w, O, P, Q, R, S, e, T, U, x, y, V, W, z int32
	i = l2 + -65438
	if 1 < uint32(i) {
		goto d
	}
	if l1&1 != 0 {
		goto e
	}
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if A != 0 {
		goto f
	}
	j = 65535
g:
	if uint32(l2) <= uint32(j) {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if uint32(B) <= uint32(l2) {
		goto i
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if C != 0 {
		goto j
	}
	k = 1020
k:
	l = int32(uint32(l2)>>14) + k
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(l) < uint32(c) {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = E + -1
a:
	e = b
b:
	T = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(e) < uint32(U) {
		goto m
	}
	x = l3
n:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
e:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55304
	if i != 0 {
		goto p
	}
	z = 12441
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	return
i:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = S + -2
	goto b
h:
	w = int32(uint32(l2) >> 6)
	O = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(w) < uint32(O) {
		goto r
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = P + -1
	goto b
f:
	j = 4095
	goto g
c:
	b = v + l2&15
	goto a
s:
	h = 1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+g<<(uint(h)%32)))))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+t<<(uint(h)%32)))))
	v = L<<(uint(s<<(uint(h)%32)+2)%32)&196608 | N
	goto c
t:
	u = m.G1
	Fn296(m, u+201183, 93, u+523624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if uint32(D) <= uint32(l2) {
		goto t
	}
	k = 64
	goto k
l:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+l<<1))))
	n = int32(uint32(l2)>>9)&31 + F
	if !(uint32(n) < uint32(c)) {
		G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
		b = G + -1
		goto a
	}
	f = int32(uint32(l2) >> 4)
	o = f & 31
	p = int32(*(*int16)(unsafe.Add(a, uint32(d+n<<1))))
	q = p & 65535
	if p < 0 {
		goto u
	}
	r = o + q
	if uint32(r) < uint32(c) {
		goto v
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = H + -1
	goto a
u:
	g = int32(uint32(o)>>3) | f&24 + q&32767
	if uint32(g) < uint32(c) {
		goto w
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = J + -1
	goto a
v:
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+r<<1))))
	v = I
	goto c
w:
	s = f & 7
	t = s + g + 1
	if uint32(t) < uint32(c) {
		goto s
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = K + -1
	goto a
r:
	Q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(Q+w<<1))))
	e = l2&63 + R
	goto b
o:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	return
m:
	x = T + e<<2
	goto n
p:
	z = 12442
	goto q
}
func Fn2839(m *base.Module, l0 int32, l1 int32) {
	var i, b, c, g, d, a, e, f, h int32
	i = m.G0
	b = i - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 1000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 513 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto a
	}
	e = a << 3
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = m.Env.Malloc(m, e)
	if f == 0 {
		goto g
	}
	Fn2840(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	m.Env.Free(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn194(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G1
	Fn217(m, h+202154, 35, h+521508)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2840(m, l0, l1, b, 512, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn2846(m *base.Module, l0 int32, l1 int32) {
	var i, b, c, g, d, a, e, f, h int32
	i = m.G0
	b = i - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 1000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 513 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto a
	}
	e = a << 3
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = m.Env.Malloc(m, e)
	if f == 0 {
		goto g
	}
	Fn2847(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	m.Env.Free(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn194(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G1
	Fn217(m, h+202154, 35, h+521508)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2847(m, l0, l1, b, 512, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn2872(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, A, j, k, B, C, D, E, F, G, H, l, n, c, I, d int32
	var J, o, K, f, p, q, r, s, L, N, g, O, t, u, P, v int32
	var h, Q, R, w, b, S, e, T, U, x, y, V, W, z int32
	i = l2 + -65438
	if 1 < uint32(i) {
		goto d
	}
	if l1&1 != 0 {
		goto e
	}
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if A != 0 {
		goto f
	}
	j = 65535
g:
	if uint32(j) < uint32(l2) {
		goto h
	}
	k = int32(uint32(l2) >> 6)
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) < uint32(B) {
		goto i
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = C + -1
b:
	T = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	U = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(e) < uint32(U) {
		goto j
	}
	x = l3
k:
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
e:
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55304
	if i != 0 {
		goto m
	}
	z = 12441
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = z
	return
h:
	F = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if uint32(F) <= uint32(l2) {
		goto o
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if G != 0 {
		goto p
	}
	l = 1020
q:
	n = int32(uint32(l2)>>14) + l
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(n) < uint32(c) {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = I + -1
a:
	e = b
	goto b
f:
	j = 4095
	goto g
i:
	D = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(D+k<<1))))
	e = l2&63 + E
	goto b
o:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = S + -2
	goto b
c:
	b = w + l2&15
	goto a
s:
	h = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+g<<(uint(h)%32)))))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(d+u<<(uint(h)%32)))))
	w = Q<<(uint(t<<(uint(h)%32)+2)%32)&196608 | R
	goto c
t:
	v = m.G1
	Fn296(m, v+201183, 93, v+523624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	H = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if uint32(H) <= uint32(l2) {
		goto t
	}
	l = 64
	goto q
r:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d+n<<1))))
	o = int32(uint32(l2)>>9)&31 + J
	if !(uint32(o) < uint32(c)) {
		K = *(*int32)(unsafe.Add(a, uint32(l3)+20))
		b = K + -1
		goto a
	}
	f = int32(uint32(l2) >> 4)
	p = f & 31
	q = int32(*(*int16)(unsafe.Add(a, uint32(d+o<<1))))
	r = q & 65535
	if q < 0 {
		goto u
	}
	s = p + r
	if uint32(s) < uint32(c) {
		goto v
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = L + -1
	goto a
u:
	g = int32(uint32(p)>>3) | f&24 + r&32767
	if uint32(g) < uint32(c) {
		goto w
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = O + -1
	goto a
v:
	N = int32(*(*uint16)(unsafe.Add(a, uint32(d+s<<1))))
	w = N
	goto c
w:
	t = f & 7
	u = t + g + 1
	if uint32(u) < uint32(c) {
		goto s
	}
	P = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = P + -1
	goto a
l:
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	return
j:
	x = T + e<<2
	goto k
m:
	z = 12442
	goto n
}
func Fn2886(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var e, a, f, g, h, i, j, k, l, n, o, p, q, c int32
	var d int64
	e = m.G0
	a = e - 32
	m.G0 = a
	f = *(*int32)(unsafe.Add(b, uint32(l0)))
	if f != -1 {
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
		l = m.G2
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = base.I64_extend_i32_u(l+344)<<32 | base.I64_extend_i32_u(a+12)
		n = m.G1
		o = *(*int32)(unsafe.Add(b, uint32(l1)))
		p = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		q = Fn306(m, o, p, n+3861, a+16)
		b = m.M
		c = q
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l0 + 4
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 5
		g = m.G2
		d = base.I64_extend_i32_u(g+343) << 32
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = d | base.I64_extend_i32_u(a+12)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = d | base.I64_extend_i32_u(a+8)
		h = m.G1
		i = *(*int32)(unsafe.Add(b, uint32(l1)))
		j = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		k = Fn306(m, i, j, h+1979, a+16)
		b = m.M
		c = k
	}
	m.G0 = a + 32
	return c
}
func Fn2894(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var r, c, d, s, f, t, u, g, b, v, w int32
	var x, h, i, e, j, y, k, l, n, o, p, q int64
	r = m.G0
	c = r - 32
	m.G0 = c
	d = base.I32_wrap_i64(l1) + 342
	if 650 < uint32(d) {
		t = m.G1
		u = m.G0
		g = 32
		b = u - g
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 651
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		v = m.G2
		q = base.I64_extend_i32_u(v+g) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+12)
		w = m.G1
		Fn217(m, w+1375, b+16, t+595100)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		s = m.G1
		f = s + 463600 + d<<4
		x = *(*int64)(unsafe.Add(a, uint32(f)))
		h = 0
		m.Env.X__multi3(m, c+16, x, h, l2, h)
		a = m.M
		i = *(*int64)(unsafe.Add(a, uint32(c)+16))
		e = *(*int64)(unsafe.Add(a, uint32(c)+24))
		j = 511
		if e&j != j {
			o = i
			p = e
		} else {
			y = *(*int64)(unsafe.Add(a, uint32(f)+8))
			k = 0
			m.Env.X__multi3(m, c, y, k, l2, k)
			a = m.M
			l = *(*int64)(unsafe.Add(a, uint32(c)+8))
			n = l + i
			o = n
			p = base.I64_extend_i32_u(base.B2i32(uint64(n) < uint64(l))) + e
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
		*(*int64)(unsafe.Add(a, uint32(l0))) = o
		m.G0 = c + 32
		return
	}
}
func Fn2931(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, e, f, g, h, i, j, d, n, b, o, k int32
	l = m.G0
	c = l - 16
	m.G0 = c
	e = m.Env.PyDict_SetItem(m, l0, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	if e == -1 {
		j = 12
		d = m.G1
		n = m.G0
		b = n - 16
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 460024
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + j
		o = m.G1
		k = o + 595256
		Fn784(m, 1, b+8, k, b+j, k, d+202531, 43, d+523876)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(l2))) = g
			if g != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l2)
				a = m.M
			}
		}
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = i
			if i != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l1)
				a = m.M
			}
		}
		m.G0 = c + 16
		return
	}
}
func Fn2953(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, i, f, j, d, g, k, h, l, n, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if i != 0 {
		goto b
	}
	f = m.Env.PyUnicode_FromStringAndSize(m, c, b)
	a = m.M
	if f != 0 {
		e = f
		goto a
	}
	j = m.G1
	Fn167(m, j+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return e
b:
	if uint32(b) < 2 {
		goto c
	}
	d = m.Env.PyUnicode_New(m, b, int32(127))
	a = m.M
	if d == 0 {
		goto d
	}
	g = m.Env.PyUnicode_DATA(m, d)
	a = m.M
	if b == 0 {
		goto e
	}
	base.MemoryCopy(m, g, c, b)
e:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(g+b))) = uint8(k)
	e = d
	goto a
d:
	n = m.G1
	Fn167(m, n+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = m.Env.PyUnicode_FromStringAndSize(m, c, b)
	a = m.M
	if h != 0 {
		e = h
		goto a
	}
	l = m.G1
	Fn167(m, l+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var I, g, h, A, t, d, k, l, n, B, J, K, u, L, N, v int32
	var C, D, O, o, w, E, P, x, Q, y, R, z, i, p, S, F int32
	var j, T, f, U, q, V, r, W, b, X, Y, Z, aa, ab, ac, ad int32
	var e, c, s, G, H, ae int64
	I = m.G0
	g = I - 16
	m.G0 = g
	if l3 != 0 {
		goto i
	}
	h = g + 4
	if l2 == 0 {
		goto g
	}
	A = l2 + -7
	if uint32(l2) < uint32(A) {
		goto j
	}
	t = A
k:
	d = 0
l:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	l = base.I32_extend8_s(k)
	if l < 0 {
		goto m
	}
	if ((l1+3)&-4-l1-d)&3 != 0 {
		goto n
	}
	if uint32(t) <= uint32(d) {
		i = d
		goto h
	}
	n = d
o:
	B = l1 + n
	J = *(*int32)(unsafe.Add(a, uint32(B+4)))
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	if (J|K)&-2139062144 != 0 {
		i = n
		goto h
	}
	u = n + 8
	if uint32(u) < uint32(t) {
		n = u
		goto o
	}
	i = u
h:
	if uint32(l2) <= uint32(i) {
		j = i
		goto b
	}
	p = i
p:
	S = int32(*(*int8)(unsafe.Add(a, uint32(l1+p))))
	if S < 0 {
		j = p
		goto b
	}
	F = p + 1
	if l2 != F {
		p = F
		goto p
	}
g:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
q:
	T = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if T == 0 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if U == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 15
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f + l4
d:
	m.G0 = g + 16
	return
r:
	ae = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto d
j:
	t = 0
	goto k
b:
	if uint32(j) < uint32(l2) {
		d = j
		goto l
	}
	goto g
n:
	j = d + 1
	goto b
m:
	e = 1103806595072
	L = m.G1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+76402+k))))
	switch N + -2 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
		c = e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = c | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto q
e:
	j = z + 1
	goto b
c:
	y = d + 2
	if uint32(l2) <= uint32(y) {
		c = 0
		goto a
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(l1+y))))
	if R <= -65 {
		z = y
		goto e
	}
	c = 2203318222848
	goto a
w:
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1+D))))
	switch k + -240 {
	case 0:
		goto x
	default:
	case 4:
		goto y
	}
	if 2 < uint32((l+15)&255) {
		c = e
		goto a
	}
	if w < -64 {
		goto f
	}
	c = e
	goto a
z:
	o = int32(*(*int8)(unsafe.Add(a, uint32(l1+C))))
	switch k + -224 {
	case 0:
		goto A
	default:
	case 13:
		goto B
	}
	if uint32((l+31)&255) < 12 {
		goto C
	}
	if l&-2 != -18 {
		c = e
		goto a
	}
	if o < -64 {
		goto c
	}
	c = e
	goto a
D:
	O = int32(*(*int8)(unsafe.Add(a, uint32(l1+v))))
	if -65 < O {
		c = e
		goto a
	}
	z = v
	goto e
v:
	D = d + 1
	if uint32(D) < uint32(l2) {
		goto w
	}
	c = 0
	goto a
u:
	C = d + 1
	if uint32(C) < uint32(l2) {
		goto z
	}
	c = 0
	goto a
t:
	v = d + 1
	if uint32(v) < uint32(l2) {
		goto D
	}
	c = 0
	goto a
B:
	if -97 < o {
		c = e
		goto a
	}
	goto c
A:
	if o&-32 == -96 {
		goto c
	}
	c = e
	goto a
C:
	if o < -64 {
		goto c
	}
	c = e
	goto a
f:
	E = d + 2
	if uint32(E) < uint32(l2) {
		goto E
	}
	c = 0
	goto a
y:
	if -113 < w {
		c = e
		goto a
	}
	goto f
x:
	if uint32((w+112)&255) < 48 {
		goto f
	}
	c = e
	goto a
E:
	P = int32(*(*int8)(unsafe.Add(a, uint32(l1+E))))
	if !(P <= -65) {
		c = 2203318222848
		goto a
	}
	x = d + 3
	if uint32(l2) <= uint32(x) {
		c = 0
		goto a
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l1+x))))
	if Q < -64 {
		z = x
		goto e
	}
	c = 3302829850624
	goto a
s:
	if !(uint32(l2) < uint32(f)) {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		goto d
	}
	q = 0
	V = m.G1
	r = V + 524196
	W = m.G0
	b = W - 32
	m.G0 = b
	if uint32(l2) < uint32(q) {
		goto F
	}
	if uint32(l2) < uint32(f) {
		goto G
	}
	X = m.G2
	s = base.I64_extend_i32_u(X+32) << 32
	if uint32(q) <= uint32(f) {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Y = m.G1
	Fn217(m, Y+1206, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	ad = m.G1
	Fn217(m, ad+1881, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	ab = m.G2
	H = base.I64_extend_i32_u(ab+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	ac = m.G1
	Fn217(m, ac+1881, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
F:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	Z = m.G2
	G = base.I64_extend_i32_u(Z+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G | base.I64_extend_i32_u(b+8)
	aa = m.G1
	Fn217(m, aa+1824, b+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2974(m *base.Module, l0 int32) {
	h := m.M
	var V, W, O, P, Y, af, Z, ag, X, ah, ai, aj, aa, ak, Q, al int32
	var am, R int32
	var n, L, N, a, b, c, d, e, f, g, o, y, p, S, ab, q int64
	var z, ac, r, A, i, T, B, U, ad, s, C, ae, t, D, j, E int64
	var u, F, v, G, k, H, w, I, x, J, l, K int64
	V = m.Env.Malloc(m, int32(262144))
	h = m.M
	if V == 0 {
		Fn194(m, 8, 262144)
		h = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		W = 0
		for {
			O = V + W
			P = 0
			*(*int32)(unsafe.Add(h, uint32(O+56))) = P
			*(*int32)(unsafe.Add(h, uint32(O+40))) = P
			*(*int32)(unsafe.Add(h, uint32(O+24))) = P
			*(*int32)(unsafe.Add(h, uint32(O+8))) = P
			Y = W + 64
			if Y != 262144 {
				W = Y
				continue
			}
			break
			break
		}
		af = m.G1
		Z = *(*int32)(unsafe.Add(h, uint32(af)+uint32(_consts[8])))
		if Z != 0 {
			X = Z
		} else {
			ag = Fn267(m)
			h = m.M
			X = ag
		}
		ah = m.G1
		ai = *(*int32)(unsafe.Add(h, uint32(X)+4))
		aj = *(*int32)(unsafe.Add(h, uint32(X)))
		aa = *(*int32)(unsafe.Add(h, uint32(ah)+uint32(_consts[82])))
		if aa != 0 {
			Q = aa
		} else {
			ak = Fn268(m)
			h = m.M
			Q = ak
		}
		al = *(*int32)(unsafe.Add(h, uint32(ai)+12))
		am = m.T0[al].(func(*base.Module, int32) int32)(m, aj)
		h = m.M
		n = *(*int64)(unsafe.Add(h, uint32(Q)))
		L = *(*int64)(unsafe.Add(h, uint32(Q+8)))
		R = Q + 32
		N = L ^ base.I64_extend_i32_u(am)
		a = 56
		b = 65280
		c = 40
		d = 16711680
		e = 24
		f = 4278190080
		g = 8
		o = -6364136223846793006
		y = (N<<(uint(a)%64) | N&b<<(uint(c)%64) | (N&d<<(uint(e)%64) | N&f<<(uint(g)%64)) | (int64(uint64(L)>>(uint(g)%64))&f | int64(uint64(L)>>(uint(e)%64))&d | (int64(uint64(L)>>(uint(c)%64))&b | int64(uint64(L)>>(uint(a)%64))))) * o
		p = 3278503208170049880
		S = y<<(uint(a)%64) | y&b<<(uint(c)%64) | (y&d<<(uint(e)%64) | y&f<<(uint(g)%64)) | (int64(uint64(y)>>(uint(g)%64))&f | int64(uint64(y)>>(uint(e)%64))&d | (int64(uint64(y)>>(uint(c)%64))&b | int64(uint64(y)>>(uint(a)%64)))) ^ N*p
		ab = *(*int64)(unsafe.Add(h, uint32(R)+24))
		q = S ^ ab
		z = (q<<(uint(a)%64) | q&b<<(uint(c)%64) | (q&d<<(uint(e)%64) | q&f<<(uint(g)%64)) | (int64(uint64(q)>>(uint(g)%64))&f | int64(uint64(q)>>(uint(e)%64))&d | (int64(uint64(q)>>(uint(c)%64))&b | int64(uint64(q)>>(uint(a)%64))))) * o
		ac = *(*int64)(unsafe.Add(h, uint32(R)))
		r = q*p ^ (z<<(uint(a)%64) | z&b<<(uint(c)%64) | (z&d<<(uint(e)%64) | z&f<<(uint(g)%64)) | (int64(uint64(z)>>(uint(g)%64))&f | int64(uint64(z)>>(uint(e)%64))&d | (int64(uint64(z)>>(uint(c)%64))&b | int64(uint64(z)>>(uint(a)%64))))) ^ ac
		A = (r<<(uint(a)%64) | r&b<<(uint(c)%64) | (r&d<<(uint(e)%64) | r&f<<(uint(g)%64)) | (int64(uint64(r)>>(uint(g)%64))&f | int64(uint64(r)>>(uint(e)%64))&d | (int64(uint64(r)>>(uint(c)%64))&b | int64(uint64(r)>>(uint(a)%64))))) * o
		i = A<<(uint(a)%64) | A&b<<(uint(c)%64) | (A&d<<(uint(e)%64) | A&f<<(uint(g)%64)) | (int64(uint64(A)>>(uint(g)%64))&f | int64(uint64(A)>>(uint(e)%64))&d | (int64(uint64(A)>>(uint(c)%64))&b | int64(uint64(A)>>(uint(a)%64)))) ^ r*p
		T = n ^ -1
		B = (i<<(uint(a)%64) | i&b<<(uint(c)%64) | (i&d<<(uint(e)%64) | i&f<<(uint(g)%64)) | (int64(uint64(i)>>(uint(g)%64))&f | int64(uint64(i)>>(uint(e)%64))&d | (int64(uint64(i)>>(uint(c)%64))&b | int64(uint64(i)>>(uint(a)%64))))) * T
		U = n<<(uint(a)%64) | n&b<<(uint(c)%64) | (n&d<<(uint(e)%64) | n&f<<(uint(g)%64)) | (int64(uint64(n)>>(uint(g)%64))&f | int64(uint64(n)>>(uint(e)%64))&d | (int64(uint64(n)>>(uint(c)%64))&b | int64(uint64(n)>>(uint(a)%64))))
		*(*int64)(unsafe.Add(h, uint32(l0)+24)) = base.I64_rotl(B<<(uint(a)%64)|B&b<<(uint(c)%64)|(B&d<<(uint(e)%64)|B&f<<(uint(g)%64))|(int64(uint64(B)>>(uint(g)%64))&f|int64(uint64(B)>>(uint(e)%64))&d|(int64(uint64(B)>>(uint(c)%64))&b|int64(uint64(B)>>(uint(a)%64))))^i*U, i)
		ad = *(*int64)(unsafe.Add(h, uint32(R)+16))
		s = S ^ ad
		C = (s<<(uint(a)%64) | s&b<<(uint(c)%64) | (s&d<<(uint(e)%64) | s&f<<(uint(g)%64)) | (int64(uint64(s)>>(uint(g)%64))&f | int64(uint64(s)>>(uint(e)%64))&d | (int64(uint64(s)>>(uint(c)%64))&b | int64(uint64(s)>>(uint(a)%64))))) * o
		ae = *(*int64)(unsafe.Add(h, uint32(R)+8))
		t = s*p ^ (C<<(uint(a)%64) | C&b<<(uint(c)%64) | (C&d<<(uint(e)%64) | C&f<<(uint(g)%64)) | (int64(uint64(C)>>(uint(g)%64))&f | int64(uint64(C)>>(uint(e)%64))&d | (int64(uint64(C)>>(uint(c)%64))&b | int64(uint64(C)>>(uint(a)%64))))) ^ ae
		D = (t<<(uint(a)%64) | t&b<<(uint(c)%64) | (t&d<<(uint(e)%64) | t&f<<(uint(g)%64)) | (int64(uint64(t)>>(uint(g)%64))&f | int64(uint64(t)>>(uint(e)%64))&d | (int64(uint64(t)>>(uint(c)%64))&b | int64(uint64(t)>>(uint(a)%64))))) * o
		j = D<<(uint(a)%64) | D&b<<(uint(c)%64) | (D&d<<(uint(e)%64) | D&f<<(uint(g)%64)) | (int64(uint64(D)>>(uint(g)%64))&f | int64(uint64(D)>>(uint(e)%64))&d | (int64(uint64(D)>>(uint(c)%64))&b | int64(uint64(D)>>(uint(a)%64)))) ^ t*p
		E = (j<<(uint(a)%64) | j&b<<(uint(c)%64) | (j&d<<(uint(e)%64) | j&f<<(uint(g)%64)) | (int64(uint64(j)>>(uint(g)%64))&f | int64(uint64(j)>>(uint(e)%64))&d | (int64(uint64(j)>>(uint(c)%64))&b | int64(uint64(j)>>(uint(a)%64))))) * T
		*(*int64)(unsafe.Add(h, uint32(l0)+16)) = base.I64_rotl(E<<(uint(a)%64)|E&b<<(uint(c)%64)|(E&d<<(uint(e)%64)|E&f<<(uint(g)%64))|(int64(uint64(E)>>(uint(g)%64))&f|int64(uint64(E)>>(uint(e)%64))&d|(int64(uint64(E)>>(uint(c)%64))&b|int64(uint64(E)>>(uint(a)%64))))^j*U, j)
		u = S ^ ae
		F = (u<<(uint(a)%64) | u&b<<(uint(c)%64) | (u&d<<(uint(e)%64) | u&f<<(uint(g)%64)) | (int64(uint64(u)>>(uint(g)%64))&f | int64(uint64(u)>>(uint(e)%64))&d | (int64(uint64(u)>>(uint(c)%64))&b | int64(uint64(u)>>(uint(a)%64))))) * o
		v = ab ^ (u*p ^ (F<<(uint(a)%64) | F&b<<(uint(c)%64) | (F&d<<(uint(e)%64) | F&f<<(uint(g)%64)) | (int64(uint64(F)>>(uint(g)%64))&f | int64(uint64(F)>>(uint(e)%64))&d | (int64(uint64(F)>>(uint(c)%64))&b | int64(uint64(F)>>(uint(a)%64))))))
		G = (v<<(uint(a)%64) | v&b<<(uint(c)%64) | (v&d<<(uint(e)%64) | v&f<<(uint(g)%64)) | (int64(uint64(v)>>(uint(g)%64))&f | int64(uint64(v)>>(uint(e)%64))&d | (int64(uint64(v)>>(uint(c)%64))&b | int64(uint64(v)>>(uint(a)%64))))) * o
		k = G<<(uint(a)%64) | G&b<<(uint(c)%64) | (G&d<<(uint(e)%64) | G&f<<(uint(g)%64)) | (int64(uint64(G)>>(uint(g)%64))&f | int64(uint64(G)>>(uint(e)%64))&d | (int64(uint64(G)>>(uint(c)%64))&b | int64(uint64(G)>>(uint(a)%64)))) ^ v*p
		H = (k<<(uint(a)%64) | k&b<<(uint(c)%64) | (k&d<<(uint(e)%64) | k&f<<(uint(g)%64)) | (int64(uint64(k)>>(uint(g)%64))&f | int64(uint64(k)>>(uint(e)%64))&d | (int64(uint64(k)>>(uint(c)%64))&b | int64(uint64(k)>>(uint(a)%64))))) * T
		*(*int64)(unsafe.Add(h, uint32(l0)+8)) = base.I64_rotl(H<<(uint(a)%64)|H&b<<(uint(c)%64)|(H&d<<(uint(e)%64)|H&f<<(uint(g)%64))|(int64(uint64(H)>>(uint(g)%64))&f|int64(uint64(H)>>(uint(e)%64))&d|(int64(uint64(H)>>(uint(c)%64))&b|int64(uint64(H)>>(uint(a)%64))))^k*U, k)
		w = S ^ ac
		I = (w<<(uint(a)%64) | w&b<<(uint(c)%64) | (w&d<<(uint(e)%64) | w&f<<(uint(g)%64)) | (int64(uint64(w)>>(uint(g)%64))&f | int64(uint64(w)>>(uint(e)%64))&d | (int64(uint64(w)>>(uint(c)%64))&b | int64(uint64(w)>>(uint(a)%64))))) * o
		x = ad ^ (w*p ^ (I<<(uint(a)%64) | I&b<<(uint(c)%64) | (I&d<<(uint(e)%64) | I&f<<(uint(g)%64)) | (int64(uint64(I)>>(uint(g)%64))&f | int64(uint64(I)>>(uint(e)%64))&d | (int64(uint64(I)>>(uint(c)%64))&b | int64(uint64(I)>>(uint(a)%64))))))
		J = (x<<(uint(a)%64) | x&b<<(uint(c)%64) | (x&d<<(uint(e)%64) | x&f<<(uint(g)%64)) | (int64(uint64(x)>>(uint(g)%64))&f | int64(uint64(x)>>(uint(e)%64))&d | (int64(uint64(x)>>(uint(c)%64))&b | int64(uint64(x)>>(uint(a)%64))))) * o
		l = J<<(uint(a)%64) | J&b<<(uint(c)%64) | (J&d<<(uint(e)%64) | J&f<<(uint(g)%64)) | (int64(uint64(J)>>(uint(g)%64))&f | int64(uint64(J)>>(uint(e)%64))&d | (int64(uint64(J)>>(uint(c)%64))&b | int64(uint64(J)>>(uint(a)%64)))) ^ x*p
		K = (l<<(uint(a)%64) | l&b<<(uint(c)%64) | (l&d<<(uint(e)%64) | l&f<<(uint(g)%64)) | (int64(uint64(l)>>(uint(g)%64))&f | int64(uint64(l)>>(uint(e)%64))&d | (int64(uint64(l)>>(uint(c)%64))&b | int64(uint64(l)>>(uint(a)%64))))) * T
		*(*int64)(unsafe.Add(h, uint32(l0))) = base.I64_rotl(K<<(uint(a)%64)|K&b<<(uint(c)%64)|(K&d<<(uint(e)%64)|K&f<<(uint(g)%64))|(int64(uint64(K)>>(uint(g)%64))&f|int64(uint64(K)>>(uint(e)%64))&d|(int64(uint64(K)>>(uint(c)%64))&b|int64(uint64(K)>>(uint(a)%64))))^l*U, l)
		*(*int32)(unsafe.Add(h, uint32(l0)+32)) = V
		return
	}
}
func Fn2982(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, k, c, l, f, g, n, o, d, h, i, j, p int32
	var q, r, s, t int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if uint32(b) < 9 {
		g = l0 + 4
		if b == 8 {
			Fn2985(m, l0)
			a = m.M
			n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			d = g
			h = n
			i = o
		} else {
			d = l0 + 132
			h = b
			i = g
		}
		j = i + h<<4
		s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(j)+8)) = s
		t = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(j))) = t
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = p + 1
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != b {
		c = e
	} else {
		Fn2985(m, l0)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	f = l + c<<4
	q = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = r
	return
}
func Fn3013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var h, b, c, f, d, e, g int32
	h = m.G0
	b = h - 16
	m.G0 = b
	if uint32(l4) <= uint32(l2) {
		goto b
	}
	c = l4 << 2
	f = m.Env.Malloc(m, c)
	a = m.M
	if f == 0 {
		goto c
	}
	if c == 0 {
		goto d
	}
	base.MemoryCopy(m, f, l3, c)
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l4
	Fn3006(m, l0, b+4, l1, l2)
	a = m.M
e:
	m.G0 = b + 16
	return
f:
	Fn194(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn194(m, 4, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if l2 != 0 {
		goto g
	}
	g = 4
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	Fn3006(m, l0, b+4, l3, l4)
	a = m.M
	goto e
g:
	d = l2 << 2
	e = m.Env.Malloc(m, d)
	a = m.M
	if e == 0 {
		goto f
	}
	if d == 0 {
		g = e
		goto a
	}
	base.MemoryCopy(m, e, l1, d)
	g = e
	goto a
}
func Fn3034(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 604920
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn219(m, c+604916, b+16, c+525420)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return
}
func Fn3047(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, b, e, f, g, h, i, c, j int32
	var k, l int64
	d = m.G0
	b = d - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	k = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 4
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	Fn219(m, l0, b+32, f+525480)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+20))
		i = *(*int32)(unsafe.Add(a, uint32(b)+24))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 48
	return
}
func Fn3056(m *base.Module, l0 int32) {
	a := m.M
	var i, b, j, d, k, e, l, f, n, c, g, h int32
	i = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	if 0 < j {
		goto d
	}
	Fn224(m, b)
	a = m.M
a:
	l = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[0])))
	if 0 < n {
		c = f
		goto b
	}
	Fn224(m, f)
	a = m.M
c:
	return
b:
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
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if !(d < 1073741824) {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = k
		goto b
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
}
func Fn3059(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, b, h, i, j, k, l, c, e, f, d, n, o int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G1
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if k == 2 {
	} else {
		Fn187(m, b+15)
		a = m.M
	}
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10])))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	f = m.Env.PyUnicode_FromStringAndSize(m, j, i)
	a = m.M
	if f == 0 {
		n = m.G1
		Fn167(m, n+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = m.Env.PyTuple_New(m, int32(1))
		a = m.M
		if d == 0 {
			o = m.G1
			Fn167(m, o+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			m.G0 = b + 16
			return
		}
	}
}
func Fn3061(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, b, i, j, k, c, e, l, f, n, g, d, o, p int32
	h = m.G0
	b = h - 16
	m.G0 = b
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[9])))
	if j == 2 {
	} else {
		Fn187(m, b+15)
		a = m.M
	}
	k = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[10])))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = m.Env.PyUnicode_FromStringAndSize(m, f, n)
	a = m.M
	if g == 0 {
		o = m.G1
		Fn167(m, o+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if l == 0 {
		} else {
			m.Env.Free(m, f)
			a = m.M
		}
		d = m.Env.PyTuple_New(m, int32(1))
		a = m.M
		if d == 0 {
			p = m.G1
			Fn167(m, p+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = g
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			m.G0 = b + 16
			return
		}
	}
}
func Fn3062(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, g, h, i, d, j int32
	var k int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	k = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	c = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + 604732
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn219(m, c+604728, b+16, c+525500)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(b)+4))
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		m.Env.PyEval_RestoreThread(m, i)
		a = m.M
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0]))) = h
		j = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
	}
	m.G0 = b + 32
	return
}
func Fn3074(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, j, c, f, d, g, h, k, l, n, o, i, p, b, q, r int32
	var s, t int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(e) < 2 {
		goto b
	}
	switch e + -2 {
	default:
	case 1:
		goto a
	}
	i = m.G1
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i + 204526
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = i + 526044
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	s = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = s
	t = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = t
	r = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(r)
	goto a
b:
	j = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(j)
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	if c == f {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	h = -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if g != h {
		goto c
	}
	k = m.G1
	l = m.G1
	Fn296(m, l+76355, 43, k+525716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	n = m.G1
	o = m.G1
	Fn296(m, o+76355, 43, n+525652)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3113(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var e, a, c, f, g, h, d, i int32
	e = m.G0
	a = e - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	*(*int32)(unsafe.Add(b, uint32(a))) = 1
	c = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 526464
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = a + 31
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = a
	Fn219(m, c+526460, a+16, c+525520)
	b = m.M
	f = *(*int32)(unsafe.Add(b, uint32(a)))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(b, uint32(a)+4))
		h = *(*int32)(unsafe.Add(b, uint32(a)+8))
		m.Env.PyEval_RestoreThread(m, h)
		b = m.M
		d = m.G1
		*(*int32)(unsafe.Add(b, uint32(d)+uint32(_consts[0]))) = g
		i = int32(*(*uint8)(unsafe.Add(b, uint32(d)+uint32(_consts[1]))))
		if i == 0 {
		} else {
			Fn186(m)
			b = m.M
		}
	}
	m.G0 = a + 32
	return
}
func Fn3156(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, j, c, d, k, h, g, l, i, n, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != j {
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + c
		d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		if -1 < base.I32_extend8_s(d) {
			e = c
			f = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = b + 2
			k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
			h = k & 63
			g = d & 31
			if 223 < uint32(d) {
				*(*int32)(unsafe.Add(a, uint32(l1))) = b + 3
				l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
				i = h<<6 | l&63
				if 240 <= uint32(d) {
					*(*int32)(unsafe.Add(a, uint32(l1))) = b + 4
					n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
					e = c
					f = i<<6 | n&63 | g<<18&1835008
				} else {
					e = c
					f = i | g<<12
				}
			} else {
				e = c
				f = g<<6 | h
			}
		}
	} else {
		e = 0
		f = 0
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
}
func Fn3164(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, b, d, e, f, g, h, k, c, l int32
	var i int64
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(l2+1) < uint32(l1) {
		goto a
	}
	if uint32(l2) <= uint32(d) {
		goto b
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	e = m.G2
	f = 32
	i = 32
	g = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(e+f)<<(uint(i)%64) | base.I64_extend_i32_u(b+g)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(e+358)<<(uint(i)%64) | base.I64_extend_i32_u(b+4)
	h = m.G1
	k = m.G0
	c = k - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 1606
	l = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h + 526796
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + g
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l1
	m.G0 = b + 32
	return
}
func Fn3168(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, e, o, d, f, p, g, h, q, r, i, j, s, t, k int32
	var c, u, v int32
	var l int64
	n = m.G0
	b = n - 16
	m.G0 = b
	e = l4 & 255
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e)+352)))
	d = l3&134217727 + o
	f = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(f) <= uint32(d) {
		s = m.G1
		t = m.G0
		k = 32
		c = t - k
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		u = m.G2
		l = base.I64_extend_i32_u(u+k) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+12)
		v = m.G1
		Fn217(m, v+1375, c+16, s+528792)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l2)+120))
		g = *(*int32)(unsafe.Add(a, uint32(p+d<<2)))
		if g <= -1 {
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
			h = 8
			Fn3166(m, b, b+h, l3, e<<(uint(h)%32))
			a = m.M
			q = *(*int32)(unsafe.Add(a, uint32(b)+4))
			r = *(*int32)(unsafe.Add(a, uint32(b)))
			i = r
			j = q
		} else {
			i = 0
			j = g
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		m.G0 = b + 16
		return
	}
}
func Fn3170(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var k, o, d, B, p, C, q, D, E, r, e, F, G, g, h, H int32
	var I, i, J, b, K, L, N, O, P, Q, R, S, T, s, f, U int32
	var V, t, l, W, n, X, c, Y, Z, aa, ab, ac, ad int32
	var u, j, v, w, x, y, z, A int64
	if l0 == 1 {
		goto a
	}
	k = int32(uint32(l4&134217727) >> (uint(l1) % 32))
	if uint32(l3) <= uint32(k) {
		goto b
	}
	o = l2 + k<<3
	d = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if d == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	p = B + 8
	C = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if C&2 != 0 {
		goto d
	}
a:
	return 0
e:
	t = 0
	l = 4
	W = m.G1
	n = W + 532768
	X = m.G0
	c = X - 32
	m.G0 = c
	if uint32(h) < uint32(t) {
		goto f
	}
	if uint32(h) < uint32(l) {
		goto g
	}
	Y = m.G2
	y = base.I64_extend_i32_u(Y+32) << 32
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+8)
	ad = m.G1
	Fn217(m, ad+1881, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	S = m.G1
	T = m.G0
	s = 32
	f = T - s
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = k
	U = m.G2
	x = base.I64_extend_i32_u(U+s) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = x | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = x | base.I64_extend_i32_u(f+12)
	V = m.G1
	Fn217(m, V+1375, f+16, S+528808)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = l5<<2 + 13
	if uint32(d) < uint32(g) {
		goto h
	}
	h = d - g
	if uint32(h) <= 3 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(p+g)))
	return H
c:
	q = 0
	D = m.G1
	E = m.G0
	r = 32
	e = E - r
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = q
	F = m.G2
	u = base.I64_extend_i32_u(F+r) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = u | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = u | base.I64_extend_i32_u(e+12)
	G = m.G1
	Fn217(m, G+1375, e+16, D+527388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	I = m.G1
	i = I + 531032
	J = m.G0
	b = J - 32
	m.G0 = b
	if uint32(d) < uint32(g) {
		goto i
	}
	if uint32(d) < uint32(d) {
		goto j
	}
	K = m.G2
	j = base.I64_extend_i32_u(K+32) << 32
	if uint32(g) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	L = m.G1
	Fn217(m, L+1206, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	R = m.G1
	Fn217(m, R+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	P = m.G2
	w = base.I64_extend_i32_u(P+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	Q = m.G1
	Fn217(m, Q+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	N = m.G2
	v = base.I64_extend_i32_u(N+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v | base.I64_extend_i32_u(b+8)
	O = m.G1
	Fn217(m, O+1824, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	ab = m.G2
	A = base.I64_extend_i32_u(ab+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = A | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = A | base.I64_extend_i32_u(c+8)
	ac = m.G1
	Fn217(m, ac+1881, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	Z = m.G2
	z = base.I64_extend_i32_u(Z+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z | base.I64_extend_i32_u(c+8)
	aa = m.G1
	Fn217(m, aa+1824, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3171(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, e, k, l, c, n, o, d, p, i, q, b, r, j int32
	var s int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 2
	if uint32(g) < uint32(f) {
		h = f + -3
	} else {
		h = g
	}
	switch h {
	default:
		e = m.Env.Malloc(m, int32(12))
		a = m.M
		if e == 0 {
			Fn2748(m, 12, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0
			k = 1
			*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k)
			return e
		}
	case 1:
		if l0 == 0 {
			i = m.G1
			q = m.G0
			b = q - 16
			m.G0 = b
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 36
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 206706
			r = m.G2
			j = 8
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(r+j)<<32 | base.I64_extend_i32_u(b)
			s = m.G1
			Fn217(m, s+3861, b+j, i+527672)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
			d = m.Env.Malloc(m, int32(12))
			a = m.M
			if d == 0 {
				Fn2748(m, 12, 4)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(o)
				p = 0
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(p)
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + -1
				return d
			}
		}
	case 2:
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		c = m.Env.Malloc(m, int32(12))
		a = m.M
		if c == 0 {
			Fn2748(m, 12, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
			n = 3
			*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
			return c
		}
	}
}
func Fn3172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, e, d, f, o, g, p, q, r, s, h, c, t, u int32
	var i, j int32
	var k int64
	l = m.G0
	b = l - 16
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	e = n + 1
	d = e + l3&134217727
	f = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(f) <= uint32(d) {
		r = m.G1
		s = m.G0
		h = 32
		c = s - h
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		t = m.G2
		k = base.I64_extend_i32_u(t+h) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = k | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = k | base.I64_extend_i32_u(c+12)
		u = m.G1
		Fn217(m, u+1375, c+16, r+528824)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l2)+120))
		g = *(*int32)(unsafe.Add(a, uint32(o+d<<2)))
		if g <= -1 {
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
			Fn3166(m, b, b+8, l3, e<<16|1)
			a = m.M
			p = *(*int32)(unsafe.Add(a, uint32(b)+4))
			q = *(*int32)(unsafe.Add(a, uint32(b)))
			i = q
			j = p
		} else {
			i = 0
			j = g
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = i
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
		m.G0 = b + 16
		return
	}
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, j, k, e, f, l, n, g, c, o, h, p, q, d int32
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i != 1 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = b
e:
	if uint32(e) <= uint32(c) {
		goto f
	}
	o = int32(*(*int8)(unsafe.Add(a, uint32(k+c))))
	if o <= -65 {
		goto b
	}
a:
	d = 0
c:
	return d
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) <= uint32(b) {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = int32(*(*int8)(unsafe.Add(a, uint32(l+b))))
	if !(n <= -65) {
		d = 0
		goto c
	}
h:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	return g
g:
	if b == f {
		d = 0
		goto c
	}
	goto h
b:
	h = Fn3188(m, l2, l3, l0, l1)
	a = m.M
	if h != 0 {
		d = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if p != 1 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = q
	goto e
f:
	if c == e {
		goto a
	}
	goto b
	goto b
}
func Fn3189(m *base.Module, l0 int32, l1 int32) {
	var i, b, c, g, d, a, e, f, h int32
	i = m.G0
	b = i - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 500000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 257 {
		goto f
	}
	if 268435455 < uint32(c) {
		goto a
	}
	e = a << 4
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = m.Env.Malloc(m, e)
	if f == 0 {
		goto g
	}
	Fn3190(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	m.Env.Free(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn194(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G1
	Fn217(m, h+202154, 35, h+521508)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3190(m, l0, l1, b, 256, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn3232(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, k, l, n, i, o, j, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto d
	}
	e = d
	b = c
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = f + -7
	if uint32(f) < uint32(g) {
		goto f
	}
	h = g
g:
	switch h {
	case 0:
		goto h
	case 1:
		goto i
	case 2:
		goto j
	case 3:
		goto k
	default:
	}
a:
	j = e + -1
	if j != 0 {
		e = j
		b = b + 28
		goto e
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p == 0 {
		goto l
	}
	m.Env.Free(m, c)
	a = m.M
l:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(b+i)))
	m.Env.Free(m, o)
	a = m.M
	goto a
b:
	i = 8
	goto c
k:
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n == 0 {
		goto a
	}
	goto b
j:
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l != 0 {
		goto b
	}
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if k != 0 {
		goto b
	}
	goto a
h:
	Fn3227(m, b)
	a = m.M
	Fn3228(m, b)
	a = m.M
	i = 24
	goto c
f:
	h = 0
	goto g
}
func Fn3239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, b, l, n, d, o, e, f, p, c, g, h, q int32
	var r, s, i int64
	j = l1
	k = m.G0
	b = k - 32
	m.G0 = b
	Fn3279(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != -1 {
		r = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
		s = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
		e = m.G1
		f = 16
		p = m.G0
		c = p - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 475994
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 527748
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + f
		g = m.G2
		i = 32
		h = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+h)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(g+h)<<(uint(i)%64) | base.I64_extend_i32_u(c)
		q = m.G1
		Fn217(m, q+3518, c+f, e+527764)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = m.Env.Malloc(m, int32(16))
		a = m.M
		if d == 0 {
			Fn2748(m, 16, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(j)
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			o = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + 527840
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn3240(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, k, l, b, n, o, d, p, e, f, q, c, g, h, r int32
	var s, t, i int64
	j = l1
	k = l2
	l = m.G0
	b = l - 32
	m.G0 = b
	Fn3279(m, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != -1 {
		s = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
		e = m.G1
		f = 16
		q = m.G0
		c = q - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 475994
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 527748
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + f
		g = m.G2
		i = 32
		h = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+h)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(g+h)<<(uint(i)%64) | base.I64_extend_i32_u(c)
		r = m.G1
		Fn217(m, r+3518, c+f, e+527764)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = m.Env.Malloc(m, int32(16))
		a = m.M
		if d == 0 {
			Fn2748(m, 16, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(k)
			*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(j)
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			p = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p + 527900
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn3241(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, k, b, l, n, d, o, p, e, g, q, c, h, i, r int32
	var s, t, j int64
	f = l1
	k = m.G0
	b = k - 32
	m.G0 = b
	Fn3279(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != -1 {
		s = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
		e = m.G1
		g = 16
		q = m.G0
		c = q - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 475994
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 527748
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + g
		h = m.G2
		j = 32
		i = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(h+28)<<(uint(j)%64) | base.I64_extend_i32_u(c+i)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(h+i)<<(uint(j)%64) | base.I64_extend_i32_u(c)
		r = m.G1
		Fn217(m, r+3518, c+g, e+527764)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = m.Env.Malloc(m, int32(16))
		a = m.M
		if d == 0 {
			Fn2748(m, 16, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(f)
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			o = int32(uint32(f) >> 16)
			*(*uint8)(unsafe.Add(a, uint32(d+14))) = uint8(o)
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			p = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p + 527960
			m.G0 = b + 32
			return
		}
	}
}
func Fn3242(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, e, f, o, c, g, h, p int32
	var q, r, i int64
	j = m.G0
	b = j - 32
	m.G0 = b
	Fn3279(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != -1 {
		q = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
		e = m.G1
		f = 16
		o = m.G0
		c = o - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 475994
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 527748
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + f
		g = m.G2
		i = 32
		h = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+h)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(g+h)<<(uint(i)%64) | base.I64_extend_i32_u(c)
		p = m.G1
		Fn217(m, p+3518, c+f, e+527764)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = m.Env.Malloc(m, int32(88))
		a = m.M
		if d == 0 {
			Fn2748(m, 88, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			base.MemoryCopy(m, d+8, l1, int32(72))
			*(*int32)(unsafe.Add(a, uint32(d)+80)) = l
			n = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 528020
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn3243(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, e, f, o, c, g, h, p int32
	var q, r, i int64
	j = m.G0
	b = j - 32
	m.G0 = b
	Fn3279(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != -1 {
		q = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
		e = m.G1
		f = 16
		o = m.G0
		c = o - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 475994
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 527748
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + f
		g = m.G2
		i = 32
		h = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+h)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(g+h)<<(uint(i)%64) | base.I64_extend_i32_u(c)
		p = m.G1
		Fn217(m, p+3518, c+f, e+527764)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = m.Env.Malloc(m, int32(412))
		a = m.M
		if d == 0 {
			Fn2748(m, 412, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			base.MemoryCopy(m, d+8, l1, int32(400))
			*(*int32)(unsafe.Add(a, uint32(d)+408)) = l
			n = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 527780
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn3244(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, e, f, o, c, g, h, p int32
	var q, r, i int64
	j = m.G0
	b = j - 32
	m.G0 = b
	Fn3279(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != -1 {
		q = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = q
		r = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
		e = m.G1
		f = 16
		o = m.G0
		c = o - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 475994
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 527748
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + f
		g = m.G2
		i = 32
		h = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+h)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(g+h)<<(uint(i)%64) | base.I64_extend_i32_u(c)
		p = m.G1
		Fn217(m, p+3518, c+f, e+527764)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = m.Env.Malloc(m, int32(268))
		a = m.M
		if d == 0 {
			Fn2748(m, 268, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			base.MemoryCopy(m, d+8, l1, int32(256))
			*(*int32)(unsafe.Add(a, uint32(d)+264)) = l
			n = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n + 528080
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn3245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, d, n, o, e, f, p, c, g, h, q int32
	var r, s, t, i int64
	j = m.G0
	b = j - 32
	m.G0 = b
	Fn3279(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != -1 {
		s = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
		t = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
		e = m.G1
		f = 16
		p = m.G0
		c = p - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 475994
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 527748
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + f
		g = m.G2
		i = 32
		h = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(g+28)<<(uint(i)%64) | base.I64_extend_i32_u(c+h)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(g+h)<<(uint(i)%64) | base.I64_extend_i32_u(c)
		q = m.G1
		Fn217(m, q+3518, c+f, e+527764)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = m.Env.Malloc(m, int32(24))
		a = m.M
		if d == 0 {
			Fn2748(m, 24, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			r = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(d)+12)) = r
			n = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
			o = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o + 527688
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn3293(m *base.Module, l0 int32) {
	a := m.M
	var d, f, e, g, h, i, b, j, n, o, k, p, c, l, q int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = f + -1
	if f != 1 {
	} else {
		Fn2670(m, d)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g + -1
	if g != 1 {
	} else {
		Fn2670(m, e)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
	} else {
		b = h
		j = i
		for {
			n = *(*int32)(unsafe.Add(a, uint32(b)))
			if n == 0 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(b+4)))
				m.Env.Free(m, o)
				a = m.M
			}
			k = j + -1
			if k != 0 {
				b = b + 12
				j = k
				continue
			}
			break
			break
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
	} else {
		m.Env.Free(m, h)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = l + -1
		if l != 1 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			Fn1417(m, c, q)
			a = m.M
		}
	}
	return
}
func Fn3304(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, i, j, k, l, n, g, o, p, q, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if e == 0 {
		goto c
	}
	f = e
	b = d
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	switch i + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	case 3:
		goto g
	}
a:
	g = f + -1
	if g != 0 {
		f = g
		b = b + 20
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if o == 0 {
		goto h
	}
	m.Env.Free(m, d)
	a = m.M
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if p == 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+328))
	m.Env.Free(m, q)
	a = m.M
i:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + -1
	if h != 1 {
		goto j
	}
	Fn1419(m, c)
	a = m.M
j:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	m.Env.Free(m, n)
	a = m.M
	goto a
g:
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l == 0 {
		goto a
	}
	goto b
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if k != 0 {
		goto b
	}
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if j != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3306(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, d, e, f, g, c, h, n, i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	if l2 == 0 {
		e = 24
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+348))
		d = 24
		e = l*d + d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	Fn3183(m, b+8)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + -1
	if h != 1 {
	} else {
		Fn1416(m, c, g)
		a = m.M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	m.G0 = b + 16
	i = 1
	j = f*5 + n<<2 + 9
	return int32(int64(int32(20)<<(uint(32-base.I32_clz(l1&255+i))%32))+int64(f*12)) + e + g*3 + j + j<<(uint(i)%32) + 100
}
func Fn3311(m *base.Module, l0 int32) {
	a := m.M
	var b, f, k, c, g, h, d, i, l, e, j int32
	var n, o int64
	Fn3312(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2368))
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
	if f != 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+2372))
		Fn3133(m, b, k)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = g + -1
	if g != 1 {
	} else {
		Fn3263(m, c)
		a = m.M
	}
	n = *(*int64)(unsafe.Add(a, uint32(l0)+1712))
	o = *(*int64)(unsafe.Add(a, uint32(l0)+1720))
	if n^2|o == 0 {
	} else {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1772)))
		if h == 255 {
		} else {
			if h == 2 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+1760))
				i = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(d))) = i + -1
				if i != 1 {
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(l0)+1764))
					Fn3133(m, d, l)
					a = m.M
				}
			}
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)+2352))
		j = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = j + -1
		if j != 1 {
		} else {
			Fn3263(m, e)
			a = m.M
		}
	}
	return
}
func Fn3313(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.M
	var h, d, c, b, a, e, f, i int32
	h = m.G0
	d = 16
	c = h - d
	m.G0 = c
	*(*int32)(unsafe.Add(g, uint32(c)+12)) = l0 + 2388
	b = m.G2
	a = m.G1
	e = 12
	f = 6
	i = Fn938(m, l1, a+210173, e, a+209280, 4, l0, b+364, a+210185, 8, l0+2368, b+365, a+210078, f, l0+2384, b+366, a+210106, f, l0+1712, b+367, a+210112, 3, c+e, b+368)
	g = m.M
	m.G0 = c + d
	return i
}
func Fn3350(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, e, i, j, f, c, g, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+354)))
	if i != 1 {
		f = 0
	} else {
		j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+355)))
		f = j
	}
	Fn3159(m, b, l1, l2, l3, l4, l5)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 2 {
		if g != 1 {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(b)+8))
			if f&1 != 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
				*(*int32)(unsafe.Add(a, uint32(b))) = l1
				Fn3158(m, l0, l3, c, d, d, b)
				a = m.M
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
				*(*int32)(unsafe.Add(a, uint32(l0))) = 1
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	}
	m.G0 = b + 16
	return
}
func Fn3389(m *base.Module, l0 int32) {
	a := m.M
	var l, n int64
	var f, b, g, o, c, h, i, d, j, p, e, k int32
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	n = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if l^2|n == 0 {
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
		if f == 255 {
		} else {
			if f == 2 {
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
				g = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(b))) = g + -1
				if g != 1 {
				} else {
					o = *(*int32)(unsafe.Add(a, uint32(l0)+52))
					Fn3133(m, b, o)
					a = m.M
				}
			}
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+640))
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + -1
		if h != 1 {
		} else {
			Fn3263(m, c)
			a = m.M
		}
		i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+716)))
		if i == 255 {
		} else {
			if i == 2 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+704))
				j = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(d))) = j + -1
				if j != 1 {
				} else {
					p = *(*int32)(unsafe.Add(a, uint32(l0)+708))
					Fn3133(m, d, p)
					a = m.M
				}
			}
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)+1296))
		k = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = k + -1
		if k != 1 {
		} else {
			Fn3263(m, e)
			a = m.M
		}
	}
	return
}
func Fn3404(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, c, f, g, p, q, h, i, r, d, j, s, t, k int32
	var l, e int32
	n = m.G0
	b = n - 16
	m.G0 = b
	o = m.G1
	c = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, f, o+474083, c)
	a = m.M
	if q != 0 {
		e = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = base.I32_ctz(h)
	if 31 < uint32(i) {
		goto b
	}
	r = m.G2
	d = i
	j = h
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(r+39)<<32 | base.I64_extend_i32_u(b+4)
	s = m.G1
	t = Fn306(m, f, g, s+486, b+8)
	a = m.M
	if t != 0 {
		e = c
		goto a
	}
	k = j & base.I32_rotl(int32(-2), d)
	l = base.I32_ctz(k)
	if uint32(l) < 32 {
		d = l
		j = k
		goto c
	}
b:
	e = 0
a:
	m.G0 = b + 16
	return e
}
func Fn3472(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var i, f, d, b, c, a, g, h, j int32
	i = m.G0
	f = 16
	d = i - f
	m.G0 = d
	b = *(*int32)(unsafe.Add(e, uint32(l0)))
	*(*int32)(unsafe.Add(e, uint32(d)+12)) = b + 36
	c = m.G2
	a = m.G1
	g = 8
	h = 5
	j = Fn938(m, l1, a+209355, g, a+462150, 4, b+40, c+330, a+209363, h, b+g, c+331, a+209368, h, b+20, c+397, a+208865, 11, b+32, c+39, a+209373, 19, d+12, c+113)
	e = m.M
	m.G0 = d + f
	return j
}
func Fn3488(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var n, c, h, f, o, p, i, q, r, j, s, d, t, b, u, v int32
	var w, x, y, z, A, g int32
	var e, k, l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	if uint32(l5) < uint32(l4) {
		goto a
	}
	if uint32(l3) < uint32(l5) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 1
	h = l5 - l4
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(h) < uint32(f) {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[p].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, c, l1, c+8, l2+l4, h, o, f)
	a = m.M
	i = 0
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q&1 == i {
		g = i
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = r + l4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j + f
	g = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 16
	return
c:
	g = 0
	goto b
a:
	s = m.G1
	d = s + 533708
	t = m.G0
	b = t - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto d
	}
	if uint32(l3) < uint32(l5) {
		goto e
	}
	u = m.G2
	e = base.I64_extend_i32_u(u+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e | base.I64_extend_i32_u(b+8)
	v = m.G1
	Fn217(m, v+1206, b+16, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e | base.I64_extend_i32_u(b+8)
	A = m.G1
	Fn217(m, A+1881, b+16, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	y = m.G2
	l = base.I64_extend_i32_u(y+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l | base.I64_extend_i32_u(b+8)
	z = m.G1
	Fn217(m, z+1881, b+16, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	w = m.G2
	k = base.I64_extend_i32_u(w+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	x = m.G1
	Fn217(m, x+1824, b+16, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3528(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, p, d, q, b, f, h, r, i, g, s, t, u, v, j int32
	var k, w, l, x, y, n, z, A, B, e, C, D int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if c != p {
		goto a
	}
	d = l1 + 52
	q = m.G0
	b = q - 16
	m.G0 = b
	f = 4
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = h << 1
	if uint32(f) < uint32(i) {
		goto c
	}
	g = f
d:
	Fn3157(m, b+f, h, r, g, 4, 16)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G1
	B = m.G0
	e = B - 16
	m.G0 = e
	C = m.G2
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(C+69)<<32 | base.I64_extend_i32_u(e+15)
	D = m.G1
	Fn217(m, D+3861, e, A+529848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = 1
	k = c + j
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	l = w + c<<4
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(l))) = 7
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if x != j {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(n) < uint32(y+k<<4) {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = z + 1
	return
c:
	g = i
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	m.G0 = b + 16
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	goto h
}
func Fn3529(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, p, d, q, b, f, h, r, i, g, s, t, u, v, j int32
	var k, w, l, x, y, n, z, A, B, e, C, D int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if o != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if c != p {
		goto a
	}
	d = l1 + 52
	q = m.G0
	b = q - 16
	m.G0 = b
	f = 4
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = h << 1
	if uint32(f) < uint32(i) {
		goto c
	}
	g = f
d:
	Fn3157(m, b+f, h, r, g, 4, 16)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G1
	B = m.G0
	e = B - 16
	m.G0 = e
	C = m.G2
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(C+69)<<32 | base.I64_extend_i32_u(e+15)
	D = m.G1
	Fn217(m, D+3861, e, A+530008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = 1
	k = c + j
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	l = w + c<<4
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
	*(*int64)(unsafe.Add(a, uint32(l))) = 6
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if x != j {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(n) < uint32(y+k<<4) {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
h:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = z + 1
	return
c:
	g = i
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	m.G0 = b + 16
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	goto h
}
func Fn3549(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, h, i, j, k, v, c, l, n, d, e, w, o, p int32
	var x, q, r, s, y, t, u int32
	f = l0
	h = l0 + 2
	j = 0
	b = f
	g = h
	i = j
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c == l {
		goto b
	}
	n = base.B2i32(uint32(c) < uint32(l))
c:
	if n != 1 {
		goto d
	}
	d = i
e:
	e = l0 + d
	w = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	*(*uint16)(unsafe.Add(a, uint32(e+2))) = uint16(w)
	if d != 0 {
		goto f
	}
	s = l0
g:
	y = k<<8 | c
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(y)
d:
	t = 2
	u = g + t
	if u != l0+l1<<1 {
		f = g
		h = u
		j = i + t
		b = f
		g = h
		i = j
		goto a
	}
	return
b:
	n = base.B2i32(uint32(k) < uint32(v))
	goto c
h:
	s = l0 + p + 2
	goto g
f:
	o = -2
	p = d + o
	x = int32(*(*uint8)(unsafe.Add(a, uint32(e+-1))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	if c == q {
		goto i
	}
	r = base.B2i32(uint32(c) < uint32(q))
j:
	if r != 0 {
		d = p
		goto e
	}
	goto h
i:
	r = base.B2i32(uint32(k) < uint32(x))
	goto j
}
func Fn3563(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, B, n, h, C, k, D, E, o, d, F, G, p, l, q int32
	var r, s, H, i, I, b, J, K, L, N, O, P, Q, t, R, S int32
	var u, e, T, U, V, W, v, f, X, Y int32
	var w, j, x, y, z, A int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) < uint32(l1) {
		goto b
	}
	if c == l1 {
		goto c
	}
	g = c - l1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = B + l1<<2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if h != 255 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	k = C + 2
	if uint32(k) < uint32(g) {
		q = k
		goto a
	}
	D = m.G1
	E = m.G0
	o = 32
	d = E - o
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	F = m.G2
	w = base.I64_extend_i32_u(F+o) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = w | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = w | base.I64_extend_i32_u(d+12)
	G = m.G1
	Fn217(m, G+1375, d+16, D+529432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	V = m.G1
	W = m.G0
	v = 32
	f = W - v
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	X = m.G2
	A = base.I64_extend_i32_u(X+v) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = A | base.I64_extend_i32_u(f+12)
	Y = m.G1
	Fn217(m, Y+1375, f+16, V+529448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	t = 0
	R = m.G1
	S = m.G0
	u = 32
	e = S - u
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	T = m.G2
	z = base.I64_extend_i32_u(T+u) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z | base.I64_extend_i32_u(e+12)
	U = m.G1
	Fn217(m, U+1375, e+16, R+529368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = m.G1
	i = H + 533284
	I = m.G0
	b = I - 32
	m.G0 = b
	if uint32(c) < uint32(l1) {
		goto f
	}
	if uint32(c) < uint32(c) {
		goto g
	}
	J = m.G2
	j = base.I64_extend_i32_u(J+32) << 32
	if uint32(l1) <= uint32(c) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	K = m.G1
	Fn217(m, K+1206, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	r = *(*int32)(unsafe.Add(a, uint32(n+q<<2)))
	if -1 < r {
		goto i
	}
	s = 1
j:
	return s
d:
	p = 2
	l = h + int32(uint32(h)>>(uint(p)%32)) + base.B2i32(h&3 != 0) + p
	if uint32(g) <= uint32(l) {
		goto e
	}
	q = l
	goto a
i:
	s = r
	goto j
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Q = m.G1
	Fn217(m, Q+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	O = m.G2
	y = base.I64_extend_i32_u(O+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y | base.I64_extend_i32_u(b+8)
	P = m.G1
	Fn217(m, P+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	L = m.G2
	x = base.I64_extend_i32_u(L+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	N = m.G1
	Fn217(m, N+1824, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3621(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, c, f, l, r, s, t, h, u, v, n, w, i, x, b int32
	var y, z, A, B, C, D, E, g, o, F, e, G int32
	var j, p, q int64
	k = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(d) < uint32(c) {
		g = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	if r == 0 {
		goto b
	}
	if uint32(f) <= uint32(c) {
		g = k
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+s))))
	g = t
a:
	return g & 1
c:
	o = m.G1
	F = m.G0
	e = F - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o + 206688
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(f) < uint32(d) {
		goto d
	}
	if d == c {
		g = k
		goto a
	}
	h = 0
e:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l+c+h))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0+u))))
	if v != 0 {
		goto f
	}
	n = h + 1
	if d-c != n {
		h = n
		goto e
	}
	g = 0
	goto a
f:
	if h+c == -1 {
		goto c
	}
	g = 1
	goto a
d:
	w = m.G1
	i = w + 533740
	x = m.G0
	b = x - 32
	m.G0 = b
	if uint32(f) < uint32(c) {
		goto g
	}
	if uint32(f) < uint32(d) {
		goto h
	}
	y = m.G2
	j = base.I64_extend_i32_u(y+32) << 32
	if uint32(c) <= uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	z = m.G1
	Fn217(m, z+1206, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	E = m.G1
	Fn217(m, E+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	C = m.G2
	q = base.I64_extend_i32_u(C+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	D = m.G1
	Fn217(m, D+1881, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	A = m.G2
	p = base.I64_extend_i32_u(A+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	B = m.G1
	Fn217(m, B+1824, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3653(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, c, e, i, n, o, p, q, f, r, s, j, t, u, g int32
	var v, w, d, k, x, b, y int32
	h = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	i = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(i) < uint32(e) {
		d = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(o) <= uint32(e) {
		d = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(q+e))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	d = base.B2i32(p == f) | base.B2i32(r == f) | base.B2i32(s == f)
a:
	m.G0 = c + 16
	return d
c:
	k = m.G1
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 206688
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k + 527552
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	j = 4
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3495(m, c+j, l0+j, t, u, e, i)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if g != 1 {
		d = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) < uint32(v) {
		goto c
	}
	d = g
	goto a
}
func Fn3659(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, ae, e, b, c, af, ag, ah, ai, x, aj, y, t, z, A, B int32
	var i, r, s, f, u, C, j, D, E, F, G, H, I, J, K, L int32
	var v, N, O, k, P, Q, R, S, T, w, ak, l, n, U, V, W int32
	var o, X, Y, g, Z, aa, h, al, am, ab, ac, an, d, ao, ad, p int32
	q = 0
	ae = m.G0
	e = ae - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		p = q
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if af == 0 {
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(ag) <= uint32(b) {
		p = q
		goto c
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ai+b))))
	if ah == x {
		goto h
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if aj&255 != x {
		p = q
		goto c
	}
h:
	ad = b + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	p = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = e + 16
	return
g:
	y = 4
	t = e + y
	z = l1 + y
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto e
	}
	if uint32(B) < uint32(c) {
		goto e
	}
	i = 0
	if uint32(c) <= uint32(b) {
		h = i
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	f = A + b
	u = c - b
	if 3 < uint32(u) {
		goto j
	}
	C = u
	j = f
k:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if s == D {
		g = j
		goto a
	}
	if r == D {
		g = j
		goto a
	}
	E = C + -1
	if E != 0 {
		C = E
		j = j + 1
		goto k
	}
	h = i
b:
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	al = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if al == 0 {
		p = q
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(am) <= uint32(ab) {
		ad = ab
		goto i
	}
	ac = m.G1
	an = m.G0
	d = an - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac + 206688
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac + 527552
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Z = g - f + b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = Z
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = Z + aa
	h = aa
	goto b
f:
	W = u
	o = f
l:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if s == X {
		g = o
		goto a
	}
	if r == X {
		g = o
		goto a
	}
	Y = W + -1
	if Y != 0 {
		W = Y
		o = o + 1
		goto l
	}
	h = i
	goto b
d:
	if uint32(v) <= uint32(l) {
		h = i
		goto b
	}
	n = l
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if s == U {
		g = n
		goto a
	}
	if r == U {
		g = n
		goto a
	}
	V = n + 1
	if V != v {
		n = V
		goto m
	}
	h = i
	goto b
e:
	ak = m.G1
	Fn241(m, b, c, B, ak+533476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	G = s * 16843009
	H = F ^ G
	I = -2139062144
	if (16843008-H|H)&I != I {
		goto f
	}
	J = r * 16843009
	K = F ^ J
	L = -2139062144
	if (16843008-K|K)&L != L {
		goto f
	}
	v = A + c
	N = 4 - f&3
	O = f + N
	if c+-4 < N+b {
		l = O
		goto d
	}
	k = O
n:
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	Q = P ^ G
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		l = k
		goto d
	}
	S = P ^ J
	T = -2139062144
	if (16843008-S|S)&T != T {
		l = k
		goto d
	}
	w = k + 4
	if uint32(w) <= uint32(v+-4) {
		k = w
		goto n
	}
	l = w
	goto d
}
func Fn3660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, ad, e, b, c, ae, af, ag, ah, y, ai, z, s, A, B, C int32
	var i, q, r, f, t, D, j, E, F, G, H, I, J, K, L, N int32
	var u, O, P, k, Q, R, S, T, U, v, aj, l, n, V, W, X int32
	var o, Y, Z, g, aa, ab, h, w, ak, al, p, ac, am, d, an int32
	x = 0
	ad = m.G0
	e = ad - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(c) < uint32(b) {
		p = x
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ae == 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(af) <= uint32(b) {
		p = x
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(ah+b))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	p = base.B2i32(ag == y) | base.B2i32(ai == y)
c:
	m.G0 = e + 16
	return p
h:
	ac = m.G1
	am = m.G0
	d = am - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ac + 206688
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ac + 527552
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = 4
	s = e + z
	A = l0 + z
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(c) < uint32(b) {
		goto e
	}
	if uint32(C) < uint32(c) {
		goto e
	}
	i = 0
	if uint32(c) <= uint32(b) {
		h = i
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	f = B + b
	t = c - b
	if 3 < uint32(t) {
		goto i
	}
	D = t
	j = f
j:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if r == E {
		g = j
		goto a
	}
	if q == E {
		g = j
		goto a
	}
	F = D + -1
	if F != 0 {
		D = F
		j = j + 1
		goto j
	}
	h = i
b:
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if w != 1 {
		p = w
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(al) < uint32(ak) {
		goto h
	}
	p = w
	goto c
a:
	aa = g - f + b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = aa
	ab = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aa + ab
	h = ab
	goto b
f:
	X = t
	o = f
k:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if r == Y {
		g = o
		goto a
	}
	if q == Y {
		g = o
		goto a
	}
	Z = X + -1
	if Z != 0 {
		X = Z
		o = o + 1
		goto k
	}
	h = i
	goto b
d:
	if uint32(u) <= uint32(l) {
		h = i
		goto b
	}
	n = l
l:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if r == V {
		g = n
		goto a
	}
	if q == V {
		g = n
		goto a
	}
	W = n + 1
	if W != u {
		n = W
		goto l
	}
	h = i
	goto b
e:
	aj = m.G1
	Fn241(m, b, c, C, aj+533476)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	H = r * 16843009
	I = G ^ H
	J = -2139062144
	if (16843008-I|I)&J != J {
		goto f
	}
	K = q * 16843009
	L = G ^ K
	N = -2139062144
	if (16843008-L|L)&N != N {
		goto f
	}
	u = B + c
	O = 4 - f&3
	P = f + O
	if c+-4 < O+b {
		l = P
		goto d
	}
	k = P
m:
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	R = Q ^ H
	S = -2139062144
	if (16843008-R|R)&S != S {
		l = k
		goto d
	}
	T = Q ^ K
	U = -2139062144
	if (16843008-T|T)&U != U {
		l = k
		goto d
	}
	v = k + 4
	if uint32(v) <= uint32(u+-4) {
		k = v
		goto m
	}
	l = v
	goto d
}
func Fn3671(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, X, g, b, c, Y, Z, aa, ab, ac, A, u, B, C, f, j int32
	var h, o, D, p, ad, E, ae, v, F, G, H, q, af, I, J, w int32
	var x, y, i, ag, K, L, ah, N, O, z, ai, P, r, aj, Q, k int32
	var s, ak, R, t, S, T, d, al, am, U, V, an, e, ao, W, l int32
	n = 0
	X = m.G0
	g = X - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		l = n
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Y == 0 {
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(Z) <= uint32(b) {
		l = n
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+b))))
	if aa != ac {
		l = n
		goto b
	}
	W = b + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	l = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = g + 16
	return
f:
	A = 4
	u = g + A
	B = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto e
	}
	if uint32(C) < uint32(c) {
		goto e
	}
	f = 0
	if uint32(c) <= uint32(b) {
		d = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+A))))
	h = B + b
	o = c - b
	if 3 < uint32(o) {
		goto h
	}
	D = o
	p = h
i:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if j == ad {
		t = p
		goto c
	}
	E = D + -1
	if E != 0 {
		D = E
		p = p + 1
		goto i
	}
	d = f
a:
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if al == 0 {
		l = n
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(am) <= uint32(U) {
		W = U
		goto g
	}
	V = m.G1
	an = m.G0
	e = an - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V + 206688
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	S = t - h + b
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = S
	T = 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = S + T
	d = T
	goto a
d:
	if uint32(y) <= uint32(k) {
		d = f
		goto a
	}
	s = k
j:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if j == ak {
		t = s
		goto c
	}
	R = s + 1
	if R != y {
		s = R
		goto j
	}
	d = f
	goto a
k:
	if uint32(c) <= uint32(w+b) {
		d = f
		goto a
	}
	P = c + J - b + -4
	r = x
l:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if j == aj {
		t = r
		goto c
	}
	Q = P + -1
	if Q != 0 {
		P = Q
		r = r + 1
		goto l
	}
	d = f
	goto a
e:
	ai = m.G1
	Fn241(m, b, c, C, ai+533692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ae = *(*int32)(unsafe.Add(a, uint32(h)))
	v = j * 16843009
	F = ae ^ v
	G = -2139062144
	if (16843008-F|F)&G == G {
		goto m
	}
	H = o
	q = h
n:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j == af {
		t = q
		goto c
	}
	I = H + -1
	if I != 0 {
		H = I
		q = q + 1
		goto n
	}
	d = f
	goto a
m:
	J = h & 3
	w = 4 - J
	x = h + w
	if uint32(o) < 9 {
		goto k
	}
	y = B + c
	if c+-8 < w+b {
		k = x
		goto d
	}
	i = x
o:
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	K = ag ^ v
	L = -2139062144
	if (16843008-K|K)&L != L {
		k = i
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i+4)))
	N = ah ^ v
	O = -2139062144
	if (16843008-N|N)&O != O {
		k = i
		goto d
	}
	z = i + 8
	if uint32(z) <= uint32(y+-8) {
		i = z
		goto o
	}
	k = z
	goto d
}
func Fn3672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, W, g, b, c, X, Y, Z, aa, ab, B, t, C, D, f, j int32
	var h, n, E, o, ac, F, ad, u, G, H, I, p, ae, J, K, v int32
	var w, x, i, af, L, N, ag, O, P, y, ah, Q, q, ai, R, k int32
	var r, aj, S, s, T, U, d, z, ak, al, l, V, am, e, an int32
	A = 0
	W = m.G0
	g = W - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(c) < uint32(b) {
		l = A
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if X == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(Y) <= uint32(b) {
		l = A
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+b))))
	l = base.B2i32(Z == ab)
b:
	m.G0 = g + 16
	return l
g:
	V = m.G1
	am = m.G0
	e = am - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = V + 206688
	an = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(an)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = V + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	B = 4
	t = g + B
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(c) < uint32(b) {
		goto e
	}
	if uint32(D) < uint32(c) {
		goto e
	}
	f = 0
	if uint32(c) <= uint32(b) {
		d = f
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+B))))
	h = C + b
	n = c - b
	if 3 < uint32(n) {
		goto h
	}
	E = n
	o = h
i:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if j == ac {
		s = o
		goto c
	}
	F = E + -1
	if F != 0 {
		E = F
		o = o + 1
		goto i
	}
	d = f
a:
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	z = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if z != 1 {
		l = z
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(al) < uint32(ak) {
		goto g
	}
	l = z
	goto b
c:
	T = s - h + b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = T
	U = 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = T + U
	d = U
	goto a
d:
	if uint32(x) <= uint32(k) {
		d = f
		goto a
	}
	r = k
j:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if j == aj {
		s = r
		goto c
	}
	S = r + 1
	if S != x {
		r = S
		goto j
	}
	d = f
	goto a
k:
	if uint32(c) <= uint32(v+b) {
		d = f
		goto a
	}
	Q = c + K - b + -4
	q = w
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j == ai {
		s = q
		goto c
	}
	R = Q + -1
	if R != 0 {
		Q = R
		q = q + 1
		goto l
	}
	d = f
	goto a
e:
	ah = m.G1
	Fn241(m, b, c, D, ah+533692)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	u = j * 16843009
	G = ad ^ u
	H = -2139062144
	if (16843008-G|G)&H == H {
		goto m
	}
	I = n
	p = h
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if j == ae {
		s = p
		goto c
	}
	J = I + -1
	if J != 0 {
		I = J
		p = p + 1
		goto n
	}
	d = f
	goto a
m:
	K = h & 3
	v = 4 - K
	w = h + v
	if uint32(n) < 9 {
		goto k
	}
	x = C + c
	if c+-8 < v+b {
		k = w
		goto d
	}
	i = w
o:
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	L = af ^ u
	N = -2139062144
	if (16843008-L|L)&N != N {
		k = i
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	O = ag ^ u
	P = -2139062144
	if (16843008-O|O)&P != P {
		k = i
		goto d
	}
	y = i + 8
	if uint32(y) <= uint32(x+-8) {
		i = y
		goto o
	}
	k = y
	goto d
}
func Fn3677(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, c, g, e, l, f, n, h, o, p, i, q, r, s int32
	var d int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+16))
	l = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, 39)
	a = m.M
	if l != 0 {
		d = 1
		goto a
	}
	f = 1
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	Fn2787(m, b, n, f, 0)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if uint32(h) < 129 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, o)
	a = m.M
	if p == 0 {
		goto b
	}
	d = f
a:
	m.G0 = b + 16
	return d
b:
	s = m.T0[e].(func(*base.Module, int32, int32) int32)(m, c, 39)
	a = m.M
	d = s
	goto a
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	q = *(*int32)(unsafe.Add(a, uint32(g)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, c, b+i, h-i)
	a = m.M
	if r != 0 {
		d = f
		goto a
	}
	goto b
	goto b
}
func Fn3681(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, K, f, L, g, c, N, O, aD, aE, aF, h, i, j, X, Y int32
	var Z, k, l, P, aa, n, ab, ac, ad, ae, o, p, d, Q, R, aG int32
	var aH, aI, q, r, s, af, ag, ah, t, u, S, ai, v, aj, ak, al int32
	var am, w, x, e, T, U, aJ, aK, aL, y, z, A, an, ao, ap, B int32
	var C, V, aq, D, ar, as, at, au, E, F, G, av, aw, ax, H, I int32
	var W, ay, J, az, aA, aB, aC int32
	if uint32(l3) < 8 {
		E = l0
		F = l1
		G = l2
	} else {
		b = int32(uint32(l3) >> 3)
		K = b * 96
		f = l0 + K
		L = b * 168
		g = l0 + L
		if uint32(b) < 8 {
			h = l0
			i = f
			j = g
		} else {
			c = int32(uint32(b) >> 3)
			N = c * 96
			O = c * 168
			aD = Fn3681(m, l0, l0+N, l0+O, c)
			a = m.M
			aE = Fn3681(m, f, f+N, f+O, c)
			a = m.M
			aF = Fn3681(m, g, g+N, g+O, c)
			a = m.M
			h = aD
			i = aE
			j = aF
		}
		X = 12
		Y = *(*int32)(unsafe.Add(a, uint32(h+X)))
		Z = *(*int32)(unsafe.Add(a, uint32(i+X)))
		k = *(*int32)(unsafe.Add(a, uint32(h)))
		l = *(*int32)(unsafe.Add(a, uint32(i)))
		if k == l {
			P = base.B2i32(uint32(Y) < uint32(Z))
		} else {
			P = base.B2i32(uint32(k) < uint32(l))
		}
		aa = *(*int32)(unsafe.Add(a, uint32(j+12)))
		n = *(*int32)(unsafe.Add(a, uint32(j)))
		if k == n {
			ab = base.B2i32(uint32(Y) < uint32(aa))
		} else {
			ab = base.B2i32(uint32(k) < uint32(n))
		}
		if P != ab {
			ae = h
		} else {
			if l == n {
				ac = base.B2i32(uint32(Z) < uint32(aa))
			} else {
				ac = base.B2i32(uint32(l) < uint32(n))
			}
			if P^ac != 0 {
				ad = j
			} else {
				ad = i
			}
			ae = ad
		}
		o = l1 + K
		p = l1 + L
		if uint32(b) < 8 {
			q = l1
			r = o
			s = p
		} else {
			d = int32(uint32(b) >> 3)
			Q = d * 96
			R = d * 168
			aG = Fn3681(m, l1, l1+Q, l1+R, d)
			a = m.M
			aH = Fn3681(m, o, o+Q, o+R, d)
			a = m.M
			aI = Fn3681(m, p, p+Q, p+R, d)
			a = m.M
			q = aG
			r = aH
			s = aI
		}
		af = 12
		ag = *(*int32)(unsafe.Add(a, uint32(q+af)))
		ah = *(*int32)(unsafe.Add(a, uint32(r+af)))
		t = *(*int32)(unsafe.Add(a, uint32(q)))
		u = *(*int32)(unsafe.Add(a, uint32(r)))
		if t == u {
			S = base.B2i32(uint32(ag) < uint32(ah))
		} else {
			S = base.B2i32(uint32(t) < uint32(u))
		}
		ai = *(*int32)(unsafe.Add(a, uint32(s+12)))
		v = *(*int32)(unsafe.Add(a, uint32(s)))
		if t == v {
			aj = base.B2i32(uint32(ag) < uint32(ai))
		} else {
			aj = base.B2i32(uint32(t) < uint32(v))
		}
		if S != aj {
			am = q
		} else {
			if u == v {
				ak = base.B2i32(uint32(ah) < uint32(ai))
			} else {
				ak = base.B2i32(uint32(u) < uint32(v))
			}
			if S^ak != 0 {
				al = s
			} else {
				al = r
			}
			am = al
		}
		w = l2 + K
		x = l2 + L
		if uint32(b) < 8 {
			y = l2
			z = w
			A = x
		} else {
			e = int32(uint32(b) >> 3)
			T = e * 96
			U = e * 168
			aJ = Fn3681(m, l2, l2+T, l2+U, e)
			a = m.M
			aK = Fn3681(m, w, w+T, w+U, e)
			a = m.M
			aL = Fn3681(m, x, x+T, x+U, e)
			a = m.M
			y = aJ
			z = aK
			A = aL
		}
		an = 12
		ao = *(*int32)(unsafe.Add(a, uint32(y+an)))
		ap = *(*int32)(unsafe.Add(a, uint32(z+an)))
		B = *(*int32)(unsafe.Add(a, uint32(y)))
		C = *(*int32)(unsafe.Add(a, uint32(z)))
		if B == C {
			V = base.B2i32(uint32(ao) < uint32(ap))
		} else {
			V = base.B2i32(uint32(B) < uint32(C))
		}
		aq = *(*int32)(unsafe.Add(a, uint32(A+12)))
		D = *(*int32)(unsafe.Add(a, uint32(A)))
		if B == D {
			ar = base.B2i32(uint32(ao) < uint32(aq))
		} else {
			ar = base.B2i32(uint32(B) < uint32(D))
		}
		if V != ar {
			au = y
		} else {
			if C == D {
				as = base.B2i32(uint32(ap) < uint32(aq))
			} else {
				as = base.B2i32(uint32(C) < uint32(D))
			}
			if V^as != 0 {
				at = A
			} else {
				at = z
			}
			au = at
		}
		E = ae
		F = am
		G = au
	}
	av = 12
	aw = *(*int32)(unsafe.Add(a, uint32(E+av)))
	ax = *(*int32)(unsafe.Add(a, uint32(F+av)))
	H = *(*int32)(unsafe.Add(a, uint32(E)))
	I = *(*int32)(unsafe.Add(a, uint32(F)))
	if H == I {
		W = base.B2i32(uint32(aw) < uint32(ax))
	} else {
		W = base.B2i32(uint32(H) < uint32(I))
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G+12)))
	J = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == J {
		az = base.B2i32(uint32(aw) < uint32(ay))
	} else {
		az = base.B2i32(uint32(H) < uint32(J))
	}
	if W != az {
		aC = E
	} else {
		if I == J {
			aA = base.B2i32(uint32(ax) < uint32(ay))
		} else {
			aA = base.B2i32(uint32(I) < uint32(J))
		}
		if W^aA != 0 {
			aB = G
		} else {
			aB = F
		}
		aC = aB
	}
	return aC
}
func Fn3684(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, c, b, L, d, N, e, O, aD, aE, aF, f, g, h, X, Y int32
	var Z, i, j, P, aa, k, ab, ac, ad, ae, l, n, Q, o, R, aG int32
	var aH, aI, p, q, r, af, ag, ah, s, t, S, ai, u, aj, ak, al int32
	var am, v, w, T, x, U, aJ, aK, aL, y, z, A, an, ao, ap, B int32
	var C, V, aq, D, ar, as, at, au, E, F, G, av, aw, ax, H, I int32
	var W, ay, J, az, aA, aB, aC int32
	if uint32(l3) < 8 {
		E = l0
		F = l1
		G = l2
	} else {
		K = l3 & -8
		c = l0 + K
		b = int32(uint32(l3) >> 3)
		L = b * 14
		d = l0 + L
		if uint32(b) < 8 {
			f = l0
			g = c
			h = d
		} else {
			N = b & -8
			e = int32(uint32(b) >> 3)
			O = e * 14
			aD = Fn3684(m, l0, l0+N, l0+O, e)
			a = m.M
			aE = Fn3684(m, c, c+N, c+O, e)
			a = m.M
			aF = Fn3684(m, d, d+N, d+O, e)
			a = m.M
			f = aD
			g = aE
			h = aF
		}
		X = 1
		Y = int32(*(*uint8)(unsafe.Add(a, uint32(f+X))))
		Z = int32(*(*uint8)(unsafe.Add(a, uint32(g+X))))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
		if i == j {
			P = base.B2i32(uint32(Y) < uint32(Z))
		} else {
			P = base.B2i32(uint32(i) < uint32(j))
		}
		aa = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		if i == k {
			ab = base.B2i32(uint32(Y) < uint32(aa))
		} else {
			ab = base.B2i32(uint32(i) < uint32(k))
		}
		if P != ab {
			ae = f
		} else {
			if j == k {
				ac = base.B2i32(uint32(Z) < uint32(aa))
			} else {
				ac = base.B2i32(uint32(j) < uint32(k))
			}
			if P^ac != 0 {
				ad = h
			} else {
				ad = g
			}
			ae = ad
		}
		l = l1 + K
		n = l1 + L
		if uint32(b) < 8 {
			p = l1
			q = l
			r = n
		} else {
			Q = b & -8
			o = int32(uint32(b) >> 3)
			R = o * 14
			aG = Fn3684(m, l1, l1+Q, l1+R, o)
			a = m.M
			aH = Fn3684(m, l, l+Q, l+R, o)
			a = m.M
			aI = Fn3684(m, n, n+Q, n+R, o)
			a = m.M
			p = aG
			q = aH
			r = aI
		}
		af = 1
		ag = int32(*(*uint8)(unsafe.Add(a, uint32(p+af))))
		ah = int32(*(*uint8)(unsafe.Add(a, uint32(q+af))))
		s = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
		t = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
		if s == t {
			S = base.B2i32(uint32(ag) < uint32(ah))
		} else {
			S = base.B2i32(uint32(s) < uint32(t))
		}
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(r+1))))
		u = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
		if s == u {
			aj = base.B2i32(uint32(ag) < uint32(ai))
		} else {
			aj = base.B2i32(uint32(s) < uint32(u))
		}
		if S != aj {
			am = p
		} else {
			if t == u {
				ak = base.B2i32(uint32(ah) < uint32(ai))
			} else {
				ak = base.B2i32(uint32(t) < uint32(u))
			}
			if S^ak != 0 {
				al = r
			} else {
				al = q
			}
			am = al
		}
		v = l2 + K
		w = l2 + L
		if uint32(b) < 8 {
			y = l2
			z = v
			A = w
		} else {
			T = b & -8
			x = int32(uint32(b) >> 3)
			U = x * 14
			aJ = Fn3684(m, l2, l2+T, l2+U, x)
			a = m.M
			aK = Fn3684(m, v, v+T, v+U, x)
			a = m.M
			aL = Fn3684(m, w, w+T, w+U, x)
			a = m.M
			y = aJ
			z = aK
			A = aL
		}
		an = 1
		ao = int32(*(*uint8)(unsafe.Add(a, uint32(y+an))))
		ap = int32(*(*uint8)(unsafe.Add(a, uint32(z+an))))
		B = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
		C = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
		if B == C {
			V = base.B2i32(uint32(ao) < uint32(ap))
		} else {
			V = base.B2i32(uint32(B) < uint32(C))
		}
		aq = int32(*(*uint8)(unsafe.Add(a, uint32(A+1))))
		D = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
		if B == D {
			ar = base.B2i32(uint32(ao) < uint32(aq))
		} else {
			ar = base.B2i32(uint32(B) < uint32(D))
		}
		if V != ar {
			au = y
		} else {
			if C == D {
				as = base.B2i32(uint32(ap) < uint32(aq))
			} else {
				as = base.B2i32(uint32(C) < uint32(D))
			}
			if V^as != 0 {
				at = A
			} else {
				at = z
			}
			au = at
		}
		E = ae
		F = am
		G = au
	}
	av = 1
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(E+av))))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(F+av))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if H == I {
		W = base.B2i32(uint32(aw) < uint32(ax))
	} else {
		W = base.B2i32(uint32(H) < uint32(I))
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(G+1))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if H == J {
		az = base.B2i32(uint32(aw) < uint32(ay))
	} else {
		az = base.B2i32(uint32(H) < uint32(J))
	}
	if W != az {
		aC = E
	} else {
		if I == J {
			aA = base.B2i32(uint32(ax) < uint32(ay))
		} else {
			aA = base.B2i32(uint32(I) < uint32(J))
		}
		if W^aA != 0 {
			aB = G
		} else {
			aB = F
		}
		aC = aB
	}
	return aC
}
func Fn3686(m *base.Module, l0 int32, l1 int32) {
	var i, b, c, g, d, a, e, f, h int32
	i = m.G0
	b = i - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	g = 1000000
	if uint32(l1) < uint32(g) {
		goto b
	}
	d = g
c:
	if uint32(d) < uint32(c) {
		goto d
	}
	a = d
e:
	if uint32(a) < 513 {
		goto f
	}
	if 536870911 < uint32(c) {
		goto a
	}
	e = a << 3
	if 2147483645 <= uint32(e) {
		goto a
	}
	f = m.Env.Malloc(m, e)
	if f == 0 {
		goto g
	}
	Fn3687(m, l0, l1, f, a, base.B2i32(uint32(l1) < 65))
	m.Env.Free(m, f)
h:
	m.G0 = b + 4096
	return
g:
	Fn194(m, 4, e)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = m.G1
	Fn217(m, h+202154, 35, h+521508)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn3687(m, l0, l1, b, 512, base.B2i32(uint32(l1) < 65))
	goto h
b:
	d = l1
	goto c
d:
	a = c
	goto e
}
func Fn3689(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, K, f, L, g, c, N, O, aD, aE, aF, h, i, j, X, Y int32
	var Z, k, l, P, aa, n, ab, ac, ad, ae, o, p, d, Q, R, aG int32
	var aH, aI, q, r, s, af, ag, ah, t, u, S, ai, v, aj, ak, al int32
	var am, w, x, e, T, U, aJ, aK, aL, y, z, A, an, ao, ap, B int32
	var C, V, aq, D, ar, as, at, au, E, F, G, av, aw, ax, H, I int32
	var W, ay, J, az, aA, aB, aC int32
	if uint32(l3) < 8 {
		E = l0
		F = l1
		G = l2
	} else {
		b = int32(uint32(l3) >> 3)
		K = b << 5
		f = l0 + K
		L = b * 56
		g = l0 + L
		if uint32(b) < 8 {
			h = l0
			i = f
			j = g
		} else {
			c = int32(uint32(b) >> 3)
			N = c << 5
			O = c * 56
			aD = Fn3689(m, l0, l0+N, l0+O, c)
			a = m.M
			aE = Fn3689(m, f, f+N, f+O, c)
			a = m.M
			aF = Fn3689(m, g, g+N, g+O, c)
			a = m.M
			h = aD
			i = aE
			j = aF
		}
		X = 4
		Y = *(*int32)(unsafe.Add(a, uint32(h+X)))
		Z = *(*int32)(unsafe.Add(a, uint32(i+X)))
		k = *(*int32)(unsafe.Add(a, uint32(h)))
		l = *(*int32)(unsafe.Add(a, uint32(i)))
		if k == l {
			P = base.B2i32(uint32(Y) < uint32(Z))
		} else {
			P = base.B2i32(uint32(k) < uint32(l))
		}
		aa = *(*int32)(unsafe.Add(a, uint32(j+4)))
		n = *(*int32)(unsafe.Add(a, uint32(j)))
		if k == n {
			ab = base.B2i32(uint32(Y) < uint32(aa))
		} else {
			ab = base.B2i32(uint32(k) < uint32(n))
		}
		if P != ab {
			ae = h
		} else {
			if l == n {
				ac = base.B2i32(uint32(Z) < uint32(aa))
			} else {
				ac = base.B2i32(uint32(l) < uint32(n))
			}
			if P^ac != 0 {
				ad = j
			} else {
				ad = i
			}
			ae = ad
		}
		o = l1 + K
		p = l1 + L
		if uint32(b) < 8 {
			q = l1
			r = o
			s = p
		} else {
			d = int32(uint32(b) >> 3)
			Q = d << 5
			R = d * 56
			aG = Fn3689(m, l1, l1+Q, l1+R, d)
			a = m.M
			aH = Fn3689(m, o, o+Q, o+R, d)
			a = m.M
			aI = Fn3689(m, p, p+Q, p+R, d)
			a = m.M
			q = aG
			r = aH
			s = aI
		}
		af = 4
		ag = *(*int32)(unsafe.Add(a, uint32(q+af)))
		ah = *(*int32)(unsafe.Add(a, uint32(r+af)))
		t = *(*int32)(unsafe.Add(a, uint32(q)))
		u = *(*int32)(unsafe.Add(a, uint32(r)))
		if t == u {
			S = base.B2i32(uint32(ag) < uint32(ah))
		} else {
			S = base.B2i32(uint32(t) < uint32(u))
		}
		ai = *(*int32)(unsafe.Add(a, uint32(s+4)))
		v = *(*int32)(unsafe.Add(a, uint32(s)))
		if t == v {
			aj = base.B2i32(uint32(ag) < uint32(ai))
		} else {
			aj = base.B2i32(uint32(t) < uint32(v))
		}
		if S != aj {
			am = q
		} else {
			if u == v {
				ak = base.B2i32(uint32(ah) < uint32(ai))
			} else {
				ak = base.B2i32(uint32(u) < uint32(v))
			}
			if S^ak != 0 {
				al = s
			} else {
				al = r
			}
			am = al
		}
		w = l2 + K
		x = l2 + L
		if uint32(b) < 8 {
			y = l2
			z = w
			A = x
		} else {
			e = int32(uint32(b) >> 3)
			T = e << 5
			U = e * 56
			aJ = Fn3689(m, l2, l2+T, l2+U, e)
			a = m.M
			aK = Fn3689(m, w, w+T, w+U, e)
			a = m.M
			aL = Fn3689(m, x, x+T, x+U, e)
			a = m.M
			y = aJ
			z = aK
			A = aL
		}
		an = 4
		ao = *(*int32)(unsafe.Add(a, uint32(y+an)))
		ap = *(*int32)(unsafe.Add(a, uint32(z+an)))
		B = *(*int32)(unsafe.Add(a, uint32(y)))
		C = *(*int32)(unsafe.Add(a, uint32(z)))
		if B == C {
			V = base.B2i32(uint32(ao) < uint32(ap))
		} else {
			V = base.B2i32(uint32(B) < uint32(C))
		}
		aq = *(*int32)(unsafe.Add(a, uint32(A+4)))
		D = *(*int32)(unsafe.Add(a, uint32(A)))
		if B == D {
			ar = base.B2i32(uint32(ao) < uint32(aq))
		} else {
			ar = base.B2i32(uint32(B) < uint32(D))
		}
		if V != ar {
			au = y
		} else {
			if C == D {
				as = base.B2i32(uint32(ap) < uint32(aq))
			} else {
				as = base.B2i32(uint32(C) < uint32(D))
			}
			if V^as != 0 {
				at = A
			} else {
				at = z
			}
			au = at
		}
		E = ae
		F = am
		G = au
	}
	av = 4
	aw = *(*int32)(unsafe.Add(a, uint32(E+av)))
	ax = *(*int32)(unsafe.Add(a, uint32(F+av)))
	H = *(*int32)(unsafe.Add(a, uint32(E)))
	I = *(*int32)(unsafe.Add(a, uint32(F)))
	if H == I {
		W = base.B2i32(uint32(aw) < uint32(ax))
	} else {
		W = base.B2i32(uint32(H) < uint32(I))
	}
	ay = *(*int32)(unsafe.Add(a, uint32(G+4)))
	J = *(*int32)(unsafe.Add(a, uint32(G)))
	if H == J {
		az = base.B2i32(uint32(aw) < uint32(ay))
	} else {
		az = base.B2i32(uint32(H) < uint32(J))
	}
	if W != az {
		aC = E
	} else {
		if I == J {
			aA = base.B2i32(uint32(ax) < uint32(ay))
		} else {
			aA = base.B2i32(uint32(I) < uint32(J))
		}
		if W^aA != 0 {
			aB = G
		} else {
			aB = F
		}
		aC = aB
	}
	return aC
}
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, d, c, e, k, b, o, f, h, g, p, l, n, i int32
	if l2 == 0 {
		i = 4
		goto a
	}
	j = l2 << 4
	d = m.Env.Malloc(m, j)
	a = m.M
	if d == 0 {
		goto c
	}
	c = l1
	e = 0
	k = l2
d:
	if l2<<4 == e {
		i = d
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if b != 0 {
		goto e
	}
	h = 1
b:
	g = d + e
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(g+12))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(g+8))) = b
	*(*int32)(unsafe.Add(a, uint32(g+4))) = h
	l = 16
	n = k + -1
	if n != 0 {
		c = c + l
		e = e + l
		k = n
		goto d
	}
	i = d
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	return
f:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn194(m, 4, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = m.Env.Malloc(m, b)
	a = m.M
	if f == 0 {
		goto f
	}
	if b == 0 {
		h = f
		goto b
	}
	base.MemoryCopy(m, f, o, b)
	h = f
	goto b
}
func Fn3706(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, l, d, x, e, n, f, y, z, o, A, p, B, q, r, s int32
	var C, D, c, g, t, h, u, E, v, i, j, F, G, H, I, J int32
	var k, K, L, N, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if b == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d != b {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = x
	n = b
	f = l
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if y != z {
		goto a
	}
	o = 1
	A = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	p = 255
	B = int32(*(*uint8)(unsafe.Add(a, uint32(f+o))))
	if A&p != B&p {
		goto a
	}
	q = 2
	r = n + -1
	if r != 0 {
		e = e + q
		n = r
		f = f + q
		goto d
	}
b:
	return
a:
	s = b << 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(b) <= uint32(C-d) {
		k = d
		goto c
	}
	D = m.G0
	c = D - 16
	m.G0 = c
	g = b + d
	if uint32(b) <= uint32(g) {
		goto e
	}
	t = 0
	Fn257(m, t, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if s == 0 {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, K+k<<1, l, s)
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k + b
	Fn3212(m, l0)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if N != 0 {
		goto g
	}
	w = 0
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(w)
	goto b
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = J
	goto c
e:
	h = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	E = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = u << 1
	if uint32(g) < uint32(v) {
		goto j
	}
	i = g
k:
	if uint32(i) < uint32(h) {
		goto l
	}
	j = i
m:
	Fn3691(m, c+h, u, E, j, 1, 2)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != 1 {
		goto n
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, G, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	i = v
	goto k
l:
	j = h
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	m.G0 = c + 16
	goto i
g:
	w = L
	goto h
}
func Fn3719(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, f, a, e, c, d, g, h, j int32
	i = m.G0
	f = 64
	a = i - f
	m.G0 = a
	e = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e + 594732
	d = e + 594716
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 4
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 3
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 2
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	g = 5
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + g
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	h = 6
	j = Fn947(m, l1, e+462221, g, e+594748, h, a+12, h)
	b = m.M
	m.G0 = a + f
	return j
}
func Fn3743(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, h, i, j, k, w, l, c, n, d, e, o, p, x int32
	var q, r, s, t, u int32
	var v, y int64
	f = l0
	h = l0 + 8
	j = 0
	b = f
	g = h
	i = j
a:
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	c = base.I32_wrap_i64(v)
	if l == c {
		goto b
	}
	n = base.B2i32(uint32(c) < uint32(l))
c:
	if n != 1 {
		goto d
	}
	d = i
e:
	e = l0 + d
	y = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = y
	if d != 0 {
		goto f
	}
	s = l0
g:
	*(*int64)(unsafe.Add(a, uint32(s))) = v
d:
	t = 8
	u = g + t
	if u != l0+l1<<3 {
		f = g
		h = u
		j = i + t
		b = f
		g = h
		i = j
		goto a
	}
	return
b:
	n = base.B2i32(uint32(k) < uint32(w))
	goto c
h:
	s = l0 + p + 8
	goto g
f:
	o = -8
	p = d + o
	x = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	q = *(*int32)(unsafe.Add(a, uint32(e+o)))
	if q == c {
		goto i
	}
	r = base.B2i32(uint32(c) < uint32(q))
j:
	if r != 0 {
		d = p
		goto e
	}
	goto h
i:
	r = base.B2i32(uint32(k) < uint32(x))
	goto j
}
func Fn3748(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, f, g, o, p, q, r, C, h, s, t, u, i, j, d, v int32
	var w, e, D, k, x, y, z, E, F, l, n, G, H, A, b, I int32
	var J int32
	var B int64
	c = 0
	switch l2 {
	case 0:
		l = c
		n = c
		goto a
	case 1:
		d = c
		v = c
		goto b
	default:
	}
	f = 0
	g = l2
c:
	o = int32(uint32(g) >> 1)
	p = o + f
	q = 4
	r = l1 + p<<(uint(q)%32)
	C = *(*int32)(unsafe.Add(a, uint32(r)))
	h = *(*int32)(unsafe.Add(a, uint32(r+q)))
	if uint32(h) < uint32(l4) {
		goto d
	}
	s = l4
e:
	t = m.Env.Memcmp(m, C, l3, s)
	a = m.M
	if t != 0 {
		goto f
	}
	u = h - l4
g:
	if 0 < u {
		goto h
	}
	i = p
i:
	j = g - o
	if 1 < uint32(j) {
		f = i
		g = j
		goto c
	}
	d = i
	v = j
b:
	w = 4
	e = l1 + d<<(uint(w)%32)
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	k = *(*int32)(unsafe.Add(a, uint32(e+w)))
	if uint32(k) < uint32(l4) {
		goto j
	}
	x = l4
k:
	y = m.Env.Memcmp(m, D, l3, x)
	a = m.M
	if y != 0 {
		goto l
	}
	z = k - l4
m:
	if z != 0 {
		l = c
		n = v
		goto a
	}
	if uint32(l2) <= uint32(d) {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	F = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = F
	n = E
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	return
n:
	G = m.G1
	H = m.G0
	A = 32
	b = H - A
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	I = m.G2
	B = base.I64_extend_i32_u(I+A) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B | base.I64_extend_i32_u(b+12)
	J = m.G1
	Fn217(m, J+1375, b+16, G+572052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = h
	goto e
f:
	u = t
	goto g
h:
	i = f
	goto i
j:
	x = k
	goto k
l:
	z = y
	goto m
}
func Fn3751(m *base.Module, l0 int32) {
	a := m.M
	var e, c, b, d, f int32
	var g, h int64
	e = m.G0
	c = e - 16
	m.G0 = c
	b = m.Env.Malloc(m, int32(80))
	a = m.M
	if b != 0 {
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = 52776558145536
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = 35592393990239
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = 35386235559983
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = 35360465756200
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = 35227321769984
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = 24739011630720
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 687194767520
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = 571230650501
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = 137438953504
		*(*int64)(unsafe.Add(a, uint32(b))) = 55834574857
		d = 10
		*(*int32)(unsafe.Add(a, uint32(c))) = d
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(f)
		Fn3211(m, c)
		a = m.M
		g = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = c + 16
		return
	}
	Fn194(m, 4, 80)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3772(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var k, b, l, c, d, n, o, e, p, q, h, i, j, f, g int32
	var r, s, t, u, v, w, x int64
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch k {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
	b = m.Env.Malloc(m, int32(36))
	a = m.M
	if b == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	r = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
	t = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	f = b
	g = 11
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	return
b:
	m.Env.Free(m, h)
	a = m.M
	f = i
	g = j
	goto a
d:
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	h = e
	i = p
	j = q
	goto b
f:
	Fn2748(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2748(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = m.Env.Malloc(m, int32(24))
	a = m.M
	if c == 0 {
		goto f
	}
	v = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	d = 0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == d {
		f = c
		g = d
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = o
	i = c
	j = d
	goto b
}
func Fn3787(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, A, c, B, p, C, D, q, j, E, r, F, g, s, d int32
	var t, e, u, k, G, v, H, I, w, x, l, y, n, b, o, J int32
	var K, L, z, h, N int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(A)+80))
	if c == 0 {
		goto d
	}
	if uint32(c) < uint32(f) {
		goto g
	}
	if f == c {
		goto d
	}
h:
	N = m.G1
	Fn2785(m, i, f, c, f, N+535340)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	p = 0
	if uint32(f-c) < uint32(l2) {
		h = p
		goto a
	}
	C = m.Env.Memcmp(m, l1, i+c, l2)
	a = m.M
	if C != 0 {
		h = p
		goto a
	}
	D = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	q = base.B2i32(-65 < D)
	j = 1
	if l2 == j {
		g = q
		goto e
	}
	E = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	r = q + base.B2i32(-65 < E)
	if l2 == 2 {
		g = r
		goto e
	}
	F = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	g = r + base.B2i32(-65 < F)
e:
	if g == 0 {
		h = j
		goto a
	}
	s = g
i:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(d)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == e {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+88))
	k = *(*int32)(unsafe.Add(a, uint32(d)+84))
	G = Fn3196(m, l0)
	a = m.M
	if G != 10 {
		goto j
	}
	if k == -1 {
		goto k
	}
	v = 1
	w = v
	x = k + v
l:
	l = Fn3196(m, l0)
	a = m.M
	if 128 <= uint32(l) {
		goto m
	}
	n = 1
f:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = x
	b = n + t
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(e) {
		goto n
	}
	if b == e {
		goto c
	}
o:
	L = m.G1
	Fn258(m, o, e, b, e, L+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	B = int32(*(*int8)(unsafe.Add(a, uint32(i+c))))
	if B < -64 {
		goto h
	}
	goto d
a:
	return h
p:
	h = j
	goto a
q:
	z = s + -1
	if z != 0 {
		s = z
		goto i
	}
	goto p
b:
	goto q
k:
	I = m.G1
	Fn247(m, I+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	if u != -1 {
		w = u + 1
		x = k
		goto l
	}
	H = m.G1
	Fn247(m, H+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if !(2048 <= uint32(l)) {
		n = 2
		goto f
	}
	if uint32(l) < 65536 {
		goto r
	}
	y = 4
s:
	n = y
	goto f
r:
	y = 3
	goto s
c:
	if b == e {
		goto b
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(o+b))))
	if -1 < K {
		goto b
	}
	goto b
n:
	J = int32(*(*int8)(unsafe.Add(a, uint32(o+b))))
	if J < -64 {
		goto o
	}
	goto c
	goto c
}
func Fn3825(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, c, b, f, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		e = m.G0
		c = 16
		b = e - c
		m.G0 = b
		f = *(*int32)(unsafe.Add(a, uint32(l1)+12))
		g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
		Fn3824(m, b+8, f, g, h)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		k = Fn3822(m, l0, i, j)
		a = m.M
		m.G0 = b + c
		m.Env.Free(m, l0)
		a = m.M
		return k
	}
	return l0
}
func Fn3837(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, e, f, d, g, h, i, j, k, l, n, v, o, p, q int32
	var r, s, t, u int32
	b = l2
a:
	if b != 0 {
		goto b
	}
	u = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
d:
	u = b
	goto c
b:
	c = l1 + b
	e = -1
	f = c + e
	d = int32(*(*int8)(unsafe.Add(a, uint32(f))))
	if e < d {
		s = f
		t = d
		goto e
	}
	g = c + -2
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	i = base.I32_extend8_s(h)
	if i < -64 {
		goto f
	}
	q = g
	r = h & 31
g:
	s = q
	t = r<<6 | d&63
e:
	if t == 48 {
		b = s - l1
		goto a
	}
	goto d
f:
	j = c + -3
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	l = base.I32_extend8_s(k)
	if l < -64 {
		goto h
	}
	o = j
	p = k & 15
i:
	q = o
	r = p<<6 | i&63
	goto g
h:
	n = c + -4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	o = n
	p = v&7<<6 | l&63
	goto i
}
func Fn3859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, e, h, i, j, k, l, n, o, f, p, c, q int32
	d = 0
	g = m.G0
	b = g - 1040
	m.G0 = b
	e = 1024
	base.MemoryFill(m, b, d, e)
	h = m.Env.Strerror_r(m, l0, b, e)
	a = m.M
	if h < d {
		f = m.G1
		p = m.G0
		c = p - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 475741
		q = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(q)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = f + 595904
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn2772(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = m.Env.Strlen(m, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(b)+1028)) = i + 1
		j = m.G2
		*(*int32)(unsafe.Add(a, uint32(b)+1024)) = b
		*(*int64)(unsafe.Add(a, uint32(b)+1032)) = base.I64_extend_i32_u(j+432)<<32 | base.I64_extend_i32_u(b+1024)
		k = m.G1
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = Fn306(m, l, n, k+3861, b+1032)
		a = m.M
		m.G0 = b + 1040
		return o
	}
}
func Fn3863(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, i, d, e, r, s, t, j, u, h int32
	var b, k, l, n, o, p, q int64
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	b = *(*int64)(unsafe.Add(a, uint32(c)+8))
	k = 4294967295
	if uint64(b) < uint64(k) {
		l = b
	} else {
		l = k
	}
	i = g - base.I32_wrap_i64(l)
	if uint32(g) < uint32(i) {
		d = f
	} else {
		d = i
	}
	if uint32(l2) < uint32(d) {
		e = l2
	} else {
		e = d
	}
	if e == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		n = base.I64_extend_i32_u(g)
		if uint64(b) < uint64(n) {
			o = b
		} else {
			o = n
		}
		base.MemoryCopy(m, r+base.I32_wrap_i64(o), l1, e)
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b + base.I64_extend_i32_u(e)
	if uint32(l2) <= uint32(d) {
		h = f
	} else {
		s = m.G1
		p = *(*int64)(unsafe.Add(a, uint32(s)+uint32(_consts[83])))
		q = 255
		if p&q == q {
			h = f
		} else {
			t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			if t != 3 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				u = *(*int32)(unsafe.Add(a, uint32(j)+12))
				m.T0[u].(func(*base.Module, int32))(m, j)
				a = m.M
			}
			*(*int64)(unsafe.Add(a, uint32(l0))) = p
			h = 1
		}
	}
	return h
}
func Fn3919(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, g, h, c, i, d, j, k, l, n, b int32
	switch l1 + -2 {
	case 0:
		goto c
	case 1:
		goto d
	case 2:
		goto e
	case 3:
		goto f
	default:
	}
a:
	return 2
b:
	return b
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 1701603686 {
		goto a
	}
	b = 0
	goto b
d:
	c = 1
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	d = l0 + 2
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if (i^29559|(j^115))&65535 == 0 {
		b = c
		goto b
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if (k^29798|(l^112))&65535 == 0 {
		b = c
		goto b
	}
	goto a
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if h != 29559 {
		goto a
	}
	return 1
f:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if f^1886680168|(g^115) != 0 {
		goto a
	}
	return 1
e:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != 1886680168 {
		goto g
	}
	return 1
}
func Fn3925(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, g, h, i, d, j, e, k, l, n, b, c int32
	switch l2 + -2 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	case 3:
		goto g
	default:
	}
a:
	b = l1
	c = 0
b:
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(b)
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(c)
	return
c:
	b = 80
	c = 1
	goto b
e:
	d = 1
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	e = l1 + 2
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if (j^29559|(k^115))&65535 != 0 {
		goto h
	}
	b = 443
	c = d
	goto b
g:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if h^1886680168|(i^115) != 0 {
		goto a
	}
	b = 443
	c = 1
	goto b
d:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if g == 29559 {
		goto c
	}
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f != 1886680168 {
		goto a
	}
	goto c
h:
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if (l^29798|(n^112))&65535 != 0 {
		goto a
	}
	b = 21
	c = d
	goto b
}
