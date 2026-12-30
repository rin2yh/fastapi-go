//go:build !arm64 && !amd64

package p58

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p57"
	"unsafe"
)

func Fn186(m *base.Module) {
	a := m.M
	var v, d, j, e, k, l, n, o, w, p, f, b, q, x, g, h int32
	var r, s, t, i, y, c, z, u, A, B int32
	v = m.G0
	d = v - 16
	m.G0 = d
	j = m.G1
	e = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))))
	if e == 1 {
		goto c
	}
	k = e
d:
	*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = uint8(k)
	if e != 1 {
		goto a
	}
	l = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))))
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[1]))) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto e
	}
	w = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	if p == 0 {
		goto f
	}
	f = 0
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[2]))) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))) = uint8(f)
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[3])))
	x = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[4]))) = 17179869184
	g = f
g:
	h = *(*int32)(unsafe.Add(a, uint32(q+g)))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, h)
	a = m.M
b:
	t = g + 4
	if p<<2 != t {
		g = t
		goto g
	}
	if x == 0 {
		goto a
	}
	m.Env.Free(m, q)
	a = m.M
a:
	m.G0 = d + 16
	return
c:
	k = 0
	goto d
f:
	A = m.G1
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[1]))) = uint8(B)
	goto a
e:
	i = m.G1
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 39091
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d + 15
	z = m.G1
	u = z + 595224
	Fn784(m, 0, c+8, u, c+12, u, i+474870, 65, i+595640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn227(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, h, w, c, i, j, k, x, l, y, n, z int32
	var o, A, B, e, C, p, f, q, D, r, E, b, F, s, G int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		B = m.G0
		e = B - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			C = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(C+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		v = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < h {
		} else {
			w = m.G8
			*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			D = m.G1
			Fn167(m, D+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				E = m.G0
				b = E - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				F = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(F+s)<<32 | base.I64_extend_i32_u(b)
				G = m.G1
				Fn217(m, G+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				x = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < l {
				} else {
					y = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(y))) = n
					if n != 0 {
					} else {
						z = m.G8
						m.Env.X_Py_Dealloc(m, z)
						a = m.M
					}
				}
				o = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = A + -1
				return
			}
		}
	}
}
func Fn231(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, b, u, e, i, v, w, x, d, j, y, k, l, z, f, A int32
	var n, g, o, p, B, c, C, q, D, h, r, E, F, s, G int32
	t = m.G0
	b = t - 48
	m.G0 = b
	u = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if e <= -1 {
		goto a
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = e + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))))
	if v == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	w = m.G1
	Fn232(m, b, w+497616, l1, l2, b+44, 0)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x != 0 {
		goto c
	}
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 54
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 53425
	h = j + 497456
	r = d
e:
	E = *(*int32)(unsafe.Add(a, uint32(h+4)))
	F = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, r, E, F)
	a = m.M
f:
	s = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5]))) = G + -1
	m.G0 = b + 48
	return 0
g:
	p = m.G1
	B = m.G0
	c = B - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 205295
	C = m.G2
	q = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(C+q)<<32 | base.I64_extend_i32_u(c)
	D = m.G1
	Fn217(m, D+3861, c+q, p+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	z = m.G0
	f = z - 16
	m.G0 = f
	if e != -1 {
		goto h
	}
	A = m.G2
	n = 8
	g = m.G1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(A+n)<<32 | base.I64_extend_i32_u(g+525876)
	Fn217(m, g+3861, f+n, g+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 1 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+32))
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l != 0 {
		h = k
		r = l
		goto e
	}
	m.Env.PyErr_SetRaisedException(m, k)
	a = m.M
	goto f
h:
	o = m.G1
	Fn217(m, o+205496, 125, o+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, d, i, j, k, l, n, o, p, q, r, e, c, s, f int32
	var t int32
	var g, u int64
	h = m.G0
	b = h - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d == 0 {
		l = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(l+8)<<32 | base.I64_extend_i32_u(l1)
		n = m.G1
		Fn214(m, b, n+32302, b+32)
		a = m.M
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
		i = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = i
		j = m.G2
		g = base.I64_extend_i32_u(j+8) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = g | base.I64_extend_i32_u(l1)
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = g | base.I64_extend_i32_u(b+24)
		k = m.G1
		Fn214(m, b, k+32299, b+32)
		a = m.M
	}
	o = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(o+33)<<32 | base.I64_extend_i32_u(b)
	p = m.G1
	Fn214(m, b+12, p+34273, b+32)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+4))
		m.Env.Free(m, r)
		a = m.M
	}
	e = 12
	Fn3079(m, b+e, l2, l3)
	a = m.M
	c = m.Env.Malloc(m, e)
	a = m.M
	if c != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
		u = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(c))) = u
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
		t = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t + 525828
		m.G0 = b + 48
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn268(m *base.Module) int32 {
	a := m.M
	var t, b, g, c, i, f, j, k, l, n, o, p, h, u, d, q int32
	var r, v int32
	var e, w, x, y, z, A, B, C, D, s int64
	t = m.G0
	b = t - 80
	m.G0 = b
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e
	g = m.Wasi_snapshot_preview1.Random_get(m, b+8, int32(64))
	a = m.M
	if g != 0 {
		l = 0
		n = l - g
		if n < l {
			o = n
		} else {
			o = 65538
		}
		if g < 65536 {
			p = o
		} else {
			p = 65538
		}
		*(*int32)(unsafe.Add(a, uint32(b)+76)) = p
		h = m.G1
		u = m.G0
		d = u - 32
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25
		*(*int32)(unsafe.Add(a, uint32(d))) = h + 202552
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 523908
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 76
		q = m.G2
		s = 32
		r = 8
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(q+28)<<(uint(s)%64) | base.I64_extend_i32_u(d+r)
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(q+r)<<(uint(s)%64) | base.I64_extend_i32_u(d)
		v = m.G1
		Fn217(m, v+3518, d+16, h+523924)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = m.Env.Malloc(m, int32(64))
		a = m.M
		if c == 0 {
			Fn2748(m, 64, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			w = *(*int64)(unsafe.Add(a, uint32(b)+64))
			*(*int64)(unsafe.Add(a, uint32(c)+56)) = w
			x = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(c)+48)) = x
			y = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(c)+40)) = y
			z = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(c)+32)) = z
			A = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = A
			B = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = B
			C = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = C
			D = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(c))) = D
			i = m.G1
			f = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6])))
			if f != 0 {
				j = f
			} else {
				j = c
			}
			*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[6]))) = j
			if f != 0 {
				m.Env.Free(m, c)
				a = m.M
				k = f
			} else {
				k = c
			}
			m.G0 = b + 80
			return k
		}
	}
}
func Fn273(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, r, c, j, s, d, t, u, v, w, x, e, k, y, l, b int32
	var z, f, n, g, o, p, A, h, q int32
	var B, C, D, E, F, G, H, I int64
	i = 0
	r = m.G0
	c = r - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	j = m.Env.PyDict_GetItemRef(m, l1, l2, c+12)
	a = m.M
	if j < i {
		goto b
	}
	if j == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	h = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = c + 64
	return
d:
	q = 4
	Fn2748(m, q, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = n + 1
f:
	g = m.Env.Malloc(m, int32(4))
	a = m.M
	if g == 0 {
		goto d
	}
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	p = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = p
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = A + 499884
	h = p
	goto a
b:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto g
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(d)+4))
	v = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if v == 2 {
		goto h
	}
	Fn187(m, c+63)
	a = m.M
h:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	if u == x {
		goto e
	}
	e = c + 24
	k = 0
	y = m.G0
	l = 48
	b = y - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(k)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
	Fn3039(m, b+36, b+47)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = E
	m.G0 = b + l
i:
	f = c + 24
	F = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	h = 1
	goto a
g:
	Fn189(m, c+24)
	a = m.M
	goto i
}
func Fn300(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, e, l, f, n, o, p, q, r, s, g, h, i, c int32
	var t, u, v, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var d int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		E = m.G1
		F = *(*int32)(unsafe.Add(a, uint32(l1)))
		G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		H = *(*int32)(unsafe.Add(a, uint32(G)+12))
		I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+203492, 16)
		a = m.M
		d = I
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
		e = m.G1
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		f = 8
		n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		o = *(*int32)(unsafe.Add(a, uint32(n)+12))
		p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, e+203508, f)
		a = m.M
		q = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(q)
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
		r = m.G2
		s = Fn302(m, b+f, e+203516, 6, b+4, r+38)
		a = m.M
		g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
		i = g | h
		if g != 1 {
			d = i
		} else {
			if h&1 != 0 {
				d = i
			} else {
				c = *(*int32)(unsafe.Add(a, uint32(s)))
				t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
				if t&128 != 0 {
					z = m.G1
					A = *(*int32)(unsafe.Add(a, uint32(c)))
					B = *(*int32)(unsafe.Add(a, uint32(c)+4))
					C = *(*int32)(unsafe.Add(a, uint32(B)+12))
					D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+208778, 1)
					a = m.M
					d = D
				} else {
					u = m.G1
					v = *(*int32)(unsafe.Add(a, uint32(c)))
					w = *(*int32)(unsafe.Add(a, uint32(c)+4))
					x = *(*int32)(unsafe.Add(a, uint32(w)+12))
					y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, u+75474, 2)
					a = m.M
					d = y
				}
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn353(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, c, n, o, p, d, q, r, s, e, t, u, v, w, x, f int32
	var h, y, i, b, z, g int32
	var j, A float64
	var B, C, D, E, F, G, H, I, k int64
	l = m.G0
	c = l - 48
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = m.G20
	if n == o {
		goto b
	}
	p = m.G20
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d {
		goto a
	}
	q = m.G20
	*(*int32)(unsafe.Add(a, uint32(q))) = d + 1
	if d == 1073741823 {
		goto a
	}
	r = m.G20
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	if d != 0 {
		goto a
	}
	s = m.G20
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
a:
	j = m.Env.PyFloat_AsDouble(m, l1)
	a = m.M
	if base.F64_eq(j, float64(-1)) != 0 {
		goto c
	}
d:
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = j
e:
	k = 0
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 48
	return
c:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto d
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(e)+4))
	v = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if v == 2 {
		goto g
	}
	Fn187(m, c+47)
	a = m.M
g:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	if u != x {
		goto h
	}
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = *(*float64)(unsafe.Add(a, uint32(l1)+8))
	*(*float64)(unsafe.Add(a, uint32(l0)+8)) = A
	goto e
h:
	f = c + 8
	h = 0
	y = m.G0
	i = 48
	b = y - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
	Fn3039(m, b+36, b+47)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	m.G0 = b + i
	g = c + 8
	F = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	k = 1
	goto f
}
func Fn375(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, g, o, d, p, q, r, s, t, h, e, i, f, u, c int32
	var j, k, v int32
	var w, x, y, z, l int64
	n = m.G0
	b = n - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = Fn448(m, g)
	a = m.M
	if o != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 60672
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if p != 2 {
		goto b
	}
	q = m.G1
	h = q + 604904
c:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
e:
	m.G0 = b + 96
	return
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	f = m.G1
	u = m.G0
	c = u - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 492800
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	j = m.G2
	l = 32
	k = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(j+28)<<(uint(l)%64) | base.I64_extend_i32_u(c+k)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(j+k)<<(uint(l)%64) | base.I64_extend_i32_u(c)
	v = m.G1
	Fn217(m, v+3518, c+16, f+515212)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto e
b:
	r = m.G1
	Fn449(m, b+48, r+604900, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = t
	goto c
}
func Fn390(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, g, o, d, p, q, r, s, t, h, e, i, f, u, c int32
	var j, k, v int32
	var w, x, y, z, l int64
	n = m.G0
	b = n - 96
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = m.Env.PyIter_Check(m, g)
	a = m.M
	if 0 < o {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	d = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 43446
	p = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if p != 2 {
		goto b
	}
	q = m.G1
	h = q + 604884
c:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
e:
	m.G0 = b + 96
	return
f:
	w = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = z
	f = m.G1
	u = m.G0
	c = u - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 492800
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	j = m.G2
	l = 32
	k = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(j+28)<<(uint(l)%64) | base.I64_extend_i32_u(c+k)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(j+k)<<(uint(l)%64) | base.I64_extend_i32_u(c)
	v = m.G1
	Fn217(m, v+3518, c+16, f+494848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto e
b:
	r = m.G1
	Fn449(m, b+48, r+604880, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if s != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+52))
	h = t
	goto c
}
func Fn394(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var i, a, j, k, l, d, e, n, o, p, q, r int32
	var f, s, c float64
	var g, h, t, u int64
	i = m.G0
	a = i - 80
	m.G0 = a
	f = m.Env.PyComplex_RealAsDouble(m, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+8)) = f
	s = m.Env.PyComplex_ImagAsDouble(m, l1)
	b = m.M
	*(*float64)(unsafe.Add(b, uint32(a)+16)) = s
	j = m.G2
	g = base.I64_extend_i32_u(j+51) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g | base.I64_extend_i32_u(a+16)
	k = m.G1
	Fn214(m, a+24, k+28966, a+56)
	b = m.M
	if base.F64_eq(f, float64(0)) != 0 {
		goto a
	}
	*(*int64)(unsafe.Add(b, uint32(a)+36)) = 1
	c = *(*float64)(unsafe.Add(b, uint32(a)+16))
	if base.F64_ne(c, c) != 0 {
		goto b
	}
	if base.I64_reinterpret_f64(c) < 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 1
	l = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l + 75224
c:
	d = 8
	*(*int64)(unsafe.Add(b, uint32(a)+56)) = g | base.I64_extend_i32_u(a+d)
	e = m.G2
	h = 32
	*(*int64)(unsafe.Add(b, uint32(a)+72)) = base.I64_extend_i32_u(e+33)<<(uint(h)%64) | base.I64_extend_i32_u(a+24)
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = base.I64_extend_i32_u(e+d)<<(uint(h)%64) | base.I64_extend_i32_u(a+36)
	n = m.G1
	Fn214(m, a+44, n+299, a+56)
	b = m.M
	o = *(*int32)(unsafe.Add(b, uint32(a)+24))
	if o == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(b, uint32(a)+28))
	m.Env.Free(m, p)
	b = m.M
d:
	q = *(*int32)(unsafe.Add(b, uint32(a)+52))
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = q
	t = *(*int64)(unsafe.Add(b, uint32(a)+44))
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = t
a:
	r = *(*int32)(unsafe.Add(b, uint32(a)+32))
	*(*int32)(unsafe.Add(b, uint32(l0)+8)) = r
	u = *(*int64)(unsafe.Add(b, uint32(a)+24))
	*(*int64)(unsafe.Add(b, uint32(l0))) = u
	m.G0 = a + 80
	return
}
func Fn396(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, e, f, n, o, c, p, g, h, i, j, d, q, k, r int32
	var s int64
	l = m.G0
	b = l - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	}
	f = b + 12
	Fn349(m, f, l1)
	a = m.M
	n = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(n+43)<<32 | base.I64_extend_i32_u(f)
	o = m.G1
	Fn214(m, b, o+2938, b+24)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch p + 1 {
	case 0:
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
	case 1:
	default:
		m.Env.Free(m, c)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
	} else {
		j = i + -1
		*(*int32)(unsafe.Add(a, uint32(l1))) = j
		if j != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, l1)
			a = m.M
		}
	}
	d = m.Env.Malloc(m, int32(12))
	a = m.M
	if d != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
		s = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(d))) = s
		k = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(k)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
		r = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = r + 493424
		m.G0 = b + 32
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn422(m *base.Module, l0 int32) {
	a := m.M
	var f, s, t, g, h, e, i, u, d, v, j, k, l, w, n, b int32
	var x, y, o, p, z, A, c, B, C, q, r int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 2 {
		goto c
	}
	if f != 0 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = t
f:
	m.Env.Free(m, n)
	a = m.M
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
		goto a
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if 0 < y {
		goto g
	}
	Fn224(m, b)
	a = m.M
a:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if z < 1 {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.Env.Free(m, A)
	a = m.M
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if c == 0 {
		goto b
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[5])))
	if 0 < C {
		goto i
	}
	Fn224(m, c)
	a = m.M
	return
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto j
	}
	e = g
	i = h
k:
	u = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if 0 < v {
		goto l
	}
	Fn224(m, d)
	a = m.M
d:
	l = i + -1
	if l != 0 {
		e = e + 4
		i = l
		goto k
	}
j:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w == 0 {
		goto c
	}
	n = g
	goto f
l:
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
	goto d
g:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
b:
	return
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
}
func Fn442(m *base.Module) int32 {
	a := m.M
	var l, b, n, f, o, p, h, q, r, i, j, s, t, g, u, c int32
	var v, w, x, k, y, d, z, A, e int32
	l = m.G0
	b = l - 16
	m.G0 = b
	n = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[5])))
	if 0 < f {
		goto b
	}
	if f == -1 {
		goto c
	}
	o = m.G1
	p = m.Env.Py_IsInitialized(m)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[11]))))
	if p == 0 {
		goto d
	}
	if h&255 == 3 {
		goto e
	}
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(q)
	Fn3029(m, b+14)
	a = m.M
e:
	r = m.Env.Py_IsFinalizing(m)
	a = m.M
	if r != 0 {
		goto f
	}
g:
	A = Fn3031(m)
	a = m.M
	e = A
a:
	m.G0 = b + 16
	return e
f:
	k = m.G1
	y = m.G0
	d = y - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 127
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 205185
	z = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k + 525900
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if h&255 == 3 {
		goto g
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(w)
	Fn3030(m, b+15)
	a = m.M
	x = Fn3031(m)
	a = m.M
	e = x
	goto a
c:
	t = m.G2
	g = m.G1
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(t+8)<<32 | base.I64_extend_i32_u(g+525876)
	u = m.G0
	c = u - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 3861
	v = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = g + 525884
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = f + 1
	j = 2
	s = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))))
	if s == 0 {
		e = j
		goto a
	}
	Fn186(m)
	a = m.M
	e = j
	goto a
}
func Fn450(m *base.Module, l0 int32) {
	a := m.M
	var q, c, r, g, s, t, u, h, i, j, k, v, l, d, w, x int32
	var y, z, A, e, n, B, o, b, C, f, p int32
	var D, E, F, G, H, I, J, K int64
	q = m.G0
	c = q - 48
	m.G0 = c
	r = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[12])))
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
c:
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = c + 48
	return
b:
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[12])))
	if t != 0 {
		goto a
	}
	u = m.G1
	h = m.Env.PyCapsule_Import(m, u+30926, int32(1))
	a = m.M
	if h == 0 {
		goto a
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	if j != 0 {
		goto e
	}
	k = h
f:
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[12]))) = k
a:
	v = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[12])))
	if l == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	goto c
e:
	k = j
	goto f
g:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto h
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[7])))
	if y == 2 {
		goto i
	}
	Fn187(m, c+47)
	a = m.M
i:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[8])))
	if x == A {
		goto j
	}
	e = c + 8
	n = 0
	B = m.G0
	o = 48
	b = B - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(C)
	Fn3039(m, b+36, b+47)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	m.G0 = b + o
k:
	f = c + 8
	H = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	p = 1
	goto d
j:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn189(m, c+8)
	a = m.M
	goto k
}
func Fn509(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c == -1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if e == 0 {
		} else {
			b = d
			f = e
			for {
				Fn508(m, b)
				a = m.M
				g = f + -1
				if g != 0 {
					b = b + 36
					f = g
					continue
				}
				break
				break
			}
		}
		if c == 0 {
		} else {
			m.Env.Free(m, d)
			a = m.M
		}
	}
	return
}
func Fn512(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, h, w, c, i, j, k, x, l, y, n, z int32
	var o, A, B, e, C, p, f, q, D, r, E, b, F, s, G int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		B = m.G0
		e = B - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			C = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(C+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn487(m, l0+8)
		a = m.M
		v = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < h {
		} else {
			w = m.G8
			*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			D = m.G1
			Fn167(m, D+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				E = m.G0
				b = E - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				F = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(F+s)<<32 | base.I64_extend_i32_u(b)
				G = m.G1
				Fn217(m, G+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				x = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < l {
				} else {
					y = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(y))) = n
					if n != 0 {
					} else {
						z = m.G8
						m.Env.X_Py_Dealloc(m, z)
						a = m.M
					}
				}
				o = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = A + -1
				return
			}
		}
	}
}
func Fn524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, d, f, e, l, n, D, o, p, g, q, r, s, t, u int32
	var E, F, v, h, c, w, G, x, y, z, H, i, j, A, I, J int32
	var k, B, K int32
	C = m.G0
	b = C - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(d) < 1000 {
		h = 10
		c = d
		goto a
	}
	f = 10
	e = d
b:
	l = b + 6 + f
	n = -4
	D = m.G1
	o = D + 489912
	p = 10000
	g = base.I32_div_u_s(e, p)
	q = e - g*p
	r = 65535
	s = 100
	t = base.I32_div_u_s(q&r, s)
	u = 1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(o+t<<(uint(u)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(o+(q-t*s)&r<<(uint(u)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l+-2))) = uint16(F)
	v = f + n
	if 9999999 < uint32(e) {
		f = v
		e = g
		goto b
	}
	h = v
	c = g
a:
	if 9 < uint32(c) {
		goto c
	}
	i = c
	j = h
d:
	if d == 0 {
		goto e
	}
	if i == 0 {
		k = j
		goto f
	}
e:
	A = j + -1
	I = m.G1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+489912+i<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+6+A))) = uint8(J)
	k = A
f:
	B = 1
	K = Fn789(m, l1, B, B, 0, b+6+k, 10-k)
	a = m.M
	m.G0 = b + 16
	return K
c:
	w = h + -2
	G = m.G1
	x = 65535
	y = 100
	z = base.I32_div_u_s(c&x, y)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G+489912+(c-z*y)&x<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+6+w))) = uint16(H)
	i = z
	j = w
	goto d
}
func Fn533(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, d, c, j, l, e, n, o, f, u, v, w, x, y, g, p int32
	var z, q, b, A, k, r, h, i, s int32
	var B, C, D, E, F, G, H, I int64
	t = m.G0
	d = t - 48
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		e = j
		goto c
	}
	l = j + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	e = l
c:
	if c == l1 {
		goto d
	}
	if 1073741823 < e {
		goto b
	}
	n = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
b:
	o = m.Env.PyObject_IsInstance(m, l2, l1)
	a = m.M
	if -1 < o {
		goto e
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto f
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if w == 2 {
		goto g
	}
	Fn187(m, d+47)
	a = m.M
g:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	if v == y {
		goto h
	}
	g = d + 8
	p = 0
	z = m.G0
	q = 48
	b = z - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(A)
	Fn3039(m, b+36, b+47)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = E
	m.G0 = b + q
i:
	h = d + 8
	F = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	s = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	m.G0 = d + 48
	return
h:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(i)
	s = 0
	goto j
e:
	i = base.B2i32(o == 1)
	goto a
f:
	Fn189(m, d+8)
	a = m.M
	goto i
d:
	k = 0
	if 1073741823 < e {
		i = k
		goto a
	}
	r = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		i = k
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	i = k
	goto a
}
func Fn579(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, c, g, q, d, r, s, t, u, v, e, h, w, i, b, x int32
	var f, j, k, l, n int32
	var y, z, A, B, C, D, E, F, o int64
	p = m.G0
	c = p - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	q = m.Env.PyDict_SetItem(m, l1, l2, l3)
	a = m.M
	if -1 < q {
		o = 0
		goto d
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if t == 2 {
		goto f
	}
	Fn187(m, c+47)
	a = m.M
f:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if s == v {
		goto g
	}
	e = c + 8
	h = 0
	w = m.G0
	i = 48
	b = w - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	m.G0 = b + i
h:
	f = c + 8
	C = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	o = 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	if n != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b:
	m.G0 = c + 48
	return
g:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn189(m, c+8)
	a = m.M
	goto h
}
func Fn584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, i, f, n, o, p, q, r, g, j, s, k, b, t, h int32
	var u, v, d, e, w, x int32
	var y, z, A, B, C, D, E, F int64
	l = m.G0
	c = l - 48
	m.G0 = c
	if l3&255 == 1 {
		goto b
	}
	i = m.Env.PyObject_IsInstance(m, l2, l1)
	a = m.M
	if -1 < i {
		goto c
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto d
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(f)+4))
	p = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[7])))
	if p == 2 {
		goto e
	}
	Fn187(m, c+47)
	a = m.M
e:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[8])))
	if o == r {
		goto f
	}
	g = c + 8
	j = 0
	s = m.G0
	k = 48
	b = s - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(t)
	Fn3039(m, b+36, b+47)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = B
	m.G0 = b + k
g:
	h = c + 8
	C = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
a:
	m.G0 = c + 48
	return
f:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e < 1073741824 {
		goto h
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(d == l1))
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(i == 1))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	goto a
d:
	Fn189(m, c+8)
	a = m.M
	goto g
h:
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(base.B2i32(d == l1))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
	if e == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn593(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, j, u, v, w, k, x, y, e, l, f, n, g, o, p int32
	var q, r, z, c, A, s, B, d, C, h, i int32
	t = m.G0
	b = t - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j != 0 {
		goto c
	}
	h = l1
	i = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = b + 16
	return
c:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u != v {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if w == -1 {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	x = m.Env.PyDict_Next(m, j, l1+4, b+8, b+12)
	a = m.M
	if x == k {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = y + -1
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		h = f
		i = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = n + 1
	h = f
	i = e
	goto a
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	s = m.G1
	B = m.G0
	d = B - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s + 50868
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = s + 495604
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1
	r = m.G1
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 81
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = r + 50908
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r + 495620
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
b:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = q
	h = l1
	i = q
	goto a
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, c, h, i, q, d, r, s, t, u, v, w, j, e, k, x int32
	var l, b, y, f, g, n, o int32
	var z, A, B, C, D, E, F, G int64
	p = m.G0
	c = p - 64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	q = m.Env.PyObject_GetOptionalAttr(m, l1, l2, c+12)
	a = m.M
	switch q {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto g
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if t == 2 {
		goto h
	}
	Fn187(m, c+63)
	a = m.M
h:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if s != v {
		goto i
	}
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b:
	m.G0 = c + 64
	return
c:
	f = c + 24
	D = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	g = 1
	goto a
g:
	Fn189(m, c+24)
	a = m.M
	goto c
i:
	e = c + 24
	k = 0
	x = m.G0
	l = 48
	b = x - l
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(k)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
	Fn3039(m, b+36, b+47)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = C
	m.G0 = b + l
	goto c
e:
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	g = j
	goto a
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	g = i
	goto a
}
func Fn703(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, c, g, K, j, L, N, O, k, l, P, n, h int32
	var w, Q, e, R, S, o, x, i, y, z, T, U, V, A, p, q int32
	var r, B, f, W, s, X, t, Y, Z, aa, ab, ac, ad, ae, C, af int32
	var ag, D, u, ah, d, E, F, ai int32
	var v, aj, ak, G int64
	H = m.G0
	b = H - 64
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I == 1 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if J == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = K + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = N
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != f {
		t = f
		goto e
	}
	s = 1
	Fn255(m, c, f, s, s, s)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = X
e:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = 93
	*(*uint8)(unsafe.Add(a, uint32(Z+t))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 255 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ad = Fn756(m, b+24, b+44)
	a = m.M
	if ad != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	if v&255 != 3 {
		goto g
	}
	C = base.I32_wrap_i64(int64(uint64(v) >> 32))
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.T0[af].(func(*base.Module, int32))(m, C)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
h:
	m.G0 = b + 64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
f:
	u = m.G1
	ah = m.G0
	d = ah - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	E = m.G2
	G = 32
	F = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(E+28)<<(uint(G)%64) | base.I64_extend_i32_u(d+F)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(E+F)<<(uint(G)%64) | base.I64_extend_i32_u(d)
	ai = m.G1
	Fn217(m, ai+3518, d+16, u+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G1
	Fn217(m, D+211340, 81, D+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != k {
		n = k
		goto i
	}
	l = 1
	Fn255(m, c, k, l, l, l)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = P
i:
	h = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(w+n))) = uint8(Q)
	if j == 0 {
		f = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = h
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	o = S
	x = j
	i = h
	y = w
j:
	if uint32(e) <= uint32(o-i) {
		A = o
		p = i
		q = y
		goto k
	}
	z = 1
	Fn255(m, c, i, e, z, z)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = U
	p = V
	q = T
k:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, q+p, R, e)
l:
	r = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	B = x + -1
	if B != 0 {
		o = A
		x = B
		i = r
		y = q
		goto j
	}
	f = r
	goto a
}
func Fn705(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, c, g, K, j, L, N, O, k, l, P, n, h int32
	var w, Q, e, R, S, o, x, i, y, z, T, U, V, A, p, q int32
	var r, B, f, W, s, X, t, Y, Z, aa, ab, ac, ad, ae, C, af int32
	var ag, D, u, ah, d, E, F, ai int32
	var v, aj, ak, G int64
	H = m.G0
	b = H - 64
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I == 1 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if J == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = K + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = N
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != f {
		t = f
		goto e
	}
	s = 1
	Fn255(m, c, f, s, s, s)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = X
e:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = 125
	*(*uint8)(unsafe.Add(a, uint32(Z+t))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 255 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ad = Fn756(m, b+24, b+44)
	a = m.M
	if ad != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	if v&255 != 3 {
		goto g
	}
	C = base.I32_wrap_i64(int64(uint64(v) >> 32))
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.T0[af].(func(*base.Module, int32))(m, C)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
h:
	m.G0 = b + 64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
f:
	u = m.G1
	ah = m.G0
	d = ah - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	E = m.G2
	G = 32
	F = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(E+28)<<(uint(G)%64) | base.I64_extend_i32_u(d+F)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(E+F)<<(uint(G)%64) | base.I64_extend_i32_u(d)
	ai = m.G1
	Fn217(m, ai+3518, d+16, u+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G1
	Fn217(m, D+211340, 81, D+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != k {
		n = k
		goto i
	}
	l = 1
	Fn255(m, c, k, l, l, l)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = P
i:
	h = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(w+n))) = uint8(Q)
	if j == 0 {
		f = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = h
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	o = S
	x = j
	i = h
	y = w
j:
	if uint32(e) <= uint32(o-i) {
		A = o
		p = i
		q = y
		goto k
	}
	z = 1
	Fn255(m, c, i, e, z, z)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = U
	p = V
	q = T
k:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, q+p, R, e)
l:
	r = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	B = x + -1
	if B != 0 {
		o = A
		x = B
		i = r
		y = q
		goto j
	}
	f = r
	goto a
}
func Fn708(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, c, g, L, N, h, t, O, i, u, P, Q, j, k int32
	var R, l, v, S, n, w, x, e, T, U, o, f, y, z, A, V int32
	var W, X, B, p, q, C, D, Y, Z, aa, ab, ac, E, ad, ae, af int32
	var F, r, ag, d, G, H, ah int32
	var s, ai, aj, I int64
	J = m.G0
	b = J - 64
	m.G0 = b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if L == 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(N-h) {
		i = h
		goto d
	}
	t = 1
	Fn255(m, c, h, 2, t, t)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = O
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = 2604
	*(*uint16)(unsafe.Add(a, uint32(u+i))) = uint16(P)
	n = i + 2
	w = u
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	f = n
	y = w
	z = x
f:
	if uint32(e) <= uint32(o-f) {
		B = o
		p = f
		q = y
		goto g
	}
	A = 1
	Fn255(m, c, f, e, A, A)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = W
	p = X
	q = V
g:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, q+p, T, e)
h:
	C = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	D = z + -1
	if D != 0 {
		o = B
		f = C
		y = q
		z = D
		goto f
	}
a:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z == 255 {
		goto i
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ab = Fn756(m, b+24, b+44)
	a = m.M
	if ab != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	if s&255 != 3 {
		goto k
	}
	E = base.I32_wrap_i64(int64(uint64(s) >> 32))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.T0[ad].(func(*base.Module, int32))(m, E)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
l:
	m.G0 = b + 64
	return
j:
	r = m.G1
	ag = m.G0
	d = ag - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	G = m.G2
	I = 32
	H = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(G+28)<<(uint(I)%64) | base.I64_extend_i32_u(d+H)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(G+H)<<(uint(I)%64) | base.I64_extend_i32_u(d)
	ah = m.G1
	Fn217(m, ah+3518, d+16, r+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G1
	Fn217(m, F+211340, 81, F+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != j {
		l = j
		goto m
	}
	k = 1
	Fn255(m, c, j, k, k, k)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = R
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = 10
	*(*uint8)(unsafe.Add(a, uint32(v+l))) = uint8(S)
	n = l + 1
	w = v
	goto e
i:
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(af)
	Fn718(m, l0, c, l2, l3)
	a = m.M
	goto l
}
func Fn731(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, c, g, K, j, L, N, O, k, l, P, n, h int32
	var w, Q, e, R, S, o, x, i, y, z, T, U, V, A, p, q int32
	var r, B, f, W, s, X, t, Y, Z, aa, ab, ac, ad, ae, C, af int32
	var ag, D, u, ah, d, E, F, ai int32
	var v, aj, ak, G int64
	H = m.G0
	b = H - 64
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I == 1 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if J == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = K + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = N
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != f {
		t = f
		goto e
	}
	s = 1
	Fn255(m, c, f, s, s, s)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = X
e:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = 93
	*(*uint8)(unsafe.Add(a, uint32(Z+t))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 255 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ad = Fn756(m, b+24, b+44)
	a = m.M
	if ad != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	if v&255 != 3 {
		goto g
	}
	C = base.I32_wrap_i64(int64(uint64(v) >> 32))
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.T0[af].(func(*base.Module, int32))(m, C)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
h:
	m.G0 = b + 64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
f:
	u = m.G1
	ah = m.G0
	d = ah - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	E = m.G2
	G = 32
	F = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(E+28)<<(uint(G)%64) | base.I64_extend_i32_u(d+F)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(E+F)<<(uint(G)%64) | base.I64_extend_i32_u(d)
	ai = m.G1
	Fn217(m, ai+3518, d+16, u+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G1
	Fn217(m, D+211340, 81, D+516052)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != k {
		n = k
		goto i
	}
	l = 1
	Fn255(m, c, k, l, l, l)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = P
i:
	h = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(w+n))) = uint8(Q)
	if j == 0 {
		f = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = h
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	o = S
	x = j
	i = h
	y = w
j:
	if uint32(e) <= uint32(o-i) {
		A = o
		p = i
		q = y
		goto k
	}
	z = 1
	Fn255(m, c, i, e, z, z)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = U
	p = V
	q = T
k:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, q+p, R, e)
l:
	r = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	B = x + -1
	if B != 0 {
		o = A
		x = B
		i = r
		y = q
		goto j
	}
	f = r
	goto a
}
func Fn733(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var H, b, I, J, c, g, K, j, L, N, O, k, l, P, n, h int32
	var w, Q, e, R, S, o, x, i, y, z, T, U, V, A, p, q int32
	var r, B, f, W, s, X, t, Y, Z, aa, ab, ac, ad, ae, C, af int32
	var ag, D, u, ah, d, E, F, ai int32
	var v, aj, ak, G int64
	H = m.G0
	b = H - 64
	m.G0 = b
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if I == 1 {
		goto c
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if J == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	K = *(*int32)(unsafe.Add(a, uint32(g)+8))
	j = K + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = j
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if L != 0 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = N
a:
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	if W != f {
		t = f
		goto e
	}
	s = 1
	Fn255(m, c, f, s, s, s)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	t = X
e:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aa = 125
	*(*uint8)(unsafe.Add(a, uint32(Z+t))) = uint8(aa)
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ab == 255 {
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	ac = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ac + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ad = Fn756(m, b+24, b+44)
	a = m.M
	if ad != 0 {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ae
	aj = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aj
	if v&255 != 3 {
		goto g
	}
	C = base.I32_wrap_i64(int64(uint64(v) >> 32))
	af = *(*int32)(unsafe.Add(a, uint32(C)+12))
	m.T0[af].(func(*base.Module, int32))(m, C)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ag
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
h:
	m.G0 = b + 64
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
f:
	u = m.G1
	ah = m.G0
	d = ah - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = u + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = u + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	E = m.G2
	G = 32
	F = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(E+28)<<(uint(G)%64) | base.I64_extend_i32_u(d+F)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(E+F)<<(uint(G)%64) | base.I64_extend_i32_u(d)
	ai = m.G1
	Fn217(m, ai+3518, d+16, u+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G1
	Fn217(m, D+211340, 81, D+517452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if O != k {
		n = k
		goto i
	}
	l = 1
	Fn255(m, c, k, l, l, l)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	n = P
i:
	h = n + 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Q = 10
	*(*uint8)(unsafe.Add(a, uint32(w+n))) = uint8(Q)
	if j == 0 {
		f = h
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = h
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	o = S
	x = j
	i = h
	y = w
j:
	if uint32(e) <= uint32(o-i) {
		A = o
		p = i
		q = y
		goto k
	}
	z = 1
	Fn255(m, c, i, e, z, z)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = U
	p = V
	q = T
k:
	if e == 0 {
		goto l
	}
	base.MemoryCopy(m, q+p, R, e)
l:
	r = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	B = x + -1
	if B != 0 {
		o = A
		x = B
		i = r
		y = q
		goto j
	}
	f = r
	goto a
}
func Fn736(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, c, g, L, N, h, t, O, i, u, P, Q, j, k int32
	var R, l, v, S, n, w, x, e, T, U, o, f, y, z, A, V int32
	var W, X, B, p, q, C, D, Y, Z, aa, ab, ac, E, ad, ae, af int32
	var F, r, ag, d, G, H, ah int32
	var s, ai, aj, I int64
	J = m.G0
	b = J - 64
	m.G0 = b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if L == 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(N-h) {
		i = h
		goto d
	}
	t = 1
	Fn255(m, c, h, 2, t, t)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = O
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = 2604
	*(*uint16)(unsafe.Add(a, uint32(u+i))) = uint16(P)
	n = i + 2
	w = u
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	f = n
	y = w
	z = x
f:
	if uint32(e) <= uint32(o-f) {
		B = o
		p = f
		q = y
		goto g
	}
	A = 1
	Fn255(m, c, f, e, A, A)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = W
	p = X
	q = V
g:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, q+p, T, e)
h:
	C = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	D = z + -1
	if D != 0 {
		o = B
		f = C
		y = q
		z = D
		goto f
	}
a:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z == 255 {
		goto i
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ab = Fn756(m, b+24, b+44)
	a = m.M
	if ab != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	if s&255 != 3 {
		goto k
	}
	E = base.I32_wrap_i64(int64(uint64(s) >> 32))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.T0[ad].(func(*base.Module, int32))(m, E)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
l:
	m.G0 = b + 64
	return
j:
	r = m.G1
	ag = m.G0
	d = ag - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	G = m.G2
	I = 32
	H = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(G+28)<<(uint(I)%64) | base.I64_extend_i32_u(d+H)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(G+H)<<(uint(I)%64) | base.I64_extend_i32_u(d)
	ah = m.G1
	Fn217(m, ah+3518, d+16, r+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G1
	Fn217(m, F+211340, 81, F+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != j {
		l = j
		goto m
	}
	k = 1
	Fn255(m, c, j, k, k, k)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = R
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = 10
	*(*uint8)(unsafe.Add(a, uint32(v+l))) = uint8(S)
	n = l + 1
	w = v
	goto e
i:
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(af)
	Fn745(m, l0, c, l2, l3)
	a = m.M
	goto l
}
func Fn774(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, c, g, L, N, h, t, O, i, u, P, Q, j, k int32
	var R, l, v, S, n, w, x, e, T, U, o, f, y, z, A, V int32
	var W, X, B, p, q, C, D, Y, Z, aa, ab, ac, E, ad, ae, af int32
	var F, r, ag, d, G, H, ah int32
	var s, ai, aj, I int64
	J = m.G0
	b = J - 64
	m.G0 = b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if L == 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(N-h) {
		i = h
		goto d
	}
	t = 1
	Fn255(m, c, h, 2, t, t)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = O
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = 2604
	*(*uint16)(unsafe.Add(a, uint32(u+i))) = uint16(P)
	n = i + 2
	w = u
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	f = n
	y = w
	z = x
f:
	if uint32(e) <= uint32(o-f) {
		B = o
		p = f
		q = y
		goto g
	}
	A = 1
	Fn255(m, c, f, e, A, A)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = W
	p = X
	q = V
g:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, q+p, T, e)
h:
	C = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	D = z + -1
	if D != 0 {
		o = B
		f = C
		y = q
		z = D
		goto f
	}
a:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z == 255 {
		goto i
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ab = Fn756(m, b+24, b+44)
	a = m.M
	if ab != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	if s&255 != 3 {
		goto k
	}
	E = base.I32_wrap_i64(int64(uint64(s) >> 32))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.T0[ad].(func(*base.Module, int32))(m, E)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
l:
	m.G0 = b + 64
	return
j:
	r = m.G1
	ag = m.G0
	d = ag - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	G = m.G2
	I = 32
	H = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(G+28)<<(uint(I)%64) | base.I64_extend_i32_u(d+H)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(G+H)<<(uint(I)%64) | base.I64_extend_i32_u(d)
	ah = m.G1
	Fn217(m, ah+3518, d+16, r+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G1
	Fn217(m, F+211340, 81, F+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != j {
		l = j
		goto m
	}
	k = 1
	Fn255(m, c, j, k, k, k)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = R
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = 10
	*(*uint8)(unsafe.Add(a, uint32(v+l))) = uint8(S)
	n = l + 1
	w = v
	goto e
i:
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(af)
	Fn745(m, l0, c, l2, l3)
	a = m.M
	goto l
}
func Fn800(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, n, d, o, p, q, f, c, g, r, h, s, i, j, k int32
	var t, e, u int32
	var v, w, x, y int64
	l = m.G0
	b = l - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(b))) = n + 52977
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = m.G15
	if d == o {
		t = m.G2
		e = 8
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(t+e)<<32 | base.I64_extend_i32_u(b)
		u = m.G1
		Fn351(m, l0+e, u+3892, b+e)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	} else {
		p = m.G1
		Fn534(m, b+8, l2, p+52977, 16, d)
		a = m.M
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if q == 0 {
			f = *(*int32)(unsafe.Add(a, uint32(l2)+180))
			c = *(*int32)(unsafe.Add(a, uint32(d)+4))
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
			}
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
			r = Fn318(m, f, l1, b+8)
			a = m.M
			h = r & 255
			if h != 39 {
				i = h
			} else {
				s = Fn319(m, f, l1)
				a = m.M
				i = s & 255
			}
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
			Fn773(m, l0, i, l1, l2)
			a = m.M
		} else {
			v = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
			w = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
			x = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
			y = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		}
	}
	m.G0 = b + 48
	return
}
func Fn801(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var I, c, J, K, L, d, u, N, b, O, P, h, i, Q, e, k int32
	var v, w, R, x, y, l, n, S, T, U, V, z, W, X, Y, Z int32
	var g, aa, A, ab, f, o, B, C, ac, D, E, p, q, ad, ae, af int32
	var ag, ah, j, ai, r, s, F, G int32
	var aj, ak, al, am, H, t int64
	I = m.G0
	c = I - 48
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn546(m, c+8, J, l2, K)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 1 {
		goto g
	}
	aj = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	t = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < F {
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	if G != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, s)
	a = m.M
c:
	m.G0 = c + 48
	return
g:
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	u = *(*int32)(unsafe.Add(a, uint32(c)+16))
	N = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if O != 0 {
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if P != h {
		goto d
	}
	i = 1
	Q = m.G0
	e = Q - 16
	m.G0 = e
	k = i + h
	if uint32(i) <= uint32(k) {
		goto i
	}
	v = 0
	Fn257(m, v, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(d) <= uint32(aa-g) {
		goto j
	}
	A = 1
	ab = m.G0
	f = ab - 16
	m.G0 = f
	o = d + g
	if uint32(d) <= uint32(o) {
		goto k
	}
	B = 0
	Fn257(m, B, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(Y)
	Z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = Z
	goto e
d:
	z = h + 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	X = 44
	*(*uint8)(unsafe.Add(a, uint32(W+h))) = uint8(X)
	g = z
	goto e
i:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = 8
	y = w << 1
	if uint32(k) < uint32(y) {
		goto l
	}
	l = k
m:
	if uint32(l) < uint32(x) {
		goto n
	}
	n = l
o:
	Fn259(m, e+4, w, R, n, i, i)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != 1 {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, uint32(e)+8))
	U = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	l = y
	goto m
n:
	n = x
	goto o
p:
	V = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = V
	m.G0 = e + 16
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r + d
	H = 0
	if N < 1 {
		t = H
		goto b
	}
	m.Env.Free(m, u)
	a = m.M
	t = H
	goto b
f:
	if d == 0 {
		r = j
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, ai+j, u, d)
	r = j
	goto a
j:
	if d == 0 {
		r = g
		goto a
	}
	j = g
	goto f
q:
	ah = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = ah
	goto f
k:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = 8
	E = C << 1
	if uint32(o) < uint32(E) {
		goto r
	}
	p = o
s:
	if uint32(p) < uint32(D) {
		goto t
	}
	q = p
u:
	Fn259(m, f+4, C, ac, q, A, A)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ad != 1 {
		goto v
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	af = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, ae, af)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	p = E
	goto s
t:
	q = D
	goto u
v:
	ag = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ag
	m.G0 = f + 16
	goto q
}
func Fn836(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, u, j, v, w, x, c, y, e, k, l, z, d, f int32
	var n, o, A, p, q, g, h, B, C, D, E, F, i, G, H, I int32
	var J, K, r int32
	var L, N, O, P, Q int64
	s = m.G0
	b = s - 80
	m.G0 = b
	Fn772(m, b+8, l3, l2, l6)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 1 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn626(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
f:
	r = m.G1
	Fn217(m, r+211340, 81, r+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn774(m, b+8, l1, j, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != -1 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 1 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(y-e) {
		i = e
		goto c
	}
	k = 2
	l = 1
	z = m.G0
	d = z - 16
	m.G0 = d
	f = k + e
	if uint32(k) <= uint32(f) {
		goto g
	}
	n = 0
	Fn257(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if 4294967293 < uint32(u+-1) {
		goto a
	}
	m.Env.Free(m, j)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(K)
	goto d
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + 2
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = 8250
	*(*uint16)(unsafe.Add(a, uint32(G+i))) = uint16(H)
	Fn622(m, b+8, l5, l4, c, l6)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == -1 {
		goto h
	}
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = F
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = 8
	q = o << 1
	if uint32(f) < uint32(q) {
		goto j
	}
	g = f
k:
	if uint32(g) < uint32(p) {
		goto l
	}
	h = g
m:
	Fn259(m, d+4, o, A, h, l, l)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B != 1 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, C, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = q
	goto k
l:
	h = p
	goto m
n:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	m.G0 = d + 16
	goto i
}
func Fn842(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, h, w, c, i, j, k, x, l, y, n, z int32
	var o, A, B, e, C, p, f, q, D, r, E, b, F, s, G int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		B = m.G0
		e = B - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			C = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(C+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn844(m, l0+8)
		a = m.M
		v = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < h {
		} else {
			w = m.G8
			*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			D = m.G1
			Fn167(m, D+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				E = m.G0
				b = E - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				F = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(F+s)<<32 | base.I64_extend_i32_u(b)
				G = m.G1
				Fn217(m, G+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				x = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < l {
				} else {
					y = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(y))) = n
					if n != 0 {
					} else {
						z = m.G8
						m.Env.X_Py_Dealloc(m, z)
						a = m.M
					}
				}
				o = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = A + -1
				return
			}
		}
	}
}
func Fn848(m *base.Module, l0 int32) {
	a := m.M
	var c, k, d, l, e, f, n, g, o, p, h, q, i, r, s, t int32
	var E, u, v, w, F, x, y, z, G, A, B, H int32
	var I, j, J, C, D, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			I = *(*int64)(unsafe.Add(a, uint32(d)))
			l = k
			e = d
			f = d + 8
			j = (I ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					h = e
					q = f
					b = j
				} else {
					n = e
					g = f
					for {
						o = g + 8
						p = n + -96
						J = *(*int64)(unsafe.Add(a, uint32(g)))
						C = -9187201950435737472
						D = J & C
						if D == C {
							n = p
							g = o
							continue
						}
						break
						break
					}
					h = p
					q = o
					b = D ^ -9187201950435737472
				}
				i = h + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(b)))>>3))*12
				r = i + -12
				s = *(*int32)(unsafe.Add(a, uint32(r)))
				t = *(*int32)(unsafe.Add(a, uint32(s)))
				*(*int32)(unsafe.Add(a, uint32(s))) = t + -1
				if t != 1 {
				} else {
					E = *(*int32)(unsafe.Add(a, uint32(r)))
					Fn501(m, E)
					a = m.M
				}
				u = i + -8
				v = *(*int32)(unsafe.Add(a, uint32(u)))
				w = *(*int32)(unsafe.Add(a, uint32(v)))
				*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
				if w != 1 {
				} else {
					F = *(*int32)(unsafe.Add(a, uint32(u)))
					Fn551(m, F)
					a = m.M
				}
				x = i + -4
				y = *(*int32)(unsafe.Add(a, uint32(x)))
				z = *(*int32)(unsafe.Add(a, uint32(y)))
				*(*int32)(unsafe.Add(a, uint32(y))) = z + -1
				if z != 1 {
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(x)))
					Fn502(m, G)
					a = m.M
				}
				A = l + -1
				if A != 0 {
					l = A
					e = h
					f = q
					j = (b + -1) & b
					continue
				}
				break
				break
			}
		}
		B = c * 12 & -8
		if B+c == -25 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, H-B+-16)
			a = m.M
		}
	}
	return
}
func Fn863(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, g, d, o, p, q, r, f, s, h, t, u, i, j int32
	var k, c, v, w, x, y, z, A, B, C, D, E, F, e int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	g = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + g
	d = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, d+62861, 22)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = m.G2
	s = Fn302(m, b+g, d+51596, 5, l0, f+89)
	a = m.M
	h = 4
	t = Fn302(m, s, d+62883, 10, l0+h, f+83)
	a = m.M
	u = Fn302(m, t, d+62893, 19, b+h, f+90)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		e = k
	} else {
		if j&1 != 0 {
			e = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(u)))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if v&128 != 0 {
				B = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				D = *(*int32)(unsafe.Add(a, uint32(c)+4))
				E = *(*int32)(unsafe.Add(a, uint32(D)+12))
				F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+208778, 1)
				a = m.M
				e = F
			} else {
				w = m.G1
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, w+75474, 2)
				a = m.M
				e = A
			}
		}
	}
	m.G0 = b + 16
	return e & 1
}
func Fn883(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, f, b, g, d, q, r, s, t, h, i, u, j, v, w int32
	var k, l, n, c, x, y, z, A, B, C, D, E, F, G, H, e int32
	o = 0
	p = m.G0
	f = 16
	b = p - f
	m.G0 = b
	g = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + g
	d = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = *(*int32)(unsafe.Add(a, uint32(r)+12))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, d+66801, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	h = m.G2
	i = h + 89
	u = Fn302(m, b+g, d+66817, 11, l0, i)
	a = m.M
	j = 4
	v = Fn302(m, u, d+57160, 17, l0+j, i)
	a = m.M
	w = Fn302(m, v, d+55675, 9, b+j, h+97)
	a = m.M
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	n = k | l
	if k != 1 {
		e = n
	} else {
		if l&1 != 0 {
			e = n
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(w)))
			x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if x&128 != 0 {
				D = m.G1
				E = *(*int32)(unsafe.Add(a, uint32(c)))
				F = *(*int32)(unsafe.Add(a, uint32(c)+4))
				G = *(*int32)(unsafe.Add(a, uint32(F)+12))
				H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, E, D+208778, 1)
				a = m.M
				e = H
			} else {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(c)))
				A = *(*int32)(unsafe.Add(a, uint32(c)+4))
				B = *(*int32)(unsafe.Add(a, uint32(A)+12))
				C = m.T0[B].(func(*base.Module, int32, int32, int32) int32)(m, z, y+75474, 2)
				a = m.M
				e = C
			}
		}
	}
	m.G0 = b + 16
	return e & 1
}
func Fn913(m *base.Module, l0 int64, l1 int32) int32 {
	a := m.M
	var D, b, e, l, n, E, o, p, q, r, s, t, F, G, u, f int32
	var v, H, w, x, y, z, I, g, A, J, K, h, L int32
	var B, i, c, C, j, d, k int64
	D = m.G0
	b = D - 32
	m.G0 = b
	B = l0 >> 63
	i = l0 ^ B - B
	if uint64(i) < 1000 {
		f = 20
		d = i
		goto a
	}
	e = 20
	c = i
b:
	l = b + 12 + e
	n = -4
	E = m.G1
	o = E + 489912
	C = 10000
	j = base.I64_div_u_s(c, C)
	p = base.I32_wrap_i64(c - j*C)
	q = 65535
	r = 100
	s = base.I32_div_u_s(p&q, r)
	t = 1
	F = int32(*(*uint16)(unsafe.Add(a, uint32(o+s<<(uint(t)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(o+(p-s*r)&q<<(uint(t)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l+-2))) = uint16(G)
	u = e + n
	if 9999999 < uint64(c) {
		e = u
		c = j
		goto b
	}
	f = u
	d = j
a:
	if uint64(d) <= 9 {
		g = f
		k = d
		goto c
	}
	v = f + -2
	H = m.G1
	w = base.I32_wrap_i64(d)
	x = 65535
	y = 100
	z = base.I32_div_u_s(w&x, y)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+489912+(w-z*y)&x<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+12+v))) = uint16(I)
	g = v
	k = base.I64_extend_i32_u(z)
c:
	if l0 == 0 {
		goto d
	}
	if k == 0 {
		h = g
		goto e
	}
d:
	A = g + -1
	J = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+489912+base.I32_wrap_i64(k)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+12+A))) = uint8(K)
	h = A
e:
	L = Fn789(m, l1, base.B2i32(-1 < l0), 1, 0, b+12+h, 20-h)
	a = m.M
	m.G0 = b + 32
	return L
}
func Fn915(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+65276, 11)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn919(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn919(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn920(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, g, b, h, d, p, q, r, s, f, t, i, u, v, j int32
	var k, l, c, w, x, y, z, A, B, C, D, E, F, G, e int32
	n = 0
	o = m.G0
	g = 16
	b = o - g
	m.G0 = b
	h = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + h
	d = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, d+65404, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = m.G2
	t = Fn302(m, b+h, d+64138, 3, l0+12, f+89)
	a = m.M
	i = 4
	u = Fn302(m, t, d+203522, i, l0, f+112)
	a = m.M
	v = Fn302(m, u, d+204893, 5, b+i, f+113)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	l = j | k
	if j != 1 {
		e = l
	} else {
		if k&1 != 0 {
			e = l
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(v)))
			w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if w&128 != 0 {
				C = m.G1
				D = *(*int32)(unsafe.Add(a, uint32(c)))
				E = *(*int32)(unsafe.Add(a, uint32(c)+4))
				F = *(*int32)(unsafe.Add(a, uint32(E)+12))
				G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+208778, 1)
				a = m.M
				e = G
			} else {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+75474, 2)
				a = m.M
				e = B
			}
		}
	}
	m.G0 = b + 16
	return e & 1
}
func Fn922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, f, l, n, E, o, p, q, r, s, t, F, G, u, g int32
	var v, H, w, x, y, z, I, h, A, J, K, i, B, L int32
	var c, d, C, j, e, k int64
	D = m.G0
	b = D - 32
	m.G0 = b
	c = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(c) < 1000 {
		g = 20
		e = c
		goto a
	}
	f = 20
	d = c
b:
	l = b + 12 + f
	n = -4
	E = m.G1
	o = E + 489912
	C = 10000
	j = base.I64_div_u_s(d, C)
	p = base.I32_wrap_i64(d - j*C)
	q = 65535
	r = 100
	s = base.I32_div_u_s(p&q, r)
	t = 1
	F = int32(*(*uint16)(unsafe.Add(a, uint32(o+s<<(uint(t)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(o+(p-s*r)&q<<(uint(t)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l+-2))) = uint16(G)
	u = f + n
	if 9999999 < uint64(d) {
		f = u
		d = j
		goto b
	}
	g = u
	e = j
a:
	if uint64(e) <= 9 {
		h = g
		k = e
		goto c
	}
	v = g + -2
	H = m.G1
	w = base.I32_wrap_i64(e)
	x = 65535
	y = 100
	z = base.I32_div_u_s(w&x, y)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+489912+(w-z*y)&x<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+12+v))) = uint16(I)
	h = v
	k = base.I64_extend_i32_u(z)
c:
	if c == 0 {
		goto d
	}
	if k == 0 {
		i = h
		goto e
	}
d:
	A = h + -1
	J = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+489912+base.I32_wrap_i64(k)<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+12+A))) = uint8(K)
	i = A
e:
	B = 1
	L = Fn789(m, l1, B, B, 0, b+12+i, 20-i)
	a = m.M
	m.G0 = b + 32
	return L
}
func Fn944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, l, e, f, d, n, o, D, p, q, g, r, s, t, u int32
	var v, E, F, w, h, c, x, G, y, z, A, H, i, j, B, I int32
	var J, k, K int32
	C = m.G0
	b = C - 16
	m.G0 = b
	l = l0 >> 31
	e = l0 ^ l - l
	if uint32(e) < 1000 {
		h = 10
		c = e
		goto a
	}
	f = 10
	d = e
b:
	n = b + 6 + f
	o = -4
	D = m.G1
	p = D + 489912
	q = 10000
	g = base.I32_div_u_s(d, q)
	r = d - g*q
	s = 65535
	t = 100
	u = base.I32_div_u_s(r&s, t)
	v = 1
	E = int32(*(*uint16)(unsafe.Add(a, uint32(p+u<<(uint(v)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(n+o))) = uint16(E)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(p+(r-u*t)&s<<(uint(v)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(n+-2))) = uint16(F)
	w = f + o
	if 9999999 < uint32(d) {
		f = w
		d = g
		goto b
	}
	h = w
	c = g
a:
	if 9 < uint32(c) {
		goto c
	}
	i = h
	j = c
d:
	if l0 == 0 {
		goto e
	}
	if j == 0 {
		k = i
		goto f
	}
e:
	B = i + -1
	I = m.G1
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+489912+j<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+6+B))) = uint8(J)
	k = B
f:
	K = Fn789(m, l1, int32(uint32(l0^-1)>>31), 1, 0, b+6+k, 10-k)
	a = m.M
	m.G0 = b + 16
	return K
c:
	x = h + -2
	G = m.G1
	y = 65535
	z = 100
	A = base.I32_div_u_s(c&y, z)
	H = int32(*(*uint16)(unsafe.Add(a, uint32(G+489912+(c-A*z)&y<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+6+x))) = uint16(H)
	i = x
	j = A
	goto d
}
func Fn951(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, h, d, i, e, n, o, f, p, q, r, s, t, u, v int32
	var w, g, x, y, z, A, B, C, D, j, k, E, F, c int32
	var G int64
	l = m.G0
	b = l - 32
	m.G0 = b
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l1, l2)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if o&128 != 0 {
		goto b
	}
	f = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, l0)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	u = *(*int32)(unsafe.Add(a, uint32(t)+12))
	j = s
	k = u
c:
	E = m.G1
	F = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, E+209296, 1)
	a = m.M
	c = F
a:
	m.G0 = b + 32
	return c
b:
	v = m.G1
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, v+75302, 2)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = x + 521948
	G = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	y = m.T0[l4].(func(*base.Module, int32, int32) int32)(m, l3, b+16)
	a = m.M
	if y != 0 {
		c = g
		goto a
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	C = *(*int32)(unsafe.Add(a, uint32(B)+12))
	D = m.T0[C].(func(*base.Module, int32, int32, int32) int32)(m, A, z+75299, 2)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	j = d
	k = e
	goto c
}
func Fn960(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, i, d, f, e, n, o, g, p, q, r, s, t int32
	var u, v, h, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 0 {
		goto c
	}
	l = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+474120, 4)
	a = m.M
	if n != 0 {
		c = i
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto d
	}
	g = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, g)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = Fn786(m, r, s, d, f)
	a = m.M
	if t == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
c:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+474116, 4)
	a = m.M
	c = I
	goto a
b:
	C = m.G1
	D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+209296, 1)
	a = m.M
	c = D
	goto a
d:
	u = m.G1
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u+75302, 2)
	a = m.M
	if v != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = Fn786(m, x, y, b, w+521948)
	a = m.M
	if z != 0 {
		c = h
		goto a
	}
	A = m.G1
	B = Fn840(m, b, A+75299, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn1007(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var n, a, d, e, f, o, g, p, q, h, r, i, s, j, t, k int32
	var u, l, v, c int32
	n = m.G0
	a = n - 16
	m.G0 = a
	d = *(*int32)(unsafe.Add(b, uint32(l0)))
	if d < 0 {
		e = d ^ -2147483648
	} else {
		e = 1
	}
	switch e {
	default:
		f = 8
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + f
		o = m.G2
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(o+129)<<32 | base.I64_extend_i32_u(a+4)
		g = m.G1
		p = Fn306(m, l1, g+518148, g+3861, a+f)
		b = m.M
		c = p
	case 1:
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
		q = m.G2
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(q+130)<<32 | base.I64_extend_i32_u(a+4)
		h = m.G1
		r = Fn306(m, l1, h+518148, h+3861, a+8)
		b = m.M
		c = r
	case 2:
		i = 8
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + i
		s = m.G2
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(s+131)<<32 | base.I64_extend_i32_u(a+4)
		j = m.G1
		t = Fn306(m, l1, j+518148, j+3861, a+i)
		b = m.M
		c = t
	case 3:
		k = 4
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + k
		u = m.G2
		*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(u+46)<<32 | base.I64_extend_i32_u(a+k)
		l = m.G1
		v = Fn306(m, l1, l+518148, l+3861, a+8)
		b = m.M
		c = v
	}
	m.G0 = a + 16
	return c
}
func Fn1034(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, c, q, d, r, e, s, t, u, v, w, f, h, x, i, b int32
	var y, g, j, k, l, n, z int32
	var A, B, C, D, E, F, G, H, o int64
	p = m.G0
	c = p - 48
	m.G0 = c
	q = m.G1
	d = m.Env.PyUnicode_FromStringAndSize(m, q+42336, int32(3))
	a = m.M
	if d == 0 {
		goto c
	}
	r = m.Env.PyDict_SetItem(m, l1, d, l2)
	a = m.M
	if -1 < r {
		o = 0
		goto d
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto e
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(e)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if u == 2 {
		goto f
	}
	Fn187(m, c+47)
	a = m.M
f:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	if t == w {
		goto g
	}
	f = c + 8
	h = 0
	x = m.G0
	i = 48
	b = x - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
	Fn3039(m, b+36, b+47)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = D
	m.G0 = b + i
h:
	g = c + 8
	E = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	o = 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = c + 48
	return
g:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = m.G1
	Fn167(m, z+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn189(m, c+8)
	a = m.M
	goto h
}
func Fn1097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, b, d, k, l, n, e, o, p, q, c, f, g, r, s, t int32
	var h, i, u, v int32
	var w, x, y, z, A int64
	j = m.G0
	b = j - 64
	m.G0 = b
	d = m.G1
	w = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = w
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[14])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 63
	if k != 2 {
		goto b
	}
	e = d + 508724
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	Fn962(m, b+8, o, p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != 1 {
		goto d
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 64
	return
b:
	l = m.G1
	n = Fn272(m, l+508720, b+48)
	a = m.M
	e = n
	goto c
e:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	Fn850(m, l0, b+8, l2, l3)
	a = m.M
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
	goto a
f:
	r = m.G1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r)+uint32(_consts[15]))))
	if s == 3 {
		goto g
	}
	Fn406(m)
	a = m.M
g:
	t = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[16])))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i <= -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	goto a
}
func Fn1147(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, d, e, i, c, j, f, k, l, n, o int32
	var g, p, q, r, s, t, u, v, w, x int64
	h = m.G0
	b = h - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = m.G2
	g = 32
	e = 12
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = base.I64_extend_i32_u(d+32)<<(uint(g)%64) | base.I64_extend_i32_u(b+e)
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = base.I64_extend_i32_u(d+8)<<(uint(g)%64) | base.I64_extend_i32_u(b+4)
	i = m.G1
	Fn214(m, b+52, i+455, b+64)
	a = m.M
	c = m.Env.Malloc(m, e)
	a = m.M
	if c != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+60))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = j
		p = *(*int64)(unsafe.Add(a, uint32(b)+52))
		*(*int64)(unsafe.Add(a, uint32(c))) = p
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = c
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 1
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
		*(*uint8)(unsafe.Add(a, uint32(b)+16)) = uint8(f)
		k = m.G1
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = k + 525828
		l = Fn615(m, b+16)
		a = m.M
		q = *(*int64)(unsafe.Add(a, uint32(l1)+24))
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = q
		r = *(*int64)(unsafe.Add(a, uint32(l1)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+80)) = r
		s = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
		t = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+64)) = t
		n = Fn1888(m, b+64)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(l)))
		m.Env.PyException_SetCause(m, o, n)
		a = m.M
		u = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = u
		v = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = v
		w = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
		m.G0 = b + 96
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1182(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, h, w, c, i, j, k, x, l, y, n, z int32
	var o, A, B, e, C, p, f, q, D, r, E, b, F, s, G int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		B = m.G0
		e = B - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			C = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(C+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn750(m, l0+8)
		a = m.M
		v = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < h {
		} else {
			w = m.G8
			*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			D = m.G1
			Fn167(m, D+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				E = m.G0
				b = E - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				F = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(F+s)<<32 | base.I64_extend_i32_u(b)
				G = m.G1
				Fn217(m, G+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				x = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < l {
				} else {
					y = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(y))) = n
					if n != 0 {
					} else {
						z = m.G8
						m.Env.X_Py_Dealloc(m, z)
						a = m.M
					}
				}
				o = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = A + -1
				return
			}
		}
	}
}
func Fn1191(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, j, k, d, t, u, v, e, f, l, g, w, x, y, h int32
	var i, n, o, p, q, z, A, B, r, C, c int32
	var D, E int64
	s = m.G0
	b = s - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j < 0 {
		goto c
	}
	k = 2
d:
	switch k {
	default:
	case 1:
		goto e
	case 2:
		goto f
	}
	d = m.G1
	D = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = D
	t = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	if t != 2 {
		goto g
	}
	e = d + 509904
h:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if l < 1073741824 {
		o = f
		p = e
		q = l
		goto b
	}
	c = f
a:
	m.G0 = b + 16
	return c
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = m.Env.PyUnicode_FromStringAndSize(m, A, B)
	a = m.M
	if r != 0 {
		c = r
		goto a
	}
	C = m.G1
	Fn167(m, C+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(o))) = q + 1
	z = *(*int32)(unsafe.Add(a, uint32(p)))
	c = z
	goto a
e:
	g = m.G1
	E = *(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[19])))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = E
	w = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	if w != 2 {
		goto i
	}
	h = g + 509920
j:
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741824 <= n {
		c = i
		goto a
	}
	o = i
	p = h
	q = n
	goto b
c:
	k = j ^ -2147483648
	goto d
g:
	u = m.G1
	v = Fn272(m, u+509900, b)
	a = m.M
	e = v
	goto h
i:
	x = m.G1
	y = Fn272(m, x+509916, b)
	a = m.M
	h = y
	goto j
}
func Fn1197(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, r, d, e, s, h, t, u, i, v, w, f, x, j, y int32
	var k, l, g, z, c, n, o, A int32
	var B, C, p int64
	q = m.G0
	b = q - 48
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = r
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	s = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = h
	if s == 0 {
		d = e
		goto a
	}
	t = Fn1191(m, l1+20)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	u = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = u + -1
	l = 0
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	m.G0 = b + 48
	return
f:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	g = m.G1
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	n = m.G2
	p = 32
	o = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(n+28)<<(uint(p)%64) | base.I64_extend_i32_u(c+o)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(n+o)<<(uint(p)%64) | base.I64_extend_i32_u(c)
	A = m.G1
	Fn217(m, A+3518, c+16, g+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn439(m, b+28, i+206518, 24)
	a = m.M
	if v != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(j)
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(j)
	l = k
	goto e
c:
	h = d + 1
	goto d
}
func Fn1221(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var J, b, K, c, g, L, N, h, t, O, i, u, P, Q, j, k int32
	var R, l, v, S, n, w, x, e, T, U, o, f, y, z, A, V int32
	var W, X, B, p, q, C, D, Y, Z, aa, ab, ac, E, ad, ae, af int32
	var F, r, ag, d, G, H, ah int32
	var s, ai, aj, I int64
	J = m.G0
	b = J - 64
	m.G0 = b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if L == 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(N-h) {
		i = h
		goto d
	}
	t = 1
	Fn255(m, c, h, 2, t, t)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = O
d:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = 2604
	*(*uint16)(unsafe.Add(a, uint32(u+i))) = uint16(P)
	n = i + 2
	w = u
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	f = n
	y = w
	z = x
f:
	if uint32(e) <= uint32(o-f) {
		B = o
		p = f
		q = y
		goto g
	}
	A = 1
	Fn255(m, c, f, e, A, A)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = W
	p = X
	q = V
g:
	if e == 0 {
		goto h
	}
	base.MemoryCopy(m, q+p, T, e)
h:
	C = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	D = z + -1
	if D != 0 {
		o = B
		f = C
		y = q
		z = D
		goto f
	}
a:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z == 255 {
		goto i
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ab = Fn756(m, b+24, b+44)
	a = m.M
	if ab != 0 {
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ai = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ai
	if s&255 != 3 {
		goto k
	}
	E = base.I32_wrap_i64(int64(uint64(s) >> 32))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.T0[ad].(func(*base.Module, int32))(m, E)
	a = m.M
k:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	aj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aj
l:
	m.G0 = b + 64
	return
j:
	r = m.G1
	ag = m.G0
	d = ag - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	G = m.G2
	I = 32
	H = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(G+28)<<(uint(I)%64) | base.I64_extend_i32_u(d+H)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(G+H)<<(uint(I)%64) | base.I64_extend_i32_u(d)
	ah = m.G1
	Fn217(m, ah+3518, d+16, r+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G1
	Fn217(m, F+211340, 81, F+494400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != j {
		l = j
		goto m
	}
	k = 1
	Fn255(m, c, j, k, k, k)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = R
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = 10
	*(*uint8)(unsafe.Add(a, uint32(v+l))) = uint8(S)
	n = l + 1
	w = v
	goto e
i:
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(af)
	Fn718(m, l0, c, l2, l3)
	a = m.M
	goto l
}
func Fn1224(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, K, c, g, L, N, h, t, O, i, u, P, Q, j, k int32
	var R, l, v, S, n, w, x, e, T, U, o, f, y, z, A, V int32
	var W, X, B, p, q, C, D, Y, Z, aa, ab, ac, E, ad, ae, af int32
	var ag, ah, F, r, ai, d, G, H, aj int32
	var s, ak, al, I int64
	J = m.G0
	b = J - 64
	m.G0 = b
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K == 1 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = c + 12
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if L == 1 {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(N-h) {
		i = h
		goto e
	}
	t = 1
	Fn255(m, c, h, 2, t, t)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = O
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	P = 2604
	*(*uint16)(unsafe.Add(a, uint32(u+i))) = uint16(P)
	n = i + 2
	w = u
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	x = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if x == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(g)))
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	o = U
	f = n
	y = w
	z = x
g:
	if uint32(e) <= uint32(o-f) {
		B = o
		p = f
		q = y
		goto h
	}
	A = 1
	Fn255(m, c, f, e, A, A)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(c)+4))
	W = *(*int32)(unsafe.Add(a, uint32(c)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = W
	p = X
	q = V
h:
	if e == 0 {
		goto i
	}
	base.MemoryCopy(m, q+p, T, e)
i:
	C = p + e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	D = z + -1
	if D != 0 {
		o = B
		f = C
		y = q
		z = D
		goto g
	}
a:
	Y = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(Y)
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Z == 255 {
		goto j
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	aa = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aa + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ab = Fn756(m, b+24, b+44)
	a = m.M
	if ab != 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ac
	ak = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ak
	if s&255 != 3 {
		goto l
	}
	E = base.I32_wrap_i64(int64(uint64(s) >> 32))
	ad = *(*int32)(unsafe.Add(a, uint32(E)+12))
	m.T0[ad].(func(*base.Module, int32))(m, E)
	a = m.M
l:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ae
	al = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = al
b:
	m.G0 = b + 64
	return
k:
	r = m.G1
	ai = m.G0
	d = ai - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 495508
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 63
	G = m.G2
	I = 32
	H = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(G+28)<<(uint(I)%64) | base.I64_extend_i32_u(d+H)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(G+H)<<(uint(I)%64) | base.I64_extend_i32_u(d)
	aj = m.G1
	Fn217(m, aj+3518, d+16, r+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = m.G1
	Fn217(m, F+211340, 81, F+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if Q != j {
		l = j
		goto m
	}
	k = 1
	Fn255(m, c, j, k, k, k)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = R
m:
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = 10
	*(*uint8)(unsafe.Add(a, uint32(v+l))) = uint8(S)
	n = l + 1
	w = v
	goto f
j:
	af = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(af)
	Fn1228(m, l0, l2, c)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != -1 {
		goto b
	}
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(ah)
	goto b
}
func Fn1227(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	var s, b, t, u, j, v, w, x, c, y, e, k, l, z, d, f int32
	var n, o, A, p, q, g, h, B, C, D, E, F, i, G, H, I int32
	var J, K, r int32
	var L, N, O, P, Q int64
	s = m.G0
	b = s - 80
	m.G0 = b
	Fn772(m, b+8, l3, l2, l6)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 1 {
		goto e
	}
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	N = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = P
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = L
	Fn626(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
f:
	r = m.G1
	Fn217(m, r+211340, 81, r+494416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn1221(m, b+8, l1, j, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != -1 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if x == 1 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if 1 < uint32(y-e) {
		i = e
		goto c
	}
	k = 2
	l = 1
	z = m.G0
	d = z - 16
	m.G0 = d
	f = k + e
	if uint32(k) <= uint32(f) {
		goto g
	}
	n = 0
	Fn257(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if 4294967293 < uint32(u+-1) {
		goto a
	}
	m.Env.Free(m, j)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(K)
	goto d
b:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = J
	Q = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Q
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i + 2
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = 8250
	*(*uint16)(unsafe.Add(a, uint32(G+i))) = uint16(H)
	Fn621(m, b+8, l5, l4, c, l6)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if I == -1 {
		goto h
	}
	goto b
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	i = F
	goto c
g:
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = 8
	q = o << 1
	if uint32(f) < uint32(q) {
		goto j
	}
	g = f
k:
	if uint32(g) < uint32(p) {
		goto l
	}
	h = g
m:
	Fn259(m, d+4, o, A, h, l, l)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if B != 1 {
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, C, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	g = q
	goto k
l:
	h = p
	goto m
n:
	E = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = E
	m.G0 = d + 16
	goto i
}
func Fn1233(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, e, A, b, B, C, h, f, D, c, i, o, p, E, q, r int32
	var j, k, F, G, H, I, J, l, K, L, N, O, P, s, n, Q int32
	var d, t, R, u, S, v, w, x, T, U, V, y, W, X, g, Y int32
	var Z int32
	z = m.G0
	e = z - 16
	m.G0 = e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A == 1 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if B == 1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != h {
		l = h
		goto b
	}
	f = 1
	D = m.G0
	c = D - 16
	m.G0 = c
	i = f + h
	if uint32(f) <= uint32(i) {
		goto e
	}
	o = 0
	Fn257(m, o, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G1
	X = m.G0
	g = X - 16
	m.G0 = g
	Y = m.G2
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(Y+69)<<32 | base.I64_extend_i32_u(g+15)
	Z = m.G1
	Fn217(m, Z+3861, g, W+494496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G1
	Fn217(m, y+211340, 81, y+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if O != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int32)(unsafe.Add(a, uint32(P)+180))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	R = Fn318(m, s, n, e+12)
	a = m.M
	u = R & 255
	if u != 39 {
		v = u
		goto h
	}
	S = Fn319(m, s, n)
	a = m.M
	v = S & 255
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn671(m, l0, v, T, b, U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = V + 1
	m.G0 = e + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = 44
	*(*uint8)(unsafe.Add(a, uint32(K+l))) = uint8(L)
	goto a
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = J
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = 8
	r = p << 1
	if uint32(i) < uint32(r) {
		goto j
	}
	j = i
k:
	if uint32(j) < uint32(q) {
		goto l
	}
	k = j
m:
	Fn259(m, c+4, p, E, k, f, f)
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
	j = r
	goto k
l:
	k = q
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	m.G0 = c + 16
	goto i
}
func Fn1240(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, e, A, b, B, C, h, f, D, c, i, o, p, E, q, r int32
	var j, k, F, G, H, I, J, l, K, L, N, O, P, s, n, Q int32
	var d, t, R, u, S, v, w, x, T, U, V, y, W, X, g, Y int32
	var Z int32
	z = m.G0
	e = z - 16
	m.G0 = e
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if A == 1 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if B == 1 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != h {
		l = h
		goto b
	}
	f = 1
	D = m.G0
	c = D - 16
	m.G0 = c
	i = f + h
	if uint32(f) <= uint32(i) {
		goto e
	}
	o = 0
	Fn257(m, o, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	W = m.G1
	X = m.G0
	g = X - 16
	m.G0 = g
	Y = m.G2
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(Y+69)<<32 | base.I64_extend_i32_u(g+15)
	Z = m.G1
	Fn217(m, Z+3861, g, W+494496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G1
	Fn217(m, y+211340, 81, y+494272)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = 2
	*(*uint8)(unsafe.Add(a, uint32(l1)+1)) = uint8(N)
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if O != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = -1
	P = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	s = *(*int32)(unsafe.Add(a, uint32(P)+180))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	Q = *(*int32)(unsafe.Add(a, uint32(n)))
	d = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	R = Fn318(m, s, n, e+12)
	a = m.M
	u = R & 255
	if u != 39 {
		v = u
		goto h
	}
	S = Fn319(m, s, n)
	a = m.M
	v = S & 255
h:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = x
	if x != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	T = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn635(m, l0, v, T, b, U)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = V + 1
	m.G0 = e + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l + 1
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	L = 44
	*(*uint8)(unsafe.Add(a, uint32(K+l))) = uint8(L)
	goto a
i:
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = J
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	E = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = 8
	r = p << 1
	if uint32(i) < uint32(r) {
		goto j
	}
	j = i
k:
	if uint32(j) < uint32(q) {
		goto l
	}
	k = j
m:
	Fn259(m, c+4, p, E, k, f, f)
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
	j = r
	goto k
l:
	k = q
	goto m
n:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	m.G0 = c + 16
	goto i
}
func Fn1246(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, c, e, d, f, r, s, t, u, v, g, j, w, k, b int32
	var x, y, l, n, z, h, o, p int32
	var A, B, C, D, E, F, G, H int64
	i = 0
	q = m.G0
	c = q - 48
	m.G0 = c
	e = m.Env.PyLong_FromLong(m, i)
	a = m.M
	if e == i {
		goto d
	}
	d = m.Env.PyObject_RichCompare(m, l1, e, int32(0))
	a = m.M
	if d != 0 {
		goto b
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if t == 2 {
		goto f
	}
	Fn187(m, c+47)
	a = m.M
f:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if s == v {
		goto g
	}
	g = c + 8
	j = 0
	w = m.G0
	k = 48
	b = w - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = D
	m.G0 = b + k
b:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	if d != 0 {
		goto h
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
	h = c + 8
	E = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
a:
	m.G0 = c + 48
	return
g:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn189(m, c+8)
	a = m.M
	goto b
d:
	y = m.G1
	Fn167(m, y+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn605(m, l0, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1286(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, g, d, q, h, r, s, e, t, u, i, j, k, f, v int32
	var c, l, n, w int32
	var x, y, o int64
	p = m.G0
	b = p - 48
	m.G0 = b
	if l1 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < g {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
b:
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	q = m.G1
	i = q + 526564
	j = d
d:
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	m.G0 = b + 48
	return
e:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = m.G1
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	l = m.G2
	o = 32
	n = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(l+28)<<(uint(o)%64) | base.I64_extend_i32_u(c+n)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(l+n)<<(uint(o)%64) | base.I64_extend_i32_u(c)
	w = m.G1
	Fn217(m, w+3518, c+16, f+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	r = Fn439(m, b+28, h+206518, 24)
	a = m.M
	if r != 0 {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = x
	e = m.Env.Malloc(m, int32(12))
	a = m.M
	if e == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = t
	y = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = y
	u = m.G1
	i = u + 526220
	j = e
	goto d
}
func Fn1337(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, b, d, n, f, g, e, o, p, E, q, r, h, s, t, u int32
	var v, w, F, G, x, i, c, y, H, z, A, B, I, j, k, C int32
	var J, K, l, L int32
	D = m.G0
	b = D - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = d >> 31
	f = d ^ n - n
	if uint32(f) < 1000 {
		i = 10
		c = f
		goto a
	}
	g = 10
	e = f
b:
	o = b + 6 + g
	p = -4
	E = m.G1
	q = E + 489912
	r = 10000
	h = base.I32_div_u_s(e, r)
	s = e - h*r
	t = 65535
	u = 100
	v = base.I32_div_u_s(s&t, u)
	w = 1
	F = int32(*(*uint16)(unsafe.Add(a, uint32(q+v<<(uint(w)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(o+p))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(q+(s-v*u)&t<<(uint(w)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(o+-2))) = uint16(G)
	x = g + p
	if 9999999 < uint32(e) {
		g = x
		e = h
		goto b
	}
	i = x
	c = h
a:
	if 9 < uint32(c) {
		goto c
	}
	j = c
	k = i
d:
	if d == 0 {
		goto e
	}
	if j == 0 {
		l = k
		goto f
	}
e:
	C = k + -1
	J = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+489912+j<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+6+C))) = uint8(K)
	l = C
f:
	L = Fn789(m, l1, int32(uint32(d^-1)>>31), 1, 0, b+6+l, 10-l)
	a = m.M
	m.G0 = b + 16
	return L
c:
	y = i + -2
	H = m.G1
	z = 65535
	A = 100
	B = base.I32_div_u_s(c&z, A)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+489912+(c-B*A)&z<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+6+y))) = uint16(I)
	j = B
	k = y
	goto d
}
func Fn1353(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, h, w, c, i, j, k, x, l, y, n, z int32
	var o, A, B, e, C, p, f, q, D, r, E, b, F, s, G int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		B = m.G0
		e = B - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			C = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(C+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn1355(m, l0+8)
		a = m.M
		v = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < h {
		} else {
			w = m.G8
			*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			D = m.G1
			Fn167(m, D+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				E = m.G0
				b = E - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				F = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(F+s)<<32 | base.I64_extend_i32_u(b)
				G = m.G1
				Fn217(m, G+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				x = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < l {
				} else {
					y = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(y))) = n
					if n != 0 {
					} else {
						z = m.G8
						m.Env.X_Py_Dealloc(m, z)
						a = m.M
					}
				}
				o = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = A + -1
				return
			}
		}
	}
}
func Fn1375(m *base.Module, l0 int32) {
	a := m.M
	var c, k, d, l, e, f, n, g, o, p, h, q, i, r, s, t int32
	var E, u, v, w, F, x, y, z, G, A, B, H int32
	var I, j, J, C, D, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if k == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			I = *(*int64)(unsafe.Add(a, uint32(d)))
			l = k
			e = d
			f = d + 8
			j = (I ^ -1) & -9187201950435737472
			for {
				if j != 0 {
					h = e
					q = f
					b = j
				} else {
					n = e
					g = f
					for {
						o = g + 8
						p = n + -96
						J = *(*int64)(unsafe.Add(a, uint32(g)))
						C = -9187201950435737472
						D = J & C
						if D == C {
							n = p
							g = o
							continue
						}
						break
						break
					}
					h = p
					q = o
					b = D ^ -9187201950435737472
				}
				i = h + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(b)))>>3))*12
				r = i + -12
				s = *(*int32)(unsafe.Add(a, uint32(r)))
				t = *(*int32)(unsafe.Add(a, uint32(s)))
				*(*int32)(unsafe.Add(a, uint32(s))) = t + -1
				if t != 1 {
				} else {
					E = *(*int32)(unsafe.Add(a, uint32(r)))
					Fn501(m, E)
					a = m.M
				}
				u = i + -8
				v = *(*int32)(unsafe.Add(a, uint32(u)))
				w = *(*int32)(unsafe.Add(a, uint32(v)))
				*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
				if w != 1 {
				} else {
					F = *(*int32)(unsafe.Add(a, uint32(u)))
					Fn1378(m, F)
					a = m.M
				}
				x = i + -4
				y = *(*int32)(unsafe.Add(a, uint32(x)))
				z = *(*int32)(unsafe.Add(a, uint32(y)))
				*(*int32)(unsafe.Add(a, uint32(y))) = z + -1
				if z != 1 {
				} else {
					G = *(*int32)(unsafe.Add(a, uint32(x)))
					Fn502(m, G)
					a = m.M
				}
				A = l + -1
				if A != 0 {
					l = A
					e = h
					f = q
					j = (b + -1) & b
					continue
				}
				break
				break
			}
		}
		B = c * 12 & -8
		if B+c == -25 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(l0)))
			m.Env.Free(m, H-B+-16)
			a = m.M
		}
	}
	return
}
func Fn1405(m *base.Module, l0 int32) {
	a := m.M
	var j, c, k, d, l, e, f, n, g, o, p, h, q, r, s, x int32
	var y, t, u, z, A, B, C, D, E, F, G int32
	var H, i, I, v, w, b int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if j == -1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if c == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			if k == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				H = *(*int64)(unsafe.Add(a, uint32(d)))
				l = k
				e = d
				f = d + 8
				i = (H ^ -1) & -9187201950435737472
				for {
					if i != 0 {
						h = e
						q = f
						b = i
					} else {
						n = e
						g = f
						for {
							o = g + 8
							p = n + -96
							I = *(*int64)(unsafe.Add(a, uint32(g)))
							v = -9187201950435737472
							w = I & v
							if w == v {
								n = p
								g = o
								continue
							}
							break
							break
						}
						h = p
						q = o
						b = w ^ -9187201950435737472
					}
					r = 0
					s = h + (r-int32(uint32(base.I32_wrap_i64(base.I64_ctz(b)))>>3))*12
					x = *(*int32)(unsafe.Add(a, uint32(s+-12)))
					if x == r {
					} else {
						y = *(*int32)(unsafe.Add(a, uint32(s+-8)))
						m.Env.Free(m, y)
						a = m.M
					}
					t = l + -1
					if t != 0 {
						l = t
						e = h
						f = q
						i = (b + -1) & b
						continue
					}
					break
					break
				}
			}
			u = c * 12 & -8
			if u+c == -25 {
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				m.Env.Free(m, z-u+-16)
				a = m.M
			}
		}
		if j == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			m.Env.Free(m, A)
			a = m.M
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if B < 1 {
	} else {
		C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
		m.Env.Free(m, C)
		a = m.M
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if D < 1 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		m.Env.Free(m, E)
		a = m.M
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if F == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+76))
		m.Env.Free(m, G)
		a = m.M
	}
	return
}
func Fn1415(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
		goto c
	}
	Fn1419(m, b)
	a = m.M
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.Env.Free(m, e)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	switch f + 1 {
	case 0:
		goto a
	case 1:
		goto e
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+620))
	m.Env.Free(m, g)
	a = m.M
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+628))
	if h == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+632))
	m.Env.Free(m, i)
	a = m.M
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	if j == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+644))
	m.Env.Free(m, k)
	a = m.M
g:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+656))
	if l == 0 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+660))
	m.Env.Free(m, n)
	a = m.M
h:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+676))
	if o == 0 {
		goto i
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+680))
	m.Env.Free(m, p)
	a = m.M
i:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+688))
	if q == 0 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+692))
	m.Env.Free(m, r)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+704))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+708))
	m.Env.Free(m, t)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+724))
	switch u + 1 {
	case 0:
		goto b
	case 1:
		goto k
	default:
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+728))
	m.Env.Free(m, v)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+736))
	if w == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+740))
	m.Env.Free(m, x)
	a = m.M
b:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+600))
	if y < 1 {
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+604))
	m.Env.Free(m, z)
	a = m.M
l:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+584))
	if A == 2 {
		goto m
	}
	Fn1420(m, l0+216)
	a = m.M
	Fn1420(m, l0+408)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	if B == 2 {
		goto n
	}
	Fn1420(m, l0+24)
	a = m.M
n:
	return
}
func Fn1438(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var j, f, a, d, c, g, e, h, i, k int32
	j = m.G0
	f = 96
	a = j - f
	m.G0 = a
	d = m.G1
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+88)) = d + 516268
	*(*int32)(unsafe.Add(b, uint32(a)+80)) = d + 515908
	g = 92
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + g
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = d + 516252
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = c
	e = d + 515316
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 90
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 89
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 88
	h = d + 515420
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 84
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = h
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 80
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d + 515892
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 91
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d + 515348
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 68
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d + 516236
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 56
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = c + 93
	*(*int32)(unsafe.Add(b, uint32(a)+84)) = a + g
	i = 11
	k = Fn947(m, l1, d+64625, 20, d+516284, i, a+4, i)
	b = m.M
	m.G0 = a + f
	return k
}
func Fn1505(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, i, d, f, e, n, o, g, p, q, r, s, t int32
	var u, v, h, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == -1 {
		goto c
	}
	l = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+474120, 4)
	a = m.M
	if n != 0 {
		c = i
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto d
	}
	g = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, g)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = Fn786(m, r, s, d, f)
	a = m.M
	if t == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
c:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+474116, 4)
	a = m.M
	c = I
	goto a
b:
	C = m.G1
	D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+209296, 1)
	a = m.M
	c = D
	goto a
d:
	u = m.G1
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u+75302, 2)
	a = m.M
	if v != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = Fn786(m, x, y, b, w+521948)
	a = m.M
	if z != 0 {
		c = h
		goto a
	}
	A = m.G1
	B = Fn840(m, b, A+75299, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn1507(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, h, d, i, e, n, o, f, p, q, r, s, t int32
	var g, u, v, w, x, y, z, A, B, C, D, E, c int32
	var F int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k == -1 {
		goto c
	}
	l = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+474120, 4)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto d
	}
	f = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn1508(m, l0, l1)
	a = m.M
	if r == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
c:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+474116, 4)
	a = m.M
	c = E
	goto a
b:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+209296, 1)
	a = m.M
	c = z
	goto a
d:
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75302, 2)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 521948
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn1508(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = m.G1
	x = Fn840(m, b, w+75299, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn1550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, h, d, o, f, p, q, r, g, s, t, u, i, j int32
	var k, c, v, w, x, y, z, A, B, C, D, E, F, e int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	h = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + h
	d = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, d+63519, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	s = Fn302(m, b+8, d+56546, f, l0, g+270)
	a = m.M
	t = Fn302(m, s, d+56553, 5, l0+2, g+271)
	a = m.M
	u = Fn302(m, t, d+56550, h, b+f, g+272)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		e = k
	} else {
		if j&1 != 0 {
			e = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(u)))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if v&128 != 0 {
				B = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				D = *(*int32)(unsafe.Add(a, uint32(c)+4))
				E = *(*int32)(unsafe.Add(a, uint32(D)+12))
				F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+208778, 1)
				a = m.M
				e = F
			} else {
				w = m.G1
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, w+75474, 2)
				a = m.M
				e = A
			}
		}
	}
	m.G0 = b + 16
	return e & 1
}
func Fn1559(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, b, h, d, o, f, p, q, r, g, s, t, u, i, j int32
	var k, c, v, w, x, y, z, A, B, C, D, E, F, e int32
	l = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	h = 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + h
	d = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, o, d+63519, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = m.G2
	s = Fn302(m, b+8, d+56546, f, l0, g+270)
	a = m.M
	t = Fn302(m, s, d+56553, 5, l0+2, g+271)
	a = m.M
	u = Fn302(m, t, d+56550, h, b+f, g+272)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	k = i | j
	if i != 1 {
		e = k
	} else {
		if j&1 != 0 {
			e = k
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(u)))
			v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if v&128 != 0 {
				B = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(c)))
				D = *(*int32)(unsafe.Add(a, uint32(c)+4))
				E = *(*int32)(unsafe.Add(a, uint32(D)+12))
				F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+208778, 1)
				a = m.M
				e = F
			} else {
				w = m.G1
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, w+75474, 2)
				a = m.M
				e = A
			}
		}
	}
	m.G0 = b + 16
	return e & 1
}
func Fn1601(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, f, d, p, h, q, r, s, i, g, t, u, v, j int32
	var k, l, c, w, x, y, z, A, B, C, D, E, F, G, e int32
	n = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f + 48
	d = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = 12
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, d+67935, h)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	i = 5
	g = m.G2
	t = Fn302(m, b+8, d+65378, i, f, g+282)
	a = m.M
	u = Fn302(m, t, d+67947, i, f+52, g+283)
	a = m.M
	v = Fn302(m, u, d+67952, h, b+4, g+113)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	l = j | k
	if j != 1 {
		e = l
	} else {
		if k&1 != 0 {
			e = l
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(v)))
			w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if w&128 != 0 {
				C = m.G1
				D = *(*int32)(unsafe.Add(a, uint32(c)))
				E = *(*int32)(unsafe.Add(a, uint32(c)+4))
				F = *(*int32)(unsafe.Add(a, uint32(E)+12))
				G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+208778, 1)
				a = m.M
				e = G
			} else {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+75474, 2)
				a = m.M
				e = B
			}
		}
	}
	m.G0 = b + 16
	return e & 1
}
func Fn1689(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, h, t, u, i, c, e, v, w, x, j, k, l, y, n int32
	var z, A, o, d, f, B, C, D, p, g, q, r, E, F int32
	s = m.G0
	b = s - 48
	m.G0 = b
	h = m.G1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[21]))))
	if t != 3 {
		goto b
	}
	j = h + 512776
c:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == l {
		goto a
	}
	y = m.Env.PyType_IsSubtype(m, k, l)
	a = m.M
	if y != 0 {
		goto a
	}
	n = m.G1
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[21]))))
	if z != 3 {
		goto d
	}
	p = n + 512776
e:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
g:
	m.G0 = b + 48
	return
h:
	F = m.G1
	Fn225(m, b+16, F+41616, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	E = m.G1
	Fn225(m, b+16, E+41616, 15)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	u = m.G0
	i = 16
	c = u - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	e = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e + 513796
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e + 512720
	v = m.G2
	Fn196(m, b+8, e+512736, v+25, e+41616, 15, c+4)
	a = m.M
	m.G0 = c + i
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 0 {
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = x
	goto c
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto g
d:
	A = m.G0
	o = 16
	d = A - o
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f + 513796
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f + 512720
	B = m.G2
	Fn196(m, b+8, f+512736, B+25, f+41616, 15, d+4)
	a = m.M
	m.G0 = d + o
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	p = D
	goto e
}
func Fn1690(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, s, c, l, d, n, j, e, f, o, p, g, t, u, v, w int32
	var x, h, q, y, r, b, z, i int32
	var A, B, C, D, E, F, G, H, I, J, K, L int64
	k = 0
	s = m.G0
	c = s - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	l = m.Env.PyDict_GetItemRef(m, l1, l2, c+44)
	a = m.M
	if l < k {
		goto b
	}
	if l == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn1115(m, c, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	if n != 0 {
		goto d
	}
	j = 4
e:
	e = l0 + j
	f = c + j
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = D
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741824 <= o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = c + 96
	return
f:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	goto a
b:
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto g
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[7])))
	if v == 2 {
		goto h
	}
	Fn187(m, c+95)
	a = m.M
h:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[8])))
	if u == x {
		goto f
	}
	h = c + 56
	q = 0
	y = m.G0
	r = 48
	b = y - r
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(q)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
	Fn3039(m, b+36, b+47)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = H
	m.G0 = b + r
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	i = c + 56
	I = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	goto a
d:
	j = 8
	goto e
g:
	Fn189(m, c+56)
	a = m.M
	goto i
}
func Fn1701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, c, d, q, e, r, s, t, u, v, f, h, w, i, b, x int32
	var g, j, k, l, n, y int32
	var z, A, B, C, D, E, F, G, o int64
	p = m.G0
	c = p - 48
	m.G0 = c
	d = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l3))
	a = m.M
	if d == 0 {
		goto c
	}
	q = m.Env.PyDict_SetItem(m, l1, l2, d)
	a = m.M
	if -1 < q {
		o = 0
		goto d
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if t == 2 {
		goto f
	}
	Fn187(m, c+47)
	a = m.M
f:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if s == v {
		goto g
	}
	f = c + 8
	h = 0
	w = m.G0
	i = 48
	b = w - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	m.G0 = b + i
h:
	g = c + 8
	D = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	o = 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	if n != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b:
	m.G0 = c + 48
	return
g:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	y = m.G1
	Fn167(m, y+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn189(m, c+8)
	a = m.M
	goto h
}
func Fn1727(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, c, e, d, f, r, s, t, u, v, g, j, w, k, b int32
	var x, y, l, n, z, h, o, p int32
	var A, B, C, D, E, F, G, H int64
	i = 0
	q = m.G0
	c = q - 48
	m.G0 = c
	e = m.Env.PyLong_FromLong(m, i)
	a = m.M
	if e == i {
		goto d
	}
	d = m.Env.PyObject_RichCompare(m, l1, e, int32(4))
	a = m.M
	if d != 0 {
		goto b
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if t == 2 {
		goto f
	}
	Fn187(m, c+47)
	a = m.M
f:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if s == v {
		goto g
	}
	g = c + 8
	j = 0
	w = m.G0
	k = 48
	b = w - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = D
	m.G0 = b + k
b:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	if d != 0 {
		goto h
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
	h = c + 8
	E = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
a:
	m.G0 = c + 48
	return
g:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn189(m, c+8)
	a = m.M
	goto b
d:
	y = m.G1
	Fn167(m, y+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn605(m, l0, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn1832(m *base.Module, l0 int32) {
	a := m.M
	var G, j, k, H, I, b, J, K, o, i, p, c, L, q, r, d int32
	var s, e, l int32
	var N, t, n, u, f, g, h, v, w, x, y, z, A, O, P, Q int64
	var R, S, T, B, C, D, E, F int64
	G = m.G0
	j = G - 16
	m.G0 = j
	k = m.G1
	N = int64(*(*uint32)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))))
	t = base.I64_extend_i32_u(j + 8)
	n = (N^57701188)*t ^ base.I64_rotl(t*320440878, int64(32))
	*(*uint32)(unsafe.Add(a, uint32(k)+uint32(_consts[22]))) = uint32(n)
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[23]))))
	if H == 2 {
		goto a
	}
	I = m.G0
	b = I - 64
	m.G0 = b
	u = base.I64_extend_i32_u(b + 56)
	f = 3193202383
	g = 32
	h = 887688300
	v = base.I64_rotl(u*f, g) ^ u*h
	J = m.G2
	w = base.I64_extend_i32_u(base.I32_wrap_i64(v) ^ (J + 296))
	x = int64(uint64(v) >> (uint(g) % 64))
	y = w*h ^ x*f ^ base.I64_rotl(w*f^x*h, g)
	K = m.G1
	z = base.I64_extend_i32_u(base.I32_wrap_i64(y) ^ (K + 604752))
	A = int64(uint64(y) >> (uint(g) % 64))
	Fn2823(m, b+8, z*h^A*f^base.I64_rotl(z*f^A*h, g))
	a = m.M
b:
	o = m.G1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[23]))))
	if i != 0 {
		goto c
	}
	p = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[23]))) = uint8(p)
	if i == 0 {
		goto e
	}
	if i != 2 {
		goto b
	}
f:
	m.G0 = b + 64
a:
	q = m.Env.Malloc(m, int32(584))
	a = m.M
	if q == 0 {
		goto g
	}
	r = q + 512
	base.MemoryFill(m, r, int32(255), int32(72))
	d = m.Env.Malloc(m, int32(36))
	a = m.M
	if d == 0 {
		goto h
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	e = m.Env.Malloc(m, int32(36))
	a = m.M
	if e == s {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = e
	l = 0
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 50
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = 240518168639
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	B = 32
	C = int64(uint64(n) >> (uint(B) % 64))
	D = 2752067618
	E = n & 4294967295
	F = 698298832
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C*D ^ E*F ^ base.I64_rotl(C*F^E*D, B)
	m.G0 = j + 16
	return
e:
	c = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[24]))) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[25]))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[26]))) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = T
	L = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[23]))) = uint8(L)
	goto f
c:
	p = i
	goto d
i:
	Fn2748(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn2748(m, 36, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2748(m, 584, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1838(m *base.Module, l0 int32) {
	a := m.M
	var n, x, y, o, e, f, g, p, h, i, q, j, k, z, r, b int32
	var c, A, s, t, B, C, D, E, F int32
	var G, l, H, u, v, d, w int64
	n = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if n == 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		G = *(*int64)(unsafe.Add(a, uint32(l0)))
		o = n
		e = x
		f = y
		l = G
		for {
			if l != 0 {
				q = e
				j = f
				d = l
			} else {
				g = e
				p = f
				for {
					h = g + 8
					i = p + -1088
					H = *(*int64)(unsafe.Add(a, uint32(g)))
					u = -9187201950435737472
					v = H & u
					if v == u {
						g = h
						p = i
						continue
					}
					break
					break
				}
				*(*int32)(unsafe.Add(a, uint32(l0)+16)) = i
				*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
				q = h
				j = i
				d = v ^ -9187201950435737472
			}
			k = o + -1
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
			w = (d + -1) & d
			*(*int64)(unsafe.Add(a, uint32(l0))) = w
			z = m.G1
			r = 0
			b = j + (r-int32(uint32(base.I32_wrap_i64(base.I64_ctz(d)))>>3))*136
			c = *(*int32)(unsafe.Add(a, uint32(b+-136)))
			A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[5])))
			if r < A {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < s {
				} else {
					t = s + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = t
					if t != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
			} else {
				Fn224(m, c)
				a = m.M
			}
			B = *(*int32)(unsafe.Add(a, uint32(b+-8)))
			if uint32(B) < 2 {
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(b+-16)))
				m.Env.Free(m, C)
				a = m.M
			}
			Fn1850(m, b+-120)
			a = m.M
			Fn1851(m, b+-72)
			a = m.M
			if k != 0 {
				o = k
				e = q
				f = j
				l = w
				continue
			}
			break
			break
		}
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if D == 0 {
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if E == 0 {
		} else {
			F = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			m.Env.Free(m, F)
			a = m.M
		}
	}
	return
}
func Fn1866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32) {
	a := m.M
	var o, p, q, r, s, t, u, c, v, b, w, g, d, e, h, i int32
	var j, k, x, f, l, y int32
	var n int64
	o = l2
	p = l4
	q = l5
	r = l6
	s = l9
	t = l10
	u = l11
	c = 0
	v = m.G0
	b = v - 192
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+144)) = uint8(c)
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	w = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+190)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+189)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = c
	*(*uint8)(unsafe.Add(a, uint32(b)+188)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = l8
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = n
	*(*uint8)(unsafe.Add(a, uint32(b)+170)) = uint8(u)
	*(*uint8)(unsafe.Add(a, uint32(b)+169)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+168)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+167)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+166)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+165)) = uint8(c)
	*(*uint8)(unsafe.Add(a, uint32(b)+164)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = l7
	g = 8
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = b + g
	Fn1891(m, l0, l1+g, l3, b+152)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+180))
	e = *(*int32)(unsafe.Add(a, uint32(b)+176))
	if e == c {
	} else {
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
	}
	if d == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = k
			if k != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, d)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x == 0 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if f == 0 {
		} else {
			l = f << 3
			if l+f == -17 {
			} else {
				y = *(*int32)(unsafe.Add(a, uint32(b)+16))
				m.Env.Free(m, y-l+-8)
				a = m.M
			}
		}
	}
	m.G0 = b + 192
	return
}
func Fn1888(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, s, e, f, h, t, b, d, u, i, j, v, c, g int32
	var k, w, x, y, l, n, o int32
	_ = u
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if p == 3 {
		goto d
	}
	q = Fn615(m, l0)
	a = m.M
	e = q
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h {
		b = f
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = h + 1
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	b = t
f:
	d = m.Env.PyException_GetTraceback(m, b)
	a = m.M
	if d == 0 {
		goto b
	}
	u = m.Env.PyException_SetTraceback(m, b, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if v == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if g == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 0 {
		goto h
	}
	m.T0[k].(func(*base.Module, int32))(m, g)
	a = m.M
h:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w == 0 {
		goto a
	}
	m.Env.Free(m, g)
	a = m.M
	return b
c:
	o = m.G1
	Fn217(m, o+211340, 81, o+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if r != 1 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if s != 0 {
		goto c
	}
	e = l0 + 24
	goto e
a:
	return b
g:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[5])))
	if !(0 < y) {
		Fn224(m, c)
		a = m.M
		return b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
}
func Fn1959(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, d, j, c, e, f, k, l int32
	var n, o, p, q, r int64
	g = m.G0
	b = g - 96
	m.G0 = b
	if l3 == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	Fn613(m, b+8, l1, h)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
b:
	m.G0 = b + 96
	return
a:
	Fn611(m, b+8, l1, l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto d
	}
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = q
	Fn2024(m, b+84, b+48)
	a = m.M
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
f:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = -2147483637
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	f = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	r = *(*int64)(unsafe.Add(a, uint32(b)+84))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = r
	k = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto b
c:
	Fn612(m, b+8)
	a = m.M
	goto a
e:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn1970(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, w, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, c, b, x, v int32
	if uint32(l1+-2) < 62 {
		goto c
	}
	d = m.Env.PyUnicode_FromStringAndSize(m, l0, l1)
	a = m.M
	if d != 0 {
		v = d
		goto b
	}
	w = m.G1
	Fn167(m, w+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn2748(m, 40, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return v
c:
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = 0
	if f != 0 {
		b = f
		goto a
	}
	g = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = 0
	if h != 0 {
		b = h
		goto a
	}
	i = m.G1
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))) = 0
	if j != 0 {
		b = j
		goto a
	}
	k = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33]))) = 0
	if l != 0 {
		b = l
		goto a
	}
	n = m.G1
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[34]))) = 0
	if o != 0 {
		b = o
		goto a
	}
	p = m.G1
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[35]))) = 0
	if q != 0 {
		b = q
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[36]))) = 0
	if s != 0 {
		b = s
		goto a
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[37]))) = 0
	if u != 0 {
		b = u
		goto a
	}
	c = m.Env.Malloc(m, int32(40))
	a = m.M
	if c == 0 {
		goto d
	}
	Fn2974(m, c)
	a = m.M
	b = c
a:
	x = Fn2975(m, b, l0, l1, 0)
	a = m.M
	Fn2925(m, b)
	a = m.M
	v = x
	goto b
}
func Fn1983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, c, t, k, g, u, v, w, x, y, h, l, z, n, b, A int32
	var i, B, e, j, o, C, f, D, E, p, q, r, d int32
	var F, G, H, I int64
	s = m.G0
	c = s - 48
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = m.Env.PyObject_IsInstance(m, t, l1)
	a = m.M
	if -1 < k {
		goto b
	}
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto c
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(g)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[7])))
	if w == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[8])))
	if v == y {
		goto e
	}
	h = c + 8
	l = 0
	z = m.G0
	n = 48
	b = z - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(l)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(A)
	Fn3039(m, b+36, b+47)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = I
	m.G0 = b + n
f:
	i = 0
	B = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if B == i {
		d = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if o == 0 {
		goto h
	}
	m.T0[o].(func(*base.Module, int32))(m, j)
	a = m.M
h:
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if C == 0 {
		d = i
		goto a
	}
	m.Env.Free(m, j)
	a = m.M
	d = i
a:
	m.G0 = c + 48
	return d
e:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if k == 1 {
		goto i
	}
	r = 0
j:
	d = r
	goto a
c:
	Fn189(m, c+8)
	a = m.M
	goto f
g:
	f = 0
	D = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(D)+uint32(_consts[5])))
	if !(f < E) {
		Fn224(m, e)
		a = m.M
		d = f
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < p {
		d = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = q
	if q != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	d = f
	goto a
i:
	r = l0
	goto j
}
func Fn1984(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, d, r, f, s, g, h, i, e, t, c, j int32
	var k, u int32
	var v, w, l int64
	n = m.G0
	b = n - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = o + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 8
	p = Fn780(m, b+16, b+44)
	a = m.M
	if p != 0 {
		e = m.G1
		t = m.G0
		c = t - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = e + 461977
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 495508
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
		j = m.G2
		l = 32
		k = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(j+28)<<(uint(l)%64) | base.I64_extend_i32_u(c+k)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(j+k)<<(uint(l)%64) | base.I64_extend_i32_u(c)
		u = m.G1
		Fn217(m, u+3518, c+16, e+594668)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+40))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
		v = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
		d = m.Env.Malloc(m, int32(12))
		a = m.M
		if d == 0 {
			Fn2748(m, 12, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			r = *(*int32)(unsafe.Add(a, uint32(b)+24))
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
			w = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(d))) = w
			f = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
			s = m.G1
			*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s + 493136
			*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
			g = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
			*(*int32)(unsafe.Add(a, uint32(l0))) = g
			h = *(*int32)(unsafe.Add(a, uint32(l2)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(l2))) = i
				if i != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, l2)
					a = m.M
				}
			}
			m.G0 = b + 64
			return
		}
	}
}
func Fn2019(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, q, c, e, d, f, r, s, t, u, v, g, j, w, k, b int32
	var x, y, l, n, z, h, o, p int32
	var A, B, C, D, E, F, G, H int64
	i = 0
	q = m.G0
	c = q - 48
	m.G0 = c
	e = m.Env.PyLong_FromLong(m, i)
	a = m.M
	if e == i {
		goto d
	}
	d = m.Env.PyObject_RichCompare(m, l1, e, int32(2))
	a = m.M
	if d != 0 {
		goto b
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if t == 2 {
		goto f
	}
	Fn187(m, c+47)
	a = m.M
f:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if s == v {
		goto g
	}
	g = c + 8
	j = 0
	w = m.G0
	k = 48
	b = w - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	A = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = D
	m.G0 = b + k
b:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
c:
	if d != 0 {
		goto h
	}
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
	h = c + 8
	E = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = E
	F = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
a:
	m.G0 = c + 48
	return
g:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn189(m, c+8)
	a = m.M
	goto b
d:
	y = m.G1
	Fn167(m, y+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn605(m, l0, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2037(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, u, b, g, v, w, l, x, h, y, e, n, f, o, i, j int32
	var k, p, z, c, A, q, B, d, C int32
	var r, s, D, E int64
	t = l1
	u = m.G0
	b = u - 32
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r
	s = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = s
	g = base.I32_wrap_i64(s)
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if base.I32_wrap_i64(r) != v {
		p = m.G1
		z = m.G0
		c = z - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+16)) = 81
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 50908
		A = 1
		*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(A)
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = p + 495620
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
		Fn2772(m, c+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if w == -1 {
			q = m.G1
			B = m.G0
			d = B - 32
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+16)) = 81
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = q + 50868
			C = 1
			*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(C)
			*(*int32)(unsafe.Add(a, uint32(d)+24)) = q + 495604
			*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
			Fn2772(m, d+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			l = 0
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
			*(*int32)(unsafe.Add(a, uint32(b)+28)) = l
			x = m.Env.PyDict_Next(m, g, b+8|4, b+24, b+28)
			a = m.M
			if x != 0 {
				h = -1
				y = *(*int32)(unsafe.Add(a, uint32(b)+20))
				*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + h
				e = *(*int32)(unsafe.Add(a, uint32(b)+24))
				n = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < n {
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
				}
				f = *(*int32)(unsafe.Add(a, uint32(b)+28))
				o = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < o {
					i = f
					j = h
					k = e
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
					i = f
					j = h
					k = e
				}
			} else {
				i = g
				j = -2
				k = 0
			}
			D = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+48)) = D
			E = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(l0)+40)) = E
			*(*int32)(unsafe.Add(a, uint32(l0)+56)) = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t)
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
			*(*int32)(unsafe.Add(a, uint32(l0))) = j
			m.G0 = b + 32
			return
		}
	}
}
func Fn2057(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, c, h, p, i, j, q, r, k, d, s, t, u, v, w, e int32
	var l, x, n, b, y, f, g int32
	var z, A, B, C, D, E, F, G, H, I, J, K int64
	o = m.G0
	c = o - 96
	m.G0 = c
	Fn450(m, c+8)
	a = m.M
	h = 1
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p != h {
		goto b
	}
	z = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	m.G0 = c + 96
	return
c:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = 255
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = *(*int32)(unsafe.Add(a, uint32(j)))
	r = *(*int32)(unsafe.Add(a, uint32(j)+24))
	k = m.T0[r].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, l2&i, l3&i, q)
	a = m.M
	if k != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
		g = 0
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto d
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(d)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	if u == 2 {
		goto e
	}
	Fn187(m, c+95)
	a = m.M
e:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[8])))
	if t == w {
		goto c
	}
	e = c + 56
	l = 0
	x = m.G0
	n = 48
	b = x - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(l)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
	Fn3039(m, b+36, b+47)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = G
	m.G0 = b + n
f:
	f = c + 56
	H = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	g = 1
	goto a
d:
	Fn189(m, c+56)
	a = m.M
	goto f
}
func Fn2081(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, h, e, t, i, g, f, j, k, l, n, o, p int32
	var c, q, u int32
	var v, w, x int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	e = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if e != 0 {
		goto b
	}
	p = 8
c:
	c = m.Env.Malloc(m, int32(20))
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(c))) = 4294967297
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = q + -1
	if q != 1 {
		goto e
	}
	Fn1271(m, b+8)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
f:
	m.G0 = b + 48
	return
d:
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn194(m, 8, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	x = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = x
	goto f
b:
	t = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i = e << 4
	g = m.Env.Malloc(m, i)
	a = m.M
	if g == 0 {
		goto g
	}
	f = 0
	j = e
h:
	k = b + 32
	Fn2183(m, k, t+f)
	a = m.M
	l = 16
	Fn2184(m, b+l, k)
	a = m.M
	n = g + f
	v = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(n))) = w
	o = j + -1
	if o != 0 {
		f = f + l
		j = o
		goto h
	}
	p = g
	goto c
}
func Fn2217(m *base.Module, l0 int32) {
	a := m.M
	var o, e, p, f, g, b, q, r, h, i, c, s, t, j, k, d int32
	var u, v, l, n int32
	o = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
	if 0 < p {
		goto e
	}
	Fn224(m, e)
	a = m.M
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto a
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if 0 < r {
		goto f
	}
	Fn224(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		goto b
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[5])))
	if 0 < t {
		goto g
	}
	Fn224(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
		goto c
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if 0 < v {
		goto h
	}
	Fn224(m, d)
	a = m.M
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < f {
		goto d
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	if g != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
f:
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
g:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
c:
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
}
func Fn2237(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, h, w, c, i, j, k, x, l, y, n, z int32
	var o, A, B, e, C, p, f, q, D, r, E, b, F, s, G int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		B = m.G0
		e = B - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			C = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(C+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn2083(m, l0+8)
		a = m.M
		v = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < h {
		} else {
			w = m.G8
			*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			D = m.G1
			Fn167(m, D+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				E = m.G0
				b = E - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				F = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(F+s)<<32 | base.I64_extend_i32_u(b)
				G = m.G1
				Fn217(m, G+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				x = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < l {
				} else {
					y = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(y))) = n
					if n != 0 {
					} else {
						z = m.G8
						m.Env.X_Py_Dealloc(m, z)
						a = m.M
					}
				}
				o = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = A + -1
				return
			}
		}
	}
}
func Fn2260(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, g, t, u, h, c, f, v, w, x, i, d, j, y, z int32
	var A, B, k, C, e, l, D, n, o, p, q, E, r int32
	s = m.G0
	b = s - 48
	m.G0 = b
	g = m.G1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[38]))))
	if t != 3 {
		goto d
	}
	i = g + 509500
e:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if y == 3 {
		goto g
	}
	z = Fn615(m, l0)
	a = m.M
	k = z
h:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
i:
	D = m.Env.PyErr_GivenExceptionMatches(m, e, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = b + 48
	return base.B2i32(D != 0)
c:
	r = m.G1
	Fn217(m, r+211340, 81, r+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	E = m.G1
	Fn225(m, b+16, E+41940, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = m.G0
	h = 16
	c = u - h
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f + 511536
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 68004
	v = m.G2
	Fn196(m, b+8, f+509460, v+18, f+41940, 12, c+4)
	a = m.M
	m.G0 = c + h
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = x
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B != 0 {
		goto c
	}
	k = l0 + 24
	goto h
}
func Fn2261(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, g, t, u, h, c, f, v, w, x, i, d, j, y, z int32
	var A, B, k, C, e, l, D, n, o, p, q, E, r int32
	s = m.G0
	b = s - 48
	m.G0 = b
	g = m.G1
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[39]))))
	if t != 3 {
		goto d
	}
	i = g + 512180
e:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
f:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if y == 3 {
		goto g
	}
	z = Fn615(m, l0)
	a = m.M
	k = z
h:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(C)+4))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
i:
	D = m.Env.PyErr_GivenExceptionMatches(m, e, d)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = b + 48
	return base.B2i32(D != 0)
c:
	r = m.G1
	Fn217(m, r+211340, 81, r+525932)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	E = m.G1
	Fn225(m, b+16, E+41970, 18)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = m.G0
	h = 16
	c = u - h
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	f = m.G1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = f + 512968
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f + 68004
	v = m.G2
	Fn196(m, b+8, f+512140, v+22, f+41970, 18, c+4)
	a = m.M
	m.G0 = c + h
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if w != 0 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = x
	goto e
g:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if A != 1 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if B != 0 {
		goto c
	}
	k = l0 + 24
	goto h
}
func Fn2267(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, h, w, c, i, j, k, x, l, y, n, z int32
	var o, A, B, e, C, p, f, q, D, r, E, b, F, s, G int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		B = m.G0
		e = B - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			C = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(C+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn2217(m, l0+8)
		a = m.M
		v = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < h {
		} else {
			w = m.G8
			*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			D = m.G1
			Fn167(m, D+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				E = m.G0
				b = E - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				F = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(F+s)<<32 | base.I64_extend_i32_u(b)
				G = m.G1
				Fn217(m, G+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				x = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < l {
				} else {
					y = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(y))) = n
					if n != 0 {
					} else {
						z = m.G8
						m.Env.X_Py_Dealloc(m, z)
						a = m.M
					}
				}
				o = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = A + -1
				return
			}
		}
	}
}
func Fn2276(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, h, w, c, i, j, k, x, l, y, n, z int32
	var o, A, B, e, C, p, f, q, D, r, E, b, F, s, G int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		B = m.G0
		e = B - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			C = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(C+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn2044(m, l0+8)
		a = m.M
		v = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < h {
		} else {
			w = m.G8
			*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			D = m.G1
			Fn167(m, D+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				E = m.G0
				b = E - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				F = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(F+s)<<32 | base.I64_extend_i32_u(b)
				G = m.G1
				Fn217(m, G+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				x = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < l {
				} else {
					y = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(y))) = n
					if n != 0 {
					} else {
						z = m.G8
						m.Env.X_Py_Dealloc(m, z)
						a = m.M
					}
				}
				o = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = A + -1
				return
			}
		}
	}
}
func Fn2342(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, b, n, j, c, o, e, h, d, p, f, i, g, q, r, k int32
	var s, t int32
	l = m.G0
	b = l - 80
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n == -1 {
		goto d
	}
	Fn1290(m, b, l1)
	a = m.M
	Fn2347(m, l0, b, l2, l3)
	a = m.M
e:
	m.G0 = b + 80
	return
f:
	s = m.G1
	t = m.G1
	Fn217(m, t+206209, 145, s+494528)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn194(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if c == 0 {
		h = j
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = m.Env.Malloc(m, c)
	a = m.M
	if e == 0 {
		goto h
	}
	if c == 0 {
		h = e
		goto a
	}
	base.MemoryCopy(m, e, o, c)
	h = e
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d == 0 {
		i = j
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	f = m.Env.Malloc(m, d)
	a = m.M
	if f == 0 {
		goto g
	}
	if d == 0 {
		i = f
		goto b
	}
	base.MemoryCopy(m, f, p, d)
	i = f
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if g == 0 {
		goto c
	}
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	if r <= 0 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < k {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = k + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = -2147483588
	Fn2347(m, l0, b+40, l2, l3)
	a = m.M
	goto e
}
func Fn2355(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var i, j, k, b, f, g, h, l, n, c, d, e, o int32
	var p, q int64
	i = l3
	j = l4
	k = m.G0
	b = k - 48
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+40)) = uint8(i)
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(j)
	Fn1784(m, b+12, l1, l2, b+32)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f != 2 {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	h = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(h+600272+g<<2)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g+(h+490956)))))
	c = m.Env.Malloc(m, int32(72))
	a = m.M
	if c == 0 {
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
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -2147483575
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(c))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
e:
	m.G0 = b + 48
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
	p = *(*int64)(unsafe.Add(a, uint32(b)+16))
	q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto e
}
func Fn2371(m *base.Module, l0 int32) {
	a := m.M
	var w, b, f, d, g, l, c, h, x, n, e, i, o, j, p, q int32
	var r, k, s, t int32
	var u, y, z, v, A, B int64
	w = m.G0
	b = w - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	if d == g {
		goto a
	}
	if 4 < uint32(f) {
		goto c
	}
	l = d
	c = d*24 + l0 + 4
d:
	h = l + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = h
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z
	if base.I32_wrap_i64(u) == -1 {
		goto a
	}
	Fn1268(m, c)
	a = m.M
	if g != h {
		l = h
		c = c + 24
		goto d
	}
a:
	if 4 < uint32(f) {
		goto e
	}
	if f == 0 {
		goto b
	}
	o = f
	j = l0 + 4
f:
	Fn1268(m, j)
	a = m.M
	p = o + -1
	if p != 0 {
		o = p
		j = j + 24
		goto f
	}
b:
	m.G0 = b + 32
	return
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = d
	e = x + d*24
g:
	i = n + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = i
	v = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	A = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	if base.I32_wrap_i64(v) == -1 {
		goto a
	}
	Fn1268(m, b+8)
	a = m.M
	if g != i {
		n = i
		e = e + 24
		goto g
	}
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r == 0 {
		goto h
	}
	k = q
	s = r
i:
	Fn1268(m, k)
	a = m.M
	t = s + -1
	if t != 0 {
		k = k + 24
		s = t
		goto i
	}
h:
	m.Env.Free(m, q)
	a = m.M
	goto b
}
func Fn2447(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, n, o, c, d, e, p, f, q, r, s int32
	var t, g, h, i, j, u, v, w, x int64
	k = m.G0
	b = k - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn579(m, b+8, l, n, l3)
	a = m.M
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if t != 1 {
		goto a
	}
	g = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	h = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = h
	i = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = j
	u = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = i
	v = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = w
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = g
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = x
	o = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = o
b:
	m.G0 = b + 80
	return
c:
	s = m.G1
	Fn167(m, s+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	c = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
d:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	p = m.G15
	f = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < f {
		goto e
	}
	q = m.G15
	*(*int32)(unsafe.Add(a, uint32(q))) = f + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	r = m.G15
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto b
}
func Fn2449(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var q, c, h, i, j, k, d, r, s, t, u, v, w, e, l, x int32
	var n, b, y, f, g, o, p int32
	var z, A, B, C, D, E, F, G int64
	q = m.G0
	c = q - 64
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
d:
	i = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	j = m.Env.PyDict_GetItemRef(m, l1, l2, c+12)
	a = m.M
	if j < i {
		goto e
	}
	if j != 0 {
		goto f
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	g = k
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b:
	m.G0 = c + 64
	return
c:
	f = c + 24
	D = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	g = 1
	goto a
g:
	Fn189(m, c+24)
	a = m.M
	goto c
h:
	e = c + 24
	l = 0
	x = m.G0
	n = 48
	b = x - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(l)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
	Fn3039(m, b+36, b+47)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = C
	m.G0 = b + n
	goto c
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	g = 0
	goto a
e:
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto g
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if t == 2 {
		goto i
	}
	Fn187(m, c+63)
	a = m.M
i:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if s != v {
		goto h
	}
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, c, g, q, d, r, s, t, u, v, e, h, w, i, b, x int32
	var f, j, k, l, n int32
	var y, z, A, B, C, D, E, F, o int64
	p = m.G0
	c = p - 48
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
c:
	q = m.Env.PyObject_GenericSetAttr(m, l1, l2, l3)
	a = m.M
	if q != -1 {
		o = 0
		goto d
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[7])))
	if t == 2 {
		goto f
	}
	Fn187(m, c+47)
	a = m.M
f:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[8])))
	if s == v {
		goto g
	}
	e = c + 8
	h = 0
	w = m.G0
	i = 48
	b = w - i
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(h)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = B
	m.G0 = b + i
h:
	f = c + 8
	C = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	o = 1
d:
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l3))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l3)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = n
	if n != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
b:
	m.G0 = c + 48
	return
g:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn189(m, c+8)
	a = m.M
	goto h
}
func Fn2455(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, h, w, c, i, j, k, x, l, y, n, z int32
	var o, A, B, e, C, p, f, q, D, r, E, b, F, s, G int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		B = m.G0
		e = B - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			C = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(C+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn2453(m, l0+8)
		a = m.M
		v = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < h {
		} else {
			w = m.G8
			*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			D = m.G1
			Fn167(m, D+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				E = m.G0
				b = E - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				F = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(F+s)<<32 | base.I64_extend_i32_u(b)
				G = m.G1
				Fn217(m, G+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				x = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < l {
				} else {
					y = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(y))) = n
					if n != 0 {
					} else {
						z = m.G8
						m.Env.X_Py_Dealloc(m, z)
						a = m.M
					}
				}
				o = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = A + -1
				return
			}
		}
	}
}
func Fn2545(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, b, t, d, j, u, v, w, k, x, e, y, f, l, n, z int32
	var c, A, o, B, C, D, g, p, E, F, h, G, q, i, r, H int32
	s = m.G0
	b = s - 48
	m.G0 = b
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		goto b
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))) = d + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))))
	if u == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	Fn1000(m, b+8, l0+40, 0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = m.Env.PyUnicode_FromStringAndSize(m, k, x)
	a = m.M
	if e == 0 {
		goto e
	}
	if w == 0 {
		g = e
		goto a
	}
	m.Env.Free(m, k)
	a = m.M
	g = e
a:
	p = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5]))) = E + -1
	m.G0 = b + 48
	return g
e:
	H = m.G1
	Fn167(m, H+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G0
	h = F - 16
	m.G0 = h
	if d != -1 {
		goto f
	}
	G = m.G2
	q = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(G+q)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+q, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l != 0 {
		goto h
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
i:
	g = 0
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(f+4)))
	D = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, l, C, D)
	a = m.M
	goto i
g:
	n = m.G1
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 205295
	A = m.G2
	o = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(A+o)<<32 | base.I64_extend_i32_u(c)
	B = m.G1
	Fn217(m, B+3861, c+o, n+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = m.G1
	Fn217(m, r+205496, 125, r+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2550(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, t, d, j, u, v, w, k, x, e, y, f, l, n, z int32
	var c, A, o, B, C, D, g, p, E, F, h, G, q, i, r, H int32
	s = m.G0
	b = s - 48
	m.G0 = b
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		goto b
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))) = d + 1
	u = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))))
	if u == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	Fn1000(m, b+8, l0+40, 0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = m.Env.PyUnicode_FromStringAndSize(m, k, x)
	a = m.M
	if e == 0 {
		goto e
	}
	if w == 0 {
		g = e
		goto a
	}
	m.Env.Free(m, k)
	a = m.M
	g = e
a:
	p = m.G1
	E = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[5]))) = E + -1
	m.G0 = b + 48
	return g
e:
	H = m.G1
	Fn167(m, H+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G0
	h = F - 16
	m.G0 = h
	if d != -1 {
		goto f
	}
	G = m.G2
	q = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(G+q)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+q, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if y != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l != 0 {
		goto h
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
i:
	g = 0
	goto a
h:
	C = *(*int32)(unsafe.Add(a, uint32(f+4)))
	D = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, l, C, D)
	a = m.M
	goto i
g:
	n = m.G1
	z = m.G0
	c = z - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 205295
	A = m.G2
	o = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(A+o)<<32 | base.I64_extend_i32_u(c)
	B = m.G1
	Fn217(m, B+3861, c+o, n+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	r = m.G1
	Fn217(m, r+205496, 125, r+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2553(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, u, d, j, v, w, x, y, k, z, A, l, B, e, C int32
	var f, n, o, D, c, E, p, F, G, H, g, q, I, J, h, K int32
	var r, i, s, L int32
	t = m.G0
	b = t - 48
	m.G0 = b
	u = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if d <= -1 {
		goto b
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))) = d + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))))
	if v == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if y != 0 {
		goto d
	}
	k = 0
e:
	Fn1009(m, b+8, w, x, k)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = m.Env.PyUnicode_FromStringAndSize(m, l, B)
	a = m.M
	if e == 0 {
		goto g
	}
	if A == 0 {
		g = e
		goto a
	}
	m.Env.Free(m, l)
	a = m.M
	g = e
a:
	q = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5]))) = I + -1
	m.G0 = b + 48
	return g
g:
	L = m.G1
	Fn167(m, L+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G0
	h = J - 16
	m.G0 = h
	if d != -1 {
		goto h
	}
	K = m.G2
	r = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(K+r)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+r, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = l0 + 60
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C != 1 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n != 0 {
		goto j
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
k:
	g = 0
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(f+4)))
	H = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, n, G, H)
	a = m.M
	goto k
i:
	o = m.G1
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 205295
	E = m.G2
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(E+p)<<32 | base.I64_extend_i32_u(c)
	F = m.G1
	Fn217(m, F+3861, c+p, o+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	s = m.G1
	Fn217(m, s+205496, 125, s+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, u, d, j, v, w, x, y, k, z, A, l, B, e, C int32
	var f, n, o, D, c, E, p, F, G, H, g, q, I, J, h, K int32
	var r, i, s, L int32
	t = m.G0
	b = t - 48
	m.G0 = b
	u = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if d <= -1 {
		goto b
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[5]))) = d + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))))
	if v == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if y != 0 {
		goto d
	}
	k = 0
e:
	Fn1009(m, b+8, w, x, k)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	B = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = m.Env.PyUnicode_FromStringAndSize(m, l, B)
	a = m.M
	if e == 0 {
		goto g
	}
	if A == 0 {
		g = e
		goto a
	}
	m.Env.Free(m, l)
	a = m.M
	g = e
a:
	q = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5]))) = I + -1
	m.G0 = b + 48
	return g
g:
	L = m.G1
	Fn167(m, L+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G0
	h = J - 16
	m.G0 = h
	if d != -1 {
		goto h
	}
	K = m.G2
	r = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(K+r)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+r, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = l0 + 60
	goto e
f:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C != 1 {
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n != 0 {
		goto j
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
k:
	g = 0
	goto a
j:
	G = *(*int32)(unsafe.Add(a, uint32(f+4)))
	H = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, n, G, H)
	a = m.M
	goto k
i:
	o = m.G1
	D = m.G0
	c = D - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 205295
	E = m.G2
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(E+p)<<32 | base.I64_extend_i32_u(c)
	F = m.G1
	Fn217(m, F+3861, c+p, o+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	s = m.G1
	Fn217(m, s+205496, 125, s+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2571(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, p, l, h, q, r, f, s, i, t, g, u, v, j int32
	var k, w, x, n, e, y, z, A, B int32
	var o int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if d == 0 {
		goto c
	}
	if uint32(d) < uint32(b) {
		goto e
	}
	if b == d {
		goto c
	}
f:
	B = m.G1
	Fn2785(m, c, b, d, b, B+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = 0
	if 3 <= uint32(b-d) {
		goto g
	}
	j = d
	k = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	return
e:
	p = int32(*(*int8)(unsafe.Add(a, uint32(c+d))))
	if p < -64 {
		goto f
	}
	goto c
b:
	A = m.G1
	Fn2785(m, c, b, i, g, A+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = m.G1
	x = m.G0
	n = 32
	e = x - n
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f
	y = m.G2
	o = base.I64_extend_i32_u(y+n) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = o | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = o | base.I64_extend_i32_u(e+12)
	z = m.G1
	Fn217(m, z+1375, e+16, w+596152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = c + d
	q = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(h+2))))
	if (q^12090|(r^47))&65535 != 0 {
		j = h
		k = l
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if f == b {
		j = h
		k = l
		goto a
	}
	if uint32(b) <= uint32(f) {
		goto h
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c+f))))
	if s != 58 {
		j = h
		k = l
		goto a
	}
	i = f + 1
	t = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	g = t + -1
	if uint32(g) <= uint32(f) {
		goto b
	}
	if uint32(b) < uint32(g) {
		goto b
	}
	if i == b {
		goto d
	}
	u = int32(*(*int8)(unsafe.Add(a, uint32(c+i))))
	if u < -64 {
		goto b
	}
	if g == b {
		goto d
	}
	v = int32(*(*int8)(unsafe.Add(a, uint32(c+g))))
	if v <= -65 {
		goto b
	}
d:
	j = g - i
	k = c + i
	goto a
}
func Fn2602(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, u, e, i, v, w, x, j, y, k, z, c, A, B, f int32
	var l, n, C, d, D, o, E, F, G, p, q, H, I, g, J, r int32
	var h, s int32
	t = m.G0
	b = t - 48
	m.G0 = b
	u = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[5])))
	if e <= -1 {
		goto b
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[5]))) = e + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))))
	if v == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	Fn249(m, b+8, w+496832, l1, l2, l3, b+4, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 0 {
		p = l0
		goto a
	}
	k = m.G1
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k + 202413
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k + 523828
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G0
	g = I - 16
	m.G0 = g
	if e != -1 {
		goto f
	}
	J = m.G2
	r = 8
	h = m.G1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(J+r)<<32 | base.I64_extend_i32_u(h+525876)
	Fn217(m, h+3861, g+r, h+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	q = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[5]))) = H + -1
	m.G0 = b + 48
	return p
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B != 1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if l != 0 {
		goto h
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
i:
	p = 0
	goto a
h:
	F = *(*int32)(unsafe.Add(a, uint32(f+4)))
	G = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, l, F, G)
	a = m.M
	goto i
g:
	n = m.G1
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 205295
	D = m.G2
	o = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(D+o)<<32 | base.I64_extend_i32_u(d)
	E = m.G1
	Fn217(m, E+3861, d+o, n+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = m.G1
	Fn217(m, s+205496, 125, s+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2605(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, h, w, c, i, j, k, x, l, y, n, z int32
	var o, A, B, e, C, p, f, q, D, r, E, b, F, s, G int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		B = m.G0
		e = B - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			C = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(C+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		Fn2097(m, l0+8)
		a = m.M
		v = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(v)))
		if 1073741823 < h {
		} else {
			w = m.G8
			*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			D = m.G1
			Fn167(m, D+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				E = m.G0
				b = E - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				F = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(F+s)<<32 | base.I64_extend_i32_u(b)
				G = m.G1
				Fn217(m, G+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				x = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(x)))
				if 1073741823 < l {
				} else {
					y = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(y))) = n
					if n != 0 {
					} else {
						z = m.G8
						m.Env.X_Py_Dealloc(m, z)
						a = m.M
					}
				}
				o = m.G1
				A = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = A + -1
				return
			}
		}
	}
}
func Fn2668(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, n, o, p, q, r, f, s, g, h, t, u, N, v, O, i int32
	var w, x, y, j, k, z, A, P, Q, B, C, D, R, S, E, b int32
	var T, U, V, W, F, c, X, Y, Z, aa, G, d, ab, ac, ad, ae int32
	var H, e, af, ag int32
	var I, J, K, L int64
	n = l0
	p = l0 + 4
	r = 0
	l = n
	o = p
	q = r
b:
	f = *(*int32)(unsafe.Add(a, uint32(l)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if uint32(g) <= uint32(f) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(g) <= uint32(h) {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	u = 12
	N = *(*int32)(unsafe.Add(a, uint32(t+h*u)+8))
	v = f * u
	O = *(*int32)(unsafe.Add(a, uint32(t+v)+8))
	if uint32(O) <= uint32(N) {
		goto e
	}
	i = q
	w = h
f:
	x = l0 + i
	*(*int32)(unsafe.Add(a, uint32(x+4))) = w
	if i != 0 {
		goto g
	}
	B = l0
h:
	*(*int32)(unsafe.Add(a, uint32(B))) = f
e:
	C = 4
	D = o + C
	if D != l0+l1<<2 {
		n = o
		p = D
		r = q + C
		l = n
		o = p
		q = r
		goto b
	}
	return
i:
	ad = m.G1
	ae = m.G0
	H = 32
	e = ae - H
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = k
	af = m.G2
	L = base.I64_extend_i32_u(af+H) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = L | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = L | base.I64_extend_i32_u(e+12)
	ag = m.G1
	Fn217(m, ag+1375, e+16, ad+518996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Z = m.G1
	aa = m.G0
	G = 32
	d = aa - G
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = f
	ab = m.G2
	K = base.I64_extend_i32_u(ab+G) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = K | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = K | base.I64_extend_i32_u(d+12)
	ac = m.G1
	Fn217(m, ac+1375, d+16, Z+518980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	V = m.G1
	W = m.G0
	F = 32
	c = W - F
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	X = m.G2
	J = base.I64_extend_i32_u(X+F) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = J | base.I64_extend_i32_u(c+12)
	Y = m.G1
	Fn217(m, Y+1375, c+16, V+518996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	R = m.G1
	S = m.G0
	E = 32
	b = S - E
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	T = m.G2
	I = base.I64_extend_i32_u(T+E) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = I | base.I64_extend_i32_u(b+12)
	U = m.G1
	Fn217(m, U+1375, b+16, R+518980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = l0 + z + 4
	goto h
g:
	y = *(*int32)(unsafe.Add(a, uint32(l2)))
	j = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if uint32(j) <= uint32(f) {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(x+-4)))
	if uint32(j) <= uint32(k) {
		goto i
	}
	z = i + -4
	A = *(*int32)(unsafe.Add(a, uint32(y)+4))
	P = *(*int32)(unsafe.Add(a, uint32(A+k*12)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(A+v)+8))
	if uint32(P) < uint32(Q) {
		i = z
		w = k
		goto f
	}
	goto a
	goto a
}
func Fn2676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, d, n, o, p, q, f, r, g, s, t, h, i, j int32
	var c, u, v, w, x, y, z, A, B, C, D, E, e int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 257
	d = m.G1
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, d+69251, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = m.G2
	r = Fn302(m, b+8, d+69263, 7, l0, f+324)
	a = m.M
	g = 5
	s = Fn302(m, r, d+69246, g, l0+256, f+271)
	a = m.M
	t = Fn302(m, s, d+69270, g, b+4, f+272)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		e = j
	} else {
		if i&1 != 0 {
			e = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(t)))
			u = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if u&128 != 0 {
				A = m.G1
				B = *(*int32)(unsafe.Add(a, uint32(c)))
				C = *(*int32)(unsafe.Add(a, uint32(c)+4))
				D = *(*int32)(unsafe.Add(a, uint32(C)+12))
				E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+208778, 1)
				a = m.M
				e = E
			} else {
				v = m.G1
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, v+75474, 2)
				a = m.M
				e = z
			}
		}
	}
	m.G0 = b + 16
	return e & 1
}
func Fn2685(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, o, b, d, p, q, r, s, f, g, h, t, i, u, v, j int32
	var k, l, c, w, x, y, z, A, B, C, D, E, F, G, e int32
	n = 0
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 2
	d = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, d+69320, 15)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 5
	g = m.G2
	h = g + 271
	t = Fn302(m, b+8, d+69246, f, l0, h)
	a = m.M
	i = 1
	u = Fn302(m, t, d+69270, f, l0+i, h)
	a = m.M
	v = Fn302(m, u, d+69289, f, b+4, g+272)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	l = j | k
	if j != i {
		e = l
	} else {
		if k&1 != 0 {
			e = l
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(v)))
			w = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if w&128 != 0 {
				C = m.G1
				D = *(*int32)(unsafe.Add(a, uint32(c)))
				E = *(*int32)(unsafe.Add(a, uint32(c)+4))
				F = *(*int32)(unsafe.Add(a, uint32(E)+12))
				G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+208778, 1)
				a = m.M
				e = G
			} else {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, x+75474, 2)
				a = m.M
				e = B
			}
		}
	}
	m.G0 = b + 16
	return e & 1
}
func Fn2692(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, d, k, v, l, w, x, y, z, n, A, o, B, f, C, g int32
	var D, b, E, F, G, H, I, J, K, L, N, O, h, P, c, Q int32
	var R, S, T, U, V, W, p, X, e, Y int32
	var i, q, r, Z, j, s, t int64
	u = m.G0
	d = u - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	Fn2656(m, d, l1, l2, l5, l4)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != 1 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N
	Z = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
e:
	m.G0 = d + 32
	return
f:
	p = m.G1
	X = m.G0
	e = X - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = p + 206688
	Y = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = p + 527568
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G1
	h = O + 526972
	P = m.G0
	c = P - 32
	m.G0 = c
	if uint32(l3) < uint32(l4) {
		goto g
	}
	if uint32(l3) < uint32(l5) {
		goto h
	}
	Q = m.G2
	j = base.I64_extend_i32_u(Q+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j | base.I64_extend_i32_u(c+8)
	R = m.G1
	Fn217(m, R+1206, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto a
d:
	f = 0
	C = m.G1
	g = C + 526988
	D = m.G0
	b = D - 32
	m.G0 = b
	if uint32(l3) < uint32(f) {
		goto k
	}
	if uint32(l3) < uint32(l5) {
		goto l
	}
	E = m.G2
	i = base.I64_extend_i32_u(E+32) << 32
	if uint32(f) <= uint32(l5) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	F = m.G1
	Fn217(m, F+1206, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(l5) < uint32(l4) {
		goto b
	}
	if uint32(l3) < uint32(l5) {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if !(uint32(v) <= uint32(l5-l4)) {
		Fn2656(m, d, l1, l2, l5, l4)
		a = m.M
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	w = *(*int32)(unsafe.Add(a, uint32(l)+8))
	x = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.T0[x].(func(*base.Module, int32, int32, int32, int32))(m, d+16, k+(w+-1)&-8+8, l2+l4, l2+l5)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if y != 1 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+24))
	n = z - l2
	A = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = A - l2
	if uint32(o) < uint32(n) {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	K = m.G1
	Fn217(m, K+1881, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	I = m.G2
	r = base.I64_extend_i32_u(I+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	J = m.G1
	Fn217(m, J+1881, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	G = m.G2
	q = base.I64_extend_i32_u(G+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = q | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q | base.I64_extend_i32_u(b+8)
	H = m.G1
	Fn217(m, H+1824, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j | base.I64_extend_i32_u(c+8)
	W = m.G1
	Fn217(m, W+1881, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	U = m.G2
	t = base.I64_extend_i32_u(U+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t | base.I64_extend_i32_u(c+8)
	V = m.G1
	Fn217(m, V+1881, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	S = m.G2
	s = base.I64_extend_i32_u(S+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = s | base.I64_extend_i32_u(c+8)
	T = m.G1
	Fn217(m, T+1824, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+209152, 6)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn2703(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn2703(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn2705(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+209253, 8)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn2707(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn2707(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn2710(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, h, d, i, e, q, r, f, s, t, j, k, u, v int32
	var w, x, y, g, l, n, z, A, B, C, D, E, F, c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	p = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+209509, 15)
	a = m.M
	if q != 0 {
		c = h
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	f = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, f)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	j = m.G1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = *(*int32)(unsafe.Add(a, uint32(j+602216+k<<2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+491444+k))))
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u, v)
	a = m.M
	if w == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 16
	return c
b:
	E = m.G1
	F = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, E+209296, 1)
	a = m.M
	c = F
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	l = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	z = *(*int32)(unsafe.Add(a, uint32(l+602192+n<<2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+491436+n))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	B = Fn840(m, b, z, A)
	a = m.M
	if B != 0 {
		c = g
		goto a
	}
	C = m.G1
	D = Fn840(m, b, C+75299, 2)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn2744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, k, l, f, g, B, C, n, i, h, j, o, p, q, D, r int32
	var E, F, G, s, b, H, I, J, K, t, c, L, N, O, P, u int32
	var d, Q, R, S, T, v, e, U, V int32
	var W, X, Y, Z, w, x, y, z int64
	A = m.G0
	k = A - 32
	m.G0 = k
	if l3 == l4 {
		goto a
	}
	if uint32(l2) <= uint32(l3) {
		goto b
	}
	if uint32(l2) <= uint32(l4) {
		goto c
	}
	l = 20
	f = l1 + l3*l
	W = *(*int64)(unsafe.Add(a, uint32(f)))
	g = l1 + l4*l
	B = *(*int32)(unsafe.Add(a, uint32(g)+16))
	X = *(*int64)(unsafe.Add(a, uint32(g)+8))
	Y = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(f))) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = X
	C = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = B
	*(*int64)(unsafe.Add(a, uint32(g))) = W
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = C
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	i = int32(uint32(l3) >> (uint(n) % 32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) <= uint32(i) {
		goto d
	}
	j = int32(uint32(l4) >> (uint(n) % 32))
	if uint32(h) <= uint32(j) {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = 2
	q = o + i<<(uint(p)%32)
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	r = o + j<<(uint(p)%32)
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(r))) = D
a:
	m.G0 = k + 32
	return
e:
	S = m.G1
	T = m.G0
	v = 32
	e = T - v
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = j
	U = m.G2
	z = base.I64_extend_i32_u(U+v) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = z | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = z | base.I64_extend_i32_u(e+12)
	V = m.G1
	Fn217(m, V+1375, e+16, S+518644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = m.G1
	P = m.G0
	u = 32
	d = P - u
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	Q = m.G2
	y = base.I64_extend_i32_u(Q+u) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = y | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = y | base.I64_extend_i32_u(d+12)
	R = m.G1
	Fn217(m, R+1375, d+16, O+518644)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	J = m.G1
	K = m.G0
	t = 32
	c = K - t
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	L = m.G2
	x = base.I64_extend_i32_u(L+t) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = x | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = x | base.I64_extend_i32_u(c+12)
	N = m.G1
	Fn217(m, N+1375, c+16, J+520632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	F = m.G1
	G = m.G0
	s = 32
	b = G - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	H = m.G2
	w = base.I64_extend_i32_u(H+s) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+12)
	I = m.G1
	Fn217(m, I+1375, b+16, F+520632)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2753(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, G, b, d, r, H, e, s, I, f, t, u, J, g, v, K int32
	var h, w, L, i, x, N, y, z, A, j, k, O, l, P, B, C int32
	var Q, D, n, E, c, R, S, F, o, p int32
	q = 0
	G = m.G1
	b = G + 80524
	if uint32(l0) < 73459 {
		goto b
	}
	d = 18
c:
	r = d | 9
	H = *(*int32)(unsafe.Add(a, uint32(b+r<<2)))
	if uint32(l0) < uint32(H&2097151) {
		goto d
	}
	e = r
e:
	s = e | 4
	I = *(*int32)(unsafe.Add(a, uint32(b+s<<2)))
	if uint32(l0) < uint32(I&2097151) {
		goto f
	}
	f = s
g:
	t = 2
	u = f + t
	J = *(*int32)(unsafe.Add(a, uint32(b+u<<(uint(t)%32))))
	if uint32(l0) < uint32(J&2097151) {
		goto h
	}
	g = u
i:
	v = g + 1
	K = *(*int32)(unsafe.Add(a, uint32(b+v<<2)))
	if uint32(l0) < uint32(K&2097151) {
		goto j
	}
	h = v
k:
	w = h + 1
	L = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	if uint32(l0) < uint32(L&2097151) {
		goto l
	}
	i = w
m:
	x = 2
	N = *(*int32)(unsafe.Add(a, uint32(b+i<<(uint(x)%32))))
	y = 11
	z = N << (uint(y) % 32)
	A = l0 << (uint(y) % 32)
	j = base.B2i32(z == A) + base.B2i32(uint32(z) < uint32(A)) + i
	k = b + j<<(uint(x)%32)
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	l = int32(uint32(O) >> 21)
	if 34 < uint32(j) {
		C = 927
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = int32(uint32(P) >> 21)
	if j == 0 {
		D = q
		n = B
		goto o
	}
	C = B
n:
	Q = *(*int32)(unsafe.Add(a, uint32(k+-4)))
	D = Q & 2097151
	n = C
o:
	if n+(l^-1) == 0 {
		p = l
		goto a
	}
	E = 0
	c = l
p:
	R = m.G1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+72489+c))))
	F = E + S
	if uint32(l0-D) < uint32(F) {
		p = c
		goto a
	}
	o = c + 1
	if n+-1 != o {
		E = F
		c = o
		goto p
	}
	p = o
a:
	return p & 1
b:
	d = q
	goto c
d:
	e = d
	goto e
f:
	f = e
	goto g
h:
	g = f
	goto i
j:
	h = g
	goto k
l:
	i = h
	goto m
}
func Fn2789(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, G, b, d, r, H, e, s, I, f, t, u, J, g, v, K int32
	var h, w, L, i, x, N, y, z, A, j, k, O, l, P, B, C int32
	var Q, D, n, E, c, R, S, F, o, p int32
	q = 0
	G = m.G1
	b = G + 80668
	if uint32(l0) < 69291 {
		goto b
	}
	d = 16
c:
	r = d | 8
	H = *(*int32)(unsafe.Add(a, uint32(b+r<<2)))
	if uint32(l0) < uint32(H&2097151) {
		goto d
	}
	e = r
e:
	s = e | 4
	I = *(*int32)(unsafe.Add(a, uint32(b+s<<2)))
	if uint32(l0) < uint32(I&2097151) {
		goto f
	}
	f = s
g:
	t = 2
	u = f | t
	J = *(*int32)(unsafe.Add(a, uint32(b+u<<(uint(t)%32))))
	if uint32(l0) < uint32(J&2097151) {
		goto h
	}
	g = u
i:
	v = g + 1
	K = *(*int32)(unsafe.Add(a, uint32(b+v<<2)))
	if uint32(l0) < uint32(K&2097151) {
		goto j
	}
	h = v
k:
	w = h + 1
	L = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	if uint32(l0) < uint32(L&2097151) {
		goto l
	}
	i = w
m:
	x = 2
	N = *(*int32)(unsafe.Add(a, uint32(b+i<<(uint(x)%32))))
	y = 11
	z = N << (uint(y) % 32)
	A = l0 << (uint(y) % 32)
	j = base.B2i32(z == A) + base.B2i32(uint32(z) < uint32(A)) + i
	k = b + j<<(uint(x)%32)
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	l = int32(uint32(O) >> 21)
	if 31 < uint32(j) {
		C = 779
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = int32(uint32(P) >> 21)
	if j == 0 {
		D = q
		n = B
		goto o
	}
	C = B
n:
	Q = *(*int32)(unsafe.Add(a, uint32(k+-4)))
	D = Q & 2097151
	n = C
o:
	if n+(l^-1) == 0 {
		p = l
		goto a
	}
	E = 0
	c = l
p:
	R = m.G1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+73416+c))))
	F = E + S
	if uint32(l0-D) < uint32(F) {
		p = c
		goto a
	}
	o = c + 1
	if n+-1 != o {
		E = F
		c = o
		goto p
	}
	p = o
a:
	return p & 1
b:
	d = q
	goto c
d:
	e = d
	goto e
f:
	f = e
	goto g
h:
	g = f
	goto i
j:
	h = g
	goto k
l:
	i = h
	goto m
}
func Fn2793(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, G, b, d, r, H, e, s, I, f, t, J, g, u, v, K int32
	var h, w, L, i, x, N, y, z, A, j, k, O, l, P, B, C int32
	var Q, D, n, E, c, R, S, F, o, p int32
	q = 0
	G = m.G1
	b = G + 80284
	if uint32(l0) < 111356 {
		goto b
	}
	d = 30
c:
	r = d + 15
	H = *(*int32)(unsafe.Add(a, uint32(b+r<<2)))
	if uint32(l0) < uint32(H&2097151) {
		goto d
	}
	e = r
e:
	s = e + 7
	I = *(*int32)(unsafe.Add(a, uint32(b+s<<2)))
	if uint32(l0) < uint32(I&2097151) {
		goto f
	}
	f = s
g:
	t = f + 4
	J = *(*int32)(unsafe.Add(a, uint32(b+t<<2)))
	if uint32(l0) < uint32(J&2097151) {
		goto h
	}
	g = t
i:
	u = 2
	v = g + u
	K = *(*int32)(unsafe.Add(a, uint32(b+v<<(uint(u)%32))))
	if uint32(l0) < uint32(K&2097151) {
		goto j
	}
	h = v
k:
	w = h + 1
	L = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	if uint32(l0) < uint32(L&2097151) {
		goto l
	}
	i = w
m:
	x = 2
	N = *(*int32)(unsafe.Add(a, uint32(b+i<<(uint(x)%32))))
	y = 11
	z = N << (uint(y) % 32)
	A = l0 << (uint(y) % 32)
	j = base.B2i32(z == A) + base.B2i32(uint32(z) < uint32(A)) + i
	k = b + j<<(uint(x)%32)
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	l = int32(uint32(O) >> 21)
	if 58 < uint32(j) {
		C = 1461
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = int32(uint32(P) >> 21)
	if j == 0 {
		D = q
		n = B
		goto o
	}
	C = B
n:
	Q = *(*int32)(unsafe.Add(a, uint32(k+-4)))
	D = Q & 2097151
	n = C
o:
	if n+(l^-1) == 0 {
		p = l
		goto a
	}
	E = 0
	c = l
p:
	R = m.G1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+71028+c))))
	F = E + S
	if uint32(l0-D) < uint32(F) {
		p = c
		goto a
	}
	o = c + 1
	if n+-1 != o {
		E = F
		c = o
		goto p
	}
	p = o
a:
	return p & 1
b:
	d = q
	goto c
d:
	e = d
	goto e
f:
	f = e
	goto g
h:
	g = f
	goto i
j:
	h = g
	goto k
l:
	i = h
	goto m
}
func Fn2798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, q, e, g, r, o, p, s, t, J, u, d, v, w, x, K int32
	var y, L, z, A, f, B, N, O, h, P, b, Q, R, S, T, U int32
	var V, W, i, X, j, Y, c, Z, aa, ab, ac, ad, ae, af, C, D int32
	var E int32
	var k, F, G, l, H, I int64
	n = (l2+3)&-4 - l2
	if uint32(l3) < uint32(n) {
		g = l3
		r = l3
		goto a
	}
	q = (l3 - n) & 7
	e = l3 - q
	if uint32(l3) < uint32(q) {
		goto b
	}
	g = e
	r = n
a:
	o = l3 - g
	p = l3 + l2 + -1
c:
	if o == 0 {
		goto d
	}
	s = -1
	t = o + s
	J = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if J != l1&255 {
		o = t
		p = p + s
		goto c
	}
	C = t + g
e:
	D = C
	E = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	return
g:
	i = 0
	X = m.G1
	j = X + 522148
	Y = m.G0
	c = Y - 32
	m.G0 = c
	if uint32(l3) < uint32(i) {
		goto h
	}
	if uint32(l3) < uint32(d) {
		goto i
	}
	Z = m.G2
	l = base.I64_extend_i32_u(Z+32) << 32
	if uint32(i) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
	aa = m.G1
	Fn217(m, aa+1206, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	O = m.G1
	h = O + 522164
	P = m.G0
	b = P - 32
	m.G0 = b
	if uint32(l3) < uint32(e) {
		goto k
	}
	if uint32(l3) < uint32(l3) {
		goto l
	}
	Q = m.G2
	k = base.I64_extend_i32_u(Q+32) << 32
	if uint32(e) <= uint32(l3) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	R = m.G1
	Fn217(m, R+1206, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = l1 & 255 * 16843009
	d = g
n:
	if uint32(d) <= uint32(r) {
		goto o
	}
	v = -8
	w = 16843008
	x = l2 + d
	K = *(*int32)(unsafe.Add(a, uint32(x+v)))
	y = K ^ u
	L = *(*int32)(unsafe.Add(a, uint32(x+-4)))
	z = L ^ u
	A = -2139062144
	if (w-y|y)&(w-z|z)&A == A {
		d = d + v
		goto n
	}
o:
	if uint32(l3) < uint32(d) {
		goto g
	}
	f = d
p:
	if f == 0 {
		D = f
		E = 0
		goto f
	}
	B = f + -1
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l2+-1+f))))
	if N == l1&255 {
		C = B
		goto e
	}
	f = B
	goto p
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	W = m.G1
	Fn217(m, W+1881, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	U = m.G2
	G = base.I64_extend_i32_u(U+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G | base.I64_extend_i32_u(b+8)
	V = m.G1
	Fn217(m, V+1881, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	S = m.G2
	F = base.I64_extend_i32_u(S+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F | base.I64_extend_i32_u(b+8)
	T = m.G1
	Fn217(m, T+1824, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
	af = m.G1
	Fn217(m, af+1881, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	ad = m.G2
	I = base.I64_extend_i32_u(ad+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = I | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = I | base.I64_extend_i32_u(c+8)
	ae = m.G1
	Fn217(m, ae+1881, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	ab = m.G2
	H = base.I64_extend_i32_u(ab+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H | base.I64_extend_i32_u(c+8)
	ac = m.G1
	Fn217(m, ac+1824, c+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2800(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, G, b, d, r, H, e, s, I, f, t, J, g, u, v, K int32
	var h, w, L, i, x, N, y, z, A, j, k, O, l, P, B, C int32
	var Q, D, n, E, c, R, S, F, o, p int32
	q = 0
	G = m.G1
	b = G + 76832
	if uint32(l0) < 101595 {
		goto b
	}
	d = 27
c:
	r = d + 13
	H = *(*int32)(unsafe.Add(a, uint32(b+r<<2)))
	if uint32(l0) < uint32(H&2097151) {
		goto d
	}
	e = r
e:
	s = e + 7
	I = *(*int32)(unsafe.Add(a, uint32(b+s<<2)))
	if uint32(l0) < uint32(I&2097151) {
		goto f
	}
	f = s
g:
	t = f + 3
	J = *(*int32)(unsafe.Add(a, uint32(b+t<<2)))
	if uint32(l0) < uint32(J&2097151) {
		goto h
	}
	g = t
i:
	u = 2
	v = g + u
	K = *(*int32)(unsafe.Add(a, uint32(b+v<<(uint(u)%32))))
	if uint32(l0) < uint32(K&2097151) {
		goto j
	}
	h = v
k:
	w = h + 1
	L = *(*int32)(unsafe.Add(a, uint32(b+w<<2)))
	if uint32(l0) < uint32(L&2097151) {
		goto l
	}
	i = w
m:
	x = 2
	N = *(*int32)(unsafe.Add(a, uint32(b+i<<(uint(x)%32))))
	y = 11
	z = N << (uint(y) % 32)
	A = l0 << (uint(y) % 32)
	j = base.B2i32(z == A) + base.B2i32(uint32(z) < uint32(A)) + i
	k = b + j<<(uint(x)%32)
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	l = int32(uint32(O) >> 21)
	if 52 < uint32(j) {
		C = 1547
		goto n
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = int32(uint32(P) >> 21)
	if j == 0 {
		D = q
		n = B
		goto o
	}
	C = B
n:
	Q = *(*int32)(unsafe.Add(a, uint32(k+-4)))
	D = Q & 2097151
	n = C
o:
	if n+(l^-1) == 0 {
		p = l
		goto a
	}
	E = 0
	c = l
p:
	R = m.G1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+69481+c))))
	F = E + S
	if uint32(l0-D) < uint32(F) {
		p = c
		goto a
	}
	o = c + 1
	if n+-1 != o {
		E = F
		c = o
		goto p
	}
	p = o
a:
	return p & 1
b:
	d = q
	goto c
d:
	e = d
	goto e
f:
	f = e
	goto g
h:
	g = f
	goto i
j:
	h = g
	goto k
l:
	i = h
	goto m
}
func Fn2801(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, F, b, d, r, G, e, s, H, f, t, I, g, u, J, h int32
	var v, K, i, w, L, x, y, z, j, k, N, l, O, A, B, P int32
	var C, n, D, c, Q, R, E, o, p int32
	q = 0
	F = m.G1
	b = F + 80800
	if uint32(l0) < 71248 {
		goto b
	}
	d = 22
c:
	r = d + 11
	G = *(*int32)(unsafe.Add(a, uint32(b+r<<2)))
	if uint32(l0) < uint32(G&2097151) {
		goto d
	}
	e = r
e:
	s = e + 5
	H = *(*int32)(unsafe.Add(a, uint32(b+s<<2)))
	if uint32(l0) < uint32(H&2097151) {
		goto f
	}
	f = s
g:
	t = f + 3
	I = *(*int32)(unsafe.Add(a, uint32(b+t<<2)))
	if uint32(l0) < uint32(I&2097151) {
		goto h
	}
	g = t
i:
	u = g + 1
	J = *(*int32)(unsafe.Add(a, uint32(b+u<<2)))
	if uint32(l0) < uint32(J&2097151) {
		goto j
	}
	h = u
k:
	v = h + 1
	K = *(*int32)(unsafe.Add(a, uint32(b+v<<2)))
	if uint32(l0) < uint32(K&2097151) {
		goto l
	}
	i = v
m:
	w = 2
	L = *(*int32)(unsafe.Add(a, uint32(b+i<<(uint(w)%32))))
	x = 11
	y = L << (uint(x) % 32)
	z = l0 << (uint(x) % 32)
	j = base.B2i32(y == z) + base.B2i32(uint32(y) < uint32(z)) + i
	k = b + j<<(uint(w)%32)
	N = *(*int32)(unsafe.Add(a, uint32(k)))
	l = int32(uint32(N) >> 21)
	if 42 < uint32(j) {
		B = 295
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(k)+4))
	A = int32(uint32(O) >> 21)
	if j == 0 {
		C = q
		n = A
		goto o
	}
	B = A
n:
	P = *(*int32)(unsafe.Add(a, uint32(k+-4)))
	C = P & 2097151
	n = B
o:
	if n+(l^-1) == 0 {
		p = l
		goto a
	}
	D = 0
	c = l
p:
	Q = m.G1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+74195+c))))
	E = D + R
	if uint32(l0-C) < uint32(E) {
		p = c
		goto a
	}
	o = c + 1
	if n+-1 != o {
		D = E
		c = o
		goto p
	}
	p = o
a:
	return p & 1
b:
	d = q
	goto c
d:
	e = d
	goto e
f:
	f = e
	goto g
h:
	g = f
	goto i
j:
	h = g
	goto k
l:
	i = h
	goto m
}
func Fn2837(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, t, g, h, b, u, c, v, i, w, d, j, k, l, n, x int32
	var y, e, z, o, p, A, q, f, B, C, r int32
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if s != 0 {
		goto b
	}
	g = 1020
c:
	h = int32(uint32(l1)>>14) + g
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(h) < uint32(b) {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	return u + -1
a:
	return r + l1&15
e:
	f = 1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c+e<<(uint(f)%32)))))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c+p<<(uint(f)%32)))))
	r = B<<(uint(o<<(uint(f)%32)+2)%32)&196608 | C
	goto a
f:
	q = m.G1
	Fn217(m, q+201183, 187, q+523624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(t) <= uint32(l1) {
		goto f
	}
	g = 64
	goto c
d:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = int32(*(*uint16)(unsafe.Add(a, uint32(c+h<<1))))
	i = int32(uint32(l1)>>9)&31 + v
	if !(uint32(i) < uint32(b)) {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		return w + -1
	}
	d = int32(uint32(l1) >> 4)
	j = d & 31
	k = int32(*(*int16)(unsafe.Add(a, uint32(c+i<<1))))
	l = k & 65535
	if k < 0 {
		goto g
	}
	n = j + l
	if uint32(n) < uint32(b) {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	return x + -1
g:
	e = int32(uint32(j)>>3) | d&24 + l&32767
	if uint32(e) < uint32(b) {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	return z + -1
h:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c+n<<1))))
	r = y
	goto a
i:
	o = d & 7
	p = o + e + 1
	if uint32(p) < uint32(b) {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	return A + -1
}
func Fn2968(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, h, d, i, e, q, r, f, s, t, j, k, u, v int32
	var w, x, y, g, l, n, z, A, B, C, D, E, F, c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	p = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+209509, 15)
	a = m.M
	if q != 0 {
		c = h
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	f = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, f)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	j = m.G1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = *(*int32)(unsafe.Add(a, uint32(j+603344+k<<2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+491744+k))))
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u, v)
	a = m.M
	if w == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 16
	return c
b:
	E = m.G1
	F = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, E+209296, 1)
	a = m.M
	c = F
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	l = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	z = *(*int32)(unsafe.Add(a, uint32(l+603320+n<<2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+491736+n))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	B = Fn840(m, b, z, A)
	a = m.M
	if B != 0 {
		c = g
		goto a
	}
	C = m.G1
	D = Fn840(m, b, C+75299, 2)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn2971(m *base.Module, l0 int32) {
	a := m.M
	var t, d, g, u, v, w, x, h, y, c, i, j, k, z, l, A int32
	var n, B, o, C, D, e, E, p, f, q, F, r, G, b, H, s int32
	var I int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	t = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[5])))
	if d <= -1 {
		D = m.G0
		e = D - 16
		m.G0 = e
		if d != -1 {
			q = m.G1
			Fn217(m, q+205496, 125, q+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			E = m.G2
			p = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(E+p)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+p, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[5]))) = d + 1
		u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))))
		if u == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if v == 0 {
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			m.Env.Free(m, w)
			a = m.M
		}
		x = m.G8
		h = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < h {
		} else {
			y = m.G8
			*(*int32)(unsafe.Add(a, uint32(y))) = h + 1
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
			F = m.G1
			Fn167(m, F+525588)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if i == 0 {
				r = m.G1
				G = m.G0
				b = G - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = r + 206117
				H = m.G2
				s = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(H+s)<<32 | base.I64_extend_i32_u(b)
				I = m.G1
				Fn217(m, I+3861, b+s, r+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[i].(func(*base.Module, int32))(m, l0)
				a = m.M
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
				z = m.G8
				l = *(*int32)(unsafe.Add(a, uint32(z)))
				if 1073741823 < l {
				} else {
					A = m.G8
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(A))) = n
					if n != 0 {
					} else {
						B = m.G8
						m.Env.X_Py_Dealloc(m, B)
						a = m.M
					}
				}
				o = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5])))
				*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[5]))) = C + -1
				return
			}
		}
	}
}
func Fn2990(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, b, O, B, f, C, g, P, Q, i, R, S, T, d, j, D int32
	var U, V, k, l, W, X, n, E, Y, Z, aa, o, p, ab, ac, q int32
	var F, ad, ae, r, af, ag, ah, ai, aj, s, ak, G, h, al, e, t int32
	var H, am, an, u, v, ao, ap, w, I, aq, ar, as, x, y, at, au int32
	var z, J, av, aw, A, ax, ay, az, aA, aB, K, L, aC, aD, c int32
	var aE int64
	N = m.G0
	b = N - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	O = m.G1
	B = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(C)+12))
	P = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, O+203530, 4)
	a = m.M
	if P != 0 {
		c = B
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Q&128 != 0 {
		goto d
	}
	i = 1
	R = m.G1
	S = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, R+75301, i)
	a = m.M
	if S != 0 {
		c = i
		goto a
	}
	T = m.G0
	d = T - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D&33554432 != 0 {
		goto e
	}
	if D&67108864 != 0 {
		goto f
	}
	U = Fn524(m, j, l1)
	a = m.M
	r = U
b:
	m.G0 = d + 16
	if r != 0 {
		c = i
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	K = ah
	L = af
g:
	aC = m.G1
	aD = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, L, aC+209296, 1)
	a = m.M
	c = aD
a:
	m.G0 = b + 48
	return c
d:
	ai = m.G1
	aj = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, ai+75302, 2)
	a = m.M
	if aj != 0 {
		c = B
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = ak + 521948
	aE = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	G = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + G
	h = b + 32
	al = m.G0
	e = al - G
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(b+12)))
	H = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if H&33554432 != 0 {
		goto h
	}
	if H&67108864 != 0 {
		goto i
	}
	am = Fn524(m, t, h)
	a = m.M
	A = am
c:
	m.G0 = e + 16
	if A != 0 {
		c = s
		goto a
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+32))
	az = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, ax+75299, 2)
	a = m.M
	if aB != 0 {
		c = s
		goto a
	}
	K = g
	L = f
	goto g
f:
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	o = 9
	p = aa
j:
	ab = m.G1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+86023+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+o+-2))) = uint8(ac)
	q = o + -1
	F = int32(uint32(p) >> 4)
	if F != 0 {
		o = q
		p = F
		goto j
	}
	ad = m.G1
	ae = Fn789(m, l1, 1, ad+476457, 2, d+8+q+-1, 9-q)
	a = m.M
	r = ae
	goto b
e:
	V = *(*int32)(unsafe.Add(a, uint32(j)))
	k = 9
	l = V
k:
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+477204+l&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+k+-2))) = uint8(X)
	n = k + -1
	E = int32(uint32(l) >> 4)
	if E != 0 {
		k = n
		l = E
		goto k
	}
	Y = m.G1
	Z = Fn789(m, l1, 1, Y+476457, 2, d+8+n+-1, 9-n)
	a = m.M
	r = Z
	goto b
i:
	as = *(*int32)(unsafe.Add(a, uint32(t)))
	x = 9
	y = as
l:
	at = m.G1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+86023+y&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+x+-2))) = uint8(au)
	z = x + -1
	J = int32(uint32(y) >> 4)
	if J != 0 {
		x = z
		y = J
		goto l
	}
	av = m.G1
	aw = Fn789(m, h, 1, av+476457, 2, e+8+z+-1, 9-z)
	a = m.M
	A = aw
	goto c
h:
	an = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 9
	v = an
m:
	ao = m.G1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+477204+v&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+u+-2))) = uint8(ap)
	w = u + -1
	I = int32(uint32(v) >> 4)
	if I != 0 {
		u = w
		v = I
		goto m
	}
	aq = m.G1
	ar = Fn789(m, h, 1, aq+476457, 2, e+8+w+-1, 9-w)
	a = m.M
	A = ar
	goto c
}
func Fn2997(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, b, i, q, h, c, j, r, k, l, n, o, p, e, f, g int32
	var s int32
	var t, u, v, w, x, y int64
	if l2 == 0 {
		goto d
	}
	d = l2 << 2
	b = m.Env.Malloc(m, d)
	a = m.M
	if b == 0 {
		goto e
	}
	if d == 0 {
		goto f
	}
	base.MemoryCopy(m, b, l1, d)
f:
	i = l2 << 2
	q = *(*int32)(unsafe.Add(a, uint32(b+i+-4)))
	if q == 0 {
		goto g
	}
	e = l2
	f = b
	g = l2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	s = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(s)
	return
h:
	o = c << 2
	p = Fn2822(m, b, d, 4, o)
	a = m.M
	if p != 0 {
		e = c
		f = p
		g = c
		goto a
	}
	Fn194(m, 4, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.Env.Free(m, b)
	a = m.M
	n = m.G1
	x = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	y = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = y
	return
i:
	if c != 0 {
		goto h
	}
	goto b
e:
	Fn194(m, 4, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = m.G1
	v = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(l)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	m.Env.Free(m, b)
	a = m.M
	return
j:
	if 4 <= uint32(l2) {
		goto b
	}
	goto c
k:
	if uint32(c) < uint32(int32(uint32(l2)>>2)) {
		goto i
	}
	if c == 0 {
		goto c
	}
	e = l2
	f = b
	g = c
	goto a
d:
	k = m.G1
	t = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[40])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = t
	u = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[41])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	return
g:
	h = i
	c = l2
l:
	if h == 0 {
		goto j
	}
	j = h + -4
	r = *(*int32)(unsafe.Add(a, uint32(j+b)))
	if r == 0 {
		h = j
		c = c + -1
		goto l
	}
	if uint32(c) <= uint32(l2) {
		goto k
	}
	e = l2
	f = b
	g = l2
	goto a
}
func Fn3027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, i, d, f, e, n, o, g, p, q, r, s, t int32
	var u, v, h, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == -1 {
		goto c
	}
	l = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+474120, 4)
	a = m.M
	if n != 0 {
		c = i
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto d
	}
	g = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, g)
	a = m.M
	if q != 0 {
		c = g
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	t = Fn786(m, r, s, d, f)
	a = m.M
	if t == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
c:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)+12))
	I = m.T0[H].(func(*base.Module, int32, int32, int32) int32)(m, F, E+474116, 4)
	a = m.M
	c = I
	goto a
b:
	C = m.G1
	D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+209296, 1)
	a = m.M
	c = D
	goto a
d:
	u = m.G1
	v = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u+75302, 2)
	a = m.M
	if v != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	w = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = Fn786(m, x, y, b, w+521948)
	a = m.M
	if z != 0 {
		c = h
		goto a
	}
	A = m.G1
	B = Fn840(m, b, A+75299, 2)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn3044(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, h, i, d, j, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, k, l, G, H, c int32
	var I int64
	n = m.G0
	b = n - 32
	m.G0 = b
	o = m.G1
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+206335, 8)
	a = m.M
	if p != 0 {
		c = i
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto b
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn3045(m, h, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k = w
	l = u
c:
	G = m.G1
	H = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = i
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	I = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = I
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn3045(m, h, b+16)
	a = m.M
	if A != 0 {
		c = g
		goto a
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D = *(*int32)(unsafe.Add(a, uint32(b)+20))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+75299, 2)
	a = m.M
	if F != 0 {
		c = g
		goto a
	}
	k = e
	l = d
	goto c
}
func Fn3045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, N, B, f, C, g, O, P, i, Q, R, S, c, D, T int32
	var j, U, V, k, W, X, l, Y, Z, n, aa, ab, o, ac, ad, ae int32
	var af, ag, p, ah, h, ai, d, E, aj, q, ak, al, r, am, an, s int32
	var ao, ap, t, aq, ar, u, as, at, au, av, aw, F, G, ax, ay, e int32
	var v, w, H, x, I, az, y, z, J, A, K int64
	L = m.G0
	b = L - 32
	m.G0 = b
	N = m.G1
	B = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(C)+12))
	O = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, N+206335, 8)
	a = m.M
	if O != 0 {
		e = B
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto d
	}
	i = 1
	Q = m.G1
	R = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, Q+75301, i)
	a = m.M
	if R != 0 {
		e = i
		goto a
	}
	S = m.G0
	c = S - 32
	m.G0 = c
	v = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	D = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if D&33554432 != 0 {
		goto e
	}
	if D&67108864 != 0 {
		goto f
	}
	T = Fn922(m, c+8, l1)
	a = m.M
	o = T
b:
	m.G0 = c + 32
	if o != 0 {
		e = i
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	F = ae
	G = ac
g:
	ax = m.G1
	ay = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, G, ax+209296, 1)
	a = m.M
	e = ay
a:
	m.G0 = b + 32
	return e
d:
	af = m.G1
	ag = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, af+75302, 2)
	a = m.M
	if ag != 0 {
		e = B
		goto a
	}
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ah = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ah + 521948
	az = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	h = b + 16
	ai = m.G0
	d = ai - 32
	m.G0 = d
	y = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = y
	E = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if E&33554432 != 0 {
		goto h
	}
	if E&67108864 != 0 {
		goto i
	}
	aj = Fn922(m, d+8, h)
	a = m.M
	u = aj
c:
	m.G0 = d + 32
	if u != 0 {
		e = p
		goto a
	}
	as = m.G1
	at = *(*int32)(unsafe.Add(a, uint32(b)+16))
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	av = *(*int32)(unsafe.Add(a, uint32(au)+12))
	aw = m.T0[av].(func(*base.Module, int32, int32, int32) int32)(m, at, as+75299, 2)
	a = m.M
	if aw != 0 {
		e = p
		goto a
	}
	F = g
	G = f
	goto g
f:
	l = 17
	x = v
j:
	Y = m.G1
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+86023+base.I32_wrap_i64(x)&15))))
	*(*uint8)(unsafe.Add(a, uint32(c+16+l+-2))) = uint8(Z)
	n = l + -1
	I = int64(uint64(x) >> 4)
	if I != 0 {
		l = n
		x = I
		goto j
	}
	aa = m.G1
	ab = Fn789(m, l1, 1, aa+476457, 2, c+16+n+-1, 17-n)
	a = m.M
	o = ab
	goto b
e:
	j = 17
	w = v
k:
	U = m.G1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+477204+base.I32_wrap_i64(w)&15))))
	*(*uint8)(unsafe.Add(a, uint32(c+16+j+-2))) = uint8(V)
	k = j + -1
	H = int64(uint64(w) >> 4)
	if H != 0 {
		j = k
		w = H
		goto k
	}
	W = m.G1
	X = Fn789(m, l1, 1, W+476457, 2, c+16+k+-1, 17-k)
	a = m.M
	o = X
	goto b
i:
	s = 17
	A = y
l:
	ao = m.G1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+86023+base.I32_wrap_i64(A)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+16+s+-2))) = uint8(ap)
	t = s + -1
	K = int64(uint64(A) >> 4)
	if K != 0 {
		s = t
		A = K
		goto l
	}
	aq = m.G1
	ar = Fn789(m, h, 1, aq+476457, 2, d+16+t+-1, 17-t)
	a = m.M
	u = ar
	goto c
h:
	q = 17
	z = y
m:
	ak = m.G1
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak+477204+base.I32_wrap_i64(z)&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+16+q+-2))) = uint8(al)
	r = q + -1
	J = int64(uint64(z) >> 4)
	if J != 0 {
		q = r
		z = J
		goto m
	}
	am = m.G1
	an = Fn789(m, h, 1, am+476457, 2, d+16+r+-1, 17-r)
	a = m.M
	u = an
	goto c
}
func Fn3049(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, c, f, r, s, d, g, h, e, i, j, k int32
	var t, l, u, v int32
	n = m.G0
	b = n - 48
	m.G0 = b
	o = m.G7
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	r = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 32
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(r+352)<<32 | base.I64_extend_i32_u(b+24)
	s = m.G1
	Fn214(m, b+12, s+3861, b+40)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
	} else {
		h = g + -1
		*(*int32)(unsafe.Add(a, uint32(d))) = h
		if h != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, d)
			a = m.M
		}
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
	} else {
		j = i + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = j
		if j != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, e)
			a = m.M
		}
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	l = m.Env.PyUnicode_FromStringAndSize(m, k, t)
	a = m.M
	if l == 0 {
		v = m.G1
		Fn167(m, v+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if u == 0 {
		} else {
			m.Env.Free(m, k)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		m.G0 = b + 48
		return
	}
}
func Fn3109(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, h, d, i, e, q, r, f, s, t, j, k, u, v int32
	var w, x, y, g, l, n, z, A, B, C, D, E, F, c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	p = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+209509, 15)
	a = m.M
	if q != 0 {
		c = h
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	f = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, f)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	j = m.G1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = *(*int32)(unsafe.Add(a, uint32(j+603392+k<<2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+491760+k))))
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u, v)
	a = m.M
	if w == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 16
	return c
b:
	E = m.G1
	F = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, E+209296, 1)
	a = m.M
	c = F
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	l = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	z = *(*int32)(unsafe.Add(a, uint32(l+603368+n<<2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+491752+n))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	B = Fn840(m, b, z, A)
	a = m.M
	if B != 0 {
		c = g
		goto a
	}
	C = m.G1
	D = Fn840(m, b, C+75299, 2)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3112(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, d, h, e, s, z, i, j, A, t, b, l, u, v, f, g int32
	var n, w, x, o, p, q, r, y, B, c, C int32
	k = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e == k {
		b = k
		goto a
	}
	s = e << 2
	z = *(*int32)(unsafe.Add(a, uint32(d+s+-4)))
	if z == 0 {
		goto d
	}
	b = e
a:
	if uint32(b) < uint32(int32(uint32(h)>>2)) {
		goto e
	}
	f = h
	g = d
b:
	n = 1
	if l1&255 == n {
		goto f
	}
	if b != 0 {
		goto g
	}
	w = 1
h:
	o = f
	p = g
	q = b
	r = w
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(r)
	return
d:
	i = s
	j = e & 1073741823
i:
	if i == 0 {
		b = k
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+-4+i)))
	if A == 0 {
		i = i + -4
		j = j + -1
		goto i
	}
	if uint32(j) < uint32(e) {
		goto j
	}
	t = e
k:
	b = t
	goto a
j:
	t = j
	goto k
l:
	Fn194(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	y = m.G1
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y + 208000
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = y + 530776
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(h) < uint32(b) {
		goto m
	}
	l = 0
	if h == l {
		f = l
		g = d
		goto b
	}
	if b == 0 {
		m.Env.Free(m, d)
		a = m.M
		f = l
		g = 4
		goto b
	}
	u = b << 2
	v = m.Env.Realloc(m, d, u)
	a = m.M
	if v == 0 {
		goto l
	}
	f = b
	g = v
	goto b
f:
	if uint32(f) < 4 {
		o = f
		p = g
		q = 0
		r = n
		goto c
	}
	m.Env.Free(m, g)
	a = m.M
	x = 0
	o = x
	p = 4
	q = x
	r = n
	goto c
g:
	w = l1
	goto h
}
func Fn3142(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, N, d, A, g, B, h, O, P, j, Q, R, S, e, C int32
	var T, U, k, l, V, W, n, D, X, Y, Z, o, p, aa, ab, q int32
	var E, ac, ad, r, ae, af, ag, ah, ai, s, aj, F, i, ak, f, G int32
	var al, am, t, u, an, ao, v, H, ap, aq, ar, w, x, as, at, y int32
	var I, au, av, z, aw, ax, ay, az, aA, J, K, aB, aC, c int32
	var aD int64
	L = m.G0
	b = L - 32
	m.G0 = b
	N = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(B)+12))
	O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, N+209498, 11)
	a = m.M
	if O != 0 {
		c = A
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto d
	}
	j = 1
	Q = m.G1
	R = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, Q+75301, j)
	a = m.M
	if R != 0 {
		c = j
		goto a
	}
	S = m.G0
	e = S - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C&33554432 != 0 {
		goto e
	}
	if C&67108864 != 0 {
		goto f
	}
	T = Fn524(m, d, l1)
	a = m.M
	r = T
b:
	m.G0 = e + 16
	if r != 0 {
		c = j
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	J = ag
	K = ae
g:
	aB = m.G1
	aC = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, K, aB+209296, 1)
	a = m.M
	c = aC
a:
	m.G0 = b + 32
	return c
d:
	ah = m.G1
	ai = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, ah+75302, 2)
	a = m.M
	if ai != 0 {
		c = A
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 521948
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	F = 16
	i = b + F
	ak = m.G0
	f = ak - F
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G&33554432 != 0 {
		goto h
	}
	if G&67108864 != 0 {
		goto i
	}
	al = Fn524(m, d, i)
	a = m.M
	z = al
c:
	m.G0 = f + 16
	if z != 0 {
		c = s
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+75299, 2)
	a = m.M
	if aA != 0 {
		c = s
		goto a
	}
	J = h
	K = g
	goto g
f:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = 9
	p = Z
j:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+86023+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+o+-2))) = uint8(ab)
	q = o + -1
	E = int32(uint32(p) >> 4)
	if E != 0 {
		o = q
		p = E
		goto j
	}
	ac = m.G1
	ad = Fn789(m, l1, 1, ac+476457, 2, e+8+q+-1, 9-q)
	a = m.M
	r = ad
	goto b
e:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	k = 9
	l = U
k:
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+477204+l&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+k+-2))) = uint8(W)
	n = k + -1
	D = int32(uint32(l) >> 4)
	if D != 0 {
		k = n
		l = D
		goto k
	}
	X = m.G1
	Y = Fn789(m, l1, 1, X+476457, 2, e+8+n+-1, 9-n)
	a = m.M
	r = Y
	goto b
i:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	w = 9
	x = ar
l:
	as = m.G1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+86023+x&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+w+-2))) = uint8(at)
	y = w + -1
	I = int32(uint32(x) >> 4)
	if I != 0 {
		w = y
		x = I
		goto l
	}
	au = m.G1
	av = Fn789(m, i, 1, au+476457, 2, f+8+y+-1, 9-y)
	a = m.M
	z = av
	goto c
h:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 9
	u = am
m:
	an = m.G1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+477204+u&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+t+-2))) = uint8(ao)
	v = t + -1
	H = int32(uint32(u) >> 4)
	if H != 0 {
		t = v
		u = H
		goto m
	}
	ap = m.G1
	aq = Fn789(m, i, 1, ap+476457, 2, f+8+v+-1, 9-v)
	a = m.M
	z = aq
	goto c
}
func Fn3157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, c, e, k, b, l, n, u, f, o, v, p, q, w, x, y int32
	var d, g, r, h, i, j int32
	var s int64
	t = m.G0
	c = t - 16
	m.G0 = c
	e = 1
	k = 4
	s = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(s)>>32)) == 0 {
		goto e
	}
	h = 0
	i = e
	j = k
c:
	*(*int32)(unsafe.Add(a, uint32(l0+j))) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = c + 16
	return
e:
	b = base.I32_wrap_i64(s)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		h = 0
		i = e
		j = k
		goto c
	}
	if l1 == 0 {
		goto f
	}
	if 8 < uint32(l4) {
		goto g
	}
	if uint32(l4) <= uint32(b) {
		goto h
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	l = 4
	if uint32(l) < uint32(l4) {
		goto i
	}
	n = l
j:
	u = m.Env.Posix_memalign(m, c+12, n, b)
	a = m.M
	if u != 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		goto a
	}
	o = l5 * l1
	if o == 0 {
		goto k
	}
	base.MemoryCopy(m, f, l2, o)
k:
	m.Env.Free(m, l2)
	a = m.M
	g = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	r = 0
l:
	h = b
	i = r
	j = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	r = e
	goto l
b:
	if d != 0 {
		g = d
		goto d
	}
	goto a
f:
	if b != 0 {
		goto m
	}
	g = l4
	goto d
h:
	v = m.Env.Realloc(m, l2, b)
	a = m.M
	d = v
	goto b
i:
	n = l4
	goto j
m:
	if 8 < uint32(l4) {
		goto n
	}
	if uint32(l4) <= uint32(b) {
		goto o
	}
n:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	p = 4
	if uint32(p) < uint32(l4) {
		goto p
	}
	q = p
q:
	w = m.Env.Posix_memalign(m, c+8, q, b)
	a = m.M
	if w != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = x
	goto b
o:
	y = m.Env.Malloc(m, b)
	a = m.M
	d = y
	goto b
p:
	q = l4
	goto q
}
func Fn3181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, b, L, z, f, A, g, N, O, i, P, Q, R, d, B, S int32
	var T, j, k, U, V, l, C, W, X, Y, n, o, Z, aa, p, D int32
	var ab, ac, q, ad, ae, af, ag, ah, r, ai, E, h, aj, e, F, ak int32
	var al, s, t, am, an, u, G, ao, ap, aq, v, w, ar, as, x, H int32
	var at, au, y, av, aw, ax, ay, az, I, J, aA, aB, c int32
	var aC int64
	K = m.G0
	b = K - 32
	m.G0 = b
	L = m.G1
	z = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = *(*int32)(unsafe.Add(a, uint32(A)+12))
	N = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, L+209498, 11)
	a = m.M
	if N != 0 {
		c = z
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if O&128 != 0 {
		goto d
	}
	i = 1
	P = m.G1
	Q = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, P+75301, i)
	a = m.M
	if Q != 0 {
		c = i
		goto a
	}
	R = m.G0
	d = R - 16
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if B&33554432 != 0 {
		goto e
	}
	if B&67108864 != 0 {
		goto f
	}
	S = Fn524(m, l0, l1)
	a = m.M
	q = S
b:
	m.G0 = d + 16
	if q != 0 {
		c = i
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	I = af
	J = ad
g:
	aA = m.G1
	aB = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, J, aA+209296, 1)
	a = m.M
	c = aB
a:
	m.G0 = b + 32
	return c
d:
	ag = m.G1
	ah = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, f, ag+75302, 2)
	a = m.M
	if ah != 0 {
		c = z
		goto a
	}
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	ai = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ai + 521948
	aC = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	E = 16
	h = b + E
	aj = m.G0
	e = aj - E
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if F&33554432 != 0 {
		goto h
	}
	if F&67108864 != 0 {
		goto i
	}
	ak = Fn524(m, l0, h)
	a = m.M
	y = ak
c:
	m.G0 = e + 16
	if y != 0 {
		c = r
		goto a
	}
	av = m.G1
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	az = m.T0[ay].(func(*base.Module, int32, int32, int32) int32)(m, aw, av+75299, 2)
	a = m.M
	if az != 0 {
		c = r
		goto a
	}
	I = g
	J = f
	goto g
f:
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = 9
	o = Y
j:
	Z = m.G1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+86023+o&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+n+-2))) = uint8(aa)
	p = n + -1
	D = int32(uint32(o) >> 4)
	if D != 0 {
		n = p
		o = D
		goto j
	}
	ab = m.G1
	ac = Fn789(m, l1, 1, ab+476457, 2, d+8+p+-1, 9-p)
	a = m.M
	q = ac
	goto b
e:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = 9
	k = T
k:
	U = m.G1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+477204+k&15))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+j+-2))) = uint8(V)
	l = j + -1
	C = int32(uint32(k) >> 4)
	if C != 0 {
		j = l
		k = C
		goto k
	}
	W = m.G1
	X = Fn789(m, l1, 1, W+476457, 2, d+8+l+-1, 9-l)
	a = m.M
	q = X
	goto b
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = 9
	w = aq
l:
	ar = m.G1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar+86023+w&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+v+-2))) = uint8(as)
	x = v + -1
	H = int32(uint32(w) >> 4)
	if H != 0 {
		v = x
		w = H
		goto l
	}
	at = m.G1
	au = Fn789(m, h, 1, at+476457, 2, e+8+x+-1, 9-x)
	a = m.M
	y = au
	goto c
h:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = 9
	t = al
m:
	am = m.G1
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+477204+t&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+s+-2))) = uint8(an)
	u = s + -1
	G = int32(uint32(t) >> 4)
	if G != 0 {
		s = u
		t = G
		goto m
	}
	ao = m.G1
	ap = Fn789(m, h, 1, ao+476457, 2, e+8+u+-1, 9-u)
	a = m.M
	y = ap
	goto c
}
func Fn3183(m *base.Module, l0 int32) {
	a := m.M
	var I, r, c, j, s, t, J, f, u, K, v, w, l, n, L, N int32
	var O, P, h, g, x, y, d, Q, R, z, A, k, B, o, S, i int32
	var T, C, D, p, U, q, V, b, W, X, Y, Z, aa, ab, E, ac int32
	var e, ad int32
	var F, G, H int64
	I = m.G0
	r = 16
	c = I - r
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 4294967296
	j = c + 4
	s = 9
	t = 1
	J = m.G0
	f = J - r
	m.G0 = f
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	K = *(*int32)(unsafe.Add(a, uint32(j)+4))
	v = 8
	w = u << 1
	if uint32(s) < uint32(w) {
		goto a
	}
	l = s
b:
	if uint32(l) < uint32(v) {
		goto c
	}
	n = l
d:
	Fn3157(m, f+4, u, K, n, t, t)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if L != 1 {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, N, O)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(c)+8))
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	x = h + g
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	y = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(y)
	d = g + 9
	Q = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if R&2 == y {
		goto g
	}
	z = g & 3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = z
	if z != 0 {
		goto h
	}
	if uint32(g) <= 3 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(h)+9)) = int32(uint32(g+-4) >> 2)
g:
	if 2147483628 <= uint32(g) {
		goto j
	}
	A = g&2147483644 + 20
	k = m.Env.Malloc(m, A)
	a = m.M
	if k == 0 {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = 4294967297
	if d == 0 {
		goto l
	}
	base.MemoryCopy(m, k+8, h, d)
l:
	if Q == 0 {
		goto m
	}
	m.Env.Free(m, h)
	a = m.M
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	m.G0 = c + 16
	return
a:
	l = w
	goto b
c:
	n = v
	goto d
e:
	P = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = P
	m.G0 = f + 16
	goto f
k:
	Fn2748(m, A, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	E = m.G1
	ac = m.G0
	e = ac - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 35
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = E + 202154
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = E + 521492
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	D = 9
	p = 13
	U = m.G1
	q = U + 531416
	V = m.G0
	b = V - 32
	m.G0 = b
	if uint32(d) < uint32(D) {
		goto n
	}
	if uint32(d) < uint32(p) {
		goto o
	}
	W = m.G2
	F = base.I64_extend_i32_u(W+32) << 32
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F | base.I64_extend_i32_u(b+8)
	ab = m.G1
	Fn217(m, ab+1881, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	B = 0
	o = m.G1
	S = m.G0
	i = S - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = o + 212140
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = c + 4
	T = m.G1
	C = T + 521820
	Fn784(m, B, i+8, C, i+12, C, B, o, o+531432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	Z = m.G2
	H = base.I64_extend_i32_u(Z+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = H | base.I64_extend_i32_u(b+8)
	aa = m.G1
	Fn217(m, aa+1881, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	X = m.G2
	G = base.I64_extend_i32_u(X+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = G | base.I64_extend_i32_u(b+8)
	Y = m.G1
	Fn217(m, Y+1824, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3184(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, h, d, i, e, n, o, f, p, q, r, s, t, u int32
	var g, j, v, w, x, y, z, c int32
	var A int64
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+210209, 10)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	f = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = m.G1
	s = Fn439(m, l1, r+462296, 2)
	a = m.M
	if s == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+209296, 1)
	a = m.M
	c = z
	goto a
c:
	t = m.G1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+75302, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 521948
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn439(m, b+16, j+462296, 2)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = m.G1
	x = Fn840(m, b, w+75299, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3196(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, e, i, q, b, r, g, f, s, k, j, t, l, u, n int32
	var o, v, c, w, x, h, y int32
	p = m.G0
	d = p - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(q)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	if b == 0 {
		goto a
	}
	if uint32(b) < uint32(e) {
		goto c
	}
	if b == e {
		goto a
	}
d:
	y = m.G1
	Fn2785(m, i, e, b, e, y+535356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if b == e {
		goto e
	}
	g = i + b
	f = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	if f <= -1 {
		goto f
	}
	h = f & 255
b:
	m.G0 = d + 16
	return h
c:
	r = int32(*(*int8)(unsafe.Add(a, uint32(i+b))))
	if r < -64 {
		goto d
	}
	goto a
g:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	h = l<<6 | x&63 | j<<18&1835008
	goto b
e:
	u = m.G2
	n = 32
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(u+n)<<32 | base.I64_extend_i32_u(d+4)
	o = m.G1
	v = m.G0
	c = v - n
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 1099
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o + 535372
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	k = s & 63
	j = f & 31
	if !(4294967263 < uint32(f)) {
		h = j<<6 | k
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	l = k<<6 | t&63
	if 4294967280 <= uint32(f) {
		goto g
	}
	h = l | j<<12
	goto b
}
func Fn3218(m *base.Module, l0 int32) {
	a := m.M
	var W, j, g, k, c, l, w, h, x, n, i, y, o, z, X, Y int32
	var Z, aa, d, p, A, ab, B, q, C, ac, ad, ae, af, ag, r, D int32
	var E, F, G, f, H, s, I, t, J, ah, ai, aj, ak, e, u, K int32
	var al, L, v, N, am, an, ao, ap, aq, O, P, Q, R, S, T, ar int32
	var as, at, U, b, au, av int32
	var V int64
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if W != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if j == 0 {
		goto d
	}
	g = 0
	k = 1
	c = j
e:
	if uint32(c) <= uint32(g) {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = l + k
	h = int32(*(*uint8)(unsafe.Add(a, uint32(w+-1))))
	x = 97
	if uint32(x) < uint32(h) {
		goto g
	}
	n = x
h:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	y = 122
	if uint32(i) < uint32(y) {
		goto i
	}
	o = y
j:
	if uint32(n) <= uint32(o) {
		goto k
	}
	G = l
	f = c
l:
	H = 65
	if uint32(H) < uint32(h) {
		goto m
	}
	s = H
n:
	I = 90
	if uint32(i) < uint32(I) {
		goto o
	}
	t = I
p:
	if uint32(s) <= uint32(t) {
		goto q
	}
	S = f
r:
	T = g + 1
	if j != T {
		g = T
		k = k + 2
		c = S
		goto e
	}
d:
	Fn3212(m, l0)
	a = m.M
	ar = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(ar)
c:
	return
f:
	as = m.G1
	at = m.G0
	U = 32
	b = at - U
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	au = m.G2
	V = base.I64_extend_i32_u(au+U) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = V | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = V | base.I64_extend_i32_u(b+12)
	av = m.G1
	Fn217(m, av+1375, b+16, as+534716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	z = -32
	X = o + z
	Y = n + z
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c != Z {
		r = l
		goto a
	}
	aa = m.G0
	d = aa - 16
	m.G0 = d
	p = 4
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = A << 1
	if uint32(p) < uint32(B) {
		goto s
	}
	q = p
t:
	C = 1
	Fn3691(m, d+p, A, ab, q, C, 2)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ac != C {
		goto u
	}
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ad, ae)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = h
	goto h
i:
	o = i
	goto j
a:
	D = 1
	E = c + D
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	F = r + c<<(uint(D)%32)
	*(*uint8)(unsafe.Add(a, uint32(F)+1)) = uint8(X)
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(Y)
	G = r
	f = E
	goto l
v:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	r = ag
	goto a
s:
	q = B
	goto t
u:
	af = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	m.G0 = d + 16
	goto v
q:
	J = 32
	ah = t + J
	ai = s + J
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f != aj {
		O = G
		goto b
	}
	ak = m.G0
	e = ak - 16
	m.G0 = e
	u = 4
	K = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	L = K << 1
	if uint32(u) < uint32(L) {
		goto w
	}
	v = u
x:
	N = 1
	Fn3691(m, e+u, K, al, v, N, 2)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am != N {
		goto y
	}
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, an, ao)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	s = h
	goto n
o:
	t = i
	goto p
b:
	P = 1
	Q = f + P
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q
	R = O + f<<(uint(P)%32)
	*(*uint8)(unsafe.Add(a, uint32(R)+1)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(R))) = uint8(ai)
	S = Q
	goto r
z:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	O = aq
	goto b
w:
	v = L
	goto x
y:
	ap = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ap
	m.G0 = e + 16
	goto z
}
func Fn3228(m *base.Module, l0 int32) {
	a := m.M
	var q, g, h, i, c, r, j, s, t, u, v, w, e, x, k, y int32
	var f, z, l, n, o, d, A, p, B, b int32
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch q {
	default:
	case 1:
		goto d
	case 2:
		goto e
	case 4:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	case 7:
		goto i
	}
b:
	return
a:
	m.Env.Free(m, b)
	a = m.M
	goto b
h:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto j
	}
	o = n
	d = l
k:
	Fn3227(m, d)
	a = m.M
	Fn3228(m, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d+24)))
	m.Env.Free(m, A)
	a = m.M
	p = o + -1
	if p != 0 {
		o = p
		d = d + 28
		goto k
	}
j:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if B == 0 {
		goto b
	}
	b = l
	goto a
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if k == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if y == 0 {
		goto c
	}
	m.Env.Free(m, k)
	a = m.M
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn3227(m, f)
	a = m.M
	Fn3228(m, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)+24))
	m.Env.Free(m, z)
	a = m.M
	b = f
	goto a
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Fn3227(m, e)
	a = m.M
	Fn3228(m, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)+24))
	m.Env.Free(m, x)
	a = m.M
	b = e
	goto a
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = w
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = u
	goto a
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if h == 0 {
		goto l
	}
	i = h
	c = g
m:
	Fn3227(m, c)
	a = m.M
	Fn3228(m, c)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c+24)))
	m.Env.Free(m, r)
	a = m.M
	j = i + -1
	if j != 0 {
		i = j
		c = c + 28
		goto m
	}
l:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if s == 0 {
		goto b
	}
	b = g
	goto a
}
func Fn3230(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var P, n, Q, b, D, E, R, d, i, F, t, e, o, p, q, G int32
	var S, T, u, U, V, v, H, I, W, r, w, J, X, x, Y, y int32
	var Z, z, j, s, aa, K, k, ab, f, l, ac, ad, g, L, A, N int32
	var h, c, B, C, O int64
	P = m.G0
	n = P - 16
	m.G0 = n
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(Q) <= uint32(b) {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b != 0 {
		goto j
	}
	m.Env.Free(m, D)
	a = m.M
k:
	g = m.Env.Malloc(m, int32(52))
	a = m.M
	if g == 0 {
		goto l
	}
	C = 0
	*(*int64)(unsafe.Add(a, uint32(g)+20)) = C
	L = 1
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = L
	O = 1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	*(*int64)(unsafe.Add(a, uint32(g))) = O
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = C
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = C
	A = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = A
	*(*uint8)(unsafe.Add(a, uint32(g)+50)) = uint8(A)
	*(*uint16)(unsafe.Add(a, uint32(g)+48)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	N = g
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = N
	m.G0 = n + 16
	return
l:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = n + 4
	if b == 0 {
		goto g
	}
	F = b + -7
	if uint32(b) < uint32(F) {
		goto n
	}
	t = F
o:
	e = 0
p:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+e))))
	p = base.I32_extend8_s(o)
	if p < 0 {
		goto q
	}
	if ((d+3)&-4-d-e)&3 != 0 {
		goto r
	}
	if uint32(t) <= uint32(e) {
		j = e
		goto h
	}
	q = e
s:
	G = d + q
	S = *(*int32)(unsafe.Add(a, uint32(G+4)))
	T = *(*int32)(unsafe.Add(a, uint32(G)))
	if (S|T)&-2139062144 != 0 {
		j = q
		goto h
	}
	u = q + 8
	if uint32(u) < uint32(t) {
		q = u
		goto s
	}
	j = u
h:
	if uint32(b) <= uint32(j) {
		k = j
		goto b
	}
	s = j
t:
	aa = int32(*(*int8)(unsafe.Add(a, uint32(d+s))))
	if aa < 0 {
		k = s
		goto b
	}
	K = s + 1
	if b != K {
		s = K
		goto t
	}
g:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
u:
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	f = m.Env.Malloc(m, int32(52))
	a = m.M
	if f == 0 {
		goto v
	}
	B = 0
	*(*int64)(unsafe.Add(a, uint32(f)+20)) = B
	l = 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = B
	*(*int64)(unsafe.Add(a, uint32(f)+36)) = B
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	ac = 257
	*(*uint16)(unsafe.Add(a, uint32(f)+49)) = uint16(ac)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	ad = ab ^ l
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(ad)
	N = f
	goto m
i:
	if b == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = R
	goto f
j:
	E = m.Env.Realloc(m, D, b)
	a = m.M
	if E != 0 {
		d = E
		goto f
	}
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	t = 0
	goto o
b:
	if uint32(k) < uint32(b) {
		e = k
		goto p
	}
	goto g
r:
	k = e + 1
	goto b
q:
	h = 1103806595072
	U = m.G1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+76402+o))))
	switch V + -2 {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
		c = h
	}
a:
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = c | base.I64_extend_i32_u(e)
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto u
d:
	k = z + 1
	goto b
c:
	y = e + 2
	if uint32(b) <= uint32(y) {
		c = 0
		goto a
	}
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d+y))))
	if Z <= -65 {
		z = y
		goto d
	}
	c = 2203318222848
	goto a
z:
	w = int32(*(*int8)(unsafe.Add(a, uint32(d+I))))
	switch o + -240 {
	case 0:
		goto A
	default:
	case 4:
		goto B
	}
	if 2 < uint32((p+15)&255) {
		c = h
		goto a
	}
	if w < -64 {
		goto e
	}
	c = h
	goto a
C:
	r = int32(*(*int8)(unsafe.Add(a, uint32(d+H))))
	switch o + -224 {
	case 0:
		goto D
	default:
	case 13:
		goto E
	}
	if uint32((p+31)&255) < 12 {
		goto F
	}
	if p&-2 != -18 {
		c = h
		goto a
	}
	if r < -64 {
		goto c
	}
	c = h
	goto a
G:
	W = int32(*(*int8)(unsafe.Add(a, uint32(d+v))))
	if -65 < W {
		c = h
		goto a
	}
	z = v
	goto d
y:
	I = e + 1
	if uint32(I) < uint32(b) {
		goto z
	}
	c = 0
	goto a
x:
	H = e + 1
	if uint32(H) < uint32(b) {
		goto C
	}
	c = 0
	goto a
w:
	v = e + 1
	if uint32(v) < uint32(b) {
		goto G
	}
	c = 0
	goto a
E:
	if -97 < r {
		c = h
		goto a
	}
	goto c
D:
	if r&-32 == -96 {
		goto c
	}
	c = h
	goto a
F:
	if r < -64 {
		goto c
	}
	c = h
	goto a
e:
	J = e + 2
	if uint32(J) < uint32(b) {
		goto H
	}
	c = 0
	goto a
B:
	if -113 < w {
		c = h
		goto a
	}
	goto e
A:
	if uint32((w+112)&255) < 48 {
		goto e
	}
	c = h
	goto a
H:
	X = int32(*(*int8)(unsafe.Add(a, uint32(d+J))))
	if !(X <= -65) {
		c = 2203318222848
		goto a
	}
	x = e + 3
	if uint32(b) <= uint32(x) {
		c = 0
		goto a
	}
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d+x))))
	if Y < -64 {
		z = x
		goto d
	}
	c = 3302829850624
	goto a
v:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3236(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, s, e, c, g, h, i, j, k, l, F, d, n, t, u, o int32
	var p, G, v, H, I, J, f, b, w, K, q, x, y, r, L, z int32
	var A, B, N, O, C, D int32
	var P, Q int64
	E = m.G0
	s = 16
	e = E - s
	m.G0 = e
	g = l0
	i = l0 + s
	k = 0
	c = g
	h = i
	j = k
a:
	l = *(*int32)(unsafe.Add(a, uint32(c)+20))
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+24))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(d) < uint32(n) {
		goto b
	}
	t = n
c:
	u = m.Env.Memcmp(m, l, F, t)
	a = m.M
	if u != 0 {
		goto d
	}
	o = d - n
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if o != 0 {
		goto f
	}
	v = base.B2i32(uint32(p) < uint32(G))
g:
	if v != 1 {
		goto h
	}
	H = int32(*(*uint16)(unsafe.Add(a, uint32(c)+29)))
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(H)
	I = int32(*(*uint8)(unsafe.Add(a, uint32(c)+31)))
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(I)
	J = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f = j
i:
	b = l0 + f
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b+24))) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = Q
	if f == 0 {
		goto j
	}
	w = f + -16
	K = *(*int32)(unsafe.Add(a, uint32(b+-12)))
	q = *(*int32)(unsafe.Add(a, uint32(b+-8)))
	if uint32(d) < uint32(q) {
		goto k
	}
	x = q
l:
	y = m.Env.Memcmp(m, l, K, x)
	a = m.M
	if y != 0 {
		goto m
	}
	r = d - q
n:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if r != 0 {
		goto o
	}
	z = base.B2i32(uint32(p) < uint32(L))
p:
	if z != 0 {
		f = w
		goto i
	}
	A = l0 + w + 16
q:
	*(*int32)(unsafe.Add(a, uint32(A))) = J
	*(*uint8)(unsafe.Add(a, uint32(b+12))) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l
	B = b + 13
	N = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	*(*uint16)(unsafe.Add(a, uint32(B))) = uint16(N)
	O = int32(*(*uint8)(unsafe.Add(a, uint32(e)+14)))
	*(*uint8)(unsafe.Add(a, uint32(B)+2)) = uint8(O)
h:
	C = 16
	D = h + C
	if D != l0+l1<<4 {
		g = h
		i = D
		k = j + C
		c = g
		h = i
		j = k
		goto a
	}
	m.G0 = e + 16
	return
b:
	t = d
	goto c
d:
	o = u
	goto e
f:
	v = base.B2i32(o < 0)
	goto g
j:
	A = l0
	goto q
k:
	x = d
	goto l
m:
	r = y
	goto n
o:
	z = base.B2i32(r < 0)
	goto p
}
func Fn3253(m *base.Module, l0 int32) {
	a := m.M
	var W, g, X, h, C, i, Y, b, l, D, n, E, Z, F, o, p int32
	var aa, ab, ac, ad, ae, j, G, af, q, r, ag, ah, c, s, H, ai int32
	var I, t, aj, ak, al, am, J, K, an, ao, ap, d, u, L, aq, N int32
	var v, ar, as, at, au, O, k, P, av, aw, e, w, Q, ax, R, x int32
	var ay, az, aA, aB, aC, y, S, aD, aE, aF, f, z, T, aG, U, A int32
	var aH, aI, aJ, aK, aL, B, V int32
	var aM, aN int64
	W = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(g) <= uint32(X-h) {
		goto i
	}
	C = 12
	i = l0 + C
	Y = m.G0
	b = Y - 16
	m.G0 = b
	l = g + h
	if uint32(g) <= uint32(l) {
		goto j
	}
	D = 0
	Fn257(m, D, D)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	r = q + g
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	if r != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag != 0 {
		goto b
	}
	ah = m.G0
	c = ah - 16
	m.G0 = c
	s = 4
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	I = H << 1
	if uint32(s) < uint32(I) {
		goto l
	}
	t = s
m:
	Fn3157(m, c+s, H, ai, t, 4, 12)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aj != 1 {
		goto n
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+8))
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, ak, al)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = g * 12
	if G == 0 {
		q = j
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	base.MemoryCopy(m, af+j*12, W, G)
	q = j
	goto a
i:
	if g == 0 {
		q = h
		goto a
	}
	j = h
	goto c
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = ae
	goto c
j:
	n = 4
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	Z = *(*int32)(unsafe.Add(a, uint32(i)+4))
	F = E << 1
	if uint32(l) < uint32(F) {
		goto p
	}
	o = l
q:
	if uint32(o) < uint32(n) {
		goto r
	}
	p = o
s:
	Fn3157(m, b+n, E, Z, p, 4, C)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if aa != 1 {
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, ab, ac)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	o = F
	goto q
r:
	p = n
	goto s
t:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ad
	m.G0 = b + 16
	goto o
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P != 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	if av != 1 {
		y = k
		goto e
	}
	aw = m.G0
	e = aw - 16
	m.G0 = e
	w = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l0)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	R = Q << 1
	if uint32(w) < uint32(R) {
		goto v
	}
	x = w
w:
	Fn3157(m, e+w, Q, ax, x, 4, 12)
	a = m.M
	ay = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ay != 1 {
		goto x
	}
	az = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, az, aA)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	K = r + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = K
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aM = *(*int64)(unsafe.Add(a, uint32(an+K*12)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao != 0 {
		goto f
	}
	ap = m.G0
	d = ap - 16
	m.G0 = d
	u = 4
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	N = L << 1
	if uint32(u) < uint32(N) {
		goto y
	}
	v = u
z:
	Fn3157(m, d+u, L, aq, v, 4, 12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ar != 1 {
		goto A
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+8))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, as, at)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(J))) = 17179869184
	k = J
	goto d
l:
	t = I
	goto m
n:
	am = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = am
	m.G0 = c + 16
	goto b
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(O))) = aM
	k = O
	goto d
y:
	v = N
	goto z
A:
	au = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = au
	m.G0 = d + 16
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = 0
	return
u:
	S = P + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = S
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aN = *(*int64)(unsafe.Add(a, uint32(aD+S*12)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aE != 1 {
		B = k
		goto h
	}
	aF = m.G0
	f = aF - 16
	m.G0 = f
	z = 4
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = T << 1
	if uint32(z) < uint32(U) {
		goto B
	}
	A = z
C:
	Fn3157(m, f+z, T, aG, A, 4, 12)
	a = m.M
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if aH != 1 {
		goto D
	}
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, aI, aJ)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(y)+12)) = 17179869184
	V = y
	goto g
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	y = aC
	goto e
v:
	x = R
	goto w
x:
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aB
	m.G0 = e + 16
	goto E
h:
	*(*int64)(unsafe.Add(a, uint32(B)+12)) = aN
	V = B
	goto g
F:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = aL
	goto h
B:
	A = U
	goto C
D:
	aK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aK
	m.G0 = f + 16
	goto F
}
func Fn3258(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, b, s, K, t, f, u, i, j, k, L, v, N, O, l, w int32
	var x, y, g, P, n, Q, R, z, S, o, A, B, T, p, U, h int32
	var V, e, q, C, W, D, r, E, X, Y, Z, aa, ab, ac, ad, F int32
	var c, ae, af, ag, ah, G, d, ai, aj int32
	var ak, al, am, an, ao, ap, aq, H, I int64
	J = m.G0
	b = J - 64
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	if uint32(s) <= uint32(l2) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	t = *(*int32)(unsafe.Add(a, uint32(K+l2<<2)))
	if t != 0 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	i = int32(uint32(f) >> (uint(u) % 32))
	if 2097152 < uint32(i) {
		goto g
	}
	j = u & 31
	k = int32(1) << (uint(j) % 32)
	L = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(L-f) < uint32(k) {
		goto h
	}
	l = f
	w = j
i:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	y = int32(8) << (uint(j) % 32)
	if y == 0 {
		goto j
	}
	base.MemoryFill(m, x+l<<3, int32(0), y)
j:
	g = int32(int64(l) + int64(k))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = g
	P = *(*int32)(unsafe.Add(a, uint32(l1)+308))
	n = int32(int64(i<<(uint(w)%32)) + int64(P))
	if uint32(g) <= uint32(n) {
		goto k
	}
	*(*int64)(unsafe.Add(a, uint32(x+n<<3))) = -4398046511104
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+316))
	if Q != 1 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+320))
	if uint32(R<<2+g<<3) <= uint32(z) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(b))) = 45
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if A == -2 {
		goto l
	}
	ak = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = al
	am = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = am
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
c:
	m.G0 = b + 64
	return
m:
	ag = m.G1
	ah = m.G0
	G = 32
	d = ah - G
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	ai = m.G2
	I = base.I64_extend_i32_u(ai+G) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = I | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = I | base.I64_extend_i32_u(d+12)
	aj = m.G1
	Fn217(m, aj+1375, d+16, ag+528712)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	goto c
e:
	ac = m.G1
	ad = m.G0
	F = 32
	c = ad - F
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l2
	ae = m.G2
	H = base.I64_extend_i32_u(ae+F) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H | base.I64_extend_i32_u(c+12)
	af = m.G1
	Fn217(m, af+1375, c+16, ac+528696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	goto b
k:
	S = m.G1
	Fn234(m, n, g, S+528648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(b))) = 42
	goto b
h:
	v = 8
	Fn3153(m, l1+12, f, k, v, v)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l1)+304))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	l = O
	w = N & 31
	goto i
l:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+348))
	if uint32(B) <= uint32(l2) {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	*(*int32)(unsafe.Add(a, uint32(T+l2<<2))) = o
	p = *(*int32)(unsafe.Add(a, uint32(l1)+336))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+328))
	if p != U {
		goto d
	}
	h = l1 + 328
	V = m.G0
	e = V - 16
	m.G0 = e
	q = 4
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	W = *(*int32)(unsafe.Add(a, uint32(h)+4))
	D = C << 1
	if uint32(q) < uint32(D) {
		goto n
	}
	r = q
o:
	E = 4
	Fn3157(m, e+q, C, W, r, E, E)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if X != 1 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn257(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l1)+336)) = p + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+332))
	*(*int32)(unsafe.Add(a, uint32(ab+p<<2))) = l2
	goto c
n:
	r = D
	goto o
p:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
	m.G0 = e + 16
	goto d
}
func Fn3308(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, c, h, o, p, i, j, q, k, r, e, s, t, b, l, f int32
	var u, v, w, x, y, z int32
	var g, n, A, B, C, D, E int64
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	o = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if o != 1 {
		e = d
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if p != 0 {
		e = d
		goto b
	}
	i = 0
	j = base.B2i32(d != i)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = q ^ k | base.B2i32(r != i)
	e = j
b:
	switch e {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	x = Fn3508(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	y = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = B
	return
e:
	z = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = z
	C = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	m.Env.Free(m, c)
	a = m.M
	return
f:
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if v != 1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if w == 1 {
		goto e
	}
	goto a
c:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	if s != 1 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t != 0 {
		goto a
	}
	b = m.Env.Malloc(m, int32(52))
	a = m.M
	if b == 0 {
		goto f
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = g
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l
	n = 1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(b))) = n
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = g
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+50)) = uint8(f)
	*(*uint16)(unsafe.Add(a, uint32(b)+48)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	Fn3227(m, c)
	a = m.M
	Fn3228(m, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.Env.Free(m, u)
	a = m.M
	m.Env.Free(m, c)
	a = m.M
	return
}
func Fn3317(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+211016, 13)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3363(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3363(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn3328(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, l, n, o, p, g, q, r, s, h, b, t, u, c, v, w int32
	var x, y, z, i, A, B, C, j, D, k, d, E, F, e, G, H int32
	var I, J, K int32
	f = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0)+1696))
	n = *(*int32)(unsafe.Add(a, uint32(l)+92))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1324)))
	if o == 2 {
		h = f
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+1312))
		g = *(*int32)(unsafe.Add(a, uint32(l0)+1316))
		q = *(*int32)(unsafe.Add(a, uint32(g)+8))
		r = *(*int32)(unsafe.Add(a, uint32(g)+28))
		s = m.T0[r].(func(*base.Module, int32) int32)(m, p+(q+-1)&-8+8)
		a = m.M
		h = s
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1704))
	if b == 0 {
		i = f
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(b)+336))
		u = *(*int32)(unsafe.Add(a, uint32(b)+348))
		c = *(*int32)(unsafe.Add(a, uint32(b)+324))
		v = *(*int32)(unsafe.Add(a, uint32(c)+16))
		w = *(*int32)(unsafe.Add(a, uint32(c)+28))
		x = *(*int32)(unsafe.Add(a, uint32(c)+40))
		y = *(*int32)(unsafe.Add(a, uint32(c)+44))
		z = *(*int32)(unsafe.Add(a, uint32(b)+320))
		i = t*20 + u<<2 + v<<3 + w<<5 + x*12 + y + z + 392
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if A != -1 {
		B = *(*int32)(unsafe.Add(a, uint32(l0)+1412))
		C = *(*int32)(unsafe.Add(a, uint32(l0)+1400))
		j = B<<2 + C<<3
	} else {
		j = 0
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if D != 1 {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+1700))
		E = *(*int32)(unsafe.Add(a, uint32(d)+336))
		F = *(*int32)(unsafe.Add(a, uint32(d)+348))
		e = *(*int32)(unsafe.Add(a, uint32(d)+324))
		G = *(*int32)(unsafe.Add(a, uint32(e)+16))
		H = *(*int32)(unsafe.Add(a, uint32(e)+28))
		I = *(*int32)(unsafe.Add(a, uint32(e)+40))
		J = *(*int32)(unsafe.Add(a, uint32(e)+44))
		K = *(*int32)(unsafe.Add(a, uint32(d)+320))
		return n*52 + h + E*20 + F<<2 + G<<3 + H<<5 + I*12 + J + K + i + j + 444
	}
	k = m.G1
	Fn217(m, k+211340, 81, k+532168)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3353(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+208845, 10)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3354(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3354(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn3362(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, h, d, i, e, n, o, f, p, q, r, s, t, u int32
	var g, j, v, w, x, y, z, c int32
	var A int64
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+209838, 16)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	f = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = m.G1
	s = Fn439(m, l1, r+462296, 2)
	a = m.M
	if s == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+209296, 1)
	a = m.M
	c = z
	goto a
c:
	t = m.G1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+75302, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 521948
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn439(m, b+16, j+462296, 2)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = m.G1
	x = Fn840(m, b, w+75299, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3370(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, f, c, g, h, q, r, s, i, t, u, e, v, w int32
	var x, y, z, j, A, B, d int32
	var k, l, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	p = m.G1
	f = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	q = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, p+208765, 13)
	a = m.M
	if q != 0 {
		d = f
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(r)
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(s)
	i = m.G2
	k = 32
	l = base.I64_extend_i32_u(i+374)<<(uint(k)%64) | base.I64_extend_i32_u(b+14)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = base.I64_extend_i32_u(i+370)<<(uint(k)%64) | base.I64_extend_i32_u(b+15)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	t = m.G1
	u = Fn306(m, c, g, t+2287, b+16)
	a = m.M
	if u != 0 {
		d = f
		goto a
	}
	e = 1
c:
	v = m.G1
	w = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, v+208740, 2)
	a = m.M
	if w == 0 {
		goto d
	}
	d = 1
a:
	m.G0 = b + 32
	return d
b:
	A = m.G1
	B = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, c, A+208778, 1)
	a = m.M
	d = B
	goto a
d:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
	y = m.G1
	z = Fn306(m, c, g, y+2287, b+16)
	a = m.M
	if z != 0 {
		d = f
		goto a
	}
	j = e + 1
	if j != 256 {
		e = j
		goto c
	}
	goto b
	goto b
}
func Fn3392(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, h, d, i, e, n, o, f, p, q, r, s, t, u int32
	var g, j, v, w, x, y, z, c int32
	var A int64
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+211007, 9)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	f = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = m.G1
	s = Fn439(m, l1, r+462296, 2)
	a = m.M
	if s == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+209296, 1)
	a = m.M
	c = z
	goto a
c:
	t = m.G1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+75302, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 521948
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn439(m, b+16, j+462296, 2)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = m.G1
	x = Fn840(m, b, w+75299, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+210848, 6)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3394(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3394(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn3395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+210854, 12)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3396(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3396(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn3399(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, l, h, d, i, e, n, o, f, p, q, r, s, t int32
	var g, u, v, w, x, y, z, A, B, C, D, E, c int32
	var F int64
	j = m.G0
	b = j - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == -1 {
		goto c
	}
	l = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+474120, 4)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto d
	}
	f = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = Fn3400(m, l0, l1)
	a = m.M
	if r == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
c:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+474116, 4)
	a = m.M
	c = E
	goto a
b:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+209296, 1)
	a = m.M
	c = z
	goto a
d:
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75302, 2)
	a = m.M
	if t != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = u + 521948
	F = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn3400(m, l0, b+16)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = m.G1
	x = Fn840(m, b, w+75299, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3402(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, g, o, p, q, r, s, t, u, v, w, c, d, x int32
	var h, y, z, A, i, j, k, B, C, D, l int32
	var e int64
	n = m.G0
	b = n - 16
	m.G0 = b
	e = *(*int64)(unsafe.Add(a, uint32(l0)))
	f = base.I32_wrap_i64(int64(uint64(e) >> 10))
	if f != 0 {
		goto c
	}
	g = base.I32_wrap_i64(e) & 1023
	if g == 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = o
	j = p
	k = g
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
	B = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(B+384)<<32 | base.I64_extend_i32_u(b+4)
	C = m.G1
	D = Fn306(m, i, j, C+3861, b+8)
	a = m.M
	if D == 0 {
		goto a
	}
b:
	l = 1
f:
	m.G0 = b + 16
	return l
a:
	l = 0
	goto f
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	v = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(v+383)<<32 | base.I64_extend_i32_u(b+4)
	w = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = Fn306(m, c, d, w+3861, b+8)
	a = m.M
	if x != 0 {
		goto b
	}
	h = base.I32_wrap_i64(e) & 1023
	if h == 0 {
		goto a
	}
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, c, y+476209, 1)
	a = m.M
	if A != 0 {
		goto b
	}
	i = c
	j = d
	k = h
	goto e
d:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+12))
	u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, q+210071, 3)
	a = m.M
	if u != 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, p, e, f, g, i, q, r, s, t, u, v, w, x int32
	var y, z, j, k, A, B, C, c int32
	var l, d, h int64
	n = m.G0
	b = n - 16
	m.G0 = b
	l = *(*int64)(unsafe.Add(a, uint32(l0)))
	d = l & 4398046511103
	h = int64(uint64(l) >> 42)
	if h != 4194303 {
		goto b
	}
	if d == 0 {
		goto c
	}
b:
	if h == 4194303 {
		goto d
	}
	*(*uint32)(unsafe.Add(a, uint32(b))) = uint32(h)
	o = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(o+32)<<32 | base.I64_extend_i32_u(b)
	p = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn306(m, e, f, p+3861, b+8)
	a = m.M
	if g != 0 {
		c = g
		goto a
	}
	if d == 0 {
		c = g
		goto a
	}
	i = 1
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(f)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, e, q+476209, i)
	a = m.M
	if s != 0 {
		c = i
		goto a
	}
	j = e
	k = f
e:
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	A = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(A+381)<<32 | base.I64_extend_i32_u(b)
	B = m.G1
	C = Fn306(m, j, k, B+3861, b+8)
	a = m.M
	c = C
a:
	m.G0 = b + 16
	return c
d:
	if base.B2i32(d == 0) == 0 {
		goto f
	}
	c = 0
	goto a
c:
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, t+210071, 3)
	a = m.M
	c = x
	goto a
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = y
	k = z
	goto e
}
func Fn3407(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+210155, 18)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3408(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3408(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn3409(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+210675, 24)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3410(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3410(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn3413(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+210319, 6)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3414(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3414(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn3414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+210325, 12)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3415(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3415(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn3419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, j, d, g, e, n, o, h, p, q, r, s, t int32
	var i, u, v, w, x, y, z, A, B, C, D, E, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
	l = m.G1
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+474120, 4)
	a = m.M
	if n != 0 {
		c = j
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto d
	}
	h = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, h)
	a = m.M
	if q != 0 {
		c = h
		goto a
	}
	r = Fn3383(m, f+16, d, g)
	a = m.M
	if r == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
c:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+474116, 4)
	a = m.M
	c = E
	goto a
b:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+209296, 1)
	a = m.M
	c = z
	goto a
d:
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75302, 2)
	a = m.M
	if t != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	v = Fn3383(m, f+16, b, u+521948)
	a = m.M
	if v != 0 {
		c = i
		goto a
	}
	w = m.G1
	x = Fn840(m, b, w+75299, 2)
	a = m.M
	if x != 0 {
		c = i
		goto a
	}
	goto b
	goto b
}
func Fn3423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+210699, 9)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3424(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3424(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn3475(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var v, d, k, w, l, x, y, z, A, n, B, o, f, C, g, D int32
	var b, E, F, G, H, I, J, K, L, p, N, h, O, c, P, Q int32
	var R, S, T, U, V, q, W, e, X int32
	var i, r, s, Y, j, t, u int64
	v = m.G0
	d = v - 32
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	if k != 0 {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto d
	}
	Fn2656(m, d, l1, l2, l5, l4)
	a = m.M
a:
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	if L != 1 {
		p = 0
		goto e
	}
	Y = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = Y
	p = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = d + 32
	return
f:
	q = m.G1
	W = m.G0
	e = W - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q + 206688
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = q + 527568
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	N = m.G1
	h = N + 526972
	O = m.G0
	c = O - 32
	m.G0 = c
	if uint32(l3) < uint32(l4) {
		goto g
	}
	if uint32(l3) < uint32(l5) {
		goto h
	}
	P = m.G2
	j = base.I64_extend_i32_u(P+32) << 32
	if uint32(l4) <= uint32(l5) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j | base.I64_extend_i32_u(c+8)
	Q = m.G1
	Fn217(m, Q+1206, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto a
d:
	f = 0
	C = m.G1
	g = C + 526988
	D = m.G0
	b = D - 32
	m.G0 = b
	if uint32(l3) < uint32(f) {
		goto k
	}
	if uint32(l3) < uint32(l5) {
		goto l
	}
	E = m.G2
	i = base.I64_extend_i32_u(E+32) << 32
	if uint32(f) <= uint32(l5) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	F = m.G1
	Fn217(m, F+1206, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if uint32(l5) < uint32(l4) {
		goto b
	}
	if uint32(l3) < uint32(l5) {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if !(uint32(w) <= uint32(l5-l4)) {
		Fn2656(m, d, l1, l2, l5, l4)
		a = m.M
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	x = *(*int32)(unsafe.Add(a, uint32(l)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l)+16))
	m.T0[y].(func(*base.Module, int32, int32, int32, int32))(m, d+16, k+(x+-1)&-8+8, l2+l4, l2+l5)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if z != 1 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	n = A - l2
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	o = B - l2
	if uint32(o) < uint32(n) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	K = m.G1
	Fn217(m, K+1881, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	I = m.G2
	s = base.I64_extend_i32_u(I+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	J = m.G1
	Fn217(m, J+1881, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	G = m.G2
	r = base.I64_extend_i32_u(G+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	H = m.G1
	Fn217(m, H+1824, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = j | base.I64_extend_i32_u(c+8)
	V = m.G1
	Fn217(m, V+1881, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	T = m.G2
	u = base.I64_extend_i32_u(T+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = u | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = u | base.I64_extend_i32_u(c+8)
	U = m.G1
	Fn217(m, U+1881, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	R = m.G2
	t = base.I64_extend_i32_u(R+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = t | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t | base.I64_extend_i32_u(c+8)
	S = m.G1
	Fn217(m, S+1824, c+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3491(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, c int32
	var H int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+209253, 8)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto b
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3492(m, l0, l1)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)+12))
	j = v
	k = t
c:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75302, 2)
	a = m.M
	if x != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + 521948
	H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3492(m, l0, b+16)
	a = m.M
	if z != 0 {
		c = g
		goto a
	}
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = *(*int32)(unsafe.Add(a, uint32(b)+20))
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	E = m.T0[D].(func(*base.Module, int32, int32, int32) int32)(m, B, A+75299, 2)
	a = m.M
	if E != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto c
}
func Fn3503(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, b, ak, J, f, K, i, al, am, k, an, ao, ap, c, l, L int32
	var g, N, aq, O, P, ar, n, o, Q, as, at, p, R, au, av, q int32
	var r, aw, S, ax, s, T, ay, az, aA, t, u, aB, U, aC, v, V int32
	var aD, aE, w, aF, aG, aH, aI, aJ, x, aK, W, j, aL, d, y, X int32
	var h, Y, aM, Z, aa, aN, z, A, ab, aO, aP, B, ac, aQ, aR, C int32
	var D, aS, ad, aT, E, ae, aU, aV, aW, F, G, aX, af, aY, H, ag int32
	var aZ, a0, I, a1, a2, a3, a4, a5, ah, ai, a6, a7, e int32
	var a8 int64
	aj = m.G0
	b = aj - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	ak = m.G1
	J = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(K)+12))
	al = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, ak+209524, 6)
	a = m.M
	if al != 0 {
		e = J
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if am&128 != 0 {
		goto d
	}
	k = 1
	an = m.G1
	ao = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, an+75301, k)
	a = m.M
	if ao != 0 {
		e = k
		goto a
	}
	ap = m.G0
	c = ap - 16
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if L&33554432 != 0 {
		goto e
	}
	if L&67108864 != 0 {
		goto f
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32(g) < 10 {
		n = 3
		o = g
		goto g
	}
	N = 1
	aq = m.G1
	O = 100
	P = base.I32_div_u_s(g, O)
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(aq+489912+(g-P*O)&255<<(uint(N)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(ar)
	n = N
	o = P
g:
	if g == 0 {
		goto h
	}
	if o == 0 {
		p = n
		goto i
	}
h:
	Q = n + -1
	as = m.G1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+489912+o<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(c+11+Q))) = uint8(at)
	p = Q
i:
	R = 1
	au = Fn789(m, l1, R, R, 0, c+11+p, p^3)
	a = m.M
	w = au
b:
	m.G0 = c + 16
	if w != 0 {
		e = k
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	ah = aH
	ai = aF
j:
	a6 = m.G1
	a7 = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, ai, a6+209296, 1)
	a = m.M
	e = a7
a:
	m.G0 = b + 48
	return e
d:
	aI = m.G1
	aJ = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, f, aI+75302, 2)
	a = m.M
	if aJ != 0 {
		e = J
		goto a
	}
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+31)) = uint8(x)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	aK = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = aK + 521948
	a8 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	W = 16
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + W
	j = b + 32
	aL = m.G0
	d = aL - W
	m.G0 = d
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	X = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if X&33554432 != 0 {
		goto k
	}
	if X&67108864 != 0 {
		goto l
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if uint32(h) < 10 {
		z = 3
		A = h
		goto m
	}
	Y = 1
	aM = m.G1
	Z = 100
	aa = base.I32_div_u_s(h, Z)
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aM+489912+(h-aa*Z)&255<<(uint(Y)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(d)+12)) = uint16(aN)
	z = Y
	A = aa
m:
	if h == 0 {
		goto n
	}
	if A == 0 {
		B = z
		goto o
	}
n:
	ab = z + -1
	aO = m.G1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aO+489912+A<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d+11+ab))) = uint8(aP)
	B = ab
o:
	ac = 1
	aQ = Fn789(m, j, ac, ac, 0, d+11+B, B^3)
	a = m.M
	I = aQ
c:
	m.G0 = d + 16
	if I != 0 {
		e = x
		goto a
	}
	a1 = m.G1
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	a5 = m.T0[a4].(func(*base.Module, int32, int32, int32) int32)(m, a2, a1+75299, 2)
	a = m.M
	if a5 != 0 {
		e = x
		goto a
	}
	ah = i
	ai = f
	goto j
f:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	t = 3
	u = aA
p:
	aB = m.G1
	U = 15
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB+86023+u&U))))
	*(*uint8)(unsafe.Add(a, uint32(c+14+t+-2))) = uint8(aC)
	v = t + -1
	V = int32(uint32(u)>>4) & U
	if V != 0 {
		t = v
		u = V
		goto p
	}
	aD = m.G1
	aE = Fn789(m, l1, 1, aD+476457, 2, c+14+v+-1, 3-v)
	a = m.M
	w = aE
	goto b
e:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	q = 3
	r = av
q:
	aw = m.G1
	S = 15
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw+477204+r&S))))
	*(*uint8)(unsafe.Add(a, uint32(c+9+q+-2))) = uint8(ax)
	s = q + -1
	T = int32(uint32(r)>>4) & S
	if T != 0 {
		q = s
		r = T
		goto q
	}
	ay = m.G1
	az = Fn789(m, l1, 1, ay+476457, 2, c+9+s+-1, 3-s)
	a = m.M
	w = az
	goto b
l:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	F = 3
	G = aW
r:
	aX = m.G1
	af = 15
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+86023+G&af))))
	*(*uint8)(unsafe.Add(a, uint32(d+14+F+-2))) = uint8(aY)
	H = F + -1
	ag = int32(uint32(G)>>4) & af
	if ag != 0 {
		F = H
		G = ag
		goto r
	}
	aZ = m.G1
	a0 = Fn789(m, j, 1, aZ+476457, 2, d+14+H+-1, 3-H)
	a = m.M
	I = a0
	goto c
k:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	C = 3
	D = aR
s:
	aS = m.G1
	ad = 15
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS+477204+D&ad))))
	*(*uint8)(unsafe.Add(a, uint32(d+9+C+-2))) = uint8(aT)
	E = C + -1
	ae = int32(uint32(D)>>4) & ad
	if ae != 0 {
		C = E
		D = ae
		goto s
	}
	aU = m.G1
	aV = Fn789(m, j, 1, aU+476457, 2, d+9+E+-1, 3-E)
	a = m.M
	I = aV
	goto c
}
func Fn3508(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, w, c, x, o, p, q, r, y, l, n, e, f, z, A, B int32
	var s, t, C, g, h, i, j, k, D, E, F, G, H, b, I int32
	var J, K, u, L, N, v int64
	d = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = *(*int32)(unsafe.Add(a, uint32(w)+24))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 1 {
		p = d
		q = d
	} else {
		J = int64(*(*uint32)(unsafe.Add(a, uint32(c)+4)))
		K = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
		u = J * K
		if base.I32_wrap_i64(int64(uint64(u)>>32)) != 0 {
			o = -1
		} else {
			o = base.I32_wrap_i64(u)
		}
		p = 1
		q = o
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if y != 1 {
			l = d
			n = d
		} else {
			L = int64(*(*uint32)(unsafe.Add(a, uint32(c)+12)))
			N = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+4)))
			v = L * N
			l = base.B2i32(base.I32_wrap_i64(int64(uint64(v)>>32)) == 0)
			n = base.I32_wrap_i64(v)
		}
	} else {
		l = d
		n = d
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if z == 0 {
		s = 0
		if f != 0 {
			t = 0
			if e == t {
				h = e
				i = f
				j = s
				k = t
			} else {
				C = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				g = 0
				h = g
				i = r & base.B2i32(C == g)
				j = g
				k = g
			}
		} else {
			h = e
			i = f
			j = s
			k = 0
		}
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(c)+32))
		B = *(*int32)(unsafe.Add(a, uint32(c)+28))
		h = e
		i = f
		j = A
		k = B
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+44))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	F = *(*int32)(unsafe.Add(a, uint32(c)+40))
	G = *(*int32)(unsafe.Add(a, uint32(c)+36))
	H = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b = m.Env.Malloc(m, int32(52))
	a = m.M
	if b != 0 {
		I = 0
		*(*uint16)(unsafe.Add(a, uint32(b)+49)) = uint16(I)
		*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(E)
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = F
		*(*int32)(unsafe.Add(a, uint32(b)+36)) = G
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		return b
	}
	Fn2748(m, 52, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, p, h, d, i, e, q, r, f, s, t, j, k, u, v int32
	var w, x, y, g, l, n, z, A, B, C, D, E, F, c int32
	o = m.G0
	b = o - 16
	m.G0 = b
	p = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+209509, 15)
	a = m.M
	if q != 0 {
		c = h
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	f = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, f)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	j = m.G1
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = *(*int32)(unsafe.Add(a, uint32(j+603608+k<<2)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j+491972+k))))
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, u, v)
	a = m.M
	if w == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 16
	return c
b:
	E = m.G1
	F = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, E+209296, 1)
	a = m.M
	c = F
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	l = m.G1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	z = *(*int32)(unsafe.Add(a, uint32(l+603584+n<<2)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l+491964+n))))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	B = Fn840(m, b, z, A)
	a = m.M
	if B != 0 {
		c = g
		goto a
	}
	C = m.G1
	D = Fn840(m, b, C+75299, 2)
	a = m.M
	if D != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3564(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, i, c, H, I, j, o, k, J, l, K, b, L, N, O, P int32
	var Q, R, S, r, T, U, s, d, V, W, t, g, u, p, X, Y int32
	var Z, v, e, aa, ab, w, ac, ad, x, f, ae, af, y, q, z, ag int32
	var h, ah, A int32
	var n, B, C, D, E, F int64
	G = m.G0
	i = G - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) < uint32(l1) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = l2
	if c == l1 {
		goto b
	}
	j = c - l1
	o = I + l1<<2
	k = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if k != 255 {
		goto c
	}
	g = H + 2
d:
	if uint32(j) <= uint32(g) {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+g<<2)))
	if u <= -1 {
		goto f
	}
	p = l2 + g + 1
	if uint32(j) <= uint32(p) {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, uint32(o+p<<2)))
	w = X
h:
	m.G0 = i + 16
	return w
c:
	t = 2
	g = k + int32(uint32(k)>>(uint(t)%32)) + base.B2i32(k&3 != 0) + t
	goto d
b:
	r = 0
	T = m.G1
	U = m.G0
	s = 32
	d = U - s
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	V = m.G2
	D = base.I64_extend_i32_u(V+s) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = D | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = D | base.I64_extend_i32_u(d+12)
	W = m.G1
	Fn217(m, W+1375, d+16, T+529368)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = m.G1
	l = J + 533268
	K = m.G0
	b = K - 32
	m.G0 = b
	if uint32(c) < uint32(l1) {
		goto i
	}
	if uint32(c) < uint32(c) {
		goto j
	}
	L = m.G2
	n = base.I64_extend_i32_u(L+32) << 32
	if uint32(l1) <= uint32(c) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	N = m.G1
	Fn217(m, N+1206, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	S = m.G1
	Fn217(m, S+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	Q = m.G2
	C = base.I64_extend_i32_u(Q+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C | base.I64_extend_i32_u(b+8)
	R = m.G1
	Fn217(m, R+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	O = m.G2
	B = base.I64_extend_i32_u(O+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B | base.I64_extend_i32_u(b+8)
	P = m.G1
	Fn217(m, P+1824, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	y = 0
	q = m.G1
	z = 12
	ag = m.G0
	h = ag - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = i + z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = q + 212140
	ah = m.G1
	A = ah + 521820
	Fn784(m, y, h+8, A, h+z, A, y, q, q+529416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G1
	ad = m.G0
	x = 32
	f = ad - x
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	ae = m.G2
	F = base.I64_extend_i32_u(ae+x) << 32
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = F | base.I64_extend_i32_u(f+8)
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = F | base.I64_extend_i32_u(f+12)
	af = m.G1
	Fn217(m, af+1375, f+16, ac+529384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if l2 != 0 {
		goto l
	}
	w = u & 2147483647
	goto h
g:
	Y = m.G1
	Z = m.G0
	v = 32
	e = Z - v
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = p
	aa = m.G2
	E = base.I64_extend_i32_u(aa+v) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = E | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = E | base.I64_extend_i32_u(e+12)
	ab = m.G1
	Fn217(m, ab+1375, e+16, Y+529400)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3603(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, f, g, j, t, u, v, w, x, y, z, A, B, k, C int32
	var d, D, E, F, h, G, l, H, n, I, o, J, e, K, i, L int32
	var c, p, q, N int32
	var r int64
	s = m.G0
	b = s - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(g) < uint32(f) {
		goto a
	}
	j = l0 + 4
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3459(m, b+4, j, u, v, f, g)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if w != 0 {
		goto e
	}
	h = 0
b:
	if h == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if G == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if H != 0 {
		goto a
	}
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(n)
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = I + n
a:
	m.G0 = b + 16
	return
f:
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	i = m.G1
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 208529
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 532184
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 4
	p = m.G2
	r = 32
	q = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(p+28)<<(uint(r)%64) | base.I64_extend_i32_u(c+q)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(p+q)<<(uint(r)%64) | base.I64_extend_i32_u(c)
	N = m.G1
	Fn217(m, N+3518, c+16, i+532200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	o = m.G1
	J = m.G0
	e = J - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o + 206688
	K = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(K)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = o + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	h = 1
	goto b
h:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(F) < uint32(E) {
		goto g
	}
	goto c
e:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(A) <= uint32(B) {
		goto c
	}
	k = m.G1
	C = m.G0
	d = C - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k + 206688
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = k + 527552
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3458(m, b+4, j, x, y, f, g)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z != 0 {
		goto h
	}
	h = 0
	goto b
}
func Fn3612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, N, d, A, g, B, h, O, P, j, Q, R, S, e, C int32
	var T, U, k, l, V, W, n, D, X, Y, Z, o, p, aa, ab, q int32
	var E, ac, ad, r, ae, af, ag, ah, ai, s, aj, F, i, ak, f, G int32
	var al, am, t, u, an, ao, v, H, ap, aq, ar, w, x, as, at, y int32
	var I, au, av, z, aw, ax, ay, az, aA, J, K, aB, aC, c int32
	var aD int64
	L = m.G0
	b = L - 32
	m.G0 = b
	N = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = 1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(B)+12))
	O = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, N+210838, 10)
	a = m.M
	if O != 0 {
		c = A
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if P&128 != 0 {
		goto d
	}
	j = 1
	Q = m.G1
	R = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, Q+75301, j)
	a = m.M
	if R != 0 {
		c = j
		goto a
	}
	S = m.G0
	e = S - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C&33554432 != 0 {
		goto e
	}
	if C&67108864 != 0 {
		goto f
	}
	T = Fn524(m, d, l1)
	a = m.M
	r = T
b:
	m.G0 = e + 16
	if r != 0 {
		c = j
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+12))
	J = ag
	K = ae
g:
	aB = m.G1
	aC = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, K, aB+209296, 1)
	a = m.M
	c = aC
a:
	m.G0 = b + 32
	return c
d:
	ah = m.G1
	ai = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, ah+75302, 2)
	a = m.M
	if ai != 0 {
		c = A
		goto a
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	aj = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aj + 521948
	aD = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aD
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	F = 16
	i = b + F
	ak = m.G0
	f = ak - F
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G&33554432 != 0 {
		goto h
	}
	if G&67108864 != 0 {
		goto i
	}
	al = Fn524(m, d, i)
	a = m.M
	z = al
c:
	m.G0 = f + 16
	if z != 0 {
		c = s
		goto a
	}
	aw = m.G1
	ax = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	aA = m.T0[az].(func(*base.Module, int32, int32, int32) int32)(m, ax, aw+75299, 2)
	a = m.M
	if aA != 0 {
		c = s
		goto a
	}
	J = h
	K = g
	goto g
f:
	Z = *(*int32)(unsafe.Add(a, uint32(d)))
	o = 9
	p = Z
j:
	aa = m.G1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+86023+p&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+o+-2))) = uint8(ab)
	q = o + -1
	E = int32(uint32(p) >> 4)
	if E != 0 {
		o = q
		p = E
		goto j
	}
	ac = m.G1
	ad = Fn789(m, l1, 1, ac+476457, 2, e+8+q+-1, 9-q)
	a = m.M
	r = ad
	goto b
e:
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	k = 9
	l = U
k:
	V = m.G1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V+477204+l&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+k+-2))) = uint8(W)
	n = k + -1
	D = int32(uint32(l) >> 4)
	if D != 0 {
		k = n
		l = D
		goto k
	}
	X = m.G1
	Y = Fn789(m, l1, 1, X+476457, 2, e+8+n+-1, 9-n)
	a = m.M
	r = Y
	goto b
i:
	ar = *(*int32)(unsafe.Add(a, uint32(d)))
	w = 9
	x = ar
l:
	as = m.G1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+86023+x&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+w+-2))) = uint8(at)
	y = w + -1
	I = int32(uint32(x) >> 4)
	if I != 0 {
		w = y
		x = I
		goto l
	}
	au = m.G1
	av = Fn789(m, i, 1, au+476457, 2, f+8+y+-1, 9-y)
	a = m.M
	z = av
	goto c
h:
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 9
	u = am
m:
	an = m.G1
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an+477204+u&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+t+-2))) = uint8(ao)
	v = t + -1
	H = int32(uint32(u) >> 4)
	if H != 0 {
		t = v
		u = H
		goto m
	}
	ap = m.G1
	aq = Fn789(m, i, 1, ap+476457, 2, f+8+v+-1, 9-v)
	a = m.M
	z = aq
	goto c
}
func Fn3635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var A, c, h, g, B, i, C, j, D, b, E, o, F, G, p, q int32
	var r, H, k, I, J, K, L, N, O, s, P, e, Q, R, S, l int32
	var T, t, U, u, V, v, W, f, X, n, Y, d, w, x, Z int32
	var y, z int64
	A = m.G0
	c = A - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(g) < uint32(h) {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B == 0 {
		goto e
	}
	i = c + 4
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	D = m.G0
	b = D - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	if uint32(j) < uint32(g) {
		goto b
	}
	if uint32(g+1) < uint32(h) {
		goto b
	}
	E = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(E)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	Fn2635(m, b+28, l0+48, b+8)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if o == 2 {
		goto f
	}
	if o != 1 {
		p = 0
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	G = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = F
	p = 1
g:
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	m.G0 = b + 48
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I != 0 {
		goto h
	}
	l = 0
c:
	if l == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if T == 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if U != 0 {
		goto a
	}
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(u)
	V = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = V + u
a:
	m.G0 = c + 16
	return
i:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	n = m.G1
	Y = m.G0
	d = Y - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 208529
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 532184
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c + 4
	w = m.G2
	z = 32
	x = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(w+28)<<(uint(z)%64) | base.I64_extend_i32_u(d+x)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(w+x)<<(uint(z)%64) | base.I64_extend_i32_u(d)
	Z = m.G1
	Fn217(m, Z+3518, d+16, n+532200)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	v = m.G1
	W = m.G0
	f = W - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = v + 206688
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(X)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = v + 527552
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn2772(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = 1
	goto c
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(S) < uint32(R) {
		goto j
	}
	goto d
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(N) <= uint32(O) {
		goto d
	}
	s = m.G1
	P = m.G0
	e = P - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s + 206688
	Q = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = s + 527552
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn2772(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn3475(m, c+4, l0, J, K, h, g)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if L != 0 {
		goto k
	}
	l = 0
	goto c
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = H
	k = m.G1
	Fn223(m, k+209927, 34, b+44, k+527436, k+533676)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	q = m.G2
	y = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(q+32)<<(uint(y)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(q+358)<<(uint(y)%64) | base.I64_extend_i32_u(b+28)
	r = m.G1
	Fn217(m, r+1606, b+8, r+526812)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3645(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, E, i, d, e, f, s, F, l, G, H, t, u, I, g, J int32
	var K, n, L, b, N, O, P, Q, R, S, T, v, r, U, V, W int32
	var X, w, x, y, j, Y, o, Z, c, aa, ab, ac, ad, ae, af, ag int32
	var z, ah, h, ai int32
	var p, A, B, q, C, D int64
	k = 0
	E = m.G0
	i = E - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(d) < uint32(e) {
		j = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	if F == 0 {
		goto c
	}
	if uint32(f) < uint32(d) {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(d-e) < uint32(l) {
		j = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	H = m.Env.Memcmp(m, G, s+e, l)
	a = m.M
	if H != 0 {
		j = k
		goto a
	}
	t = l + e
	if uint32(l) <= uint32(t) {
		y = t
		goto b
	}
	u = m.G1
	I = m.G0
	g = I - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u + 206688
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u + 527552
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	z = m.G1
	ah = m.G0
	h = ah - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = z + 206688
	ai = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ai)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = z + 527552
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Y = m.G1
	o = Y + 533708
	Z = m.G0
	c = Z - 32
	m.G0 = c
	if uint32(f) < uint32(e) {
		goto g
	}
	if uint32(f) < uint32(d) {
		goto h
	}
	aa = m.G2
	q = base.I64_extend_i32_u(aa+32) << 32
	if uint32(e) <= uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	ab = m.G1
	Fn217(m, ab+1206, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = i + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	j = 1
	goto a
c:
	if uint32(f) < uint32(d) {
		goto f
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	v = d - e
	r = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(v) < uint32(r) {
		j = k
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	V = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, i, l1, i+8, s+e, v, U, r)
	a = m.M
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	if W&1 == 0 {
		j = k
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(i)+4))
	w = X + e
	x = w + r
	if uint32(x) < uint32(w) {
		goto e
	}
	y = x
	goto b
d:
	K = m.G1
	n = K + 533724
	L = m.G0
	b = L - 32
	m.G0 = b
	if uint32(f) < uint32(e) {
		goto j
	}
	if uint32(f) < uint32(d) {
		goto k
	}
	N = m.G2
	p = base.I64_extend_i32_u(N+32) << 32
	if uint32(e) <= uint32(d) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	O = m.G1
	Fn217(m, O+1206, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	T = m.G1
	Fn217(m, T+1881, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	R = m.G2
	B = base.I64_extend_i32_u(R+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B | base.I64_extend_i32_u(b+8)
	S = m.G1
	Fn217(m, S+1881, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	P = m.G2
	A = base.I64_extend_i32_u(P+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	Q = m.G1
	Fn217(m, Q+1824, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	ag = m.G1
	Fn217(m, ag+1881, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ae = m.G2
	D = base.I64_extend_i32_u(ae+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D | base.I64_extend_i32_u(c+8)
	af = m.G1
	Fn217(m, af+1881, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ac = m.G2
	C = base.I64_extend_i32_u(ac+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C | base.I64_extend_i32_u(c+8)
	ad = m.G1
	Fn217(m, ad+1824, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3646(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, A, i, d, e, f, s, B, q, C, D, t, E, g, F, G int32
	var l, H, b, I, J, K, L, N, O, P, u, r, Q, R, S, T int32
	var j, U, n, V, c, W, X, Y, Z, aa, ab, ac, v, ad, h, ae int32
	var o, w, x, p, y, z int64
	k = 0
	A = m.G0
	i = A - 16
	m.G0 = i
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(d) < uint32(e) {
		j = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	if B == 0 {
		goto b
	}
	if uint32(f) < uint32(d) {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(d-e) < uint32(q) {
		j = k
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	D = m.Env.Memcmp(m, C, s+e, q)
	a = m.M
	if D != 0 {
		j = k
		goto a
	}
	if uint32(q) <= uint32(e^-1) {
		j = 1
		goto a
	}
	t = m.G1
	E = m.G0
	g = E - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = t + 206688
	F = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(F)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = t + 527552
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = m.G1
	ad = m.G0
	h = ad - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = v + 206688
	ae = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = v + 527552
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	U = m.G1
	n = U + 533708
	V = m.G0
	c = V - 32
	m.G0 = c
	if uint32(f) < uint32(e) {
		goto f
	}
	if uint32(f) < uint32(d) {
		goto g
	}
	W = m.G2
	p = base.I64_extend_i32_u(W+32) << 32
	if uint32(e) <= uint32(d) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p | base.I64_extend_i32_u(c+8)
	X = m.G1
	Fn217(m, X+1206, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = i + 16
	return j
b:
	if uint32(f) < uint32(d) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	u = d - e
	r = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if uint32(u) < uint32(r) {
		j = k
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	R = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	m.T0[R].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, i, l0, i+8, s+e, u, Q, r)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if S&1 == 0 {
		j = k
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if uint32(T+e^-1) < uint32(r) {
		goto d
	}
	j = 1
	goto a
c:
	G = m.G1
	l = G + 533724
	H = m.G0
	b = H - 32
	m.G0 = b
	if uint32(f) < uint32(e) {
		goto i
	}
	if uint32(f) < uint32(d) {
		goto j
	}
	I = m.G2
	o = base.I64_extend_i32_u(I+32) << 32
	if uint32(e) <= uint32(d) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	J = m.G1
	Fn217(m, J+1206, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	P = m.G1
	Fn217(m, P+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	N = m.G2
	x = base.I64_extend_i32_u(N+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	O = m.G1
	Fn217(m, O+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	K = m.G2
	w = base.I64_extend_i32_u(K+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	L = m.G1
	Fn217(m, L+1824, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p | base.I64_extend_i32_u(c+8)
	ac = m.G1
	Fn217(m, ac+1881, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	aa = m.G2
	z = base.I64_extend_i32_u(aa+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z | base.I64_extend_i32_u(c+8)
	ab = m.G1
	Fn217(m, ab+1881, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	Y = m.G2
	y = base.I64_extend_i32_u(Y+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+8)
	Z = m.G1
	Fn217(m, Z+1824, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, j, d, g, e, n, o, h, p, q, r, s, t int32
	var u, i, v, w, x, y, z, A, B, C, D, E, F, G, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f == 0 {
		goto c
	}
	l = m.G1
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(g)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+474120, 4)
	a = m.M
	if n != 0 {
		c = j
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto d
	}
	h = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, h)
	a = m.M
	if q != 0 {
		c = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = Fn786(m, f, r, d, g)
	a = m.M
	if s == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
c:
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+474116, 4)
	a = m.M
	c = G
	goto a
b:
	A = m.G1
	B = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, A+209296, 1)
	a = m.M
	c = B
	goto a
d:
	t = m.G1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+75302, 2)
	a = m.M
	if u != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = Fn786(m, f, w, b, v+521948)
	a = m.M
	if x != 0 {
		c = i
		goto a
	}
	y = m.G1
	z = Fn840(m, b, y+75299, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	goto b
	goto b
}
func Fn3746(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, i, j, k, l, n, o, p, q, e, r, s, f, t, u int32
	var v, c, d, g, w, x int32
	var y int64
	h = m.G0
	b = h - 32
	m.G0 = b
	switch l2 + -3 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 5:
		goto e
	}
b:
	q = m.G1
	Fn3747(m, b+20, q+211784, 16)
	a = m.M
	e = 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if r != e {
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+21)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(s)
	g = e
g:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(g)
	m.G0 = b + 32
	return
h:
	w = m.G1
	x = m.G1
	Fn296(m, x+76355, 43, w+572068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	g = 0
	goto g
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	p = m.G1
	if n^1768125281|(o^105) != 0 {
		goto b
	}
	c = p + 225603
	d = 5
	goto a
e:
	l = m.G1
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	if y != 7234309766870430561 {
		goto b
	}
	c = l + 225608
	d = 8
	goto a
c:
	i = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1+2))))
	k = m.G1
	if (i^28257|(j^121))&65535 != 0 {
		goto b
	}
	c = k + 225616
	d = 3
	goto a
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if f == 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	Fn3748(m, b+8, f, t, l1, l2)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = v
	d = u
	goto a
}
func Fn3747(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, l, n, o, p, c, q, d, r, s, O, e, t, u, v, f int32
	var w, x, y, P, g, z, A, B, h, C, D, Q, i, E, F, j int32
	var G, R, H, S, T, I, J, U, K, V, W, L, b, X, Y int32
	var N int64
	k = m.G1
	l = 6
	if uint32(l2) < uint32(l) {
		goto a
	}
	n = l
b:
	o = m.Env.Memcmp(m, k+211800, l1, n)
	a = m.M
	if o != 0 {
		goto c
	}
	p = 6 - l2
d:
	if 0 < p {
		goto e
	}
	c = 3
f:
	q = c + 2
	d = k + 586724
	r = 4
	s = d + q<<(uint(r)%32)
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	e = *(*int32)(unsafe.Add(a, uint32(s+r)))
	if uint32(e) < uint32(l2) {
		goto g
	}
	t = l2
h:
	u = m.Env.Memcmp(m, O, l1, t)
	a = m.M
	if u != 0 {
		goto i
	}
	v = e - l2
j:
	if 0 < v {
		goto k
	}
	f = q
l:
	w = f + 1
	x = 4
	y = d + w<<(uint(x)%32)
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	g = *(*int32)(unsafe.Add(a, uint32(y+x)))
	if uint32(g) < uint32(l2) {
		goto m
	}
	z = l2
n:
	A = m.Env.Memcmp(m, P, l1, z)
	a = m.M
	if A != 0 {
		goto o
	}
	B = g - l2
p:
	if 0 < B {
		goto q
	}
	h = w
r:
	C = 4
	D = d + h<<(uint(C)%32)
	Q = *(*int32)(unsafe.Add(a, uint32(D)))
	i = *(*int32)(unsafe.Add(a, uint32(D+C)))
	if uint32(i) < uint32(l2) {
		goto s
	}
	E = l2
t:
	F = m.Env.Memcmp(m, Q, l1, E)
	a = m.M
	if F != 0 {
		goto u
	}
	j = i - l2
v:
	if j != 0 {
		I = c
		J = 0
		goto w
	}
	G = int32(uint32(j)>>31) + h
	if 6 < uint32(G) {
		goto x
	}
	R = m.G1
	H = R + 586724 + G<<4
	S = *(*int32)(unsafe.Add(a, uint32(H)+12))
	T = *(*int32)(unsafe.Add(a, uint32(H)+8))
	I = S
	J = T
w:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	U = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(U)
	return
a:
	n = l2
	goto b
c:
	p = o
	goto d
e:
	c = 0
	goto f
g:
	t = e
	goto h
i:
	v = u
	goto j
k:
	f = c
	goto l
x:
	K = 7
	V = m.G1
	W = m.G0
	L = 32
	b = W - L
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = K
	X = m.G2
	N = base.I64_extend_i32_u(X+L) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = N | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N | base.I64_extend_i32_u(b+12)
	Y = m.G1
	Fn217(m, Y+1375, b+16, V+586836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	z = g
	goto n
o:
	B = A
	goto p
q:
	h = f
	goto r
s:
	E = i
	goto t
u:
	j = F
	goto v
}
func Fn3761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, h, d, i, e, n, o, f, p, q, r, s, t, u int32
	var g, j, v, w, x, y, z, c int32
	var A int64
	k = m.G0
	b = k - 32
	m.G0 = b
	l = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, l+461648, 16)
	a = m.M
	if n != 0 {
		c = h
		goto a
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if o&128 != 0 {
		goto c
	}
	f = 1
	p = m.G1
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+75301, f)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	r = m.G1
	s = Fn439(m, l1, r+462296, 2)
	a = m.M
	if s == 0 {
		goto b
	}
	c = f
a:
	m.G0 = b + 32
	return c
b:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+209296, 1)
	a = m.M
	c = z
	goto a
c:
	t = m.G1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+75302, 2)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j + 521948
	A = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	v = Fn439(m, b+16, j+462296, 2)
	a = m.M
	if v != 0 {
		c = g
		goto a
	}
	w = m.G1
	x = Fn840(m, b, w+75299, 2)
	a = m.M
	if x != 0 {
		c = g
		goto a
	}
	goto b
	goto b
}
func Fn3789(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, b, d, f, r, s, h, k, l, t, i, e, u, j, v, n int32
	var o, w, x, g, y, z, p, A, c, B int32
	var C, D, E, F, G, H int64
	q = m.G0
	b = q - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if 2147483647 <= uint32(f) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f + 1
	r = *(*int32)(unsafe.Add(a, uint32(d)+44))
	s = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h = r * 152
b:
	if h == 0 {
		goto c
	}
	k = h + -152
	l = s + k
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t == -2 {
		h = k
		goto b
	}
	i = l + 88
	C = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if e != 0 {
		goto d
	}
	n = f
	o = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = H
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = n
	m.G0 = b + 32
	return
f:
	Fn194(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f
	p = m.G1
	A = m.G0
	c = A - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 59
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p + 211398
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p + 535244
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	w = m.G1
	x = m.G0
	g = x - 16
	m.G0 = g
	y = m.G2
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(y+340)<<32 | base.I64_extend_i32_u(g+15)
	z = m.G1
	Fn217(m, z+3861, g, w+535228)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = m.Env.Malloc(m, e)
	a = m.M
	if j == 0 {
		goto f
	}
	if e == 0 {
		goto g
	}
	base.MemoryCopy(m, j, u, e)
g:
	v = *(*int32)(unsafe.Add(a, uint32(d)+32))
	n = v + -1
	o = j
	goto e
}
func Fn3798(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, f, g, c, d, e, h, j, k, l, i, n int32
	var o, p, q, r, s, t, u int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != -2147483646 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	o = *(*int64)(unsafe.Add(a, uint32(l1)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = o
	p = *(*int64)(unsafe.Add(a, uint32(l1)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = p
	q = *(*int64)(unsafe.Add(a, uint32(l1)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = q
	r = *(*int64)(unsafe.Add(a, uint32(l1)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = r
a:
	return
d:
	f = l1 + 8
	if 2147483649 < uint32(b) {
		goto e
	}
	g = 4
f:
	switch g {
	default:
		c = f
	case 1, 2, 3:
		goto g
	case 4:
		goto h
	}
b:
	if l3 != 0 {
		goto i
	}
	e = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0))) = 3
	s = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+56)) = s
	t = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = t
	u = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = u
	if 2147483649 < uint32(b) {
		goto a
	}
	if b < 0 {
		goto j
	}
	h = 2
k:
	switch h {
	case 0:
		goto a
	case 1:
		goto l
	default:
	}
	if b == 0 {
		goto m
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.Env.Free(m, j)
	a = m.M
m:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if k == 0 {
		goto a
	}
	i = l1 + 16
n:
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	m.Env.Free(m, n)
	a = m.M
	return
g:
	c = l1 + 4
	goto b
h:
	c = l1 + 28
	goto b
e:
	g = b + 2147483646
	goto f
o:
	Fn194(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = m.Env.Malloc(m, l3)
	a = m.M
	if d == 0 {
		goto o
	}
	if l3 == 0 {
		e = d
		goto c
	}
	base.MemoryCopy(m, d, l2, l3)
	e = d
	goto c
l:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if l == 0 {
		goto a
	}
	i = f
	goto n
j:
	h = b ^ -2147483648
	goto k
}
func Fn3891(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, g, o, p, h, d, q, e, A, c, i, r, s int32
	var B, t, j, u, k, C, D, E, F, l, G, n, H, I, v, J int32
	var f, K, L int32
	var w, N, O int64
	_ = I
	x = m.G0
	b = x - 32
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != -1 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = *(*int32)(unsafe.Add(a, uint32(z)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	h = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if h&1 == g {
		goto d
	}
	d = int32(uint32(h) >> 1)
	if d == 0 {
		n = g
		goto a
	}
	q = 16
	e = b + q
	A = m.G0
	c = A - q
	m.G0 = c
	i = d + 0
	if uint32(d) <= uint32(i) {
		goto e
	}
	r = 0
	Fn257(m, r, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 0
	N = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = J
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = N
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f != 0 {
		goto f
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l1))) = w
	goto b
d:
	H = m.G1
	I = Fn306(m, b+16, H+595600, p, h)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n + d
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d == 0 {
		n = l
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+20))
	base.MemoryCopy(m, G+l, p, d)
	n = l
	goto a
e:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	B = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = s << 1
	if uint32(i) < uint32(t) {
		goto h
	}
	j = i
i:
	u = 8
	if uint32(u) < uint32(j) {
		goto j
	}
	k = u
k:
	Fn3856(m, c+4, s, B, k)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if C != 1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, D, E)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = t
	goto i
j:
	k = j
	goto k
l:
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = F
	m.G0 = c + 16
	goto g
f:
	K = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = K
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f))) = O
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = L + 595960
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	m.G0 = b + 32
	return
}
func Fn3936(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, V, c, W, X, Y, y, q, z, Z, n, A, e, B, C, r int32
	var s, f, t, u, b, v, D, E, o, F, w, x, G, H, aa, I int32
	var d, J, K, L, ab, N, ac, O, P, g, Q, ad, ae, af, R, S int32
	var T, ag, ah, h, i, p, ai, aj, ak, al, U, j, k int32
	l = 0
	V = m.G0
	c = V - 16
	m.G0 = c
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if W == l {
		goto d
	}
	j = l
	k = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 16
	return
d:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+36)))
	if X != 0 {
		goto e
	}
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+36)) = uint8(Y)
	Fn3936(m, c+8, l1)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y == 0 {
		z = l
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		j = y
		k = q
		goto a
	}
	z = q
f:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+37)))
	if Z == 1 {
		j = 0
		k = z
		goto a
	}
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if uint32(A) < uint32(e) {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	C = l1 + 20
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	s = r + -1
	f = n + e
	t = A
g:
	if uint32(B) < uint32(t) {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(C+s))))
	b = t - e
	v = (f+3)&-4 - f
	if uint32(b) < uint32(v) {
		o = b
		F = b
		goto h
	}
	D = (b - v) & 7
	E = b - D
	if uint32(b) < uint32(D) {
		goto i
	}
	o = E
	F = v
h:
	w = b - o
	x = b + f + -1
j:
	if w == 0 {
		goto k
	}
	G = -1
	H = w + G
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aa != u&255 {
		w = H
		x = x + G
		goto j
	}
	R = H + o
l:
	S = R
	T = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	*(*int32)(unsafe.Add(a, uint32(c))) = T
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if ag != 1 {
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+4))
	h = ah + e
	if uint32(h) < uint32(s) {
		goto c
	}
	i = h - s
	p = i + r
	if uint32(p) < uint32(i) {
		goto c
	}
	if uint32(B) < uint32(p) {
		goto c
	}
	ai = m.Env.Memcmp(m, n+i, C, r)
	a = m.M
	if ai != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = i
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = i
	j = n + p
	k = aj - p
	goto a
b:
	ak = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+37)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	j = n + U
	k = al - U
	goto a
o:
	af = m.G1
	Fn241(m, 0, d, b, af+522148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ae = m.G1
	Fn241(m, E, b, b, ae+522164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = u & 255 * 16843009
	d = o
p:
	if uint32(d) <= uint32(F) {
		goto q
	}
	J = -8
	K = 16843008
	L = f + d
	ab = *(*int32)(unsafe.Add(a, uint32(L+J)))
	N = ab ^ I
	ac = *(*int32)(unsafe.Add(a, uint32(L+-4)))
	O = ac ^ I
	P = -2139062144
	if (K-N|N)&(K-O|O)&P == P {
		d = d + J
		goto p
	}
q:
	if uint32(b) < uint32(d) {
		goto o
	}
	g = d
r:
	if g == 0 {
		S = g
		T = 0
		goto m
	}
	Q = g + -1
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(f+-1+g))))
	if ad == u&255 {
		R = Q
		goto l
	}
	g = Q
	goto r
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = h
	if uint32(e) <= uint32(h) {
		t = h
		goto g
	}
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = e
	goto b
}
