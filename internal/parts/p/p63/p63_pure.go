//go:build !arm64 && !amd64

package p63

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p62"
	"unsafe"
)

func Fn161(m *base.Module) {
	var a int32
	a = m.G1
	base.MemoryFill(m, 604376+a, int32(0), int32(657))
	return
}
func Fn162(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn164(m, l0, a+0)
	return b
}
func Fn213(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b != 0 {
		e = m.G1
		f = Fn439(m, l1, e+86089, 4)
		a = m.M
		return f
	}
	c = m.G1
	d = Fn439(m, l1, c+86084, 5)
	a = m.M
	return d
}
func Fn247(m *base.Module, l0 int32) {
	var a int32
	a = m.G1
	Fn217(m, a+76355, 87, l0)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn260(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.G2
	b = Fn164(m, l0, a+35)
	return b
}
func Fn285(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.Env.PyLong_FromLong(m, l0)
	if a == 0 {
		b = m.G1
		Fn167(m, b+525588)
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return a
	}
}
func Fn296(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var c, d, a int32
	c = 1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l1<<(uint(c)%32) | c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(c)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2772(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn307(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d int32
	e = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	if 0 < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		return
	}
	Fn224(m, b)
	a = m.M
	return
}
func Fn323(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	if l0 == 0 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = Fn439(m, l1, b, c)
	a = m.M
	return d
}
func Fn352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	switch l0 + 1 {
	case 0:
		goto b
	case 1:
		goto a
	default:
	}
	m.Env.Free(m, l1)
	a = m.M
a:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
		goto a
	}
	c = b + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if c != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	return
}
func Fn355(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = m.Env.PyUnicode_FromStringAndSize(m, b, d)
	a = m.M
	if c == 0 {
		f = m.G1
		Fn167(m, f+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)))
		if e == 0 {
		} else {
			m.Env.Free(m, b)
			a = m.M
		}
		return c
	}
}
func Fn357(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.Env.PyUnicode_FromStringAndSize(m, l0, l1)
	if a == 0 {
		b = m.G1
		Fn167(m, b+525588)
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return a
	}
}
func Fn359(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, c, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = m.Env.PyUnicode_FromStringAndSize(m, b, d)
	a = m.M
	if c == 0 {
		f = m.G1
		Fn167(m, f+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if e < 1 {
		} else {
			m.Env.Free(m, b)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		return
	}
}
func Fn402(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d int32
	e = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	if 0 < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		return
	}
	Fn224(m, b)
	a = m.M
	return
}
func Fn409(m *base.Module, l0 float64) int32 {
	var a, b int32
	a = m.Env.PyFloat_FromDouble(m, l0)
	if a == 0 {
		b = m.G1
		Fn167(m, b+525588)
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return a
	}
}
func Fn418(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn439(m, l1, b, c)
	a = m.M
	return d
}
func Fn424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = Fn439(m, l1, c, d)
	a = m.M
	return e
}
func Fn427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = Fn439(m, l1, b, c)
	a = m.M
	return d
}
func Fn444(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, b+476776, 5)
	a = m.M
	return f
}
func Fn445(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn259(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var n, c, o, f, p, a, q, d, g, r, h, i, s int32
	var e, j, k, l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	o = m.G1
	f = o + 595240
	p = m.G0
	a = p - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = q + 76398
	if l2 == 0 {
		h = m.G2
		k = 32
		l = base.I64_extend_i32_u(h+28) << (uint(k) % 64)
		i = 8
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = l | base.I64_extend_i32_u(a+i)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = l | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(h+i)<<(uint(k)%64) | base.I64_extend_i32_u(a+16)
		s = m.G1
		Fn217(m, s+2585, a+32, l4)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l3
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
		d = m.G2
		e = 32
		j = base.I64_extend_i32_u(d+28) << (uint(e) % 64)
		g = 8
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = j | base.I64_extend_i32_u(a+g)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = j | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(d+74)<<(uint(e)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(d+g)<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
		r = m.G1
		Fn217(m, r+2640, a+32, l4)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, f, g, h int32
	var e float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = b & 2097152
	e = *(*float64)(unsafe.Add(a, uint32(l0)))
	if b&268435456 != 0 {
		g = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
		h = Fn1014(m, l1, e, base.B2i32(c != 0), g)
		a = m.M
		return h
	}
	d = 0
	f = Fn809(m, l1, e, base.B2i32(c != d), d)
	a = m.M
	return f
}
func Fn483(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 2 {
	} else {
		Fn440(m, l0)
		a = m.M
	}
	return
}
func Fn493(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn489(m, l0)
		a = m.M
	}
	return
}
func Fn501(m *base.Module, l0 int32) {
	a := m.M
	var c, d, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		m.Env.Free(m, d)
		a = m.M
	}
	if l0 == -1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
		if b != 1 {
		} else {
			m.Env.Free(m, l0)
			a = m.M
		}
	}
	return
}
func Fn505(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			*(*int32)(unsafe.Add(a, uint32(f))) = g + -1
			if g != 1 {
			} else {
				Fn489(m, b)
				a = m.M
			}
			h = e + -1
			if h != 0 {
				e = h
				b = b + 4
				continue
			}
			break
			break
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn506(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		if c != 1 {
		} else {
			Fn489(m, l0)
			a = m.M
		}
	}
	return
}
func Fn507(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	Fn494(m, l0+48)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		m.Env.Free(m, c)
		a = m.M
	}
	Fn495(m, l0)
	a = m.M
	return
}
func Fn536(m *base.Module, l0 int64) int32 {
	var a, b int32
	a = m.Env.PyLong_FromLongLong(m, l0)
	if a == 0 {
		b = m.G1
		Fn167(m, b+525588)
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return a
	}
}
func Fn544(m *base.Module) int32 {
	var a, b int32
	a = m.Env.PyDict_New(m)
	if a == 0 {
		b = m.G1
		Fn167(m, b+525588)
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return a
	}
}
func Fn552(m *base.Module, l0 int32) {
	b := m.M
	var c, d, a, e int32
	c = m.G1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 41
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 69374
	e = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2772(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn578(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, b, h, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = m.T0[g].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn595(m *base.Module, l0 int32) {
	b := m.M
	var c, d, a, e int32
	c = m.G1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 145
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 206209
	e = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2772(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn630(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, h, i, p, b, d, j, k, q, l, n, e, f, r, s int32
	var t, u, v, g, w int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(o-c) {
		g = c
		goto a
	}
	h = 4
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	d = h + c
	if uint32(h) <= uint32(d) {
		goto b
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g + 4
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(w+g))) = 1819047278
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = v
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = 8
	n = k << 1
	if uint32(d) < uint32(n) {
		goto d
	}
	e = d
e:
	if uint32(e) < uint32(l) {
		goto f
	}
	f = e
g:
	Fn259(m, b+4, k, q, f, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = n
	goto e
f:
	f = l
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	m.G0 = b + 16
	goto c
}
func Fn653(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a int32
	if l3 != 0 {
		a = m.Env.Malloc(m, l3)
		if a == 0 {
			Fn194(m, 1, l3)
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if l3 == 0 {
			} else {
				base.MemoryCopy(m, a, l2, l3)
			}
			Fn647(m, l0, l1, a, l3)
			m.Env.Free(m, a)
			return
		}
	} else {
		Fn647(m, l0, l1, 1, 0)
		return
	}
}
func Fn655(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b int32
	if l2 != 0 {
		b = m.Env.Malloc(m, l2)
		a = m.M
		if b == 0 {
			Fn194(m, 1, l2)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			*(*int32)(unsafe.Add(a, uint32(l0))) = l2
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, b, l1, l2)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
}
func Fn683(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a int32
	if l3 != 0 {
		a = m.Env.Malloc(m, l3)
		if a == 0 {
			Fn194(m, 1, l3)
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if l3 == 0 {
			} else {
				base.MemoryCopy(m, a, l2, l3)
			}
			Fn676(m, l0, l1, a, l3)
			m.Env.Free(m, a)
			return
		}
	} else {
		Fn676(m, l0, l1, 1, 0)
		return
	}
}
func Fn686(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d int32
	e = m.G1
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	if 0 < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
		return
	}
	Fn224(m, b)
	a = m.M
	return
}
func Fn694(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, h, i, p, b, d, j, k, q, l, n, e, f, r, s int32
	var t, u, v, g, w int32
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(o-c) {
		g = c
		goto a
	}
	h = 4
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	d = h + c
	if uint32(h) <= uint32(d) {
		goto b
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = g + 4
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(w+g))) = 1819047278
	return
c:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = v
	goto a
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = 8
	n = k << 1
	if uint32(d) < uint32(n) {
		goto d
	}
	e = d
e:
	if uint32(e) < uint32(l) {
		goto f
	}
	f = e
g:
	Fn259(m, b+4, k, q, f, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	e = n
	goto e
f:
	f = l
	goto g
h:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u
	m.G0 = b + 16
	goto c
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a int32
	if l3 != 0 {
		a = m.Env.Malloc(m, l3)
		if a == 0 {
			Fn194(m, 1, l3)
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if l3 == 0 {
			} else {
				base.MemoryCopy(m, a, l2, l3)
			}
			Fn718(m, l0, l1, a, l3)
			m.Env.Free(m, a)
			return
		}
	} else {
		Fn718(m, l0, l1, 1, 0)
		return
	}
}
func Fn743(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	var a int32
	if l3 != 0 {
		a = m.Env.Malloc(m, l3)
		if a == 0 {
			Fn194(m, 1, l3)
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if l3 == 0 {
			} else {
				base.MemoryCopy(m, a, l2, l3)
			}
			Fn745(m, l0, l1, a, l3)
			m.Env.Free(m, a)
			return
		}
	} else {
		Fn745(m, l0, l1, 1, 0)
		return
	}
}
func Fn753(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i int32
	var j int64
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = m.G2
	j = int64(*(*uint32)(unsafe.Add(a, uint32(l0))))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(e+33)<<32 | j
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = Fn306(m, g, h, f+3861, b+8)
	a = m.M
	m.G0 = b + c
	return i
}
func Fn768(m *base.Module, l0 int32) {
	b := m.M
	var d, c, e, f, g, a, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = m.G2
	*(*int64)(unsafe.Add(b, uint32(c))) = base.I64_extend_i32_u(e+69)<<32 | base.I64_extend_i32_u(c+15)
	f = m.G1
	g = m.G0
	a = g - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = f + 3861
	h = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(h)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2772(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn782(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	m.Env.PyEval_RestoreThread(m, l1)
	a = m.M
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[0]))) = l0
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[1]))))
	if c == 0 {
	} else {
		Fn186(m)
		a = m.M
	}
	return
}
func Fn783(m *base.Module, l0 int32) {
	b := m.M
	var q, c, d, g, h, i, r, a, s, e, j, t, k, l, u int32
	var f, n, o, p int64
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d + 493808
	g = d + 493792
	h = d + 54338
	i = d + 500000
	r = m.G0
	a = r - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = s + 76398
	if h == 0 {
		k = m.G2
		o = 32
		p = base.I64_extend_i32_u(k+28) << (uint(o) % 64)
		l = 8
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = p | base.I64_extend_i32_u(a+l)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = p | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(k+l)<<(uint(o)%64) | base.I64_extend_i32_u(a+16)
		u = m.G1
		Fn217(m, u+2585, a+32, i)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = 113
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = h
		e = m.G2
		f = 32
		n = base.I64_extend_i32_u(e+28) << (uint(f) % 64)
		j = 8
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = n | base.I64_extend_i32_u(a+j)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = n | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(e+74)<<(uint(f)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(e+j)<<(uint(f)%64) | base.I64_extend_i32_u(a+16)
		t = m.G1
		Fn217(m, t+2640, a+32, i)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn785(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn786(m, c, d, e, f)
	a = m.M
	return g
}
func Fn790(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, p, d, j, q, c, f, k, l, r, n, o, g, h, s, t int32
	var u, v, w, e, x, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(l2) <= uint32(p-d) {
		goto c
	}
	j = 1
	q = m.G0
	c = q - 16
	m.G0 = c
	f = l2 + d
	if uint32(l2) <= uint32(f) {
		goto d
	}
	k = 0
	Fn257(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + l2
	return 0
b:
	if l2 == 0 {
		i = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	base.MemoryCopy(m, x+e, l1, l2)
	i = e
	goto a
c:
	if l2 == 0 {
		i = d
		goto a
	}
	e = d
	goto b
e:
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = w
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = 8
	o = l << 1
	if uint32(f) < uint32(o) {
		goto f
	}
	g = f
g:
	if uint32(g) < uint32(n) {
		goto h
	}
	h = g
i:
	Fn259(m, c+4, l, r, h, j, j)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = o
	goto g
h:
	h = n
	goto i
j:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	m.G0 = c + 16
	goto e
}
func Fn812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = *(*int32)(unsafe.Add(a, uint32(b+597184+c<<2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+490112+c))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, e, f)
	a = m.M
	return i
}
func Fn832(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = m.Env.PyByteArray_AsString(m, b)
	a = m.M
	e = m.Env.PyByteArray_Size(m, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn741(m, l0, g, d, e, h)
	a = m.M
	return
}
func Fn864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn858(m, b, l1)
	a = m.M
	return c
}
func Fn895(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if d == 3 {
		i = Fn858(m, b+8, l1)
		a = m.M
		return i
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = Fn786(m, e+40340, 3, f, g)
	a = m.M
	return h
}
func Fn899(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn786(m, c, d, e, f)
	a = m.M
	return g
}
func Fn906(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, b, g, h, i, d, e, j, k, l int32
	f = m.G1
	c = 3
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if g == c {
		h = *(*int32)(unsafe.Add(a, uint32(b)+16))
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = i
		e = h
	} else {
		d = f + 40340
		e = c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = Fn786(m, d, e, j, k)
	a = m.M
	return l
}
func Fn907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b != 0 {
		e = m.G1
		f = Fn439(m, l1, e+86089, 4)
		a = m.M
		return f
	}
	c = m.G1
	d = Fn439(m, l1, c+86084, 5)
	a = m.M
	return d
}
func Fn923(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn499(m, b)
	a = m.M
	m.Env.Free(m, b)
	a = m.M
	return
}
func Fn932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if c != 0 {
		f = m.G1
		g = Fn439(m, l1, f+86089, 4)
		a = m.M
		return g
	}
	d = m.G1
	e = Fn439(m, l1, d+86084, 5)
	a = m.M
	return e
}
func Fn934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i, j int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(b+597344+c<<2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b+490152+c))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	return j
}
func Fn948(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = *(*int32)(unsafe.Add(a, uint32(b+597504+c<<2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+490204+c))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, e, f)
	a = m.M
	return i
}
func Fn952(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = Fn786(m, b, c, d, e)
	a = m.M
	return f
}
func Fn959(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	if 0 < f {
		goto b
	}
	Fn224(m, b)
	a = m.M
	return
a:
	return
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
	goto a
}
func Fn961(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = *(*int32)(unsafe.Add(a, uint32(b+597516+c<<2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+490208+c))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, e, f)
	a = m.M
	return i
}
func Fn983(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	if 0 < f {
		goto b
	}
	Fn224(m, b)
	a = m.M
	return
a:
	return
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
	goto a
}
func Fn984(m *base.Module, l0 int32) {
	a := m.M
	var b, c, e, d, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 0 {
		goto b
	}
	c = 1
c:
	switch c {
	case 0, 2:
		goto a
	case 1:
		goto d
	default:
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto a
	}
	d = l0 + 8
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	m.Env.Free(m, f)
	a = m.M
a:
	return
d:
	if b == 0 {
		goto a
	}
	d = l0 + 4
	goto e
b:
	c = b ^ -2147483648
	goto c
}
func Fn985(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0])))
	if 0 < f {
		goto b
	}
	Fn224(m, b)
	a = m.M
	return
a:
	return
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
	goto a
}
func Fn993(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = Fn439(m, l1, a+86039, 45)
	return b
}
func Fn1011(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn759(m, b, l1)
	a = m.M
	return c
}
func Fn1012(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, g, h, i int32
	var e float64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	c = b & 2097152
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*float64)(unsafe.Add(a, uint32(f)))
	if b&268435456 != 0 {
		h = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+14)))
		i = Fn1014(m, l1, e, base.B2i32(c != 0), h)
		a = m.M
		return i
	}
	d = 0
	g = Fn809(m, l1, e, base.B2i32(c != d), d)
	a = m.M
	return g
}
func Fn1022(m *base.Module, l0 int32) int32 {
	var a int32
	_ = a
	a = Fn1023(m, l0)
	return 1
}
func Fn1054(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		base.MemoryCopy(m, a+8, l0, int32(104))
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1107(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn1132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = Fn439(m, l1, c, d)
	a = m.M
	return e
}
func Fn1142(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 46
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1144(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 12
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1145(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 42
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1155(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = Fn786(m, b, c, d, e)
	a = m.M
	return f
}
func Fn1156(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 31
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1157(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 30
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1158(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 29
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1160(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 525
		*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1161(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 269
		*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1162(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 13
		*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1163(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 11
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1164(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 10
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1165(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 521
		*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1166(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 265
		*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1167(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 9
		*(*uint16)(unsafe.Add(b, uint32(a)+8)) = uint16(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1168(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 8
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1169(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 7
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1170(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 5
		*(*uint8)(unsafe.Add(b, uint32(a)+8)) = uint8(c)
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1223(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = m.Env.PyByteArray_AsString(m, b)
	a = m.M
	e = m.Env.PyByteArray_Size(m, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn713(m, l0, g, d, e, h)
	a = m.M
	return
}
func Fn1232(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = m.Env.PyByteArray_AsString(m, b)
	a = m.M
	e = m.Env.PyByteArray_Size(m, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn681(m, l0, g, d, e, h)
	a = m.M
	return
}
func Fn1239(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = m.Env.PyByteArray_AsString(m, b)
	a = m.M
	e = m.Env.PyByteArray_Size(m, b)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn651(m, l0, g, d, e, h)
	a = m.M
	return
}
func Fn1250(m *base.Module, l0 int32) int32 {
	var a int32
	_ = a
	a = Fn1251(m, l0)
	return 1
}
func Fn1274(m *base.Module, l0 int32) {
	b := m.M
	var c, d, a, e int32
	c = m.G1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 51
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 203691
	e = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2772(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	if l2 != 0 {
		goto b
	}
	c = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	return
c:
	Fn194(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	b = m.Env.Malloc(m, l2)
	a = m.M
	if b == 0 {
		goto c
	}
	if l2 == 0 {
		c = b
		goto a
	}
	base.MemoryCopy(m, b, l1, l2)
	c = b
	goto a
}
func Fn1300(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, e, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		d = b
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
		e = *(*int32)(unsafe.Add(a, uint32(l1)+48))
		d = e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	return
}
func Fn1305(m *base.Module, l0 int32) {
	a := m.M
	var d, e, b, c int32
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[0])))
	if 0 < e {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < b {
		} else {
			c = b + -1
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			if c != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, l0)
				a = m.M
			}
		}
		return
	}
	Fn224(m, l0)
	a = m.M
	return
}
func Fn1309(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f, g, h, i int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = m.G2
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(e+33)<<32 | base.I64_extend_i32_u(l0)
	f = m.G1
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = Fn306(m, g, h, f+3861, a+8)
	b = m.M
	m.G0 = a + c
	return i
}
func Fn1316(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 6
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 43181
	return
}
func Fn1318(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 6
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 326856
	return
}
func Fn1320(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 5
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 43190
	return
}
func Fn1325(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 43187
	return
}
func Fn1327(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 3
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 43195
	return
}
func Fn1331(m *base.Module, l0 int32) int32 {
	var a int32
	_ = a
	a = Fn1332(m, l0)
	return 1
}
func Fn1377(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn1374(m, l0)
		a = m.M
	}
	return
}
func Fn1391(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, g, h int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if uint32(c) < 2 {
		goto a
	}
	switch c + -2 {
	default:
	case 1:
		goto b
	}
	d = m.G1
	e = m.G0
	b = e - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d + 474617
	f = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d + 595524
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.Env.Free(m, h)
	a = m.M
	goto a
}
func Fn1397(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	Fn1412(m, l0+24)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.Env.Free(m, e)
		a = m.M
	}
	return
}
func Fn1411(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		if c != 1 {
		} else {
			Fn1374(m, l0)
			a = m.M
		}
	}
	return
}
func Fn1416(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	if l0 == -1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
		if b != 1 {
		} else {
			if uint32(l1+11) < 4 {
			} else {
				m.Env.Free(m, l0)
				a = m.M
			}
		}
	}
	return
}
func Fn1419(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	Fn3296(m, l0+8)
	a = m.M
	if l0 == -1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
		if b != 1 {
		} else {
			m.Env.Free(m, l0)
			a = m.M
		}
	}
	return
}
func Fn1459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, b+62557, 13)
	a = m.M
	return f
}
func Fn1467(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, b+62748, 17)
	a = m.M
	return f
}
func Fn1472(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, b+62471, 12)
	a = m.M
	return f
}
func Fn1482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, b+62731, 17)
	a = m.M
	return f
}
func Fn1498(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f, g, h, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if d == 3 {
		i = Fn1432(m, b+8, l1)
		a = m.M
		return i
	}
	e = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = Fn786(m, e+40340, 3, f, g)
	a = m.M
	return h
}
func Fn1499(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, b, h, i, j, d, e, k, l, n int32
	f = m.G1
	c = 3
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(g+8)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if h == c {
		i = *(*int32)(unsafe.Add(a, uint32(b)+16))
		j = *(*int32)(unsafe.Add(a, uint32(b)+12))
		d = j
		e = i
	} else {
		d = f + 40340
		e = c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = Fn786(m, d, e, k, l)
	a = m.M
	return n
}
func Fn1504(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b <= 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn1510(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn1432(m, b, l1)
	a = m.M
	return c
}
func Fn1525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = *(*int32)(unsafe.Add(a, uint32(b+597544+c<<2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+490216+c))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, e, f)
	a = m.M
	return i
}
func Fn1526(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = *(*int32)(unsafe.Add(a, uint32(b+597556+c<<2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+490220+c))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, e, f)
	a = m.M
	return i
}
func Fn1528(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = *(*int32)(unsafe.Add(a, uint32(b+597568+c<<2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+490224+c))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, e, f)
	a = m.M
	return i
}
func Fn1532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, e, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		d = c + 63706
	} else {
		d = c + 63699
	}
	if b != 0 {
		e = 17
	} else {
		e = 7
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, d, e)
	a = m.M
	return i
}
func Fn1541(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, e, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		d = c + 476776
	} else {
		d = c + 67118
	}
	if b != 0 {
		e = 5
	} else {
		e = 8
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, d, e)
	a = m.M
	return i
}
func Fn1542(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i, j int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(b+597592+c<<2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b+490232+c))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	return j
}
func Fn1571(m *base.Module, l0 int32) {
	b := m.M
	var c, a, d int32
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	if c == 0 {
	} else {
		a = *(*int32)(unsafe.Add(b, uint32(l0)+4))
		if a == 0 {
		} else {
			d = a << 4
			if d+a == -25 {
			} else {
				m.Env.Free(m, c-d+-16)
				b = m.M
			}
		}
	}
	return
}
func Fn1588(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b <= 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn1596(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = *(*int32)(unsafe.Add(a, uint32(b+597676+c<<2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+490260+c))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, e, f)
	a = m.M
	return i
}
func Fn1611(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == -2 {
	} else {
		Fn1408(m, l0)
		a = m.M
	}
	return
}
func Fn1616(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, e, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		d = c + 65490
	} else {
		d = c + 65485
	}
	if b != 0 {
		e = 11
	} else {
		e = 5
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, d, e)
	a = m.M
	return i
}
func Fn1680(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var e, c, a, f, d, g int32
	e = m.G0
	c = 16
	a = e - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l2
	*(*int32)(unsafe.Add(b, uint32(a))) = l1
	f = m.G2
	d = 8
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(f+d)<<32 | base.I64_extend_i32_u(a)
	g = m.G1
	Fn975(m, l0, g+33897, a+d)
	b = m.M
	m.G0 = a + c
	return
}
func Fn1681(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = m.Env.Malloc(m, int32(8))
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 52
		c = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(c)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(c)
		d = m.G1
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 54117
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 493600
		return
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1694(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f, g, h, i int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = m.G2
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(e+33)<<32 | base.I64_extend_i32_u(l0)
	f = m.G1
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = Fn306(m, g, h, f+33891, a+8)
	b = m.M
	m.G0 = a + c
	return i
}
func Fn1708(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e, f int32
	b = m.Env.Malloc(m, int32(5))
	a = m.M
	if b != 0 {
		c = 5
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		d = m.G1
		e = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[2]))))
		*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(e)
		f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[3])))
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		return
	}
	Fn194(m, 1, 5)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1759(m *base.Module) {
	b := m.M
	var c, d, a, e int32
	c = m.G1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 93
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 475254
	e = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 595764
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2772(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1760(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 66
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1761(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 66
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1771(m *base.Module) int32 {
	b := m.M
	var a int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 52
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1776(m *base.Module) int32 {
	b := m.M
	var a int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 42
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1801(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	if l0 < 0 {
		goto b
	}
	b = 2
c:
	switch b {
	case 0, 1:
		goto a
	case 2:
		goto d
	default:
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
a:
	return
d:
	if l0 == 0 {
		goto a
	}
	m.Env.Free(m, l1)
	a = m.M
	return
b:
	b = l0 ^ -2147483648
	goto c
}
func Fn1804(m *base.Module) int32 {
	b := m.M
	var a int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 37
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1805(m *base.Module) int32 {
	b := m.M
	var a int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 29
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1811(m *base.Module, l0 int32) {
	a := m.M
	var e, b, c, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e != -1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
		goto a
	}
	d = c + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d == 0 {
		m.Env.X_Py_Dealloc(m, b)
		a = m.M
		return
	}
a:
	return
b:
	Fn1261(m, l0)
	a = m.M
	goto a
}
func Fn1812(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 16
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1813(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 16
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1817(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 1
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 14
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1818(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 0
		*(*uint8)(unsafe.Add(b, uint32(a)+12)) = uint8(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 14
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1830(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 1
		*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 12
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1831(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(112))
	b = m.M
	if a != 0 {
		c = 0
		*(*uint16)(unsafe.Add(b, uint32(a)+12)) = uint16(c)
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = 12
		*(*int64)(unsafe.Add(b, uint32(a))) = 4294967297
		return a
	}
	Fn2748(m, 112, 8)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, D, b, d, f, e, l, n, E, o, p, g, q, r, s, t int32
	var u, F, G, v, h, c, w, H, x, y, z, I, i, j, A, J int32
	var K, k, B, L int32
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = m.G0
	b = D - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(C)))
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
	E = m.G1
	o = E + 489912
	p = 10000
	g = base.I32_div_u_s(e, p)
	q = e - g*p
	r = 65535
	s = 100
	t = base.I32_div_u_s(q&r, s)
	u = 1
	F = int32(*(*uint16)(unsafe.Add(a, uint32(o+t<<(uint(u)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l+n))) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32(o+(q-t*s)&r<<(uint(u)%32)))))
	*(*uint16)(unsafe.Add(a, uint32(l+-2))) = uint16(G)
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
	J = m.G1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+489912+i<<1)+1)))
	*(*uint8)(unsafe.Add(a, uint32(b+6+A))) = uint8(K)
	k = A
f:
	B = 1
	L = Fn789(m, l1, B, B, 0, b+6+k, 10-k)
	a = m.M
	m.G0 = b + 16
	return L
c:
	w = h + -2
	H = m.G1
	x = 65535
	y = 100
	z = base.I32_div_u_s(c&x, y)
	I = int32(*(*uint16)(unsafe.Add(a, uint32(H+489912+(c-z*y)&x<<1))))
	*(*uint16)(unsafe.Add(a, uint32(b+6+w))) = uint16(I)
	i = z
	j = w
	goto d
}
func Fn1895(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, f, b, g, h int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = m.G15
	if c == d {
		f = m.G15
		b = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741824 <= b {
		} else {
			g = m.G15
			*(*int32)(unsafe.Add(a, uint32(g))) = b + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		h = m.G15
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1891(m, l0, e+8, l2, l3)
	a = m.M
	return
}
func Fn1961(m *base.Module, l0 int32) int32 {
	return l0 + 24
}
func Fn1964(m *base.Module, l0 int32) {
	a := m.M
	var f, g, c, b, h, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = m.T0[g].(func(*base.Module, int32) int32)(m, f)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn1991(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	b = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		return
	}
	c = m.G1
	Fn167(m, c+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	if l0 == -2 {
		goto b
	}
	if !(4294967293 < uint32(l0+-1)) {
		m.Env.Free(m, l1)
		a = m.M
		return
	}
a:
	return
b:
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < b {
		goto a
	}
	c = b + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if c != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto a
}
func Fn2005(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, c, d, b int32
	if l0&255 == 0 {
		goto b
	}
	a = m.Env.PyUnicode_FromStringAndSize(m, l1, l2)
	if a != 0 {
		b = a
		goto a
	}
	c = m.G1
	Fn167(m, c+525588)
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
b:
	d = Fn1970(m, l1, l2)
	b = d
	goto a
}
func Fn2007(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	if l2 != 0 {
		b = l2 << 2
		c = m.Env.Malloc(m, b)
		a = m.M
		if c == 0 {
			Fn194(m, 4, b)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
			*(*int32)(unsafe.Add(a, uint32(l0))) = l2
			if b == 0 {
			} else {
				base.MemoryCopy(m, c, l1, b)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
		return
	}
}
func Fn2008(m *base.Module, l0 int64) int32 {
	var a, b int32
	a = m.Env.PyLong_FromUnsignedLongLong(m, l0)
	if a == 0 {
		b = m.G1
		Fn167(m, b+525588)
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return a
	}
}
func Fn2068(m *base.Module, l0 int32) {
	b := m.M
	var c, d, a, e int32
	c = m.G1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 115
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 76658
	e = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2772(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2069(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+12)))
	if c != 0 {
		b = 1
	} else {
		b = -1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Fn1346(m, l0, b*d, b*e, f*b)
	a = m.M
	return
}
func Fn2072(m *base.Module, l0 int32, l1 int32) {
	var a int32
	if l1 == 0 {
	} else {
		a = l1 << 3
		if a+l1 == -17 {
		} else {
			m.Env.Free(m, l0-a+-8)
		}
	}
	return
}
func Fn2073(m *base.Module, l0 int32) int32 {
	var a, b int32
	a = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l0))
	if a != 0 {
		return a
	}
	b = m.G1
	Fn167(m, b+525588)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2093(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, h, f, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c + 20
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b+-4)))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				m.Env.Free(m, h)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 72
				continue
			}
			break
			break
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn2107(m *base.Module, l0 int32) int32 {
	var a int32
	a = Fn2108(m, l0)
	return a
}
func Fn2116(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+4))
	e = Fn439(m, l1, c, d)
	a = m.M
	return e
}
func Fn2117(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i int32
	c = l1
	if c&255 == 2 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(c)
a:
	return
b:
	f = m.G1
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G2
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(h+69)<<32 | base.I64_extend_i32_u(b+15)
	i = m.G1
	Fn217(m, i+3861, b, f+494608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2118(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, b, h, i int32
	c = l1
	if c&255 == 2 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e != 0 {
		goto b
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(c)
a:
	return
b:
	f = m.G1
	g = m.G0
	b = g - 16
	m.G0 = b
	h = m.G2
	*(*int64)(unsafe.Add(a, uint32(b))) = base.I64_extend_i32_u(h+69)<<32 | base.I64_extend_i32_u(b+15)
	i = m.G1
	Fn217(m, i+3861, b, f+494608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2122(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, d, e, b, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if c == -2147483648 {
		e = m.G15
		b = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741824 <= b {
		} else {
			f = m.G15
			*(*int32)(unsafe.Add(a, uint32(f))) = b + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		g = m.G15
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
		return
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	Fn1873(m, l0, d+8, l2, l3)
	a = m.M
	return
}
func Fn2199(m *base.Module, l0 int32, l1 int32) {
	var c, b, a int32
	c = m.G0
	b = 16
	a = c - b
	m.G0 = a
	Fn2183(m, a, l1)
	Fn2184(m, l0, a)
	m.G0 = a + b
	return
}
func Fn2254(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < c {
	} else {
		d = c + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		if d != 0 {
		} else {
			m.Env.X_Py_Dealloc(m, b)
			a = m.M
		}
	}
	return
}
func Fn2280(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var d, c, a, e, f, g, h, i int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	e = m.G2
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(e+168)<<32 | base.I64_extend_i32_u(l0+164)
	f = m.G1
	g = *(*int32)(unsafe.Add(b, uint32(l1)))
	h = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	i = Fn306(m, g, h, f+3861, a+8)
	b = m.M
	m.G0 = a + c
	return i
}
func Fn2288(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, h, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if d != 2 {
		goto b
	}
	e = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(e)
b:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if f == 0 {
		goto c
	}
	b = m.Env.PyUnicode_FromStringAndSize(m, l1, l2)
	a = m.M
	if b != 0 {
		c = b
		goto a
	}
	g = m.G1
	Fn167(m, g+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
c:
	h = Fn1970(m, l1, l2)
	a = m.M
	c = h
	goto a
}
func Fn2363(m *base.Module) {
	b := m.M
	var c, d, a, e int32
	c = m.G1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 97
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 76715
	e = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 518596
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2772(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2401(m *base.Module, l0 int32) int32 {
	return l0 + 28
}
func Fn2523(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d int32
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l0 != 0 {
		goto c
	}
	if 1073741823 < a {
		goto a
	}
	c = a + -1
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c == 0 {
		goto b
	}
a:
	return
b:
	m.Env.X_Py_Dealloc(m, l1)
	b = m.M
	goto a
c:
	if 1073741823 < a {
		goto a
	}
	d = a + -1
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if d != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2527(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a, c, d int32
	if l0 == 2 {
		goto a
	}
	a = *(*int32)(unsafe.Add(b, uint32(l1)))
	if l0 != 0 {
		goto c
	}
	if 1073741823 < a {
		goto a
	}
	c = a + -1
	*(*int32)(unsafe.Add(b, uint32(l1))) = c
	if c == 0 {
		goto b
	}
a:
	return
b:
	m.Env.X_Py_Dealloc(m, l1)
	b = m.M
	goto a
c:
	if 1073741823 < a {
		goto a
	}
	d = a + -1
	*(*int32)(unsafe.Add(b, uint32(l1))) = d
	if d != 0 {
		goto a
	}
	goto b
	goto b
}
func Fn2548(m *base.Module, l0 int32, l1 int32) {
	c := m.M
	var j, d, f, g, k, e, h, l, n, o, p, q, r, s, t, u int32
	var v, w, x, y, z, A, B, C, D, E, F, G, H, I, J, K int32
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, a, b, bj, bk, i, bl int32
	j = m.G0
	d = j - 16
	m.G0 = d
	f = d + 8
	g = *(*int32)(unsafe.Add(c, uint32(l1)+40))
	k = m.G1
	e = 37
	if g < 0 {
		h = g ^ -2147483648
	} else {
		h = 87
	}
	switch h {
	default:
		a = k + 44770
		b = e
	case 1:
		l = m.G1
		a = l + 44807
		b = 21
	case 2:
		n = m.G1
		a = n + 44828
		b = 47
	case 3:
		o = m.G1
		a = o + 44875
		b = 92
	case 4:
		p = m.G1
		a = p + 44967
		b = 43
	case 5:
		q = m.G1
		a = q + 45010
		b = 51
	case 6:
		r = m.G1
		a = r + 45061
		b = 14
	case 7:
		s = m.G1
		a = s + 45075
		b = 15
	case 8:
		t = m.G1
		a = t + 45090
		b = 18
	case 9:
		u = m.G1
		a = u + 45108
		b = 30
	case 10:
		v = m.G1
		a = v + 45138
		b = 22
	case 11:
		w = m.G1
		a = w + 45160
		b = 35
	case 12:
		x = m.G1
		a = x + 45195
		b = 62
	case 13:
		y = m.G1
		a = y + 45257
		b = 67
	case 14:
		z = m.G1
		a = z + 45324
		b = 59
	case 15:
		A = m.G1
		a = A + 45383
		b = 43
	case 16:
		B = m.G1
		a = B + 45426
		b = 72
	case 17:
		C = m.G1
		a = C + 45498
		b = 83
	case 18:
		D = m.G1
		a = D + 45581
		b = 20
	case 19:
		E = m.G1
		a = E + 45601
		b = 33
	case 20:
		F = m.G1
		a = F + 45634
		b = 45
	case 21:
		G = m.G1
		a = G + 45679
		b = 30
	case 22:
		H = m.G1
		a = H + 45709
		b = 42
	case 23:
		I = m.G1
		a = I + 45751
		b = 43
	case 24:
		J = m.G1
		a = J + 45794
		b = 31
	case 25:
		K = m.G1
		a = K + 45825
		b = 106
	case 26:
		L = m.G1
		a = L + 45931
		b = 105
	case 27:
		N = m.G1
		a = N + 46036
		b = 24
	case 28:
		O = m.G1
		a = O + 46060
		b = 43
	case 29:
		P = m.G1
		a = P + 46103
		b = 30
	case 30:
		Q = m.G1
		a = Q + 46133
		b = 76
	case 31:
		R = m.G1
		a = R + 46209
		b = 67
	case 32:
		S = m.G1
		a = S + 46276
		b = 66
	case 33:
		T = m.G1
		a = T + 46342
		b = 39
	case 34:
		U = m.G1
		a = U + 46381
		b = 43
	case 35, 61:
		V = m.G1
		a = V + 46424
		b = 26
	case 36:
		W = m.G1
		a = W + 46450
		b = 34
	case 37:
		X = m.G1
		a = X + 46484
		b = 34
	case 38:
		Y = m.G1
		a = Y + 46518
		b = 35
	case 39:
		Z = m.G1
		a = Z + 46553
		b = 31
	case 40:
		aa = m.G1
		a = aa + 46584
		b = 47
	case 41:
		ab = m.G1
		a = ab + 46631
		b = 28
	case 42:
		ac = m.G1
		a = ac + 46659
		b = 29
	case 43:
		ad = m.G1
		a = ad + 46688
		b = 29
	case 44:
		ae = m.G1
		a = ae + 46717
		b = 27
	case 45:
		af = m.G1
		a = af + 46744
		b = 28
	case 46:
		ag = m.G1
		a = ag + 46772
		b = 31
	case 47:
		ah = m.G1
		a = ah + 46803
		b = 58
	case 48:
		ai = m.G1
		a = ai + 46861
		b = 31
	case 49:
		aj = m.G1
		a = aj + 46892
		b = 69
	case 50:
		ak = m.G1
		a = ak + 46961
		b = 65
	case 51:
		al = m.G1
		a = al + 47026
		b = 68
	case 52:
		am = m.G1
		a = am + 47094
		b = 30
	case 53:
		an = m.G1
		a = an + 47124
		b = 66
	case 54:
		ao = m.G1
		a = ao + 47190
		b = 29
	case 55:
		ap = m.G1
		a = ap + 47219
		b = 60
	case 56:
		aq = m.G1
		a = aq + 47279
		b = 59
	case 57:
		ar = m.G1
		a = ar + 47338
		b = 49
	case 58:
		as = m.G1
		a = as + 47387
		b = 20
	case 59:
		at = m.G1
		a = at + 47407
		b = 25
	case 60:
		a = 1
		b = 0
	case 62:
		au = m.G1
		a = au + 47432
		b = 38
	case 63:
		av = m.G1
		a = av + 47470
		b = 38
	case 64:
		aw = m.G1
		a = aw + 47508
		b = 28
	case 65:
		ax = m.G1
		a = ax + 47536
		b = 62
	case 66:
		ay = m.G1
		a = ay + 47598
		b = 49
	case 67:
		az = m.G1
		a = az + 47647
		b = 71
	case 68:
		aA = m.G1
		a = aA + 47718
		b = 26
	case 69:
		aB = m.G1
		a = aB + 47744
		b = 28
	case 70:
		aC = m.G1
		a = aC + 47772
		b = 28
	case 71:
		aD = m.G1
		a = aD + 47800
		b = 47
	case 72:
		aE = m.G1
		a = aE + 47847
		b = 32
	case 73:
		aF = m.G1
		a = aF + 47879
		b = 41
	case 74:
		aG = m.G1
		a = aG + 47920
		b = 36
	case 75:
		aH = m.G1
		a = aH + 47956
		b = 49
	case 76:
		aI = m.G1
		a = aI + 48005
		b = 27
	case 77:
		aJ = m.G1
		a = aJ + 48032
		b = 29
	case 78:
		aK = m.G1
		a = aK + 48061
		b = 35
	case 79:
		aL = m.G1
		a = aL + 48096
		b = 31
	case 80:
		aM = m.G1
		a = aM + 48127
		b = 58
	case 81:
		aN = m.G1
		a = aN + 48185
		b = 33
	case 82:
		aO = m.G1
		a = aO + 48218
		b = 42
	case 83:
		aP = m.G1
		a = aP + 48260
		b = 33
	case 84:
		aQ = m.G1
		a = aQ + 48293
		b = 38
	case 85:
		aR = m.G1
		a = aR + 48331
		b = e
	case 86:
		aS = m.G1
		a = aS + 48368
		b = 24
	case 87:
		aT = m.G1
		a = aT + 48392
		b = 102
	case 88:
		aU = m.G1
		a = aU + 48494
		b = 57
	case 89:
		aV = m.G1
		a = aV + 48551
		b = 47
	case 90:
		aW = m.G1
		a = aW + 48598
		b = 25
	case 91:
		aX = m.G1
		a = aX + 48623
		b = 27
	case 92:
		aY = m.G1
		a = aY + 48650
		b = 38
	case 93:
		aZ = m.G1
		a = aZ + 48688
		b = 30
	case 94:
		a0 = m.G1
		a = a0 + 48718
		b = 41
	case 95:
		a1 = m.G1
		a = a1 + 48759
		b = 32
	case 96:
		a2 = m.G1
		a = a2 + 48791
		b = 35
	case 97:
		a3 = m.G1
		a = a3 + 48826
		b = 36
	case 98:
		a4 = m.G1
		a = a4 + 48862
		b = 47
	case 99:
		a5 = m.G1
		a = a5 + 48909
		b = 63
	case 100:
		a6 = m.G1
		a = a6 + 48972
		b = 39
	case 101:
		a7 = m.G1
		a = a7 + 49011
		b = 51
	case 102:
		a8 = m.G1
		a = a8 + 49062
		b = e
	case 103:
		a9 = m.G1
		a = a9 + 49099
		b = 40
	case 104:
		ba = m.G1
		a = ba + 49139
		b = 67
	case 105:
		bb = m.G1
		a = bb + 49206
		b = 31
	case 106:
		bc = m.G1
		a = bc + 49237
		b = 83
	case 107:
		bd = m.G1
		a = bd + 49320
		b = 86
	case 108:
		be = m.G1
		a = be + 49406
		b = 101
	case 109:
		bf = m.G1
		a = bf + 49507
		b = 69
	case 110:
		bg = m.G1
		a = bg + 49576
		b = 29
	case 111:
		bh = m.G1
		a = bh + 49605
		b = 162
	case 112:
		bi = m.G1
		a = bi + 49767
		b = 118
	}
	*(*int32)(unsafe.Add(c, uint32(f)+4)) = b
	*(*int32)(unsafe.Add(c, uint32(f))) = a
	bj = *(*int32)(unsafe.Add(c, uint32(d)+8))
	bk = *(*int32)(unsafe.Add(c, uint32(d)+12))
	i = m.Env.PyUnicode_FromStringAndSize(m, bj, bk)
	c = m.M
	if i != 0 {
		*(*int32)(unsafe.Add(c, uint32(l0))) = 0
		*(*int32)(unsafe.Add(c, uint32(l0)+4)) = i
		m.G0 = d + 16
		return
	}
	bl = m.G1
	Fn167(m, bl+525588)
	c = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2555(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b = m.Env.PyUnicode_FromStringAndSize(m, c, d)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		return
	}
	e = m.G1
	Fn167(m, e+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2556(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	b = m.Env.PyUnicode_FromStringAndSize(m, c, d)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		return
	}
	e = m.G1
	Fn167(m, e+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2592(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, n, e, o, b, p, q, r, s, t, u, v, f, w, c, x int32
	var y, z, A, B, C, D int32
	var g, i, j, h, k, l int64
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 1 {
		f = 0
		w = m.G0
		c = w - 32
		m.G0 = c
		if uint32(l1) < uint32(f) {
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
			z = m.G2
			k = base.I64_extend_i32_u(z+32) << 32
			*(*int64)(unsafe.Add(a, uint32(c)+24)) = k | base.I64_extend_i32_u(c+12)
			*(*int64)(unsafe.Add(a, uint32(c)+16)) = k | base.I64_extend_i32_u(c+8)
			A = m.G1
			Fn217(m, A+1824, c+16, l2)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if uint32(l1) < uint32(d) {
				*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
				B = m.G2
				l = base.I64_extend_i32_u(B+32) << 32
				*(*int64)(unsafe.Add(a, uint32(c)+24)) = l | base.I64_extend_i32_u(c+12)
				*(*int64)(unsafe.Add(a, uint32(c)+16)) = l | base.I64_extend_i32_u(c+8)
				C = m.G1
				Fn217(m, C+1881, c+16, l2)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				x = m.G2
				h = base.I64_extend_i32_u(x+32) << 32
				if uint32(f) <= uint32(d) {
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = h | base.I64_extend_i32_u(c+12)
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = h | base.I64_extend_i32_u(c+8)
					D = m.G1
					Fn217(m, D+1881, c+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+8)) = f
					*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
					*(*int64)(unsafe.Add(a, uint32(c)+24)) = h | base.I64_extend_i32_u(c+12)
					*(*int64)(unsafe.Add(a, uint32(c)+16)) = h | base.I64_extend_i32_u(c+8)
					y = m.G1
					Fn217(m, y+1206, c+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		o = m.G0
		b = o - 32
		m.G0 = b
		if uint32(l1) < uint32(d) {
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
			r = m.G2
			i = base.I64_extend_i32_u(r+32) << 32
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
			s = m.G1
			Fn217(m, s+1824, b+16, l2)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if uint32(l1) < uint32(e) {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
				t = m.G2
				j = base.I64_extend_i32_u(t+32) << 32
				*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
				u = m.G1
				Fn217(m, u+1881, b+16, l2)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				p = m.G2
				g = base.I64_extend_i32_u(p+32) << 32
				if uint32(d) <= uint32(e) {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+12)
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
					v = m.G1
					Fn217(m, v+1881, b+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				} else {
					*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
					*(*int64)(unsafe.Add(a, uint32(b)+24)) = g | base.I64_extend_i32_u(b+12)
					*(*int64)(unsafe.Add(a, uint32(b)+16)) = g | base.I64_extend_i32_u(b+8)
					q = m.G1
					Fn217(m, q+1206, b+16, l2)
					a = m.M
					base.Wasm_trap_unreachable()
					for {
					}
				}
			}
		}
	}
}
func Fn2629(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, c, g, d, h, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if b == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f < 1073741824 {
		d = b
		h = f
		goto a
	}
	e = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	return
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h + 1
	e = d
	goto b
c:
	c = m.G15
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		e = c
		goto b
	}
	d = c
	h = g
	goto a
}
func Fn2630(m *base.Module) int32 {
	var a, b int32
	a = m.G1
	b = m.Env.PyModuleDef_Init(m, a+499932)
	return b
}
func Fn2632(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.M
	var o, c, f, g, p, a, q, d, h, r, i, j, s int32
	var e, k, l, n int64
	o = m.G0
	c = o - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	f = m.G1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = f + 212140
	g = f + 518884
	p = m.G0
	a = p - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = q + 76398
	if l1 == 0 {
		i = m.G2
		l = 32
		n = base.I64_extend_i32_u(i+28) << (uint(l) % 64)
		j = 8
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = n | base.I64_extend_i32_u(a+j)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = n | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(i+j)<<(uint(l)%64) | base.I64_extend_i32_u(a+16)
		s = m.G1
		Fn217(m, s+2585, a+32, l3)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l2
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l1
		d = m.G2
		e = 32
		k = base.I64_extend_i32_u(d+28) << (uint(e) % 64)
		h = 8
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = k | base.I64_extend_i32_u(a+h)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = k | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(d+74)<<(uint(e)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(d+h)<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
		r = m.G1
		Fn217(m, r+2640, a+32, l3)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2633(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, c, j, d, k, a, l, e, f, n int32
	var g, h int64
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	j = m.G1
	d = j + 518692
	k = m.G0
	a = k - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l + 212080
	e = m.G2
	g = 32
	h = base.I64_extend_i32_u(e+28) << (uint(g) % 64)
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h | base.I64_extend_i32_u(a+f)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(e+f)<<(uint(g)%64) | base.I64_extend_i32_u(a+16)
	n = m.G1
	Fn217(m, n+2585, a+32, l2)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2634(m *base.Module, l0 int32) {
	b := m.M
	var j, c, d, e, k, a, l, f, g, n int32
	var h, i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d + 212140
	e = d + 518900
	k = m.G0
	a = k - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l + 76398
	f = m.G2
	h = 32
	i = base.I64_extend_i32_u(f+28) << (uint(h) % 64)
	g = 8
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a+g)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(f+g)<<(uint(h)%64) | base.I64_extend_i32_u(a+16)
	n = m.G1
	Fn217(m, n+2585, a+32, d+519736)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2636(m *base.Module) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(2))
	b = m.M
	if a != 0 {
		c = 1
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(c)
		return a
	}
	Fn2748(m, 2, 1)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2646(m *base.Module) {
	b := m.M
	var c, d, a, e int32
	c = m.G1
	d = m.G0
	a = d - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 153
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 84110
	e = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(e)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = c + 522416
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2772(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2660(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	a := m.M
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn2698(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, f, d, e, g, h, i int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	c = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b != 0 {
		d = c + 209763
	} else {
		d = c + 208832
	}
	if b != 0 {
		e = 15
	} else {
		e = 13
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, f, d, e)
	a = m.M
	return i
}
func Fn2701(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if c == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			m.Env.Free(m, d)
			a = m.M
		}
	}
	return
}
func Fn2722(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = *(*int32)(unsafe.Add(a, uint32(b+602240+c<<2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+491452+c))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, e, f)
	a = m.M
	return i
}
func Fn2723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, c, d int32
	if l3&1 == 0 {
		d = Fn306(m, l0, l1, l2, l3)
		a = m.M
		return d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c = m.T0[b].(func(*base.Module, int32, int32, int32) int32)(m, l0, l2, int32(uint32(l3)>>1))
	a = m.M
	return c
}
func Fn2760(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn2761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, o, b, e, i, j, p, k, f, l, g, q, r, s, t int32
	var u, d, v, h int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(n-c) {
		goto c
	}
	o = m.G0
	b = o - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	i = 0
	Fn257(m, i, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = u
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = j << 1
	if uint32(e) < uint32(k) {
		goto f
	}
	f = e
g:
	l = 8
	if uint32(l) < uint32(f) {
		goto h
	}
	g = l
i:
	Fn2750(m, b+4, j, p, g)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 1 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, r, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = k
	goto g
h:
	g = f
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	m.G0 = b + 16
	goto e
}
func Fn2769(m *base.Module, l0 int32) {
	b := m.M
	var j, c, d, e, k, a, l, f, g, n int32
	var h, i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d + 211776
	e = d + 521804
	k = m.G0
	a = k - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l + 76398
	f = m.G2
	h = 32
	i = base.I64_extend_i32_u(f+28) << (uint(h) % 64)
	g = 8
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a+g)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(f+g)<<(uint(h)%64) | base.I64_extend_i32_u(a+16)
	n = m.G1
	Fn217(m, n+2585, a+32, d+535580)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2770(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = m.T0[d].(func(*base.Module, int32, int32) int32)(m, b, l1)
	a = m.M
	return e
}
func Fn2771(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = Fn306(m, b, c, d, e)
	a = m.M
	return f
}
func Fn2776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g, h, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e == 0 {
		goto a
	}
	f = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, c, f+85927, 4)
	a = m.M
	if h != 0 {
		return 1
	}
a:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(base.B2i32(l1 == 10))
	i = *(*int32)(unsafe.Add(a, uint32(b)+16))
	j = m.T0[i].(func(*base.Module, int32, int32) int32)(m, c, l1)
	a = m.M
	return j
}
func Fn2777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c int32
	if l2&1 == 0 {
		b = m.G1
		c = Fn306(m, l0, b+521948, l1, l2)
		return c
	}
	a = Fn840(m, l0, l1, int32(uint32(l2)>>1))
	return a
}
func Fn2778(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var j, c, d, e, k, a, l, f, g, n int32
	var h, i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = m.G1
	e = d + 521836
	k = m.G0
	a = k - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l + 76398
	f = m.G2
	h = 32
	i = base.I64_extend_i32_u(f+28) << (uint(h) % 64)
	g = 8
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a+g)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(f+g)<<(uint(h)%64) | base.I64_extend_i32_u(a+16)
	n = m.G1
	Fn217(m, n+2585, a+32, d+521916)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2794(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = Fn439(m, l1, a+86694, 24)
	return b
}
func Fn2795(m *base.Module, l0 int32) {
	b := m.M
	var d, c, e, f, g, a, h int32
	d = m.G0
	c = d - 16
	m.G0 = c
	e = m.G2
	*(*int64)(unsafe.Add(b, uint32(c))) = base.I64_extend_i32_u(e+340)<<32 | base.I64_extend_i32_u(c+15)
	f = m.G1
	g = m.G0
	a = g - 32
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = f + 3861
	h = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+28)) = uint16(h)
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = a + 12
	Fn2772(m, a+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2796(m *base.Module, l0 int32, l1 int32) int32 {
	var a, b int32
	a = m.G1
	b = Fn439(m, l1, a+86662, 32)
	return b
}
func Fn2809(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = l0 & 255
	d = *(*int32)(unsafe.Add(a, uint32(b+602956+c<<2)))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b+491644+c))))
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l1, d, e)
	a = m.M
	return g
}
func Fn2810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, a, e, f, g int32
	d = m.G0
	c = 16
	a = d - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	e = m.G2
	*(*int64)(unsafe.Add(b, uint32(a)+8)) = base.I64_extend_i32_u(e+67)<<32 | base.I64_extend_i32_u(a+4)
	f = m.G1
	g = Fn306(m, l1, l2, f+33924, a+8)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn2811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[4])))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	g = m.T0[f].(func(*base.Module, int32, int32) int32)(m, d, l1)
	a = m.M
	return g
}
func Fn2815(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, b+476776, 5)
	a = m.M
	return f
}
func Fn2816(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, e, d, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c = b + l2
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = base.B2i32(uint32(c) < uint32(b)) | base.B2i32(uint32(e) < uint32(c))
	if d != 0 {
	} else {
		if l2 == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			base.MemoryCopy(m, f+b, l1, l2)
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
	}
	return d
}
func Fn2881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c int32
	if l2&1 == 0 {
		b = m.G1
		c = Fn306(m, l0, b+524548, l1, l2)
		return c
	}
	a = Fn2879(m, l0, l1, int32(uint32(l2)>>1))
	return a
}
func Fn2888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn1264(m, b, l1)
	a = m.M
	return c
}
func Fn2889(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b+4)))
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn786(m, c, d, e, f)
	a = m.M
	return g
}
func Fn2902(m *base.Module, l0 int32) int32 {
	var a int32
	a = Fn2903(m, l0)
	return a
}
func Fn2906(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(l0))) = a + l0
	return a
}
func Fn2933(m *base.Module) int32 {
	var a, b, c int32
	a = 0
	b = m.Env.PyList_New(m, a)
	if b == a {
		c = m.G1
		Fn167(m, c+525588)
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		return b
	}
}
func Fn2936(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch b + -1 {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
b:
	return
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.Env.Free(m, e)
	a = m.M
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if d != 0 {
		goto a
	}
	goto b
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn2964(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn2967(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn2973(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.M
	var n, c, o, f, p, a, q, d, g, r, h, i, s int32
	var e, j, k, l int64
	n = m.G0
	c = n - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	o = m.G1
	f = o + 595256
	p = m.G0
	a = p - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	q = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = q + 212080
	if l2 == 0 {
		h = m.G2
		k = 32
		l = base.I64_extend_i32_u(h+28) << (uint(k) % 64)
		i = 8
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = l | base.I64_extend_i32_u(a+i)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = l | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(h+i)<<(uint(k)%64) | base.I64_extend_i32_u(a+16)
		s = m.G1
		Fn217(m, s+2585, a+32, l4)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = l3
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = l2
		d = m.G2
		e = 32
		j = base.I64_extend_i32_u(d+28) << (uint(e) % 64)
		g = 8
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = j | base.I64_extend_i32_u(a+g)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = j | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(d+74)<<(uint(e)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(d+g)<<(uint(e)%64) | base.I64_extend_i32_u(a+16)
		r = m.G1
		Fn217(m, r+2640, a+32, l4)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn2991(m *base.Module, l0 int32) {
	b := m.M
	var q, c, d, g, h, i, r, a, s, e, j, t, k, l, u int32
	var f, n, o, p int64
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d + 212140
	g = d + 524812
	h = d + 203654
	i = d + 525116
	r = m.G0
	a = r - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = s + 76398
	if h == 0 {
		k = m.G2
		o = 32
		p = base.I64_extend_i32_u(k+28) << (uint(o) % 64)
		l = 8
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = p | base.I64_extend_i32_u(a+l)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = p | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(k+l)<<(uint(o)%64) | base.I64_extend_i32_u(a+16)
		u = m.G1
		Fn217(m, u+2585, a+32, i)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = 75
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = h
		e = m.G2
		f = 32
		n = base.I64_extend_i32_u(e+28) << (uint(f) % 64)
		j = 8
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = n | base.I64_extend_i32_u(a+j)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = n | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(e+74)<<(uint(f)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(e+j)<<(uint(f)%64) | base.I64_extend_i32_u(a+16)
		t = m.G1
		Fn217(m, t+2640, a+32, i)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3014(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	if l2 != 0 {
		b = l2 << 2
		c = m.Env.Malloc(m, b)
		a = m.M
		if c == 0 {
			Fn194(m, 4, b)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
			*(*int32)(unsafe.Add(a, uint32(l0))) = l2
			if b == 0 {
			} else {
				base.MemoryCopy(m, c, l1, b)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 17179869184
		return
	}
}
func Fn3020(m *base.Module) {
	Fn3853(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3021(m *base.Module) {
	Fn3854(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3031(m *base.Module) int32 {
	a := m.M
	var h, i, b, e, j, k, c, l, f, d, g int32
	h = m.G1
	i = m.Env.PyGILState_Ensure(m)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[0])))
	if b <= -1 {
		k = m.G0
		c = k - 16
		m.G0 = c
		if b != -1 {
			g = m.G1
			Fn217(m, g+205496, 125, g+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			l = m.G2
			f = 8
			d = m.G1
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(l+f)<<32 | base.I64_extend_i32_u(d+525876)
			Fn217(m, d+3861, c+f, d+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[0]))) = b + 1
		j = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[1]))))
		if j == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		return i
	}
}
func Fn3033(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var q, c, d, g, h, i, r, a, s, e, j, t, k, l, u int32
	var f, n, o, p int64
	q = m.G0
	c = q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = m.G1
	g = d + 525540
	h = d + 205248
	i = d + 525948
	r = m.G0
	a = r - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = g
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = g
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	s = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = s + 212080
	if h == 0 {
		k = m.G2
		o = 32
		p = base.I64_extend_i32_u(k+28) << (uint(o) % 64)
		l = 8
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = p | base.I64_extend_i32_u(a+l)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = p | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(k+l)<<(uint(o)%64) | base.I64_extend_i32_u(a+16)
		u = m.G1
		Fn217(m, u+2585, a+32, i)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(b, uint32(a)+28)) = 95
		*(*int32)(unsafe.Add(b, uint32(a)+24)) = h
		e = m.G2
		f = 32
		n = base.I64_extend_i32_u(e+28) << (uint(f) % 64)
		j = 8
		*(*int64)(unsafe.Add(b, uint32(a)+56)) = n | base.I64_extend_i32_u(a+j)
		*(*int64)(unsafe.Add(b, uint32(a)+48)) = n | base.I64_extend_i32_u(a)
		*(*int64)(unsafe.Add(b, uint32(a)+40)) = base.I64_extend_i32_u(e+74)<<(uint(f)%64) | base.I64_extend_i32_u(a+24)
		*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(e+j)<<(uint(f)%64) | base.I64_extend_i32_u(a+16)
		t = m.G1
		Fn217(m, t+2640, a+32, i)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn3036(m *base.Module, l0 int32) {
	a := m.M
	var g, c, d, h, i, e, j, b, k, f, l int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 1 {
		e = m.G1
		j = m.G0
		b = j - 16
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 60
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 205295
		k = m.G2
		f = 8
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(k+f)<<32 | base.I64_extend_i32_u(b)
		l = m.G1
		Fn217(m, l+3861, b+f, e+525980)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if d != 0 {
			h = *(*int32)(unsafe.Add(a, uint32(c+4)))
			i = *(*int32)(unsafe.Add(a, uint32(c+12)))
			Fn190(m, d, h, i)
			a = m.M
			return
		}
		m.Env.PyErr_SetRaisedException(m, c)
		a = m.M
		return
	}
}
func Fn3037(m *base.Module) int32 {
	var a int32
	a = m.Env.Malloc(m, int32(12))
	if a != 0 {
		return a
	}
	Fn2748(m, 12, 4)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3038(m *base.Module) {
	Fn3903(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3042(m *base.Module, l0 int32) int32 {
	var a int32
	_ = a
	a = Fn3043(m, l0)
	return 1
}
func Fn3051(m *base.Module, l0 int32) int32 {
	var a int32
	_ = a
	a = Fn3052(m, l0)
	return 1
}
func Fn3060(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn3063(m *base.Module, l0 int32) int32 {
	var a int32
	_ = a
	a = Fn3064(m, l0)
	return 1
}
func Fn3066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn3040(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn3089(m *base.Module, l0 int32) int32 {
	var a int32
	a = Fn3090(m, l0)
	return a
}
func Fn3091(m *base.Module, l0 int32) int32 {
	var a int32
	a = Fn3092(m, l0)
	return a
}
func Fn3097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a, b, c int32
	if l2&1 == 0 {
		b = m.G1
		c = Fn306(m, l0, b+526652, l1, l2)
		return c
	}
	a = Fn3095(m, l0, l1, int32(uint32(l2)>>1))
	return a
}
func Fn3099(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, e, c, d int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		e = m.Env.PyObject_GetItem(m, l0, a)
		b = m.M
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = d
			if d != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return e
	}
	return 0
}
func Fn3100(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, f, g, c, d, e int32
	a = m.Env.PyLong_FromSsize_t(m, l1)
	b = m.M
	if a != 0 {
		if l2 == 0 {
			g = m.Env.PyObject_DelItem(m, l0, a)
			b = m.M
			c = g
		} else {
			f = m.Env.PyObject_SetItem(m, l0, a, l2)
			b = m.M
			c = f
		}
		d = *(*int32)(unsafe.Add(b, uint32(a)))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(b, uint32(a))) = e
			if e != 0 {
			} else {
				m.Env.X_Py_Dealloc(m, a)
				b = m.M
			}
		}
		return c
	}
	return -1
}
func Fn3105(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn3117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	f = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, c, b+206505, 13)
	a = m.M
	return f
}
func Fn3121(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn3120(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn3130(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, d, e, f int32
	if l2&1 == 0 {
		e = m.G1
		f = Fn306(m, l0, l1, e+39088, l2)
		a = m.M
		return f
	}
	b = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+39088, int32(uint32(l2)>>1))
	a = m.M
	return d
}
func Fn3131(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, h, f, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+4)))
				m.Env.Free(m, h)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 12
				continue
			}
			break
			break
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn3132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i, j int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(b+603728+c<<2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b+492272+c))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	return j
}
func Fn3139(m *base.Module, l0 int32) {
	b := m.M
	var j, c, d, e, k, a, l, f, g, n int32
	var h, i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l0
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = d + 212140
	e = d + 527324
	k = m.G0
	a = k - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l + 76398
	f = m.G2
	h = 32
	i = base.I64_extend_i32_u(f+28) << (uint(h) % 64)
	g = 8
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a+g)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(f+g)<<(uint(h)%64) | base.I64_extend_i32_u(a+16)
	n = m.G1
	Fn217(m, n+2585, a+32, d+528728)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3141(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, c, j, d, k, a, l, e, f, n int32
	var g, h int64
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	j = m.G1
	d = j + 527608
	k = m.G0
	a = k - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l + 76398
	e = m.G2
	g = 32
	h = base.I64_extend_i32_u(e+28) << (uint(g) % 64)
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h | base.I64_extend_i32_u(a+f)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(e+f)<<(uint(g)%64) | base.I64_extend_i32_u(a+16)
	n = m.G1
	Fn217(m, n+2585, a+32, l2)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3160(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(12))
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
		c = 2
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(c)
		return a
	}
	Fn2748(m, 12, 4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3167(m *base.Module, l0 int32) int32 {
	b := m.M
	var a, c int32
	a = m.Env.Malloc(m, int32(12))
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
		c = 1
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(c)
		return a
	}
	Fn2748(m, 12, 4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3169(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, a, d int32
	c = l0
	a = m.Env.Malloc(m, int32(12))
	b = m.M
	if a != 0 {
		*(*int32)(unsafe.Add(b, uint32(a)+4)) = l1
		*(*uint8)(unsafe.Add(b, uint32(a)+1)) = uint8(c)
		d = 0
		*(*uint8)(unsafe.Add(b, uint32(a))) = uint8(d)
		return a
	}
	Fn2748(m, 12, 4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3246(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = Fn3294(m, b, l1)
	a = m.M
	return c
}
func Fn3247(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, h, f, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+4)))
				m.Env.Free(m, h)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 12
				continue
			}
			break
			break
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn3262(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.Env.Free(m, e)
		a = m.M
	}
	return
}
func Fn3263(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	Fn3304(m, l0+16)
	a = m.M
	if l0 == -1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
		if b != 1 {
		} else {
			m.Env.Free(m, l0)
			a = m.M
		}
	}
	return
}
func Fn3268(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, f, h, i, g int32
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
				h = *(*int32)(unsafe.Add(a, uint32(b)))
				if h == 0 {
				} else {
					i = *(*int32)(unsafe.Add(a, uint32(b+4)))
					m.Env.Free(m, i)
					a = m.M
				}
				g = f + -1
				if g != 0 {
					b = b + 16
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
func Fn3271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int64
	var e int32
	b = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	c = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	Fn3227(m, l1)
	a = m.M
	Fn3713(m, l1)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	m.Env.Free(m, e)
	a = m.M
	return
}
func Fn3275(m *base.Module, l0 int32) {
	a := m.M
	var b, d, e, f, g, h, c, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = 33
	if d < b {
		goto c
	}
	e = d
d:
	switch e + -33 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
a:
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	m.Env.Free(m, i)
	a = m.M
	goto a
f:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h <= 0 {
		goto a
	}
	c = 12
	goto b
e:
	if b == -1 {
		goto g
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto a
	}
	c = 32
	goto b
c:
	e = b
	goto d
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if g == 0 {
		goto a
	}
	c = 8
	goto b
}
func Fn3277(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	Fn3227(m, l0)
	a = m.M
	Fn3228(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.Env.Free(m, b)
	a = m.M
	return
}
func Fn3278(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, b, g, h, f, i int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
	} else {
		e = d
		b = c
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b)))
			if g == 0 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(b+4)))
				m.Env.Free(m, h)
				a = m.M
			}
			f = e + -1
			if f != 0 {
				e = f
				b = b + 16
				continue
			}
			break
			break
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn3287(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1417(m, b, d)
		a = m.M
	}
	return
}
func Fn3288(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, f, d, g, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = -1
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.T0[g].(func(*base.Module, int32, int32))(m, l0, b+(f+d)&-8+8)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = e + d
	if e != 1 {
	} else {
		Fn1417(m, b, c)
		a = m.M
	}
	return
}
func Fn3289(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, b, d, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+24))
	m.T0[e].(func(*base.Module, int32, int32))(m, l0, c+(d+-1)&-8+8)
	a = m.M
	return
}
func Fn3302(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, c, e, o, h, p, b, q, r, i, f, s, t, g, u, v int32
	var j, w, k, l, x, y, z, d, A, B int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if n != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	c = l1 + 36
	e = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(e) <= uint32(l2) {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+52))
	h = 4
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b = p + l2<<(uint(h)%32)
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	switch q {
	default:
		l = h
	case 2:
		goto e
	case 4, 5:
		goto f
	case 6:
		goto g
	case 7:
		goto h
	case 8, 9:
		goto a
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b+l))) = l3
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = x + 1
	return
c:
	y = m.G1
	z = m.G0
	d = z - 16
	m.G0 = d
	A = m.G2
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(A+69)<<32 | base.I64_extend_i32_u(d+15)
	B = m.G1
	Fn217(m, B+3861, d, y+529912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = 12
	goto i
b:
	j = o + 4
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(j+e<<4) <= uint32(k) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	goto j
h:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if g != u {
		goto k
	}
	Fn3179(m, b+4)
	a = m.M
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(v+g<<2))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g + 1
	goto b
g:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if f != s {
		goto l
	}
	Fn3179(m, b+4)
	a = m.M
l:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(t+f<<2))) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f + 1
	goto b
e:
	i = m.G1
	Fn217(m, i+208493, 73, i+532152)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	r = m.G1
	Fn234(m, l2, e, r+532136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3316(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = Fn3383(m, b+16, c, d)
	a = m.M
	return e
}
func Fn3319(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 13
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 209673
	return
}
func Fn3320(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+1700))
	return a + 324
}
func Fn3352(m *base.Module, l0 int32) {
	a := m.M
	var b int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.Env.Free(m, b)
	a = m.M
	return
}
func Fn3357(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var c, f, g, h, d, a, i, j, k int32
	var e int64
	if l2 == 0 {
		goto a
	}
	c = l2 + -1
	if uint32(l1) <= uint32(c) {
		goto b
	}
	f = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	switch f + -10 {
	case 0:
		goto a
	default:
	case 3:
		goto c
	}
	return 0
d:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0+l2))))
	return base.B2i32(k != 10)
a:
	return 1
c:
	if uint32(l2) < uint32(l1) {
		goto d
	}
	goto a
b:
	g = m.G1
	h = m.G0
	d = 32
	a = h - d
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
	i = m.G2
	e = base.I64_extend_i32_u(i+d) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+12)
	j = m.G1
	Fn217(m, j+1375, a+16, g+529208)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3358(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, e, h, i, j, f, a, k, l, n, c int32
	var g int64
	d = 1
	if l2 == l1 {
		c = d
		goto a
	}
	if uint32(l1) <= uint32(l2) {
		goto b
	}
	e = l0 + l2
	h = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	switch h + -10 {
	case 0:
		goto c
	default:
	case 3:
		c = d
		goto a
	}
	return 0
a:
	return c
c:
	if l2 == 0 {
		c = d
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(b, uint32(e+-1))))
	c = base.B2i32(n != 13)
	goto a
b:
	i = m.G1
	j = m.G0
	f = 32
	a = j - f
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l2
	k = m.G2
	g = base.I64_extend_i32_u(k+f) << 32
	*(*int64)(unsafe.Add(b, uint32(a)+24)) = g | base.I64_extend_i32_u(a+8)
	*(*int64)(unsafe.Add(b, uint32(a)+16)) = g | base.I64_extend_i32_u(a+12)
	l = m.G1
	Fn217(m, l+1375, a+16, i+529192)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3360(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, d, e, j, f, k, a, l, n, o, p, q, r, s, t int32
	var g, h, i int64
	c = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	d = *(*int32)(unsafe.Add(b, uint32(l1)+8))
	if uint32(c) <= uint32(d) {
		*(*int32)(unsafe.Add(b, uint32(l0)+4)) = c
		t = *(*int32)(unsafe.Add(b, uint32(l1)+4))
		*(*int32)(unsafe.Add(b, uint32(l0))) = t
		return
	}
	e = 0
	j = m.G1
	f = j + 531128
	k = m.G0
	a = k - 32
	m.G0 = a
	if uint32(d) < uint32(e) {
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
		o = m.G2
		h = base.I64_extend_i32_u(o+32) << 32
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = h | base.I64_extend_i32_u(a+12)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = h | base.I64_extend_i32_u(a+8)
		p = m.G1
		Fn217(m, p+1824, a+16, f)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if uint32(d) < uint32(c) {
			*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
			*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
			q = m.G2
			i = base.I64_extend_i32_u(q+32) << 32
			*(*int64)(unsafe.Add(b, uint32(a)+24)) = i | base.I64_extend_i32_u(a+12)
			*(*int64)(unsafe.Add(b, uint32(a)+16)) = i | base.I64_extend_i32_u(a+8)
			r = m.G1
			Fn217(m, r+1881, a+16, f)
			b = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			l = m.G2
			g = base.I64_extend_i32_u(l+32) << 32
			if uint32(e) <= uint32(c) {
				*(*int32)(unsafe.Add(b, uint32(a)+8)) = c
				*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
				*(*int64)(unsafe.Add(b, uint32(a)+24)) = g | base.I64_extend_i32_u(a+12)
				*(*int64)(unsafe.Add(b, uint32(a)+16)) = g | base.I64_extend_i32_u(a+8)
				s = m.G1
				Fn217(m, s+1881, a+16, f)
				b = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(b, uint32(a)+8)) = e
				*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
				*(*int64)(unsafe.Add(b, uint32(a)+24)) = g | base.I64_extend_i32_u(a+12)
				*(*int64)(unsafe.Add(b, uint32(a)+16)) = g | base.I64_extend_i32_u(a+8)
				n = m.G1
				Fn217(m, n+1206, a+16, f)
				b = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			}
		}
	}
}
func Fn3371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = *(*int32)(unsafe.Add(a, uint32(b+603416+c<<2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+491768+c))))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(g)+12))
	i = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, d, e, f)
	a = m.M
	return i
}
func Fn3372(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+60)))
	if c == 255 {
	} else {
		if c == 2 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)+48))
			d = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = d + -1
			if d != 1 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				Fn3133(m, b, e)
				a = m.M
			}
		}
	}
	return
}
func Fn3377(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if c == 255 {
	} else {
		if c == 2 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)))
			d = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = d + -1
			if d != 1 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				Fn3133(m, b, e)
				a = m.M
			}
		}
	}
	return
}
func Fn3382(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn3263(m, b)
		a = m.M
	}
	return
}
func Fn3386(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, n, b, e, d, f, g, o, p, q, r, h, s, t, u, v int32
	var i int32
	var j, k, l int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = m.G0
	b = n - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	if d == f {
		*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		h = m.G2
		l = 32
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(h+39)<<(uint(l)%64) | base.I64_extend_i32_u(b+4)
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(h+370)<<(uint(l)%64) | base.I64_extend_i32_u(b+3)
		s = m.G1
		t = *(*int32)(unsafe.Add(a, uint32(l1)))
		u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		v = Fn306(m, t, u, s+2287, b+8)
		a = m.M
		i = v
	} else {
		*(*uint8)(unsafe.Add(a, uint32(b)+2)) = uint8(d)
		*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
		g = m.G2
		j = 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(g+39)<<(uint(j)%64) | base.I64_extend_i32_u(b+4)
		k = base.I64_extend_i32_u(g+370) << (uint(j) % 64)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+3)
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = k | base.I64_extend_i32_u(b+2)
		o = m.G1
		p = *(*int32)(unsafe.Add(a, uint32(l1)))
		q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		r = Fn306(m, p, q, o+2284, b+8)
		a = m.M
		i = r
	}
	m.G0 = b + 32
	return i
}
func Fn3388(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, h, i, j, k int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	c = base.I32_ctz(f)
	g = *(*int32)(unsafe.Add(a, uint32(b+603440+c<<2)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+491776+c))))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)+12))
	k = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, d, g, h)
	a = m.M
	return k
}
func Fn3397(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e, f, g, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == -1 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		if c != 1 {
		} else {
			Fn3263(m, b)
			a = m.M
		}
		e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if e == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
			m.Env.Free(m, f)
			a = m.M
		}
		g = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if g == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
			m.Env.Free(m, h)
			a = m.M
		}
	}
	return
}
func Fn3412(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, g, c, f int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if d == 255 {
	} else {
		if d == 2 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = e + -1
			if e != 1 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
				Fn3133(m, b, g)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = f + -1
	if f != 1 {
	} else {
		Fn3263(m, c)
		a = m.M
	}
	return
}
func Fn3418(m *base.Module, l0 int32) {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	if a == 0 {
	} else {
		c = *(*int32)(unsafe.Add(b, uint32(a)))
		*(*int32)(unsafe.Add(b, uint32(a))) = c + -1
		if c != 1 {
		} else {
			Fn3263(m, a)
			b = m.M
		}
	}
	return
}
func Fn3420(m *base.Module, l0 int32) {
	a := m.M
	var d, b, c, e int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if d == 2 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		if c != 1 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			Fn3133(m, b, e)
			a = m.M
		}
	}
	return
}
func Fn3422(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn1418(m, b)
		a = m.M
	}
	return
}
func Fn3429(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 209280
	return
}
func Fn3430(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+1700))
	return a + 324
}
func Fn3439(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	Fn3312(m, l0)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1712))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+1716))
		Fn3133(m, b, d)
		a = m.M
	}
	return
}
func Fn3441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 14
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 209633
	return
}
func Fn3442(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+1700))
	return a + 324
}
func Fn3445(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+1724)))
	return a
}
func Fn3446(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f, g int32
	c = Fn3328(m, l0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1712))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+1716))
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(b)+28))
	g = m.T0[f].(func(*base.Module, int32) int32)(m, d+(e+-1)&-8+8)
	a = m.M
	return c + g
}
func Fn3454(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn1417(m, b, d)
		a = m.M
	}
	return
}
func Fn3457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 12
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 209910
	return
}
func Fn3460(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = m.T0[e].(func(*base.Module, int32) int32)(m, c+(d+-1)&-8+8)
	a = m.M
	return f
}
func Fn3465(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 7
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 209973
	return
}
func Fn3467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, e, f, d, b int32
	c = 0
	if uint32(l3) <= uint32(l4) {
		b = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l4))))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e))))
		if f != 1 {
			b = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4 + d
			b = d
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn3469(m *base.Module, l0 int32) {
	Fn3293(m, l0)
	Fn3470(m, l0+48)
	return
}
func Fn3474(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 5
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 209922
	return
}
func Fn3477(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, r, s int32
	var d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		c = h
	} else {
		c = 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if s != 0 {
		d = r
	} else {
		d = 0
	}
	return f<<3 + g + c + j + (k+l+n)*12 + (o+p+q)<<2 + d
}
func Fn3487(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 6
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 209967
	return
}
func Fn3490(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	return a
}
func Fn3494(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 7
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 209402
	return
}
func Fn3496(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, f, b, g, h, e, c int32
	d = 0
	if uint32(l3) <= uint32(l4) {
		c = d
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l4))))
	if f == b {
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if g&255 == b {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if h&255 != b {
		c = d
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4 + e
	c = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	return
}
func Fn3497(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var e, b, a, c, f, g int32
	e = m.G0
	b = 16
	a = e - b
	m.G0 = a
	*(*int32)(unsafe.Add(d, uint32(a)+12)) = l0 + 1
	c = m.G2
	f = m.G1
	g = Fn933(m, l1, f+209666, 7, l0, c+271, a+12, c+272)
	d = m.M
	m.G0 = a + b
	return g
}
func Fn3498(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 7
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 209145
	return
}
func Fn3501(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3502(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn3504(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 6
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0))) = b + 209961
	return
}
func Fn3506(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var c, e, f, d, b int32
	c = 0
	if uint32(l3) <= uint32(l4) {
		b = c
	} else {
		e = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l2+l4))))
		if e != f {
			b = c
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
			d = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l4 + d
			b = d
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn3509(m *base.Module, l0 int32) {
	Fn3312(m, l0)
	return
}
func Fn3512(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 209422
	return
}
func Fn3515(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn3516(m *base.Module, l0 int32) int32 {
	var a int32
	a = Fn3328(m, l0)
	return a
}
func Fn3539(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	b = m.Env.Malloc(m, int32(8))
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		c = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
		*(*int32)(unsafe.Add(a, uint32(l0))) = c
		return
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3551(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn3556(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, b, c, h int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, e)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		m.Env.Free(m, g)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		if c != 1 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			Fn2666(m, b, h)
			a = m.M
		}
	}
	return
}
func Fn3557(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if l2 != 0 {
		b = 320
	} else {
		b = 316
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	return
}
func Fn3559(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+308))
	return base.B2i32(uint32(l1) <= uint32(a))
}
func Fn3561(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	return base.B2i32(l1 == b) | base.B2i32(l1 == c)
}
func Fn3562(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+324)))
	return a
}
func Fn3565(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	return a
}
func Fn3566(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, g, h, i, d, a, j, k int32
	var e int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+20))
	if uint32(c) <= uint32(l1) {
		h = m.G1
		i = m.G0
		d = 32
		a = i - d
		m.G0 = a
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
		j = m.G2
		e = base.I64_extend_i32_u(j+d) << 32
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+12)
		k = m.G1
		Fn217(m, k+1375, a+16, h+533252)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+16))
		g = *(*int32)(unsafe.Add(b, uint32(f+l1<<2)))
		return g
	}
}
func Fn3567(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+300))
	return a
}
func Fn3568(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+304))
	return a
}
func Fn3569(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, b, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d != 0 {
		b = c
	} else {
		b = 0
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	return b + (e+f)<<2
}
func Fn3570(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+28))
	if b != 0 {
		a = l0 + 28
	} else {
		a = 0
	}
	return a
}
func Fn3571(m *base.Module, l0 int32, l1 int32, l2 int32) {
	Fn2637(m, l0, l1, l2)
	return
}
func Fn3574(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, c, d, h, i, j, k, e, b, l, n int32
	var f int64
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l3&255)+64)))
	c = l2 + g
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(d) <= uint32(c) {
		j = m.G1
		k = m.G0
		e = 32
		b = k - e
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		l = m.G2
		f = base.I64_extend_i32_u(l+e) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+12)
		n = m.G1
		Fn217(m, n+1375, b+16, j+533012)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		i = *(*int32)(unsafe.Add(a, uint32(h+c<<2)))
		return i
	}
}
func Fn3575(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+328))
	return base.B2i32(uint32(l1) <= uint32(a))
}
func Fn3577(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+332))
	return base.B2i32(uint32(l1+-1) < uint32(a))
}
func Fn3578(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+340))
	return base.B2i32(l1 == b) | base.B2i32(l1 == c)
}
func Fn3579(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = int32(*(*uint8)(unsafe.Add(b, uint32(l0)+344)))
	return a
}
func Fn3580(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, d, h, i, j, k, e, b, l, n int32
	var f int64
	g = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	c = int32(uint32(l1)>>(uint(g)%32)) + -2
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(d) <= uint32(c) {
		j = m.G1
		k = m.G0
		e = 32
		b = k - e
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		l = m.G2
		f = base.I64_extend_i32_u(l+e) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+8)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+12)
		n = m.G1
		Fn217(m, n+1375, b+16, j+533076)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		i = *(*int32)(unsafe.Add(a, uint32(h+c*12)+8))
		return i
	}
}
func Fn3582(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	return a
}
func Fn3583(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var c, f, g, h, i, d, a, j, k int32
	var e int64
	c = *(*int32)(unsafe.Add(b, uint32(l0)+32))
	if uint32(c) <= uint32(l1) {
		h = m.G1
		i = m.G0
		d = 32
		a = i - d
		m.G0 = a
		*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
		*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
		j = m.G2
		e = base.I64_extend_i32_u(j+d) << 32
		*(*int64)(unsafe.Add(b, uint32(a)+24)) = e | base.I64_extend_i32_u(a+8)
		*(*int64)(unsafe.Add(b, uint32(a)+16)) = e | base.I64_extend_i32_u(a+12)
		k = m.G1
		Fn217(m, k+1375, a+16, h+533028)
		b = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = *(*int32)(unsafe.Add(b, uint32(l0)+28))
		g = *(*int32)(unsafe.Add(b, uint32(f+l1<<2)))
		return g
	}
}
func Fn3584(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+320))
	return a
}
func Fn3585(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+324))
	return a
}
func Fn3586(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h != 0 {
		b = g
	} else {
		b = 0
	}
	return c + d*12 + (e+f)<<2 + b
}
func Fn3587(m *base.Module, l0 int32) int32 {
	c := m.M
	var b, a int32
	b = *(*int32)(unsafe.Add(c, uint32(l0)+40))
	if b != 0 {
		a = l0 + 40
	} else {
		a = 0
	}
	return a
}
func Fn3588(m *base.Module, l0 int32, l1 int32, l2 int32) {
	Fn2635(m, l0, l1, l2)
	return
}
func Fn3589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var a int32
	a = Fn2638(m, l0, l1, l2)
	return a
}
func Fn3590(m *base.Module, l0 int32) {
	a := m.M
	var b, d, f, c, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d + -1
	if d != 1 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn1417(m, b, f)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = e + -1
	if e != 1 {
	} else {
		Fn1419(m, c)
		a = m.M
	}
	return
}
func Fn3594(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn3597(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3598(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	e = *(*int32)(unsafe.Add(a, uint32(b)+64))
	f = m.T0[e].(func(*base.Module, int32) int32)(m, c+(d+-1)&-8+8)
	a = m.M
	return f
}
func Fn3610(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g = Fn786(m, c+8, d, e, f)
	a = m.M
	return g
}
func Fn3614(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn1419(m, b)
		a = m.M
	}
	return
}
func Fn3617(m *base.Module, l0 int32) int32 {
	return l0 + 256
}
func Fn3624(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	Fn3293(m, l0)
	a = m.M
	Fn3470(m, l0+48)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn1419(m, b)
		a = m.M
	}
	return
}
func Fn3627(m *base.Module, l0 int32) int32 {
	return l0 + 400
}
func Fn3629(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+396))
	return base.B2i32(2 < uint32(a))
}
func Fn3630(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, b, g, h, i, c, j, k, l, n, o, p, q, r, s int32
	var d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	g = *(*int32)(unsafe.Add(a, uint32(b)+36))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if i != 0 {
		c = h
	} else {
		c = 0
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(b)+28))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if s != 0 {
		d = r
	} else {
		d = 0
	}
	return f<<3 + g + c + j + (k+l+n)*12 + (o+p+q)<<2 + d
}
func Fn3636(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+64))
		if e == 0 {
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
			m.Env.Free(m, f)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn1419(m, b)
		a = m.M
	}
	return
}
func Fn3639(m *base.Module, l0 int32) int32 {
	return l0 + 72
}
func Fn3642(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn3643(m *base.Module, l0 int32) int32 {
	b := m.M
	var a int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)+64))
	return a
}
func Fn3663(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
	if c != 1 {
	} else {
		Fn1419(m, b)
		a = m.M
	}
	return
}
func Fn3666(m *base.Module, l0 int32) int32 {
	return l0
}
func Fn3668(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn3669(m *base.Module, l0 int32) int32 {
	return 0
}
func Fn3676(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.M
	var i, c, j, d, k, a, l, e, f, n int32
	var g, h int64
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = l1
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	j = m.G1
	d = j + 534508
	k = m.G0
	a = k - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l + 76398
	e = m.G2
	g = 32
	h = base.I64_extend_i32_u(e+28) << (uint(g) % 64)
	f = 8
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = h | base.I64_extend_i32_u(a+f)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = h | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(e+f)<<(uint(g)%64) | base.I64_extend_i32_u(a+16)
	n = m.G1
	Fn217(m, n+2585, a+32, l2)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3697(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn3691(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn3733(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = base.I32_ctz(d)
	e = *(*int32)(unsafe.Add(a, uint32(b+603632+c<<2)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b+492136+c))))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	h = m.T0[g].(func(*base.Module, int32, int32, int32) int32)(m, l1, e, f)
	a = m.M
	return h
}
func Fn3741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, c, e, f, g, h, i, j, k, l int32
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if 128 < uint32(b) {
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		k = *(*int32)(unsafe.Add(a, uint32(j)+16))
		l = m.T0[k].(func(*base.Module, int32, int32) int32)(m, h, i)
		a = m.M
		return l
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, l0+c, b-c)
	a = m.M
	return g
}
func Fn3762(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn3776(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b int32
	if l2 != 0 {
		b = m.Env.Malloc(m, l2)
		a = m.M
		if b == 0 {
			Fn194(m, 1, l2)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
			*(*int32)(unsafe.Add(a, uint32(l0))) = l2
			if l2 == 0 {
			} else {
				base.MemoryCopy(m, b, l1, l2)
			}
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l2
			return
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
}
func Fn3793(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, k, d, l, g, t, n, u, v, o, p, h, q, i, b int32
	var j, w, r, x, e, y, z, A, B, s int32
	f = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == d {
		e = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+88))
	g = *(*int32)(unsafe.Add(a, uint32(c)+84))
	t = Fn3196(m, l0)
	a = m.M
	if t != 10 {
		goto e
	}
	if g == -1 {
		goto f
	}
	n = 1
	o = n
	p = g + n
g:
	h = Fn3196(m, l0)
	a = m.M
	if 128 <= uint32(h) {
		goto h
	}
	i = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p
	b = i + k
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto b
	}
	if uint32(b) < uint32(d) {
		goto i
	}
	if b == d {
		goto b
	}
j:
	y = m.G1
	Fn258(m, j, d, b, d, y+535292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return s
k:
	if e == 0 {
		s = f
		goto d
	}
	Fn3195(m, l0)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = *(*int32)(unsafe.Add(a, uint32(z)+80))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = base.B2i32(A != B)
	goto d
a:
	goto k
f:
	v = m.G1
	Fn247(m, v+535276)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if l != -1 {
		o = l + 1
		p = g
		goto g
	}
	u = m.G1
	Fn247(m, u+535308)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if !(2048 <= uint32(h)) {
		i = 2
		goto c
	}
	if uint32(h) < 65536 {
		goto l
	}
	q = 4
m:
	i = q
	goto c
l:
	q = 3
	goto m
b:
	if b == d {
		e = f
		goto a
	}
	r = 1
	x = int32(*(*int8)(unsafe.Add(a, uint32(j+b))))
	if -1 < x {
		e = r
		goto a
	}
	e = r
	goto a
i:
	w = int32(*(*int8)(unsafe.Add(a, uint32(j+b))))
	if w < -64 {
		goto j
	}
	goto b
	goto b
}
func Fn3794(m *base.Module) int32 {
	var a int32
	a = m.Env.Malloc(m, int32(8))
	if a != 0 {
		return a
	}
	Fn2748(m, 8, 4)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3795(m *base.Module, l0 int32) int32 {
	var a int32
	a = m.Env.Malloc(m, int32(68))
	if a != 0 {
		base.MemoryCopy(m, a, l0, int32(68))
		return a
	}
	Fn2748(m, 68, 4)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3804(m *base.Module, l0 int32) int32 {
	a := m.M
	var b int32
	var c, d, e int64
	b = m.Env.Malloc(m, int32(24))
	a = m.M
	if b != 0 {
		c = *(*int64)(unsafe.Add(a, uint32(l0)+16))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
		d = *(*int64)(unsafe.Add(a, uint32(l0)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
		e = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b))) = e
		return b
	}
	Fn2748(m, 24, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3811(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, c, f, g, h, i, j int32
	b = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	f = *(*int32)(unsafe.Add(a, uint32(b+603704+c<<2)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b+492260+c))))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(h)+12))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, d, f, g)
	a = m.M
	return j
}
func Fn3822(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c int32
	var d int64
	b = m.Env.Malloc(m, int32(20))
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
		d = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b))) = d
		return b
	}
	Fn2748(m, 20, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3823(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, c, h, d, e, i, j, k int32
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = h + 1
	if uint32(c) < uint32(d) {
		e = c
	} else {
		e = d
	}
	Fn3824(m, b+8, g, c, e)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = Fn3822(m, l1, i, j)
	a = m.M
	m.G0 = b + 16
	return k
}
func Fn3826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, c, b, e, f, g, h, i, j int32
	d = m.G0
	c = 16
	b = d - c
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Fn3824(m, b+8, e, f, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = Fn3822(m, l1, h, i)
	a = m.M
	m.G0 = b + c
	return j
}
func Fn3838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var a, c int32
	a = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = base.B2i32(uint32(6-a) < uint32(l2))
	if uint32(6-a) < uint32(l2) {
	} else {
		if l2 == 0 {
		} else {
			base.MemoryCopy(m, l0+a+4, l1, l2)
		}
		*(*int32)(unsafe.Add(b, uint32(l0))) = a + l2
	}
	return c
}
func Fn3841(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 595476
	Fn3843(m, a+4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3842(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var c, a, d int32
	c = m.G0
	a = c - 16
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = l1
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = d + 595476
	Fn3844(m, a+4)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3843(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	var f int64
	c = m.G0
	b = c - 16
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn3845(m, b+8, d+595376, e, 1, 0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3844(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, e int32
	var f int64
	c = m.G0
	b = c - 16
	m.G0 = b
	f = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = f
	d = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn3845(m, b+8, d+595376, e, 1, 0)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3852(m *base.Module) {
	Fn3021(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3853(m *base.Module) {
	Fn3854(m)
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3860(m *base.Module, l0 int32) int32 {
	e := m.M
	var a, c, d, b int32
	a = l0 + -1
	if 74 < uint32(a) {
		b = 43
	} else {
		c = m.G1
		d = int32(*(*uint8)(unsafe.Add(e, uint32(c+492424+a))))
		b = d
	}
	return b
}
func Fn3861(m *base.Module, l0 int32) int32 {
	return base.B2i32(l0 == 27)
}
func Fn3862(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 3 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		m.T0[d].(func(*base.Module, int32))(m, b)
		a = m.M
	}
	return
}
func Fn3868(m *base.Module, l0 int32) int32 {
	return 1
}
func Fn3869(m *base.Module, l0 int32, l1 int32) {
	b := m.M
	var a int32
	a = 255
	*(*uint8)(unsafe.Add(b, uint32(l0))) = uint8(a)
	return
}
func Fn3873(m *base.Module) {
	a := m.M
	var d, b, e, f, c, g int32
	d = m.G0
	b = d - 16
	m.G0 = b
	e = m.G1
	Fn3846(m, b+4, b+15, e+475640, 109)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if f != 3 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+8))
		g = *(*int32)(unsafe.Add(a, uint32(c)+12))
		m.T0[g].(func(*base.Module, int32))(m, c)
		a = m.M
	}
	Fn3854(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3878(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		Fn3854(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l1)))
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		f = *(*int32)(unsafe.Add(a, uint32(e)+12))
		g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, c, b, d)
		a = m.M
		return g
	}
}
func Fn3880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 0 {
		Fn3854(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0))) = l1
		c = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c + 595944
		return
	}
}
func Fn3881(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
}
func Fn3882(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	b = m.G1
	c = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[6])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn3889(m *base.Module, l0 int32) {
	a := m.M
	var b, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b < 1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		m.Env.Free(m, c)
		a = m.M
	}
	return
}
func Fn3893(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	var c, d int64
	b = m.G1
	c = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = c
	d = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[8])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = d
	return
}
func Fn3894(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, o, b, e, i, j, p, k, f, l, g, q, r, s, t int32
	var u, d, v, h int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(n-c) {
		goto c
	}
	o = m.G0
	b = o - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	i = 0
	Fn257(m, i, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, v+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = u
	goto b
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = j << 1
	if uint32(e) < uint32(k) {
		goto f
	}
	f = e
g:
	l = 8
	if uint32(l) < uint32(f) {
		goto h
	}
	g = l
i:
	Fn3856(m, b+4, j, p, g)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 1 {
		goto j
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, r, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = k
	goto g
h:
	g = f
	goto i
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	m.G0 = b + 16
	goto e
}
func Fn3897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e, f, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, b, c, d)
	a = m.M
	return g
}
func Fn3898(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, b, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = m.Env.Malloc(m, int32(8))
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		e = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + 595944
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		return
	}
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3899(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int32
	b = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + 595944
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
}
func Fn3900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b int64
	b = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	return
}
func Fn3902(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c != 3 {
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		d = *(*int32)(unsafe.Add(a, uint32(b)+12))
		m.T0[d].(func(*base.Module, int32))(m, b)
		a = m.M
	}
	return
}
func Fn3908(m *base.Module, l0 int32) {
	b := m.M
	var j, c, d, e, k, a, l, f, g, n int32
	var h, i int64
	j = m.G0
	c = j - 16
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = l0
	d = m.G1
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = d + 476209
	e = d + 596040
	k = m.G0
	a = k - 64
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = e
	*(*int32)(unsafe.Add(b, uint32(a))) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = 2
	l = m.G1
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = l + 76398
	f = m.G2
	h = 32
	i = base.I64_extend_i32_u(f+28) << (uint(h) % 64)
	g = 8
	*(*int64)(unsafe.Add(b, uint32(a)+48)) = i | base.I64_extend_i32_u(a+g)
	*(*int64)(unsafe.Add(b, uint32(a)+40)) = i | base.I64_extend_i32_u(a)
	*(*int64)(unsafe.Add(b, uint32(a)+32)) = base.I64_extend_i32_u(f+g)<<(uint(h)%64) | base.I64_extend_i32_u(a+16)
	n = m.G1
	Fn217(m, n+2585, a+32, d+596552)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3933(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.T0[d].(func(*base.Module, int32, int32))(m, b, l1)
	a = m.M
	return
}
func Fn3938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, c, i, p, b, e, j, k, q, l, n, f, g, r, s, t int32
	var u, v, d, w, h int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l2) <= uint32(o-c) {
		goto c
	}
	i = 1
	p = m.G0
	b = p - 16
	m.G0 = b
	e = l2 + c
	if uint32(l2) <= uint32(e) {
		goto d
	}
	j = 0
	Fn257(m, j, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h + l2
	return 0
b:
	if l2 == 0 {
		h = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, w+d, l1, l2)
	h = d
	goto a
c:
	if l2 == 0 {
		h = c
		goto a
	}
	d = c
	goto b
e:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = v
	goto b
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 8
	n = k << 1
	if uint32(e) < uint32(n) {
		goto f
	}
	f = e
g:
	if uint32(f) < uint32(l) {
		goto h
	}
	g = f
i:
	Fn3910(m, b+4, k, q, g, i, i)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto j
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn257(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	f = n
	goto g
h:
	g = l
	goto i
j:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	m.G0 = b + 16
	goto e
}
func Fn3942(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, d, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	e = Fn439(m, l1, c, d)
	a = m.M
	return e
}
