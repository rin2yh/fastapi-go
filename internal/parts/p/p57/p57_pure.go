//go:build !arm64 && !amd64

package p57

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/parts/p/p56"
	"unsafe"
)

func Fn229(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, c, x, g, k, y, l, z, A, e, B, C, D, E, F, f int32
	var n, G, o, b, H, I, h, p, q, J, d, K, r, L, N, O int32
	var s, t, P, Q, i, R, u, j, v int32
	var S, T, U, V int64
	w = m.G0
	c = w - 48
	m.G0 = c
	x = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	if g <= -1 {
		goto a
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = g + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if y == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	l = 0
	z = m.G2
	A = Fn515(m, l0, z+11)
	a = m.M
	if A == l {
		s = l
		goto c
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto d
	}
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(e)+4))
	D = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[2])))
	if D == 2 {
		goto e
	}
	Fn187(m, c+47)
	a = m.M
e:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[3])))
	if C == F {
		goto f
	}
	f = c + 8
	n = 0
	G = m.G0
	o = 48
	b = G - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn3039(m, b+36, b+47)
	a = m.M
	S = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = V
	m.G0 = b + o
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if I != 1 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+32))
	p = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if p != 0 {
		goto i
	}
	m.Env.PyErr_SetRaisedException(m, h)
	a = m.M
j:
	s = -1
c:
	t = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0]))) = P + -1
	m.G0 = c + 48
	return s
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Q = m.G0
	i = Q - 16
	m.G0 = i
	if g != -1 {
		goto k
	}
	R = m.G2
	u = 8
	j = m.G1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(R+u)<<32 | base.I64_extend_i32_u(j+525876)
	Fn217(m, j+3861, i+u, j+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn189(m, c+8)
	a = m.M
	goto g
i:
	N = *(*int32)(unsafe.Add(a, uint32(h+4)))
	O = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Fn190(m, p, N, O)
	a = m.M
	goto j
h:
	q = m.G1
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = q + 205295
	K = m.G2
	r = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(K+r)<<32 | base.I64_extend_i32_u(d)
	L = m.G1
	Fn217(m, L+3861, d+r, q+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	v = m.G1
	Fn217(m, v+205496, 125, v+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn236(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, d, j, k, l, n, o, e, p, q, r, c, s, f, t int32
	var g, h, u int64
	i = m.G0
	b = i - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if d == 0 {
		n = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(n+8)<<32 | base.I64_extend_i32_u(l1)
		o = m.G1
		Fn214(m, b+16, o+32302, b+48)
		a = m.M
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = d
		j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
		k = m.G2
		g = base.I64_extend_i32_u(k+8) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = g | base.I64_extend_i32_u(l1)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = g | base.I64_extend_i32_u(b+40)
		l = m.G1
		Fn214(m, b+16, l+32299, b+48)
		a = m.M
	}
	e = m.G2
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 12
	h = 32
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(e+34)<<(uint(h)%64) | base.I64_extend_i32_u(b+40)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(e+33)<<(uint(h)%64) | base.I64_extend_i32_u(b+16)
	p = m.G1
	Fn214(m, b+28, p+33609, b+48)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if q == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(b)+20))
		m.Env.Free(m, r)
		a = m.M
	}
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
		u = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(c))) = u
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
		t = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = t + 525828
		m.G0 = b + 64
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, b, e, j, k, l, n, o, p, q, r, s, c, t, f, u int32
	var d, g, h, v int64
	i = m.G0
	b = i - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	e = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if e == 0 {
		n = m.G2
		g = base.I64_extend_i32_u(n+8) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = g | base.I64_extend_i32_u(l1)
		o = m.G1
		Fn214(m, b+16, o+32302, b+48)
		a = m.M
		h = g
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
		j = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
		k = m.G2
		d = base.I64_extend_i32_u(k+8) << 32
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = d | base.I64_extend_i32_u(l1)
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = d | base.I64_extend_i32_u(b+40)
		l = m.G1
		Fn214(m, b+16, l+32299, b+48)
		a = m.M
		h = d
	}
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = h | base.I64_extend_i32_u(b+8)
	p = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(p+33)<<32 | base.I64_extend_i32_u(b+16)
	q = m.G1
	Fn214(m, b+28, q+33568, b+48)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if r == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(b)+20))
		m.Env.Free(m, s)
		a = m.M
	}
	c = m.Env.Malloc(m, int32(12))
	a = m.M
	if c != 0 {
		t = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
		v = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(c))) = v
		f = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(f)
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(f)
		u = m.G1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u + 525828
		m.G0 = b + 64
		return
	}
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn282(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var o, I, c, p, q, f, r, J, d, s, t, u, j, v, w, K int32
	var L, k, N, g, O, P, Q, R, S, h, x, T, y, b, U, i int32
	var z, V, e, A, B, C, l, D, E, W, X, Y, n, F, G, Z int32
	var aa, ab, ac, ad, ae, af, ag, ah, H int64
	o = 0
	I = m.G0
	c = I - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	p = m.Env.PyDict_GetItemRef(m, l2, l3, c+12)
	a = m.M
	if p < o {
		goto d
	}
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(f) < 9 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if r != f {
		k = r
		goto b
	}
	J = m.G0
	d = J - 16
	m.G0 = d
	s = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(s) < 9 {
		u = s
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if t < 0 {
		goto g
	}
	u = t
f:
	Fn295(m, d+8, l1, int32(1)<<(uint(32-base.I32_clz(u))%32))
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if j == -1 {
		goto h
	}
	if j != 0 {
		goto i
	}
	v = m.G1
	Fn296(m, v+202154, 17, v+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn193(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = c + 64
	return
a:
	H = 0
	goto c
e:
	z = l1 + 4
	if f == 8 {
		goto k
	}
	n = l1 + 36
	F = f
	G = z
l:
	*(*int32)(unsafe.Add(a, uint32(G+F<<2))) = q
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = Z + 1
	goto a
d:
	g = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if g == 0 {
		goto m
	}
	O = m.G1
	P = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(O)+uint32(_consts[2])))
	if Q == 2 {
		goto n
	}
	Fn187(m, c+63)
	a = m.M
n:
	R = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[3])))
	if P == S {
		goto j
	}
	h = c + 24
	x = 0
	T = m.G0
	y = 48
	b = T - y
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(x)
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(U)
	Fn3039(m, b+36, b+47)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	m.G0 = b + y
o:
	i = c + 24
	ae = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ah
	H = 1
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = k + 1
	N = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(N+k<<2))) = q
	goto a
p:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = L
	goto b
i:
	K = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn194(m, j, K)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = m.G1
	Fn191(m, w+202154, 17, w+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = d + 16
	goto p
m:
	Fn189(m, c+24)
	a = m.M
	goto o
k:
	V = m.G0
	e = V - 16
	m.G0 = e
	A = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if uint32(A) < 9 {
		C = A
		goto q
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B < 0 {
		goto r
	}
	C = B
q:
	Fn295(m, e+8, l1, int32(1)<<(uint(32-base.I32_clz(C))%32))
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if l == -1 {
		goto s
	}
	if l != 0 {
		goto t
	}
	D = m.G1
	Fn296(m, D+202154, 17, D+523728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = z
	F = X
	G = Y
	goto l
t:
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Fn194(m, l, W)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	E = m.G1
	Fn191(m, E+202154, 17, E+523988)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.G0 = e + 16
	goto u
}
func Fn287(m *base.Module, l0 int32) {
	a := m.M
	var c, b, d, p, e, f, g, q, r, F, s, h, i, j, t, u int32
	var v, k, l, w, x, y, z, A, n, B, o, C, D, E int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if b == d {
	} else {
		if 8 < uint32(c) {
			F = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			s = b
			h = F + b<<2
			for {
				i = s + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+40)) = i
				j = *(*int32)(unsafe.Add(a, uint32(h)))
				t = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < t {
				} else {
					u = t + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = u
					if u != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, j)
						a = m.M
					}
				}
				if d != i {
					s = i
					h = h + 4
					continue
				}
				break
				break
			}
		} else {
			p = b
			e = b<<2 + l0 + 4
			for {
				f = p + 1
				*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
				g = *(*int32)(unsafe.Add(a, uint32(e)))
				q = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < q {
				} else {
					r = q + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = r
					if r != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, g)
						a = m.M
					}
				}
				if d != f {
					p = f
					e = e + 4
					continue
				}
				break
				break
			}
		}
	}
	if 8 < uint32(c) {
		z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		if A == 0 {
		} else {
			n = z
			B = A
			for {
				o = *(*int32)(unsafe.Add(a, uint32(n)))
				C = *(*int32)(unsafe.Add(a, uint32(o)))
				if 1073741823 < C {
				} else {
					D = C + -1
					*(*int32)(unsafe.Add(a, uint32(o))) = D
					if D != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, o)
						a = m.M
					}
				}
				E = B + -1
				if E != 0 {
					n = n + 4
					B = E
					continue
				}
				break
				break
			}
		}
		m.Env.Free(m, z)
		a = m.M
	} else {
		if c == 0 {
		} else {
			v = c
			k = l0 + 4
			for {
				l = *(*int32)(unsafe.Add(a, uint32(k)))
				w = *(*int32)(unsafe.Add(a, uint32(l)))
				if 1073741823 < w {
				} else {
					x = w + -1
					*(*int32)(unsafe.Add(a, uint32(l))) = x
					if x != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, l)
						a = m.M
					}
				}
				y = v + -1
				if y != 0 {
					v = y
					k = k + 4
					continue
				}
				break
				break
			}
		}
	}
	return
}
func Fn332(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, b, p, q, h, r, s, t, u, v, j, f, g, e, d, i int32
	var w, c, k, l, x int32
	var y, z, A, B, n int64
	o = m.G0
	b = o - 96
	m.G0 = b
	if l0 != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = b + 96
	return d
c:
	y = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	i = m.G1
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 475994
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + 492800
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	k = m.G2
	n = 32
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(k+28)<<(uint(n)%64) | base.I64_extend_i32_u(c+l)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(k+l)<<(uint(n)%64) | base.I64_extend_i32_u(c)
	x = m.G1
	Fn217(m, x+3518, c+16, i+494848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = m.Env.PyIter_Check(m, p)
	a = m.M
	if !(q <= 0) {
		d = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 15
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h + 202508
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = h + 43446
	r = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[4])))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 95
	if r != 2 {
		goto d
	}
	s = m.G1
	j = s + 604884
e:
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < e {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e + 1
	if e == 1073741823 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	if e != 0 {
		d = f
		goto a
	}
	m.Env.X_Py_Dealloc(m, g)
	a = m.M
	d = f
	goto a
d:
	t = m.G1
	Fn449(m, b+48, t+604880, b)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if u != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+52))
	j = v
	goto e
}
func Fn432(m *base.Module, l0 int32) {
	a := m.M
	var A, f, j, B, C, D, E, b, k, e, F, l, n, o, G, c int32
	var H, p, I, q, r, J, d, K, s, L, N, g, O, t, h, u int32
	var P, i, v, w, x, y, z, Q int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	A = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	if f <= -1 {
		goto d
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = f + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[1]))))
	if B == 0 {
		goto e
	}
	Fn186(m)
	a = m.M
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if C == 0 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	m.Env.Free(m, D)
	a = m.M
f:
	E = m.G9
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto h
	}
	F = m.G8
	if b == F {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		i = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if n != 0 {
		i = n
		goto a
	}
	o = m.G1
	G = m.G0
	c = G - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 206097
	H = m.G2
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(H+p)<<32 | base.I64_extend_i32_u(c)
	I = m.G1
	Fn217(m, I+3861, c+p, o+526332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	z = m.G1
	Q = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0]))) = Q + -1
	return
h:
	P = m.G1
	Fn167(m, P+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	N = m.G0
	g = N - 16
	m.G0 = g
	if f != -1 {
		goto j
	}
	O = m.G2
	t = 8
	h = m.G1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(O+t)<<32 | base.I64_extend_i32_u(h+525876)
	Fn217(m, h+3861, g+t, h+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if q != 0 {
		i = q
		goto a
	}
	r = m.G1
	J = m.G0
	d = J - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 206117
	K = m.G2
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(K+s)<<32 | base.I64_extend_i32_u(d)
	L = m.G1
	Fn217(m, L+3861, d+s, r+526348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn434(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, r, i, s, j, d, t, k, l, u, n, f, c int32
	var e, g, h int32
	var v, w, x, y int64
	o = m.G0
	b = o - 48
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p)+87)))
	if q&16 != 0 {
		goto c
	}
	r = m.G6
	i = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < i {
		goto d
	}
	s = m.G6
	*(*int32)(unsafe.Add(a, uint32(s))) = i + 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = j + 1
e:
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto f
	}
	t = m.G6
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(k)
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = u + 526564
	h = l
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 48
	return
g:
	Fn194(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	n = m.Env.PyUnicode_AsUTF8AndSize(m, l1, b+44)
	a = m.M
	if n == 0 {
		Fn239(m, b+8)
		a = m.M
		v = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
		f = b + 16
		w = *(*int64)(unsafe.Add(a, uint32(f)))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = w
		x = *(*int64)(unsafe.Add(a, uint32(f)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
		y = *(*int64)(unsafe.Add(a, uint32(f)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = y
		h = 1
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+44))
	if c != 0 {
		goto h
	}
	g = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	h = 0
	goto a
h:
	e = m.Env.Malloc(m, c)
	a = m.M
	if e == 0 {
		goto g
	}
	if c == 0 {
		g = e
		goto b
	}
	base.MemoryCopy(m, e, n, c)
	g = e
	goto b
}
func Fn460(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var ad, h, I, J, K, b, L, ae, x, af, i, e, N, y, p, z int32
	var ag, ah, ai, l, O, A, f, q, r, s, P, aj, ak, B, al, am int32
	var C, Q, R, an, t, D, S, ao, E, ap, F, aq, G, n, u, ar int32
	var T, o, as, U, at, v, au, c, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, V, k, aE, aF, H, W, aG, j, X, Y, aH int32
	var g, d, w, Z, aa, ab, aI, ac int64
	ad = m.G0
	h = ad - 32
	m.G0 = h
	I = 3
	J = base.I32_div_u_s(l2, I)
	K = J << 2
	if l2-J*I != 0 {
		goto j
	}
	b = K
k:
	if b <= -1 {
		goto l
	}
	if b != 0 {
		goto m
	}
	L = 1
	ae = Fn824(m, l1, l2, L, 0)
	a = m.M
	i = ae
	e = L
n:
	if uint32(b) < uint32(i) {
		goto o
	}
	N = 0
	y = (N - i) & 3
	if y == N {
		goto d
	}
	p = b - i
	if b == i {
		goto e
	}
	z = e + i
	ag = 61
	*(*uint8)(unsafe.Add(a, uint32(z))) = uint8(ag)
	if y == 1 {
		goto d
	}
	if p == 1 {
		goto e
	}
	ah = 61
	*(*uint8)(unsafe.Add(a, uint32(z)+1)) = uint8(ah)
	if y == 2 {
		goto d
	}
	if p == 2 {
		goto e
	}
	ai = 61
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(ai)
d:
	l = h + 12
	if b == 0 {
		goto h
	}
	O = b + -7
	if uint32(b) < uint32(O) {
		goto p
	}
	A = O
q:
	f = 0
r:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e+f))))
	r = base.I32_extend8_s(q)
	if r < 0 {
		goto s
	}
	if ((e+3)&-4-e-f)&3 != 0 {
		goto t
	}
	if uint32(A) <= uint32(f) {
		n = f
		goto i
	}
	s = f
u:
	P = e + s
	aj = *(*int32)(unsafe.Add(a, uint32(P+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(P)))
	if (aj|ak)&-2139062144 != 0 {
		n = s
		goto i
	}
	B = s + 8
	if uint32(B) < uint32(A) {
		s = B
		goto u
	}
	n = B
i:
	if uint32(b) <= uint32(n) {
		o = n
		goto b
	}
	u = n
v:
	ar = int32(*(*int8)(unsafe.Add(a, uint32(e+u))))
	if ar < 0 {
		o = u
		goto b
	}
	T = u + 1
	if b != T {
		u = T
		goto v
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
w:
	as = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if as != 1 {
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = b
		m.G0 = h + 32
		return
	}
	aI = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aI
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	H = m.G1
	W = 12
	aG = m.G0
	j = aG - 32
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(j))) = H + 42178
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = H + 494112
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = h + W
	X = m.G2
	ac = 32
	Y = 8
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(X+28)<<(uint(ac)%64) | base.I64_extend_i32_u(j+Y)
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = base.I64_extend_i32_u(X+Y)<<(uint(ac)%64) | base.I64_extend_i32_u(j)
	aH = m.G1
	Fn217(m, aH+3518, j+16, H+494128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aC = m.G1
	aD = m.G0
	V = 32
	k = aD - V
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = p
	aE = m.G2
	ab = base.I64_extend_i32_u(aE+V) << 32
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = ab | base.I64_extend_i32_u(k+8)
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = ab | base.I64_extend_i32_u(k+12)
	aF = m.G1
	Fn217(m, aF+1375, k+16, aC+493760)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	at = m.G1
	v = at + 493776
	au = m.G0
	c = au - 32
	m.G0 = c
	if uint32(b) < uint32(i) {
		goto x
	}
	if uint32(b) < uint32(b) {
		goto y
	}
	av = m.G2
	w = base.I64_extend_i32_u(av+32) << 32
	if uint32(i) <= uint32(b) {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	aw = m.G1
	Fn217(m, aw+1206, c+16, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	Fn194(m, 1, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	U = m.G1
	Fn217(m, U+202154, 35, U+521508)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	b = K + 4
	goto k
m:
	x = m.Env.Calloc(m, b, int32(1))
	a = m.M
	if x == 0 {
		goto A
	}
	af = Fn824(m, l1, l2, x, b)
	a = m.M
	i = af
	e = x
	goto n
p:
	A = 0
	goto q
b:
	if uint32(o) < uint32(b) {
		f = o
		goto r
	}
	goto h
t:
	o = f + 1
	goto b
s:
	g = 1103806595072
	al = m.G1
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+76402+q))))
	switch am + -2 {
	case 0:
		goto B
	case 1:
		goto C
	case 2:
		goto D
	default:
		d = g
	}
a:
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = d | base.I64_extend_i32_u(f)
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto w
f:
	o = G + 1
	goto b
c:
	F = f + 2
	if uint32(b) <= uint32(F) {
		d = 0
		goto a
	}
	aq = int32(*(*int8)(unsafe.Add(a, uint32(e+F))))
	if aq <= -65 {
		G = F
		goto f
	}
	d = 2203318222848
	goto a
E:
	D = int32(*(*int8)(unsafe.Add(a, uint32(e+R))))
	switch q + -240 {
	case 0:
		goto F
	default:
	case 4:
		goto G
	}
	if 2 < uint32((r+15)&255) {
		d = g
		goto a
	}
	if D < -64 {
		goto g
	}
	d = g
	goto a
H:
	t = int32(*(*int8)(unsafe.Add(a, uint32(e+Q))))
	switch q + -224 {
	case 0:
		goto I
	default:
	case 13:
		goto J
	}
	if uint32((r+31)&255) < 12 {
		goto K
	}
	if r&-2 != -18 {
		d = g
		goto a
	}
	if t < -64 {
		goto c
	}
	d = g
	goto a
L:
	an = int32(*(*int8)(unsafe.Add(a, uint32(e+C))))
	if -65 < an {
		d = g
		goto a
	}
	G = C
	goto f
D:
	R = f + 1
	if uint32(R) < uint32(b) {
		goto E
	}
	d = 0
	goto a
C:
	Q = f + 1
	if uint32(Q) < uint32(b) {
		goto H
	}
	d = 0
	goto a
B:
	C = f + 1
	if uint32(C) < uint32(b) {
		goto L
	}
	d = 0
	goto a
J:
	if -97 < t {
		d = g
		goto a
	}
	goto c
I:
	if t&-32 == -96 {
		goto c
	}
	d = g
	goto a
K:
	if t < -64 {
		goto c
	}
	d = g
	goto a
g:
	S = f + 2
	if uint32(S) < uint32(b) {
		goto M
	}
	d = 0
	goto a
G:
	if -113 < D {
		d = g
		goto a
	}
	goto g
F:
	if uint32((D+112)&255) < 48 {
		goto g
	}
	d = g
	goto a
M:
	ao = int32(*(*int8)(unsafe.Add(a, uint32(e+S))))
	if !(ao <= -65) {
		d = 2203318222848
		goto a
	}
	E = f + 3
	if uint32(b) <= uint32(E) {
		d = 0
		goto a
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(e+E))))
	if ap < -64 {
		G = E
		goto f
	}
	d = 3302829850624
	goto a
z:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = w | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = w | base.I64_extend_i32_u(c+8)
	aB = m.G1
	Fn217(m, aB+1881, c+16, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	az = m.G2
	aa = base.I64_extend_i32_u(az+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aa | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aa | base.I64_extend_i32_u(c+8)
	aA = m.G1
	Fn217(m, aA+1881, c+16, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	ax = m.G2
	Z = base.I64_extend_i32_u(ax+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z | base.I64_extend_i32_u(c+8)
	ay = m.G1
	Fn217(m, ay+1824, c+16, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn484(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, h, p, q, d, r, i, s, j, e, f, t, c, k, l int32
	var u int32
	var g, v, w, x, y, z, A, n int64
	o = m.G0
	b = o - 80
	m.G0 = b
	Fn1330(m, b+8, l1)
	a = m.M
	g = *(*int64)(unsafe.Add(a, uint32(b)+16))
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if v != 1 {
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
	e = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 80
	return
c:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = m.G1
	t = m.G0
	c = t - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 79
	k = m.G2
	n = 32
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(k+28)<<(uint(n)%64) | base.I64_extend_i32_u(c+l)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(k+l)<<(uint(n)%64) | base.I64_extend_i32_u(c)
	u = m.G1
	Fn217(m, u+3518, c+16, f+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if !(4294967295 < uint64(g)) {
		*(*uint32)(unsafe.Add(a, uint32(l0)+4)) = uint32(g)
		e = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = 4294967296
	h = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 64
	p = Fn439(m, b+8, h+85941, 38)
	a = m.M
	if p != 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = q
	z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = z
	d = m.Env.Malloc(m, int32(12))
	a = m.M
	if d == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	A = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d))) = A
	i = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(i)
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s + 526548
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = d
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(i)
	e = j
	goto a
}
func Fn515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, p, q, b, c, r, s, t, u, n, i, d, v, e, w, x int32
	var y, o, f, j, G, k, l, z, A, B, C, D, E, F, h int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = p + 1
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if q == l1 {
		n = g
		i = q
		goto b
	}
	b = g
i:
	c = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if c != 0 {
		goto j
	}
	k = 0
	l = b
k:
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < z {
		h = k
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = A
	if A == 0 {
		E = k
		F = l
		goto c
	}
	h = k
a:
	return h
c:
	m.Env.X_Py_Dealloc(m, F)
	a = m.M
	h = E
	goto a
l:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		h = 0
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	D = 0
	if C != 0 {
		h = D
		goto a
	}
	E = D
	F = f
	goto c
b:
	if i != l1 {
		f = n
		j = i
		goto d
	}
	d = n
	v = i
m:
	e = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if e != 0 {
		goto n
	}
	f = d
	j = v
d:
	if j == 0 {
		goto l
	}
	G = m.T0[j].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	k = G
	l = f
	goto k
o:
	n = c
	i = u
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
p:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if u != l1 {
		b = c
		goto i
	}
	goto o
f:
	f = e
	j = o
	goto d
n:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = w + 1
q:
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto g
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto g
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
g:
	o = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if o == l1 {
		d = e
		v = o
		goto m
	}
	goto f
	goto f
}
func Fn527(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, e, w, d, f, k, g, h, c, x, y, z, i, l, j, n int32
	var o, p, A, B, q, r, s, t, u, C, b, D int32
	var E, F, G, H int64
	v = m.G0
	e = v - 16
	m.G0 = e
	w = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d != 0 {
		goto c
	}
	f = 0
	q = w + 206680
	r = f
	s = f
	t = f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	E = *(*int64)(unsafe.Add(a, uint32(l1)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	m.G0 = e + 16
	return
b:
	Fn2748(m, c, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = m.G1
	C = m.G0
	b = C - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u + 86859
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = u + 523016
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	k = d + 1
	if 536870911 < uint32(k) {
		goto a
	}
	g = k << 3
	h = d + 9
	c = g + h
	if uint32(c) < uint32(g) {
		goto a
	}
	if 2147483640 < uint32(c) {
		goto a
	}
	if c != 0 {
		goto e
	}
	l = 8
f:
	j = l + g
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h == 0 {
		goto g
	}
	base.MemoryCopy(m, j, n, h)
g:
	o = d<<3 + 8
	if o == 0 {
		goto h
	}
	p = (d ^ -1) << 3
	base.MemoryCopy(m, j+p, n+p, o)
h:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	q = j
	r = d
	s = B
	t = A
	goto d
e:
	if 7 < uint32(c) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	x = m.Env.Posix_memalign(m, e+12, int32(8), c)
	a = m.M
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = y
j:
	if i == 0 {
		goto b
	}
	l = i
	goto f
i:
	z = m.Env.Malloc(m, c)
	a = m.M
	i = z
	goto j
}
func Fn549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, c, k, f, r, s, t, u, v, g, l, w, n, b, x, h int32
	var o, y, z, i, A, e, B, C, D, p, d, j int32
	var E, F, G, H, I, J, K, L int64
	q = m.G0
	c = q - 48
	m.G0 = c
	if l3&255 != 1 {
		goto b
	}
	k = m.Env.PyObject_IsInstance(m, l2, l1)
	a = m.M
	if -1 < k {
		goto d
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto e
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(f)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	if t == 2 {
		goto f
	}
	Fn187(m, c+47)
	a = m.M
f:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if s == v {
		goto g
	}
	g = c + 8
	l = 0
	w = m.G0
	n = 48
	b = w - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(l)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	m.G0 = b + n
h:
	h = c + 8
	I = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	j = 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 48
	return
b:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+87)))
	if z&4 != 0 {
		goto i
	}
	i = 0
	A = m.G16
	e = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741824 <= e {
		d = i
		goto a
	}
	B = m.G16
	*(*int32)(unsafe.Add(a, uint32(B))) = e + 1
	if e == 1073741823 {
		d = i
		goto a
	}
	C = m.G16
	*(*int32)(unsafe.Add(a, uint32(C))) = e
	if e != 0 {
		d = i
		goto a
	}
	D = m.G16
	m.Env.X_Py_Dealloc(m, D)
	a = m.M
	d = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	j = 0
	goto c
g:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if k == 1 {
		goto b
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	j = o
	goto c
e:
	Fn189(m, c+8)
	a = m.M
	goto h
i:
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < p {
		d = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p + 1
	d = l2
	goto a
}
func Fn560(m *base.Module, l0 int32) {
	a := m.M
	var f, d, i, v, b, g, j, w, x, y, k, l, n, o, p, e int32
	var q, z, c, h, r, A, B, C, s, t, u int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if 4 < uint32(f) {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if p == 0 {
		} else {
			e = o + 24
			q = p
			for {
				z = *(*int32)(unsafe.Add(a, uint32(e+-8)))
				if z == 0 {
				} else {
					c = *(*int32)(unsafe.Add(a, uint32(e)))
					h = *(*int32)(unsafe.Add(a, uint32(e+-4)))
					if h == 0 {
						B = m.G1
						C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
						if 0 < C {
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
					} else {
						r = *(*int32)(unsafe.Add(a, uint32(c)))
						if r == 0 {
						} else {
							m.T0[r].(func(*base.Module, int32))(m, h)
							a = m.M
						}
						A = *(*int32)(unsafe.Add(a, uint32(c)+4))
						if A == 0 {
						} else {
							m.Env.Free(m, h)
							a = m.M
						}
					}
				}
				u = q + -1
				if u != 0 {
					e = e + 32
					q = u
					continue
				}
				break
				break
			}
		}
		m.Env.Free(m, o)
		a = m.M
		return
	}
	if f == 0 {
	} else {
		d = l0 + 32
		i = f
		for {
			v = *(*int32)(unsafe.Add(a, uint32(d+-8)))
			if v == 0 {
			} else {
				b = *(*int32)(unsafe.Add(a, uint32(d)))
				g = *(*int32)(unsafe.Add(a, uint32(d+-4)))
				if g == 0 {
					x = m.G1
					y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
					if 0 < y {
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
					} else {
						Fn224(m, b)
						a = m.M
					}
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(b)))
					if j == 0 {
					} else {
						m.T0[j].(func(*base.Module, int32))(m, g)
						a = m.M
					}
					w = *(*int32)(unsafe.Add(a, uint32(b)+4))
					if w == 0 {
					} else {
						m.Env.Free(m, g)
						a = m.M
					}
				}
			}
			n = i + -1
			if n != 0 {
				d = d + 32
				i = n
				continue
			}
			break
			break
		}
	}
	return
}
func Fn599(m *base.Module, l0 int32) {
	a := m.M
	var A, f, j, B, C, b, k, e, D, l, n, o, E, c, F, p int32
	var G, q, r, H, d, I, s, J, K, g, L, t, h, u, N, i int32
	var v, w, x, y, z, O int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	A = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	if f <= -1 {
		goto d
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = f + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[1]))))
	if B == 0 {
		goto e
	}
	Fn186(m)
	a = m.M
e:
	Fn422(m, l0+36)
	a = m.M
	C = m.G9
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto g
	}
	D = m.G8
	if b == D {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		i = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if n != 0 {
		i = n
		goto a
	}
	o = m.G1
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 206097
	F = m.G2
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(F+p)<<32 | base.I64_extend_i32_u(c)
	G = m.G1
	Fn217(m, G+3861, c+p, o+526332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	z = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0]))) = O + -1
	return
g:
	N = m.G1
	Fn167(m, N+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G0
	g = K - 16
	m.G0 = g
	if f != -1 {
		goto i
	}
	L = m.G2
	t = 8
	h = m.G1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(L+t)<<32 | base.I64_extend_i32_u(h+525876)
	Fn217(m, h+3861, g+t, h+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if q != 0 {
		i = q
		goto a
	}
	r = m.G1
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 206117
	I = m.G2
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(I+s)<<32 | base.I64_extend_i32_u(d)
	J = m.G1
	Fn217(m, J+3861, d+s, r+526348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, y, j, d, z, A, k, B, e, C, c, D, l, n, g, o int32
	var E, f, p, q, r, s, t, F, u, G, h, v, H, w, x, b int32
	var I int32
	i = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = -1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = j
e:
	z = m.G2
	A = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if A != z+63 {
		goto f
	}
	k = d
g:
	B = m.G2
	e = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if e != 0 {
		goto h
	}
	l = 0
	n = B + 63
i:
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if l != 0 {
		f = g
		goto b
	}
	if g == 0 {
		o = n
		goto c
	}
	f = g
b:
	if f != 0 {
		b = f
		goto a
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if q == 0 {
		goto j
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
j:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if s == 0 {
		goto k
	}
	t = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, s, l2)
	a = m.M
	if t != 0 {
		b = t
		goto a
	}
k:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if F&1 != 0 {
		goto l
	}
	b = 0
a:
	I = m.G1
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[0]))) = y
	return b
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if p != 0 {
		d = p
		goto e
	}
	goto d
c:
	E = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	f = E
	goto b
m:
	if c == 0 {
		goto d
	}
	o = c
	goto c
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e)+85)))
	if D&2 != 0 {
		goto m
	}
	l = base.B2i32(c == 0)
	n = c
	goto i
h:
	C = m.G2
	c = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if c == C+63 {
		k = e
		goto g
	}
	goto n
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if u == 0 {
		b = 0
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	h = G
	v = u << 2
o:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	w = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, H, l2)
	a = m.M
	if w != 0 {
		b = w
		goto a
	}
	x = v + -4
	if x != 0 {
		h = h + 4
		v = x
		goto o
	}
	b = 0
	goto a
}
func Fn623(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, d, e, g, w, x, y int32
	var h, i, f, z, c, j, k, A int32
	var B, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = o + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 12
	p = Fn438(m, l1, b+24)
	a = m.M
	if p != 0 {
		f = m.G1
		z = m.G0
		c = z - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 461977
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 495508
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
		j = m.G2
		l = 32
		k = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(j+28)<<(uint(l)%64) | base.I64_extend_i32_u(c+k)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(j+k)<<(uint(l)%64) | base.I64_extend_i32_u(c)
		A = m.G1
		Fn217(m, A+3518, c+16, f+594668)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+20))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
		B = *(*int64)(unsafe.Add(a, uint32(b)+12))
		*(*int64)(unsafe.Add(a, uint32(b))) = B
		r = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(r+33)<<32 | base.I64_extend_i32_u(b)
		s = m.G1
		Fn214(m, l0, s+3861, b+24)
		a = m.M
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		if t == 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)+4))
			m.Env.Free(m, u)
			a = m.M
		}
		v = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if v == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
			e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			if e == 0 {
				x = m.G1
				y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
				if 0 < y {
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
				} else {
					Fn224(m, d)
					a = m.M
				}
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(d)))
				if g == 0 {
				} else {
					m.T0[g].(func(*base.Module, int32))(m, e)
					a = m.M
				}
				w = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if w == 0 {
				} else {
					m.Env.Free(m, e)
					a = m.M
				}
			}
		}
		m.G0 = b + 48
		return
	}
}
func Fn626(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, u, v, w, d, e, g, x, y int32
	var z, h, i, f, A, c, j, k, B int32
	var C, D, l int64
	n = m.G0
	b = n - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = o + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	p = Fn438(m, l1, b+28)
	a = m.M
	if p != 0 {
		f = m.G1
		A = m.G0
		c = A - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = f + 461977
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 495508
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
		j = m.G2
		l = 32
		k = 8
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(j+28)<<(uint(l)%64) | base.I64_extend_i32_u(c+k)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(j+k)<<(uint(l)%64) | base.I64_extend_i32_u(c)
		B = m.G1
		Fn217(m, B+3518, c+16, f+594668)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = q
		C = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b))) = C
		r = m.G2
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(r+33)<<32 | base.I64_extend_i32_u(b)
		s = m.G1
		Fn214(m, b+28, s+3861, b+16)
		a = m.M
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		if t == 0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(b)+4))
			m.Env.Free(m, u)
			a = m.M
		}
		v = *(*int32)(unsafe.Add(a, uint32(b)+36))
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = v
		D = *(*int64)(unsafe.Add(a, uint32(b)+28))
		*(*int64)(unsafe.Add(a, uint32(l0))) = D
		w = *(*int32)(unsafe.Add(a, uint32(l1)+16))
		if w == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l1)+24))
			e = *(*int32)(unsafe.Add(a, uint32(l1)+20))
			if e == 0 {
				y = m.G1
				z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[0])))
				if 0 < z {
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
				} else {
					Fn224(m, d)
					a = m.M
				}
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(d)))
				if g == 0 {
				} else {
					m.T0[g].(func(*base.Module, int32))(m, e)
					a = m.M
				}
				x = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if x == 0 {
				} else {
					m.Env.Free(m, e)
					a = m.M
				}
			}
		}
		m.G0 = b + 48
		return
	}
}
func Fn701(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, T, b, U, V, k, h, W, d, l, C, D, X, E, F, n int32
	var o, Y, Z, aa, ab, ac, p, G, ad, ae, af, g, ag, q, ah, ai int32
	var aj, r, s, ak, t, i, H, al, e, am, an, u, I, j, J, K int32
	var ao, ap, aq, L, v, w, x, N, f, ar, y, as, z, at, au, av int32
	var aw, ax, ay, az, O, aA, aB, aC, A, aD, c, P, Q, aE int32
	var B, aF, aG, R int64
	S = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(S)
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != k {
		p = k
		goto b
	}
	h = 1
	W = m.G0
	d = W - 16
	m.G0 = d
	l = h + k
	if uint32(h) <= uint32(l) {
		goto d
	}
	C = 0
	Fn257(m, C, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + G
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = 91
	*(*uint8)(unsafe.Add(a, uint32(ad+p))) = uint8(ae)
	if l2 != G {
		goto e
	}
	if l3 == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	af = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 64
	return
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = ac
	goto b
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = 8
	F = D << 1
	if uint32(l) < uint32(F) {
		goto h
	}
	n = l
i:
	if uint32(n) < uint32(E) {
		goto j
	}
	o = n
k:
	Fn259(m, d+4, D, X, o, h, h)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y != 1 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, Z, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = F
	goto i
j:
	o = E
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	m.G0 = d + 16
	goto g
m:
	A = m.G1
	aD = m.G0
	c = aD - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	P = m.G2
	R = 32
	Q = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(P+28)<<(uint(R)%64) | base.I64_extend_i32_u(c+Q)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(P+Q)<<(uint(R)%64) | base.I64_extend_i32_u(c)
	aE = m.G1
	Fn217(m, aE+3518, c+16, A+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = l1 + 12
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if ah != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = ai
a:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != f {
		z = f
		goto o
	}
	y = 1
	Fn255(m, l1, f, y, y, y)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = as
o:
	at = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = 93
	*(*uint8)(unsafe.Add(a, uint32(au+z))) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw == 255 {
		goto p
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ay = Fn756(m, b+24, b+44)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	aF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	if B&255 != 3 {
		goto q
	}
	O = base.I32_wrap_i64(int64(uint64(B) >> 32))
	aA = *(*int32)(unsafe.Add(a, uint32(O)+12))
	m.T0[aA].(func(*base.Module, int32))(m, O)
	a = m.M
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	aG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto c
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj != r {
		t = r
		goto r
	}
	s = 1
	Fn255(m, l1, r, s, s, s)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = ak
r:
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = 10
	*(*uint8)(unsafe.Add(a, uint32(H+t))) = uint8(al)
	if q == 0 {
		f = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = i
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = an
	I = q
	j = i
	J = H
s:
	if uint32(e) <= uint32(u-j) {
		L = u
		v = j
		w = J
		goto t
	}
	K = 1
	Fn255(m, l1, j, e, K, K)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = ap
	v = aq
	w = ao
t:
	if e == 0 {
		goto u
	}
	base.MemoryCopy(m, w+v, am, e)
u:
	x = v + e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	N = I + -1
	if N != 0 {
		u = L
		I = N
		j = x
		J = w
		goto s
	}
	f = x
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn704(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, S, b, T, U, k, h, V, d, l, C, D, W, E, F, n int32
	var o, X, Y, Z, aa, ab, p, ac, ad, ae, g, af, q, ag, ah, ai int32
	var r, s, aj, t, i, G, ak, e, al, am, u, H, j, I, J, an int32
	var ao, ap, K, v, w, x, L, f, aq, y, ar, z, as, at, au, av int32
	var aw, ax, ay, N, az, aA, aB, A, aC, c, O, P, aD int32
	var B, aE, aF, Q int64
	R = 0
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(R)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U != k {
		p = k
		goto b
	}
	h = 1
	V = m.G0
	d = V - 16
	m.G0 = d
	l = h + k
	if uint32(h) <= uint32(l) {
		goto d
	}
	C = 0
	Fn257(m, C, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = 123
	*(*uint8)(unsafe.Add(a, uint32(ac+p))) = uint8(ad)
	if l2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ae = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 64
	return
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = ab
	goto b
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = 8
	F = D << 1
	if uint32(l) < uint32(F) {
		goto g
	}
	n = l
h:
	if uint32(n) < uint32(E) {
		goto i
	}
	o = n
j:
	Fn259(m, d+4, D, W, o, h, h)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 1 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = F
	goto h
i:
	o = E
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aa
	m.G0 = d + 16
	goto f
l:
	A = m.G1
	aC = m.G0
	c = aC - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	O = m.G2
	Q = 32
	P = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(O+28)<<(uint(Q)%64) | base.I64_extend_i32_u(c+P)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(O+P)<<(uint(Q)%64) | base.I64_extend_i32_u(c)
	aD = m.G1
	Fn217(m, aD+3518, c+16, A+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = l1 + 12
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = af + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if ag != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = ah
a:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq != f {
		z = f
		goto n
	}
	y = 1
	Fn255(m, l1, f, y, y, y)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = ar
n:
	as = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + 1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = 125
	*(*uint8)(unsafe.Add(a, uint32(at+z))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if av == 255 {
		goto o
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ax = Fn756(m, b+24, b+44)
	a = m.M
	if ax != 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	if B&255 != 3 {
		goto p
	}
	N = base.I32_wrap_i64(int64(uint64(B) >> 32))
	az = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.T0[az].(func(*base.Module, int32))(m, N)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	aF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto c
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != r {
		t = r
		goto q
	}
	s = 1
	Fn255(m, l1, r, s, s, s)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = aj
q:
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = 10
	*(*uint8)(unsafe.Add(a, uint32(G+t))) = uint8(ak)
	if q == 0 {
		f = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = i
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = am
	H = q
	j = i
	I = G
r:
	if uint32(e) <= uint32(u-j) {
		K = u
		v = j
		w = I
		goto s
	}
	J = 1
	Fn255(m, l1, j, e, J, J)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = ao
	v = ap
	w = an
s:
	if e == 0 {
		goto t
	}
	base.MemoryCopy(m, w+v, al, e)
t:
	x = v + e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	L = H + -1
	if L != 0 {
		u = K
		H = L
		j = x
		I = w
		goto r
	}
	f = x
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn729(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var S, T, b, U, V, k, h, W, d, l, C, D, X, E, F, n int32
	var o, Y, Z, aa, ab, ac, p, G, ad, ae, af, g, ag, q, ah, ai int32
	var aj, r, s, ak, t, i, H, al, e, am, an, u, I, j, J, K int32
	var ao, ap, aq, L, v, w, x, N, f, ar, y, as, z, at, au, av int32
	var aw, ax, ay, az, O, aA, aB, aC, A, aD, c, P, Q, aE int32
	var B, aF, aG, R int64
	S = 0
	T = m.G0
	b = T - 64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(S)
	U = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if V != k {
		p = k
		goto b
	}
	h = 1
	W = m.G0
	d = W - 16
	m.G0 = d
	l = h + k
	if uint32(h) <= uint32(l) {
		goto d
	}
	C = 0
	Fn257(m, C, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + G
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ae = 91
	*(*uint8)(unsafe.Add(a, uint32(ad+p))) = uint8(ae)
	if l2 != G {
		goto e
	}
	if l3 == 0 {
		goto f
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	af = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 64
	return
g:
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = ac
	goto b
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = 8
	F = D << 1
	if uint32(l) < uint32(F) {
		goto h
	}
	n = l
i:
	if uint32(n) < uint32(E) {
		goto j
	}
	o = n
k:
	Fn259(m, d+4, D, X, o, h, h)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Y != 1 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, Z, aa)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	n = F
	goto i
j:
	o = E
	goto k
l:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	m.G0 = d + 16
	goto g
m:
	A = m.G1
	aD = m.G0
	c = aD - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	P = m.G2
	R = 32
	Q = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(P+28)<<(uint(R)%64) | base.I64_extend_i32_u(c+Q)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(P+Q)<<(uint(R)%64) | base.I64_extend_i32_u(c)
	aE = m.G1
	Fn217(m, aE+3518, c+16, A+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = l1 + 12
	ag = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = ag + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if ah != 0 {
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = ai
a:
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ar != f {
		z = f
		goto o
	}
	y = 1
	Fn255(m, l1, f, y, y, y)
	a = m.M
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = as
o:
	at = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(at)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + 1
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = 93
	*(*uint8)(unsafe.Add(a, uint32(au+z))) = uint8(av)
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aw == 255 {
		goto p
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	ax = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = ax + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ay = Fn756(m, b+24, b+44)
	a = m.M
	if ay != 0 {
		goto m
	}
	az = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = az
	aF = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aF
	if B&255 != 3 {
		goto q
	}
	O = base.I32_wrap_i64(int64(uint64(B) >> 32))
	aA = *(*int32)(unsafe.Add(a, uint32(O)+12))
	m.T0[aA].(func(*base.Module, int32))(m, O)
	a = m.M
q:
	aB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aB
	aG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aG
	goto c
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if aj != r {
		t = r
		goto r
	}
	s = 1
	Fn255(m, l1, r, s, s, s)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = ak
r:
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = 10
	*(*uint8)(unsafe.Add(a, uint32(H+t))) = uint8(al)
	if q == 0 {
		f = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = i
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = an
	I = q
	j = i
	J = H
s:
	if uint32(e) <= uint32(u-j) {
		L = u
		v = j
		w = J
		goto t
	}
	K = 1
	Fn255(m, l1, j, e, K, K)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	L = ap
	v = aq
	w = ao
t:
	if e == 0 {
		goto u
	}
	base.MemoryCopy(m, w+v, am, e)
u:
	x = v + e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	N = I + -1
	if N != 0 {
		u = L
		I = N
		j = x
		J = w
		goto s
	}
	f = x
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	aC = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, S, b, T, U, k, h, V, d, l, C, D, W, E, F, n int32
	var o, X, Y, Z, aa, ab, p, ac, ad, ae, g, af, q, ag, ah, ai int32
	var r, s, aj, t, i, G, ak, e, al, am, u, H, j, I, J, an int32
	var ao, ap, K, v, w, x, L, f, aq, y, ar, z, as, at, au, av int32
	var aw, ax, ay, N, az, aA, aB, A, aC, c, O, P, aD int32
	var B, aE, aF, Q int64
	R = 0
	S = m.G0
	b = S - 64
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(l1)+24)) = uint8(R)
	T = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = T + 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if U != k {
		p = k
		goto b
	}
	h = 1
	V = m.G0
	d = V - 16
	m.G0 = d
	l = h + k
	if uint32(h) <= uint32(l) {
		goto d
	}
	C = 0
	Fn257(m, C, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ad = 123
	*(*uint8)(unsafe.Add(a, uint32(ac+p))) = uint8(ad)
	if l2 == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	ae = 256
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(ae)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 64
	return
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = ab
	goto b
d:
	D = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = 8
	F = D << 1
	if uint32(l) < uint32(F) {
		goto g
	}
	n = l
h:
	if uint32(n) < uint32(E) {
		goto i
	}
	o = n
j:
	Fn259(m, d+4, D, W, o, h, h)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if X != 1 {
		goto k
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, Y, Z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = F
	goto h
i:
	o = E
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aa
	m.G0 = d + 16
	goto f
l:
	A = m.G1
	aC = m.G0
	c = aC - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = A + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = A + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	O = m.G2
	Q = 32
	P = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(O+28)<<(uint(Q)%64) | base.I64_extend_i32_u(c+P)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(O+P)<<(uint(Q)%64) | base.I64_extend_i32_u(c)
	aD = m.G1
	Fn217(m, aD+3518, c+16, A+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = l1 + 12
	af = *(*int32)(unsafe.Add(a, uint32(g)+8))
	q = af + -1
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	if ag != 0 {
		goto m
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = ah
a:
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aq != f {
		z = f
		goto n
	}
	y = 1
	Fn255(m, l1, f, y, y, y)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = ar
n:
	as = 255
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z + 1
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = 125
	*(*uint8)(unsafe.Add(a, uint32(at+z))) = uint8(au)
	av = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if av == 255 {
		goto o
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	aw = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aw + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = b + 32
	ax = Fn756(m, b+24, b+44)
	a = m.M
	if ax != 0 {
		goto l
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ay
	aE = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	if B&255 != 3 {
		goto p
	}
	N = base.I32_wrap_i64(int64(uint64(B) >> 32))
	az = *(*int32)(unsafe.Add(a, uint32(N)+12))
	m.T0[az].(func(*base.Module, int32))(m, N)
	a = m.M
p:
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aA
	aF = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = aF
	goto c
m:
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ai != r {
		t = r
		goto q
	}
	s = 1
	Fn255(m, l1, r, s, s, s)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = aj
q:
	i = t + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = i
	G = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = 10
	*(*uint8)(unsafe.Add(a, uint32(G+t))) = uint8(ak)
	if q == 0 {
		f = i
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if e == 0 {
		f = i
		goto a
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = am
	H = q
	j = i
	I = G
r:
	if uint32(e) <= uint32(u-j) {
		K = u
		v = j
		w = I
		goto s
	}
	J = 1
	Fn255(m, l1, j, e, J, J)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ao = *(*int32)(unsafe.Add(a, uint32(l1)))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	K = ao
	v = ap
	w = an
s:
	if e == 0 {
		goto t
	}
	base.MemoryCopy(m, w+v, al, e)
t:
	x = v + e
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = x
	L = H + -1
	if L != 0 {
		u = K
		H = L
		j = x
		I = w
		goto r
	}
	f = x
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	aB = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
}
func Fn794(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, h, i, j, k, r, e, s, f, g, l, t, u, v int32
	var w, x, y, z, n, o, A, B, c, d int32
	p = m.G0
	b = p - 48
	m.G0 = b
	Fn605(m, b+8, l1)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if q != 0 {
		r = m.G1
		e = 5
		s = *(*int32)(unsafe.Add(a, uint32(b)+32))
		if s != 0 {
			f = *(*int32)(unsafe.Add(a, uint32(b)+40))
			g = *(*int32)(unsafe.Add(a, uint32(b)+36))
			if g == 0 {
				w = m.G1
				x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
				if 0 < x {
					z = m.G1
					n = *(*int32)(unsafe.Add(a, uint32(f)))
					if n <= 1073741823 {
						o = n + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = o
						A = m.G1
						if o == 0 {
							m.Env.X_Py_Dealloc(m, f)
							a = m.M
							B = m.G1
							c = e
							d = B + 86084
						} else {
							c = e
							d = A + 86084
						}
					} else {
						c = e
						d = z + 86084
					}
				} else {
					Fn224(m, f)
					a = m.M
					y = m.G1
					c = e
					d = y + 86084
				}
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(f)))
				if l == 0 {
				} else {
					m.T0[l].(func(*base.Module, int32))(m, g)
					a = m.M
				}
				t = m.G1
				u = *(*int32)(unsafe.Add(a, uint32(f)+4))
				if u != 0 {
					m.Env.Free(m, g)
					a = m.M
					v = m.G1
					c = e
					d = v + 86084
				} else {
					c = e
					d = t + 86084
				}
			}
		} else {
			c = e
			d = r + 86084
		}
	} else {
		h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
		if h != 0 {
			i = 4
		} else {
			i = 5
		}
		j = m.G1
		if h != 0 {
			k = j + 86089
		} else {
			k = j + 86084
		}
		c = i
		d = k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	m.G0 = b + 48
	return
}
func Fn816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var v, c, h, l, i, n, j, o, d, k, p, e, w, x, y, z int32
	var A, f, q, B, r, b, C, g, s, t, u int32
	var D, E, F, G, H, I, J, K int64
	v = m.G0
	c = v - 64
	m.G0 = c
	if l3 == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l3)))
	l = *(*int32)(unsafe.Add(a, uint32(h)))
	if l < 1073741824 {
		j = h
		o = l
		goto a
	}
	d = h
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l1
	k = 0
	p = m.Env.PyObject_VectorcallMethod(m, l2, c+8, int32(-2147483646), k)
	a = m.M
	if p == k {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	s = k
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
c:
	m.G0 = c + 64
	return
a:
	*(*int32)(unsafe.Add(a, uint32(j))) = o + 1
	d = j
	goto b
d:
	i = m.G15
	n = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < n {
		d = i
		goto b
	}
	j = i
	o = n
	goto a
e:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto g
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(e)+4))
	y = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[2])))
	if y == 2 {
		goto h
	}
	Fn187(m, c+63)
	a = m.M
h:
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[3])))
	if x == A {
		goto i
	}
	f = c + 24
	q = 0
	B = m.G0
	r = 48
	b = B - r
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(q)
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(C)
	Fn3039(m, b+36, b+47)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	m.G0 = b + r
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 1
j:
	g = c + 24
	H = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	s = 1
	goto f
i:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	Fn189(m, c+24)
	a = m.M
	goto j
}
func Fn851(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = Fn439(m, l1, d, e)
	a = m.M
	return f
}
func Fn852(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, f, q, r, s, h, t, u, v, w, c, d, x, y, z int32
	var i, j, k, A, e, B, l, C, D, E, F, G, H, g, I, J int32
	var K, n, o, L, N int32
	var O, P, Q, R, S, T, U, V, W, X int64
	p = m.G0
	b = p - 64
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	f = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[5])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	q = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[6])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if q != 2 {
		goto f
	}
	h = f + 512940
g:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn963(m, b+16, t, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
a:
	m.G0 = b + 64
	return
e:
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(N)
	goto a
f:
	r = m.G1
	s = Fn272(m, r+512936, b+4)
	a = m.M
	h = s
	goto g
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	d = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+4)
	a = m.M
	if d != 0 {
		goto j
	}
	Fn239(m, b+24)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = V
	x = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = x
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(z)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto c
	}
	goto a
i:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(L)
	goto a
c:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = m.G0
	e = A - 16
	m.G0 = e
	switch k + -7 {
	case 0:
		goto k
	default:
	case 5:
		goto l
	}
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	H = m.G2
	g = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(H+g)<<32 | base.I64_extend_i32_u(e)
	I = m.G1
	Fn975(m, l0+g, I+34177, e+g)
	a = m.M
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
b:
	m.G0 = e + 16
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	goto c
m:
	K = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(K)
	goto b
l:
	W = *(*int64)(unsafe.Add(a, uint32(d)))
	X = int64(*(*uint32)(unsafe.Add(a, uint32(d+8))))
	if W^7162257679030446445|(X^1935961711) == 0 {
		goto m
	}
	goto d
k:
	B = *(*int32)(unsafe.Add(a, uint32(d)))
	l = d + 3
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if B^946828137|(C^825243192) == 0 {
		D = 0
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(D)
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	F = *(*int32)(unsafe.Add(a, uint32(l)))
	if E^1868785011|(F^1935961711) != 0 {
		goto d
	}
	G = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(G)
	goto b
}
func Fn854(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, f, p, q, r, h, s, t, u, v, c, d, w, x, y int32
	var i, j, k, z, e, A, B, C, D, E, F, G, H, g, I, J int32
	var K, l, n, L, N int32
	var O, P, Q, R, S, T, U, V int64
	o = m.G0
	b = o - 64
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	f = m.G1
	O = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[7])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = O
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if p != 2 {
		goto f
	}
	h = f + 514304
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn963(m, b+16, s, t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u == 0 {
		goto h
	}
	P = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = S
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
a:
	m.G0 = b + 64
	return
e:
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(N)
	goto a
f:
	q = m.G1
	r = Fn272(m, q+514300, b+4)
	a = m.M
	h = r
	goto g
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	d = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+4)
	a = m.M
	if d != 0 {
		goto j
	}
	Fn239(m, b+24)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = V
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto d
	}
	goto a
i:
	L = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(L)
	goto a
d:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = m.G0
	e = z - 16
	m.G0 = e
	switch k + -3 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	case 3:
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	H = m.G2
	g = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(H+g)<<32 | base.I64_extend_i32_u(e)
	I = m.G1
	Fn975(m, l0+g, I+33930, e+g)
	a = m.M
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(J)
c:
	m.G0 = e + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	goto d
n:
	K = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(K)
	goto c
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(d+2))))
	if (F^25960|(G^120))&65535 == 0 {
		goto n
	}
	goto b
m:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(d+4))))
	if C^1702060386|(D^13366) != 0 {
		goto b
	}
	E = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(E)
	goto c
l:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A != 946238581 {
		goto b
	}
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(B)
	goto c
}
func Fn855(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, f, p, q, r, h, s, t, u, v, c, d, w, x, y int32
	var i, j, k, z, e, A, B, C, D, E, F, g, G, H, I, l int32
	var n, J, K int32
	var L, N, O, P, Q, R, S, T, U, V int64
	o = m.G0
	b = o - 64
	m.G0 = b
	if l1 == 0 {
		goto e
	}
	f = m.G1
	L = *(*int64)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = L
	p = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if p != 2 {
		goto f
	}
	h = f + 510376
g:
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn963(m, b+16, s, t)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if u == 0 {
		goto h
	}
	N = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
a:
	m.G0 = b + 64
	return
e:
	K = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(K)
	goto a
f:
	q = m.G1
	r = Fn272(m, q+510372, b+4)
	a = m.M
	h = r
	goto g
h:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	d = m.Env.PyUnicode_AsUTF8AndSize(m, c, b+4)
	a = m.M
	if d != 0 {
		goto j
	}
	Fn239(m, b+24)
	a = m.M
	R = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = S
	T = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = T
	w = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+24))
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto d
	}
	goto a
i:
	J = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(J)
	goto a
d:
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = m.G0
	e = z - 16
	m.G0 = e
	switch k + -4 {
	case 0:
		goto k
	default:
	case 3:
		goto l
	case 5:
		goto m
	}
b:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	F = m.G2
	g = 8
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(F+g)<<32 | base.I64_extend_i32_u(e)
	G = m.G1
	Fn975(m, l0+g, G+34089, e+g)
	a = m.M
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
c:
	m.G0 = e + 16
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		goto a
	}
	goto d
n:
	I = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(I)
	goto c
l:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	E = *(*int32)(unsafe.Add(a, uint32(d+3)))
	if D^1769108595|(E^1936158313) == 0 {
		goto n
	}
	goto b
m:
	U = *(*int64)(unsafe.Add(a, uint32(d)))
	V = int64(*(*uint8)(unsafe.Add(a, uint32(d+8))))
	if U^8389750308618530659|(V^115) != 0 {
		goto b
	}
	C = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(C)
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A != 1819047278 {
		goto b
	}
	B = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(B)
	goto c
}
func Fn890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, p, i, d, j, e, q, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto b
	}
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	g = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, g)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = Fn858(m, f, l1)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209296, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+474116, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521948
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn858(m, f, b+16)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75299, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn901(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn903(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn903(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, p, i, d, j, e, q, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto b
	}
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	g = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, g)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = Fn903(m, f, l1)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209296, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+474116, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521948
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn903(m, f, b+16)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75299, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn908(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn858(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn858(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1516(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1516(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn940(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn942(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn942(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn941(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, p, i, d, j, e, q, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto b
	}
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	g = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, g)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = Fn942(m, f, l1)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209296, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+474116, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521948
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn942(m, f, b+16)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75299, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn973(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, p, b, i, d, q, e, r, s, t, u, v, f, j, w, k int32
	var c, x, y, g, z, A, l, n, o int32
	var B, C, D, E, F, G, H, I, J, K, L, N int64
	h = 0
	p = m.G0
	b = p - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	i = m.Env.PyDict_GetItemRef(m, l1, l2, b+44)
	a = m.M
	if i < h {
		goto b
	}
	if i == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn314(m, b, d)
	a = m.M
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	l = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 96
	return
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(A)
	l = 0
	goto e
c:
	z = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(z)
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto g
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	if t == 2 {
		goto h
	}
	Fn187(m, b+95)
	a = m.M
h:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if s == v {
		goto f
	}
	f = b + 56
	j = 0
	w = m.G0
	k = 48
	c = w - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(j)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(x)
	Fn3039(m, c+36, c+47)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = I
	m.G0 = c + k
i:
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(y)
	g = b + 56
	J = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	goto a
g:
	Fn189(m, b+56)
	a = m.M
	goto i
}
func Fn1002(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, b, h, d, q, e, f, r, s, t, i, j, u, v, w, g int32
	var x, c, k, l, y int32
	var z, n, o int64
	p = m.G0
	b = p - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != -2147483588 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d != 0 {
		goto c
	}
	f = 1
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
d:
	i = m.G2
	n = 32
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = base.I64_extend_i32_u(i+33)<<(uint(n)%64) | base.I64_extend_i32_u(b+16)
	j = 8
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(i+j)<<(uint(n)%64) | base.I64_extend_i32_u(b+j)
	u = m.G1
	Fn214(m, l0, u+300, b+40)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if v == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+20))
	m.Env.Free(m, w)
	a = m.M
e:
	m.G0 = b + 64
	return
f:
	g = m.G1
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 495508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 63
	k = m.G2
	o = 32
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(k+28)<<(uint(o)%64) | base.I64_extend_i32_u(c+l)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(k+l)<<(uint(o)%64) | base.I64_extend_i32_u(c)
	y = m.G1
	Fn217(m, y+3518, c+16, g+594668)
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
b:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+28)) = 4294967296
	r = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r + 518148
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 28
	s = Fn1001(m, h, b+40)
	a = m.M
	if s != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	z = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
	goto d
c:
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = m.Env.Malloc(m, d)
	a = m.M
	if e == 0 {
		goto g
	}
	if d == 0 {
		f = e
		goto a
	}
	base.MemoryCopy(m, e, q, d)
	f = e
	goto a
}
func Fn1031(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, c, d, i, s, e, t, u, f, v, w, x, y, z, g, j int32
	var A, k, b, B, h, l, n, o, p, C, D int32
	var E, F, G, H, I, J, K, L, q int64
	r = m.G0
	c = r - 48
	m.G0 = c
	d = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if d == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	e = m.Env.PyUnicode_FromStringAndSize(m, i, s)
	a = m.M
	if e == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l4)))
	if t == 0 {
		goto e
	}
	m.Env.Free(m, i)
	a = m.M
e:
	u = m.Env.PyDict_SetItem(m, l1, d, e)
	a = m.M
	if -1 < u {
		q = 0
		goto f
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto g
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if x == 2 {
		goto h
	}
	Fn187(m, c+47)
	a = m.M
h:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if w == z {
		goto i
	}
	g = c + 8
	j = 0
	A = m.G0
	k = 48
	b = A - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(B)
	Fn3039(m, b+36, b+47)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	m.G0 = b + k
j:
	h = c + 8
	I = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	q = 1
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = q
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = c + 48
	return
i:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = m.G1
	Fn167(m, D+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = m.G1
	Fn167(m, C+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn189(m, c+8)
	a = m.M
	goto j
}
func Fn1036(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, c, d, e, r, f, s, t, u, v, w, g, i, x, j, b int32
	var y, h, k, l, n, o, z, A int32
	var B, C, D, E, F, G, H, I, p int64
	q = m.G0
	c = q - 48
	m.G0 = c
	d = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if d == 0 {
		goto c
	}
	e = m.Env.PyUnicode_FromStringAndSize(m, l4, l5)
	a = m.M
	if e == 0 {
		goto d
	}
	r = m.Env.PyDict_SetItem(m, l1, d, e)
	a = m.M
	if -1 < r {
		p = 0
		goto e
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto f
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if u == 2 {
		goto g
	}
	Fn187(m, c+47)
	a = m.M
g:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if t == w {
		goto h
	}
	g = c + 8
	i = 0
	x = m.G0
	j = 48
	b = x - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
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
	m.G0 = b + j
i:
	h = c + 8
	F = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	p = 1
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = c + 48
	return
h:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = m.G1
	Fn167(m, A+525588)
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
f:
	Fn189(m, c+8)
	a = m.M
	goto i
}
func Fn1039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, c, d, e, r, f, s, t, u, v, w, g, i, x, j, b int32
	var y, h, k, l, n, o, z, A int32
	var B, C, D, E, F, G, H, I, p int64
	q = m.G0
	c = q - 48
	m.G0 = c
	d = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if d == 0 {
		goto c
	}
	e = m.Env.PyLong_FromUnsignedLongLong(m, base.I64_extend_i32_u(l4))
	a = m.M
	if e == 0 {
		goto d
	}
	r = m.Env.PyDict_SetItem(m, l1, d, e)
	a = m.M
	if -1 < r {
		p = 0
		goto e
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto f
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if u == 2 {
		goto g
	}
	Fn187(m, c+47)
	a = m.M
g:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if t == w {
		goto h
	}
	g = c + 8
	i = 0
	x = m.G0
	j = 48
	b = x - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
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
	m.G0 = b + j
i:
	h = c + 8
	F = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	p = 1
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = c + 48
	return
h:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = m.G1
	Fn167(m, A+525588)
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
f:
	Fn189(m, c+8)
	a = m.M
	goto i
}
func Fn1041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, c, r, d, e, s, f, t, u, v, w, x, g, i, y, j int32
	var b, z, h, k, l, n, o, A, B int32
	var C, D, E, F, G, H, I, J, p int64
	q = m.G0
	c = q - 48
	m.G0 = c
	r = m.G1
	d = m.Env.PyUnicode_FromStringAndSize(m, r+461682, int32(5))
	a = m.M
	if d == 0 {
		goto c
	}
	e = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if e == 0 {
		goto d
	}
	s = m.Env.PyDict_SetItem(m, l1, d, e)
	a = m.M
	if -1 < s {
		p = 0
		goto e
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto f
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(f)+4))
	v = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[2])))
	if v == 2 {
		goto g
	}
	Fn187(m, c+47)
	a = m.M
g:
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[3])))
	if u == x {
		goto h
	}
	g = c + 8
	i = 0
	y = m.G0
	j = 48
	b = y - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	z = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(z)
	Fn3039(m, b+36, b+47)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	m.G0 = b + j
i:
	h = c + 8
	G = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	p = 1
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = c + 48
	return
h:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = m.G1
	Fn167(m, B+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = m.G1
	Fn167(m, A+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn189(m, c+8)
	a = m.M
	goto i
}
func Fn1043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, c, d, e, r, f, s, t, u, v, w, g, i, x, j, b int32
	var y, h, k, l, n, o, z, A int32
	var B, C, D, E, F, G, H, I, p int64
	q = m.G0
	c = q - 48
	m.G0 = c
	d = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if d == 0 {
		goto c
	}
	e = m.Env.PyLong_FromLong(m, l4)
	a = m.M
	if e == 0 {
		goto d
	}
	r = m.Env.PyDict_SetItem(m, l1, d, e)
	a = m.M
	if -1 < r {
		p = 0
		goto e
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto f
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if u == 2 {
		goto g
	}
	Fn187(m, c+47)
	a = m.M
g:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if t == w {
		goto h
	}
	g = c + 8
	i = 0
	x = m.G0
	j = 48
	b = x - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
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
	m.G0 = b + j
i:
	h = c + 8
	F = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	p = 1
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = c + 48
	return
h:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = m.G1
	Fn167(m, A+525588)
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
f:
	Fn189(m, c+8)
	a = m.M
	goto i
}
func Fn1044(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int64) {
	a := m.M
	var q, c, d, e, r, f, s, t, u, v, w, g, i, x, j, b int32
	var y, h, k, l, n, o, z, A int32
	var B, C, D, E, F, G, H, I, p int64
	q = m.G0
	c = q - 48
	m.G0 = c
	d = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if d == 0 {
		goto c
	}
	e = m.Env.PyLong_FromUnsignedLongLong(m, l4)
	a = m.M
	if e == 0 {
		goto d
	}
	r = m.Env.PyDict_SetItem(m, l1, d, e)
	a = m.M
	if -1 < r {
		p = 0
		goto e
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto f
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if u == 2 {
		goto g
	}
	Fn187(m, c+47)
	a = m.M
g:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if t == w {
		goto h
	}
	g = c + 8
	i = 0
	x = m.G0
	j = 48
	b = x - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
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
	m.G0 = b + j
i:
	h = c + 8
	F = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	p = 1
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = c + 48
	return
h:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = m.G1
	Fn167(m, A+525588)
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
f:
	Fn189(m, c+8)
	a = m.M
	goto i
}
func Fn1091(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, p, b, i, d, q, e, r, s, t, u, v, f, j, w, k int32
	var c, x, g, y, l, n, o int32
	var z, A, B, C, D, E, F, G, H, I, J, K, L int64
	h = 0
	p = m.G0
	b = p - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	i = m.Env.PyDict_GetItemRef(m, l1, l2, b+44)
	a = m.M
	if i < h {
		goto b
	}
	if i == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn434(m, b, d)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q == 0 {
		goto d
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = C
	l = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 96
	return
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = y
	L = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = L
	l = 0
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = -4294967296
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto g
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	if t == 2 {
		goto h
	}
	Fn187(m, b+95)
	a = m.M
h:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if s == v {
		goto f
	}
	f = b + 56
	j = 0
	w = m.G0
	k = 48
	c = w - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(j)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(x)
	Fn3039(m, c+36, c+47)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = G
	m.G0 = c + k
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 56
	H = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	goto a
g:
	Fn189(m, b+56)
	a = m.M
	goto i
}
func Fn1114(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, o, c, p, j, q, k, r, f, s, t, u, v, w, g, l int32
	var x, n, b, y, h, d, e int32
	var z, A, B, C, D, E, F, G int64
	i = 0
	o = m.G0
	c = o - 64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	j = m.Env.PyDict_GetItemRef(m, l1, p, c+8)
	a = m.M
	if j < i {
		goto b
	}
	if j != 0 {
		goto c
	}
	q = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(q+124)<<32 | base.I64_extend_i32_u(c+4)
	k = 8
	r = m.G1
	Fn1057(m, l0+k, r+3861, c+k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 64
	return
d:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e < 1073741824 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto a
b:
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto f
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if u == 2 {
		goto g
	}
	Fn187(m, c+63)
	a = m.M
g:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if t == w {
		goto d
	}
	g = c + 24
	l = 0
	x = m.G0
	n = 48
	b = x - n
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(l)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
	Fn3039(m, b+36, b+47)
	a = m.M
	z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = C
	m.G0 = b + n
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = c + 24
	D = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	goto a
f:
	Fn189(m, c+24)
	a = m.M
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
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
func Fn1116(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, f, i, w, j, k, l, d, n, g, o, e, x, y, z, h int32
	var p, A, b, B, q, C, c, D, r, s, t int32
	var E, F, u int64
	v = m.G0
	f = v - 16
	m.G0 = f
	if l2 != 0 {
		goto b
	}
	i = m.G1
	E = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[12])))
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
c:
	m.G0 = f + 16
	return
b:
	if uint32(l2) < 15 {
		goto d
	}
	if 536870911 < uint32(l2) {
		goto e
	}
	w = base.I32_div_u_s(l2<<3, int32(7))
	d = int32(1) << (uint(32-base.I32_clz(w+-1)) % 32)
f:
	u = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(d)
	if base.I32_wrap_i64(int64(uint64(u)>>32)) != 0 {
		goto a
	}
	n = base.I32_wrap_i64(u)
	if 4294967288 < uint32(n) {
		goto a
	}
	g = d + 8
	o = (n + 7) & -8
	e = g + o
	if uint32(e) < uint32(g) {
		goto a
	}
	if 2147483640 < uint32(e) {
		goto a
	}
	if 7 < uint32(e) {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	x = m.Env.Posix_memalign(m, f+12, int32(8), e)
	a = m.M
	if x != 0 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	h = y
i:
	if h != 0 {
		goto j
	}
h:
	Fn2748(m, e, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = h + o
	if g == 0 {
		goto k
	}
	base.MemoryFill(m, r, int32(255), g)
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	s = d + -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(l0))) = r
	if uint32(d) < 9 {
		goto l
	}
	t = int32(uint32(d)>>3) * 7
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	goto c
e:
	q = m.G1
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q + 86859
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = q + 523016
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 4
	k = 8
	if uint32(l2) < uint32(j) {
		goto n
	}
	l = l2&k + k
o:
	d = l
	goto f
n:
	l = j
	goto o
a:
	p = m.G1
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 57
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p + 86859
	B = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(B)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = p + 523016
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	z = m.Env.Malloc(m, e)
	a = m.M
	h = z
	goto i
l:
	t = s
	goto m
}
func Fn1125(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, q, b, i, d, r, s, t, e, u, v, w, x, y, f, j int32
	var z, k, c, A, g, B, l, n, o, p int32
	var C, D, E, F, G, H, I, J, K, L, N int64
	h = 0
	q = m.G0
	b = q - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = m.Env.PyDict_GetItemRef(m, l1, l2, b+8)
	a = m.M
	if i < h {
		goto b
	}
	if i == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn484(m, b+8, d)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r == 0 {
		goto d
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = E
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = s
	t = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = t
	n = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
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
a:
	m.G0 = b + 96
	return
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 1
	l = B
	n = 0
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto g
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	if w == 2 {
		goto h
	}
	Fn187(m, b+95)
	a = m.M
h:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	if v == y {
		goto f
	}
	f = b + 56
	j = 0
	z = m.G0
	k = 48
	c = z - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(j)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(A)
	Fn3039(m, c+36, c+47)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = I
	m.G0 = c + k
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 56
	J = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	goto a
g:
	Fn189(m, b+56)
	a = m.M
	goto i
}
func Fn1174(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, e, n, y, f, o, c, p, g, q, r, h, i, z, s, A int32
	var b, B, j, t, d, u, C, D, k, E, v, l, w, F, G int32
	x = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	if e <= -1 {
		goto c
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = e + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))))
	if y == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p < 1073741824 {
		r = p
		h = c
		goto a
	}
	i = c
b:
	z = m.G31
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < s {
		goto g
	}
	A = m.G31
	*(*int32)(unsafe.Add(a, uint32(A))) = s + 1
g:
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto h
	}
	B = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
i:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
		u = m.G1
		C = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0]))) = C + -1
		return d
	}
	G = m.G1
	Fn167(m, G+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = m.G1
	Fn167(m, F+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G0
	k = D - 16
	m.G0 = k
	if e != -1 {
		goto j
	}
	E = m.G2
	v = 8
	l = m.G1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(E+v)<<32 | base.I64_extend_i32_u(l+525876)
	Fn217(m, l+3861, k+v, l+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	i = h
	goto b
f:
	g = m.G15
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		i = g
		goto b
	}
	r = q
	h = g
	goto a
j:
	w = m.G1
	Fn217(m, w+205496, 125, w+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1199(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, i, u, v, w, f, j, x, k, y, z int32
	var g, A, l, B, n, h, C, c, o, p, D int32
	var E, F, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = s
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	t = base.B2i32(e == d)
	if e == d {
		goto c
	}
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	if t == 0 {
		d = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+44)))
	v = m.G31
	w = m.G19
	if u != 0 {
		goto e
	}
	f = v
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = m.G1
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	o = m.G2
	q = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o+p)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	D = m.G1
	Fn217(m, D+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	y = Fn439(m, b+28, k+206518, 24)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
c:
	i = d + 1
	goto d
e:
	f = w
	goto f
}
func Fn1200(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, i, u, v, w, f, j, x, k, y, z int32
	var g, A, l, B, n, h, C, c, o, p, D int32
	var E, F, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = s
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	t = base.B2i32(e == d)
	if e == d {
		goto c
	}
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	if t == 0 {
		d = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+45)))
	v = m.G31
	w = m.G19
	if u != 0 {
		goto e
	}
	f = v
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = m.G1
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	o = m.G2
	q = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o+p)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	D = m.G1
	Fn217(m, D+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	y = Fn439(m, b+28, k+206518, 24)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
c:
	i = d + 1
	goto d
e:
	f = w
	goto f
}
func Fn1201(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, i, u, v, w, f, j, x, k, y, z int32
	var g, A, l, B, n, h, C, c, o, p, D int32
	var E, F, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = s
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	t = base.B2i32(e == d)
	if e == d {
		goto c
	}
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	if t == 0 {
		d = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+46)))
	v = m.G31
	w = m.G19
	if u != 0 {
		goto e
	}
	f = v
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = m.G1
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	o = m.G2
	q = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o+p)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	D = m.G1
	Fn217(m, D+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	y = Fn439(m, b+28, k+206518, 24)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
c:
	i = d + 1
	goto d
e:
	f = w
	goto f
}
func Fn1202(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, i, u, v, w, f, j, x, k, y, z int32
	var g, A, l, B, n, h, C, c, o, p, D int32
	var E, F, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = s
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	t = base.B2i32(e == d)
	if e == d {
		goto c
	}
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	if t == 0 {
		d = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+47)))
	v = m.G31
	w = m.G19
	if u != 0 {
		goto e
	}
	f = v
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = m.G1
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	o = m.G2
	q = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o+p)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	D = m.G1
	Fn217(m, D+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	y = Fn439(m, b+28, k+206518, 24)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
c:
	i = d + 1
	goto d
e:
	f = w
	goto f
}
func Fn1203(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, i, u, v, w, f, j, x, k, y, z int32
	var g, A, l, B, n, h, C, c, o, p, D int32
	var E, F, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = s
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	t = base.B2i32(e == d)
	if e == d {
		goto c
	}
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	if t == 0 {
		d = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+48)))
	v = m.G31
	w = m.G19
	if u != 0 {
		goto e
	}
	f = v
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = m.G1
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	o = m.G2
	q = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o+p)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	D = m.G1
	Fn217(m, D+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	y = Fn439(m, b+28, k+206518, 24)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
c:
	i = d + 1
	goto d
e:
	f = w
	goto f
}
func Fn1204(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, i, u, v, w, f, j, x, k, y, z int32
	var g, A, l, B, n, h, C, c, o, p, D int32
	var E, F, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	d = s
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	t = base.B2i32(e == d)
	if e == d {
		goto c
	}
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = i
	if t == 0 {
		d = e
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+49)))
	v = m.G31
	w = m.G19
	if u != 0 {
		goto e
	}
	f = v
f:
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = j + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	x = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = x + -1
h:
	m.G0 = b + 48
	return
i:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = m.G1
	C = m.G0
	c = C - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	o = m.G2
	q = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o+p)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	D = m.G1
	Fn217(m, D+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	y = Fn439(m, b+28, k+206518, 24)
	a = m.M
	if y != 0 {
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = z
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	g = m.Env.Malloc(m, int32(12))
	a = m.M
	if g == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	B = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = B + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = g
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto h
c:
	i = d + 1
	goto d
e:
	f = w
	goto f
}
func Fn1207(m *base.Module, l0 int32) {
	a := m.M
	var v, d, g, w, h, i, x, j, y, c, k, l, n, z, o, A int32
	var p, B, q, C, D, e, E, r, f, s, F, t, G, b, H, u int32
	var I int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	v = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if d <= -1 {
		D = m.G0
		e = D - 16
		m.G0 = e
		if d != -1 {
			s = m.G1
			Fn217(m, s+205496, 125, s+526124)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			E = m.G2
			r = 8
			f = m.G1
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = base.I64_extend_i32_u(E+r)<<32 | base.I64_extend_i32_u(f+525876)
			Fn217(m, f+3861, e+r, f+526108)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		g = m.G1
		*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[0]))) = d + 1
		w = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[1]))))
		if w == 0 {
		} else {
			Fn186(m)
			a = m.M
		}
		h = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = i + -1
		if i != 1 {
		} else {
			Fn489(m, l0+224)
			a = m.M
		}
		Fn490(m, l0+8)
		a = m.M
		x = m.G8
		j = *(*int32)(unsafe.Add(a, uint32(x)))
		if 1073741823 < j {
		} else {
			y = m.G8
			*(*int32)(unsafe.Add(a, uint32(y))) = j + 1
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
			k = *(*int32)(unsafe.Add(a, uint32(c)+160))
			if k == 0 {
				t = m.G1
				G = m.G0
				b = G - 16
				m.G0 = b
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = 37
				*(*int32)(unsafe.Add(a, uint32(b))) = t + 206117
				H = m.G2
				u = 8
				*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(H+u)<<32 | base.I64_extend_i32_u(b)
				I = m.G1
				Fn217(m, I+3861, b+u, t+526348)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				m.T0[k].(func(*base.Module, int32))(m, l0)
				a = m.M
				l = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < l {
				} else {
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = n
					if n != 0 {
					} else {
						m.Env.X_Py_Dealloc(m, c)
						a = m.M
					}
				}
				z = m.G8
				o = *(*int32)(unsafe.Add(a, uint32(z)))
				if 1073741823 < o {
				} else {
					A = m.G8
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(A))) = p
					if p != 0 {
					} else {
						B = m.G8
						m.Env.X_Py_Dealloc(m, B)
						a = m.M
					}
				}
				q = m.G1
				C = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
				*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = C + -1
				return
			}
		}
	}
}
func Fn1215(m *base.Module, l0 int32) {
	a := m.M
	var A, f, j, B, C, b, k, e, D, l, n, o, E, c, F, p int32
	var G, q, r, H, d, I, s, J, K, g, L, t, h, u, N, i int32
	var v, w, x, y, z, O int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	A = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	if f <= -1 {
		goto d
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = f + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[1]))))
	if B == 0 {
		goto e
	}
	Fn186(m)
	a = m.M
e:
	C = m.G36
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto g
	}
	D = m.G8
	if b == D {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		i = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if n != 0 {
		i = n
		goto a
	}
	o = m.G1
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 206097
	F = m.G2
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(F+p)<<32 | base.I64_extend_i32_u(c)
	G = m.G1
	Fn217(m, G+3861, c+p, o+526332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	z = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0]))) = O + -1
	return
g:
	N = m.G1
	Fn167(m, N+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G0
	g = K - 16
	m.G0 = g
	if f != -1 {
		goto i
	}
	L = m.G2
	t = 8
	h = m.G1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(L+t)<<32 | base.I64_extend_i32_u(h+525876)
	Fn217(m, h+3861, g+t, h+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if q != 0 {
		i = q
		goto a
	}
	r = m.G1
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 206117
	I = m.G2
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(I+s)<<32 | base.I64_extend_i32_u(d)
	J = m.G1
	Fn217(m, J+3861, d+s, r+526348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1247(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, h, i, u, j, v, w, f, x, k, y int32
	var l, n, g, z, c, o, p, A, B int32
	var C, D, E, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	d = s
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	t = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = h
	if t == 0 {
		d = e
		goto a
	}
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+240)))
	i = m.Env.PyLong_FromUnsignedLongLong(m, C)
	a = m.M
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l1)+256))
	*(*int32)(unsafe.Add(a, uint32(l1)+256)) = u + -1
	n = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 48
	return
e:
	B = m.G1
	Fn167(m, B+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = m.G1
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	o = m.G2
	q = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o+p)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	A = m.G1
	Fn217(m, A+3518, c+16, g+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn439(m, b+28, j+206518, 24)
	a = m.M
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(k)
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(k)
	n = l
	goto f
c:
	h = d + 1
	goto d
}
func Fn1255(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, c, d, e, r, f, s, t, u, v, w, g, i, x, j, b int32
	var y, h, k, l, n, o, z, A int32
	var B, C, D, E, F, G, H, I, p int64
	q = m.G0
	c = q - 48
	m.G0 = c
	d = m.Env.PyUnicode_FromStringAndSize(m, l2, l3)
	a = m.M
	if d == 0 {
		goto c
	}
	e = m.Env.PyUnicode_FromStringAndSize(m, l4, l5)
	a = m.M
	if e == 0 {
		goto d
	}
	r = m.Env.PyDict_SetItem(m, l1, d, e)
	a = m.M
	if -1 < r {
		p = 0
		goto e
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto f
	}
	s = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(f)+4))
	u = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[2])))
	if u == 2 {
		goto g
	}
	Fn187(m, c+47)
	a = m.M
g:
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[3])))
	if t == w {
		goto h
	}
	g = c + 8
	i = 0
	x = m.G0
	j = 48
	b = x - j
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(i)
	y = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(y)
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
	m.G0 = b + j
i:
	h = c + 8
	F = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	p = 1
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
a:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = c + 48
	return
h:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	A = m.G1
	Fn167(m, A+525588)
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
f:
	Fn189(m, c+8)
	a = m.M
	goto i
}
func Fn1265(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, g, h, d, f, o, b, i, e, j, p, q, r, k, l int32
	var s int32
	var t, u, v, w, x int64
	n = m.G0
	c = n - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	g = m.Env.PyUnicode_AsUTF8AndSize(m, l1, c+44)
	a = m.M
	if g != 0 {
		goto b
	}
	Fn239(m, c+8)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)+32))
	f = *(*int32)(unsafe.Add(a, uint32(c)+28))
	o = *(*int32)(unsafe.Add(a, uint32(c)+24))
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	i = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = i
	e = m.G1
	t = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[13])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[14])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[15])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[16])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = w
	x = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[17])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = x
	if o == 0 {
		goto a
	}
	if f == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j == 0 {
		goto f
	}
	m.T0[j].(func(*base.Module, int32))(m, f)
	a = m.M
f:
	p = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if p == 0 {
		goto a
	}
	m.Env.Free(m, f)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
g:
	m.G0 = c + 48
	return
d:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto g
e:
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	if !(0 < r) {
		Fn224(m, d)
		a = m.M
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
	goto a
}
func Fn1273(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, o, h, g, i, p, j, d, q, r, E, F, s, b, G, H int32
	var k, e, t, l, u, v, w, I, J, x, c, K, L, n, y, z int32
	var A, B, N int32
	var C, D int64
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if f != 0 {
		goto c
	}
	A = f
	B = 0
d:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(A)
	N = B & 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(f) < uint32(h) {
		goto e
	}
	g = h
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f - g
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + g
	if h == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	j = p << 1
	d = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32((d+-65)&255) < 6 {
		goto h
	}
	if uint32((d+-97)&255) < 6 {
		goto i
	}
	q = d + -48
	if uint32(q&255) < 10 {
		k = q
		goto a
	}
	l = d
	u = j
j:
	v = 255
	*(*int32)(unsafe.Add(a, uint32(o))) = l & v
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = u&v | j&-256
	y = l
	z = 0
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = p + 1
	A = y
	B = z
	goto d
e:
	g = f
	goto f
b:
	y = n | k<<4
	z = 1
	goto k
l:
	w = 1
	I = m.G1
	J = m.G0
	x = 32
	c = J - x
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	K = m.G2
	D = base.I64_extend_i32_u(K+x) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = D | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = D | base.I64_extend_i32_u(c+12)
	L = m.G1
	Fn217(m, L+1375, c+16, I+494704)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = e + -87
	goto b
n:
	n = e + -55
	goto b
a:
	if g == 1 {
		goto l
	}
	e = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	if uint32((e+-65)&255) < 6 {
		goto n
	}
	if uint32((e+-97)&255) < 6 {
		goto m
	}
	t = e + -48
	if uint32(t&255) < 10 {
		n = t
		goto b
	}
	l = e
	u = j | 1
	goto j
h:
	k = d + -55
	goto a
g:
	r = 0
	E = m.G1
	F = m.G0
	s = 32
	b = F - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	G = m.G2
	C = base.I64_extend_i32_u(G+s) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = C | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = C | base.I64_extend_i32_u(b+12)
	H = m.G1
	Fn217(m, H+1375, b+16, E+494688)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	k = d + -87
	goto a
}
func Fn1345(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, u, e, j, v, w, x, y, k, z, A, f, l, B, C int32
	var D, n, E, d, F, o, G, H, g, p, I, J, h, K, q, i int32
	var r, s, L, c, N int32
	t = m.G0
	b = t - 48
	m.G0 = b
	u = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	if e <= -1 {
		goto b
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = e + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[1]))))
	if v == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	Fn249(m, b+8, w+497872, l1, l2, l3, b+4, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		goto e
	}
	k = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1346(m, b+8, k, z, k)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 1 {
		goto f
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	l = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if B != 1 {
		goto g
	}
	if l != 0 {
		goto h
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
	g = 0
a:
	p = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0]))) = I + -1
	m.G0 = b + 48
	return g
e:
	s = m.G1
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 202413
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s + 523828
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	J = m.G0
	h = J - 16
	m.G0 = h
	if e != -1 {
		goto i
	}
	K = m.G2
	q = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(K+q)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+q, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = H
	goto a
g:
	n = m.G1
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 205295
	F = m.G2
	o = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(F+o)<<32 | base.I64_extend_i32_u(d)
	G = m.G1
	Fn217(m, G+3861, d+o, n+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	C = *(*int32)(unsafe.Add(a, uint32(f+4)))
	D = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, l, C, D)
	a = m.M
	g = 0
	goto a
i:
	r = m.G1
	Fn217(m, r+205496, 125, r+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, b, v, e, k, w, x, y, z, A, l, B, f, C, D, g int32
	var n, o, E, d, F, p, G, H, I, h, q, J, K, i, L, r int32
	var j, s, t, N, c, O, P int32
	u = m.G0
	b = u - 48
	m.G0 = b
	v = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if e <= -1 {
		goto b
	}
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[0]))) = e + 1
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[1]))))
	if w == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	x = m.G1
	Fn249(m, b+8, x+497744, l1, l2, l3, b+4, 1)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if z == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn1340(m, b+8, A)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = *(*int32)(unsafe.Add(a, uint32(b)+16))
	f = m.Env.PyUnicode_FromStringAndSize(m, l, B)
	a = m.M
	if f == 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 0 {
		h = f
		goto a
	}
	m.Env.Free(m, l)
	a = m.M
	h = f
a:
	q = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[0]))) = J + -1
	m.G0 = b + 48
	return h
f:
	P = m.G1
	Fn167(m, P+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = m.G1
	N = m.G0
	c = N - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t + 202413
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t + 523828
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	K = m.G0
	i = K - 16
	m.G0 = i
	if e != -1 {
		goto g
	}
	L = m.G2
	r = 8
	j = m.G1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(L+r)<<32 | base.I64_extend_i32_u(j+525876)
	Fn217(m, j+3861, i+r, j+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D != 1 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+40))
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if n != 0 {
		goto i
	}
	m.Env.PyErr_SetRaisedException(m, g)
	a = m.M
j:
	h = 0
	goto a
i:
	H = *(*int32)(unsafe.Add(a, uint32(g+4)))
	I = *(*int32)(unsafe.Add(a, uint32(g+12)))
	Fn190(m, n, H, I)
	a = m.M
	goto j
h:
	o = m.G1
	E = m.G0
	d = E - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = o + 205295
	F = m.G2
	p = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(F+p)<<32 | base.I64_extend_i32_u(d)
	G = m.G1
	Fn217(m, G+3861, d+p, o+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	s = m.G1
	Fn217(m, s+205496, 125, s+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, u, e, i, v, w, x, y, z, j, A, B, C, f, k int32
	var l, D, d, E, n, F, G, H, o, p, I, J, g, K, q, h int32
	var r, s, L, c, N int32
	t = m.G0
	b = t - 48
	m.G0 = b
	u = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
	if e <= -1 {
		goto a
	}
	i = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[0]))) = e + 1
	v = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[1]))))
	if v == 0 {
		goto b
	}
	Fn186(m)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	w = m.G1
	Fn249(m, b+8, w+497704, l1, l2, l3, b+4, 1)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if x != 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 0 {
		goto d
	}
	z = m.G15
	j = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < j {
		goto e
	}
	A = m.G15
	*(*int32)(unsafe.Add(a, uint32(A))) = j + 1
e:
	B = m.G15
	o = B
f:
	p = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[0]))) = I + -1
	m.G0 = b + 48
	return o
d:
	s = m.G1
	L = m.G0
	c = L - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 155
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s + 202413
	N = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s + 523828
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	J = m.G0
	g = J - 16
	m.G0 = g
	if e != -1 {
		goto g
	}
	K = m.G2
	q = 8
	h = m.G1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(K+q)<<32 | base.I64_extend_i32_u(h+525876)
	Fn217(m, h+3861, g+q, h+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if C != 1 {
		goto h
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+40))
	k = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if k != 0 {
		goto i
	}
	m.Env.PyErr_SetRaisedException(m, f)
	a = m.M
j:
	o = 0
	goto f
i:
	G = *(*int32)(unsafe.Add(a, uint32(f+4)))
	H = *(*int32)(unsafe.Add(a, uint32(f+12)))
	Fn190(m, k, G, H)
	a = m.M
	goto j
h:
	l = m.G1
	D = m.G0
	d = D - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(d))) = l + 205295
	E = m.G2
	n = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(E+n)<<32 | base.I64_extend_i32_u(d)
	F = m.G1
	Fn217(m, F+3861, d+n, l+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	r = m.G1
	Fn217(m, r+205496, 125, r+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1389(m *base.Module, l0 int32) {
	a := m.M
	var b, r, s, g, h, c, t, u, i, j, d, v, w, k, l, e int32
	var x, y, n, o, f, z, A, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	if 0 < s {
		goto f
	}
	Fn224(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c == 0 {
		goto b
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto g
	}
	Fn224(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if d == 0 {
		goto c
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if 0 < w {
		goto h
	}
	Fn224(m, d)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if e == 0 {
		goto d
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	if 0 < y {
		goto i
	}
	Fn224(m, e)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if f == 0 {
		goto e
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	if 0 < A {
		goto j
	}
	Fn224(m, f)
	a = m.M
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
e:
	return
j:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
}
func Fn1390(m *base.Module, l0 int32) {
	a := m.M
	var b, r, s, g, h, c, t, u, i, j, d, v, w, k, l, e int32
	var x, y, n, o, f, z, A, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
		goto a
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[0])))
	if 0 < s {
		goto f
	}
	Fn224(m, b)
	a = m.M
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
		goto b
	}
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto g
	}
	Fn224(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if d == 0 {
		goto c
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[0])))
	if 0 < w {
		goto h
	}
	Fn224(m, d)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e == 0 {
		goto d
	}
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	if 0 < y {
		goto i
	}
	Fn224(m, e)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if f == 0 {
		goto e
	}
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	if 0 < A {
		goto j
	}
	Fn224(m, f)
	a = m.M
	return
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
	goto a
g:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto b
h:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto c
i:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto d
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto d
e:
	return
j:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto e
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
	goto e
}
func Fn1501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, j, N, O, g, B, h, P, d, Q, k, R, S, T, e int32
	var C, U, V, l, n, W, X, o, D, Y, Z, aa, p, q, ab, ac int32
	var r, E, ad, ae, s, af, ag, ah, ai, aj, t, ak, F, i, al, f int32
	var G, am, an, u, v, ao, ap, w, H, aq, ar, as, x, y, at, au int32
	var z, I, av, aw, A, ax, ay, az, aA, aB, J, K, aC, aD, aE, aF int32
	var aG, aH, aI, c int32
	var aJ int64
	L = m.G0
	b = L - 32
	m.G0 = b
	j = 1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if N != j {
		goto d
	}
	O = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(B)+12))
	P = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, O+474120, 4)
	a = m.M
	if P != 0 {
		c = j
		goto a
	}
	d = l0 + 2
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Q&128 != 0 {
		goto e
	}
	k = 1
	R = m.G1
	S = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, R+75301, k)
	a = m.M
	if S != 0 {
		c = k
		goto a
	}
	T = m.G0
	e = T - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C&33554432 != 0 {
		goto f
	}
	if C&67108864 != 0 {
		goto g
	}
	U = Fn1503(m, d, l1)
	a = m.M
	s = U
b:
	m.G0 = e + 16
	if s != 0 {
		c = k
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	J = ah
	K = af
h:
	aC = m.G1
	aD = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, K, aC+209296, 1)
	a = m.M
	c = aD
a:
	m.G0 = b + 32
	return c
d:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, aE+474116, 4)
	a = m.M
	c = aI
	goto a
e:
	ai = m.G1
	aj = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, ai+75302, 2)
	a = m.M
	if aj != 0 {
		c = j
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 521948
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	F = 16
	i = b + F
	al = m.G0
	f = al - F
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G&33554432 != 0 {
		goto i
	}
	if G&67108864 != 0 {
		goto j
	}
	am = Fn1503(m, d, i)
	a = m.M
	A = am
c:
	m.G0 = f + 16
	if A != 0 {
		c = t
		goto a
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, ax+75299, 2)
	a = m.M
	if aB != 0 {
		c = t
		goto a
	}
	J = h
	K = g
	goto h
g:
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	p = 5
	q = aa
k:
	ab = m.G1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+86023+q&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+12+p+-2))) = uint8(ac)
	r = p + -1
	E = int32(uint32(q)>>4) & 4095
	if E != 0 {
		p = r
		q = E
		goto k
	}
	ad = m.G1
	ae = Fn789(m, l1, 1, ad+476457, 2, e+12+r+-1, 5-r)
	a = m.M
	s = ae
	goto b
f:
	V = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	l = 5
	n = V
l:
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+477204+n&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+l+-2))) = uint8(X)
	o = l + -1
	D = int32(uint32(n)>>4) & 4095
	if D != 0 {
		l = o
		n = D
		goto l
	}
	Y = m.G1
	Z = Fn789(m, l1, 1, Y+476457, 2, e+8+o+-1, 5-o)
	a = m.M
	s = Z
	goto b
j:
	as = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	x = 5
	y = as
m:
	at = m.G1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+86023+y&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+12+x+-2))) = uint8(au)
	z = x + -1
	I = int32(uint32(y)>>4) & 4095
	if I != 0 {
		x = z
		y = I
		goto m
	}
	av = m.G1
	aw = Fn789(m, i, 1, av+476457, 2, f+12+z+-1, 5-z)
	a = m.M
	A = aw
	goto c
i:
	an = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	u = 5
	v = an
n:
	ao = m.G1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+477204+v&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+u+-2))) = uint8(ap)
	w = u + -1
	H = int32(uint32(v)>>4) & 4095
	if H != 0 {
		u = w
		v = H
		goto n
	}
	aq = m.G1
	ar = Fn789(m, i, 1, aq+476457, 2, f+8+w+-1, 5-w)
	a = m.M
	A = ar
	goto c
}
func Fn1511(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1432(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1432(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1515(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, p, i, d, j, e, q, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 0 {
		goto b
	}
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	g = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, g)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = Fn1516(m, f, l1)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209296, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+474116, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521948
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn1516(m, f, b+16)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75299, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn1534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn937(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn937(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1535(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, p, i, d, j, e, q, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 2 {
		goto b
	}
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	g = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, g)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = Fn1536(m, f, l1)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209296, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+474116, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521948
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn1536(m, f, b+16)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75299, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn1543(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, p, i, d, j, e, q, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == -1 {
		goto b
	}
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	g = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, g)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = Fn1544(m, f, l1)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209296, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+474116, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521948
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn1544(m, f, b+16)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75299, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn1546(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1547(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1547(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1548(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1549(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1549(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1557(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, p, d, i, e, q, j, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = 1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if o != f {
		goto b
	}
	p = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
	a = m.M
	if q != 0 {
		c = f
		goto a
	}
	j = l0 + 2
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	g = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, g)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = Fn1559(m, j, l1)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209296, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+474116, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = f
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521948
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn1559(m, j, b+16)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75299, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn1558(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, p, i, d, j, e, q, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == 2 {
		goto b
	}
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	g = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, g)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = Fn1547(m, f, l1)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209296, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+474116, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521948
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn1547(m, f, b+16)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75299, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn1565(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -1 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1566(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1566(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1569(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1570(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1570(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1573(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1573(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1574(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1575(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1575(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1586(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, p, i, d, j, e, q, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if o == -2 {
		goto b
	}
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	g = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, g)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = Fn1587(m, f, l1)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209296, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+474116, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521948
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn1587(m, f, b+16)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75299, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn1589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -2 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1587(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1587(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1591(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -1 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1592(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1592(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == -2 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn1613(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn1613(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn1618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, l, n, j, d, g, f, o, p, h, q, r, s, t int32
	var u, v, w, i, x, y, z, A, B, C, D, E, F, G, H, I int32
	var J, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l == -1 {
		goto c
	}
	n = m.G1
	j = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = *(*int32)(unsafe.Add(a, uint32(g)+12))
	o = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, n+474120, 4)
	a = m.M
	if o != 0 {
		c = j
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto d
	}
	h = 1
	q = m.G1
	r = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, h)
	a = m.M
	if r != 0 {
		c = h
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = Fn786(m, s, t, d, g)
	a = m.M
	if u == 0 {
		goto b
	}
	c = h
a:
	m.G0 = b + 16
	return c
c:
	F = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	I = *(*int32)(unsafe.Add(a, uint32(H)+12))
	J = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, G, F+474116, 4)
	a = m.M
	c = J
	goto a
b:
	D = m.G1
	E = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, D+209296, 1)
	a = m.M
	c = E
	goto a
d:
	v = m.G1
	w = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, d, v+75302, 2)
	a = m.M
	if w != 0 {
		c = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
	x = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+8))
	A = Fn786(m, y, z, b, x+521948)
	a = m.M
	if A != 0 {
		c = i
		goto a
	}
	B = m.G1
	C = Fn840(m, b, B+75299, 2)
	a = m.M
	if C != 0 {
		c = i
		goto a
	}
	goto b
	goto b
}
func Fn1711(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, o, p, d, q, e, c, r, f, g, s, h, i, t int32
	var u, j, k, v int32
	var w, x, y int64
	l = m.G0
	b = l - 48
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+87)))
	if o&16 != 0 {
		goto b
	}
	p = m.G6
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < d {
		goto c
	}
	q = m.G6
	*(*int32)(unsafe.Add(a, uint32(q))) = d + 1
c:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
d:
	c = m.Env.Malloc(m, int32(8))
	a = m.M
	if c == 0 {
		goto e
	}
	r = m.G6
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	g = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = s + 526564
a:
	m.G0 = b + 48
	return
e:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 0
	i = m.Env.PyUnicode_AsUTF8AndSize(m, l1, b+44)
	a = m.M
	if i != 0 {
		goto g
	}
	Fn239(m, b+8)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = t
	w = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = y
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if k != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l1)
	a = m.M
	goto a
g:
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
}
func Fn1723(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, s, b, i, d, t, e, u, v, w, x, y, f, j, z, k int32
	var c, A, g, l, n int32
	var B, C, D, E, F, G, H, I, J, K, L, o, p, q int64
	var N, O, r float64
	h = 0
	s = m.G0
	b = s - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = m.Env.PyDict_GetItemRef(m, l1, l2, b+8)
	a = m.M
	if i < h {
		goto b
	}
	if i == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn353(m, b+8, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	N = *(*float64)(unsafe.Add(a, uint32(b)+24))
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	p = 1
	r = N
	q = D
e:
	*(*float64)(unsafe.Add(a, uint32(l0)+16)) = r
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 96
	return
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	O = *(*float64)(unsafe.Add(a, uint32(b)+16))
	p = 0
	r = O
	q = 1
	goto e
c:
	o = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
	*(*int64)(unsafe.Add(a, uint32(l0))) = o
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto g
	}
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[2])))
	if w == 2 {
		goto h
	}
	Fn187(m, b+95)
	a = m.M
h:
	x = m.G1
	y = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[3])))
	if v == y {
		goto f
	}
	f = b + 56
	j = 0
	z = m.G0
	k = 48
	c = z - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(j)
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(A)
	Fn3039(m, c+36, c+47)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = H
	m.G0 = c + k
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 56
	I = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	goto a
g:
	Fn189(m, b+56)
	a = m.M
	goto i
}
func Fn1724(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, t, b, i, d, u, e, v, w, x, y, z, f, j, A, k int32
	var c, B, g, l, n int32
	var o, C, D, E, F, G, H, I, J, p, K, L, N, q, r, s int64
	h = 0
	t = m.G0
	b = t - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	i = m.Env.PyDict_GetItemRef(m, l1, l2, b+8)
	a = m.M
	if i < h {
		goto b
	}
	if i == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn1330(m, b+8, d)
	a = m.M
	o = *(*int64)(unsafe.Add(a, uint32(b)+16))
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u != 0 {
		goto d
	}
	q = o
	r = 0
	s = 1
e:
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 96
	return
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	q = N
	r = 1
	s = o
	goto e
c:
	p = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(l0))) = p
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto g
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if x == 2 {
		goto h
	}
	Fn187(m, b+95)
	a = m.M
h:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if w == z {
		goto f
	}
	f = b + 56
	j = 0
	A = m.G0
	k = 48
	c = A - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(j)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(B)
	Fn3039(m, c+36, c+47)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	m.G0 = c + k
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	g = b + 56
	G = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	goto a
g:
	Fn189(m, b+56)
	a = m.M
	goto i
}
func Fn1736(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, d, i, t, c, u, l, f, v, w, x, y, z, g, n, A int32
	var o, b, B, h, C, e, j, p, D, E, F, q, r, k int32
	var G, H, I, J, K, L, N, O, P int64
	s = m.G0
	d = s - 48
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == t {
		k = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 8
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	l = m.Env.PyObject_Repr(m, u)
	a = m.M
	if l != 0 {
		k = l
		goto b
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto c
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if x == 2 {
		goto d
	}
	Fn187(m, d+47)
	a = m.M
d:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if w == z {
		goto e
	}
	g = d + 8
	n = 0
	A = m.G0
	o = 48
	b = A - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(B)
	Fn3039(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = J
	m.G0 = b + o
f:
	h = d + 8
	K = *(*int64)(unsafe.Add(a, uint32(c)))
	if K == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if C == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+32))
	j = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if j == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	if p == 0 {
		goto h
	}
	m.T0[p].(func(*base.Module, int32))(m, j)
	a = m.M
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if D == 0 {
		goto a
	}
	m.Env.Free(m, j)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(c))) = 1
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = P
	k = 0
b:
	m.G0 = d + 48
	return k
e:
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, d+8)
	a = m.M
	goto f
g:
	E = m.G1
	F = *(*int32)(unsafe.Add(a, uint32(E)+uint32(_consts[0])))
	if !(0 < F) {
		Fn224(m, e)
		a = m.M
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
	goto a
}
func Fn1753(m *base.Module, l0 int32) {
	a := m.M
	var j, k, e, F, f, g, l, n, b, o, p, q, r, G, s, H int32
	var t, u, h, c, v, w, x, y, I, z, A, i, d, B, C, D int32
	var E, J int32
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		F = base.I32_div_u_s(k-e, int32(12))
		if k == e {
		} else {
			f = 0
			for {
				g = e + f*12
				l = *(*int32)(unsafe.Add(a, uint32(g)+4))
				n = *(*int32)(unsafe.Add(a, uint32(g)+8))
				if n == 0 {
				} else {
					b = l
					o = n
					for {
						p = *(*int32)(unsafe.Add(a, uint32(b)))
						q = *(*int32)(unsafe.Add(a, uint32(p)))
						*(*int32)(unsafe.Add(a, uint32(p))) = q + -1
						if q != 1 {
						} else {
							Fn1374(m, b)
							a = m.M
						}
						r = o + -1
						if r != 0 {
							b = b + 4
							o = r
							continue
						}
						break
						break
					}
				}
				G = *(*int32)(unsafe.Add(a, uint32(g)))
				if G == 0 {
				} else {
					m.Env.Free(m, l)
					a = m.M
				}
				s = f + 1
				if s != F {
					f = s
					continue
				}
				break
				break
			}
		}
		H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if H == 0 {
		} else {
			m.Env.Free(m, j)
			a = m.M
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if t == 0 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		if u == h {
		} else {
			c = h
			v = int32(uint32(u-h) >> 2)
			for {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(w)))
				*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
				if x != 1 {
				} else {
					Fn1374(m, c)
					a = m.M
				}
				y = v + -1
				if y != 0 {
					c = c + 4
					v = y
					continue
				}
				break
				break
			}
		}
		I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		if I == 0 {
		} else {
			m.Env.Free(m, t)
			a = m.M
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if z == 0 {
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)+44))
		i = *(*int32)(unsafe.Add(a, uint32(l0)+36))
		if A == i {
		} else {
			d = i
			B = int32(uint32(A-i) >> 2)
			for {
				C = *(*int32)(unsafe.Add(a, uint32(d)))
				D = *(*int32)(unsafe.Add(a, uint32(C)))
				*(*int32)(unsafe.Add(a, uint32(C))) = D + -1
				if D != 1 {
				} else {
					Fn1374(m, d)
					a = m.M
				}
				E = B + -1
				if E != 0 {
					d = d + 4
					B = E
					continue
				}
				break
				break
			}
		}
		J = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		if J == 0 {
		} else {
			m.Env.Free(m, z)
			a = m.M
		}
	}
	return
}
func Fn1755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, p, b, i, d, q, e, r, s, t, u, v, f, j, w, k int32
	var c, x, y, g, z, A, l, n, o int32
	var B, C, D, E, F, G, H, I, J, K, L, N int64
	h = 0
	p = m.G0
	b = p - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = h
	i = m.Env.PyDict_GetItemRef(m, l1, l2, b+44)
	a = m.M
	if i < h {
		goto b
	}
	if i == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn817(m, b, d)
	a = m.M
	q = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if q == 0 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	l = 1
e:
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(l)
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
a:
	m.G0 = b + 96
	return
f:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(z)
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(A)
	l = 0
	goto e
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
b:
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto g
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	if t == 2 {
		goto h
	}
	Fn187(m, b+95)
	a = m.M
h:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if s == v {
		goto f
	}
	f = b + 56
	j = 0
	w = m.G0
	k = 48
	c = w - k
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(j)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+47)) = uint8(x)
	Fn3039(m, c+36, c+47)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = G
	H = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = I
	m.G0 = c + k
i:
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(y)
	g = b + 56
	J = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	goto a
g:
	Fn189(m, b+56)
	a = m.M
	goto i
}
func Fn1756(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, b, d, n, o, p, f, e, q, r, s, g, t, u, v, w int32
	var h, x, y, z, c, i, j, k int32
	var A, B, C, D, E, F, G, H, I, J int64
	l = m.G0
	b = l - 96
	m.G0 = b
	d = m.G1
	A = *(*int64)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = A
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 95
	if n != 2 {
		goto b
	}
	f = d + 503308
c:
	e = m.G1
	B = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[20])))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = B
	q = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b + 95
	if q != 2 {
		goto d
	}
	g = e + 503324
e:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn973(m, b+48, u, v)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if w != 1 {
		goto f
	}
	C = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F
g:
	G = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	k = 1
h:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	m.G0 = b + 96
	return
b:
	o = m.G1
	p = Fn272(m, o+503304, b+48)
	a = m.M
	f = p
	goto c
d:
	r = m.G1
	s = Fn272(m, r+503320, b+48)
	a = m.M
	g = s
	goto e
f:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+49)))
	if h != 2 {
		c = h
		goto a
	}
	if l2 == 0 {
		c = 2
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn973(m, b+8, x, t)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	if y != 0 {
		goto g
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = z
a:
	i = 0
	if c&255 == 2 {
		goto i
	}
	j = c
j:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(j)
	k = i
	goto h
i:
	j = i
	goto j
}
func Fn1786(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) {
	a := m.M
	var p, c, i, q, d, j, r, s, t, k, u, l, e, v, w, x int32
	var y, z, f, n, A, o, b, B, g, h int32
	var C, D, E, F, G, H, I, J, K, L, N, O int64
	p = m.G0
	c = p - 96
	m.G0 = c
	Fn450(m, c+8)
	a = m.M
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != i {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	h = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = c + 96
	return
c:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	d = 255
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(j)+28))
	s = m.G15
	if l8 == 0 {
		k = s
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l8)))
	k = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(j)+4))
	l = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l1, l2&d, l3&d, l4&d, l5&d, l6&d, l7, k, u)
	a = m.M
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		h = 0
		goto a
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto e
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if x == 2 {
		goto f
	}
	Fn187(m, c+95)
	a = m.M
f:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if w == z {
		goto c
	}
	f = c + 56
	n = 0
	A = m.G0
	o = 48
	b = A - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(B)
	Fn3039(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = J
	m.G0 = b + o
g:
	g = c + 56
	K = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	h = 1
	goto a
e:
	Fn189(m, c+56)
	a = m.M
	goto g
}
func Fn1793(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, g, u, v, w, x, y, z, f, e, A, B, j, k int32
	var C, D, E, h, F, c, l, n, G, i, H, d, o, p, I int32
	var J, K, L, N, q, O, P, Q, R, r int64
	s = m.G0
	b = s - 80
	m.G0 = b
	t = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if t != 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn450(m, b+8)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v == 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if u == x {
		goto e
	}
	Fn450(m, b+8)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(z)))
	e = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e + 1
	if e == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	if e != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, f)
	a = m.M
a:
	Fn476(m, l0, l1+4)
	a = m.M
b:
	m.G0 = b + 80
	return
f:
	O = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	i = m.G1
	H = m.G0
	d = H - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(d))) = i + 206064
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i + 525636
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 48
	o = m.G2
	r = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(o+28)<<(uint(r)%64) | base.I64_extend_i32_u(d+p)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(o+p)<<(uint(r)%64) | base.I64_extend_i32_u(d)
	I = m.G1
	Fn217(m, I+3518, d+16, i+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	h = m.G1
	F = m.G0
	c = F - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 206064
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 525636
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	l = m.G2
	q = 32
	n = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(l+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+n)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(l+n)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	G = m.G1
	Fn217(m, G+3518, c+16, h+526316)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(D)
	E = *(*int32)(unsafe.Add(a, uint32(l1)+2))
	*(*int32)(unsafe.Add(a, uint32(l0)+2)) = E
	goto b
e:
	A = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(A)
	B = int32(*(*uint16)(unsafe.Add(a, uint32(g)+15)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(B)
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g)+13)))
	k = 8
	C = j<<(uint(k)%32) | int32(uint32(j)>>(uint(k)%32))
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(C)
	goto b
}
func Fn1881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, e, n, y, f, o, c, p, g, q, r, h, i, z, s, A int32
	var b, B, j, t, d, u, C, D, k, E, v, l, w, F, G int32
	x = m.G1
	e = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[0])))
	if e <= -1 {
		goto c
	}
	n = m.G1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[0]))) = e + 1
	y = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[1]))))
	if y == 0 {
		goto d
	}
	Fn186(m)
	a = m.M
d:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if c == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if p < 1073741824 {
		r = p
		h = c
		goto a
	}
	i = c
b:
	z = m.G31
	s = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < s {
		goto g
	}
	A = m.G31
	*(*int32)(unsafe.Add(a, uint32(A))) = s + 1
g:
	b = m.Env.PyTuple_New(m, int32(3))
	a = m.M
	if b == 0 {
		goto h
	}
	B = m.G31
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = t + 1
i:
	d = m.Env.PyTuple_New(m, int32(2))
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = j
		u = m.G1
		C = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0])))
		*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[0]))) = C + -1
		return d
	}
	G = m.G1
	Fn167(m, G+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	F = m.G1
	Fn167(m, F+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = m.G0
	k = D - 16
	m.G0 = k
	if e != -1 {
		goto j
	}
	E = m.G2
	v = 8
	l = m.G1
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(E+v)<<32 | base.I64_extend_i32_u(l+525876)
	Fn217(m, l+3861, k+v, l+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(h))) = r + 1
	i = h
	goto b
f:
	g = m.G15
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		i = g
		goto b
	}
	r = q
	h = g
	goto a
j:
	w = m.G1
	Fn217(m, w+205496, 125, w+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1890(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, b, n, f, g, o, p, d, q, r, h, i, s, j, k, t int32
	var c, u, v, e, w, x int32
	var y, z, A, B, C, D, E, F int64
	l = m.G0
	b = l - 80
	m.G0 = b
	n = m.G41
	f = *(*int32)(unsafe.Add(a, uint32(n)))
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = g + 1
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	d = m.Env.PyUnicode_FromStringAndSize(m, o, p)
	a = m.M
	if d == 0 {
		w = m.G1
		Fn167(m, w+525588)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		q = m.G1
		Fn368(m, b+40, l1+8, q+494512)
		a = m.M
		r = *(*int32)(unsafe.Add(a, uint32(b)+40))
		if r != 1 {
			v = *(*int32)(unsafe.Add(a, uint32(b)+44))
			e = m.Env.PyTuple_New(m, int32(2))
			a = m.M
			if e == 0 {
				x = m.G1
				Fn167(m, x+525588)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(e)+20)) = v
				*(*int32)(unsafe.Add(a, uint32(e)+16)) = d
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
				*(*int32)(unsafe.Add(a, uint32(l0))) = f
				m.G0 = b + 80
				return
			}
		} else {
			y = *(*int64)(unsafe.Add(a, uint32(b)+72))
			*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
			z = *(*int64)(unsafe.Add(a, uint32(b)+64))
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = z
			A = *(*int64)(unsafe.Add(a, uint32(b)+56))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = A
			B = *(*int64)(unsafe.Add(a, uint32(b)+48))
			*(*int64)(unsafe.Add(a, uint32(b))) = B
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
			C = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(b)+64)) = C
			D = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(b)+56)) = D
			E = *(*int64)(unsafe.Add(a, uint32(b)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+48)) = E
			F = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(b)+40)) = F
			s = m.G2
			*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(s+60)<<32 | base.I64_extend_i32_u(b+40)
			j = m.G1
			k = 32
			t = m.G0
			c = t - k
			m.G0 = c
			*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + k
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = j + 3230
			u = 1
			*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(u)
			*(*int32)(unsafe.Add(a, uint32(c)+24)) = j + 515020
			*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
			Fn2772(m, c+20)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	}
}
func Fn1901(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, e, f, g, q, h, i, r, j, c, d, k, s, l, t int32
	var u, n, o int32
	var v, w, x, y, z int64
	p = m.G0
	b = p - 48
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if e == 2 {
		goto e
	}
	f = e
f:
	g = 1
	Fn1967(m, b+8, l3, f&g, l2&g)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == -1 {
		goto g
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
a:
	m.G0 = b + 48
	return
e:
	f = l1
	goto f
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch r {
	default:
	case 1:
		goto h
	case 2:
		j = h
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != -2 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d < 1073741824 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
b:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(j)
	goto c
h:
	if h&255 != 0 {
		goto c
	}
	j = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if s == 0 {
		goto k
	}
	l = m.Env.PyUnicode_FromStringAndSize(m, c, k)
	a = m.M
	if l != 0 {
		n = l
		goto d
	}
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	if 4294967293 < uint32(i+o) {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
k:
	u = Fn1970(m, c, k)
	a = m.M
	n = u
	goto d
}
func Fn1944(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, d, h, r, e, i, c, f, j, s, t, u, k, l, g int32
	var n, o, p, v, w int32
	var x, y, z, A, B, C, D, E int64
	q = m.G0
	b = q - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn1891(m, b, r+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == -1 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
b:
	m.G0 = b + 48
	return
e:
	v = m.G1
	w = m.G1
	Fn296(m, w+76355, 43, v+494432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 1 {
		p = e
		goto c
	}
	c = e
	f = h + 4
	j = d<<2 + -4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn1891(m, b, s+8, b+44, l3)
	a = m.M
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto h
	}
	Fn224(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto i
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto b
d:
	p = g
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	o = j + -4
	if o != 0 {
		c = g
		f = f + 4
		j = o
		goto g
	}
	goto d
	goto d
}
func Fn2012(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, c, d, r, s, t, u, e, i, f, v, w, x, y, z, g int32
	var j, A, k, b, B, l, n, h, o, p, C, D int32
	var E, F, G, H, I, J, K, L int64
	q = m.G0
	c = q - 48
	m.G0 = c
	d = m.Env.PyDict_New(m)
	a = m.M
	if d == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = m.Env.PyUnicode_FromStringAndSize(m, t, u)
	a = m.M
	if e == 0 {
		goto e
	}
	i = m.Env.PyDict_SetItem(m, d, e, s)
	a = m.M
	if -1 < i {
		goto a
	}
	f = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if f == 0 {
		goto f
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if x == 2 {
		goto g
	}
	Fn187(m, c+47)
	a = m.M
g:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if w != z {
		goto h
	}
	Fn193(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	D = m.G1
	Fn167(m, D+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = m.G1
	Fn167(m, C+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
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
	if -1 < i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = c + 8
	I = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
b:
	m.G0 = c + 48
	return
h:
	g = c + 8
	j = 0
	A = m.G0
	k = 48
	b = A - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(B)
	Fn3039(m, b+36, b+47)
	a = m.M
	E = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = H
	m.G0 = b + k
	goto a
f:
	Fn189(m, c+8)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	goto b
}
func Fn2061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, c, i, q, g, j, r, s, t, k, u, l, d, v, w, x int32
	var y, z, e, n, A, o, b, B, f, h int32
	var C, D, E, F, G, H, I, J, K, L, N, O int64
	p = m.G0
	c = p - 96
	m.G0 = c
	Fn450(m, c+8)
	a = m.M
	i = 1
	q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if q != i {
		goto b
	}
	C = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	h = i
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = c + 96
	return
c:
	Fn193(m, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = 255
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	r = *(*int32)(unsafe.Add(a, uint32(j)+32))
	s = m.G15
	if l5 == 0 {
		k = s
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l5)))
	k = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	l = m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1&g, l2&g, l3&g, l4, k, u)
	a = m.M
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
		h = 0
		goto a
	}
	d = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if d == 0 {
		goto e
	}
	v = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	x = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[2])))
	if x == 2 {
		goto f
	}
	Fn187(m, c+95)
	a = m.M
f:
	y = m.G1
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[3])))
	if w == z {
		goto c
	}
	e = c + 56
	n = 0
	A = m.G0
	o = 48
	b = A - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(B)
	Fn3039(m, b+36, b+47)
	a = m.M
	G = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e))) = J
	m.G0 = b + o
g:
	f = c + 56
	K = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	h = 1
	goto a
e:
	Fn189(m, c+56)
	a = m.M
	goto g
}
func Fn2128(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var p, b, e, f, g, q, h, i, r, j, c, d, k, s, l, t int32
	var u, n, o int32
	var v, w, x, y, z int64
	p = m.G0
	b = p - 48
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if e == 2 {
		goto e
	}
	f = e
f:
	g = 1
	Fn2203(m, b+8, l3, f&g, l2&g)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == -1 {
		goto g
	}
	v = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
a:
	m.G0 = b + 48
	return
e:
	f = l1
	goto f
g:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch r {
	default:
	case 1:
		goto h
	case 2:
		j = h
		goto b
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i != -2 {
		goto i
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d < 1073741824 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	goto a
b:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(j)
	goto c
h:
	if h&255 != 0 {
		goto c
	}
	j = 0
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	k = *(*int32)(unsafe.Add(a, uint32(b)+20))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+16)))
	if s == 0 {
		goto k
	}
	l = m.Env.PyUnicode_FromStringAndSize(m, c, k)
	a = m.M
	if l != 0 {
		n = l
		goto d
	}
	t = m.G1
	Fn167(m, t+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	o = -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	if 4294967293 < uint32(i+o) {
		goto a
	}
	m.Env.Free(m, c)
	a = m.M
	goto a
k:
	u = Fn1970(m, c, k)
	a = m.M
	n = u
	goto d
}
func Fn2172(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, d, h, r, e, i, c, f, j, s, t, u, k, l, g int32
	var n, o, p, v, w int32
	var x, y, z, A, B, C, D, E int64
	q = m.G0
	b = q - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn1873(m, b, r+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == -1 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
b:
	m.G0 = b + 48
	return
e:
	v = m.G1
	w = m.G1
	Fn296(m, w+76355, 43, v+494432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 1 {
		p = e
		goto c
	}
	c = e
	f = h + 4
	j = d<<2 + -4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn1891(m, b, s+8, b+44, l3)
	a = m.M
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto h
	}
	Fn224(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto i
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto b
d:
	p = g
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	o = j + -4
	if o != 0 {
		c = g
		f = f + 4
		j = o
		goto g
	}
	goto d
	goto d
}
func Fn2185(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, B, n, h, i, C, D, E, o, p, q, r, c, j, d, e int32
	var s, t, F, G, u, H, I, v, k, l, J, K, L, w, x, N int32
	var O, y, z, P, f, A, b int32
	g = 0
	if l3 == g {
		b = g
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	h = l3 << 5
c:
	i = l2 + h
	C = *(*int32)(unsafe.Add(a, uint32(i+-24)))
	if C != n {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(i+-28)))
	E = m.Env.Memcmp(m, D, B, n)
	a = m.M
	if E == 0 {
		goto e
	}
d:
	o = h + -32
	if o != 0 {
		h = o
		goto c
	}
	b = g
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b
	return
e:
	p = i + -16
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q == 0 {
		b = p
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = r
	j = p
f:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(j+4)))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s < d {
		goto g
	}
	t = 3
h:
	switch t + -6 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		b = d
		goto a
	}
k:
	b = f
	goto a
b:
	A = c + 16
	if A != r+q<<4 {
		c = A
		j = f
		goto f
	}
	goto k
l:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(z) <= uint32(y+-1) {
		b = d
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = P + (z-y)<<4
	goto b
m:
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	N = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(N) <= uint32(x) {
		b = d
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+12))
	f = O + x<<4
	goto b
j:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G != 0 {
		b = d
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if u == 0 {
		b = d
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = u << 5
n:
	l = H + k
	J = *(*int32)(unsafe.Add(a, uint32(l+-24)))
	if J != v {
		goto o
	}
	K = *(*int32)(unsafe.Add(a, uint32(l+-28)))
	L = m.Env.Memcmp(m, K, I, v)
	a = m.M
	if L == 0 {
		goto p
	}
o:
	w = k + -32
	if w != 0 {
		k = w
		goto n
	}
	b = d
	goto a
i:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	switch F {
	default:
		b = d
		goto a
	case 1:
		goto m
	case 2:
		goto l
	}
g:
	t = s ^ -2147483648
	goto h
p:
	f = l + -16
	goto b
}
func Fn2245(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, h, i, u, j, v, w, f, x, k, y int32
	var l, n, g, z, c, o, p, A, B int32
	var C, D, E, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	d = s
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	t = base.B2i32(e == d)
	if e == d {
		goto c
	}
	h = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = h
	if t == 0 {
		d = e
		goto a
	}
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l1)+232)))
	i = m.Env.PyLong_FromUnsignedLongLong(m, C)
	a = m.M
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	*(*int32)(unsafe.Add(a, uint32(l1)+240)) = u + -1
	n = 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 48
	return
e:
	B = m.G1
	Fn167(m, B+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = m.G1
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	o = m.G2
	q = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o+p)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	A = m.G1
	Fn217(m, A+3518, c+16, g+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn439(m, b+28, j+206518, 24)
	a = m.M
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	E = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = E
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(k)
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(k)
	n = l
	goto f
c:
	h = d + 1
	goto d
}
func Fn2271(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, i, g, j, u, k, v, w, f, x, l int32
	var y, n, h, z, c, o, p, A int32
	var B, C, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d = s
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	t = base.B2i32(e == d)
	if e == d {
		goto c
	}
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = i
	if t == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = u + -1
f:
	m.G0 = b + 48
	return
g:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = m.G1
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	o = m.G2
	q = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o+p)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	A = m.G1
	Fn217(m, A+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn439(m, b+28, k+206518, 24)
	a = m.M
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto f
c:
	i = d + 1
	goto d
}
func Fn2275(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, b, x, f, g, y, o, z, A, c, i, B, C, D, j, E int32
	var F, G, k, H, I, J, e, l, p, K, q, L, N, h, O, r int32
	var P, s, n, Q, d, t, u, R int32
	var S, T, U, V, W, v int64
	w = m.G0
	b = w - 48
	m.G0 = b
	x = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	f = x
b:
	if f == -1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	y = base.B2i32(g == f)
	if g == f {
		goto d
	}
	o = g
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = o
	if y == 0 {
		f = g
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1+24))))
	A = m.G0
	c = A - 16
	m.G0 = c
	switch z & 255 {
	default:
	case 1:
		goto f
	case 2:
		goto g
	}
	i = m.G1
	S = *(*int64)(unsafe.Add(a, uint32(i)+uint32(_consts[22])))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = S
	B = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	if B != 2 {
		goto h
	}
	e = i + 506988
a:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	m.G0 = c + 16
	p = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = p + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	K = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = K + -1
j:
	m.G0 = b + 48
	return
k:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	n = m.G1
	Q = m.G0
	d = Q - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 461977
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n + 526252
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 47
	t = m.G2
	v = 32
	u = 8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(t+28)<<(uint(v)%64) | base.I64_extend_i32_u(d+u)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(t+u)<<(uint(v)%64) | base.I64_extend_i32_u(d)
	R = m.G1
	Fn217(m, R+3518, d+16, n+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	q = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = q + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	L = Fn439(m, b+28, q+206518, 24)
	a = m.M
	if L != 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	h = m.Env.Malloc(m, int32(12))
	a = m.M
	if h == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = O
	W = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(r)
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = P + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = h
	s = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = s
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	goto j
d:
	o = f + 1
	goto e
g:
	k = m.G1
	U = *(*int64)(unsafe.Add(a, uint32(k)+uint32(_consts[24])))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = U
	H = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	if H != 2 {
		goto m
	}
	e = k + 506972
	goto a
f:
	j = m.G1
	T = *(*int64)(unsafe.Add(a, uint32(j)+uint32(_consts[26])))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = T
	E = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 15
	if E != 2 {
		goto n
	}
	e = j + 506956
	goto a
h:
	C = m.G1
	D = Fn272(m, C+506984, c)
	a = m.M
	e = D
	goto a
n:
	F = m.G1
	G = Fn272(m, F+506952, c)
	a = m.M
	e = G
	goto a
m:
	I = m.G1
	J = Fn272(m, I+506968, c)
	a = m.M
	e = J
	goto a
}
func Fn2329(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var q, b, d, h, r, e, i, c, j, f, s, t, u, k, l, g int32
	var n, o, p, v, w int32
	var x, y, z, A, B, C, D, E int64
	q = m.G0
	b = q - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn2216(m, b, r+8, l2, l3, l4)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == -1 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
b:
	m.G0 = b + 48
	return
e:
	v = m.G1
	w = m.G1
	Fn296(m, w+76355, 43, v+494432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 1 {
		p = e
		goto c
	}
	c = e
	j = d<<2 + -4
	f = h + 4
g:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn1891(m, b, s+8, b+44, l4)
	a = m.M
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto h
	}
	Fn224(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto i
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto b
d:
	p = g
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	o = j + -4
	if o != 0 {
		c = g
		j = o
		f = f + 4
		goto g
	}
	goto d
	goto d
}
func Fn2394(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, c, h, i, j, k, l, t, b, n, d, u, o, f, e, v int32
	var p, q, w, g, x, r int32
	var y, z, A, B, C, D, E, F int64
	s = m.G0
	c = s - 80
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(i) < uint32(k) {
		l = i
	} else {
		l = k
	}
	if uint32(l) <= uint32(h) {
		r = 0
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(j)+12))
		b = *(*int32)(unsafe.Add(a, uint32(t+h<<2)))
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = n + 1
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + 1
		u = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		Fn2392(m, c, u)
		a = m.M
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if o != -1 {
			e = c + 48
			y = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(e))) = y
			z = *(*int64)(unsafe.Add(a, uint32(c)+16))
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
			A = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(e)+16)) = A
			B = *(*int64)(unsafe.Add(a, uint32(c)+32))
			*(*int64)(unsafe.Add(a, uint32(e)+24)) = B
			v = *(*int32)(unsafe.Add(a, uint32(c)+4))
			p = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < p {
			} else {
				q = p + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = q
				if q != 0 {
				} else {
					m.Env.X_Py_Dealloc(m, b)
					a = m.M
				}
			}
			w = *(*int32)(unsafe.Add(a, uint32(d)))
			if w == -1 {
			} else {
				Fn1261(m, d)
				a = m.M
			}
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
			*(*int32)(unsafe.Add(a, uint32(d))) = o
			C = *(*int64)(unsafe.Add(a, uint32(e)))
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = C
			D = *(*int64)(unsafe.Add(a, uint32(e)+8))
			*(*int64)(unsafe.Add(a, uint32(d)+16)) = D
			E = *(*int64)(unsafe.Add(a, uint32(e)+16))
			*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
			F = *(*int64)(unsafe.Add(a, uint32(e)+24))
			*(*int64)(unsafe.Add(a, uint32(d)+32)) = F
			g = 0
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
				g = b
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
				if f == 1073741823 {
					g = b
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = f
					if f != 0 {
						g = b
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
						g = b
					}
				}
			}
		}
		x = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = x + 1
		r = g
	}
	m.G0 = c + 80
	return r
}
func Fn2395(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, h, p, q, b, i, d, r, j, f, e, s, k, l, t int32
	var g, u, n int32
	var v, w, x, y, z, A, B, C int64
	o = m.G0
	c = o - 80
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(p) <= uint32(h) {
		n = 0
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = *(*int32)(unsafe.Add(a, uint32(q+h<<2+16)))
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
		}
		d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h + 1
		r = *(*int32)(unsafe.Add(a, uint32(l0)+24))
		Fn2392(m, c, r)
		a = m.M
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if j != -1 {
			e = c + 48
			v = *(*int64)(unsafe.Add(a, uint32(c)+8))
			*(*int64)(unsafe.Add(a, uint32(e))) = v
			w = *(*int64)(unsafe.Add(a, uint32(c)+16))
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = w
			x = *(*int64)(unsafe.Add(a, uint32(c)+24))
			*(*int64)(unsafe.Add(a, uint32(e)+16)) = x
			y = *(*int64)(unsafe.Add(a, uint32(c)+32))
			*(*int64)(unsafe.Add(a, uint32(e)+24)) = y
			s = *(*int32)(unsafe.Add(a, uint32(c)+4))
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
			t = *(*int32)(unsafe.Add(a, uint32(d)))
			if t == -1 {
			} else {
				Fn1261(m, d)
				a = m.M
			}
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = s
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			z = *(*int64)(unsafe.Add(a, uint32(e)))
			*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
			A = *(*int64)(unsafe.Add(a, uint32(e)+8))
			*(*int64)(unsafe.Add(a, uint32(d)+16)) = A
			B = *(*int64)(unsafe.Add(a, uint32(e)+16))
			*(*int64)(unsafe.Add(a, uint32(d)+24)) = B
			C = *(*int64)(unsafe.Add(a, uint32(e)+24))
			*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
			g = 0
		} else {
			f = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < f {
				g = b
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
				if f == 1073741823 {
					g = b
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = f
					if f != 0 {
						g = b
					} else {
						m.Env.X_Py_Dealloc(m, b)
						a = m.M
						g = b
					}
				}
			}
		}
		u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u + 1
		n = g
	}
	m.G0 = c + 80
	return n
}
func Fn2420(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, g, t, h, i, j, k, f, u, v, w, x, d, y int32
	var c, z, l, A, B, C, D, E, F, G, n, o, H, I, e, J int32
	var p, K, q int32
	var L, N int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if s == 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	h = t + 225600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	f = h
d:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	w = m.G1
	if (u^11822|(v^46))&65535 != 0 {
		goto b
	}
	n = w + 66896
	o = 9
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	H = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(H+8)<<32 | base.I64_extend_i32_u(b+16)
	I = m.G1
	Fn214(m, b+36, I+1454, b+24)
	a = m.M
	e = m.Env.Malloc(m, int32(12))
	a = m.M
	if e == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	N = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(e))) = N
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K + 493136
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 48
	return
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = G
	o = F
	goto e
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if x == 3 {
		goto a
	}
	d = l1 + 20
	y = m.G0
	c = y - 32
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	switch z + -2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(A)
	B = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(B+8)<<32 | base.I64_extend_i32_u(b+36)
	C = m.G1
	Fn214(m, c+12, C+30457, c+24)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	L = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	E = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(E)
h:
	m.G0 = c + 32
	goto a
c:
	i = 8
	Fn1429(m, b+i, g+i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if j != 3 {
		goto b
	}
	f = k
	goto d
g:
	l = m.G1
	Fn217(m, l+204526, 113, l+526044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2421(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, g, t, h, i, j, k, f, u, v, w, x, d, y int32
	var c, z, l, A, B, C, D, E, F, G, n, o, H, I, e, J int32
	var p, K, q int32
	var L, N int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if s == 3 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if g != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 3
	t = m.G1
	h = t + 225600
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = h
	f = h
d:
	u = int32(*(*uint16)(unsafe.Add(a, uint32(f))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(f+2))))
	w = m.G1
	if (u^11822|(v^46))&65535 != 0 {
		goto b
	}
	n = w + 66905
	o = 10
e:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = n
	H = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(H+8)<<32 | base.I64_extend_i32_u(b+16)
	I = m.G1
	Fn214(m, b+36, I+1454, b+24)
	a = m.M
	e = m.Env.Malloc(m, int32(12))
	a = m.M
	if e == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = J
	N = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(e))) = N
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(p)
	K = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = K + 493136
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = e
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = q
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 48
	return
a:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	n = G
	o = F
	goto e
b:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if x == 3 {
		goto a
	}
	d = l1 + 20
	y = m.G0
	c = y - 32
	m.G0 = c
	z = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	switch z + -2 {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(A)
	B = m.G2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(B+8)<<32 | base.I64_extend_i32_u(b+36)
	C = m.G1
	Fn214(m, c+12, C+30572, c+24)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = D
	L = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(d))) = L
	E = 3
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(E)
h:
	m.G0 = c + 32
	goto a
c:
	i = 8
	Fn1429(m, b+i, g+i)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = k
	if j != 3 {
		goto b
	}
	f = k
	goto d
g:
	l = m.G1
	Fn217(m, l+204526, 113, l+526044)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, c, b, g, h, e, i, f, j, d, r, s int32
	var t, k, l, n, o, p int64
	q = m.G0
	c = q - 48
	m.G0 = c
	if l1 != 1 {
		goto b
	}
	b = m.Env.Malloc(m, int32(72))
	a = m.M
	if b == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	h = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	t = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = t
	e = m.G1
	k = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[28])))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k
	l = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	n = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	p = *(*int64)(unsafe.Add(a, uint32(e)+uint32(_consts[32])))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+16)) = uint8(i)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
a:
	m.G0 = c + 48
	return
c:
	Fn2748(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		d = f
		goto e
	}
	j = f + 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	d = j
e:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if r != 2 {
		goto f
	}
	s = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(s)
f:
	if !(d < 1073741824) {
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	if d != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, l2)
	a = m.M
	goto a
}
func Fn2509(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var q, b, d, h, r, e, i, c, f, j, s, t, u, k, l, g int32
	var n, o, p, v, w int32
	var x, y, z, A, B, C, D, E int64
	q = m.G0
	b = q - 48
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn1876(m, b, r+8, l2, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i == -1 {
		goto f
	}
	x = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
b:
	m.G0 = b + 48
	return
e:
	v = m.G1
	w = m.G1
	Fn296(m, w+76355, 43, v+494432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	if d == 1 {
		p = e
		goto c
	}
	c = e
	f = h + 4
	j = d<<2 + -4
g:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = c
	Fn1891(m, b, s+8, b+44, l3)
	a = m.M
	t = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[0])))
	if 0 < u {
		goto h
	}
	Fn224(m, c)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto i
	}
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	goto b
d:
	p = g
	goto c
h:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, c)
	a = m.M
	goto a
i:
	o = j + -4
	if o != 0 {
		c = g
		f = f + 4
		j = o
		goto g
	}
	goto d
	goto d
}
func Fn2543(m *base.Module, l0 int32) {
	a := m.M
	var A, f, j, B, C, b, k, e, D, l, n, o, E, c, F, p int32
	var G, q, r, H, d, I, s, J, K, g, L, t, h, u, N, i int32
	var v, w, x, y, z, O int32
	m.Env.PyObject_GC_UnTrack(m, l0)
	a = m.M
	A = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	if f <= -1 {
		goto d
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = f + 1
	B = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[1]))))
	if B == 0 {
		goto e
	}
	Fn186(m)
	a = m.M
e:
	Fn981(m, l0+40)
	a = m.M
	C = m.G9
	b = *(*int32)(unsafe.Add(a, uint32(C)))
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e == 0 {
		goto g
	}
	D = m.G8
	if b == D {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if l != 0 {
		i = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if n != 0 {
		i = n
		goto a
	}
	o = m.G1
	E = m.G0
	c = E - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 20
	*(*int32)(unsafe.Add(a, uint32(c))) = o + 206097
	F = m.G2
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(F+p)<<32 | base.I64_extend_i32_u(c)
	G = m.G1
	Fn217(m, G+3861, c+p, o+526332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.T0[i].(func(*base.Module, int32))(m, l0)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = w
	if w != 0 {
		goto b
	}
	m.Env.X_Py_Dealloc(m, e)
	a = m.M
b:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
	m.Env.X_Py_Dealloc(m, b)
	a = m.M
c:
	z = m.G1
	O = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[0]))) = O + -1
	return
g:
	N = m.G1
	Fn167(m, N+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G0
	g = K - 16
	m.G0 = g
	if f != -1 {
		goto i
	}
	L = m.G2
	t = 8
	h = m.G1
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(L+t)<<32 | base.I64_extend_i32_u(h+525876)
	Fn217(m, h+3861, g+t, h+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(e)+160))
	if q != 0 {
		i = q
		goto a
	}
	r = m.G1
	H = m.G0
	d = H - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 37
	*(*int32)(unsafe.Add(a, uint32(d))) = r + 206117
	I = m.G2
	s = 8
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(I+s)<<32 | base.I64_extend_i32_u(d)
	J = m.G1
	Fn217(m, J+3861, d+s, r+526348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2563(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, b, F, l, s, G, c, n, o, H, t, I, J, g, p, d int32
	var K, L, u, j, k, f, e, N, O, v, w, P, Q, R, S, x int32
	var T, y, U, h, i, V, W, X, Y, z, Z, A, aa, B, ab, ac int32
	var q, ad, C, r, D, ae int32
	_ = U
	E = m.G0
	b = E - 48
	m.G0 = b
	F = m.G1
	l = *(*int32)(unsafe.Add(a, uint32(F)+uint32(_consts[0])))
	if l <= -1 {
		goto e
	}
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))) = l + 1
	G = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[1]))))
	if G == 0 {
		goto f
	}
	Fn186(m)
	a = m.M
f:
	c = l0 + 8
	n = 24
	o = 20
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if H != 1 {
		h = n
		i = o
		goto a
	}
	t = b + 8
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 1 {
		goto g
	}
	u = l0 + 12
h:
	j = *(*int32)(unsafe.Add(a, uint32(c)+24))
	k = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f = *(*int32)(unsafe.Add(a, uint32(u)))
	e = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if uint32(f) < uint32(e) {
		goto b
	}
	if uint32(j) < uint32(f) {
		goto b
	}
	if e == j {
		goto d
	}
	if e == 0 {
		goto i
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(k+e))))
	if N <= -65 {
		goto b
	}
i:
	if f == j {
		goto d
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(k+f))))
	if O <= -65 {
		goto b
	}
d:
	v = f - e
	w = k + e
j:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(t))) = w
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Q != 1 {
		h = n
		i = o
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if S != 47 {
		h = n
		i = o
		goto a
	}
	x = 76
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+92)))
	if T == 3 {
		h = 80
		i = x
		goto a
	}
	y = 80
	U = Fn570(m, l0+y, l0+8)
	a = m.M
	h = y
	i = x
a:
	V = *(*int32)(unsafe.Add(a, uint32(c+h)))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = V
	W = *(*int32)(unsafe.Add(a, uint32(c+i)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = W
	X = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(X+8)<<32 | base.I64_extend_i32_u(b+32)
	Y = m.G1
	Fn214(m, b+20, Y+32327, b+40)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = m.Env.PyUnicode_FromStringAndSize(m, z, Z)
	a = m.M
	if A == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if aa == 0 {
		goto l
	}
	m.Env.Free(m, z)
	a = m.M
l:
	B = m.G1
	ab = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[0]))) = ab + -1
	m.G0 = b + 48
	return A
k:
	ae = m.G1
	Fn167(m, ae+525588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ac = m.G0
	q = ac - 16
	m.G0 = q
	if l != -1 {
		goto m
	}
	ad = m.G2
	C = 8
	r = m.G1
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = base.I64_extend_i32_u(ad+C)<<32 | base.I64_extend_i32_u(r+525876)
	Fn217(m, r+3861, q+C, r+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	P = m.G1
	Fn258(m, k, j, e, f, P+596728)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J != 0 {
		u = l0 + 20
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = *(*int32)(unsafe.Add(a, uint32(c)+20))
	d = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if d == 0 {
		goto c
	}
	if uint32(d) < uint32(g) {
		goto n
	}
	if g == d {
		goto c
	}
o:
	L = m.G1
	Fn258(m, p, g, d, g, L+596088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	v = g - d
	w = p + d
	goto j
n:
	K = int32(*(*int8)(unsafe.Add(a, uint32(p+d))))
	if K < -64 {
		goto o
	}
	goto c
m:
	D = m.G1
	Fn217(m, D+205496, 125, D+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2604(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, b, s, d, e, t, i, g, j, u, k, v, w, f, x, l int32
	var y, n, h, z, c, o, p, A int32
	var B, C, q int64
	r = m.G0
	b = r - 48
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	d = s
a:
	if d == -1 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	t = base.B2i32(e == d)
	if e == d {
		goto c
	}
	i = e
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	if t == 0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = j + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	u = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = u + -1
f:
	m.G0 = b + 48
	return
g:
	Fn2748(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	h = m.G1
	z = m.G0
	c = z - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h + 526252
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	o = m.G2
	q = 32
	p = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(o+28)<<(uint(q)%64) | base.I64_extend_i32_u(c+p)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(o+p)<<(uint(q)%64) | base.I64_extend_i32_u(c)
	A = m.G1
	Fn217(m, A+3518, c+16, h+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = k + 526628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn439(m, b+28, k+206518, 24)
	a = m.M
	if v != 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	B = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = B
	f = m.Env.Malloc(m, int32(12))
	a = m.M
	if f == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	C = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(f))) = C
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(l)
	y = m.G1
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = y + 526220
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = f
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto f
c:
	i = d + 1
	goto d
}
func Fn2672(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, A, b, d, i, j, o, B, C, f, D, c, k, p, E, q int32
	var l, r, F, G, H, I, J, n, s, t, u, v, w, K, L, N int32
	var O, P, Q, R, x, y, z, e, S, T, U, V, W, X, Y, Z int32
	var aa, ab, ac, g, ad, ae int32
	h = 0
	A = m.G0
	b = A - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 17179869184
	d = h
	i = 4
	j = h
d:
	o = l0 + j
	B = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if B == 0 {
		t = d
		u = i
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != C {
		n = i
		goto c
	}
	f = b + 12
	D = m.G0
	c = D - 16
	m.G0 = c
	k = 4
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = p << 1
	if uint32(k) < uint32(q) {
		goto e
	}
	l = k
f:
	r = 4
	Fn2655(m, c+k, p, E, l, r, r)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if F != 1 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, G, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	w = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, w+69205, 15)
	a = m.M
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+29)) = uint8(P)
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(O)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l1
	Q = m.G2
	R = Fn302(m, b+24, w+459993, 3, b+12, Q+325)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+29)))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	z = x | y
	if x != 1 {
		g = z
		goto a
	}
	if y&1 != 0 {
		g = z
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(R)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if S&128 != 0 {
		goto i
	}
	T = m.G1
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	W = *(*int32)(unsafe.Add(a, uint32(V)+12))
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, U, T+75474, 2)
	a = m.M
	g = X
a:
	ad = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ad == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m.Env.Free(m, ae)
	a = m.M
j:
	m.G0 = b + 32
	return g & 1
b:
	v = j + 1
	if v != 256 {
		d = t
		i = u
		j = v
		goto d
	}
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(n+d<<2))) = o
	s = d + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	t = s
	u = n
	goto b
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+16))
	n = J
	goto c
e:
	l = q
	goto f
g:
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = I
	m.G0 = c + 16
	goto k
i:
	Y = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(e)))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+12))
	ac = m.T0[ab].(func(*base.Module, int32, int32, int32) int32)(m, Z, Y+208778, 1)
	a = m.M
	g = ac
	goto a
}
func Fn2691(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, p, q, r, s, t, h, d, i, e, u, v, f int32
	var w, x, y, z, A, B, C, D, g, E, F, G, H, I, J, K int32
	var j, k, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto b
	}
	o = m.G1
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)+12))
	s = m.T0[r].(func(*base.Module, int32, int32, int32) int32)(m, p, o+208779, 9)
	a = m.M
	c = s
a:
	m.G0 = b + 32
	return c
b:
	t = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+209121, 5)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if v&128 != 0 {
		goto c
	}
	f = 1
	w = m.G1
	x = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, w+75301, f)
	a = m.M
	if x != 0 {
		c = f
		goto a
	}
	y = Fn2693(m, l0, l1)
	a = m.M
	if y != 0 {
		c = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	B = *(*int32)(unsafe.Add(a, uint32(A)+12))
	j = B
	k = z
d:
	L = m.G1
	N = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, L+209296, 1)
	a = m.M
	c = N
	goto a
c:
	C = m.G1
	D = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, C+75302, 2)
	a = m.M
	if D != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	E = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	F = Fn2693(m, l0, b+16)
	a = m.M
	if F != 0 {
		c = g
		goto a
	}
	G = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	J = *(*int32)(unsafe.Add(a, uint32(I)+12))
	K = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, H, G+75299, 2)
	a = m.M
	if K != 0 {
		c = g
		goto a
	}
	j = e
	k = d
	goto d
}
func Fn2730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var x, V, j, W, X, y, k, z, e, l, n, o, g, p, q, r int32
	var Y, Z, f, s, A, aa, B, t, C, ab, ac, ad, ae, D, u, E int32
	var v, F, G, af, ag, H, b, ah, ai, aj, ak, I, c, al, am, an int32
	var J, w, K, ao, h, L, N, O, ap, i, P, Q, aq, ar, R, d int32
	var as, at int32
	var S, T, U int64
	x = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(x) <= uint32(l2) {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = V + l2*20
	W = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if W != 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if X != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	k = l1 + 12
	z = 0
	l = y
	o = y * 9
	p = z
	r = z
	e = l
	n = o
	g = p
	q = r
e:
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if e != Y {
		goto a
	}
	Z = m.G0
	f = Z - 16
	m.G0 = f
	s = 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	aa = *(*int32)(unsafe.Add(a, uint32(k)+4))
	B = A << 1
	if uint32(s) < uint32(B) {
		goto f
	}
	t = s
g:
	C = 1
	Fn2655(m, f+s, A, aa, t, C, 9)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ab != C {
		goto h
	}
	ac = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn257(m, ac, ad)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	aq = m.G1
	ar = m.G0
	R = 32
	d = ar - R
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l2
	as = m.G2
	U = base.I64_extend_i32_u(as+R) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = U | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = U | base.I64_extend_i32_u(d+12)
	at = m.G1
	Fn217(m, at+1375, d+16, aq+520840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	O = m.G1
	ap = m.G0
	i = ap - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j + 4
	P = m.G1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = P + 212140
	Q = P + 518884
	Fn784(m, 0, i+8, Q, i+12, Q, O+68985, 55, O+520856)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G1
	ao = m.G0
	h = ao - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j
	L = m.G1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = L + 212140
	N = L + 518884
	Fn784(m, 0, h+8, N, h+12, N, K+69012, 65, K+520872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
a:
	D = 1
	u = e + D
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = u
	E = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	v = E + n
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(q)
	F = 0
	*(*int32)(unsafe.Add(a, uint32(v+5))) = F
	*(*int32)(unsafe.Add(a, uint32(v+D))) = l3
	if g == F {
		goto j
	}
	if uint32(e) < uint32(g) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(E+g*9)+5)) = e
l:
	J = 255
	w = q&J + 1
	if w&J == w {
		l = u
		o = n + 9
		p = e
		r = w
		e = l
		n = o
		g = p
		q = r
		goto e
	}
	goto i
f:
	t = B
	goto g
h:
	ae = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	m.G0 = f + 16
	goto a
m:
	an = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(an+l2*20))) = e
	goto l
k:
	aj = m.G1
	ak = m.G0
	I = 32
	c = ak - I
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
	al = m.G2
	T = base.I64_extend_i32_u(al+I) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = T | base.I64_extend_i32_u(c+12)
	am = m.G1
	Fn217(m, am+1375, c+16, aj+520888)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(l2) < uint32(G) {
		goto m
	}
	af = m.G1
	ag = m.G0
	H = 32
	b = ag - H
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	ah = m.G2
	S = base.I64_extend_i32_u(ah+H) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = S | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = S | base.I64_extend_i32_u(b+12)
	ai = m.G1
	Fn217(m, ai+1375, b+16, af+520904)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2799(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, q, d, b, r, g, h, s, i, j, k, t, u, l, e, v int32
	var f, w, c, n, o int32
	if l2 == 0 {
		goto c
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if uint32(p) <= 48 {
		goto d
	}
	q = 2
	*(*uint16)(unsafe.Add(a, uint32(l5))) = uint16(q)
	d = base.I32_extend16_s(l3)
	if d < 1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = l1
	b = l3 & 65535
	if uint32(b) < uint32(l2) {
		goto f
	}
	r = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+12)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = b - l2
	if l4 != 0 {
		goto g
	}
	c = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = l5
	return
d:
	o = m.G1
	Fn217(m, o+76796, 63, o+522208)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = m.G1
	Fn217(m, n+76763, 67, n+522192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l5)+40)) = f
	w = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+36)) = uint16(w)
	c = 4
	goto a
f:
	l = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+24)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l5)+20)) = 1
	*(*uint16)(unsafe.Add(a, uint32(l5)+12)) = uint16(l)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = b
	e = l2 - b
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = l1 + b
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = v + 76400
	if uint32(e) < uint32(l4) {
		goto h
	}
	c = 3
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = 1
	t = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+24)) = uint16(t)
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = u + 76400
	f = l4
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(l5)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(l5)+28)) = l1
	g = 2
	*(*uint16)(unsafe.Add(a, uint32(l5)+24)) = uint16(g)
	h = 0
	*(*uint16)(unsafe.Add(a, uint32(l5)+12)) = uint16(h)
	*(*int32)(unsafe.Add(a, uint32(l5)+8)) = g
	s = m.G1
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = s + 75232
	i = h - d
	*(*int32)(unsafe.Add(a, uint32(l5)+16)) = i
	j = 3
	if uint32(l4) <= uint32(l2) {
		c = j
		goto a
	}
	k = l4 - l2
	if uint32(k) <= uint32(i) {
		c = j
		goto a
	}
	f = k + d
	goto b
h:
	f = l4 - e
	goto b
}
func Fn2803(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int64, l7 int64, l8 int64) {
	a := m.M
	var u, v, h, w, x, i, y, z, j, A, B int64
	var k, I, l, J, b, K, L, N, O, P, Q, R, f, C, s, S int32
	var T, U, D, V, E, F, t, n, e, g, o, W, p, X, c, Y int32
	var Z, aa, ab, ac, ad, ae, q, af, r, ag, d, ah, ai, aj, ak, al int32
	var am, an, G, H int32
	if uint64(l7) <= uint64(l8) {
		goto e
	}
	if uint64(l7-l8) <= uint64(l8) {
		goto f
	}
	if uint64(l7-l6) <= uint64(l6) {
		goto g
	}
	u = 1
	if uint64(l8<<(uint(u)%64)) <= uint64(l7-l6<<(uint(u)%64)) {
		goto h
	}
g:
	if uint64(l6) <= uint64(l8) {
		goto b
	}
	v = l6 - l8
	if uint64(v) < uint64(l7-v) {
		goto b
	}
	if uint32(l3) <= uint32(l2) {
		goto i
	}
	k = 0
	I = m.G1
	l = I + 522848
	J = m.G0
	b = J - 32
	m.G0 = b
	if uint32(l2) < uint32(k) {
		goto j
	}
	if uint32(l2) < uint32(l3) {
		goto k
	}
	K = m.G2
	h = base.I64_extend_i32_u(K+32) << 32
	if uint32(k) <= uint32(l3) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h | base.I64_extend_i32_u(b+8)
	L = m.G1
	Fn217(m, L+1206, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
c:
	*(*uint16)(unsafe.Add(a, uint32(l0)+8)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	return
m:
	q = 0
	af = m.G1
	r = af + 522832
	ag = m.G0
	d = ag - 32
	m.G0 = d
	if uint32(l2) < uint32(q) {
		goto n
	}
	if uint32(l2) < uint32(e) {
		goto o
	}
	ah = m.G2
	j = base.I64_extend_i32_u(ah+32) << 32
	if uint32(q) <= uint32(e) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j | base.I64_extend_i32_u(d+8)
	ai = m.G1
	Fn217(m, ai+1206, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
h:
	if uint32(l3) <= uint32(l2) {
		G = l3
		H = l4
		goto c
	}
	o = 0
	W = m.G1
	p = W + 522864
	X = m.G0
	c = X - 32
	m.G0 = c
	if uint32(l2) < uint32(o) {
		goto q
	}
	if uint32(l2) < uint32(l3) {
		goto r
	}
	Y = m.G2
	i = base.I64_extend_i32_u(Y+32) << 32
	if uint32(o) <= uint32(l3) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i | base.I64_extend_i32_u(c+8)
	Z = m.G1
	Fn217(m, Z+1206, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	f = l3
t:
	if f == 0 {
		goto u
	}
	C = f + -1
	s = C + l1
	S = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if S == 57 {
		f = C
		goto t
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	U = T + 1
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(U)
	D = l3 - f
	if D == 0 {
		e = l3
		g = l4
		goto a
	}
	base.MemoryFill(m, l1+f, int32(48), D)
	e = l3
	g = l4
a:
	if uint32(l2) < uint32(e) {
		goto m
	}
	G = e
	H = g
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h | base.I64_extend_i32_u(b+8)
	R = m.G1
	Fn217(m, R+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	P = m.G2
	x = base.I64_extend_i32_u(P+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x | base.I64_extend_i32_u(b+8)
	Q = m.G1
	Fn217(m, Q+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	N = m.G2
	w = base.I64_extend_i32_u(N+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = w | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = w | base.I64_extend_i32_u(b+8)
	O = m.G1
	Fn217(m, O+1824, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	if l3 != 0 {
		goto v
	}
	t = 49
d:
	n = base.I32_extend16_s(l4 + 1)
	if n <= base.I32_extend16_s(l5) {
		e = l3
		g = n
		goto a
	}
	if uint32(l2) <= uint32(l3) {
		e = l3
		g = n
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l1+l3))) = uint8(t)
	e = l3 + 1
	g = n
	goto a
v:
	V = 49
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(V)
	E = 48
	F = l3 + -1
	if F == 0 {
		t = E
		goto d
	}
	base.MemoryFill(m, l1+1, int32(48), F)
	t = E
	goto d
s:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = i | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = i | base.I64_extend_i32_u(c+8)
	ae = m.G1
	Fn217(m, ae+1881, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	ac = m.G2
	z = base.I64_extend_i32_u(ac+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = z | base.I64_extend_i32_u(c+8)
	ad = m.G1
	Fn217(m, ad+1881, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l2
	aa = m.G2
	y = base.I64_extend_i32_u(aa+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = y | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = y | base.I64_extend_i32_u(c+8)
	ab = m.G1
	Fn217(m, ab+1824, c+16, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = j | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = j | base.I64_extend_i32_u(d+8)
	an = m.G1
	Fn217(m, an+1881, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	al = m.G2
	B = base.I64_extend_i32_u(al+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = B | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = B | base.I64_extend_i32_u(d+8)
	am = m.G1
	Fn217(m, am+1881, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l2
	aj = m.G2
	A = base.I64_extend_i32_u(aj+32) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = A | base.I64_extend_i32_u(d+12)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = A | base.I64_extend_i32_u(d+8)
	ak = m.G1
	Fn217(m, ak+1824, d+16, r)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2859(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, w, x, y, z, A, k, l, c, B, d, C, n, D int32
	var e, o, p, q, r, E, F, f, G, s, t, H, g, I, J, K int32
	var u, b, L, N, v, O int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if h != 0 {
		goto c
	}
	i = 65535
d:
	if uint32(i) < uint32(l1) {
		goto e
	}
	j = int32(uint32(l1) >> 6)
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(j) < uint32(w) {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = x + -1
a:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(b) < uint32(N) {
		goto g
	}
	v = l0 + 44
h:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	return O
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(A) <= uint32(l1) {
		goto i
	}
	if h != 0 {
		goto j
	}
	k = 1020
k:
	l = k + int32(uint32(l1)>>14)
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if uint32(l) < uint32(c) {
		goto l
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = B + -1
	goto a
c:
	i = 4095
	goto d
f:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = int32(*(*uint16)(unsafe.Add(a, uint32(y+j<<1))))
	b = l1&63 + z
	goto a
b:
	b = u + l1&15
	goto a
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = K + -2
	goto a
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(d+l<<1))))
	n = int32(uint32(l1)>>9)&31 + C
	if uint32(n) < uint32(c) {
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = D + -1
	goto a
j:
	k = 64
	goto k
m:
	e = int32(uint32(l1) >> 4)
	o = e & 31
	p = int32(*(*int16)(unsafe.Add(a, uint32(d+n<<1))))
	q = p & 65535
	if p < 0 {
		goto n
	}
	r = o + q
	if uint32(r) < uint32(c) {
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = E + -1
	goto a
n:
	f = q&32767 + (int32(uint32(o)>>3) | e&24)
	if uint32(f) < uint32(c) {
		goto p
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = G + -1
	goto a
o:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(d+r<<1))))
	u = F
	goto b
p:
	s = e & 7
	t = s + f + 1
	if !(uint32(t) < uint32(c)) {
		H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		b = H + -1
		goto a
	}
	g = 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+f<<(uint(g)%32)))))
	J = int32(*(*uint16)(unsafe.Add(a, uint32(d+t<<(uint(g)%32)))))
	u = I<<(uint(s<<(uint(g)%32)+2)%32)&196608 | J
	goto b
g:
	v = L + b
	goto h
}
func Fn2863(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, k, s, c, S, t, l, u, d, v, T, w, x, U, V, W int32
	var X, Y, Z, aa, g, ab, ac, y, z, ad, ae, A, af, ag, n, B int32
	var C, e, b, ah, D, E, ai, aj, ak, al, am, an, ao, F, G, h int32
	var ap, i, aq, H, ar, o, I, J, K, L, as, at, p, au, N, O int32
	var av, P, q, aw, ax, Q, f, ay, j, az, aA, aB, R, aC, aD int32
	r = *(*int32)(unsafe.Add(a, uint32(l1)+140))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+136))
	if c == 0 {
		goto j
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+144)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+145)))
	l = k
k:
	if l == s {
		goto d
	}
	u = l + 4
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = u
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(d) < uint32(r) {
		B = d
		goto e
	}
	v = d + -65438
	if 1 < uint32(v) {
		goto l
	}
	if S&1 != 0 {
		goto m
	}
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if T != 0 {
		goto n
	}
	w = 65535
o:
	if uint32(w) < uint32(d) {
		goto p
	}
	x = int32(uint32(d) >> 6)
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(x) < uint32(U) {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = V + -1
b:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(g) < uint32(ac) {
		goto r
	}
	y = c
s:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	if z != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
f:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == -1 {
		e = d
		goto g
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ag != -1 {
		goto h
	}
	if t == 1 {
		l = u
		goto k
	}
	switch t {
	default:
	case 1:
		goto u
	case 2:
		goto v
	}
h:
	return
v:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 65533
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	return
u:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b = *(*int32)(unsafe.Add(a, uint32(l1)+96))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if ah != 0 {
		goto w
	}
	D = 65535
x:
	if uint32(D) < uint32(e) {
		goto y
	}
	E = int32(uint32(e) >> 6)
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(E) < uint32(ai) {
		goto z
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = aj + -1
c:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	aA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(j) < uint32(aB) {
		goto A
	}
	R = b
B:
	aC = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aC
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto h
e:
	C = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	return
j:
	if k == s {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = k + 4
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(r) <= uint32(n) {
		e = n
		goto g
	}
	B = n
	goto e
m:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55304
	if v != 0 {
		goto C
	}
	A = 12441
D:
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	goto f
p:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if uint32(Y) <= uint32(d) {
		goto E
	}
	Z = Fn2837(m, c, d)
	a = m.M
	g = Z
	goto b
n:
	w = 4095
	goto o
q:
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(W+x<<1))))
	g = d&63 + X
	goto b
E:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g = aa + -2
	goto b
t:
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	goto f
r:
	y = ab + g<<2
	goto s
C:
	A = 12442
	goto D
y:
	am = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(am) <= uint32(e) {
		goto F
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+44)))
	if an != 0 {
		goto G
	}
	F = 1020
H:
	G = int32(uint32(e)>>14) + F
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(G) < uint32(h) {
		goto I
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = ap + -1
a:
	j = f
	goto c
w:
	D = 4095
	goto x
z:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+4))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(ak+E<<1))))
	j = e&63 + al
	goto c
F:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+20))
	j = ay + -2
	goto c
i:
	f = Q + e&15
	goto a
J:
	q = 1
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(i+p<<(uint(q)%32)))))
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(i+O<<(uint(q)%32)))))
	Q = aw<<(uint(N<<(uint(q)%32)+2)%32)&196608 | ax
	goto i
K:
	P = m.G1
	Fn296(m, P+201183, 93, P+523624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
G:
	ao = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(ao) <= uint32(e) {
		goto K
	}
	F = 64
	goto H
I:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aq = int32(*(*uint16)(unsafe.Add(a, uint32(i+G<<1))))
	H = int32(uint32(e)>>9)&31 + aq
	if !(uint32(H) < uint32(h)) {
		ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
		f = ar + -1
		goto a
	}
	o = int32(uint32(e) >> 4)
	I = o & 31
	J = int32(*(*int16)(unsafe.Add(a, uint32(i+H<<1))))
	K = J & 65535
	if J < 0 {
		goto L
	}
	L = I + K
	if uint32(L) < uint32(h) {
		goto M
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = as + -1
	goto a
L:
	p = int32(uint32(I)>>3) | o&24 + K&32767
	if uint32(p) < uint32(h) {
		goto N
	}
	au = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = au + -1
	goto a
M:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(i+L<<1))))
	Q = at
	goto i
N:
	N = o & 7
	O = N + p + 1
	if uint32(O) < uint32(h) {
		goto J
	}
	av = *(*int32)(unsafe.Add(a, uint32(b)+20))
	f = av + -1
	goto a
A:
	R = aA + j<<2
	goto B
}
func Fn2869(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, c, f, h, i, j, p, q, g, k, l, e, n, o int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		return -1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	if -1 < c {
		goto a
	}
	if b == 1 {
		goto b
	}
	if 204 < uint32((c+11)&255) {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	return 65533
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
	return 65533
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
	return c & 255
c:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	h = c + 32
	if uint32(h&255) <= 20 {
		goto e
	}
	g = 128
	k = 191
f:
	l = 255
	if uint32((k-g)&l) < uint32((f-g)&l) {
		goto d
	}
	e = d + 2
	if uint32(c) < 4294967264 {
		goto g
	}
	if b != 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return 65533
e:
	i = m.G1
	j = h & 255
	p = int32(*(*uint8)(unsafe.Add(a, uint32(i+492520+j))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(i+492499+j))))
	g = p
	k = q
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -2
	return c&31<<6 | f&63
h:
	n = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	if -65 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -3
	*(*int32)(unsafe.Add(a, uint32(l0))) = d + 3
	if !(4294967280 <= uint32(c)) {
		o = 63
		return f&o<<6 | c&15<<12 | n&o
	}
j:
	return 65533
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b + -2
	goto j
}
func Fn2879(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, c, q, i, e, r, s, t, u, v, f, j, w, k, b, x int32
	var g, y, d, h, l, z, A, B, n, o int32
	var C, D, E, F, G, H, I, J, K int64
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = m.Env.PyUnicodeWriter_WriteUTF8(m, q, l1, l2)
	a = m.M
	if -1 < i {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto c
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	if t == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if s == v {
		goto e
	}
	f = c + 8
	j = 0
	w = m.G0
	k = 48
	b = w - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	m.G0 = b + k
f:
	g = c + 8
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto h
	}
	m.T0[l].(func(*base.Module, int32))(m, h)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == 0 {
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
b:
	m.G0 = c + 48
	return int32(uint32(i) >> 31)
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
g:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	if !(0 < B) {
		Fn224(m, d)
		a = m.M
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, q, i, e, r, s, t, u, v, f, j, w, k, b, x int32
	var g, y, d, h, l, z, A, B, n, o int32
	var C, D, E, F, G, H, I, J, K int64
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = m.Env.PyUnicodeWriter_WriteChar(m, q, l1)
	a = m.M
	if -1 < i {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto c
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	if t == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if s == v {
		goto e
	}
	f = c + 8
	j = 0
	w = m.G0
	k = 48
	b = w - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	m.G0 = b + k
f:
	g = c + 8
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto h
	}
	m.T0[l].(func(*base.Module, int32))(m, h)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == 0 {
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
b:
	m.G0 = c + 48
	return int32(uint32(i) >> 31)
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
g:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	if !(0 < B) {
		Fn224(m, d)
		a = m.M
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn2925(m *base.Module, l0 int32) {
	a := m.M
	var l, c, n, o, d, p, q, e, r, s, f, t, u, g, v, w int32
	var h, x, y, i, z, A, j, B, C, k, b, G, H, D, E, F int32
	l = m.G1
	c = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33])))
	if c != 0 {
		n = c
	} else {
		n = l0
	}
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[33]))) = n
	if c == 0 {
	} else {
		o = m.G1
		d = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34])))
		if d != 0 {
			p = d
		} else {
			p = l0
		}
		*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[34]))) = p
		if d == 0 {
		} else {
			q = m.G1
			e = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35])))
			if e != 0 {
				r = e
			} else {
				r = l0
			}
			*(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[35]))) = r
			if e == 0 {
			} else {
				s = m.G1
				f = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36])))
				if f != 0 {
					t = f
				} else {
					t = l0
				}
				*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[36]))) = t
				if f == 0 {
				} else {
					u = m.G1
					g = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37])))
					if g != 0 {
						v = g
					} else {
						v = l0
					}
					*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[37]))) = v
					if g == 0 {
					} else {
						w = m.G1
						h = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38])))
						if h != 0 {
							x = h
						} else {
							x = l0
						}
						*(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[38]))) = x
						if h == 0 {
						} else {
							y = m.G1
							i = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39])))
							if i != 0 {
								z = i
							} else {
								z = l0
							}
							*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[39]))) = z
							if i == 0 {
							} else {
								A = m.G1
								j = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40])))
								if j != 0 {
									B = j
								} else {
									B = l0
								}
								*(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[40]))) = B
								if j == 0 {
								} else {
									C = *(*int32)(unsafe.Add(a, uint32(l0+32)))
									k = 8
									for {
										b = *(*int32)(unsafe.Add(a, uint32(C+k)))
										if b == 0 {
										} else {
											G = m.G1
											H = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[0])))
											if 0 < H {
												D = *(*int32)(unsafe.Add(a, uint32(b)))
												if 1073741823 < D {
												} else {
													E = D + -1
													*(*int32)(unsafe.Add(a, uint32(b))) = E
													if E != 0 {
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
										F = k + 16
										if F != 262152 {
											k = F
											continue
										}
										break
										break
									}
									m.Env.Free(m, C)
									a = m.M
									m.Env.Free(m, l0)
									a = m.M
								}
							}
						}
					}
				}
			}
		}
	}
	return
}
func Fn3012(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var c, g, o, p, h, q, e, d, r, s, t, u, v, w, x, y int32
	var z, i, A, j, k, B, C, D, E, F, G, H, I, f, J, K int32
	var l, n, N, L, O, b, P int32
	if uint32(l1) < uint32(l3) {
		goto d
	}
	c = l3
e:
	g = c << 2
	if c == 0 {
		goto b
	}
	o = 0
	if c == 1 {
		k = o
		B = o
		goto f
	}
	p = 0
	h = p
	q = p
	e = l2
	d = l0
g:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = r - s
	*(*int32)(unsafe.Add(a, uint32(d))) = t - h
	u = 4
	v = d + u
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(e+u)))
	y = w - x
	z = base.B2i32(uint32(r) < uint32(s)) | base.B2i32(uint32(t) < uint32(h))
	*(*int32)(unsafe.Add(a, uint32(v))) = y - z
	i = base.B2i32(uint32(w) < uint32(x)) | base.B2i32(uint32(y) < uint32(z))
	A = 8
	j = q + 2
	if c&536870910 != j {
		h = i
		q = j
		e = e + A
		d = d + A
		goto g
	}
	if c&1 == 0 {
		goto h
	}
	k = i
	B = j
f:
	C = B << 2
	D = l0 + C
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(l2+C)))
	G = E - F
	*(*int32)(unsafe.Add(a, uint32(D))) = G - k
	if uint32(E) < uint32(F) {
		goto a
	}
	if uint32(G) < uint32(k) {
		goto a
	}
b:
	l = l2 + g
	n = l3<<2 - g
i:
	if n == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N == 0 {
		l = l + 4
		n = n + -4
		goto i
	}
c:
	L = m.G1
	O = m.G0
	b = O - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 105
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L + 203602
	P = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L + 524844
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = l1
	goto e
j:
	return
a:
	if uint32(l1) <= uint32(l3) {
		goto c
	}
	H = 2
	I = l1<<(uint(H)%32) - c<<(uint(H)%32)
	f = l0 + g
k:
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J + -1
	if J != 0 {
		goto b
	}
	K = I + -4
	if K == 0 {
		goto c
	}
	I = K
	f = f + 4
	goto k
h:
	if i == 0 {
		goto b
	}
	goto a
	goto a
}
func Fn3095(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, c, q, i, e, r, s, t, u, v, f, j, w, k, b, x int32
	var g, y, d, h, l, z, A, B, n, o int32
	var C, D, E, F, G, H, I, J, K int64
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = m.Env.PyUnicodeWriter_WriteUTF8(m, q, l1, l2)
	a = m.M
	if -1 < i {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto c
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	if t == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if s == v {
		goto e
	}
	f = c + 8
	j = 0
	w = m.G0
	k = 48
	b = w - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	m.G0 = b + k
f:
	g = c + 8
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto h
	}
	m.T0[l].(func(*base.Module, int32))(m, h)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == 0 {
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
b:
	m.G0 = c + 48
	return int32(uint32(i) >> 31)
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
g:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	if !(0 < B) {
		Fn224(m, d)
		a = m.M
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn3096(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, q, i, e, r, s, t, u, v, f, j, w, k, b, x int32
	var g, y, d, h, l, z, A, B, n, o int32
	var C, D, E, F, G, H, I, J, K int64
	p = m.G0
	c = p - 48
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	i = m.Env.PyUnicodeWriter_WriteChar(m, q, l1)
	a = m.M
	if -1 < i {
		goto b
	}
	e = m.Env.PyErr_GetRaisedException(m)
	a = m.M
	if e == 0 {
		goto c
	}
	r = m.G1
	s = *(*int32)(unsafe.Add(a, uint32(e)+4))
	t = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[2])))
	if t == 2 {
		goto d
	}
	Fn187(m, c+47)
	a = m.M
d:
	u = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[3])))
	if s == v {
		goto e
	}
	f = c + 8
	j = 0
	w = m.G0
	k = 48
	b = w - k
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(j)
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(x)
	Fn3039(m, b+36, b+47)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = E
	F = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(f))) = F
	m.G0 = b + k
f:
	g = c + 8
	G = *(*int64)(unsafe.Add(a, uint32(l0)))
	if G == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if h == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		goto h
	}
	m.T0[l].(func(*base.Module, int32))(m, h)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if z == 0 {
		goto a
	}
	m.Env.Free(m, h)
	a = m.M
a:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
	H = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
b:
	m.G0 = c + 48
	return int32(uint32(i) >> 31)
e:
	Fn193(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn189(m, c+8)
	a = m.M
	goto f
g:
	A = m.G1
	B = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[0])))
	if !(0 < B) {
		Fn224(m, d)
		a = m.M
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	if o != 0 {
		goto a
	}
	m.Env.X_Py_Dealloc(m, d)
	a = m.M
	goto a
}
func Fn3102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, b, w, f, j, x, d, k, l, n, o, y, z, A, B, g int32
	var e, p, C, c, D, q, E, F, G, r, s, H, I, h, J, t int32
	var i, u int32
	v = m.G0
	b = v - 48
	m.G0 = b
	w = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[0])))
	if f <= -1 {
		goto b
	}
	j = m.G1
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[0]))) = f + 1
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[1]))))
	if x == 0 {
		goto c
	}
	Fn186(m)
	a = m.M
c:
	if l1 != 0 {
		goto d
	}
	d = m.Env.Malloc(m, int32(8))
	a = m.M
	if d == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 23
	k = m.G1
	*(*int32)(unsafe.Add(a, uint32(d))) = k + 204861
	g = d
	e = k + 525764
f:
	if g != 0 {
		goto g
	}
	m.Env.PyErr_SetRaisedException(m, e)
	a = m.M
a:
	r = -1
h:
	s = m.G1
	H = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[0]))) = H + -1
	m.G0 = b + 48
	return r
e:
	Fn2748(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	I = m.G0
	h = I - 16
	m.G0 = h
	if f != -1 {
		goto i
	}
	J = m.G2
	t = 8
	i = m.G1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(J+t)<<32 | base.I64_extend_i32_u(i+525876)
	Fn217(m, i+3861, h+t, i+526108)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(e+4)))
	G = *(*int32)(unsafe.Add(a, uint32(e+12)))
	Fn190(m, g, F, G)
	a = m.M
	goto a
j:
	p = m.G1
	C = m.G0
	c = C - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 205295
	D = m.G2
	q = 8
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(D+q)<<32 | base.I64_extend_i32_u(c)
	E = m.G1
	Fn217(m, E+3861, c+q, p+525980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.T0[l2].(func(*base.Module, int32, int32, int32))(m, b+8, l0, l1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n == 0 {
		r = l
		goto h
	}
	if n == 2 {
		o = b + 8
		y = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn3058(m, o, l, y)
		a = m.M
		Fn3036(m, o)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if z != 1 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(b)+36))
	g = B
	e = A
	goto f
i:
	u = m.G1
	Fn217(m, u+205496, 125, u+526124)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3152(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var aU, f, b, o, s, E, R, ar, g, t, as, S, h, F, G, H int32
	var at, aV, aW, T, aX, aY, U, au, av, aZ, I, V, aw, a0, W, a1 int32
	var X, a2, Y, u, J, a3, ax, v, a4, a5, a6, a7, Z, ay, i, w int32
	var az, aa, j, K, L, N, aA, a8, a9, ab, ba, bb, ac, aB, aC, bc int32
	var O, ad, aD, bd, ae, be, af, bf, ag, x, P, bg, aE, y, bh, aF int32
	var bi, r, p, bj, z, A, bk, aG, ah, bl, aH, bm, B, C, bn, bo int32
	var e, Q, bp, n, ai, aI, bq, aj, aJ, br, ak, aK, bs, al, aL, bt int32
	var am, aM, bu, an, aN, bv, ao, aO, aP, bw, ap, aQ, bx, aq, aR, by int32
	var aS, aT, bz, bA, D, bB, bC, q int32
	var k, c, l, d int64
	aU = m.G0
	f = aU - 32
	m.G0 = f
	if uint32(l1) <= uint32(l2) {
		goto d
	}
	b = l0 + l2
	o = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if o <= -1 {
		goto u
	}
	e = o & 255
v:
	if 255 < uint32(e) {
		goto w
	}
	Q = 1
	if uint32((e+-97)&255) < 26 {
		D = Q
		goto e
	}
	if e == 95 {
		D = Q
		goto e
	}
	if uint32((e+-48)&255) < 10 {
		D = Q
		goto e
	}
	if uint32(e+-65) < 26 {
		D = Q
		goto e
	}
w:
	bp = m.G1
	n = bp + 341932
	if uint32(e) < 63744 {
		goto x
	}
	ai = 398
y:
	aI = ai + 199
	bq = *(*int32)(unsafe.Add(a, uint32(n+aI<<3)))
	if uint32(e) < uint32(bq) {
		goto z
	}
	aj = aI
A:
	aJ = aj + 99
	br = *(*int32)(unsafe.Add(a, uint32(n+aJ<<3)))
	if uint32(e) < uint32(br) {
		goto B
	}
	ak = aJ
C:
	aK = ak + 50
	bs = *(*int32)(unsafe.Add(a, uint32(n+aK<<3)))
	if uint32(e) < uint32(bs) {
		goto D
	}
	al = aK
E:
	aL = al + 25
	bt = *(*int32)(unsafe.Add(a, uint32(n+aL<<3)))
	if uint32(e) < uint32(bt) {
		goto F
	}
	am = aL
G:
	aM = am + 12
	bu = *(*int32)(unsafe.Add(a, uint32(n+aM<<3)))
	if uint32(e) < uint32(bu) {
		goto H
	}
	an = aM
I:
	aN = an + 6
	bv = *(*int32)(unsafe.Add(a, uint32(n+aN<<3)))
	if uint32(e) < uint32(bv) {
		goto J
	}
	ao = aN
K:
	aO = 3
	aP = ao + aO
	bw = *(*int32)(unsafe.Add(a, uint32(n+aP<<(uint(aO)%32))))
	if uint32(e) < uint32(bw) {
		goto L
	}
	ap = aP
M:
	aQ = ap + 2
	bx = *(*int32)(unsafe.Add(a, uint32(n+aQ<<3)))
	if uint32(e) < uint32(bx) {
		goto N
	}
	aq = aQ
O:
	aR = aq + 1
	by = *(*int32)(unsafe.Add(a, uint32(n+aR<<3)))
	if uint32(e) < uint32(by) {
		goto P
	}
	aS = aR
Q:
	aT = n + aS<<3
	bz = *(*int32)(unsafe.Add(a, uint32(aT)))
	bA = *(*int32)(unsafe.Add(a, uint32(aT+4)))
	D = base.B2i32(uint32(bz) <= uint32(e)) & base.B2i32(uint32(e) <= uint32(bA))
e:
	q = D&255 ^ 1
c:
	m.G0 = f + 32
	return q
d:
	q = 1
	goto c
R:
	bB = m.G1
	bC = m.G1
	Fn296(m, bC+76355, 43, bB+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	s = 0
	if uint32(o) < 4294967232 {
		q = s
		goto c
	}
	E = l1 - l2
	if 4294967264 <= uint32(o) {
		goto S
	}
	R = 2
T:
	if uint32(R) <= uint32(E) {
		g = R
		goto o
	}
	q = s
	goto c
o:
	t = f + 12
	if g == 0 {
		goto p
	}
	as = g + -7
	if uint32(g) < uint32(as) {
		goto U
	}
	S = as
V:
	h = 0
W:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b+h))))
	G = base.I32_extend8_s(F)
	if G < 0 {
		goto X
	}
	if ((b+3)&-4-b-h)&3 != 0 {
		goto Y
	}
	if uint32(S) <= uint32(h) {
		u = h
		goto q
	}
	H = h
Z:
	at = b + H
	aV = *(*int32)(unsafe.Add(a, uint32(at+4)))
	aW = *(*int32)(unsafe.Add(a, uint32(at)))
	if (aV|aW)&-2139062144 != 0 {
		u = H
		goto q
	}
	T = H + 8
	if uint32(T) < uint32(S) {
		H = T
		goto Z
	}
	u = T
q:
	if uint32(g) <= uint32(u) {
		v = u
		goto f
	}
	J = u
aa:
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(b+J))))
	if a3 < 0 {
		v = J
		goto f
	}
	ax = J + 1
	if g != ax {
		J = ax
		goto aa
	}
p:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
ab:
	a4 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if a4 != 0 {
		q = s
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if a5 == 0 {
		goto ac
	}
	if 4294967264 <= uint32(o) {
		goto ad
	}
	Z = 2
ae:
	if uint32(Z) <= uint32(E) {
		i = Z
		goto r
	}
	goto d
af:
	if 4294967287 < uint32(o) {
		q = s
		goto c
	}
	ar = 4
	if uint32(E) < uint32(ar) {
		q = s
		goto c
	}
	g = ar
	goto o
S:
	if 4294967280 <= uint32(o) {
		goto af
	}
	R = 3
	goto T
U:
	S = 0
	goto V
f:
	if uint32(v) < uint32(g) {
		h = v
		goto W
	}
	goto p
Y:
	v = h + 1
	goto f
X:
	k = 1103806595072
	aX = m.G1
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX+76402+F))))
	switch aY + -2 {
	case 0:
		goto ag
	case 1:
		goto ah
	case 2:
		goto ai
	default:
		c = k
	}
a:
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = c | base.I64_extend_i32_u(h)
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto ab
k:
	v = Y + 1
	goto f
g:
	X = h + 2
	if uint32(g) <= uint32(X) {
		c = 0
		goto a
	}
	a2 = int32(*(*int8)(unsafe.Add(a, uint32(b+X))))
	if a2 <= -65 {
		Y = X
		goto k
	}
	c = 2203318222848
	goto a
aj:
	V = int32(*(*int8)(unsafe.Add(a, uint32(b+av))))
	switch F + -240 {
	case 0:
		goto ak
	default:
	case 4:
		goto al
	}
	if 2 < uint32((G+15)&255) {
		c = k
		goto a
	}
	if V < -64 {
		goto l
	}
	c = k
	goto a
am:
	I = int32(*(*int8)(unsafe.Add(a, uint32(b+au))))
	switch F + -224 {
	case 0:
		goto an
	default:
	case 13:
		goto ao
	}
	if uint32((G+31)&255) < 12 {
		goto ap
	}
	if G&-2 != -18 {
		c = k
		goto a
	}
	if I < -64 {
		goto g
	}
	c = k
	goto a
aq:
	aZ = int32(*(*int8)(unsafe.Add(a, uint32(b+U))))
	if -65 < aZ {
		c = k
		goto a
	}
	Y = U
	goto k
ai:
	av = h + 1
	if uint32(av) < uint32(g) {
		goto aj
	}
	c = 0
	goto a
ah:
	au = h + 1
	if uint32(au) < uint32(g) {
		goto am
	}
	c = 0
	goto a
ag:
	U = h + 1
	if uint32(U) < uint32(g) {
		goto aq
	}
	c = 0
	goto a
ao:
	if -97 < I {
		c = k
		goto a
	}
	goto g
an:
	if I&-32 == -96 {
		goto g
	}
	c = k
	goto a
ap:
	if I < -64 {
		goto g
	}
	c = k
	goto a
l:
	aw = h + 2
	if uint32(aw) < uint32(g) {
		goto ar
	}
	c = 0
	goto a
al:
	if -113 < V {
		c = k
		goto a
	}
	goto l
ak:
	if uint32((V+112)&255) < 48 {
		goto l
	}
	c = k
	goto a
ar:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(b+aw))))
	if !(a0 <= -65) {
		c = 2203318222848
		goto a
	}
	W = h + 3
	if uint32(g) <= uint32(W) {
		c = 0
		goto a
	}
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(b+W))))
	if a1 < -64 {
		Y = W
		goto k
	}
	c = 3302829850624
	goto a
r:
	w = f + 12
	if i == 0 {
		goto s
	}
	az = i + -7
	if uint32(i) < uint32(az) {
		goto as
	}
	aa = az
at:
	j = 0
au:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+j))))
	L = base.I32_extend8_s(K)
	if L < 0 {
		goto av
	}
	if ((b+3)&-4-b-j)&3 != 0 {
		goto aw
	}
	if uint32(aa) <= uint32(j) {
		x = j
		goto t
	}
	N = j
ax:
	aA = b + N
	a8 = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	a9 = *(*int32)(unsafe.Add(a, uint32(aA)))
	if (a8|a9)&-2139062144 != 0 {
		x = N
		goto t
	}
	ab = N + 8
	if uint32(ab) < uint32(aa) {
		N = ab
		goto ax
	}
	x = ab
t:
	if uint32(i) <= uint32(x) {
		y = x
		goto h
	}
	P = x
ay:
	bg = int32(*(*int8)(unsafe.Add(a, uint32(b+P))))
	if bg < 0 {
		y = P
		goto h
	}
	aE = P + 1
	if i != aE {
		P = aE
		goto ay
	}
s:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
az:
	bh = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if bh != 0 {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bi = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aF + bi
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aF
	r = f + 24
	p = *(*int32)(unsafe.Add(a, uint32(r)))
	bj = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if p != bj {
		goto aA
	}
	B = 0
	C = 0
i:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	bn = *(*int32)(unsafe.Add(a, uint32(f)))
	if bn != 1 {
		goto R
	}
	bo = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = bo
	goto v
aB:
	if 4294967287 < uint32(o) {
		goto d
	}
	ay = 4
	if uint32(E) < uint32(ay) {
		goto d
	}
	i = ay
	goto r
ad:
	if 4294967280 <= uint32(o) {
		goto aB
	}
	Z = 3
	goto ae
ac:
	a6 = m.G1
	a7 = m.G1
	Fn296(m, a7+76355, 43, a6+532752)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
as:
	aa = 0
	goto at
h:
	if uint32(y) < uint32(i) {
		j = y
		goto au
	}
	goto s
aw:
	y = j + 1
	goto h
av:
	l = 1103806595072
	ba = m.G1
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+76402+K))))
	switch bb + -2 {
	case 0:
		goto aC
	case 1:
		goto aD
	case 2:
		goto aE
	default:
		d = l
	}
b:
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = d | base.I64_extend_i32_u(j)
	*(*int32)(unsafe.Add(a, uint32(w))) = 1
	goto az
m:
	y = ag + 1
	goto h
j:
	af = j + 2
	if uint32(i) <= uint32(af) {
		d = 0
		goto b
	}
	bf = int32(*(*int8)(unsafe.Add(a, uint32(b+af))))
	if bf <= -65 {
		ag = af
		goto m
	}
	d = 2203318222848
	goto b
aF:
	ad = int32(*(*int8)(unsafe.Add(a, uint32(b+aC))))
	switch K + -240 {
	case 0:
		goto aG
	default:
	case 4:
		goto aH
	}
	if 2 < uint32((L+15)&255) {
		d = l
		goto b
	}
	if ad < -64 {
		goto n
	}
	d = l
	goto b
aI:
	O = int32(*(*int8)(unsafe.Add(a, uint32(b+aB))))
	switch K + -224 {
	case 0:
		goto aJ
	default:
	case 13:
		goto aK
	}
	if uint32((L+31)&255) < 12 {
		goto aL
	}
	if L&-2 != -18 {
		d = l
		goto b
	}
	if O < -64 {
		goto j
	}
	d = l
	goto b
aM:
	bc = int32(*(*int8)(unsafe.Add(a, uint32(b+ac))))
	if -65 < bc {
		d = l
		goto b
	}
	ag = ac
	goto m
aE:
	aC = j + 1
	if uint32(aC) < uint32(i) {
		goto aF
	}
	d = 0
	goto b
aD:
	aB = j + 1
	if uint32(aB) < uint32(i) {
		goto aI
	}
	d = 0
	goto b
aC:
	ac = j + 1
	if uint32(ac) < uint32(i) {
		goto aM
	}
	d = 0
	goto b
aK:
	if -97 < O {
		d = l
		goto b
	}
	goto j
aJ:
	if O&-32 == -96 {
		goto j
	}
	d = l
	goto b
aL:
	if O < -64 {
		goto j
	}
	d = l
	goto b
n:
	aD = j + 2
	if uint32(aD) < uint32(i) {
		goto aN
	}
	d = 0
	goto b
aH:
	if -113 < ad {
		d = l
		goto b
	}
	goto n
aG:
	if uint32((ad+112)&255) < 48 {
		goto n
	}
	d = l
	goto b
aN:
	bd = int32(*(*int8)(unsafe.Add(a, uint32(b+aD))))
	if !(bd <= -65) {
		d = 2203318222848
		goto b
	}
	ae = j + 3
	if uint32(i) <= uint32(ae) {
		d = 0
		goto b
	}
	be = int32(*(*int8)(unsafe.Add(a, uint32(b+ae))))
	if be < -64 {
		ag = ae
		goto m
	}
	d = 3302829850624
	goto b
aA:
	z = 1
	*(*int32)(unsafe.Add(a, uint32(r))) = p + z
	A = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if -1 < base.I32_extend8_s(A) {
		B = z
		C = A
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = p + 2
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aG = bk & 63
	ah = A & 31
	if !(223 < uint32(A)) {
		B = z
		C = ah<<6 | aG
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = p + 3
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	aH = aG<<6 | bl&63
	if !(240 <= uint32(A)) {
		B = z
		C = aH | ah<<12
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = p + 4
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(p)+3)))
	B = z
	C = aH<<6 | bm&63 | ah<<18&1835008
	goto i
x:
	ai = 0
	goto y
z:
	aj = ai
	goto A
B:
	ak = aj
	goto C
D:
	al = ak
	goto E
F:
	am = al
	goto G
H:
	an = am
	goto I
J:
	ao = an
	goto K
L:
	ap = ao
	goto M
N:
	aq = ap
	goto O
P:
	aS = aq
	goto Q
}
func Fn3194(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var y, z, A, B, C, c, g, d, e, h, D, f, S, T, l, n int32
	var E, F, o, U, V, i, p, W, X, q, r, G, H, s, Y, Z int32
	var t, u, v, j, b, I, J, K, L, w, N, k, aa, x, O, P int32
	var Q, R int32
	var ab, ac, ad, ae, af, ag int64
	y = 4
	z = -16
	A = l1<<(uint(y)%32) + z
	B = int32(uint32(l1) >> 1)
	C = l0 + B<<(uint(y)%32)
	c = l0
	g = l2
	d = C
	e = l0 + A
	h = l2 + A
	D = B
	f = C + z
a:
	S = *(*int32)(unsafe.Add(a, uint32(d)+4))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(l) < uint32(n) {
		goto b
	}
	E = n
c:
	F = m.Env.Memcmp(m, S, T, E)
	a = m.M
	if F != 0 {
		goto d
	}
	o = l - n
e:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+12)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if o != 0 {
		goto f
	}
	i = base.B2i32(uint32(U) < uint32(V))
g:
	if i != 0 {
		goto h
	}
	p = c
i:
	ab = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ac
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(q) < uint32(r) {
		goto j
	}
	G = r
k:
	H = m.Env.Memcmp(m, W, X, G)
	a = m.M
	if H != 0 {
		goto l
	}
	s = q - r
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if s != 0 {
		goto n
	}
	t = base.B2i32(uint32(Y) < uint32(Z))
o:
	if t != 0 {
		goto p
	}
	u = e
q:
	ad = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(h))) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(u)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ae
	v = 4
	j = d + i<<(uint(v)%32)
	b = c + (i^1)<<(uint(v)%32)
	I = t << (uint(v) % 32)
	J = f - I
	K = I + e
	L = -16
	w = g + 16
	N = D + -1
	if N != 0 {
		c = b
		g = w
		d = j
		e = K + L
		h = h + L
		D = N
		f = J
		goto a
	}
	k = J + 16
	if l1&1 == 0 {
		P = b
		Q = j
		goto r
	}
	aa = base.B2i32(uint32(b) < uint32(k))
	if uint32(b) < uint32(k) {
		goto s
	}
	x = j
t:
	af = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(w))) = ag
	O = 4
	P = b + aa<<(uint(O)%32)
	Q = j + base.B2i32(uint32(k) <= uint32(b))<<(uint(O)%32)
r:
	if P != k {
		goto u
	}
	if Q == K+0 {
		goto v
	}
u:
	R = m.G1
	Fn217(m, R+84110, 153, R+522416)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	E = l
	goto c
d:
	o = F
	goto e
f:
	i = base.B2i32(o < 0)
	goto g
h:
	p = d
	goto i
j:
	G = q
	goto k
l:
	s = H
	goto m
n:
	t = base.B2i32(s < 0)
	goto o
p:
	u = f
	goto q
s:
	x = b
	goto t
v:
	return
}
func Fn3237(m *base.Module, l0 int32) {
	a := m.M
	var j, g, k, d, i, b, l, B, n, C, D, o, E, p, F, q int32
	var r, G, s, c, e, t, f, H, u, I, J, v, K, w, L, x int32
	var N, h, y, z, A int32
	var O, P int64
	j = 2
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(g) < uint32(j) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = j
	i = 0
e:
	b = k + i
	l = *(*int32)(unsafe.Add(a, uint32(b+24)))
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l != B {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+20)))
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = m.Env.Memcmp(m, n, C, l)
	a = m.M
	if D != 0 {
		goto b
	}
	o = b + 28
	E = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	p = b + 12
	F = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if E == F {
		goto f
	}
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(q)
f:
	r = d + -1
	G = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if G == 0 {
		goto g
	}
	m.Env.Free(m, n)
	a = m.M
g:
	if uint32(g) <= uint32(d+0) {
		A = r
		goto h
	}
	s = g - d
	c = b + 32
	e = r
i:
	t = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = k + e<<4
	H = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	if t != H {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	I = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	J = m.Env.Memcmp(m, u, I, t)
	a = m.M
	if J != 0 {
		goto c
	}
	v = c + 12
	K = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	w = f + -4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if K == L {
		goto j
	}
	x = 0
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(x)
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(x)
j:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if N == 0 {
		h = e
		goto d
	}
	m.Env.Free(m, u)
	a = m.M
	h = e
d:
	y = s + -1
	if y != 0 {
		s = y
		c = c + 16
		e = h
		goto i
	}
	A = h
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = A
a:
	return
b:
	z = i + 16
	if g<<4+-16 != z {
		d = d + 1
		i = z
		goto e
	}
	goto a
c:
	O = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(f))) = P
	h = e + 1
	goto d
}
func Fn3256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, i, g, e, W, w, X, c, n, x, o, y, Y, z, p, q int32
	var Z, aa, ab, ac, ad, j, A, B, C, D, E, F, G, H, h, f int32
	var ae, k, I, af, d, r, J, s, K, ag, L, t, u, ah, ai, aj int32
	var ak, al, l, N, O, P, Q, R, S, T, U, am, v, an, b, ao int32
	V = m.G0
	i = V - 16
	m.G0 = i
	if l1 <= -1 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(l1) <= uint32(g) {
		H = l1
		goto a
	}
	e = l1 - g
	W = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(W-g) {
		j = g
		goto b
	}
	w = 4
	X = m.G0
	c = X - 16
	m.G0 = c
	n = e + g
	if uint32(e) <= uint32(n) {
		goto f
	}
	x = 0
	Fn257(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = m.G2
	v = m.G1
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(am+39)<<32 | base.I64_extend_i32_u(v+207164)
	an = m.G0
	b = an - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v + 2171
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = v + 531512
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn2772(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = H
	h = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(l1) <= uint32(h) {
		U = l1
		goto c
	}
	f = l1 - h
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(f) <= uint32(ae-h) {
		l = h
		goto d
	}
	k = l0 + 12
	I = 4
	af = m.G0
	d = af - 16
	m.G0 = d
	r = f + h
	if uint32(f) <= uint32(r) {
		goto g
	}
	J = 0
	Fn257(m, J, J)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = 2
	C = A + j<<(uint(B)%32)
	if uint32(e) < uint32(B) {
		F = j
		G = C
		goto h
	}
	D = e<<2 + -4
	if D == 0 {
		goto i
	}
	base.MemoryFill(m, C, int32(0), D)
i:
	E = j + e
	F = E + -1
	G = A + E<<2 + -4
h:
	*(*int32)(unsafe.Add(a, uint32(G))) = 0
	H = F + 1
	goto a
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = ad
	goto b
f:
	o = 4
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = y << 1
	if uint32(n) < uint32(z) {
		goto k
	}
	p = n
l:
	if uint32(p) < uint32(o) {
		goto m
	}
	q = p
n:
	Fn3157(m, c+o, y, Y, q, w, w)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if Z != 1 {
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn257(m, aa, ab)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	p = z
	goto l
m:
	q = o
	goto n
o:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ac
	m.G0 = c + 16
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U
	m.G0 = i + 16
	return
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	O = 2
	P = N + l<<(uint(O)%32)
	if uint32(f) < uint32(O) {
		S = P
		T = l
		goto p
	}
	Q = f<<2 + -4
	if Q == 0 {
		goto q
	}
	base.MemoryFill(m, P, int32(0), Q)
q:
	R = l + f
	S = N + R<<2 + -4
	T = R + -1
p:
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	U = T + 1
	goto c
r:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = al
	goto d
g:
	s = 4
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(k)+4))
	L = K << 1
	if uint32(r) < uint32(L) {
		goto s
	}
	t = r
t:
	if uint32(t) < uint32(s) {
		goto u
	}
	u = t
v:
	Fn3157(m, d+s, K, ag, u, I, I)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ah != 1 {
		goto w
	}
	ai = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn257(m, ai, aj)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	t = L
	goto t
u:
	u = s
	goto v
w:
	ak = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ak
	m.G0 = d + 16
	goto r
}
func Fn3348(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var Q, c, n, R, S, h, T, d, C, U, V, W, X, D, Y, Z int32
	var aa, s, ab, ac, ad, E, o, i, ae, e, F, af, ag, ah, ai, G int32
	var aj, ak, al, t, am, an, ao, u, l, v, j, ap, f, H, aq, ar int32
	var as, at, I, au, av, aw, w, ax, J, ay, az, k, x, y, aA, g int32
	var K, aB, aC, aD, aE, L, aF, aG, aH, z, aI, N, aJ, aK, O, A int32
	var aL, B, aM, b, aN, aO, aP, aQ, aR, aS, p, q int32
	var aT, aU, aV, aW, r, P int64
	Q = m.G0
	c = Q - 32
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n)+354)))
	if R != 1 {
		goto k
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(n)+355)))
	if S != 0 {
		goto l
	}
k:
	h = c + 20
	T = m.G0
	d = T - 32
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C)+354)))
	if U != 0 {
		goto m
	}
	Fn3145(m, h, l1, l2, l3, l4, l5)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(h)))
	if V == 0 {
		goto f
	}
a:
	m.G0 = d + 32
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ac == 0 {
		goto g
	}
n:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = aS
	q = 1
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = c + 32
	return
o:
	ao = *(*int32)(unsafe.Add(a, uint32(n)+348))
	if ao == 1 {
		goto p
	}
	u = E << 3
	l = m.Env.Malloc(m, u)
	a = m.M
	if l == 0 {
		goto q
	}
	v = u + -4
	if v == 0 {
		goto r
	}
	base.MemoryFill(m, l, int32(0), v)
r:
	*(*int32)(unsafe.Add(a, uint32(v+l))) = 0
	j = c + 20
	ap = m.G0
	f = ap - 32
	m.G0 = f
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(H)+354)))
	if aq != 0 {
		goto s
	}
	Fn3145(m, j, l1, l2, l3, l, o)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(j)))
	if ar == 0 {
		goto h
	}
c:
	m.G0 = f + 32
	J = l5 << 2
	if J == 0 {
		goto t
	}
	base.MemoryCopy(m, l4, l, J)
t:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+20))
	az = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.Env.Free(m, l)
	a = m.M
	p = az
	q = ay
	goto b
g:
	p = l1
	q = 0
	goto b
l:
	ad = *(*int32)(unsafe.Add(a, uint32(n)+324))
	E = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	o = E << 1
	if uint32(l5) < uint32(o) {
		goto o
	}
	i = c + 20
	ae = m.G0
	e = ae - 32
	m.G0 = e
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(F)+354)))
	if af != 0 {
		goto u
	}
	Fn3145(m, i, l1, l2, l3, l4, l5)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(i)))
	if ag == 0 {
		goto i
	}
d:
	m.G0 = e + 32
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if an != 0 {
		goto n
	}
	goto g
v:
	if W&1 == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(h)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	Fn3144(m, d+4, l3, Y, D, D, d+16)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z != 2 {
		goto w
	}
	aa = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	s = m.G1
	Fn223(m, s+475994, 43, d+16, s+529144, s+529608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto a
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(C)+355)))
	Fn3145(m, h, l1, l2, l3, l4, l5)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if X != 0 {
		goto v
	}
	goto f
w:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ab
	aT = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(h))) = aT
	goto a
x:
	if ah&1 == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = l1
	Fn3144(m, e+4, l3, aj, G, G, e+16)
	a = m.M
	ak = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ak != 2 {
		goto y
	}
	al = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = al
	t = m.G1
	Fn223(m, t+475994, 43, e+16, t+529144, t+529608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	goto d
u:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(F)+355)))
	Fn3145(m, i, l1, l2, l3, l4, l5)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai != 0 {
		goto x
	}
	goto i
y:
	am = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = am
	aU = *(*int64)(unsafe.Add(a, uint32(e)+4))
	*(*int64)(unsafe.Add(a, uint32(i))) = aU
	goto d
z:
	O = 0
	A = 2
	aL = m.G1
	B = aL + 529592
	aM = m.G0
	b = aM - 32
	m.G0 = b
	if uint32(A) < uint32(l5) {
		goto A
	}
	aN = m.G2
	r = base.I64_extend_i32_u(aN+32) << 32
	if uint32(O) <= uint32(l5) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	aO = m.G1
	Fn217(m, aO+1206, b+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn194(m, 4, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	k = c + 20
	x = c + 12
	y = 2
	aA = m.G0
	g = aA - 32
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(K)+354)))
	if aB != 0 {
		goto C
	}
	Fn3145(m, k, l1, l2, l3, x, y)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(k)))
	if aC == 0 {
		goto j
	}
e:
	m.G0 = g + 32
	if 3 <= uint32(l5) {
		goto z
	}
	N = l5 << 2
	if N == 0 {
		goto D
	}
	base.MemoryCopy(m, l4, c+12, N)
D:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+24))
	p = aK
	q = aJ
	goto b
E:
	if as&1 == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)+8))
	au = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l1
	Fn3144(m, f+4, l3, au, I, I, f+16)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if av != 2 {
		goto F
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = aw
	w = m.G1
	Fn223(m, w+475994, 43, f+16, w+529144, w+529608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	goto c
s:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H)+355)))
	Fn3145(m, j, l1, l2, l3, l, o)
	a = m.M
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	if at != 0 {
		goto E
	}
	goto h
F:
	ax = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ax
	aV = *(*int64)(unsafe.Add(a, uint32(f)+4))
	*(*int64)(unsafe.Add(a, uint32(j))) = aV
	goto c
G:
	if aD&1 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = l1
	Fn3144(m, g+4, l3, aF, L, L, g+16)
	a = m.M
	aG = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aG != 2 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aH
	z = m.G1
	Fn223(m, z+475994, 43, g+16, z+529144, z+529608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	goto e
C:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(K)+355)))
	Fn3145(m, k, l1, l2, l3, x, y)
	a = m.M
	aE = *(*int32)(unsafe.Add(a, uint32(k)))
	if aE != 0 {
		goto G
	}
	goto j
H:
	aI = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = aI
	aW = *(*int64)(unsafe.Add(a, uint32(g)+4))
	*(*int64)(unsafe.Add(a, uint32(k))) = aW
	goto e
B:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	aR = m.G1
	Fn217(m, aR+1881, b+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = A
	aP = m.G2
	P = base.I64_extend_i32_u(aP+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = P | base.I64_extend_i32_u(b+8)
	aQ = m.G1
	Fn217(m, aQ+1881, b+16, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3361(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, d, i, e, o, j, p, g, q, r, s, t int32
	var u, h, v, w, x, y, z, A, B, C, D, E, F, c int32
	var G int64
	k = m.G0
	b = k - 32
	m.G0 = b
	f = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != f {
		goto c
	}
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+474120, 4)
	a = m.M
	if o != 0 {
		c = f
		goto a
	}
	j = l0 + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto d
	}
	g = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn3362(m, j, l1)
	a = m.M
	if s == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+474116, 4)
	a = m.M
	c = F
	goto a
b:
	z = m.G1
	A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, z+209296, 1)
	a = m.M
	c = A
	goto a
d:
	t = m.G1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+75302, 2)
	a = m.M
	if u != 0 {
		c = f
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 521948
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn3362(m, j, b+16)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	x = m.G1
	y = Fn840(m, b, x+75299, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn3363(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, H, I int32
	var J, K, L, c int32
	var N, O, P int64
	l = m.G0
	b = l - 32
	m.G0 = b
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if N^2|O == 0 {
		goto b
	}
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+474120, 4)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3364(m, l0, l1)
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
d:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+474116, 4)
	a = m.M
	c = L
	goto a
c:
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
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3364(m, l0, b+16)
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
	goto d
}
func Fn3378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if n == 255 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn3379(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn3379(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn3391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, f, l, n, d, i, e, o, j, p, g, q, r, s, t int32
	var u, h, v, w, x, y, z, A, B, C, D, E, F, c int32
	var G int64
	k = m.G0
	b = k - 32
	m.G0 = b
	f = 1
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l != f {
		goto c
	}
	n = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+474120, 4)
	a = m.M
	if o != 0 {
		c = f
		goto a
	}
	j = l0 + 1
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto d
	}
	g = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, g)
	a = m.M
	if r != 0 {
		c = g
		goto a
	}
	s = Fn3392(m, j, l1)
	a = m.M
	if s == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 32
	return c
c:
	B = m.G1
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	E = *(*int32)(unsafe.Add(a, uint32(D)+12))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, C, B+474116, 4)
	a = m.M
	c = F
	goto a
b:
	z = m.G1
	A = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, z+209296, 1)
	a = m.M
	c = A
	goto a
d:
	t = m.G1
	u = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, t+75302, 2)
	a = m.M
	if u != 0 {
		c = f
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	v = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = v + 521948
	G = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	w = Fn3392(m, j, b+16)
	a = m.M
	if w != 0 {
		c = h
		goto a
	}
	x = m.G1
	y = Fn840(m, b, x+75299, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn3394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, h, d, i, e, o, p, f, q, r, s, t, u, v int32
	var w, x, g, y, z, A, B, C, D, E, j, k, F, G, H, I int32
	var J, K, L, c int32
	var N, O, P int64
	l = m.G0
	b = l - 32
	m.G0 = b
	N = *(*int64)(unsafe.Add(a, uint32(l0)))
	O = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if N^2|O == 0 {
		goto b
	}
	n = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	o = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, n+474120, 4)
	a = m.M
	if o != 0 {
		c = h
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if p&128 != 0 {
		goto c
	}
	f = 1
	q = m.G1
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, q+75301, f)
	a = m.M
	if r != 0 {
		c = f
		goto a
	}
	s = Fn3395(m, l0, l1)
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
d:
	F = m.G1
	G = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, F+209296, 1)
	a = m.M
	c = G
a:
	m.G0 = b + 32
	return c
b:
	H = m.G1
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, I, H+474116, 4)
	a = m.M
	c = L
	goto a
c:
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
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	z = Fn3395(m, l0, b+16)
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
	goto d
}
func Fn3408(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, n, o, h, d, i, e, p, q, f, r, s, t, u, v int32
	var w, x, y, g, z, A, B, C, D, E, F, j, k, G, H, I int32
	var J, K, L, N, c int32
	var O int64
	l = m.G0
	b = l - 32
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 2 {
		goto b
	}
	o = m.G1
	h = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(i)+12))
	p = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, o+474120, 4)
	a = m.M
	if p != 0 {
		c = h
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if q&128 != 0 {
		goto c
	}
	f = 1
	r = m.G1
	s = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, r+75301, f)
	a = m.M
	if s != 0 {
		c = f
		goto a
	}
	t = Fn3409(m, l0, l1)
	a = m.M
	if t != 0 {
		c = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = *(*int32)(unsafe.Add(a, uint32(v)+12))
	j = w
	k = u
d:
	G = m.G1
	H = m.T0[j].(func(*base.Module, int32, int32, int32) int32)(m, k, G+209296, 1)
	a = m.M
	c = H
a:
	m.G0 = b + 32
	return c
b:
	I = m.G1
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(K)+12))
	N = m.T0[L].(func(*base.Module, int32, int32, int32) int32)(m, J, I+474116, 4)
	a = m.M
	c = N
	goto a
c:
	x = m.G1
	y = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, x+75302, 2)
	a = m.M
	if y != 0 {
		c = h
		goto a
	}
	g = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	z = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = z + 521948
	O = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	A = Fn3409(m, l0, b+16)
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
	j = e
	k = d
	goto d
}
func Fn3417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, f, o, p, i, d, j, e, q, r, g, s, t, u, v int32
	var w, x, y, z, h, A, B, C, D, E, F, G, k, l, H, I int32
	var J, K, L, N, O, c int32
	var P int64
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if o == 255 {
		goto b
	}
	p = m.G1
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(j)+12))
	q = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, p+474120, 4)
	a = m.M
	if q != 0 {
		c = i
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if r&128 != 0 {
		goto c
	}
	g = 1
	s = m.G1
	t = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, s+75301, g)
	a = m.M
	if t != 0 {
		c = g
		goto a
	}
	u = Fn3379(m, f, l1)
	a = m.M
	if u != 0 {
		c = g
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)+12))
	k = x
	l = v
d:
	H = m.G1
	I = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l, H+209296, 1)
	a = m.M
	c = I
a:
	m.G0 = b + 32
	return c
b:
	J = m.G1
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	O = m.T0[N].(func(*base.Module, int32, int32, int32) int32)(m, K, J+474116, 4)
	a = m.M
	c = O
	goto a
c:
	y = m.G1
	z = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, y+75302, 2)
	a = m.M
	if z != 0 {
		c = i
		goto a
	}
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	A = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = A + 521948
	P = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	B = Fn3379(m, f, b+16)
	a = m.M
	if B != 0 {
		c = h
		goto a
	}
	C = m.G1
	D = *(*int32)(unsafe.Add(a, uint32(b)+16))
	E = *(*int32)(unsafe.Add(a, uint32(b)+20))
	F = *(*int32)(unsafe.Add(a, uint32(E)+12))
	G = m.T0[F].(func(*base.Module, int32, int32, int32) int32)(m, D, C+75299, 2)
	a = m.M
	if G != 0 {
		c = h
		goto a
	}
	k = e
	l = d
	goto d
}
func Fn3436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, b, r, s, f, g, t, u, h, i, e, j, k, v, d, w int32
	var x, l, n, y, z, A, o, B, c, C, p int32
	var D, E int64
	q = m.G0
	b = q - 32
	m.G0 = b
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1708)))
	if r == 1 {
		goto b
	}
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	E = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if D^2|E == 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+584))
	if s == 2 {
		goto d
	}
	f = l1 + 216
	g = *(*int32)(unsafe.Add(a, uint32(l0)+640))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g)+354)))
	if t != 1 {
		h = 0
		goto e
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(g)+355)))
	h = u
e:
	Fn3162(m, b+16, l0, f, l2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if e == 2 {
		d = i
		goto f
	}
	if e&h&1 == 0 {
		l = e
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn3161(m, b+4, l2, i, j, j, l0, f)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k != 2 {
		l = k
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = v
f:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 2 <= uint32(w) {
		goto g
	}
	m.Env.Free(m, d)
	a = m.M
c:
	x = Fn3338(m, l0, l1, l2)
	a = m.M
	p = x
h:
	m.G0 = b + 32
	return p
g:
	A = m.G2
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(A+369)<<32 | base.I64_extend_i32_u(b+28)
	o = m.G1
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o + 3000
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o + 534108
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn2772(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	y = m.G1
	z = m.G1
	Fn296(m, z+76355, 43, y+531288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = m.G1
	Fn217(m, n+211340, 81, n+530792)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	p = base.B2i32(l == 1)
	goto h
}
func Fn3458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var t, b, u, v, e, w, g, x, h, y, z, i, A, j, f, B int32
	var c, k, l, C, D, E, n, o, p, q, F, d, G int32
	var r, s int64
	t = m.G0
	b = t - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	if uint32(l3) < uint32(l5) {
		goto a
	}
	if uint32(l5+1) < uint32(l4) {
		goto a
	}
	u = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if v != 2 {
		goto b
	}
	e = m.Env.Malloc(m, int32(2))
	a = m.M
	if e == 0 {
		goto c
	}
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(w)
	j = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = j
	f = m.G1
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 206630
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 527436
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 24
	k = m.G2
	r = 32
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(k+28)<<(uint(r)%64) | base.I64_extend_i32_u(c+l)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(k+l)<<(uint(r)%64) | base.I64_extend_i32_u(c)
	C = m.G1
	Fn217(m, C+3518, c+16, f+527452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	o = m.G2
	p = 32
	s = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(o+p)<<(uint(s)%64) | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(o+358)<<(uint(s)%64) | base.I64_extend_i32_u(b+8)
	q = m.G1
	F = m.G0
	d = F - p
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q + 1606
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = q + 526812
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if i != 1 {
		n = 0
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	n = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 48
	return
b:
	g = 8
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(h)+8))
	z = *(*int32)(unsafe.Add(a, uint32(h)+72))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, b+g, x+(y+-1)&-8+g, b+24)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i != 2 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = A
	goto d
}
func Fn3459(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var u, b, g, v, e, w, h, x, i, y, z, j, A, k, f, B int32
	var c, l, n, C, D, E, o, p, q, r, F, d, G int32
	var s, t int64
	u = m.G0
	b = u - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	if uint32(l3) < uint32(l5) {
		goto a
	}
	if uint32(l5+1) < uint32(l4) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	g = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+40)) = uint16(g)
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+9)))
	if v != g {
		goto b
	}
	e = m.Env.Malloc(m, int32(2))
	a = m.M
	if e == 0 {
		goto c
	}
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(w)
	k = e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
	f = m.G1
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 206630
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f + 527436
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 24
	l = m.G2
	s = 32
	n = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(l+28)<<(uint(s)%64) | base.I64_extend_i32_u(c+n)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(l+n)<<(uint(s)%64) | base.I64_extend_i32_u(c)
	C = m.G1
	Fn217(m, C+3518, c+16, f+527452)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn2748(m, 2, 1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l3
	p = m.G2
	q = 32
	t = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(p+q)<<(uint(t)%64) | base.I64_extend_i32_u(b+4)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(p+358)<<(uint(t)%64) | base.I64_extend_i32_u(b+8)
	r = m.G1
	F = m.G0
	d = F - q
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r + 1606
	G = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(G)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = r + 526812
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn2772(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if j != 1 {
		o = 0
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = D
	o = 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 48
	return
b:
	h = 8
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = *(*int32)(unsafe.Add(a, uint32(i)+8))
	z = *(*int32)(unsafe.Add(a, uint32(i)+72))
	m.T0[z].(func(*base.Module, int32, int32, int32))(m, b+h, x+(y+-1)&-8+h, b+24)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 2 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = A
	goto d
}
func Fn3507(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, d, p, f, h, q, i, j, r, s, t, e, u, v, w int32
	var g, x, c, k, l, y int32
	var z, n int64
	o = m.G0
	b = o - 48
	m.G0 = b
	if l2 != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if d == p {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
d:
	m.G0 = b + 48
	return
e:
	g = m.G1
	x = m.G0
	c = x - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 461977
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g + 594652
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	k = m.G2
	n = 32
	l = 8
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(k+28)<<(uint(n)%64) | base.I64_extend_i32_u(c+l)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(k+l)<<(uint(n)%64) | base.I64_extend_i32_u(c)
	y = m.G1
	Fn217(m, y+3518, c+16, g+594668)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(d) < 128 {
		goto f
	}
	f = d&63 | -128
	h = int32(uint32(d) >> 6)
	if 2048 <= uint32(d) {
		goto g
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(f)
	q = h | 192
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	e = 2
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	u = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u + 594628
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	v = Fn439(m, b+28, b+12, e)
	a = m.M
	if v != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	z = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	goto d
f:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(d)
	e = 1
	goto a
g:
	i = int32(uint32(d) >> 12)
	j = h&63 | -128
	if !(65535 < uint32(d)) {
		*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(f)
		*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
		r = i | 224
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(r)
		e = 3
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
	s = i&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(s)
	t = int32(uint32(d)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(t)
	e = 4
	goto a
}
func Fn3609(m *base.Module, l0 int32, l1 int32) int32 {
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
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = Fn786(m, r+8, s, d, f)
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
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	z = Fn786(m, x+8, y, b, w+521948)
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
func Fn3644(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, D, i, e, d, f, t, E, l, F, G, u, H, n, I, b int32
	var J, K, L, N, O, P, Q, v, r, R, S, T, U, s, w, V int32
	var o, W, c, X, Y, Z, aa, ab, ac, ad, x, ae, g, af, y, ag int32
	var h, ah, j int32
	var p, z, A, q, B, C int64
	k = 0
	D = m.G0
	i = D - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(e) < uint32(d) {
		j = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	if E == 0 {
		goto b
	}
	if uint32(f) < uint32(e) {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(e-d) < uint32(l) {
		j = k
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	G = m.Env.Memcmp(m, F, t+d, l)
	a = m.M
	if G != 0 {
		j = k
		goto a
	}
	u = l + d
	if uint32(u) < uint32(l) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
e:
	j = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = i + 16
	return
f:
	y = m.G1
	ag = m.G0
	h = ag - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y + 206688
	ah = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y + 527552
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	x = m.G1
	ae = m.G0
	g = ae - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = x + 206688
	af = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = x + 527552
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	if uint32(f) < uint32(e) {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 1
	v = e - d
	r = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(v) < uint32(r) {
		j = k
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[S].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, i, l1, i+8, t+d, v, R, r)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if T&1 == 0 {
		j = k
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	s = U + d
	w = s + r
	if uint32(w) < uint32(s) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	goto e
c:
	H = m.G1
	n = H + 533724
	I = m.G0
	b = I - 32
	m.G0 = b
	if uint32(f) < uint32(d) {
		goto h
	}
	if uint32(f) < uint32(e) {
		goto i
	}
	J = m.G2
	p = base.I64_extend_i32_u(J+32) << 32
	if uint32(d) <= uint32(e) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	K = m.G1
	Fn217(m, K+1206, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Q = m.G1
	Fn217(m, Q+1881, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	O = m.G2
	A = base.I64_extend_i32_u(O+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = A | base.I64_extend_i32_u(b+8)
	P = m.G1
	Fn217(m, P+1881, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	L = m.G2
	z = base.I64_extend_i32_u(L+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = z | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = z | base.I64_extend_i32_u(b+8)
	N = m.G1
	Fn217(m, N+1824, b+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	V = m.G1
	o = V + 533708
	W = m.G0
	c = W - 32
	m.G0 = c
	if uint32(f) < uint32(d) {
		goto k
	}
	if uint32(f) < uint32(e) {
		goto l
	}
	X = m.G2
	q = base.I64_extend_i32_u(X+32) << 32
	if uint32(d) <= uint32(e) {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	Y = m.G1
	Fn217(m, Y+1206, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+8)
	ad = m.G1
	Fn217(m, ad+1881, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ab = m.G2
	C = base.I64_extend_i32_u(ab+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = C | base.I64_extend_i32_u(c+8)
	ac = m.G1
	Fn217(m, ac+1881, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	Z = m.G2
	B = base.I64_extend_i32_u(Z+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = B | base.I64_extend_i32_u(c+8)
	aa = m.G1
	Fn217(m, aa+1824, c+16, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3647(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var I, j, e, d, f, s, J, k, K, L, t, u, N, g, O, P int32
	var l, Q, b, R, S, T, U, V, W, X, v, q, Y, Z, w, aa int32
	var ab, r, x, y, ac, h, ad, z, A, B, C, D, i, ae, n, af int32
	var c, ag, ah, ai, aj, ak, al, am int32
	var o, E, F, p, G, H int64
	I = m.G0
	j = I - 16
	m.G0 = j
	e = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(e) < uint32(d) {
		i = 0
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if J == 0 {
		goto c
	}
	if uint32(f) < uint32(e) {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(e-d) < uint32(k) {
		i = 0
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	L = m.Env.Memcmp(m, K, s+d, k)
	a = m.M
	if L != 0 {
		i = 0
		goto a
	}
	t = k + d
	if uint32(k) <= uint32(t) {
		z = t
		A = d
		goto b
	}
	u = m.G1
	N = m.G0
	g = N - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = u + 206688
	O = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(O)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = u + 527552
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn2772(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ae = m.G1
	n = ae + 533708
	af = m.G0
	c = af - 32
	m.G0 = c
	if uint32(f) < uint32(d) {
		goto f
	}
	if uint32(f) < uint32(e) {
		goto g
	}
	ag = m.G2
	p = base.I64_extend_i32_u(ag+32) << 32
	if uint32(d) <= uint32(e) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p | base.I64_extend_i32_u(c+8)
	ah = m.G1
	Fn217(m, ah+1206, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = j + 16
	return
b:
	B = 1
	if l5 == 0 {
		i = B
		goto a
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = A + C
	if l5 == C {
		i = B
		goto a
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = z + D
	i = D
	goto a
c:
	if uint32(f) < uint32(e) {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 1
	v = e - d
	q = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(v) < uint32(q) {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[Z].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, j, l1, j+8, s+d, v, Y, q)
	a = m.M
	w = 0
	aa = *(*int32)(unsafe.Add(a, uint32(j)))
	if aa&1 == w {
		i = w
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+4))
	r = ab + d
	x = r + q
	if uint32(r) <= uint32(x) {
		z = x
		A = r
		goto b
	}
	y = m.G1
	ac = m.G0
	h = ac - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = y + 206688
	ad = 1
	*(*uint16)(unsafe.Add(a, uint32(h)+28)) = uint16(ad)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = y + 527552
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 12
	Fn2772(m, h+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G1
	l = P + 533724
	Q = m.G0
	b = Q - 32
	m.G0 = b
	if uint32(f) < uint32(d) {
		goto j
	}
	if uint32(f) < uint32(e) {
		goto k
	}
	R = m.G2
	o = base.I64_extend_i32_u(R+32) << 32
	if uint32(d) <= uint32(e) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	S = m.G1
	Fn217(m, S+1206, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	X = m.G1
	Fn217(m, X+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	V = m.G2
	F = base.I64_extend_i32_u(V+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = F | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = F | base.I64_extend_i32_u(b+8)
	W = m.G1
	Fn217(m, W+1881, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	T = m.G2
	E = base.I64_extend_i32_u(T+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = E | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = E | base.I64_extend_i32_u(b+8)
	U = m.G1
	Fn217(m, U+1824, b+16, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	i = 0
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = p | base.I64_extend_i32_u(c+8)
	am = m.G1
	Fn217(m, am+1881, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ak = m.G2
	H = base.I64_extend_i32_u(ak+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = H | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = H | base.I64_extend_i32_u(c+8)
	al = m.G1
	Fn217(m, al+1881, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	ai = m.G2
	G = base.I64_extend_i32_u(ai+32) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = G | base.I64_extend_i32_u(c+12)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = G | base.I64_extend_i32_u(c+8)
	aj = m.G1
	Fn217(m, aj+1824, c+16, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, j, N, O, g, B, h, P, d, Q, k, R, S, T, e int32
	var C, U, V, l, n, W, X, o, D, Y, Z, aa, p, q, ab, ac int32
	var r, E, ad, ae, s, af, ag, ah, ai, aj, t, ak, F, i, al, f int32
	var G, am, an, u, v, ao, ap, w, H, aq, ar, as, x, y, at, au int32
	var z, I, av, aw, A, ax, ay, az, aA, aB, J, K, aC, aD, aE, aF int32
	var aG, aH, aI, c int32
	var aJ int64
	L = m.G0
	b = L - 32
	m.G0 = b
	j = 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != j {
		goto d
	}
	O = m.G1
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(B)+12))
	P = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, O+474120, 4)
	a = m.M
	if P != 0 {
		c = j
		goto a
	}
	d = l0 + 4
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if Q&128 != 0 {
		goto e
	}
	k = 1
	R = m.G1
	S = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, R+75301, k)
	a = m.M
	if S != 0 {
		c = k
		goto a
	}
	T = m.G0
	e = T - 16
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C&33554432 != 0 {
		goto f
	}
	if C&67108864 != 0 {
		goto g
	}
	U = Fn524(m, d, l1)
	a = m.M
	s = U
b:
	m.G0 = e + 16
	if s != 0 {
		c = k
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	J = ah
	K = af
h:
	aC = m.G1
	aD = m.T0[J].(func(*base.Module, int32, int32, int32) int32)(m, K, aC+209296, 1)
	a = m.M
	c = aD
a:
	m.G0 = b + 32
	return c
d:
	aE = m.G1
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	aG = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+12))
	aI = m.T0[aH].(func(*base.Module, int32, int32, int32) int32)(m, aF, aE+474116, 4)
	a = m.M
	c = aI
	goto a
e:
	ai = m.G1
	aj = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, g, ai+75302, 2)
	a = m.M
	if aj != 0 {
		c = j
		goto a
	}
	t = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	ak = m.G1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ak + 521948
	aJ = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aJ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	F = 16
	i = b + F
	al = m.G0
	f = al - F
	m.G0 = f
	G = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if G&33554432 != 0 {
		goto i
	}
	if G&67108864 != 0 {
		goto j
	}
	am = Fn524(m, d, i)
	a = m.M
	A = am
c:
	m.G0 = f + 16
	if A != 0 {
		c = t
		goto a
	}
	ax = m.G1
	ay = *(*int32)(unsafe.Add(a, uint32(b)+16))
	az = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, ay, ax+75299, 2)
	a = m.M
	if aB != 0 {
		c = t
		goto a
	}
	J = h
	K = g
	goto h
g:
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	p = 9
	q = aa
k:
	ab = m.G1
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+86023+q&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+p+-2))) = uint8(ac)
	r = p + -1
	E = int32(uint32(q) >> 4)
	if E != 0 {
		p = r
		q = E
		goto k
	}
	ad = m.G1
	ae = Fn789(m, l1, 1, ad+476457, 2, e+8+r+-1, 9-r)
	a = m.M
	s = ae
	goto b
f:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	l = 9
	n = V
l:
	W = m.G1
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W+477204+n&15))))
	*(*uint8)(unsafe.Add(a, uint32(e+8+l+-2))) = uint8(X)
	o = l + -1
	D = int32(uint32(n) >> 4)
	if D != 0 {
		l = o
		n = D
		goto l
	}
	Y = m.G1
	Z = Fn789(m, l1, 1, Y+476457, 2, e+8+o+-1, 9-o)
	a = m.M
	s = Z
	goto b
j:
	as = *(*int32)(unsafe.Add(a, uint32(d)))
	x = 9
	y = as
m:
	at = m.G1
	au = int32(*(*uint8)(unsafe.Add(a, uint32(at+86023+y&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+x+-2))) = uint8(au)
	z = x + -1
	I = int32(uint32(y) >> 4)
	if I != 0 {
		x = z
		y = I
		goto m
	}
	av = m.G1
	aw = Fn789(m, i, 1, av+476457, 2, f+8+z+-1, 9-z)
	a = m.M
	A = aw
	goto c
i:
	an = *(*int32)(unsafe.Add(a, uint32(d)))
	u = 9
	v = an
n:
	ao = m.G1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao+477204+v&15))))
	*(*uint8)(unsafe.Add(a, uint32(f+8+u+-2))) = uint8(ap)
	w = u + -1
	H = int32(uint32(v) >> 4)
	if H != 0 {
		u = w
		v = H
		goto n
	}
	aq = m.G1
	ar = Fn789(m, i, 1, aq+476457, 2, f+8+w+-1, 9-w)
	a = m.M
	A = ar
	goto c
}
func Fn3740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, d, l, n, g, o, p, h, q, r, e, s, t, f, u int32
	var v, w, i, x, y, j, z, A, B, C, D, c int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	l = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 39)
	a = m.M
	if l == 0 {
		goto d
	}
	c = 1
a:
	m.G0 = b + 16
	return c
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn2787(m, b, n, 1, 0)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if uint32(g) < 129 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	p = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, o)
	a = m.M
	if p != 0 {
		goto b
	}
f:
	e = 1
	s = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 39)
	a = m.M
	if s != 0 {
		c = e
		goto a
	}
	t = m.G1
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	u = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l1, t+461962, 3)
	a = m.M
	if u != 0 {
		c = e
		goto a
	}
	v = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 39)
	a = m.M
	if v != 0 {
		c = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn2787(m, b, w, 1, 0)
	a = m.M
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	if uint32(i) < 129 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	y = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, x)
	a = m.M
	if y != 0 {
		goto c
	}
h:
	A = m.T0[d].(func(*base.Module, int32, int32) int32)(m, l1, 39)
	a = m.M
	if A == 0 {
		goto i
	}
	c = 1
	goto a
b:
	c = 1
	goto a
e:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	r = m.T0[q].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+h, g-h)
	a = m.M
	if r == 0 {
		goto f
	}
	goto b
c:
	c = 1
	goto a
g:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	z = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l1, b+j, i-j)
	a = m.M
	if z == 0 {
		goto h
	}
	goto c
i:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if B != 1 {
		c = 0
		goto a
	}
	C = m.G1
	D = m.T0[f].(func(*base.Module, int32, int32, int32) int32)(m, l1, C+461965, 12)
	a = m.M
	c = D
	goto a
}
func Fn3742(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, g, K, f, c, h, B, t, d, l, n, o, C, L, N, u int32
	var O, P, v, D, E, Q, p, w, F, R, x, S, y, T, z, i int32
	var q, U, G, j, V, W, r, k, X, H, A, Y, I, Z, s, aa int32
	var ab, ac, ad, ae, af, ag int32
	var e, b int64
	J = m.G0
	g = J - 16
	m.G0 = g
	if l2 != 0 {
		goto l
	}
	K = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(K)
b:
	m.G0 = g + 16
	return
l:
	f = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if -1 < f {
		goto m
	}
	if uint32(f) < 4294967232 {
		goto h
	}
	if 4294967264 <= uint32(f) {
		goto n
	}
	c = 2
i:
	if uint32(l2) < uint32(c) {
		goto o
	}
	h = g + 4
	if c == 0 {
		goto j
	}
	B = c + -7
	if uint32(c) < uint32(B) {
		goto p
	}
	t = B
q:
	d = 0
r:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1+d))))
	n = base.I32_extend8_s(l)
	if n < 0 {
		goto s
	}
	if ((l1+3)&-4-l1-d)&3 != 0 {
		goto t
	}
	if uint32(t) <= uint32(d) {
		i = d
		goto k
	}
	o = d
u:
	C = l1 + o
	L = *(*int32)(unsafe.Add(a, uint32(C+4)))
	N = *(*int32)(unsafe.Add(a, uint32(C)))
	if (L|N)&-2139062144 != 0 {
		i = o
		goto k
	}
	u = o + 8
	if uint32(u) < uint32(t) {
		o = u
		goto u
	}
	i = u
k:
	if uint32(c) <= uint32(i) {
		j = i
		goto c
	}
	q = i
v:
	U = int32(*(*int8)(unsafe.Add(a, uint32(l1+q))))
	if U < 0 {
		j = q
		goto c
	}
	G = q + 1
	if c != G {
		q = G
		goto v
	}
j:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
w:
	V = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if V != 0 {
		goto x
	}
	W = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if W == 0 {
		goto y
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+8))
	k = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	if k <= -1 {
		goto z
	}
	s = k & 255
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = s
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aa)
	goto b
h:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(f)
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ag)
	goto b
o:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(f)
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(af)
	goto b
m:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f & 255
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ae)
	goto b
n:
	if !(4294967280 <= uint32(f)) {
		c = 3
		goto i
	}
	if 4294967288 <= uint32(f) {
		goto h
	}
	c = 4
	goto i
p:
	t = 0
	goto q
c:
	if uint32(j) < uint32(c) {
		d = j
		goto r
	}
	goto j
t:
	j = d + 1
	goto c
s:
	e = 1103806595072
	O = m.G1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+76402+l))))
	switch P + -2 {
	case 0:
		goto A
	case 1:
		goto B
	case 2:
		goto C
	default:
		b = e
	}
a:
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = b | base.I64_extend_i32_u(d)
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto w
f:
	j = z + 1
	goto c
d:
	y = d + 2
	if uint32(c) <= uint32(y) {
		b = 0
		goto a
	}
	T = int32(*(*int8)(unsafe.Add(a, uint32(l1+y))))
	if T <= -65 {
		z = y
		goto f
	}
	b = 2203318222848
	goto a
D:
	w = int32(*(*int8)(unsafe.Add(a, uint32(l1+E))))
	switch l + -240 {
	case 0:
		goto E
	default:
	case 4:
		goto F
	}
	if 2 < uint32((n+15)&255) {
		b = e
		goto a
	}
	if w < -64 {
		goto g
	}
	b = e
	goto a
G:
	p = int32(*(*int8)(unsafe.Add(a, uint32(l1+D))))
	switch l + -224 {
	case 0:
		goto H
	default:
	case 13:
		goto I
	}
	if uint32((n+31)&255) < 12 {
		goto J
	}
	if n&-2 != -18 {
		b = e
		goto a
	}
	if p < -64 {
		goto d
	}
	b = e
	goto a
K:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(l1+v))))
	if -65 < Q {
		b = e
		goto a
	}
	z = v
	goto f
C:
	E = d + 1
	if uint32(E) < uint32(c) {
		goto D
	}
	b = 0
	goto a
B:
	D = d + 1
	if uint32(D) < uint32(c) {
		goto G
	}
	b = 0
	goto a
A:
	v = d + 1
	if uint32(v) < uint32(c) {
		goto K
	}
	b = 0
	goto a
I:
	if -97 < p {
		b = e
		goto a
	}
	goto d
H:
	if p&-32 == -96 {
		goto d
	}
	b = e
	goto a
J:
	if p < -64 {
		goto d
	}
	b = e
	goto a
g:
	F = d + 2
	if uint32(F) < uint32(c) {
		goto L
	}
	b = 0
	goto a
F:
	if -113 < w {
		b = e
		goto a
	}
	goto g
E:
	if uint32((w+112)&255) < 48 {
		goto g
	}
	b = e
	goto a
L:
	R = int32(*(*int8)(unsafe.Add(a, uint32(l1+F))))
	if !(R <= -65) {
		b = 2203318222848
		goto a
	}
	x = d + 3
	if uint32(c) <= uint32(x) {
		b = 0
		goto a
	}
	S = int32(*(*int8)(unsafe.Add(a, uint32(l1+x))))
	if S < -64 {
		z = x
		goto f
	}
	b = 3302829850624
	goto a
x:
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(f)
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(ad)
	goto b
y:
	ab = m.G1
	ac = m.G1
	Fn296(m, ac+76355, 43, ab+572036)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	H = X & 63
	A = k & 31
	if !(4294967263 < uint32(k)) {
		s = A<<6 | H
		goto e
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	I = H<<6 | Y&63
	if !(4294967280 <= uint32(k)) {
		s = I | A<<12
		goto e
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r)+3)))
	s = I<<6 | Z&63 | A<<18&1835008
	goto e
}
func Fn3864(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, y, b, i, n, z, o, p, A, B, C, d, j, f, k, q int32
	var g, h, D, E, F, r, G, l int32
	var e, s, t, u, v, w, x int64
	c = l1
	y = m.G0
	b = y - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(c) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
		d = 1
	} else {
		i = c&63 | -128
		n = int32(uint32(c) >> 6)
		if 2048 <= uint32(c) {
			o = int32(uint32(c) >> 12)
			p = n&63 | -128
			if 65535 < uint32(c) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(i)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(p)
				B = o&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(B)
				C = int32(uint32(c)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(C)
				d = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(i)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
				A = o | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(A)
				d = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
			z = n | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(z)
			d = 2
		}
	}
	j = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+4))
	e = *(*int64)(unsafe.Add(a, uint32(f)+8))
	s = 4294967295
	if uint64(e) < uint64(s) {
		t = e
	} else {
		t = s
	}
	q = k - base.I32_wrap_i64(t)
	if uint32(k) < uint32(q) {
		g = j
	} else {
		g = q
	}
	if uint32(d) < uint32(g) {
		h = d
	} else {
		h = g
	}
	if h == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(f)))
		u = base.I64_extend_i32_u(k)
		if uint64(e) < uint64(u) {
			v = e
		} else {
			v = u
		}
		base.MemoryCopy(m, D+base.I32_wrap_i64(v), b+12, h)
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = e + base.I64_extend_i32_u(h)
	if uint32(d) <= uint32(g) {
		l = j
	} else {
		E = m.G1
		w = *(*int64)(unsafe.Add(a, uint32(E)+uint32(_consts[41])))
		x = 255
		if w&x == x {
			l = j
		} else {
			F = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			if F != 3 {
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
				G = *(*int32)(unsafe.Add(a, uint32(r)+12))
				m.T0[G].(func(*base.Module, int32))(m, r)
				a = m.M
			}
			*(*int64)(unsafe.Add(a, uint32(l0))) = w
			l = 1
		}
	}
	m.G0 = b + 16
	return l
}
func Fn3872(m *base.Module) int32 {
	a := m.M
	var e, p, b, q, r, s, t, u, f, v, g, w, x, h, y, z int32
	var A, i, B, j, C, D, E, k, F, c, l, d, n, G, o int32
	e = 0
	p = m.G0
	b = p - 16
	m.G0 = b
	q = m.G1
	r = *(*int32)(unsafe.Add(a, uint32(q)+uint32(_consts[42])))
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	s = m.Env.Pthread_key_create(m, b, r)
	a = m.M
	if s == e {
		goto e
	}
	t = m.G1
	Fn3846(m, b+4, b+15, t+475694, 95)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if u != 3 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.T0[v].(func(*base.Module, int32))(m, f)
	a = m.M
a:
	Fn3854(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		c = g
		goto c
	}
	w = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(w)+uint32(_consts[42])))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	y = m.Env.Pthread_key_create(m, b, x)
	a = m.M
	if y == h {
		goto f
	}
	z = m.G1
	Fn3846(m, b+4, b+15, z+475694, 95)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if A != 3 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(i)+12))
	m.T0[B].(func(*base.Module, int32))(m, i)
	a = m.M
	Fn3854(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = b + 16
	return o
b:
	Fn3873(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = m.G1
	d = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43])))
	if d != 0 {
		goto g
	}
	n = c
h:
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[43]))) = n
	if d != 0 {
		goto i
	}
	o = c
	goto d
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	C = m.Env.Pthread_key_delete(m, int32(0))
	a = m.M
	if C != 0 {
		goto b
	}
	if j != 0 {
		c = j
		goto c
	}
	D = m.G1
	Fn3846(m, b+4, b+15, D+474694, 155)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if E != 3 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.T0[F].(func(*base.Module, int32))(m, k)
	a = m.M
	Fn3854(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	n = d
	goto h
i:
	G = m.Env.Pthread_key_delete(m, c)
	a = m.M
	if G == 0 {
		o = d
		goto d
	}
	goto b
	goto b
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, e, f, c, d, l, x, y, n, o, j, z, A, B, C, D int32
	var E, p, k, F, g, G, b, H, I, J, K, L, N, O, q, P int32
	var r, Q, h int32
	var i, s, t, u, v int64
	w = m.G0
	e = w - 16
	m.G0 = e
	if l2 != 0 {
		goto c
	}
	h = 0
a:
	m.G0 = e + 16
	return h
c:
	f = l1
	c = l2
d:
	d = m.Env.Write(m, int32(2), f, c)
	a = m.M
	if d != -1 {
		goto e
	}
	l = m.G1
	x = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[44])))
	y = m.G45
	n = *(*int32)(unsafe.Add(a, uint32(y)))
	if x == l+595508 {
		goto f
	}
	o = m.G1
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[44]))) = o + 595508
f:
	j = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(j)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = n
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(j)
	z = m.G1
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[44])))
	B = *(*int32)(unsafe.Add(a, uint32(A)+8))
	C = m.T0[B].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if C != 0 {
		p = f
		k = c
		goto b
	}
	q = e + 8
g:
	u = *(*int64)(unsafe.Add(a, uint32(q)))
	v = 255
	if u&v != v {
		goto h
	}
	h = 0
	goto a
i:
	F = m.G1
	g = F + 596008
	G = m.G0
	b = G - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto j
	}
	if uint32(c) < uint32(c) {
		goto k
	}
	H = m.G2
	i = base.I64_extend_i32_u(H+32) << 32
	if uint32(d) <= uint32(c) {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	I = m.G1
	Fn217(m, I+1206, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	h = 0
	goto a
b:
	if k != 0 {
		f = p
		c = k
		goto d
	}
	goto m
e:
	D = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	E = m.G1
	if d == 0 {
		q = E + 595808
		goto g
	}
	if uint32(c) < uint32(d) {
		goto i
	}
	p = f + d
	k = c - d
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	O = m.G1
	Fn217(m, O+1881, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	L = m.G2
	t = base.I64_extend_i32_u(L+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	N = m.G1
	Fn217(m, N+1881, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	J = m.G2
	s = base.I64_extend_i32_u(J+32) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	K = m.G1
	Fn217(m, K+1824, b+16, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P != 3 {
		goto n
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(r)+12))
	m.T0[Q].(func(*base.Module, int32))(m, r)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(l0))) = u
	h = 1
	goto a
}
func Fn3912(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, t, b, j, o, f, u, p, k, v, q, w, h, i, c, g int32
	var x, r, l, y, s, z, d, e int32
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = l0
	j = t
e:
	o = base.B2i32(b == l0+l1)
	if b == l0+l1 {
		goto a
	}
	f = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if f <= -1 {
		goto f
	}
	h = b + 1
	i = f & 255
b:
	if j == n {
		goto a
	}
	c = j
g:
	g = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if g <= -1 {
		goto h
	}
	d = c + 1
	e = g & 255
c:
	if 13 < uint32(e) {
		goto d
	}
	if int32(1)<<(uint(e)%32)&9728 == 0 {
		goto d
	}
	if d != n {
		c = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return o
a:
	return o
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	p = u & 63
	k = f & 31
	if !(4294967263 < uint32(f)) {
		h = b + 2
		i = k<<6 | p
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	q = p<<6 | v&63
	if !(4294967280 <= uint32(f)) {
		h = b + 3
		i = q | k<<12
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	h = b + 4
	i = q<<6 | w&63 | k<<18&1835008
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	if e == i {
		b = h
		j = d
		goto e
	}
	goto a
h:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	r = x & 63
	l = g & 31
	if !(4294967263 < uint32(g)) {
		d = c + 2
		e = l<<6 | r
		goto c
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	s = r<<6 | y&63
	if !(4294967280 <= uint32(g)) {
		d = c + 3
		e = s | l<<12
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	d = c + 4
	e = s<<6 | z&63 | l<<18&1835008
	goto c
}
func Fn3929(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var J, h, c, e, K, g, p, b, q, l, r, s, j, t, n, o int32
	var u, v, L, w, f, x, y, z, N, A, O, B, C, i, D, P int32
	var Q, R, E, F, G, S, k, T, d, U, H, V, W, X, Y, Z int32
	var aa, ab, I int32
	J = m.G0
	h = J - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(c) <= uint32(l2) {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l2 == 0 {
		goto g
	}
	K = int32(*(*int8)(unsafe.Add(a, uint32(e+l2))))
	if K <= -65 {
		goto h
	}
g:
	g = e + l2
	p = c - l2
	b = p
i:
	q = h + 8
	l = (g+3)&-4 - g
	if uint32(b) < uint32(l) {
		j = b
		t = b
		goto j
	}
	r = (b - l) & 7
	s = b - r
	if uint32(b) < uint32(r) {
		goto k
	}
	j = s
	t = l
j:
	n = b - j
	o = b + g + -1
l:
	if n == 0 {
		goto m
	}
	u = -1
	v = n + u
	L = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if L != 47 {
		n = v
		o = o + u
		goto l
	}
	E = v + j
n:
	F = E
	G = 1
o:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(q))) = G
	S = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if S != 1 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(h)+12))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(g+k))))
	if T == 47 {
		goto p
	}
	if uint32(p) < uint32(k) {
		goto c
	}
	b = k
	goto i
a:
	m.G0 = h + 16
	return
b:
	if uint32(c) < uint32(d) {
		goto a
	}
	if uint32(c) <= uint32(d) {
		goto d
	}
	ab = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if -65 < ab {
		goto d
	}
	I = m.G1
	Fn217(m, I+476100, 97, I+596696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aa = m.G1
	Fn2785(m, e, c, d, c, aa+596680)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Y = m.G1
	Z = m.G1
	Fn296(m, Z+76355, 43, Y+596664)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	X = m.G1
	Fn2785(m, e, c, l2, c, X+596648)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	d = l2 + k + 1
	if l1&255 != 0 {
		goto b
	}
	if uint32(d) < uint32(c) {
		goto q
	}
	if c == d {
		goto f
	}
	goto e
r:
	R = m.G1
	Fn241(m, 0, f, b, R+522148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Q = m.G1
	Fn241(m, s, b, b, Q+522164)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	w = 791621423
	f = j
s:
	if uint32(f) <= uint32(t) {
		goto t
	}
	x = -8
	y = 16843008
	z = g + f
	N = *(*int32)(unsafe.Add(a, uint32(z+x)))
	A = N ^ w
	O = *(*int32)(unsafe.Add(a, uint32(z+-4)))
	B = O ^ w
	C = -2139062144
	if (y-A|A)&(y-B|B)&C == C {
		f = f + x
		goto s
	}
t:
	if uint32(b) < uint32(f) {
		goto r
	}
	i = f
u:
	if i == 0 {
		F = i
		G = 0
		goto o
	}
	D = i + -1
	P = int32(*(*uint8)(unsafe.Add(a, uint32(g+-1+i))))
	if P == 47 {
		E = D
		goto n
	}
	i = D
	goto u
f:
	if c-d != 2 {
		goto b
	}
	H = e + d
	V = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if 25 < uint32((V&223+-65)&255) {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(H)+1)))
	if W != 58 {
		goto b
	}
	goto a
q:
	U = int32(*(*int8)(unsafe.Add(a, uint32(e+d))))
	if U < -64 {
		goto e
	}
	goto f
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d
	goto a
}
