//go:build !arm64 && !amd64

package p115

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p114"
	"math"
	"unsafe"
)

func Fn49(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, g, B, C, j, k, c, l, D, n, i, E, o, p, q, r int32
	var F, s, G, t, b, H, I, J, K, L, N, O, d, u, P, v int32
	var w, x, e, Q, R, y, S, f, T int32
	var U, z, h int64
	_ = T
	A = m.G0
	g = A - 16
	m.G0 = g
	if l1 != 0 {
		goto e
	}
	Fn4146(m, 16961948, 1591)
	a = m.M
	h = -1
c:
	m.G0 = g + 16
	if h != -1 {
		goto f
	}
	r = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if s == r {
		t = r
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = G
g:
	if t != 0 {
		return 0
	}
f:
	b = m.Host.Poll(m, h)
	a = m.M
	if b != -1 {
		goto h
	}
	return 20199788
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+84)))
	j = C & 16777216
	if j != 0 {
		c = l1
		goto d
	}
	k = Fn506(m, l1)
	a = m.M
	if k != 0 {
		c = k
		goto d
	}
	h = -1
	goto c
d:
	l = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(l) {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_s(D * (1 - l&3))
	o = 0
j:
	if j != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	U = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if o != 0 {
		goto k
	}
	z = U
l:
	h = z
	goto c
i:
	n = 8
	i = 1
	E = Fn1663(m, c, g+n, n, i, i, i)
	a = m.M
	o = int32(uint32(E) >> 31)
	goto j
k:
	z = -1
	goto l
h:
	if !(-1 < b) {
		H = 0
		I = *(*int32)(unsafe.Add(a, _consts[1]))
		J = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4106(m, J, I, H)
		a = m.M
		return 0
	}
	if -1 < b {
		goto m
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, L, 16908936)
	a = m.M
	e = K
b:
	if e == 0 {
		y = 0
		goto n
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+4))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+87)))
	if R&8 == 0 {
		goto o
	}
	m.Host.Read(m, e+16)
	a = m.M
	y = e
n:
	return y
o:
	S = m.G0
	f = S - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 25
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16989611
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16900974
	*(*int32)(unsafe.Add(a, uint32(f))) = 17029064
	T = Fn12633(m, 20516424, 17060110, f)
	a = m.M
	Fn12379(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if b == 0 {
		e = 20269984
		goto b
	}
	if !(uint32(b) < 2147483631) {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, O, 16930143)
		a = m.M
		e = N
		goto b
	}
	d = Fn2371(m, b+17)
	a = m.M
	if d == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20155376
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = u + 1
q:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b+16))) = uint8(P)
	w = d
r:
	x = w
s:
	e = x
	goto b
p:
	v = Fn4136(m)
	a = m.M
	if v != 0 {
		w = v
		goto r
	}
	x = 0
	goto s
}
func Fn64(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, j, d, k, l, e, b, n, f, o, p, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != h {
		d = c
		goto b
	}
	i = Fn63(m, l0)
	a = m.M
	if i < 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = j
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+d<<2)))
	e = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if e == 0 {
		goto a
	}
	b = e
d:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n != l1 {
		goto e
	}
	f = 8
	o = *(*int32)(unsafe.Add(a, uint32(b+f)))
	*(*int32)(unsafe.Add(a, uint32(l0+f))) = o
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = p
	return 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return -1
a:
	return 0
e:
	g = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if g != 0 {
		b = g
		goto d
	}
	goto a
	goto a
}
func Fn72(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, E, F, G, r, s, H, t, I, u, v, J, c, w, K, L int32
	var N, O, P, d, j, e, x, k, l, n, f, y, g, h, z, Q int32
	var R, S, o, T, b, U, V, A, B, W, X, C, Y, Z, aa, ab int32
	var D, i, p int32
	_ = P
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if q != E {
		r = q
		goto e
	}
	F = Fn63(m, l0)
	a = m.M
	if F < 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = G
e:
	s = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(H+r<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	if I != 1 {
		p = s
		goto a
	}
	u = 4
	v = *(*int32)(unsafe.Add(a, uint32(t+u)))
	J = m.G0
	c = J - 16
	m.G0 = c
	w = *(*int32)(unsafe.Add(a, uint32(v+u)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if K&8 != 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(w+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = Fn4102(m, O, 16945462, c)
	a = m.M
	d = N
h:
	m.G0 = c + 16
	if d != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	return 0
a:
	return p
i:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if e == 0 {
		g = j
		h = e
		goto b
	}
	if e != j&255 {
		g = j
		h = e
		goto b
	}
	x = 1
	k = d + x
	l = l1 + x
j:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if f == 0 {
		g = n
		h = f
		goto b
	}
	y = 1
	if f == n&255 {
		k = k + y
		l = l + y
		goto j
	}
	g = n
	h = f
b:
	if h-g&255 != 0 {
		p = s
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != Q {
		o = z
		goto k
	}
	R = Fn63(m, l0)
	a = m.M
	if R < 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = S
k:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(T+o<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != 1 {
		D = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	A = Fn758(m, V)
	a = m.M
	if A != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
c:
	p = i
	goto a
g:
	d = v + 16
	goto h
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto c
d:
	i = D
	goto c
m:
	B = Fn74(m, l0, A)
	a = m.M
	if B == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		i = 0
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(b+12)))
	X = *(*int32)(unsafe.Add(a, uint32(b+16)))
	C = 20
	Y = *(*int32)(unsafe.Add(a, uint32(b+C)))
	Z = *(*int32)(unsafe.Add(a, uint32(b+24)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	ab = Fn3509(m, B, 1, W, X, Y, Z, aa)
	a = m.M
	D = ab
	goto d
}
func Fn122(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, C, r, c, D, i, s, E, t, d, F, j, u, v, G int32
	var w, e, H, k, x, I, y, f, J, l, z, A, K, B, g, L int32
	var n, o, N, b, h int32
	_, _, _, _, _ = D, F, H, J, L
	p = 0
	q = l0 + 20
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 12
	c = Fn4697(m, C, r)
	a = m.M
	if c != 0 {
		base.MemoryFill(m, c, int32(0), r)
		*(*int32)(unsafe.Add(a, uint32(c+4))) = c + 8
		*(*int32)(unsafe.Add(a, uint32(c))) = p
		i = c
	} else {
		D = Fn4136(m)
		a = m.M
		i = 0
	}
	if i == 0 {
		h = p
	} else {
		s = 0
		E = *(*int32)(unsafe.Add(a, uint32(q)))
		t = 12
		d = Fn4697(m, E, t)
		a = m.M
		if d != 0 {
			base.MemoryFill(m, d, int32(0), t)
			*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 8
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			j = d
		} else {
			F = Fn4136(m)
			a = m.M
			j = 0
		}
		if j == 0 {
			h = s
		} else {
			u = 0
			v = l0 + 20
			G = *(*int32)(unsafe.Add(a, uint32(v)))
			w = 12
			e = Fn4697(m, G, w)
			a = m.M
			if e != 0 {
				base.MemoryFill(m, e, int32(0), w)
				*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
				*(*int32)(unsafe.Add(a, uint32(e))) = u
				k = e
			} else {
				H = Fn4136(m)
				a = m.M
				k = 0
			}
			if k == 0 {
				h = u
			} else {
				x = 0
				I = *(*int32)(unsafe.Add(a, uint32(v)))
				y = 12
				f = Fn4697(m, I, y)
				a = m.M
				if f != 0 {
					base.MemoryFill(m, f, int32(0), y)
					*(*int32)(unsafe.Add(a, uint32(f+4))) = f + 8
					*(*int32)(unsafe.Add(a, uint32(f))) = x
					l = f
				} else {
					J = Fn4136(m)
					a = m.M
					l = 0
				}
				if l == 0 {
					h = x
				} else {
					z = 0
					A = l0 + 20
					K = *(*int32)(unsafe.Add(a, uint32(A)))
					B = 12
					g = Fn4697(m, K, B)
					a = m.M
					if g != 0 {
						base.MemoryFill(m, g, int32(0), B)
						*(*int32)(unsafe.Add(a, uint32(g+4))) = g + 8
						*(*int32)(unsafe.Add(a, uint32(g))) = z
						n = g
					} else {
						L = Fn4136(m)
						a = m.M
						n = 0
					}
					if n == 0 {
						h = z
					} else {
						o = 0
						N = *(*int32)(unsafe.Add(a, uint32(A)))
						b = Fn4697(m, N, 28)
						a = m.M
						if b == o {
						} else {
							*(*int32)(unsafe.Add(a, uint32(b))) = i
							*(*int32)(unsafe.Add(a, uint32(b+24))) = k
							*(*int32)(unsafe.Add(a, uint32(b+20))) = o
							*(*int32)(unsafe.Add(a, uint32(b+16))) = n
							*(*int32)(unsafe.Add(a, uint32(b+12))) = l
							*(*int32)(unsafe.Add(a, uint32(b+8))) = o
							*(*int32)(unsafe.Add(a, uint32(b+4))) = j
						}
						h = b
					}
				}
			}
		}
	}
	return h
}
func Fn151(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, j, u, f, k, v, w, x, y, z, g, l, A, B, n int32
	var C, b, o, D, E, p, q, r, s, t, F, G, H, I, J, K int32
	var L, c, h, d int32
	_ = z
	e = 0
	i = 4
	j = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	u = m.G0
	f = u - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(j+i)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if v&8 != 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = Fn4102(m, y, 16945462, f)
	a = m.M
	g = x
e:
	m.G0 = f + 16
	if g == 0 {
		d = e
		goto a
	}
	l = Fn12684(m, g)
	a = m.M
	if -1 < l {
		goto f
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, B, 16901505)
	a = m.M
	b = A
g:
	if b == 0 {
		d = e
		goto a
	}
	o = l0 + 20
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	E = *(*int32)(unsafe.Add(a, uint32(D+8)))
	p = Fn1566(m, E, b)
	a = m.M
	if p < 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	if -1 < p {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = e
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		d = e
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return d
d:
	g = j + 16
	goto e
f:
	n = 0
	C = Fn3049(m, g, l, 1, n, n)
	a = m.M
	b = C
	goto g
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	H = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	I = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != 0 {
		goto i
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, L, 16794695)
	a = m.M
	h = K
c:
	d = h
	goto a
i:
	c = Fn4697(m, J, 36)
	a = m.M
	if c == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	*(*int32)(unsafe.Add(a, uint32(c+32))) = I
	*(*int32)(unsafe.Add(a, uint32(c+28))) = H
	*(*int32)(unsafe.Add(a, uint32(c+24))) = G
	*(*int32)(unsafe.Add(a, uint32(c+20))) = F
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	h = c
	goto c
}
func Fn174(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn63(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 719 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn63(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 49 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, A, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn210(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn63(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 22 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn63(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 53 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, A, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn216(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn63(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 704 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn63(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 11 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, A, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn246(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, c, e, n, o, G, p, q, r, s, H, I, t, u, v int32
	var J, w, x, K, L, N, d, O, y, P, Q, g, R, z, S, T int32
	var U, V, A, f, W, B, h, C, X, Y, Z, i, aa, ab, ac, ad int32
	var D, b, E, ae, j, F, af int32
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto h
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if I != 0 {
		goto e
	}
	t = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = Fn245(m, l0)
	a = m.M
	if v != 0 {
		j = v
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		goto e
	}
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto i
	}
	K = Fn4804(m)
	a = m.M
	L = Fn3720(m, K, 1)
	a = m.M
	if L == 0 {
		goto j
	}
i:
	Fn94(m, l0)
	a = m.M
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != O {
		g = 0
		goto k
	}
	y = 0
	P = Fn63(m, l0)
	a = m.M
	if P < y {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	g = Q
k:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(R+d<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(z+16)))
	T = *(*int32)(unsafe.Add(a, uint32(z+12)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if U == 0 {
		A = g
		goto m
	}
	if g != 0 {
		goto b
	}
	Fn256(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	A = V
m:
	f = 0
	if A != 0 {
		b = f
		goto a
	}
	W = Fn69(m, l0, 16)
	a = m.M
	if W == 0 {
		goto g
	}
	B = Fn164(m, l0)
	a = m.M
	if B == 0 {
		goto g
	}
	h = Fn75(m, l0)
	a = m.M
	if h == 0 {
		b = f
		goto a
	}
	C = 20
	X = *(*int32)(unsafe.Add(a, uint32(h+C)))
	Y = *(*int32)(unsafe.Add(a, uint32(h+24)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	i = Fn3508(m, B, 1, T, S, X, Y, Z)
	a = m.M
	if i == 0 {
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa == 0 {
		b = i
		goto a
	}
n:
	ab = Fn4116(m)
	a = m.M
	if ab == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	b = 0
a:
	E = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + -1
	if b != 0 {
		j = b
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
e:
	j = 0
f:
	F = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = af + -1
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, H, 16916446)
	a = m.M
	goto d
h:
	e = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(c+788)))
	o = 8192
	if uint32(n+o) < uint32(e) {
		s = 0
		goto o
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if G != 0 {
		q = 1
		r = n
		goto p
	}
	Fn3721(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c+788)))
	q = base.B2i32(uint32(e) <= uint32(p+o))
	r = p
p:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(e))
o:
	m.G0 = e
	if s == 0 {
		goto d
	}
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = y
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	ac = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if ac == 0 {
		b = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad != 0 {
		b = f
		goto a
	}
	D = Fn257(m, l0)
	a = m.M
	if D != 0 {
		b = D
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto b
}
func Fn253(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn63(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 9 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn63(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 25 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, A, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn272(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, c, e, n, o, E, p, q, r, s, F, G, t, H, u int32
	var v, I, J, K, d, L, w, N, O, g, P, x, Q, R, S, T int32
	var y, f, U, z, h, A, V, W, X, i, Y, Z, aa, ab, B, b int32
	var C, ac, ad, j, D, ae int32
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto g
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		j = 0
		goto e
	}
	t = l0 + 8
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto h
	}
	I = Fn4804(m)
	a = m.M
	J = Fn3720(m, I, 1)
	a = m.M
	if J == 0 {
		goto i
	}
h:
	Fn94(m, l0)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if K != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != L {
		g = 0
		goto j
	}
	w = 0
	N = Fn63(m, l0)
	a = m.M
	if N < w {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	g = O
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(P+d<<2)))
	Q = *(*int32)(unsafe.Add(a, uint32(x+16)))
	R = *(*int32)(unsafe.Add(a, uint32(x+12)))
	S = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if S == 0 {
		y = g
		goto l
	}
	if g != 0 {
		goto b
	}
	Fn256(m, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	y = T
l:
	f = 0
	if y != 0 {
		b = f
		goto a
	}
	U = Fn69(m, l0, 16)
	a = m.M
	if U == 0 {
		goto f
	}
	z = Fn164(m, l0)
	a = m.M
	if z == 0 {
		goto f
	}
	h = Fn75(m, l0)
	a = m.M
	if h == 0 {
		b = f
		goto a
	}
	A = 20
	V = *(*int32)(unsafe.Add(a, uint32(h+A)))
	W = *(*int32)(unsafe.Add(a, uint32(h+24)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	i = Fn3508(m, z, 1, R, Q, V, W, X)
	a = m.M
	if i == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y == 0 {
		b = i
		goto a
	}
m:
	Z = Fn4116(m)
	a = m.M
	if Z == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	b = 0
a:
	C = l0 + 88
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = ac + -1
	if b == 0 {
		goto n
	}
	ad = Fn67(m, 0, 6, l0, 22)
	a = m.M
	if ad != 0 {
		j = b
		goto e
	}
n:
	*(*int32)(unsafe.Add(a, uint32(t))) = H
	j = 0
e:
	D = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = ae + -1
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, F, 16916446)
	a = m.M
	goto d
g:
	e = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(c+788)))
	o = 8192
	if uint32(n+o) < uint32(e) {
		s = 0
		goto o
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if E != 0 {
		q = 1
		r = n
		goto p
	}
	Fn3721(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c+788)))
	q = base.B2i32(uint32(e) <= uint32(p+o))
	r = p
p:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(e))
o:
	m.G0 = e
	if s == 0 {
		goto d
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = w
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	aa = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if aa == 0 {
		b = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ab != 0 {
		b = f
		goto a
	}
	B = Fn257(m, l0)
	a = m.M
	if B != 0 {
		b = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
	goto b
}
func Fn274(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, B, o, p, q, r, C, D, s, d, t int32
	var E, F, G, e, H, u, I, v, f, J, w, x, K, L, N, g int32
	var O, y, P, z, h, i, A, Q int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if D != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	t = 12
	E = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	if d != E {
		e = d
		goto f
	}
	F = Fn63(m, l0)
	a = m.M
	if F < 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = G
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(H+e<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I != t {
		v = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	v = u
h:
	f = v
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		goto c
	}
	w = 8
	x = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != K {
		g = x
		goto j
	}
	L = Fn63(m, l0)
	a = m.M
	if L < 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = N
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(O+g<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if P != w {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	z = y
l:
	h = z
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	A = l0 + 88
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, C, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if B != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn291(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, c, e, o, p, H, q, r, s, t, I, J, u, v, w int32
	var x, K, L, d, N, f, O, P, Q, R, y, z, A, S, T, B int32
	var g, C, U, V, W, h, X, Y, Z, aa, ab, ac, i, D, ad, ae int32
	var af, j, ag, ah, b, E, ai, aj, F, k, G, ak int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto j
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		goto f
	}
	u = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto k
	}
	K = Fn4804(m)
	a = m.M
	L = Fn3720(m, K, 1)
	a = m.M
	if L == 0 {
		goto l
	}
k:
	Fn94(m, l0)
	a = m.M
l:
	d = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != O {
		goto g
	}
	P = Fn63(m, l0)
	a = m.M
	if -1 < P {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	b = 0
a:
	E = l0 + 88
	ai = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ai + -1
	if b != 0 {
		k = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = v
	aj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aj != 0 {
		goto f
	}
	F = Fn191(m, l0)
	a = m.M
	if F != 0 {
		k = F
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = v
f:
	k = 0
h:
	G = l0 + 88
	ak = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ak + -1
	return k
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, I, 16916446)
	a = m.M
	goto e
j:
	e = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = 8192
	if uint32(o+p) < uint32(e) {
		t = 0
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if H != 0 {
		r = 1
		s = o
		goto o
	}
	Fn3721(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = base.B2i32(uint32(e) <= uint32(q+p))
	s = q
o:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(e))
n:
	m.G0 = e
	if t == 0 {
		goto e
	}
	goto d
g:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(R+f<<2)))
	z = *(*int32)(unsafe.Add(a, uint32(y+16)))
	A = *(*int32)(unsafe.Add(a, uint32(y+12)))
	S = Fn69(m, l0, 588)
	a = m.M
	if S == 0 {
		goto c
	}
	T = Fn69(m, l0, 650)
	a = m.M
	if T == 0 {
		goto c
	}
	B = Fn164(m, l0)
	a = m.M
	if B == 0 {
		goto c
	}
	g = Fn75(m, l0)
	a = m.M
	if g == 0 {
		b = d
		goto a
	}
	C = 20
	U = *(*int32)(unsafe.Add(a, uint32(g+C)))
	V = *(*int32)(unsafe.Add(a, uint32(g+24)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	h = Fn3498(m, B, A, z, U, V, W)
	a = m.M
	if h == 0 {
		goto p
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X == 0 {
		b = h
		goto a
	}
p:
	Y = Fn4116(m)
	a = m.M
	if Y == 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		b = d
		goto a
	}
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	Z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Z != 0 {
		b = d
		goto a
	}
	aa = Fn69(m, l0, 588)
	a = m.M
	if aa == 0 {
		goto i
	}
	ab = Fn191(m, l0)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac != 0 {
		goto i
	}
	i = Fn75(m, l0)
	a = m.M
	if i == 0 {
		b = d
		goto a
	}
	D = 20
	ad = *(*int32)(unsafe.Add(a, uint32(i+D)))
	ae = *(*int32)(unsafe.Add(a, uint32(i+24)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	j = Fn3497(m, ab, A, z, ad, ae, af)
	a = m.M
	if j == 0 {
		goto q
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ag == 0 {
		b = j
		goto a
	}
q:
	ah = Fn4116(m)
	a = m.M
	if ah == 0 {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f
	goto b
}
func Fn301(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn63(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 11 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn63(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 26 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, A, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn309(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, A, o, p, q, r, B, C, s, d, D int32
	var E, F, e, G, t, H, u, f, I, v, w, J, K, L, g, N int32
	var x, O, y, h, i, z, P int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if C != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != D {
		e = d
		goto f
	}
	E = Fn63(m, l0)
	a = m.M
	if E < 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = F
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(G+e<<2)))
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	if H != 26 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if I != 0 {
		goto c
	}
	v = 12
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if w != J {
		g = w
		goto j
	}
	K = Fn63(m, l0)
	a = m.M
	if K < 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = L
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(N+g<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	if O != v {
		y = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	y = x
l:
	h = y
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	z = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	B = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, B, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if A != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn330(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, d, e, n, o, L, p, q, r, s, N, O, t, u, v int32
	var w, P, Q, R, x, y, f, S, T, U, V, W, g, X, Y, Z int32
	var aa, c, z, ab, ac, A, B, ad, ae, C, af, D, E, F, G, ag int32
	var ah, h, ai, aj, ak, H, I, al, am, i, an, ao, b, J, ap, j int32
	var K, aq int32
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto m
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if O != 0 {
		goto j
	}
	t = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	if w == 4000 {
		goto n
	}
	P = Fn4804(m)
	a = m.M
	Q = Fn3720(m, P, 1)
	a = m.M
	if Q == 0 {
		goto o
	}
n:
	Fn94(m, l0)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto b
	}
	x = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = Fn342(m, l0)
	a = m.M
	if f == 0 {
		goto f
	}
	S = Fn69(m, l0, 17)
	a = m.M
	if S == 0 {
		goto f
	}
	T = Fn69(m, l0, 12)
	a = m.M
	if T == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U == 0 {
		c = f
		goto c
	}
	V = Fn4116(m)
	a = m.M
	if V == 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	c = 0
c:
	z = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + -1
	if c != 0 {
		j = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac != 0 {
		goto j
	}
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 4000 {
		goto p
	}
	ad = Fn4804(m)
	a = m.M
	ae = Fn3720(m, ad, 1)
	a = m.M
	if ae == 0 {
		goto q
	}
p:
	Fn94(m, l0)
	a = m.M
q:
	C = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		b = C
		goto a
	}
	D = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = Fn333(m, l0)
	a = m.M
	if F == 0 {
		goto d
	}
	G = Fn343(m, l0)
	a = m.M
	if G == 0 {
		goto d
	}
	ag = Fn69(m, l0, 17)
	a = m.M
	if ag == 0 {
		goto d
	}
	ah = Fn69(m, l0, 12)
	a = m.M
	if ah == 0 {
		goto d
	}
	h = Fn118(m, l0, F, G)
	a = m.M
	if h == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai == 0 {
		b = h
		goto a
	}
r:
	aj = Fn4116(m)
	a = m.M
	if aj == 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
l:
	b = 0
a:
	J = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + -1
	if b != 0 {
		j = b
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
j:
	j = 0
k:
	K = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + -1
	return j
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, N, 16916446)
	a = m.M
	goto i
m:
	e = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(d+788)))
	o = 8192
	if uint32(n+o) < uint32(e) {
		s = 0
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if L != 0 {
		q = 1
		r = n
		goto t
	}
	Fn3721(m, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d+788)))
	q = base.B2i32(uint32(e) <= uint32(p+o))
	r = p
t:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(e))
s:
	m.G0 = e
	if s == 0 {
		goto i
	}
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		goto b
	}
	g = Fn342(m, l0)
	a = m.M
	if g == 0 {
		goto g
	}
	X = Fn69(m, l0, 17)
	a = m.M
	if X == 0 {
		goto g
	}
	Y = Fn67(m, 1, 6, l0, 11)
	a = m.M
	if Y == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Z == 0 {
		c = g
		goto c
	}
	aa = Fn4116(m)
	a = m.M
	if aa == 0 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak != 0 {
		b = C
		goto a
	}
	H = Fn333(m, l0)
	a = m.M
	if H == 0 {
		goto e
	}
	I = Fn343(m, l0)
	a = m.M
	if I == 0 {
		goto e
	}
	al = Fn69(m, l0, 17)
	a = m.M
	if al == 0 {
		goto e
	}
	am = Fn67(m, 1, 6, l0, 11)
	a = m.M
	if am == 0 {
		goto e
	}
	i = Fn118(m, l0, H, I)
	a = m.M
	if i == 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an == 0 {
		b = i
		goto a
	}
u:
	ao = Fn4116(m)
	a = m.M
	if ao == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto l
}
func Fn337(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, c, d, n, o, D, p, q, r, s, E, F, t, e, u int32
	var G, H, I, f, J, v, K, w, g, L, x, y, N, O, P, z int32
	var A, h, Q, R, S, T, i, U, V, W, b, B, X, j, C, Y int32
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto i
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if F != 0 {
		goto e
	}
	t = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	u = 12
	G = *(*int32)(unsafe.Add(a, uint32(l0+u)))
	if e != G {
		f = e
		goto j
	}
	H = Fn63(m, l0)
	a = m.M
	if H < 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = I
j:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(J+f<<2)))
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	if K != u {
		w = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
l:
	g = w
m:
	if g != 0 {
		j = g
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	L = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if L != 0 {
		goto e
	}
	x = l0 + 88
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = y + 1
	if y == 4000 {
		goto n
	}
	N = Fn4804(m)
	a = m.M
	O = Fn3720(m, N, 1)
	a = m.M
	if O == 0 {
		goto o
	}
n:
	Fn94(m, l0)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		goto a
	}
	z = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	h = Fn371(m, l0)
	a = m.M
	if h == 0 {
		goto g
	}
	Q = Fn69(m, l0, 12)
	a = m.M
	if Q == 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R == 0 {
		b = h
		goto b
	}
	S = Fn4116(m)
	a = m.M
	if S == 0 {
		b = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	b = 0
b:
	B = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = X + -1
	if b != 0 {
		j = b
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
e:
	j = 0
f:
	C = l0 + 88
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Y + -1
	return j
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	E = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, E, 16916446)
	a = m.M
	goto d
i:
	d = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(c+788)))
	o = 8192
	if uint32(n+o) < uint32(d) {
		s = 0
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if D != 0 {
		q = 1
		r = n
		goto q
	}
	Fn3721(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c+788)))
	q = base.B2i32(uint32(d) <= uint32(p+o))
	r = p
q:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(d))
p:
	m.G0 = d
	if s == 0 {
		goto d
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto m
g:
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		goto a
	}
	i = Fn371(m, l0)
	a = m.M
	if i == 0 {
		goto h
	}
	U = Fn67(m, 1, 6, l0, 11)
	a = m.M
	if U == 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if V == 0 {
		b = i
		goto b
	}
	W = Fn4116(m)
	a = m.M
	if W == 0 {
		b = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = A
	goto a
}
func Fn348(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn63(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 13 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn63(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 4 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, A, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn364(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn63(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 23 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn63(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 52 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, A, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn374(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, B, o, p, q, r, C, D, s, t, d int32
	var E, F, G, e, H, u, I, v, f, J, w, x, K, L, N, g int32
	var O, y, P, z, h, i, A, Q int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if D != 0 {
		goto c
	}
	s = 8
	t = l0 + s
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != E {
		e = d
		goto f
	}
	F = Fn63(m, l0)
	a = m.M
	if F < 0 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = G
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(H+e<<2)))
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	if I != s {
		v = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	v = u
h:
	f = v
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		goto c
	}
	w = 12
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if x != K {
		g = x
		goto j
	}
	L = Fn63(m, l0)
	a = m.M
	if L < 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = N
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(O+g<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if P != w {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	z = y
l:
	h = z
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	A = l0 + 88
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	C = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, C, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if B != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn375(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, c, d, l, n, E, o, p, q, r, F, G, s, t, u int32
	var v, H, I, J, w, x, e, K, L, N, O, f, P, Q, R, b int32
	var y, S, T, z, A, U, V, W, g, X, B, Y, C, h, i, D int32
	var Z int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto i
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		goto e
	}
	s = l0 + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto j
	}
	H = Fn4804(m)
	a = m.M
	I = Fn3720(m, H, 1)
	a = m.M
	if I == 0 {
		goto k
	}
j:
	Fn94(m, l0)
	a = m.M
k:
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		goto a
	}
	w = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = Fn371(m, l0)
	a = m.M
	if e == 0 {
		goto f
	}
	K = Fn69(m, l0, 12)
	a = m.M
	if K == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if L == 0 {
		b = e
		goto b
	}
	N = Fn4116(m)
	a = m.M
	if N == 0 {
		b = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	b = 0
b:
	y = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = S + -1
	if b != 0 {
		i = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = t
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		goto e
	}
	z = 12
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	if A != U {
		g = A
		goto l
	}
	V = Fn63(m, l0)
	a = m.M
	if V < 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = W
l:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(X+g<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y != z {
		C = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	C = B
n:
	h = C
o:
	if h != 0 {
		i = h
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = t
e:
	i = 0
g:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, F, 16916446)
	a = m.M
	goto d
i:
	d = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(c+788)))
	n = 8192
	if uint32(l+n) < uint32(d) {
		r = 0
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if E != 0 {
		p = 1
		q = l
		goto q
	}
	Fn3721(m, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = base.B2i32(uint32(d) <= uint32(o+n))
	q = o
q:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(d))
p:
	m.G0 = d
	if r == 0 {
		goto d
	}
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	O = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if O != 0 {
		goto a
	}
	f = Fn371(m, l0)
	a = m.M
	if f == 0 {
		goto h
	}
	P = Fn67(m, 1, 6, l0, 11)
	a = m.M
	if P == 0 {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q == 0 {
		b = f
		goto b
	}
	R = Fn4116(m)
	a = m.M
	if R == 0 {
		b = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto o
}
func Fn378(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, d, e, n, o, L, p, q, r, s, N, O, t, u, v int32
	var w, P, Q, R, x, y, f, S, T, U, V, W, g, X, Y, Z int32
	var aa, c, z, ab, ac, A, B, ad, ae, C, af, D, E, F, G, ag int32
	var ah, h, ai, aj, ak, H, I, al, am, i, an, ao, b, J, ap, j int32
	var K, aq int32
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto h
	}
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	if d != 0 {
		goto m
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if O != 0 {
		goto j
	}
	t = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	if w == 4000 {
		goto n
	}
	P = Fn4804(m)
	a = m.M
	Q = Fn3720(m, P, 1)
	a = m.M
	if Q == 0 {
		goto o
	}
n:
	Fn94(m, l0)
	a = m.M
o:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto b
	}
	x = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	f = Fn384(m, l0)
	a = m.M
	if f == 0 {
		goto f
	}
	S = Fn69(m, l0, 17)
	a = m.M
	if S == 0 {
		goto f
	}
	T = Fn69(m, l0, 12)
	a = m.M
	if T == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if U == 0 {
		c = f
		goto c
	}
	V = Fn4116(m)
	a = m.M
	if V == 0 {
		c = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
b:
	c = 0
c:
	z = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = ab + -1
	if c != 0 {
		j = c
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac != 0 {
		goto j
	}
	A = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + 1
	if B == 4000 {
		goto p
	}
	ad = Fn4804(m)
	a = m.M
	ae = Fn3720(m, ad, 1)
	a = m.M
	if ae == 0 {
		goto q
	}
p:
	Fn94(m, l0)
	a = m.M
q:
	C = 0
	af = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if af != 0 {
		b = C
		goto a
	}
	D = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = Fn381(m, l0)
	a = m.M
	if F == 0 {
		goto d
	}
	G = Fn389(m, l0)
	a = m.M
	if G == 0 {
		goto d
	}
	ag = Fn69(m, l0, 17)
	a = m.M
	if ag == 0 {
		goto d
	}
	ah = Fn69(m, l0, 12)
	a = m.M
	if ah == 0 {
		goto d
	}
	h = Fn118(m, l0, F, G)
	a = m.M
	if h == 0 {
		goto r
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ai == 0 {
		b = h
		goto a
	}
r:
	aj = Fn4116(m)
	a = m.M
	if aj == 0 {
		b = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
l:
	b = 0
a:
	J = l0 + 88
	ap = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ap + -1
	if b != 0 {
		j = b
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
j:
	j = 0
k:
	K = l0 + 88
	aq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = aq + -1
	return j
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, N, 16916446)
	a = m.M
	goto i
m:
	e = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(d+788)))
	o = 8192
	if uint32(n+o) < uint32(e) {
		s = 0
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if L != 0 {
		q = 1
		r = n
		goto t
	}
	Fn3721(m, d)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d+788)))
	q = base.B2i32(uint32(e) <= uint32(p+o))
	r = p
t:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(e))
s:
	m.G0 = e
	if s == 0 {
		goto i
	}
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(x))) = y
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		goto b
	}
	g = Fn384(m, l0)
	a = m.M
	if g == 0 {
		goto g
	}
	X = Fn69(m, l0, 17)
	a = m.M
	if X == 0 {
		goto g
	}
	Y = Fn67(m, 1, 6, l0, 8)
	a = m.M
	if Y == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Z == 0 {
		c = g
		goto c
	}
	aa = Fn4116(m)
	a = m.M
	if aa == 0 {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
g:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = y
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(D))) = E
	ak = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ak != 0 {
		b = C
		goto a
	}
	H = Fn381(m, l0)
	a = m.M
	if H == 0 {
		goto e
	}
	I = Fn389(m, l0)
	a = m.M
	if I == 0 {
		goto e
	}
	al = Fn69(m, l0, 17)
	a = m.M
	if al == 0 {
		goto e
	}
	am = Fn67(m, 1, 6, l0, 8)
	a = m.M
	if am == 0 {
		goto e
	}
	i = Fn118(m, l0, H, I)
	a = m.M
	if i == 0 {
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if an == 0 {
		b = i
		goto a
	}
u:
	ao = Fn4116(m)
	a = m.M
	if ao == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = E
	goto l
}
func Fn385(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, c, d, o, p, G, q, r, s, t, H, I, u, e, v int32
	var J, K, L, f, N, w, O, x, g, P, y, z, Q, R, A, S int32
	var B, h, C, T, U, V, i, W, X, Y, D, Z, aa, ab, j, ac int32
	var ad, b, E, ae, k, F, af int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto i
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if I != 0 {
		goto f
	}
	u = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 12
	J = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if e != J {
		f = e
		goto j
	}
	K = Fn63(m, l0)
	a = m.M
	if K < 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = L
j:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(N+f<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O != v {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	x = w
l:
	g = x
m:
	if g != 0 {
		k = g
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		goto f
	}
	y = l0 + 88
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + 1
	if z == 4000 {
		goto n
	}
	Q = Fn4804(m)
	a = m.M
	R = Fn3720(m, Q, 1)
	a = m.M
	if R == 0 {
		goto o
	}
n:
	Fn94(m, l0)
	a = m.M
o:
	A = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if S != 0 {
		b = A
		goto a
	}
	B = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(B)))
	C = Fn394(m, l0)
	a = m.M
	if C == 0 {
		goto h
	}
	T = Fn69(m, l0, 12)
	a = m.M
	if T == 0 {
		goto h
	}
	U = Fn69(m, l0, 57)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if V == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
b:
	b = 0
a:
	E = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = ae + -1
	if b != 0 {
		k = b
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
f:
	k = 0
g:
	F = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = af + -1
	return k
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, H, 16916446)
	a = m.M
	goto e
i:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if G != 0 {
		r = 1
		s = o
		goto r
	}
	Fn3721(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
r:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
q:
	m.G0 = d
	if t == 0 {
		goto e
	}
	goto d
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto m
h:
	*(*int32)(unsafe.Add(a, uint32(B))) = h
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y != 0 {
		b = A
		goto a
	}
	D = Fn394(m, l0)
	a = m.M
	if D == 0 {
		goto c
	}
	Z = Fn69(m, l0, 57)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa != 0 {
		goto c
	}
	ab = Fn67(m, 1, 6, l0, 8)
	a = m.M
	if ab == 0 {
		goto c
	}
	j = Fn117(m, l0, D, Z)
	a = m.M
	if j == 0 {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac == 0 {
		b = j
		goto a
	}
s:
	ad = Fn4116(m)
	a = m.M
	if ad == 0 {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
p:
	i = Fn117(m, l0, C, U)
	a = m.M
	if i == 0 {
		goto t
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W == 0 {
		b = i
		goto a
	}
t:
	X = Fn4116(m)
	a = m.M
	if X == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h
	goto b
}
func Fn396(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, c, d, n, o, H, p, q, r, s, I, J, t, u, v int32
	var w, K, L, x, N, y, e, z, O, P, Q, f, R, S, T, A int32
	var U, V, W, g, X, Y, b, B, Z, aa, C, D, ab, ac, ad, h int32
	var ae, E, af, F, i, j, G, ag int32
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto i
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		goto f
	}
	t = l0 + 8
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	v = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = w + 1
	if w == 4000 {
		goto j
	}
	K = Fn4804(m)
	a = m.M
	L = Fn3720(m, K, 1)
	a = m.M
	if L == 0 {
		goto k
	}
j:
	Fn94(m, l0)
	a = m.M
k:
	x = 0
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		b = x
		goto a
	}
	y = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Fn394(m, l0)
	a = m.M
	if z == 0 {
		goto g
	}
	O = Fn69(m, l0, 12)
	a = m.M
	if O == 0 {
		goto g
	}
	P = Fn69(m, l0, 57)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
b:
	b = 0
a:
	B = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = Z + -1
	if b != 0 {
		j = b
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	aa = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aa != 0 {
		goto f
	}
	C = 12
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	if D != ab {
		h = D
		goto m
	}
	ac = Fn63(m, l0)
	a = m.M
	if ac < 0 {
		goto n
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = ad
m:
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ae+h<<2)))
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	if af != C {
		F = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	F = E
o:
	i = F
p:
	if i != 0 {
		j = i
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = u
f:
	j = 0
h:
	G = l0 + 88
	ag = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ag + -1
	return j
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	I = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, I, 16916446)
	a = m.M
	goto e
i:
	d = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(c+788)))
	o = 8192
	if uint32(n+o) < uint32(d) {
		s = 0
		goto q
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if H != 0 {
		q = 1
		r = n
		goto r
	}
	Fn3721(m, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c+788)))
	q = base.B2i32(uint32(d) <= uint32(p+o))
	r = p
r:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(d))
q:
	m.G0 = d
	if s == 0 {
		goto e
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(y))) = e
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		b = x
		goto a
	}
	A = Fn394(m, l0)
	a = m.M
	if A == 0 {
		goto c
	}
	U = Fn69(m, l0, 57)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if V != 0 {
		goto c
	}
	W = Fn67(m, 1, 6, l0, 8)
	a = m.M
	if W == 0 {
		goto c
	}
	g = Fn117(m, l0, A, U)
	a = m.M
	if g == 0 {
		goto s
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X == 0 {
		b = g
		goto a
	}
s:
	Y = Fn4116(m)
	a = m.M
	if Y == 0 {
		b = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
l:
	f = Fn117(m, l0, z, P)
	a = m.M
	if f == 0 {
		goto t
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R == 0 {
		b = f
		goto a
	}
t:
	S = Fn4116(m)
	a = m.M
	if S == 0 {
		b = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto b
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto p
}
func Fn417(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, b, c, l, n, z, o, p, q, r, A, B, s, d, C int32
	var D, E, e, F, t, G, u, f, H, v, I, J, K, g, L, w int32
	var N, x, h, i, y, O int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		goto c
	}
	s = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != C {
		e = d
		goto f
	}
	D = Fn63(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(F+e<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G != 14 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	u = t
h:
	f = u
i:
	if f != 0 {
		i = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v != I {
		g = v
		goto j
	}
	J = Fn63(m, l0)
	a = m.M
	if J < 0 {
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
j:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(w)))
	if N != 15 {
		x = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	x = w
l:
	h = x
m:
	if h != 0 {
		i = h
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
c:
	i = 0
d:
	y = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = O + -1
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, A, 16916446)
	a = m.M
	goto b
e:
	c = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = 8192
	if uint32(l+n) < uint32(c) {
		r = 0
		goto n
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		p = 1
		q = l
		goto o
	}
	Fn3721(m, b)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = base.B2i32(uint32(c) <= uint32(o+n))
	q = o
o:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(c))
n:
	m.G0 = c
	if r == 0 {
		goto b
	}
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	f = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto m
}
func Fn480(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, o, D, h, E, e, F, f, G, p, g, H, i, c, q int32
	var r, s, t, j, u, v, w, k, x, y, I, d, l, z, A, J int32
	var B, K, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = 10
	o = Fn12677(m, b, n)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if D == n {
		goto c
	}
	h = 0
d:
	if h == 0 {
		goto e
	}
	z = h + 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if J != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
g:
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	B = l0 + 464
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = K + C
	return C
h:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 11
	return 0
e:
	if b&3 == 0 {
		c = b
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if E != 0 {
		goto i
	}
	l = b - b
j:
	if l == 0 {
		goto h
	}
	z = b + l
	goto f
c:
	h = o
	goto d
b:
	l = d - b
	goto j
a:
	q = c + -5
	r = c + -4
k:
	s = 4
	t = q + s
	j = r + s
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = j
		goto k
	}
	w = t
	k = j
l:
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		w = y
		k = k + x
		goto l
	}
	d = y
	goto b
i:
	e = b + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F == 0 {
		d = e
		goto b
	}
	f = b + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if G == 0 {
		d = f
		goto b
	}
	p = 3
	g = b + p
	if g&p == 0 {
		c = g
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H == 0 {
		d = g
		goto b
	}
	i = b + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
	goto a
}
func Fn482(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, n, o, D, h, E, e, F, f, G, p, g, H, i, c, q int32
	var r, s, t, j, u, v, w, k, x, y, I, d, l, z, A, J int32
	var B, K, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = 10
	o = Fn12677(m, b, n)
	a = m.M
	D = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if D == n {
		goto c
	}
	h = 0
d:
	if h == 0 {
		goto e
	}
	z = h + 1
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if J != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
g:
	*(*int32)(unsafe.Add(a, uint32(l0+2708))) = A
	*(*int32)(unsafe.Add(a, uint32(l0+476))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = z
	B = l0 + 464
	K = *(*int32)(unsafe.Add(a, uint32(B)))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = K + C
	return C
h:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 11
	return 0
e:
	if b&3 == 0 {
		c = b
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if E != 0 {
		goto i
	}
	l = b - b
j:
	if l == 0 {
		goto h
	}
	z = b + l
	goto f
c:
	h = o
	goto d
b:
	l = d - b
	goto j
a:
	q = c + -5
	r = c + -4
k:
	s = 4
	t = q + s
	j = r + s
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = j
		goto k
	}
	w = t
	k = j
l:
	x = 1
	y = w + x
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		w = y
		k = k + x
		goto l
	}
	d = y
	goto b
i:
	e = b + 1
	if e&3 == 0 {
		c = e
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if F == 0 {
		d = e
		goto b
	}
	f = b + 2
	if f&3 == 0 {
		c = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if G == 0 {
		d = f
		goto b
	}
	p = 3
	g = b + p
	if g&p == 0 {
		c = g
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if H == 0 {
		d = g
		goto b
	}
	i = b + 4
	if i&3 != 0 {
		d = i
		goto b
	}
	c = i
	goto a
}
func Fn635(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bY, d, aW, e, x, b, aX, ag, y, g, k, n, o, z, bZ, ah int32
	var aY, ai, aZ, p, b0, F, aj, a0, A, G, H, ak, al, q, b1, b2 int32
	var a1, a2, I, b3, b4, a3, am, b5, J, a4, a5, a6, an, ao, ap, a7 int32
	var K, b6, a8, r, a9, L, aq, ar, ba, N, b7, b8, bb, bc, bd, be int32
	var as, at, bf, b9, ca, bg, bh, au, av, cb, bi, aw, ax, bj, O, cc int32
	var bk, P, bl, bm, ay, az, bn, cd, ce, bo, bp, bq, h, Q, R, br int32
	var bs, aA, aB, S, f, B, c, bt, aC, C, i, l, s, t, D, cf int32
	var aD, bu, aE, bv, u, cg, T, aF, bw, E, U, V, aG, aH, v, ch int32
	var ci, bx, by, W, cj, ck, bz, aI, cl, X, bA, bB, bC, aJ, aK, aL int32
	var bD, Y, cm, bE, w, bF, Z, aM, aN, bG, aa, cn, co, bH, bI, bJ int32
	var bK, aO, aP, bL, cp, cq, bM, bN, aQ, aR, cr, bO, aS, aT, bP, ab int32
	var cs, bQ, ac, bR, bS, aU, aV, bT, ct, cu, bU, bV, bW, j, ad, ae int32
	var bX, af int32
	bY = m.G0
	d = bY - 96
	m.G0 = d
	aW = d + 8
	Fn637(m, l2, l3, aW)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(d+12)))
	x = *(*int32)(unsafe.Add(a, uint32(d+24)))
	b = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = x + b
	if e < aX {
		goto u
	}
	ag = aX
v:
	y = d + 32
	g = l0 + l1
	k = -1
	n = l0 + e + k
	o = *(*int32)(unsafe.Add(a, uint32(d+20)))
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bZ == 0 {
		goto w
	}
	if uint32(g) <= uint32(n) {
		h = k
		goto a
	}
	ah = e - o
	if ah < b {
		goto x
	}
	aY = ah
y:
	ai = 1
	aZ = aY - b + ai
	p = n
f:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(y+b0&63))))
	aj = p + F
	if F != 0 {
		goto z
	}
	a0 = 5
A:
	switch a0 {
	case 0:
		p = aj
		goto f
	default:
		h = k
	case 5:
		goto B
	}
a:
	R = h
g:
	if R != -1 {
		goto C
	}
	af = 0
e:
	m.G0 = d + 96
	return af
C:
	if l4 == 1 {
		af = l4
		goto e
	}
	br = 0
	bs = R
	aA = 1
D:
	aB = br + l3 + bs
	S = l0 + aB
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bt = B + c
	if f < bt {
		goto E
	}
	aC = bt
F:
	C = d + 32
	i = S + (l1 - aB)
	l = -1
	s = S + f + l
	t = *(*int32)(unsafe.Add(a, uint32(d+20)))
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if cf == 0 {
		goto G
	}
	if uint32(i) <= uint32(s) {
		j = l
		goto b
	}
	aD = f - t
	if aD < c {
		goto H
	}
	bu = aD
I:
	aE = 1
	bv = bu - c + aE
	u = s
h:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C+cg&63))))
	aF = u + T
	if T != 0 {
		goto J
	}
	bw = 5
K:
	switch bw {
	case 0:
		u = aF
		goto h
	default:
		j = l
	case 5:
		goto L
	}
b:
	ae = j
i:
	if ae == -1 {
		goto M
	}
	bX = aA + 1
	if l4 == bX {
		af = l4
		goto e
	}
	br = aB
	bs = ae
	aA = bX
	goto D
u:
	ag = e
	goto v
j:
	R = G + (0 - e) + 1 - l0
	goto g
c:
	R = Q - l0
	goto g
w:
	if uint32(g) <= uint32(n) {
		h = k
		goto a
	}
	if o < x {
		goto N
	}
	ao = o
O:
	ap = 0 - e
	if e <= b {
		goto P
	}
	a7 = -1
	K = n
k:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+b6&63))))
	r = K + a8
	if a8 != 0 {
		goto Q
	}
	a9 = 17
R:
	switch a9 {
	case 0:
		K = r
		goto k
	default:
		h = a7
		goto a
	case 17:
		goto S
	}
x:
	aY = b
	goto y
B:
	A = 0
	G = aj
	H = p + (ai - e) + F
	ak = p + (ai - b) + F
T:
	if A < b {
		goto U
	}
	al = A
V:
	if e <= al {
		goto l
	}
	q = al
W:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(z+q))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(H+q))))
	if b1 != b2 {
		goto X
	}
	a1 = q + 1
	if e == a1 {
		goto l
	}
	q = a1
	goto W
z:
	a0 = base.B2i32(uint32(g) <= uint32(aj))
	goto A
m:
	if uint32(an) < uint32(g) {
		p = an
		goto f
	}
	h = k
	goto a
Y:
	an = a6
	goto m
l:
	if b <= A {
		goto j
	}
	I = A
Z:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+I))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(H+I))))
	if b3 != b4 {
		goto aa
	}
	a3 = I + 1
	if b == a3 {
		goto j
	}
	I = a3
	goto Z
U:
	al = b
	goto V
X:
	if q < ag {
		goto ab
	}
	a2 = ak + q
ac:
	an = a2
	goto m
ab:
	a2 = G + x
	goto ac
aa:
	am = G + o
	if uint32(g) <= uint32(am) {
		h = k
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(y+b5&63))))
	if J < aZ {
		goto ad
	}
	a4 = J
ae:
	if J != 0 {
		goto af
	}
	a5 = 0
ag:
	a6 = am + a5
	if J == 0 {
		A = ah
		G = a6
		H = H + o
		ak = ak + o
		goto T
	}
	goto Y
ad:
	a4 = aZ
	goto ae
af:
	a5 = a4
	goto ag
N:
	ao = x
	goto O
P:
	if 0 < b {
		goto ah
	}
	av = n
ai:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y+cb&63))))
	aw = av + bi
	if bi != 0 {
		goto aj
	}
	ax = 17
ak:
	if ax == 0 {
		av = aw
		goto ai
	}
	if ax != 17 {
		h = k
		goto a
	}
	Q = aw + ap + 1
	goto c
S:
	L = r + ap + 1
	aq = L
	ar = z
	ba = e
	N = 0
al:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+b))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+b))))
	if b7 == b8 {
		goto am
	}
	if b-N < ag {
		goto an
	}
	bb = r - N + 1
ao:
	au = bb
ap:
	if uint32(au) < uint32(g) {
		K = au
		goto k
	}
	h = a7
	goto a
Q:
	a9 = base.B2i32(uint32(g) <= uint32(r))
	goto R
aq:
	if b < 1 {
		Q = L
		goto c
	}
	as = L
	at = z
	bf = b
ar:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if b9 != ca {
		goto as
	}
	bg = 1
	bh = bf + -1
	if bh == 0 {
		Q = L
		goto c
	}
	as = as + bg
	at = at + bg
	bf = bh
	goto ar
am:
	bc = 1
	bd = -1
	be = ba + bd
	if b != be {
		aq = aq + bc
		ar = ar + bc
		ba = be
		N = N + bd
		goto al
	}
	goto aq
an:
	bb = r + x
	goto ao
as:
	au = r + ao
	goto ap
ah:
	bj = -1
	O = n
n:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y+cc&63))))
	P = O + bk
	if bk != 0 {
		goto at
	}
	bl = 17
au:
	switch bl {
	case 0:
		O = P
		goto n
	default:
		h = bj
		goto a
	case 17:
		goto av
	}
aj:
	ax = base.B2i32(uint32(g) <= uint32(aw))
	goto ak
aw:
	h = bj
	goto a
av:
	bm = P + ap + 1
	ay = bm
	az = z
	bn = b
ax:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cd != ce {
		goto ay
	}
	bo = 1
	bp = bn + -1
	if bp == 0 {
		Q = bm
		goto c
	}
	ay = ay + bo
	az = az + bo
	bn = bp
	goto ax
at:
	bl = base.B2i32(uint32(g) <= uint32(P))
	goto au
ay:
	bq = P + ao
	if uint32(bq) < uint32(g) {
		O = bq
		goto n
	}
	goto aw
M:
	af = aA
	goto e
E:
	aC = f
	goto F
o:
	ae = U + (0 - f) + 1 - S
	goto i
d:
	ae = ad - S
	goto i
G:
	if uint32(i) <= uint32(s) {
		j = l
		goto b
	}
	if t < B {
		goto az
	}
	aK = t
aA:
	aL = 0 - f
	if f <= c {
		goto aB
	}
	bD = -1
	Y = s
p:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(C+cm&63))))
	w = Y + bE
	if bE != 0 {
		goto aC
	}
	bF = 17
aD:
	switch bF {
	case 0:
		Y = w
		goto p
	default:
		j = bD
		goto b
	case 17:
		goto aE
	}
H:
	bu = c
	goto I
L:
	E = 0
	U = aF
	V = u + (aE - f) + T
	aG = u + (aE - c) + T
aF:
	if E < c {
		goto aG
	}
	aH = E
aH:
	if f <= aH {
		goto q
	}
	v = aH
aI:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(D+v))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(V+v))))
	if ch != ci {
		goto aJ
	}
	bx = v + 1
	if f == bx {
		goto q
	}
	v = bx
	goto aI
J:
	bw = base.B2i32(uint32(i) <= uint32(aF))
	goto K
r:
	if uint32(aJ) < uint32(i) {
		u = aJ
		goto h
	}
	j = l
	goto b
aK:
	aJ = bC
	goto r
q:
	if c <= E {
		goto o
	}
	W = E
aL:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(D+W))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(V+W))))
	if cj != ck {
		goto aM
	}
	bz = W + 1
	if c == bz {
		goto o
	}
	W = bz
	goto aL
aG:
	aH = c
	goto aH
aJ:
	if v < aC {
		goto aN
	}
	by = aG + v
aO:
	aJ = by
	goto r
aN:
	by = U + B
	goto aO
aM:
	aI = U + t
	if uint32(i) <= uint32(aI) {
		j = l
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C+cl&63))))
	if X < bv {
		goto aP
	}
	bA = X
aQ:
	if X != 0 {
		goto aR
	}
	bB = 0
aS:
	bC = aI + bB
	if X == 0 {
		E = aD
		U = bC
		V = V + t
		aG = aG + t
		goto aF
	}
	goto aK
aP:
	bA = bv
	goto aQ
aR:
	bB = bA
	goto aS
az:
	aK = B
	goto aA
aB:
	if 0 < c {
		goto aT
	}
	aR = s
aU:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(C+cr&63))))
	aS = aR + bO
	if bO != 0 {
		goto aV
	}
	aT = 17
aW:
	if aT == 0 {
		aR = aS
		goto aU
	}
	if aT != 17 {
		j = l
		goto b
	}
	ad = aS + aL + 1
	goto d
aE:
	Z = w + aL + 1
	aM = Z
	aN = D
	bG = f
	aa = 0
aX:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aN+c))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aM+c))))
	if cn == co {
		goto aY
	}
	if c-aa < aC {
		goto aZ
	}
	bH = w - aa + 1
a0:
	aQ = bH
a1:
	if uint32(aQ) < uint32(i) {
		Y = aQ
		goto p
	}
	j = bD
	goto b
aC:
	bF = base.B2i32(uint32(i) <= uint32(w))
	goto aD
a2:
	if c < 1 {
		ad = Z
		goto d
	}
	aO = Z
	aP = D
	bL = c
a3:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cp != cq {
		goto a4
	}
	bM = 1
	bN = bL + -1
	if bN == 0 {
		ad = Z
		goto d
	}
	aO = aO + bM
	aP = aP + bM
	bL = bN
	goto a3
aY:
	bI = 1
	bJ = -1
	bK = bG + bJ
	if c != bK {
		aM = aM + bI
		aN = aN + bI
		bG = bK
		aa = aa + bJ
		goto aX
	}
	goto a2
aZ:
	bH = w + B
	goto a0
a4:
	aQ = w + aK
	goto a1
aT:
	bP = -1
	ab = s
s:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(C+cs&63))))
	ac = ab + bQ
	if bQ != 0 {
		goto a5
	}
	bR = 17
a6:
	switch bR {
	case 0:
		ab = ac
		goto s
	default:
		j = bP
		goto b
	case 17:
		goto a7
	}
aV:
	aT = base.B2i32(uint32(i) <= uint32(aS))
	goto aW
t:
	j = bP
	goto b
a7:
	bS = ac + aL + 1
	aU = bS
	aV = D
	bT = c
a8:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if ct != cu {
		goto a9
	}
	bU = 1
	bV = bT + -1
	if bV == 0 {
		ad = bS
		goto d
	}
	aU = aU + bU
	aV = aV + bU
	bT = bV
	goto a8
a5:
	bR = base.B2i32(uint32(i) <= uint32(ac))
	goto a6
a9:
	bW = ac + aK
	if uint32(bW) < uint32(i) {
		ab = bW
		goto s
	}
	goto t
	goto t
}
func Fn646(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, g, h, i, p, q, d, r, c, j, s, t, e, k int32
	var l, f int32
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(o+12)))
	h = Fn12691(m, g, 46)
	a = m.M
	if h != 0 {
		i = h + 1
	} else {
		i = g
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = Fn761(m, p, q, 1, 16784489)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
		r = m.G0
		c = r - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		j = c + 12
		Fn2993(m, j)
		a = m.M
		s = Fn3064(m, j, 17037963, b)
		a = m.M
		if -1 < s {
			t = Fn3010(m, c+12)
			a = m.M
			e = t
		} else {
			Fn2997(m, c+12)
			a = m.M
			e = 0
		}
		m.G0 = c + 48
		k = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < k {
			f = e
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = l
			if l != 0 {
				f = e
			} else {
				Fn2143(m, d)
				a = m.M
				f = e
			}
		}
	} else {
		f = 0
	}
	m.G0 = b + 16
	return f
}
func Fn653(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, w, g, h, i, j, x, y, k, z, A, b, l, n int32
	var B, o, p, d, q, C, r, D, s, E, F, t, G, H, u, v int32
	e = 0
	f = -4
	c = l0 + f
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	k = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == e {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(B+84)))
	p = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		q = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = C & q
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		D = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		s = d + 4
		E = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = E&3 | r
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		t = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	u = H + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2374(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn675(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, g, k, E, F, l, n, b, d, G, o, p, q, r, s, H int32
	var h, i, t, I, e, u, v, f, w, x, c, y, J, z, K, A int32
	var L, B, C, N, O, j int32
	D = m.G0
	g = D - 16
	m.G0 = g
	k = g + 12
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	if l1 != 0 {
		goto h
	}
	Fn4146(m, 16961948, 604)
	a = m.M
	c = -1
d:
	if c != -1 {
		goto i
	}
	y = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	z = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if z == y {
		A = y
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = K
j:
	if A == 0 {
		goto e
	}
k:
	j = 0
f:
	m.G0 = g + 16
	return j
l:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = Fn643(m, l0, C+1)
	a = m.M
	if N < B {
		j = B
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*uint8)(unsafe.Add(a, uint32(O+C))) = uint8(c)
	j = 20199788
	goto f
e:
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, L, 17039459)
	a = m.M
	goto k
i:
	if uint32(c) < 256 {
		goto l
	}
	goto e
h:
	E = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+84)))
	l = F & 16777216
	if l != 0 {
		b = l1
		goto g
	}
	n = Fn506(m, l1)
	a = m.M
	if n != 0 {
		b = n
		goto g
	}
	c = -1
	goto d
g:
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(d) {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = G * (1 - d&3)
b:
	if l != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	c = f
	goto d
m:
	o = 3
	p = int32(uint32(d) >> (uint(o) % 32))
	q = d & o
	r = 1 - q
	s = p<<2 + b
	H = *(*int32)(unsafe.Add(a, uint32(s+8)))
	h = H
	i = s + 4
	t = p + -1
n:
	if 4 <= uint32(h) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	e = I | h<<30
	u = t + -1
	if 0 < u {
		h = e
		i = i + -4
		t = u
		goto n
	}
	if e < 0 {
		goto o
	}
	f = e * r
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	f = -1
	goto b
o:
	if uint32(q) < 2 {
		goto a
	}
	v = -2147483648
	if e == v {
		f = v
		goto b
	}
	goto a
	goto a
}
func Fn732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bY, d, aW, e, x, b, aX, ag, y, g, k, n, o, z, bZ, ah int32
	var aY, ai, aZ, p, b0, F, aj, a0, A, G, H, ak, al, q, b1, b2 int32
	var a1, a2, I, b3, b4, a3, am, b5, J, a4, a5, a6, an, ao, ap, a7 int32
	var K, b6, a8, r, a9, L, aq, ar, ba, N, b7, b8, bb, bc, bd, be int32
	var as, at, bf, b9, ca, bg, bh, au, av, cb, bi, aw, ax, bj, O, cc int32
	var bk, P, bl, bm, ay, az, bn, cd, ce, bo, bp, bq, h, Q, R, br int32
	var bs, aA, aB, S, f, B, c, bt, aC, C, i, l, s, t, D, cf int32
	var aD, bu, aE, bv, u, cg, T, aF, bw, E, U, V, aG, aH, v, ch int32
	var ci, bx, by, W, cj, ck, bz, aI, cl, X, bA, bB, bC, aJ, aK, aL int32
	var bD, Y, cm, bE, w, bF, Z, aM, aN, bG, aa, cn, co, bH, bI, bJ int32
	var bK, aO, aP, bL, cp, cq, bM, bN, aQ, aR, cr, bO, aS, aT, bP, ab int32
	var cs, bQ, ac, bR, bS, aU, aV, bT, ct, cu, bU, bV, bW, j, ad, ae int32
	var bX, af int32
	bY = m.G0
	d = bY - 96
	m.G0 = d
	aW = d + 8
	Fn734(m, l2, l3, aW)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(d+12)))
	x = *(*int32)(unsafe.Add(a, uint32(d+24)))
	b = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = x + b
	if e < aX {
		goto u
	}
	ag = aX
v:
	y = d + 32
	g = l0 + l1
	k = -1
	n = l0 + e + k
	o = *(*int32)(unsafe.Add(a, uint32(d+20)))
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bZ == 0 {
		goto w
	}
	if uint32(g) <= uint32(n) {
		h = k
		goto a
	}
	ah = e - o
	if ah < b {
		goto x
	}
	aY = ah
y:
	ai = 1
	aZ = aY - b + ai
	p = n
f:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(y+b0&63))))
	aj = p + F
	if F != 0 {
		goto z
	}
	a0 = 5
A:
	switch a0 {
	case 0:
		p = aj
		goto f
	default:
		h = k
	case 5:
		goto B
	}
a:
	R = h
g:
	if R != -1 {
		goto C
	}
	af = 0
e:
	m.G0 = d + 96
	return af
C:
	if l4 == 1 {
		af = l4
		goto e
	}
	br = 0
	bs = R
	aA = 1
D:
	aB = br + l3 + bs
	S = l0 + aB
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bt = B + c
	if f < bt {
		goto E
	}
	aC = bt
F:
	C = d + 32
	i = S + (l1 - aB)
	l = -1
	s = S + f + l
	t = *(*int32)(unsafe.Add(a, uint32(d+20)))
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if cf == 0 {
		goto G
	}
	if uint32(i) <= uint32(s) {
		j = l
		goto b
	}
	aD = f - t
	if aD < c {
		goto H
	}
	bu = aD
I:
	aE = 1
	bv = bu - c + aE
	u = s
h:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C+cg&63))))
	aF = u + T
	if T != 0 {
		goto J
	}
	bw = 5
K:
	switch bw {
	case 0:
		u = aF
		goto h
	default:
		j = l
	case 5:
		goto L
	}
b:
	ae = j
i:
	if ae == -1 {
		goto M
	}
	bX = aA + 1
	if l4 == bX {
		af = l4
		goto e
	}
	br = aB
	bs = ae
	aA = bX
	goto D
u:
	ag = e
	goto v
j:
	R = G + (0 - e) + 1 - l0
	goto g
c:
	R = Q - l0
	goto g
w:
	if uint32(g) <= uint32(n) {
		h = k
		goto a
	}
	if o < x {
		goto N
	}
	ao = o
O:
	ap = 0 - e
	if e <= b {
		goto P
	}
	a7 = -1
	K = n
k:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+b6&63))))
	r = K + a8
	if a8 != 0 {
		goto Q
	}
	a9 = 17
R:
	switch a9 {
	case 0:
		K = r
		goto k
	default:
		h = a7
		goto a
	case 17:
		goto S
	}
x:
	aY = b
	goto y
B:
	A = 0
	G = aj
	H = p + (ai - e) + F
	ak = p + (ai - b) + F
T:
	if A < b {
		goto U
	}
	al = A
V:
	if e <= al {
		goto l
	}
	q = al
W:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(z+q))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(H+q))))
	if b1 != b2 {
		goto X
	}
	a1 = q + 1
	if e == a1 {
		goto l
	}
	q = a1
	goto W
z:
	a0 = base.B2i32(uint32(g) <= uint32(aj))
	goto A
m:
	if uint32(an) < uint32(g) {
		p = an
		goto f
	}
	h = k
	goto a
Y:
	an = a6
	goto m
l:
	if b <= A {
		goto j
	}
	I = A
Z:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+I))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(H+I))))
	if b3 != b4 {
		goto aa
	}
	a3 = I + 1
	if b == a3 {
		goto j
	}
	I = a3
	goto Z
U:
	al = b
	goto V
X:
	if q < ag {
		goto ab
	}
	a2 = ak + q
ac:
	an = a2
	goto m
ab:
	a2 = G + x
	goto ac
aa:
	am = G + o
	if uint32(g) <= uint32(am) {
		h = k
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(y+b5&63))))
	if J < aZ {
		goto ad
	}
	a4 = J
ae:
	if J != 0 {
		goto af
	}
	a5 = 0
ag:
	a6 = am + a5
	if J == 0 {
		A = ah
		G = a6
		H = H + o
		ak = ak + o
		goto T
	}
	goto Y
ad:
	a4 = aZ
	goto ae
af:
	a5 = a4
	goto ag
N:
	ao = x
	goto O
P:
	if 0 < b {
		goto ah
	}
	av = n
ai:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y+cb&63))))
	aw = av + bi
	if bi != 0 {
		goto aj
	}
	ax = 17
ak:
	if ax == 0 {
		av = aw
		goto ai
	}
	if ax != 17 {
		h = k
		goto a
	}
	Q = aw + ap + 1
	goto c
S:
	L = r + ap + 1
	aq = L
	ar = z
	ba = e
	N = 0
al:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+b))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+b))))
	if b7 == b8 {
		goto am
	}
	if b-N < ag {
		goto an
	}
	bb = r - N + 1
ao:
	au = bb
ap:
	if uint32(au) < uint32(g) {
		K = au
		goto k
	}
	h = a7
	goto a
Q:
	a9 = base.B2i32(uint32(g) <= uint32(r))
	goto R
aq:
	if b < 1 {
		Q = L
		goto c
	}
	as = L
	at = z
	bf = b
ar:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if b9 != ca {
		goto as
	}
	bg = 1
	bh = bf + -1
	if bh == 0 {
		Q = L
		goto c
	}
	as = as + bg
	at = at + bg
	bf = bh
	goto ar
am:
	bc = 1
	bd = -1
	be = ba + bd
	if b != be {
		aq = aq + bc
		ar = ar + bc
		ba = be
		N = N + bd
		goto al
	}
	goto aq
an:
	bb = r + x
	goto ao
as:
	au = r + ao
	goto ap
ah:
	bj = -1
	O = n
n:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y+cc&63))))
	P = O + bk
	if bk != 0 {
		goto at
	}
	bl = 17
au:
	switch bl {
	case 0:
		O = P
		goto n
	default:
		h = bj
		goto a
	case 17:
		goto av
	}
aj:
	ax = base.B2i32(uint32(g) <= uint32(aw))
	goto ak
aw:
	h = bj
	goto a
av:
	bm = P + ap + 1
	ay = bm
	az = z
	bn = b
ax:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cd != ce {
		goto ay
	}
	bo = 1
	bp = bn + -1
	if bp == 0 {
		Q = bm
		goto c
	}
	ay = ay + bo
	az = az + bo
	bn = bp
	goto ax
at:
	bl = base.B2i32(uint32(g) <= uint32(P))
	goto au
ay:
	bq = P + ao
	if uint32(bq) < uint32(g) {
		O = bq
		goto n
	}
	goto aw
M:
	af = aA
	goto e
E:
	aC = f
	goto F
o:
	ae = U + (0 - f) + 1 - S
	goto i
d:
	ae = ad - S
	goto i
G:
	if uint32(i) <= uint32(s) {
		j = l
		goto b
	}
	if t < B {
		goto az
	}
	aK = t
aA:
	aL = 0 - f
	if f <= c {
		goto aB
	}
	bD = -1
	Y = s
p:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(C+cm&63))))
	w = Y + bE
	if bE != 0 {
		goto aC
	}
	bF = 17
aD:
	switch bF {
	case 0:
		Y = w
		goto p
	default:
		j = bD
		goto b
	case 17:
		goto aE
	}
H:
	bu = c
	goto I
L:
	E = 0
	U = aF
	V = u + (aE - f) + T
	aG = u + (aE - c) + T
aF:
	if E < c {
		goto aG
	}
	aH = E
aH:
	if f <= aH {
		goto q
	}
	v = aH
aI:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(D+v))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(V+v))))
	if ch != ci {
		goto aJ
	}
	bx = v + 1
	if f == bx {
		goto q
	}
	v = bx
	goto aI
J:
	bw = base.B2i32(uint32(i) <= uint32(aF))
	goto K
r:
	if uint32(aJ) < uint32(i) {
		u = aJ
		goto h
	}
	j = l
	goto b
aK:
	aJ = bC
	goto r
q:
	if c <= E {
		goto o
	}
	W = E
aL:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(D+W))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(V+W))))
	if cj != ck {
		goto aM
	}
	bz = W + 1
	if c == bz {
		goto o
	}
	W = bz
	goto aL
aG:
	aH = c
	goto aH
aJ:
	if v < aC {
		goto aN
	}
	by = aG + v
aO:
	aJ = by
	goto r
aN:
	by = U + B
	goto aO
aM:
	aI = U + t
	if uint32(i) <= uint32(aI) {
		j = l
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C+cl&63))))
	if X < bv {
		goto aP
	}
	bA = X
aQ:
	if X != 0 {
		goto aR
	}
	bB = 0
aS:
	bC = aI + bB
	if X == 0 {
		E = aD
		U = bC
		V = V + t
		aG = aG + t
		goto aF
	}
	goto aK
aP:
	bA = bv
	goto aQ
aR:
	bB = bA
	goto aS
az:
	aK = B
	goto aA
aB:
	if 0 < c {
		goto aT
	}
	aR = s
aU:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(C+cr&63))))
	aS = aR + bO
	if bO != 0 {
		goto aV
	}
	aT = 17
aW:
	if aT == 0 {
		aR = aS
		goto aU
	}
	if aT != 17 {
		j = l
		goto b
	}
	ad = aS + aL + 1
	goto d
aE:
	Z = w + aL + 1
	aM = Z
	aN = D
	bG = f
	aa = 0
aX:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aN+c))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aM+c))))
	if cn == co {
		goto aY
	}
	if c-aa < aC {
		goto aZ
	}
	bH = w - aa + 1
a0:
	aQ = bH
a1:
	if uint32(aQ) < uint32(i) {
		Y = aQ
		goto p
	}
	j = bD
	goto b
aC:
	bF = base.B2i32(uint32(i) <= uint32(w))
	goto aD
a2:
	if c < 1 {
		ad = Z
		goto d
	}
	aO = Z
	aP = D
	bL = c
a3:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cp != cq {
		goto a4
	}
	bM = 1
	bN = bL + -1
	if bN == 0 {
		ad = Z
		goto d
	}
	aO = aO + bM
	aP = aP + bM
	bL = bN
	goto a3
aY:
	bI = 1
	bJ = -1
	bK = bG + bJ
	if c != bK {
		aM = aM + bI
		aN = aN + bI
		bG = bK
		aa = aa + bJ
		goto aX
	}
	goto a2
aZ:
	bH = w + B
	goto a0
a4:
	aQ = w + aK
	goto a1
aT:
	bP = -1
	ab = s
s:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(C+cs&63))))
	ac = ab + bQ
	if bQ != 0 {
		goto a5
	}
	bR = 17
a6:
	switch bR {
	case 0:
		ab = ac
		goto s
	default:
		j = bP
		goto b
	case 17:
		goto a7
	}
aV:
	aT = base.B2i32(uint32(i) <= uint32(aS))
	goto aW
t:
	j = bP
	goto b
a7:
	bS = ac + aL + 1
	aU = bS
	aV = D
	bT = c
a8:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if ct != cu {
		goto a9
	}
	bU = 1
	bV = bT + -1
	if bV == 0 {
		ad = bS
		goto d
	}
	aU = aU + bU
	aV = aV + bU
	bT = bV
	goto a8
a5:
	bR = base.B2i32(uint32(i) <= uint32(ac))
	goto a6
a9:
	bW = ac + aK
	if uint32(bW) < uint32(i) {
		ab = bW
		goto s
	}
	goto t
	goto t
}
func Fn780(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, w, g, h, i, j, x, y, k, z, A, b, l, n int32
	var B, o, p, d, q, C, r, D, s, E, F, t, G, H, u, v int32
	e = 0
	f = -4
	c = l0 + f
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	k = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == e {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(B+84)))
	p = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		q = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = C & q
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		D = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		s = d + 4
		E = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = E&3 | r
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		t = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	u = H + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2374(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bY, d, aW, e, x, b, aX, ag, y, g, k, n, o, z, bZ, ah int32
	var aY, ai, aZ, p, b0, F, aj, a0, A, G, H, ak, al, q, b1, b2 int32
	var a1, a2, I, b3, b4, a3, am, b5, J, a4, a5, a6, an, ao, ap, a7 int32
	var K, b6, a8, r, a9, L, aq, ar, ba, N, b7, b8, bb, bc, bd, be int32
	var as, at, bf, b9, ca, bg, bh, au, av, cb, bi, aw, ax, bj, O, cc int32
	var bk, P, bl, bm, ay, az, bn, cd, ce, bo, bp, bq, h, Q, R, br int32
	var bs, aA, aB, S, f, B, c, bt, aC, C, i, l, s, t, D, cf int32
	var aD, bu, aE, bv, u, cg, T, aF, bw, E, U, V, aG, aH, v, ch int32
	var ci, bx, by, W, cj, ck, bz, aI, cl, X, bA, bB, bC, aJ, aK, aL int32
	var bD, Y, cm, bE, w, bF, Z, aM, aN, bG, aa, cn, co, bH, bI, bJ int32
	var bK, aO, aP, bL, cp, cq, bM, bN, aQ, aR, cr, bO, aS, aT, bP, ab int32
	var cs, bQ, ac, bR, bS, aU, aV, bT, ct, cu, bU, bV, bW, j, ad, ae int32
	var bX, af int32
	bY = m.G0
	d = bY - 96
	m.G0 = d
	aW = d + 8
	Fn790(m, l2, l3, aW)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(d+12)))
	x = *(*int32)(unsafe.Add(a, uint32(d+24)))
	b = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = x + b
	if e < aX {
		goto u
	}
	ag = aX
v:
	y = d + 32
	g = l0 + l1
	k = -1
	n = l0 + e + k
	o = *(*int32)(unsafe.Add(a, uint32(d+20)))
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bZ == 0 {
		goto w
	}
	if uint32(g) <= uint32(n) {
		h = k
		goto a
	}
	ah = e - o
	if ah < b {
		goto x
	}
	aY = ah
y:
	ai = 1
	aZ = aY - b + ai
	p = n
f:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(y+b0&63))))
	aj = p + F
	if F != 0 {
		goto z
	}
	a0 = 5
A:
	switch a0 {
	case 0:
		p = aj
		goto f
	default:
		h = k
	case 5:
		goto B
	}
a:
	R = h
g:
	if R != -1 {
		goto C
	}
	af = 0
e:
	m.G0 = d + 96
	return af
C:
	if l4 == 1 {
		af = l4
		goto e
	}
	br = 0
	bs = R
	aA = 1
D:
	aB = br + l3 + bs
	S = l0 + aB
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bt = B + c
	if f < bt {
		goto E
	}
	aC = bt
F:
	C = d + 32
	i = S + (l1 - aB)
	l = -1
	s = S + f + l
	t = *(*int32)(unsafe.Add(a, uint32(d+20)))
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if cf == 0 {
		goto G
	}
	if uint32(i) <= uint32(s) {
		j = l
		goto b
	}
	aD = f - t
	if aD < c {
		goto H
	}
	bu = aD
I:
	aE = 1
	bv = bu - c + aE
	u = s
h:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C+cg&63))))
	aF = u + T
	if T != 0 {
		goto J
	}
	bw = 5
K:
	switch bw {
	case 0:
		u = aF
		goto h
	default:
		j = l
	case 5:
		goto L
	}
b:
	ae = j
i:
	if ae == -1 {
		goto M
	}
	bX = aA + 1
	if l4 == bX {
		af = l4
		goto e
	}
	br = aB
	bs = ae
	aA = bX
	goto D
u:
	ag = e
	goto v
j:
	R = G + (0 - e) + 1 - l0
	goto g
c:
	R = Q - l0
	goto g
w:
	if uint32(g) <= uint32(n) {
		h = k
		goto a
	}
	if o < x {
		goto N
	}
	ao = o
O:
	ap = 0 - e
	if e <= b {
		goto P
	}
	a7 = -1
	K = n
k:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+b6&63))))
	r = K + a8
	if a8 != 0 {
		goto Q
	}
	a9 = 17
R:
	switch a9 {
	case 0:
		K = r
		goto k
	default:
		h = a7
		goto a
	case 17:
		goto S
	}
x:
	aY = b
	goto y
B:
	A = 0
	G = aj
	H = p + (ai - e) + F
	ak = p + (ai - b) + F
T:
	if A < b {
		goto U
	}
	al = A
V:
	if e <= al {
		goto l
	}
	q = al
W:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(z+q))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(H+q))))
	if b1 != b2 {
		goto X
	}
	a1 = q + 1
	if e == a1 {
		goto l
	}
	q = a1
	goto W
z:
	a0 = base.B2i32(uint32(g) <= uint32(aj))
	goto A
m:
	if uint32(an) < uint32(g) {
		p = an
		goto f
	}
	h = k
	goto a
Y:
	an = a6
	goto m
l:
	if b <= A {
		goto j
	}
	I = A
Z:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+I))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(H+I))))
	if b3 != b4 {
		goto aa
	}
	a3 = I + 1
	if b == a3 {
		goto j
	}
	I = a3
	goto Z
U:
	al = b
	goto V
X:
	if q < ag {
		goto ab
	}
	a2 = ak + q
ac:
	an = a2
	goto m
ab:
	a2 = G + x
	goto ac
aa:
	am = G + o
	if uint32(g) <= uint32(am) {
		h = k
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(y+b5&63))))
	if J < aZ {
		goto ad
	}
	a4 = J
ae:
	if J != 0 {
		goto af
	}
	a5 = 0
ag:
	a6 = am + a5
	if J == 0 {
		A = ah
		G = a6
		H = H + o
		ak = ak + o
		goto T
	}
	goto Y
ad:
	a4 = aZ
	goto ae
af:
	a5 = a4
	goto ag
N:
	ao = x
	goto O
P:
	if 0 < b {
		goto ah
	}
	av = n
ai:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y+cb&63))))
	aw = av + bi
	if bi != 0 {
		goto aj
	}
	ax = 17
ak:
	if ax == 0 {
		av = aw
		goto ai
	}
	if ax != 17 {
		h = k
		goto a
	}
	Q = aw + ap + 1
	goto c
S:
	L = r + ap + 1
	aq = L
	ar = z
	ba = e
	N = 0
al:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+b))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+b))))
	if b7 == b8 {
		goto am
	}
	if b-N < ag {
		goto an
	}
	bb = r - N + 1
ao:
	au = bb
ap:
	if uint32(au) < uint32(g) {
		K = au
		goto k
	}
	h = a7
	goto a
Q:
	a9 = base.B2i32(uint32(g) <= uint32(r))
	goto R
aq:
	if b < 1 {
		Q = L
		goto c
	}
	as = L
	at = z
	bf = b
ar:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if b9 != ca {
		goto as
	}
	bg = 1
	bh = bf + -1
	if bh == 0 {
		Q = L
		goto c
	}
	as = as + bg
	at = at + bg
	bf = bh
	goto ar
am:
	bc = 1
	bd = -1
	be = ba + bd
	if b != be {
		aq = aq + bc
		ar = ar + bc
		ba = be
		N = N + bd
		goto al
	}
	goto aq
an:
	bb = r + x
	goto ao
as:
	au = r + ao
	goto ap
ah:
	bj = -1
	O = n
n:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y+cc&63))))
	P = O + bk
	if bk != 0 {
		goto at
	}
	bl = 17
au:
	switch bl {
	case 0:
		O = P
		goto n
	default:
		h = bj
		goto a
	case 17:
		goto av
	}
aj:
	ax = base.B2i32(uint32(g) <= uint32(aw))
	goto ak
aw:
	h = bj
	goto a
av:
	bm = P + ap + 1
	ay = bm
	az = z
	bn = b
ax:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cd != ce {
		goto ay
	}
	bo = 1
	bp = bn + -1
	if bp == 0 {
		Q = bm
		goto c
	}
	ay = ay + bo
	az = az + bo
	bn = bp
	goto ax
at:
	bl = base.B2i32(uint32(g) <= uint32(P))
	goto au
ay:
	bq = P + ao
	if uint32(bq) < uint32(g) {
		O = bq
		goto n
	}
	goto aw
M:
	af = aA
	goto e
E:
	aC = f
	goto F
o:
	ae = U + (0 - f) + 1 - S
	goto i
d:
	ae = ad - S
	goto i
G:
	if uint32(i) <= uint32(s) {
		j = l
		goto b
	}
	if t < B {
		goto az
	}
	aK = t
aA:
	aL = 0 - f
	if f <= c {
		goto aB
	}
	bD = -1
	Y = s
p:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(C+cm&63))))
	w = Y + bE
	if bE != 0 {
		goto aC
	}
	bF = 17
aD:
	switch bF {
	case 0:
		Y = w
		goto p
	default:
		j = bD
		goto b
	case 17:
		goto aE
	}
H:
	bu = c
	goto I
L:
	E = 0
	U = aF
	V = u + (aE - f) + T
	aG = u + (aE - c) + T
aF:
	if E < c {
		goto aG
	}
	aH = E
aH:
	if f <= aH {
		goto q
	}
	v = aH
aI:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(D+v))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(V+v))))
	if ch != ci {
		goto aJ
	}
	bx = v + 1
	if f == bx {
		goto q
	}
	v = bx
	goto aI
J:
	bw = base.B2i32(uint32(i) <= uint32(aF))
	goto K
r:
	if uint32(aJ) < uint32(i) {
		u = aJ
		goto h
	}
	j = l
	goto b
aK:
	aJ = bC
	goto r
q:
	if c <= E {
		goto o
	}
	W = E
aL:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(D+W))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(V+W))))
	if cj != ck {
		goto aM
	}
	bz = W + 1
	if c == bz {
		goto o
	}
	W = bz
	goto aL
aG:
	aH = c
	goto aH
aJ:
	if v < aC {
		goto aN
	}
	by = aG + v
aO:
	aJ = by
	goto r
aN:
	by = U + B
	goto aO
aM:
	aI = U + t
	if uint32(i) <= uint32(aI) {
		j = l
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C+cl&63))))
	if X < bv {
		goto aP
	}
	bA = X
aQ:
	if X != 0 {
		goto aR
	}
	bB = 0
aS:
	bC = aI + bB
	if X == 0 {
		E = aD
		U = bC
		V = V + t
		aG = aG + t
		goto aF
	}
	goto aK
aP:
	bA = bv
	goto aQ
aR:
	bB = bA
	goto aS
az:
	aK = B
	goto aA
aB:
	if 0 < c {
		goto aT
	}
	aR = s
aU:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(C+cr&63))))
	aS = aR + bO
	if bO != 0 {
		goto aV
	}
	aT = 17
aW:
	if aT == 0 {
		aR = aS
		goto aU
	}
	if aT != 17 {
		j = l
		goto b
	}
	ad = aS + aL + 1
	goto d
aE:
	Z = w + aL + 1
	aM = Z
	aN = D
	bG = f
	aa = 0
aX:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aN+c))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aM+c))))
	if cn == co {
		goto aY
	}
	if c-aa < aC {
		goto aZ
	}
	bH = w - aa + 1
a0:
	aQ = bH
a1:
	if uint32(aQ) < uint32(i) {
		Y = aQ
		goto p
	}
	j = bD
	goto b
aC:
	bF = base.B2i32(uint32(i) <= uint32(w))
	goto aD
a2:
	if c < 1 {
		ad = Z
		goto d
	}
	aO = Z
	aP = D
	bL = c
a3:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cp != cq {
		goto a4
	}
	bM = 1
	bN = bL + -1
	if bN == 0 {
		ad = Z
		goto d
	}
	aO = aO + bM
	aP = aP + bM
	bL = bN
	goto a3
aY:
	bI = 1
	bJ = -1
	bK = bG + bJ
	if c != bK {
		aM = aM + bI
		aN = aN + bI
		bG = bK
		aa = aa + bJ
		goto aX
	}
	goto a2
aZ:
	bH = w + B
	goto a0
a4:
	aQ = w + aK
	goto a1
aT:
	bP = -1
	ab = s
s:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(C+cs&63))))
	ac = ab + bQ
	if bQ != 0 {
		goto a5
	}
	bR = 17
a6:
	switch bR {
	case 0:
		ab = ac
		goto s
	default:
		j = bP
		goto b
	case 17:
		goto a7
	}
aV:
	aT = base.B2i32(uint32(i) <= uint32(aS))
	goto aW
t:
	j = bP
	goto b
a7:
	bS = ac + aL + 1
	aU = bS
	aV = D
	bT = c
a8:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if ct != cu {
		goto a9
	}
	bU = 1
	bV = bT + -1
	if bV == 0 {
		ad = bS
		goto d
	}
	aU = aU + bU
	aV = aV + bU
	bT = bV
	goto a8
a5:
	bR = base.B2i32(uint32(i) <= uint32(ac))
	goto a6
a9:
	bW = ac + aK
	if uint32(bW) < uint32(i) {
		ab = bW
		goto s
	}
	goto t
	goto t
}
func Fn865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var j, c, f, d, g, k, l, b, h, i, e int32
	_ = l
	j = m.G0
	c = j - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	d = f + 1
	if d < 6 {
		b = c
		goto a
	}
	g = Fn2361(m, d<<2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn1131(m, k)
	a = m.M
	e = 0
b:
	m.G0 = c + 32
	return e
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = l2
	h = f << 2
	if h == 0 {
		goto c
	}
	base.MemoryCopy(m, b+4, l3+16, h)
c:
	i = Fn850(m, l0, l1, b, d, l4)
	a = m.M
	if b == c {
		e = i
		goto b
	}
	Fn2364(m, b)
	a = m.M
	e = i
	goto b
}
func Fn886(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, t, u, i, j, b, k, v, l, n, o, p int32
	var q, d, r, w, s, x int32
	e = 0
	f = 20156808
	c = *(*int32)(unsafe.Add(a, _consts[9]))
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[11]))
		t = *(*int32)(unsafe.Add(a, uint32(h+16)))
		u = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = t + u
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4220(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[12]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[12])) = k + 1
		}
		Fn2196(m, b)
		a = m.M
		v = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
		if v&4 == 0 {
		} else {
			Fn1892(m, b, f)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		if l0 == 0 {
		} else {
			l = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < l {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
			}
		}
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
		p = o + 4
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		d = b + -8
		*(*int32)(unsafe.Add(a, uint32(q))) = d
		r = b + -4
		w = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = q | w&3
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
		s = n + 3824
		x = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
		*(*int32)(unsafe.Add(a, uint32(d))) = o
		*(*int32)(unsafe.Add(a, uint32(p))) = d
	}
	return b
}
func Fn888(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, w, g, h, i, j, x, y, k, z, A, b, l, n int32
	var B, o, p, d, q, C, r, D, s, E, F, t, G, H, u, v int32
	e = 0
	f = -4
	c = l0 + f
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	k = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == e {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(B+84)))
	p = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		q = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = C & q
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		D = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		s = d + 4
		E = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = E&3 | r
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		t = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	u = H + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2374(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn906(m *base.Module, l0 int32) {
	a := m.M
	var v, e, b, w, f, g, h, i, x, y, j, z, A, c, k, l int32
	var B, n, o, d, p, C, q, D, r, E, F, s, G, H, t, u int32
	v = 0
	e = -4
	b = l0 + e
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	f = w & e
	g = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	i = h + 4
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x&3 | f
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	j = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A & 1
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
	} else {
		l = k + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = l
		if l != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(B+84)))
	o = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
	} else {
		p = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+p)))
		q = C & p
		*(*int32)(unsafe.Add(a, uint32(q))) = d
		D = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = D
		r = d + 4
		E = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = E&3 | q
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		s = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	t = H + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2374(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	return
}
func Fn956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, p, e, f, g, h, c, i, q, j, r, k, l, s, n int32
	var o, t int32
	d = 0
	b = Fn2623(m, 20157888, d)
	a = m.M
	if b == d {
	} else {
		p = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
		if p&64 == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, _consts[8]))
			f = *(*int32)(unsafe.Add(a, uint32(e+3836)))
			g = f + 4
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			c = b + -8
			*(*int32)(unsafe.Add(a, uint32(h))) = c
			i = b + -4
			q = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = h | q&3
			j = e + 3824
			r = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = r + 1
			*(*int32)(unsafe.Add(a, uint32(c))) = f
			*(*int32)(unsafe.Add(a, uint32(g))) = c
		}
	}
	if b == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
		}
		l = 8
		*(*int32)(unsafe.Add(a, uint32(b+l))) = l0
		*(*int64)(unsafe.Add(a, uint32(b+12))) = 4294967295
		*(*int32)(unsafe.Add(a, uint32(b+36))) = 0
		*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
		s = *(*int32)(unsafe.Add(a, uint32(l0+44)))
		*(*int32)(unsafe.Add(a, uint32(b+24))) = s
		n = *(*int32)(unsafe.Add(a, uint32(l0+92)))
		o = n + 16
		*(*int32)(unsafe.Add(a, uint32(b+28))) = o
		t = *(*int32)(unsafe.Add(a, uint32(n+l)))
		*(*int32)(unsafe.Add(a, uint32(b+32))) = o + t
	}
	return b
}
func Fn970(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, e, h, i, d, j, k, f, b int32
	var l, n int64
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if e == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = i + -1
	b = e
a:
	Fn2196(m, b)
	a = m.M
	l = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = l
	n = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b+8))) = n
	return b
b:
	d = Fn2371(m, 24)
	a = m.M
	if d == 0 {
		j = *(*int32)(unsafe.Add(a, _consts[0]))
		k = Fn1131(m, j)
		a = m.M
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20159388
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < f {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f + 1
	b = d
	goto a
}
func Fn971(m *base.Module, l0 float64, l1 float64) int32 {
	a := m.M
	var g, c, e, h, i, d, j, k, f, b int32
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if e == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = i + -1
	b = e
a:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = l1
	*(*float64)(unsafe.Add(a, uint32(b+8))) = l0
	return b
b:
	d = Fn2371(m, 24)
	a = m.M
	if d == 0 {
		j = *(*int32)(unsafe.Add(a, _consts[0]))
		k = Fn1131(m, j)
		a = m.M
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20159388
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < f {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f + 1
	b = d
	goto a
}
func Fn972(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, k, e, f, l, n, o, g, p, w, q, h, i, b, r, s int32
	var t, x, u, y, v int32
	var z, j, A, c float64
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20159388 {
		goto d
	}
	k = 20159388
	e = *(*int32)(unsafe.Add(a, uint32(d+172)))
	if e != 0 {
		goto e
	}
	f = d
f:
	if f != k {
		goto g
	}
	i = 1
c:
	if i == 0 {
		goto h
	}
d:
	z = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	return z
h:
	b = Fn973(m, l0)
	a = m.M
	if b == 0 {
		goto i
	}
	j = *(*float64)(unsafe.Add(a, uint32(b+8)))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = j
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		c = j
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return j
b:
	i = h
	goto c
e:
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o < 1 {
		h = n
		goto b
	}
	g = e + 16
	p = o
j:
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if w == k {
		goto k
	}
	q = p + -1
	if q == 0 {
		h = n
		goto b
	}
	g = g + 4
	p = q
	goto j
l:
	h = 0
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if l != 0 {
		f = l
		goto f
	}
	goto l
k:
	i = 1
	goto c
a:
	return c
i:
	t = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if u == t {
		v = t
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = y
m:
	if v != 0 {
		c = float64(-1)
		goto a
	}
	A = Fn1340(m, l0)
	a = m.M
	c = A
	goto a
}
func Fn997(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, A, B, d, C, D, E, l, F, e, n, G, H, o int32
	var f, p, q, i, b, j, r, s, I, t, J, K, u, v, w, x int32
	var L, g, k int32
	var h int64
	_ = F
	y = m.G0
	c = y - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&16 != 0 {
		goto f
	}
	B = m.G0
	d = B - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if l1 != 20199788 {
		goto g
	}
	l = 16921210
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(d))) = 16965716
	F = Fn4102(m, C, 16849158, d)
	a = m.M
	m.G0 = d + 16
	k = 0
d:
	m.G0 = c + 48
	return k
f:
	e = c + 12
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 127
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	H = Fn2989(m, c+12, l0, l1, n, G)
	a = m.M
	if H != -1 {
		goto i
	}
	o = c + 12
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
a:
	k = n
	goto d
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	l = E
	goto h
i:
	i = c + 12
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if j != 0 {
		goto j
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	I = Fn3035(m)
	a = m.M
	g = I
c:
	k = g
	goto d
j:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+45))))
	if J != t {
		g = b
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if K != j {
		goto k
	}
	x = b
l:
	L = Fn3039(m, x)
	a = m.M
	g = L
	goto c
k:
	u = Fn3040(m, b, j)
	a = m.M
	if u != 0 {
		x = u
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	g = 0
	goto c
}
func Fn1015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, k, e, q, J, c, r, f, K, L, s, l, t, u, v, w int32
	var N, x, O, n, P, Q, y, R, z, S, T, U, V, o, W, A int32
	var g, X, Y, B, p, C, d, D, E, Z, b, aa, h, ab, ac, ad int32
	var ae, af, F, ag, G, ah, ai, H, aj, ak, I, al, am, i int32
	_, _, _, _, _ = L, V, Y, af, aj
	j = 0
	k = m.G0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	q = l2 & 2147483647
	J = m.G0
	c = J - 48
	m.G0 = c
	if q != 0 {
		goto e
	}
	r = -1
	f = Fn2156(m, l0)
	a = m.M
	if f == 0 {
		d = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	L = Fn4102(m, K, 16791827, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		d = r
		goto a
	}
	l = -1
	t = s + l
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		d = l
		goto a
	}
	Fn2143(m, f)
	a = m.M
	d = l
a:
	m.G0 = c + 48
	if d != 0 {
		i = j
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+788)))
	if uint32(D) <= uint32(k) {
		goto c
	}
	if uint32(k) < uint32(D+-16384) {
		goto c
	}
	E = 16799795
	Z = m.G0
	b = Z - 112
	m.G0 = b
	aa = *(*int32)(unsafe.Add(a, uint32(e+792)))
	if uint32(b) < uint32(aa) {
		goto f
	}
	h = e + 44
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	if ab != 0 {
		G = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	ac = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = E
	ad = base.I32_div_s(ac-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ad
	ae = *(*int32)(unsafe.Add(a, _consts[17]))
	af = Fn4107(m, e, ae, 16858369, b+16)
	a = m.M
	F = -1
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = ag + F
	G = F
g:
	m.G0 = b + 112
	if G != 0 {
		i = j
		goto b
	}
c:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if I == 0 {
		i = j
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l1)))
	am = m.T0[I].(func(*base.Module, int32, int32, int32) int32)(m, al, l1+4, q+-1)
	a = m.M
	i = am
b:
	m.G0 = k
	return i
e:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if v == w {
		goto d
	}
	N = Fn2626(m, v, w)
	a = m.M
	if N != 0 {
		goto d
	}
	x = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n == x {
		y = x
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(n+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+84)))
	y = Q << 3 >> 31 & n
h:
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = 12
	S = *(*int32)(unsafe.Add(a, uint32(R+z)))
	T = *(*int32)(unsafe.Add(a, uint32(u+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+z)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16998186
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = y
	V = Fn4102(m, O, 16801503, c+32)
	a = m.M
	d = -1
	goto a
d:
	o = 0
	if l3 == o {
		d = o
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if W == 0 {
		d = o
		goto a
	}
	A = -1
	g = Fn2156(m, l0)
	a = m.M
	if g == 0 {
		d = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = Fn4102(m, X, 16806899, c+16)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		d = A
		goto a
	}
	p = -1
	C = B + p
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		d = p
		goto a
	}
	Fn2143(m, g)
	a = m.M
	d = p
	goto a
f:
	ah = *(*int32)(unsafe.Add(a, uint32(e+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = E
	ai = base.I32_div_s(ah-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = ai
	H = b + 32
	aj = Fn12656(m, H, 80, 16858325, b)
	a = m.M
	Fn4733(m, 16894494, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1016(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, d, n, D, c, o, f, E, F, p, k, q, r, s, t int32
	var G, u, H, l, I, J, v, K, w, L, N, O, P, e, x, y int32
	var Q, b, R, g, S, T, U, V, W, z, X, A, Y, Z, B, aa int32
	var ab, C, ac, ad, h int32
	_, _, _, _ = F, P, W, aa
	i = 0
	j = m.G0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l2 & 2147483647
	D = m.G0
	c = D - 48
	m.G0 = c
	if n != 0 {
		goto e
	}
	o = -1
	f = Fn2156(m, l0)
	a = m.M
	if f == 0 {
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = Fn4102(m, E, 16791827, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		e = o
		goto a
	}
	k = -1
	q = p + k
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		e = k
		goto a
	}
	Fn2143(m, f)
	a = m.M
	e = k
a:
	m.G0 = c + 48
	if e != 0 {
		h = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+788)))
	if uint32(x) <= uint32(j) {
		goto c
	}
	if uint32(j) < uint32(x+-16384) {
		goto c
	}
	y = 16799795
	Q = m.G0
	b = Q - 112
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if uint32(b) < uint32(R) {
		goto f
	}
	g = d + 44
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S != 0 {
		A = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	T = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	U = base.I32_div_s(T-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	W = Fn4107(m, d, V, 16858369, b+16)
	a = m.M
	z = -1
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X + z
	A = z
g:
	m.G0 = b + 112
	if A != 0 {
		h = i
		goto b
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	C = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if C == 0 {
		h = i
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = m.T0[C].(func(*base.Module, int32, int32, int32, int32) int32)(m, ac, l1+4, n+-1, l3)
	a = m.M
	h = ad
b:
	m.G0 = j
	return h
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s == t {
		goto d
	}
	G = Fn2626(m, s, t)
	a = m.M
	if G != 0 {
		goto d
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == u {
		v = u
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+84)))
	v = J << 3 >> 31 & l
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+w)))
	N = *(*int32)(unsafe.Add(a, uint32(r+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+w)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16998186
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	P = Fn4102(m, H, 16801503, c+32)
	a = m.M
	e = -1
	goto a
d:
	e = 0
	goto a
f:
	Y = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	Z = base.I32_div_s(Y-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	B = b + 32
	aa = Fn12656(m, B, 80, 16858325, b)
	a = m.M
	Fn4733(m, 16894494, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1020(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, d, n, D, c, o, f, E, F, p, k, q, r, s, t int32
	var G, u, H, l, I, J, v, K, w, L, N, O, P, e, x, y int32
	var Q, b, R, g, S, T, U, V, W, z, X, A, Y, Z, B, aa int32
	var ab, C, ac, ad, ae, h int32
	_, _, _, _ = F, P, W, aa
	i = 0
	j = m.G0
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	n = l2 & 2147483647
	D = m.G0
	c = D - 48
	m.G0 = c
	if n != 0 {
		goto e
	}
	o = -1
	f = Fn2156(m, l0)
	a = m.M
	if f == 0 {
		e = o
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = Fn4102(m, E, 16791827, c)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		e = o
		goto a
	}
	k = -1
	q = p + k
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		e = k
		goto a
	}
	Fn2143(m, f)
	a = m.M
	e = k
a:
	m.G0 = c + 48
	if e != 0 {
		h = i
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+788)))
	if uint32(x) <= uint32(j) {
		goto c
	}
	if uint32(j) < uint32(x+-16384) {
		goto c
	}
	y = 16799795
	Q = m.G0
	b = Q - 112
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if uint32(b) < uint32(R) {
		goto f
	}
	g = d + 44
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S != 0 {
		A = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	T = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y
	U = base.I32_div_s(T-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = U
	V = *(*int32)(unsafe.Add(a, _consts[17]))
	W = Fn4107(m, d, V, 16858369, b+16)
	a = m.M
	z = -1
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = X + z
	A = z
g:
	m.G0 = b + 112
	if A != 0 {
		h = i
		goto b
	}
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	C = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	if C == 0 {
		h = i
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ae = m.T0[C].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, ac, ad, l1+4, n+-1, l3)
	a = m.M
	h = ae
b:
	m.G0 = j
	return h
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r+4)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s == t {
		goto d
	}
	G = Fn2626(m, s, t)
	a = m.M
	if G != 0 {
		goto d
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	l = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l == u {
		v = u
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(l+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+84)))
	v = J << 3 >> 31 & l
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = 12
	L = *(*int32)(unsafe.Add(a, uint32(K+w)))
	N = *(*int32)(unsafe.Add(a, uint32(r+4)))
	O = *(*int32)(unsafe.Add(a, uint32(N+w)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16998186
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = v
	P = Fn4102(m, H, 16801503, c+32)
	a = m.M
	e = -1
	goto a
d:
	e = 0
	goto a
f:
	Y = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = y
	Z = base.I32_div_s(Y-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	B = b + 32
	aa = Fn12656(m, B, 80, 16858325, b)
	a = m.M
	Fn4733(m, 16894494, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1034(m *base.Module, l0 int32) {
	a := m.M
	var v, e, b, w, f, g, h, i, x, y, j, z, A, c, k, l int32
	var B, n, o, d, p, C, q, D, r, E, F, s, G, H, t, u int32
	v = 0
	e = -4
	b = l0 + e
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	f = w & e
	g = l0 + -8
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	i = h + 4
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = x&3 | f
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	j = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = A & 1
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
	} else {
		l = k + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = l
		if l != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(B+84)))
	o = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(o)))
	if d == 0 {
	} else {
		p = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+p)))
		q = C & p
		*(*int32)(unsafe.Add(a, uint32(q))) = d
		D = 0
		*(*int32)(unsafe.Add(a, uint32(o))) = D
		r = d + 4
		E = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = E&3 | q
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		s = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	t = H + 3752
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if u < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	}
	Fn2374(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
	a = m.M
	return
}
func Fn1144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var z, h, o, A, B, C, D, E, p, c, F, G, H, d, e, k int32
	var I, i, q, r, J, K, s, t, L, N, u, O, f, j, v, l int32
	var w, b, n, x, y, g int32
	_ = D
	z = m.G0
	h = z - 16
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if A&64 != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+12)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	D = Fn4102(m, C, 17047277, h)
	a = m.M
	g = -1
b:
	m.G0 = h + 16
	return g
e:
	E = m.G0
	p = 16
	c = E - p
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&p != 0 {
		goto f
	}
	Fn4236(m, 16914764, 16792816, 16861008, l1)
	a = m.M
	b = 0
a:
	m.G0 = c + 16
	if b == 0 {
		g = -1
		goto b
	}
	n = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		g = n
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		g = n
		goto b
	}
	Fn2143(m, b)
	a = m.M
	g = n
	goto b
f:
	H = Fn2157(m, l0, 20281400, c+12)
	a = m.M
	if !(0 <= H) {
		b = 0
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d != 0 {
		goto g
	}
	e = 0
	k = Fn1557(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k == e {
		b = e
		goto a
	}
	I = Fn2170(m, l0, 20281400, k)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if -1 < I {
		u = i
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		b = e
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	if r != 0 {
		b = e
		goto a
	}
	Fn2143(m, i)
	a = m.M
	b = e
	goto a
c:
	O = Fn1566(m, u, l1)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if -1 < O {
		goto h
	}
	if j <= 1073741823 {
		goto i
	}
	b = 0
	goto a
g:
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&2 != 0 {
		u = d
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto d
	}
	Fn2143(m, d)
	a = m.M
d:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, N, 16788341)
	a = m.M
	b = L
	goto a
h:
	l = 20199788
	if 1073741823 < j {
		b = l
		goto a
	}
	w = j + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		b = l
		goto a
	}
	Fn2143(m, f)
	a = m.M
	b = l
	goto a
i:
	v = j + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		b = 0
		goto a
	}
	Fn2143(m, f)
	a = m.M
	b = 0
	goto a
}
func Fn1230(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, b, s, d, t, u, e, v, f, w, g, x, y, h, z int32
	var i, A, j, k, l, B, n, c, o, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	b = Fn859(m, r, q, l1, l2)
	a = m.M
	if b == 0 {
		return 0
	}
	s = Fn2170(m, b, 20281460, l0)
	a = m.M
	if -1 < s {
		goto b
	}
	d = 0
	t = *(*int32)(unsafe.Add(a, _consts[18]))
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(u+88)))
	if e == d {
		f = d
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = v
d:
	w = Fn4117(m, f, t)
	a = m.M
	if w != 0 {
		goto c
	}
	g = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if h == g {
		i = g
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = z
e:
	A = Fn4117(m, i, x)
	a = m.M
	if A != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j <= 1073741823 {
		goto f
	}
	return 0
b:
	return b
c:
	l = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	n = B + 88
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if c == l {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	goto b
f:
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		return 0
	}
	Fn2143(m, b)
	a = m.M
	return 0
}
func Fn1236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, b, r, d, s, t, e, u, f, v, g, w, x, h, y, i int32
	var z, j, k, l, A, n, c, o, p int32
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn858(m, q, l1, l2, l3)
	a = m.M
	if b == 0 {
		return 0
	}
	r = Fn2170(m, b, 20281460, l0)
	a = m.M
	if -1 < r {
		goto b
	}
	d = 0
	s = *(*int32)(unsafe.Add(a, _consts[18]))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	e = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if e == d {
		f = d
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+4)))
	f = u
d:
	v = Fn4117(m, f, s)
	a = m.M
	if v != 0 {
		goto c
	}
	g = 0
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if h == g {
		i = g
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = y
e:
	z = Fn4117(m, i, w)
	a = m.M
	if z != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j <= 1073741823 {
		goto f
	}
	return 0
b:
	return b
c:
	l = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	n = A + 88
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if c == l {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	goto b
f:
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		return 0
	}
	Fn2143(m, b)
	a = m.M
	return 0
}
func Fn1267(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, k, l, n, o, p, d, q, r, c, s, t, e, b, f, g int32
	var h, i int32
	if l0 != 20182144 {
		if l1 != 20199788 {
			d = *(*int32)(unsafe.Add(a, _consts[19]))
			if l1 != 0 {
				r = Fn861(m, d, l1)
				a = m.M
				c = r
			} else {
				q = Fn848(m, d)
				a = m.M
				c = q
			}
			if c == 0 {
			} else {
				s = 0
				t = *(*int32)(unsafe.Add(a, _consts[0]))
				e = t + 88
				b = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(e))) = c
				if b == s {
				} else {
					f = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < f {
					} else {
						g = f + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = g
						if g != 0 {
						} else {
							Fn2143(m, b)
							a = m.M
						}
					}
				}
			}
		} else {
			n = 0
			o = *(*int32)(unsafe.Add(a, _consts[19]))
			p = *(*int32)(unsafe.Add(a, _consts[0]))
			Fn4106(m, p, o, n)
			a = m.M
		}
	} else {
		j = 0
		k = *(*int32)(unsafe.Add(a, _consts[20]))
		l = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4106(m, l, k, j)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(l1))) = i
		if i != 0 {
		} else {
			Fn2143(m, l1)
			a = m.M
		}
	}
	return
}
func Fn1277(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	b = 0
a:
	return b
}
func Fn1283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, i, b, e, u, j, k, c, l, n, d, o, p, q, v int32
	var f, w, x, y, g, h, z, r int32
	if uint32(l2+-1) < 3 {
		goto d
	}
	s = Fn4244(m, 16785927, l2, 1, 3)
	a = m.M
	if s == 0 {
		return 0
	}
d:
	if l2 < 2 {
		goto e
	}
	t = 0
	i = *(*int32)(unsafe.Add(a, _consts[21]))
	b = Fn3051(m, 17019442)
	a = m.M
	if b != 0 {
		goto f
	}
	q = -1
g:
	if q < 0 {
		r = t
		goto h
	}
e:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 0
	switch l2 + -2 {
	case 0:
		goto i
	case 1:
		goto j
	default:
		g = f
		h = f
	}
b:
	z = Fn1284(m, l0, 1, v, g, h)
	a = m.M
	r = z
h:
	return r
f:
	e = 0
	u = *(*int32)(unsafe.Add(a, _consts[22]))
	if i != 0 {
		goto k
	}
	j = u
l:
	k = 0
	c = Fn3415(m, b, j, 1, k, k)
	a = m.M
	if c != 0 {
		goto m
	}
	d = -1
a:
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	q = d
	goto g
m:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		d = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		d = e
		goto a
	}
	Fn2143(m, c)
	a = m.M
	d = e
	goto a
k:
	j = i
	goto l
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = y
	h = f
	goto b
j:
	w = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = x
	h = w
	goto b
}
func Fn1289(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, c, d, b, e, f int32
	if l1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&16 != 0 {
		goto c
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, i, 16800105)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	d = l0 + 12
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
a:
	return 0
}
func Fn1291(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, h, i, c, d, b, e, f int32
	if l1 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&16 != 0 {
		goto c
	}
b:
	i = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, i, 16800061)
	a = m.M
	return -1
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	d = l0 + 16
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
a:
	return 0
}
func Fn1294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, g, b, q, h, r, s, t, i, j, c, u, d, k, l int32
	var e, n, f int32
	o = 0
	p = m.G0
	g = 16
	b = p - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16922321
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	q = m.G0
	h = q - g
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	s = Fn5017(m, r, 16966357, 16848931, b)
	a = m.M
	m.G0 = h + g
	if s < 0 {
		f = o
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if t == 5 {
		f = 20199788
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if i != 0 {
		e = i
		goto c
	}
	j = l0 + 36
	c = Fn4124(m)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	d = Fn1400(m, u&-2)
	a = m.M
	if d != 0 {
		goto d
	}
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
e:
	if d == 0 {
		f = 0
		goto b
	}
	e = d
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
f:
	f = e
b:
	m.G0 = b + 16
	return f
a:
	goto e
d:
	Fn4104(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = j
	goto a
}
func Fn1298(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, c, g, h, t, u, i, j, b, k, v, l, n, o, p int32
	var q, d, r, w, s, x int32
	e = 0
	f = 20181600
	c = *(*int32)(unsafe.Add(a, _consts[23]))
	g = *(*int32)(unsafe.Add(a, _consts[24]))
	if c&4 == e {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, _consts[25]))
		t = *(*int32)(unsafe.Add(a, uint32(h+16)))
		u = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = t + u
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4220(m, j, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != e))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = f
		k = *(*int32)(unsafe.Add(a, _consts[26]))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, _consts[26])) = k + 1
		}
		Fn2196(m, b)
		a = m.M
		v = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
		if v&4 == 0 {
		} else {
			Fn1892(m, b, f)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
		}
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
		p = o + 4
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		d = b + -8
		*(*int32)(unsafe.Add(a, uint32(q))) = d
		r = b + -4
		w = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = q | w&3
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
		s = n + 3824
		x = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = x + 1
		*(*int32)(unsafe.Add(a, uint32(d))) = o
		*(*int32)(unsafe.Add(a, uint32(p))) = d
	}
	return b
}
func Fn1299(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, g, b, q, h, r, s, t, i, j, c, u, d, k, l int32
	var e, n, f int32
	o = 0
	p = m.G0
	g = 16
	b = p - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16922312
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	q = m.G0
	h = q - g
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	s = Fn5017(m, r, 16966357, 16848931, b)
	a = m.M
	m.G0 = h + g
	if s < 0 {
		f = o
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if t == 5 {
		f = 20199788
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if i != 0 {
		e = i
		goto c
	}
	j = l0 + 36
	c = Fn4124(m)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	d = Fn1400(m, u&-2)
	a = m.M
	if d != 0 {
		goto d
	}
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
e:
	if d == 0 {
		f = 0
		goto b
	}
	e = d
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
f:
	f = e
b:
	m.G0 = b + 16
	return f
a:
	goto e
d:
	Fn4104(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = j
	goto a
}
func Fn1311(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, g, b, q, h, r, s, t, i, j, c, u, d, k, l int32
	var e, n, f int32
	o = 0
	p = m.G0
	g = 16
	b = p - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16922330
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	q = m.G0
	h = q - g
	m.G0 = h
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	s = Fn5017(m, r, 16966357, 16848931, b)
	a = m.M
	m.G0 = h + g
	if s < 0 {
		f = o
		goto b
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if t == 5 {
		f = 20199788
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if i != 0 {
		e = i
		goto c
	}
	j = l0 + 36
	c = Fn4124(m)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	d = Fn1400(m, u&-2)
	a = m.M
	if d != 0 {
		goto d
	}
	if c == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
e:
	if d == 0 {
		f = 0
		goto b
	}
	e = d
c:
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
f:
	f = e
b:
	m.G0 = b + 16
	return f
a:
	goto e
d:
	Fn4104(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = j
	goto a
}
func Fn1335(m *base.Module, l0 float64) int32 {
	a := m.M
	var g, c, e, h, i, d, j, k, f, b int32
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if e == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = i + -1
	b = e
a:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = l0
	return b
b:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		j = *(*int32)(unsafe.Add(a, _consts[0]))
		k = Fn1131(m, j)
		a = m.M
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20184012
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < f {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = f + 1
	b = d
	goto a
}
func Fn1364(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, e, h, i, d, j, k, f, b int32
	var l float64
	g = 0
	l = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if e == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = i + -1
	b = e
a:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = base.F64_neg(l)
	return b
b:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		j = *(*int32)(unsafe.Add(a, _consts[0]))
		k = Fn1131(m, j)
		a = m.M
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20184012
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < f {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = f + 1
	b = d
	goto a
}
func Fn1366(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, c, e, h, i, d, j, k, f, b int32
	var l float64
	g = 0
	l = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if e == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = i + -1
	b = e
a:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+8))) = base.F64_abs(l)
	return b
b:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		j = *(*int32)(unsafe.Add(a, _consts[0]))
		k = Fn1131(m, j)
		a = m.M
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20184012
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < f {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = f + 1
	b = d
	goto a
}
func Fn1383(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, N, O, e, P, Q, R, s, S, g, n, t, u, T int32
	var d, h, o, v, w, x, y, U, i, V, W, X, Y, z, Z, f int32
	var A, j, B, C, p, b, q, D, E, aa, F, ab, ac, G, H, I int32
	var J, ad, k, r int32
	var l int64
	_, _ = S, Z
	K = m.G0
	c = K - 48
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&16 != 0 {
		goto h
	}
	O = m.G0
	e = O - 16
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, _consts[5]))
	if l1 != 20199788 {
		goto i
	}
	s = 16921210
j:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(e))) = 16965716
	S = Fn4102(m, P, 16849158, e)
	a = m.M
	m.G0 = e + 16
	r = 0
e:
	m.G0 = c + 48
	return r
h:
	g = c + 12
	l = 0
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(g))) = l
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 127
	n = 0
	t = c + 12
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	T = m.G0
	d = T - 48
	m.G0 = d
	if n != u {
		goto k
	}
	h = Fn2151(m, l0)
	a = m.M
	if h != 0 {
		goto l
	}
	f = -1
a:
	m.G0 = d + 48
	if f != -1 {
		goto m
	}
	A = c + 12
	j = *(*int32)(unsafe.Add(a, uint32(A)))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto b
	}
	Fn2143(m, j)
	a = m.M
b:
	r = n
	goto e
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+12)))
	s = R
	goto j
m:
	p = c + 12
	b = *(*int32)(unsafe.Add(a, uint32(p)))
	q = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if q != 0 {
		goto n
	}
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	aa = Fn3035(m)
	a = m.M
	k = aa
d:
	r = k
	goto e
k:
	x = -1
	y = 0
	U = Fn2979(m, l0, l1, n, u, d+8, y, 62)
	a = m.M
	if U == y {
		f = x
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+44))
	switch i + -37 {
	case 0, 32, 33, 34, 64, 65, 66, 73:
		goto o
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 67, 68, 69, 70, 71, 72:
		goto f
	default:
	}
	if i != 0 {
		goto f
	}
o:
	V = Fn2986(m, l0, d+8, t)
	a = m.M
	f = V
	goto a
l:
	o = Fn3002(m, t, h)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		f = o
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	if w != 0 {
		f = o
		goto a
	}
	Fn2143(m, h)
	a = m.M
	f = o
	goto a
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	X = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	Y = *(*int32)(unsafe.Add(a, _consts[6]))
	if uint32(i+-33) < 95 {
		goto p
	}
	z = 17045995
q:
	Z = Fn4102(m, Y, z, d)
	a = m.M
	f = x
	goto a
p:
	z = 17046050
	goto q
n:
	F = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c+45))))
	if ab != F {
		k = b
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if ac != q {
		goto r
	}
	J = b
s:
	ad = Fn3039(m, J)
	a = m.M
	k = ad
	goto d
r:
	G = Fn3040(m, b, q)
	a = m.M
	if G != 0 {
		J = G
		goto s
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		goto g
	}
	Fn2143(m, b)
	a = m.M
g:
	k = 0
	goto d
}
func Fn1385(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, h, i, d, j, k, f, b int32
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if e == g {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = h
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[29]))) = i + -1
	b = e
a:
	Fn2196(m, b)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	return b
b:
	d = Fn2371(m, 16)
	a = m.M
	if d == 0 {
		j = *(*int32)(unsafe.Add(a, _consts[0]))
		k = Fn1131(m, j)
		a = m.M
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20184012
	f = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < f {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = f + 1
	b = d
	goto a
}
func Fn1436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, d, h, i, j, r, k, s, b, l, t, u, n, o, v int32
	var p, q, w, g, f int32
	e = 0
	if l1 == 20199788 {
		c = e
	} else {
		c = l1
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == d {
		f = e
	} else {
		if c == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = c
		if d == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
				} else {
					Fn2143(m, d)
					a = m.M
				}
			}
		}
		if c == 0 {
			f = e
		} else {
			r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+25))))
			if r == 0 {
				f = e
			} else {
				k = 0
				s = m.G0
				b = s - 16
				m.G0 = b
				l = 12
				t = *(*int32)(unsafe.Add(a, uint32(l0+l)))
				u = *(*int32)(unsafe.Add(a, uint32(t)))
				n = *(*int32)(unsafe.Add(a, _consts[8]))
				Fn4802(m, n)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
				o = u & -2
				v = Fn4512(m, o, 7, b+l)
				a = m.M
				if k <= v {
					p = *(*int32)(unsafe.Add(a, uint32(b)+12))
					if p&64 == 0 {
						q = p | 64
						*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
						w = Fn4511(m, o, 7, q)
						a = m.M
						g = w
					} else {
						g = 0
					}
				} else {
					g = -1
				}
				Fn4803(m, n)
				a = m.M
				m.G0 = b + 16
				f = g
			}
		}
	}
	return f
}
func Fn1496(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, h, i, j, d, b, e, f, g int32
	if l1 == 0 {
		goto b
	}
	c = 4
	h = *(*int32)(unsafe.Add(a, uint32(l1+c)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&c != 0 {
		goto c
	}
b:
	j = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, j, 16925648)
	a = m.M
	return -1
c:
	d = l0 + 64
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	if b == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
a:
	return 0
}
func Fn1511(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	b = 0
a:
	return b
}
func Fn1519(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, w, g, h, i, j, x, y, k, z, A, b, l, n int32
	var B, o, p, d, q, C, r, D, s, E, F, t, G, H, u, v int32
	e = 0
	f = -4
	c = l0 + f
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	k = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == e {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(B+84)))
	p = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		q = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = C & q
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		D = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		s = d + 4
		E = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = E&3 | r
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		t = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	u = H + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2374(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn1554(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	b = 0
a:
	return b
}
func Fn1587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, k, w, l, c, d, n, o, x, p, y, e, f, g, h int32
	var q, r, s, t, u, b, v int32
	i = 8
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if j&32 == 0 {
		goto b
	}
	if j&64 != 0 {
		goto c
	}
	k = 28
d:
	l = l0 + k
e:
	c = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if n&32 == 0 {
		goto f
	}
	if n&64 != 0 {
		goto g
	}
	o = 28
h:
	p = l1 + o
i:
	y = base.B2i32(d < c)
	if d < c {
		goto j
	}
	e = c
k:
	f = 0
	if e == f {
		b = f
		goto a
	}
	g = l
	h = p
	q = e
l:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if r != s {
		goto m
	}
	t = 1
	u = q + -1
	if u != 0 {
		g = g + t
		h = h + t
		q = u
		goto l
	}
	b = f
a:
	if b != 0 {
		goto n
	}
	v = y
o:
	return v
b:
	w = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	l = w
	goto e
c:
	k = 20
	goto d
f:
	x = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	p = x
	goto i
g:
	o = 20
	goto h
j:
	e = d
	goto k
m:
	b = r - s
	goto a
n:
	v = int32(uint32(b) >> 31)
	goto o
}
func Fn1602(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, d, h, e, i, b, j, k, l int32
	f = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(f))) = 0
		g = l0 + 8
		d = *(*int32)(unsafe.Add(a, uint32(g)))
		h = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = h
		if d+-1 < h {
		} else {
			e = d<<2 + c + -4
			i = d
			for {
				b = *(*int32)(unsafe.Add(a, uint32(e)))
				if b == 0 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < j {
					} else {
						k = j + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = k
						if k != 0 {
						} else {
							Fn2143(m, b)
							a = m.M
						}
					}
				}
				l = i + -1
				if 0 < l {
					e = e + -4
					i = l
					continue
				}
				break
				break
			}
		}
		Fn2364(m, c)
		a = m.M
	}
	return 0
}
func Fn1610(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, h, i, d, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if uint32(h) <= uint32(c) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c + 1
	return d
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 4294967295
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn1613(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, b, h, i, d, e, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c < 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if uint32(h) <= uint32(c) {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = *(*int32)(unsafe.Add(a, uint32(i+c<<2)))
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < e {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c + -1
	return d
a:
	return 0
b:
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 4294967295
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn1614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, d, e, j, f, b, g, k, h, l, n int32
	_ = n
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = 3
	d = -4
	e = (l1 + l1>>(uint(c)%32) + 6) & d
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e-l1 < l1-j {
		goto a
	}
	f = e
b:
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	if 536870911 < uint32(b) {
		goto e
	}
	g = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(g)))
	h = Fn2363(m, k, b<<2)
	a = m.M
	if h != 0 {
		goto f
	}
e:
	if i <= l1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	return 0
f:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	return 0
a:
	f = (l1 + c) & d
	goto b
c:
	b = f
	goto d
g:
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = Fn1131(m, l)
	a = m.M
	return -1
}
func Fn1621(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, e, c, f, n, b, g, h, i, j, k, o int32
	d = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if l == 0 {
		return 0
	}
	e = 0
	c = e
	f = e
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = *(*int32)(unsafe.Add(a, uint32(n+c)))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
c:
	h = Fn2161(m, b, l1, 2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
a:
	if h != 0 {
		goto d
	}
	k = f + 1
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(k) < uint32(o) {
		c = c + 4
		f = k
		goto b
	}
	return 0
d:
	return h
}
func Fn1628(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, c, g, d, h, e, i, b, j, k, l int32
	f = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
	} else {
		*(*int64)(unsafe.Add(a, uint32(f))) = 0
		g = l0 + 8
		d = *(*int32)(unsafe.Add(a, uint32(g)))
		h = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = h
		if d+-1 < h {
		} else {
			e = d<<2 + c + -4
			i = d
			for {
				b = *(*int32)(unsafe.Add(a, uint32(e)))
				if b == 0 {
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(b)))
					if 1073741823 < j {
					} else {
						k = j + -1
						*(*int32)(unsafe.Add(a, uint32(b))) = k
						if k != 0 {
						} else {
							Fn2143(m, b)
							a = m.M
						}
					}
				}
				l = i + -1
				if 0 < l {
					e = e + -4
					i = l
					continue
				}
				break
				break
			}
		}
		Fn2364(m, c)
		a = m.M
	}
	return 20199788
}
func Fn1631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, V, W, b, X, Y, Z, e, aa, t, u, v, w, ab, o, p int32
	var x, ac, f, y, z, ad, A, g, B, C, D, ae, E, af, F, h int32
	var i, j, d, c, G, H, I, k, J, ag, K, ah, L, N, O, P int32
	var Q, q, l, R, n, ai, S, T, r, U int32
	_ = ah
	if l2 == 2 {
		goto i
	}
	s = 2
	V = Fn4244(m, 16789772, l2, s, s)
	a = m.M
	if V == 0 {
		return 0
	}
i:
	W = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn506(m, W)
	a = m.M
	if b == 0 {
		goto j
	}
	if b != 0 {
		goto k
	}
	Fn4146(m, 16961948, 714)
	a = m.M
b:
	A = -1
l:
	g = A
c:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	if g != -1 {
		h = g
		goto e
	}
j:
	D = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(ae+88)))
	if E == D {
		F = D
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = af
m:
	if F == 0 {
		goto n
	}
	return 0
e:
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 0 {
		goto o
	}
	Fn4146(m, 16961758, 508)
	a = m.M
	r = -1
f:
	if r != 0 {
		goto p
	}
	U = 20199788
q:
	return U
k:
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&1 == 0 {
		Z = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, Z, 16952475)
		a = m.M
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(e)) {
		aa = *(*int32)(unsafe.Add(a, uint32(b+12)))
		g = aa * (1 - e&3)
		goto c
	}
	t = 3
	u = int32(uint32(e) >> (uint(t) % 32))
	v = e & t
	w = u<<2 + b
	ab = *(*int32)(unsafe.Add(a, uint32(w+8)))
	o = ab
	p = w + 4
	x = u + -1
r:
	if 3 < uint32(o) {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(p)))
	f = ac | o<<30
	y = x + -1
	if 0 < y {
		o = f
		p = p + -4
		x = y
		goto r
	}
	if f < 0 {
		goto s
	}
	g = f * (1 - v)
	goto c
a:
	ad = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, ad, 16803312)
	a = m.M
	goto b
s:
	if uint32(v) < 2 {
		goto a
	}
	z = -2147483648
	if f == z {
		A = z
		goto l
	}
	goto a
n:
	h = -1
	goto e
o:
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = d + 1
	if j < c {
		goto g
	}
	if j < 33 {
		goto t
	}
	if c < j>>1 {
		goto g
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = d + -1
	O = d + h
	P = 0
	if P < O {
		goto u
	}
	Q = P
v:
	if h < 0 {
		goto w
	}
	q = h
x:
	if q < d {
		goto y
	}
	l = d
z:
	if N < l {
		goto A
	}
	R = N
	n = d<<2 + L + -4
B:
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n+4))) = ai
	S = R + -1
	if l <= S {
		R = S
		n = n + -4
		goto B
	}
A:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = T + 1
C:
	*(*int32)(unsafe.Add(a, uint32(L+l<<2))) = i
	r = 0
	goto f
g:
	G = -4
	H = (d + c>>3 + 7) & G
	if H-c < 1 {
		goto D
	}
	I = H
E:
	if c != 0 {
		goto F
	}
	k = 0
G:
	if 536870911 < uint32(k) {
		goto H
	}
	J = l0 + 12
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	K = Fn2363(m, ag, k<<2)
	a = m.M
	if K != 0 {
		goto I
	}
H:
	if j <= c {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	goto h
I:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	goto h
D:
	I = d&G + 4
	goto E
F:
	k = I
	goto G
J:
	ah = Fn4136(m)
	a = m.M
	r = -1
	goto f
u:
	Q = O
	goto v
w:
	q = Q
	goto x
y:
	l = q
	goto z
p:
	U = 0
	goto q
}
func Fn1667(m *base.Module, l0 int32) int32 {
	a := m.M
	var O, d, P, Q, R, r, S, T, s, t, b, e, U, u, v, w int32
	var x, y, V, j, k, z, W, f, A, B, g, C, D, h, X, Y int32
	var Z, aa, ab, E, c, ac, ad, l, F, n, G, o, ae, H, I, af int32
	var p, J, i, q, ag, K, ah, L, N int32
	O = m.G0
	d = O - 16
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&1 == 0 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if R&3 != 2 {
		goto e
	}
	r = d + 12
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if l0 != 0 {
		goto j
	}
	Fn4146(m, 16961948, 604)
	a = m.M
	h = -1
f:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if X == 0 {
		i = h
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, Y, 16902024)
	a = m.M
	i = h
g:
	if i != -1 {
		goto k
	}
	q = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	K = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if K == q {
		L = q
		goto l
	}
	ah = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = ah
l:
	if L != 0 {
		N = q
		goto m
	}
k:
	N = i
m:
	m.G0 = d + 16
	return N
e:
	if l0 != 0 {
		goto n
	}
	Fn4146(m, 16961948, 763)
	a = m.M
a:
	p = -1
h:
	J = p
o:
	i = J
	goto g
j:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+84)))
	s = T & 16777216
	if s != 0 {
		b = l0
		goto i
	}
	t = Fn506(m, l0)
	a = m.M
	if t != 0 {
		b = t
		goto i
	}
	h = -1
	goto f
i:
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(e) {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = U * (1 - e&3)
b:
	if s != 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	h = g
	goto f
p:
	u = 3
	v = int32(uint32(e) >> (uint(u) % 32))
	w = e & u
	x = 1 - w
	y = v<<2 + b
	V = *(*int32)(unsafe.Add(a, uint32(y+8)))
	j = V
	k = y + 4
	z = v + -1
q:
	if 4 <= uint32(j) {
		goto d
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	f = W | j<<30
	A = z + -1
	if 0 < A {
		j = f
		k = k + -4
		z = A
		goto q
	}
	if f < 0 {
		goto r
	}
	g = f * x
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = x
	g = -1
	goto b
r:
	if uint32(w) < 2 {
		goto d
	}
	B = -2147483648
	if f == B {
		g = B
		goto b
	}
	goto d
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&1 == 0 {
		ab = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, ab, 16952475)
		a = m.M
		goto a
	}
	E = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	if !(uint32(E) < uint32(c&-5)) {
		ac = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		J = ac * (1 - c&3)
		goto o
	}
	if c&3 == 2 {
		ad = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, ad, 16791257)
		a = m.M
		goto a
	}
	l = int32(uint32(c) >> 3)
	F = *(*int32)(unsafe.Add(a, uint32(l0+l<<2+8)))
	if uint32(c) < 16 {
		p = F
		goto h
	}
	n = l<<2 + l0 + 4
	G = l + -1
	o = F
s:
	if 3 < uint32(o) {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	H = ae | o<<30
	I = G + -1
	if 0 < I {
		n = n + -4
		G = I
		o = H
		goto s
	}
	p = H
	goto h
t:
	af = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, af, 16901973)
	a = m.M
	goto a
}
func Fn1713(m *base.Module, l0 int32) {
	a := m.M
	var e, n, f, c, g, d, o, h, i, p, q, r, j, s, t, u int32
	var k, b, l, v, w int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e&4 == 0 {
		goto c
	}
	n = Fn4216(m, l0)
	a = m.M
	if n == 0 {
		goto a
	}
	f = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	if c == 0 {
		goto a
	}
	g = -4
	d = l0 + g
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	h = o & g
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	i = c + 4
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p&3 | h
	q = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	j = r + 3824
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = s + -1
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t & 1
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
d:
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if 15 < uint32(e) {
		goto b
	}
	if k != 20190420 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
	if 99 < uint32(l) {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = l0
	return
b:
	w = *(*int32)(unsafe.Add(a, uint32(k+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
e:
	Fn2374(m, l0)
	a = m.M
	return
}
func Fn1768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, A, B, d, C, D, E, l, F, e, n, G, H, o int32
	var f, p, q, i, b, j, r, s, I, t, J, K, u, v, w, x int32
	var L, g, k int32
	var h int64
	_ = F
	y = m.G0
	c = y - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&16 != 0 {
		goto f
	}
	B = m.G0
	d = B - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if l1 != 20199788 {
		goto g
	}
	l = 16921210
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(d))) = 16965716
	F = Fn4102(m, C, 16849158, d)
	a = m.M
	m.G0 = d + 16
	k = 0
d:
	m.G0 = c + 48
	return k
f:
	e = c + 12
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 127
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	H = Fn2982(m, c+12, l0, l1, n, G)
	a = m.M
	if H != -1 {
		goto i
	}
	o = c + 12
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
a:
	k = n
	goto d
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	l = E
	goto h
i:
	i = c + 12
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if j != 0 {
		goto j
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	I = Fn3035(m)
	a = m.M
	g = I
c:
	k = g
	goto d
j:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+45))))
	if J != t {
		g = b
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if K != j {
		goto k
	}
	x = b
l:
	L = Fn3039(m, x)
	a = m.M
	g = L
	goto c
k:
	u = Fn3040(m, b, j)
	a = m.M
	if u != 0 {
		x = u
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	g = 0
	goto c
}
func Fn1778(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, j, k, e, l, n, f, o, g, p, h, b, i, c int32
	d = -3
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j != 20226624 {
		c = d
	} else {
		k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+6))))
		if k == 0 {
			c = d
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(l1+12)))
			if e != -1 {
				f = e
			} else {
				l = *(*int32)(unsafe.Add(a, _consts[32]))
				n = m.T0[l].(func(*base.Module, int32) int32)(m, l1)
				a = m.M
				f = n
			}
			o = Fn1777(m, l0, l1, f)
			a = m.M
			g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if g != 0 {
				i = g
			} else {
				p = 0
				h = *(*int32)(unsafe.Add(a, _consts[8]))
				b = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
				if b == p {
				} else {
					*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33]))) = b + 1
				}
				*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
				i = b
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = i
			c = o
		}
	}
	return c
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, e, c, f, d, g int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if e != 20194596 {
		if 1073741823 < b {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
		}
		d = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l2))) = d + 1
		}
		g = Fn1805(m, l0, l1, l3, l2)
		a = m.M
		return g
	}
	if 1073741823 < b {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = b + 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l2))) = c + 1
	}
	f = Fn1804(m, l0, l1, l3, l2)
	a = m.M
	return f
}
func Fn1855(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, L, N, p, O, b, g, P, q, h, i, r, s, t, j, u int32
	var Q, v, k, l, R, S, w, f, T, U, V, W, c, X, x, y int32
	var d, Y, z, A, Z, B, aa, C, D, ab, E, n, F, G, H, ac int32
	var e, I, J, K int32
	_, _, _ = R, V, ab
	o = Fn12684(m, l1)
	a = m.M
	if -1 < o {
		goto g
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, N, 16901505)
	a = m.M
	b = L
h:
	if b == 0 {
		return -1
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 20194384 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if P&536870912 != 0 {
		goto b
	}
	q = 20194384
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto i
	}
	i = g
j:
	if i != q {
		goto k
	}
	l = 1
d:
	if l != 0 {
		goto b
	}
	R = 0
	S = m.G0
	w = 16
	f = S - w
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f))) = 16961811
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 5251
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	V = Fn4107(m, T, U, 16881121, f)
	a = m.M
	m.G0 = f + w
	I = -1
l:
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	return I
g:
	p = 0
	O = Fn3049(m, l1, o, 1, p, p)
	a = m.M
	b = O
	goto h
b:
	W = m.G0
	c = W - 16
	m.G0 = c
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if X != 20226624 {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if x != -1 {
		G = x
		goto f
	}
m:
	y = Fn2164(m, b)
	a = m.M
	if y != -1 {
		G = y
		goto f
	}
	d = Fn4124(m)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	z = *(*int32)(unsafe.Add(a, _consts[5]))
	if Y == z {
		goto n
	}
	Fn4104(m, d)
	a = m.M
	e = -1
a:
	m.G0 = c + 16
	I = e
	goto l
c:
	l = k
	goto d
i:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if t < 1 {
		k = s
		goto c
	}
	j = h + 16
	u = t
o:
	Q = *(*int32)(unsafe.Add(a, uint32(j)))
	if Q == q {
		goto p
	}
	v = u + -1
	if v == 0 {
		k = s
		goto c
	}
	j = j + 4
	u = v
	goto o
q:
	k = 0
	goto c
k:
	r = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if r != 0 {
		i = r
		goto j
	}
	goto q
p:
	l = 1
	goto d
f:
	H = Fn1780(m, l0, b, G, c+12)
	a = m.M
	if H == -3 {
		e = -1
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = base.B2i32(H != -1) & base.B2i32(ac != 0)
	goto a
n:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A != 20194384 {
		goto r
	}
	C = 17038132
	D = z
s:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	ab = Fn4102(m, D, C, c)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		e = -1
		goto a
	}
	n = -1
	F = E + n
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		e = n
		goto a
	}
	Fn2143(m, d)
	a = m.M
	e = n
	goto a
r:
	Z = Fn2626(m, A, 20194384)
	a = m.M
	if Z != 0 {
		goto t
	}
	B = 17038173
u:
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	C = B
	D = aa
	goto s
t:
	B = 17038132
	goto u
}
func Fn1865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, j, k, l, n, z, A, o, p, B, C, q, g, h, D int32
	var c, E, r, d, F, G, b, s, t, u, v, w, i, x, H, y int32
	var I int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	j = 1
	k = int32(uint32(f)>>14)&j + base.B2i32(f&24 != e)
	l = 3
	n = k << (uint(l) % 32)
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = (z + A*j + l) & -4
	if f&4 == e {
		g = o
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0+444)))
		B = *(*int32)(unsafe.Add(a, uint32(p+16)))
		C = *(*int32)(unsafe.Add(a, uint32(p+12)))
		q = B + C
		g = o + q<<2 + (q+3)&-4 + 4
	}
	h = Fn2371(m, g+n)
	a = m.M
	if h != 0 {
		if k == 0 {
		} else {
			*(*int64)(unsafe.Add(a, uint32(h))) = 0
		}
		c = h + n
		E = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
		if E&64 == 0 {
		} else {
			Fn4217(m, c)
			a = m.M
		}
		r = g + -8
		if r == 0 {
		} else {
			base.MemoryFill(m, c+8, int32(0), r)
		}
		*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		F = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if F != 0 {
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
			}
			Fn2196(m, c)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(c+8))) = e
		} else {
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
			}
			Fn2196(m, c)
			a = m.M
		}
		G = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
		if G&4 == 0 {
		} else {
			Fn1892(m, c, l0)
			a = m.M
		}
		b = c
	} else {
		D = Fn4136(m)
		a = m.M
		b = D
	}
	if b == 0 {
	} else {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[8]))
		u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
		v = u + 4
		w = *(*int32)(unsafe.Add(a, uint32(v)))
		i = b + -8
		*(*int32)(unsafe.Add(a, uint32(w))) = i
		x = b + -4
		H = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = w | H&3
		*(*int32)(unsafe.Add(a, uint32(b+28))) = s
		*(*int32)(unsafe.Add(a, uint32(b+24))) = 20194596
		*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
		*(*int32)(unsafe.Add(a, uint32(b+8))) = s
		y = t + 3824
		I = *(*int32)(unsafe.Add(a, uint32(y)))
		*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
		*(*int32)(unsafe.Add(a, uint32(i))) = u
		*(*int32)(unsafe.Add(a, uint32(v))) = i
	}
	return b
}
func Fn1883(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, w, g, h, i, j, x, y, k, z, A, b, l, n int32
	var B, o, p, d, q, C, r, D, s, E, F, t, G, H, u, v int32
	e = 0
	f = -4
	c = l0 + f
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	k = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == e {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(B+84)))
	p = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		q = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = C & q
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		D = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		s = d + 4
		E = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = E&3 | r
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		t = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	u = H + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2374(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn1939(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, p, f, g, q, r, s, h, t, N, u, i, j, k, v, w int32
	var x, l, n, b, y, O, z, A, B, C, D, E, F, o, G, P int32
	var H, Q, d, c, I, R, S, J, K, L int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20193208 {
		goto g
	}
	p = 20193208
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto h
	}
	g = e
i:
	if g != p {
		goto j
	}
	j = 1
d:
	if j == 0 {
		l = l0
		goto k
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	v = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if v == 20194384 {
		goto l
	}
	w = l0
m:
	if v == 20191392 {
		goto n
	}
	x = w
o:
	l = x
k:
	n = 0
	b = Fn2623(m, 20214736, n)
	a = m.M
	if b == n {
		d = n
		goto a
	}
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = y
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	if l == y {
		goto e
	}
	O = Fn2451(m, b, l)
	a = m.M
	if O == 0 {
		goto e
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		d = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		d = z
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = 0
p:
	if c == 0 {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if I == 20214736 {
		goto f
	}
	R = Fn2626(m, I, 20214736)
	a = m.M
	if R != 0 {
		goto f
	}
	Fn4146(m, 16961785, 3172)
	a = m.M
	J = -1
q:
	if J <= -1 {
		goto r
	}
	return c
c:
	j = i
	goto d
h:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if s < 1 {
		i = r
		goto c
	}
	h = f + 16
	t = s
s:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	if N == p {
		goto t
	}
	u = t + -1
	if u == 0 {
		i = r
		goto c
	}
	h = h + 4
	t = u
	goto s
u:
	i = 0
	goto c
j:
	q = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if q != 0 {
		g = q
		goto i
	}
	goto u
t:
	j = 1
	goto d
l:
	w = k
	goto m
n:
	x = k
	goto o
b:
	return 0
a:
	c = d
	goto p
e:
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	o = b + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = o
	G = b + -4
	P = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | P&3
	H = C + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = o
	d = b
	goto a
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
	goto b
f:
	S = Fn2452(m, c, l1)
	a = m.M
	J = S
	goto q
}
func Fn1955(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var v, f, g, i, w, x, y, h, j, z, A, B, c, n, C, o int32
	var p, q, D, k, e, E, r, s, b, l, t, u, d int32
	_, _ = x, B
	v = m.G0
	f = v - 16
	m.G0 = f
	g = -1
	i = Fn500(m, l1)
	a = m.M
	if i == g {
		d = g
		goto a
	}
	if i < 2 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	x = Fn4102(m, w, 16938552, f)
	a = m.M
	d = g
a:
	m.G0 = f + 16
	return d
g:
	y = m.G0
	h = y - 16
	m.G0 = h
	if l1 == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if j < 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[5]))
	B = Fn4102(m, A, 17030808, h)
	a = m.M
	b = z
c:
	m.G0 = h + 16
	if b == 0 {
		d = g
		goto a
	}
	l = 0
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		d = l
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		d = l
		goto a
	}
	Fn2143(m, b)
	a = m.M
	d = l
	goto a
b:
	if l2 == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if D == 0 {
		goto d
	}
	k = 0
	e = Fn1836(m, l2)
	a = m.M
	if e == k {
		b = k
		goto c
	}
	E = Fn1970(m, l0, e)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto e
	}
	Fn2143(m, e)
	a = m.M
e:
	if E == -1 {
		b = k
		goto c
	}
d:
	b = 20199788
	goto c
h:
	if j == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = n + 1
i:
	C = Fn1968(m, l0, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto f
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
f:
	q = 0
	if C < q {
		b = q
		goto c
	}
	goto b
	goto b
}
func Fn1983(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, d, e, f, b, g, c, h, i, j, n int32
	var k int64
	Fn1818(m, l0)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	Fn2364(m, l)
	a = m.M
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = k
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = k
	d = l0 + 32
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	if e == f {
	} else {
		b = e
		for {
			g = *(*int32)(unsafe.Add(a, uint32(b+8)))
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			h = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < h {
			} else {
				i = h + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = i
				if i != 0 {
				} else {
					Fn2143(m, c)
					a = m.M
				}
			}
			Fn2364(m, b)
			a = m.M
			if g != 0 {
				b = g
				continue
			}
			break
			break
		}
	}
	j = l0 + 52
	n = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = n + 1
	return 20199788
}
func Fn2005(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, w, g, h, i, j, x, y, k, z, A, b, l, n int32
	var B, o, p, d, q, C, r, D, s, E, F, t, G, H, u, v int32
	e = 0
	f = -4
	c = l0 + f
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	k = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == e {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(B+84)))
	p = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		q = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = C & q
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		D = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		s = d + 4
		E = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = E&3 | r
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		t = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	u = H + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2374(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn2027(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, j, b, k, g, d, l, n, o, p, q, e, h, i, r, c int32
	_ = n
	f = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g = *(*int32)(unsafe.Add(a, uint32(k)))
	d = l1>>31&g + l1
	if d < f {
		goto b
	}
	if d < g {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	l = *(*int32)(unsafe.Add(a, _consts[34]))
	n = Fn4102(m, l, 16958224, b)
	a = m.M
	c = f
a:
	m.G0 = b + 16
	return c
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	e = o + q*d
	h = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if h == 0 {
		c = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i < 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	c = r + i
	goto a
}
func Fn2050(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var o, d, b, i, j, e, p, q, r, c, s, t, u, f, g, v int32
	var k, w, l, n, x, h int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	if l2 != 2 {
		goto a
	}
	if l3 == 0 {
		e = l1
		goto c
	}
a:
	b = 0
	i = 2
	j = Fn4243(m, l1, l2, b, l3, 20198088, i, i, b, b, d+8)
	a = m.M
	if j == b {
		h = b
		goto b
	}
	e = j
c:
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(e+4)))
	r = m.G0
	c = r - 16
	m.G0 = c
	s = Fn1652(m, q, c+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		f = s
		goto d
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, u, 16791302)
	a = m.M
	f = -1
d:
	m.G0 = c + 16
	if f != -1 {
		n = f
		goto e
	}
	g = 0
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if k == g {
		l = g
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = w
f:
	if l != 0 {
		h = g
		goto b
	}
	n = -1
e:
	x = Fn2000(m, p, n)
	a = m.M
	h = x
b:
	m.G0 = d + 16
	return h
}
func Fn2137(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, x, b, y, e, f, z, A, k, c, l, n, o, p, q, g int32
	var r, B, s, C, d, t, u, h, D, E, F, G, i, v, w int32
	j = 0
	x = *(*int32)(unsafe.Add(a, _consts[35]))
	b = m.T0[x].(func(*base.Module, int32, int32) int32)(m, 20199576, j)
	a = m.M
	if b == j {
		goto a
	}
	y = 0
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36])))
	if f == y {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[36]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[37]))) = A + -1
	Fn2196(m, f)
	a = m.M
	c = f
f:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
	p = o + 4
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(q))) = g
	r = c + -4
	B = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q | B&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = l
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l
	s = n + 3824
	C = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	*(*int32)(unsafe.Add(a, uint32(p))) = g
	d = c
g:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	if d != 0 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u == 0 {
		goto b
	}
a:
	return 0
e:
	k = Fn4219(m, 20191392)
	a = m.M
	if k != 0 {
		c = k
		goto f
	}
	Fn1776(m, 20194596)
	a = m.M
	d = 0
	goto g
b:
	Fn2143(m, b)
	a = m.M
	goto a
h:
	if l0 == 0 {
		return b
	}
	if d == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if l0 == 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if D&536870912 != 0 {
		goto j
	}
i:
	if h == 20194384 {
		goto k
	}
	E = Fn2626(m, h, 20194384)
	a = m.M
	if E == 0 {
		goto c
	}
k:
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, F, 16792923)
	a = m.M
	i = -1
d:
	if i == 0 {
		return b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	goto b
j:
	G = Fn1824(m, d, l0, 1, 0)
	a = m.M
	i = G
	goto d
c:
	Fn4146(m, 16961811, 4369)
	a = m.M
	i = -1
	goto d
}
func Fn2204(m *base.Module, l0 int32) {
	a := m.M
	var L, N, q, O, r, h, s, t, k, P, c, l, Q, d, n, R int32
	var S, T, u, v, i, e, U, w, x, V, y, W, z, A, X, B int32
	var C, D, Y, Z, b, aa, ab, o, ac, p, f, ad, E, F, ae, af int32
	var ag, g, ah, G, H, ai, aj, ak, I, j, J, K int32
	_, _, _, _ = X, Y, ah, ai
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	q = N + 88
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L
	r = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == r {
		c = r
		goto d
	}
	s = h + 96
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t != 0 {
		c = t
		goto d
	}
	k = Fn1775(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	if k != 0 {
		c = k
		goto d
	}
	Fn4108(m, h)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(h+96)))
	c = P
d:
	if c == 0 {
		goto a
	}
	l = 20277544
	Q = m.G0
	d = Q - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if n == 20194384 {
		goto e
	}
	R = *(*int32)(unsafe.Add(a, uint32(n+84)))
	if R&536870912 != 0 {
		goto e
	}
	S = Fn2626(m, n, 20194384)
	a = m.M
	if S != 0 {
		goto e
	}
	Fn4146(m, 16961811, 2624)
	a = m.M
	b = 0
b:
	m.G0 = d + 16
	if b == 0 {
		goto a
	}
	aa = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+87))))
	if ab&2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if o+-1 < 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+12)))
	p = o<<2 + ac + -4
	f = o
i:
	ad = *(*int32)(unsafe.Add(a, uint32(p)))
	if ad == l0 {
		goto j
	}
	E = f + -1
	if !(E < 1) {
		p = p + -4
		f = E
		goto i
	}
a:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	I = ak + 88
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = O
	if j == aj {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		goto f
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		goto f
	}
	Fn2143(m, j)
	a = m.M
f:
	return
e:
	T = *(*int32)(unsafe.Add(a, _consts[38]))
	if T != 20226624 {
		goto k
	}
	u = *(*int32)(unsafe.Add(a, _consts[39]))
	if u != -1 {
		D = u
		goto g
	}
k:
	v = Fn2164(m, l)
	a = m.M
	if v != -1 {
		D = v
		goto g
	}
	i = 0
	e = Fn4124(m)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	if U == w {
		goto l
	}
	Fn4104(m, e)
	a = m.M
	b = i
	goto b
g:
	Y = Fn1780(m, c, l, D, d+12)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = Z
	goto b
l:
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if x != 20194384 {
		goto m
	}
	z = 17038132
	A = w
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	X = Fn4102(m, A, z, d)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		b = i
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		b = i
		goto b
	}
	Fn2143(m, e)
	a = m.M
	b = i
	goto b
m:
	V = Fn2626(m, x, 20194384)
	a = m.M
	if V != 0 {
		goto o
	}
	y = 17038173
p:
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	z = y
	A = W
	goto n
o:
	y = 17038132
	goto p
j:
	F = f + -1
	ae = *(*int32)(unsafe.Add(a, uint32(b+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&2 != 0 {
		goto q
	}
	Fn4146(m, 16961758, 1095)
	a = m.M
c:
	goto a
q:
	if b != 0 {
		goto r
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+8)))
	g = Fn1568(m, b, 0, ag)
	a = m.M
	if g != 0 {
		goto s
	}
	goto c
h:
	goto c
r:
	ai = Fn1573(m, b, F, f, 0)
	a = m.M
	goto c
s:
	ah = Fn1573(m, b, F, f, g)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		goto h
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		goto h
	}
	Fn2143(m, g)
	a = m.M
	goto c
}
func Fn2224(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, l, d, e, f, g, n, c, h, i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	d = l1 - l
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+26))))
	if e == 0 {
		g = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		if g == 0 {
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			Fn2214(m, 21, 17059520, b)
			a = m.M
			c = 0
		} else {
			n = base.I32_rem_u_s(d, g)
			c = n
		}
	} else {
		f = -1
		c = d & int32(int64(f<<(uint(e)%32))^int64(f))
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	m.G0 = b + 16
	i = h - c
	if uint32(h) < uint32(i) {
		j = 0
	} else {
		j = i
	}
	return j
}
func Fn2248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.M
	var d, e, a, h, i, f, j, g, k, b int32
	d = 0
	if l0 < 1 {
		goto c
	}
	e = l0 + -1
d:
	a = *(*int32)(unsafe.Add(c, uint32(e<<2)+uint32(_consts[40])))
	if a == 0 {
		b = d
		goto a
	}
	if l4 != 0 {
		goto e
	}
	h = int32(*(*uint8)(unsafe.Add(c, uint32(a+65))))
	if h != 0 {
		b = d
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(c, uint32(a)))
	if i == l5 {
		goto f
	}
	f = 0
	j = int32(*(*uint8)(unsafe.Add(c, uint32(a+64))))
	if base.B2i32(l5 == f)&(j^1) == f {
		b = d
		goto a
	}
f:
	if l5 != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(c, uint32(a+60)))
	if l1 == 0 {
		goto g
	}
	if g < 1 {
		goto b
	}
	b = d
a:
	return b
c:
	e = 132
	goto d
b:
	k = Fn2250(m, a, int32(uint32(l2+4194303)>>22), l3, l6)
	c = m.M
	b = k
	goto a
g:
	if g < 1 {
		b = d
		goto a
	}
	goto b
	goto b
}
func Fn2257(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, l, d, n, b, c, h, o, e, p int64
	var i, f, q, j, k int32
	if l1 == 0 {
		goto a
	}
	g = base.I64_extend_i32_u(l1)
	if uint32(l0) < 20200640 {
		goto b
	}
	if 20204800 <= uint32(l0) {
		goto b
	}
	i = l0 + 16
	l = *(*int64)(unsafe.Add(a, uint32(i)))
	d = l - g
	*(*int64)(unsafe.Add(a, uint32(i))) = d
	f = l0 + 8
	n = *(*int64)(unsafe.Add(a, uint32(f)))
	b = n
c:
	if d <= b {
		goto a
	}
	c = *(*int64)(unsafe.Add(a, uint32(f)))
	q = base.B2i32(c == b)
	if c == b {
		goto d
	}
	h = c
e:
	*(*int64)(unsafe.Add(a, uint32(f))) = h
	if q == 0 {
		b = c
		goto c
	}
a:
	return
b:
	j = l0 + 16
	o = *(*int64)(unsafe.Add(a, uint32(j)))
	e = o - g
	*(*int64)(unsafe.Add(a, uint32(j))) = e
	k = l0 + 8
	p = *(*int64)(unsafe.Add(a, uint32(k)))
	if e <= p {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k))) = e
	goto a
d:
	h = d
	goto e
}
func Fn2348(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, b, c, i, j, k, d, e int32
	f = 0
	if 2147483635 < uint32(l1) {
		e = f
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		b = m.T0[h].(func(*base.Module, int32, int32) int32)(m, g, l1+12)
		a = m.M
		if b == 0 {
			e = f
		} else {
			c = 8
			*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((l1^base.I32_rotr(l1, int32(16)))&-16711936)>>(uint(c)%32)) ^ base.I32_rotr(l1, c)
			i = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
			j = -515
			*(*uint16)(unsafe.Add(a, uint32(b+5))) = uint16(j)
			*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(i)
			k = -3
			*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(k)
			d = b + c
			if l1 == 0 {
			} else {
				if l1 == 0 {
				} else {
					base.MemoryFill(m, d, int32(205), l1)
				}
			}
			*(*int32)(unsafe.Add(a, uint32(d+l1))) = -33686019
			e = d
		}
	}
	return e
}
func Fn2352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, d, g, o, b, h, p, q, r, s, i, t, u, v, c int32
	var w, x, y, z, e, f, j, k, A, B, C, D int32
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	if n == l {
		goto d
	}
	if l1 == 0 {
		goto c
	}
	d = 16931861
	g = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	o = m.G0
	b = o - 16
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-4))))
	if h != g&255 {
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-3))))
	if p != 253 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-2))))
	if q != 253 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-1))))
	if r != 253 {
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-7))))
	i = 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-8))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-6))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+-5))))
	c = l1 + (s<<(uint(i)%32)|t<<16|u)<<(uint(i)%32) + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if w != 253 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	if x != 253 {
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(c+2))))
	if y != 253 {
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	if z == 253 {
		goto f
	}
b:
	Fn2379(m, l1)
	a = m.M
	Fn4733(m, d, 16913765)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	C = *(*int32)(unsafe.Add(a, _consts[41]))
	D = Fn12624(m, C)
	a = m.M
	Fn4722(m, D, 1, 16931881, 16987918, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return
g:
	e = l1 + -8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = -2459565876494606883
	j = 8
	k = int32(uint32((f^base.I32_rotr(f, int32(16)))&-16711936)>>(uint(j)%32)) ^ base.I32_rotr(f, j) + 4
	if k == 0 {
		goto h
	}
	base.MemoryFill(m, l1, int32(221), k)
h:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	m.T0[B].(func(*base.Module, int32, int32))(m, A, e)
	a = m.M
	goto c
f:
	m.G0 = b + 16
	goto g
a:
	Fn2379(m, l1)
	a = m.M
	Fn4733(m, d, 16913787)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn2379(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(b))) = base.I32_extend8_s(h)
	Fn4737(m, d, 17050186, b)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2397(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, b, i, j, C, D, k, c, l, E, n, o, p, F, G, H int32
	var I, q, f, r, s, g, t, J, d, u, K, L, v, w, N, x int32
	var O, y, P, Q, e, z, R, S, A, h int32
	var T, U int64
	B = m.G0
	b = B - 32
	m.G0 = b
	i = 16
	j = l0 + i
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	D = m.G0
	k = D - i
	m.G0 = k
	c = Fn506(m, C)
	a = m.M
	if c != 0 {
		goto e
	}
	g = -1
a:
	m.G0 = k + 16
	switch g + 1 {
	case 0:
		goto f
	default:
	case 2:
		goto g
	}
h:
	U = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	Q = m.G0
	e = Q - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = b
	z = e + 12
	Fn2993(m, z)
	a = m.M
	R = Fn3064(m, z, 17038698, b)
	a = m.M
	if -1 < R {
		goto i
	}
	Fn2997(m, e+12)
	a = m.M
	A = 0
j:
	m.G0 = e + 48
	h = A
c:
	m.G0 = b + 32
	return h
f:
	w = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if x == w {
		y = w
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = O
k:
	if y != 0 {
		h = 0
		goto c
	}
	goto h
g:
	T = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = T
	t = b + 16
	J = m.G0
	d = J - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = t
	u = d + 12
	Fn2993(m, u)
	a = m.M
	K = Fn3064(m, u, 17038684, t)
	a = m.M
	if -1 < K {
		goto l
	}
	Fn2997(m, d+12)
	a = m.M
	v = 0
m:
	m.G0 = d + 48
	h = v
	goto c
e:
	l = Fn1655(m, c)
	a = m.M
	if l != -1 {
		f = l
		goto d
	}
	E = 0
	n = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if o == E {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if p == 0 {
		goto b
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = Fn4117(m, p, G)
	a = m.M
	if H == F {
		goto b
	}
	Fn4108(m, n)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if I&3 == 2 {
		goto n
	}
	q = 2147483647
o:
	f = q
d:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		g = f
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		g = f
		goto a
	}
	Fn2143(m, c)
	a = m.M
	g = f
	goto a
b:
	f = -1
	goto d
n:
	q = -2147483648
	goto o
l:
	L = Fn3010(m, d+12)
	a = m.M
	v = L
	goto m
i:
	S = Fn3010(m, e+12)
	a = m.M
	A = S
	goto j
}
func Fn2437(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, w, g, h, i, j, x, y, k, z, A, b, l, n int32
	var B, o, p, d, q, C, r, D, s, E, F, t, G, H, u, v int32
	e = 0
	f = -4
	c = l0 + f
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	k = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == e {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(B+84)))
	p = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		q = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = C & q
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		D = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		s = d + 4
		E = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = E&3 | r
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		t = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	u = H + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2374(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn2451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, x, g, h, y, z, A, i, B, aj, C, j, k, D, E, F int32
	var l, n, G, H, I, o, J, ak, K, p, q, al, L, am, N, b int32
	var O, an, P, ao, ap, aq, Q, ar, as, r, R, at, s, au, S, c int32
	var T, av, U, aw, ax, ay, V, az, aA, t, W, aB, u, d, X, e int32
	var aC, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, aD, ai, v, w int32
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20214736 {
		goto a
	}
	if f == 20215312 {
		goto a
	}
	x = 20214736
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto n
	}
	h = f
o:
	if h != x {
		goto p
	}
	k = 1
e:
	if k != 0 {
		goto a
	}
	D = l1 + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = 20215312
	l = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if l != 0 {
		goto q
	}
	n = E
r:
	if n != F {
		goto s
	}
	q = 1
f:
	if q == 0 {
		goto t
	}
a:
	al = Fn2475(m, l0, l1)
	a = m.M
	return al
t:
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if L != 20191392 {
		goto u
	}
	am = m.G0
	N = 16
	b = am - N
	m.G0 = b
	O = 8
	an = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if (an+P)*5 < ao*3 {
		goto v
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aq = Fn2436(m, l0, (ap+P)<<1)
	a = m.M
	if aq != 0 {
		s = -1
		goto g
	}
v:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
w:
	ar = Fn1784(m, l1, b+12, b+8, b+4, b)
	a = m.M
	if ar == 0 {
		s = Q
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
x:
	at = Fn2435(m, l0, r, as)
	a = m.M
	if at == 0 {
		goto w
	}
	s = -1
g:
	m.G0 = b + 16
	return s
b:
	k = j
	goto e
n:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if A < 1 {
		j = z
		goto b
	}
	i = g + 16
	B = A
y:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == x {
		goto z
	}
	C = B + -1
	if C == 0 {
		j = z
		goto b
	}
	i = i + 4
	B = C
	goto y
A:
	j = 0
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if y != 0 {
		h = y
		goto o
	}
	goto A
z:
	k = 1
	goto e
c:
	q = p
	goto f
q:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if I < 1 {
		p = H
		goto c
	}
	o = l + 16
	J = I
B:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if ak == F {
		goto C
	}
	K = J + -1
	if K == 0 {
		p = H
		goto c
	}
	o = o + 4
	J = K
	goto B
D:
	p = 0
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if G != 0 {
		n = G
		goto r
	}
	goto D
C:
	q = 1
	goto f
u:
	if L != 20194384 {
		goto E
	}
	au = m.G0
	S = 16
	c = au - S
	m.G0 = c
	T = 8
	av = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	if (av+U)*5 < aw*3 {
		goto F
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ay = Fn2436(m, l0, (ax+U)<<1)
	a = m.M
	if ay != 0 {
		u = -1
		goto h
	}
F:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
G:
	az = Fn1784(m, l1, c+12, c+8, c+4, c)
	a = m.M
	if az == 0 {
		u = V
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < W {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = W + 1
H:
	aB = Fn2435(m, l0, t, aA)
	a = m.M
	if aB == 0 {
		goto G
	}
	u = -1
h:
	m.G0 = c + 16
	return u
E:
	d = Fn570(m, l1)
	a = m.M
	if d != 0 {
		goto I
	}
	w = -1
i:
	return w
I:
	X = Fn571(m, d)
	a = m.M
	if X == 0 {
		goto j
	}
	e = X
J:
	aC = Fn2469(m, l0, e)
	a = m.M
	if aC == 0 {
		goto K
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto k
	}
	Fn2143(m, d)
	a = m.M
k:
	aa = -1
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		v = aa
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		v = aa
		goto d
	}
	Fn2143(m, e)
	a = m.M
	w = -1
	goto i
d:
	w = v
	goto i
j:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto l
	}
	Fn2143(m, d)
	a = m.M
l:
	aD = Fn4116(m)
	a = m.M
	if aD != 0 {
		goto L
	}
	ai = 0
M:
	v = ai
	goto d
K:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	Fn2143(m, e)
	a = m.M
m:
	af = Fn571(m, d)
	a = m.M
	if af != 0 {
		e = af
		goto J
	}
	goto j
L:
	ai = -1
	goto M
}
func Fn2452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, x, g, h, y, z, A, i, B, aj, C, j, k, D, E, F int32
	var l, n, G, H, I, o, J, ak, K, p, q, al, L, am, N, b int32
	var O, an, P, ao, ap, aq, Q, ar, as, r, R, at, s, au, S, c int32
	var T, av, U, aw, ax, ay, V, az, aA, t, W, aB, u, d, X, e int32
	var aC, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, aD, ai, v, w int32
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20214736 {
		goto a
	}
	if f == 20215312 {
		goto a
	}
	x = 20214736
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto n
	}
	h = f
o:
	if h != x {
		goto p
	}
	k = 1
e:
	if k != 0 {
		goto a
	}
	D = l1 + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = 20215312
	l = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if l != 0 {
		goto q
	}
	n = E
r:
	if n != F {
		goto s
	}
	q = 1
f:
	if q == 0 {
		goto t
	}
a:
	if l0 != l1 {
		goto u
	}
	return 0
t:
	L = *(*int32)(unsafe.Add(a, uint32(D)))
	if L != 20191392 {
		goto v
	}
	am = m.G0
	N = 16
	b = am - N
	m.G0 = b
	O = 8
	an = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	ao = *(*int32)(unsafe.Add(a, uint32(l0+N)))
	if (an+P)*5 < ao*3 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	aq = Fn2436(m, l0, (ap+P)<<1)
	a = m.M
	if aq != 0 {
		s = -1
		goto g
	}
w:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
x:
	ar = Fn1784(m, l1, b+12, b+8, b+4, b)
	a = m.M
	if ar == 0 {
		s = Q
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < R {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = R + 1
y:
	at = Fn2435(m, l0, r, as)
	a = m.M
	if at == 0 {
		goto x
	}
	s = -1
g:
	m.G0 = b + 16
	return s
b:
	k = j
	goto e
n:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if A < 1 {
		j = z
		goto b
	}
	i = g + 16
	B = A
z:
	aj = *(*int32)(unsafe.Add(a, uint32(i)))
	if aj == x {
		goto A
	}
	C = B + -1
	if C == 0 {
		j = z
		goto b
	}
	i = i + 4
	B = C
	goto z
B:
	j = 0
	goto b
p:
	y = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if y != 0 {
		h = y
		goto o
	}
	goto B
A:
	k = 1
	goto e
c:
	q = p
	goto f
q:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if I < 1 {
		p = H
		goto c
	}
	o = l + 16
	J = I
C:
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	if ak == F {
		goto D
	}
	K = J + -1
	if K == 0 {
		p = H
		goto c
	}
	o = o + 4
	J = K
	goto C
E:
	p = 0
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if G != 0 {
		n = G
		goto r
	}
	goto E
D:
	q = 1
	goto f
u:
	al = Fn2475(m, l0, l1)
	a = m.M
	return al
v:
	if L != 20194384 {
		goto F
	}
	au = m.G0
	S = 16
	c = au - S
	m.G0 = c
	T = 8
	av = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	U = *(*int32)(unsafe.Add(a, uint32(l1+T)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	if (av+U)*5 < aw*3 {
		goto G
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ay = Fn2436(m, l0, (ax+U)<<1)
	a = m.M
	if ay != 0 {
		u = -1
		goto h
	}
G:
	V = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
H:
	az = Fn1784(m, l1, c+12, c+8, c+4, c)
	a = m.M
	if az == 0 {
		u = V
		goto h
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < W {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = W + 1
I:
	aB = Fn2435(m, l0, t, aA)
	a = m.M
	if aB == 0 {
		goto H
	}
	u = -1
h:
	m.G0 = c + 16
	return u
F:
	d = Fn570(m, l1)
	a = m.M
	if d != 0 {
		goto J
	}
	w = -1
i:
	return w
J:
	X = Fn571(m, d)
	a = m.M
	if X == 0 {
		goto j
	}
	e = X
K:
	aC = Fn2469(m, l0, e)
	a = m.M
	if aC == 0 {
		goto L
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		goto k
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		goto k
	}
	Fn2143(m, d)
	a = m.M
k:
	aa = -1
	ab = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ab {
		v = aa
		goto d
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ac
	if ac != 0 {
		v = aa
		goto d
	}
	Fn2143(m, e)
	a = m.M
	w = -1
	goto i
d:
	w = v
	goto i
j:
	ag = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ag {
		goto l
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ah
	if ah != 0 {
		goto l
	}
	Fn2143(m, d)
	a = m.M
l:
	aD = Fn4116(m)
	a = m.M
	if aD != 0 {
		goto M
	}
	ai = 0
N:
	v = ai
	goto d
L:
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ad {
		goto m
	}
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ae
	if ae != 0 {
		goto m
	}
	Fn2143(m, e)
	a = m.M
m:
	af = Fn571(m, d)
	a = m.M
	if af != 0 {
		e = af
		goto K
	}
	goto j
M:
	ai = -1
	goto N
}
func Fn2482(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, y, d, e, z, A, B, f, C, Z, D, g, h, E, F, i int32
	var j, G, H, I, k, J, aa, K, l, n, c, L, o, p, N, O int32
	var P, q, Q, ab, R, r, s, S, T, t, u, U, V, W, v, X int32
	var ac, Y, w, x, ad int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 20214736 {
		goto b
	}
	if b == 20215312 {
		goto b
	}
	y = 20214736
	d = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if d != 0 {
		goto k
	}
	e = b
l:
	if e != y {
		goto m
	}
	h = 1
g:
	if h != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = 20215312
	i = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if i != 0 {
		goto n
	}
	j = E
o:
	if j != F {
		goto p
	}
	n = 1
h:
	if n == 0 {
		return 20200580
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20214736 {
		goto a
	}
	if c == 20215312 {
		goto a
	}
	L = 20214736
	o = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if o != 0 {
		goto q
	}
	p = c
r:
	if p != L {
		goto s
	}
	s = 1
i:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = 20215312
	t = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if t != 0 {
		goto t
	}
	u = S
u:
	if u != T {
		goto v
	}
	x = 1
j:
	if x != 0 {
		goto a
	}
	return 20200580
c:
	h = g
	goto g
k:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if B < 1 {
		g = A
		goto c
	}
	f = d + 16
	C = B
w:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z == y {
		goto x
	}
	D = C + -1
	if D == 0 {
		g = A
		goto c
	}
	f = f + 4
	C = D
	goto w
y:
	g = 0
	goto c
m:
	z = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if z != 0 {
		e = z
		goto l
	}
	goto y
x:
	h = 1
	goto g
d:
	n = l
	goto h
n:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if I < 1 {
		l = H
		goto d
	}
	k = i + 16
	J = I
z:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa == F {
		goto A
	}
	K = J + -1
	if K == 0 {
		l = H
		goto d
	}
	k = k + 4
	J = K
	goto z
B:
	l = 0
	goto d
p:
	G = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if G != 0 {
		j = G
		goto o
	}
	goto B
A:
	n = 1
	goto h
a:
	ad = Fn2483(m, l0, l1)
	a = m.M
	return ad
e:
	s = r
	goto i
q:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if P < 1 {
		r = O
		goto e
	}
	q = o + 16
	Q = P
C:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if ab == L {
		goto D
	}
	R = Q + -1
	if R == 0 {
		r = O
		goto e
	}
	q = q + 4
	Q = R
	goto C
E:
	r = 0
	goto e
s:
	N = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if N != 0 {
		p = N
		goto r
	}
	goto E
D:
	s = 1
	goto i
f:
	x = w
	goto j
t:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if W < 1 {
		w = V
		goto f
	}
	v = t + 16
	X = W
F:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == T {
		goto G
	}
	Y = X + -1
	if Y == 0 {
		w = V
		goto f
	}
	v = v + 4
	X = Y
	goto F
H:
	w = 0
	goto f
v:
	U = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if U != 0 {
		u = U
		goto u
	}
	goto H
G:
	x = 1
	goto j
}
func Fn2484(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, y, d, e, z, A, B, f, C, Z, D, g, h, E, F, i int32
	var j, G, H, I, k, J, aa, K, l, n, c, L, o, p, N, O int32
	var P, q, Q, ab, R, r, s, S, T, t, u, U, V, W, v, X int32
	var ac, Y, w, x, ad int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 20214736 {
		goto b
	}
	if b == 20215312 {
		goto b
	}
	y = 20214736
	d = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if d != 0 {
		goto k
	}
	e = b
l:
	if e != y {
		goto m
	}
	h = 1
g:
	if h != 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = 20215312
	i = *(*int32)(unsafe.Add(a, uint32(E+172)))
	if i != 0 {
		goto n
	}
	j = E
o:
	if j != F {
		goto p
	}
	n = 1
h:
	if n == 0 {
		return 20200580
	}
b:
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20214736 {
		goto a
	}
	if c == 20215312 {
		goto a
	}
	L = 20214736
	o = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if o != 0 {
		goto q
	}
	p = c
r:
	if p != L {
		goto s
	}
	s = 1
i:
	if s != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	T = 20215312
	t = *(*int32)(unsafe.Add(a, uint32(S+172)))
	if t != 0 {
		goto t
	}
	u = S
u:
	if u != T {
		goto v
	}
	x = 1
j:
	if x != 0 {
		goto a
	}
	return 20200580
c:
	h = g
	goto g
k:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if B < 1 {
		g = A
		goto c
	}
	f = d + 16
	C = B
w:
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	if Z == y {
		goto x
	}
	D = C + -1
	if D == 0 {
		g = A
		goto c
	}
	f = f + 4
	C = D
	goto w
y:
	g = 0
	goto c
m:
	z = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if z != 0 {
		e = z
		goto l
	}
	goto y
x:
	h = 1
	goto g
d:
	n = l
	goto h
n:
	H = 0
	I = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if I < 1 {
		l = H
		goto d
	}
	k = i + 16
	J = I
z:
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	if aa == F {
		goto A
	}
	K = J + -1
	if K == 0 {
		l = H
		goto d
	}
	k = k + 4
	J = K
	goto z
B:
	l = 0
	goto d
p:
	G = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if G != 0 {
		j = G
		goto o
	}
	goto B
A:
	n = 1
	goto h
a:
	ad = Fn2485(m, l0, l1)
	a = m.M
	return ad
e:
	s = r
	goto i
q:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if P < 1 {
		r = O
		goto e
	}
	q = o + 16
	Q = P
C:
	ab = *(*int32)(unsafe.Add(a, uint32(q)))
	if ab == L {
		goto D
	}
	R = Q + -1
	if R == 0 {
		r = O
		goto e
	}
	q = q + 4
	Q = R
	goto C
E:
	r = 0
	goto e
s:
	N = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if N != 0 {
		p = N
		goto r
	}
	goto E
D:
	s = 1
	goto i
f:
	x = w
	goto j
t:
	V = 0
	W = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if W < 1 {
		w = V
		goto f
	}
	v = t + 16
	X = W
F:
	ac = *(*int32)(unsafe.Add(a, uint32(v)))
	if ac == T {
		goto G
	}
	Y = X + -1
	if Y == 0 {
		w = V
		goto f
	}
	v = v + 4
	X = Y
	goto F
H:
	w = 0
	goto f
v:
	U = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if U != 0 {
		u = U
		goto u
	}
	goto H
G:
	x = 1
	goto j
}
func Fn2507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, l, D, n, f, g, b, h, E, o, p, q, r, s, t, i int32
	var u, F, v, G, e, w, x, d, j, y, H, k, z, A, B, C int32
	if l2 != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 20214736 {
		f = c
		goto b
	}
	if c == 20215312 {
		f = c
		goto b
	}
	l = 20214736
	D = Fn2626(m, c, l)
	a = m.M
	if D != 0 {
		goto g
	}
	n = 20215312
h:
	f = n
b:
	g = 0
	b = Fn2623(m, f, g)
	a = m.M
	if b == g {
		e = g
		goto a
	}
	h = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = h
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	E = Fn2475(m, b, l0)
	a = m.M
	if -1 < E {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = h
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		e = h
		goto a
	}
	Fn2143(m, b)
	a = m.M
	w = 0
j:
	return w
f:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
k:
	if 1 <= l2 {
		goto l
	}
	return l0
g:
	n = l
	goto h
a:
	w = e
	goto j
i:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	i = b + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = i
	u = b + -4
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | F&3
	v = q + 3824
	G = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	e = b
	goto a
l:
	d = l0
	j = l1
	y = l2
m:
	H = *(*int32)(unsafe.Add(a, uint32(j)))
	k = Fn2483(m, d, H)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	if k == 0 {
		goto d
	}
	B = y + -1
	if B == 0 {
		C = k
		goto e
	}
	d = k
	j = j + 4
	y = B
	goto m
e:
	return C
d:
	C = 0
	goto e
	goto d
}
func Fn2531(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, o, g, h, p, i, j, q, k, c, d, e, l, n, b int32
	f = -1
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = Fn2164(m, o)
	a = m.M
	if g == f {
		b = f
	} else {
		h = -1
		p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		i = Fn2164(m, p)
		a = m.M
		if i == h {
			b = h
		} else {
			j = -1
			q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
			k = Fn2164(m, q)
			a = m.M
			if k == j {
				b = j
			} else {
				c = -2048144777
				d = 13
				e = -1640531535
				l = base.I32_rotl(k*c+base.I32_rotl(i*c+base.I32_rotl(g*c+374761393, d)*e, d)*e, d) * e
				if l == -1 {
					n = 1546275796
				} else {
					n = l
				}
				b = n
			}
		}
	}
	return b
}
func Fn2545(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, e, n, f, o, p, g, c, h, i, j, k, d int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b+85))))
	if l&2 == 0 {
		f = b
		goto b
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, b, l2)
	a = m.M
	if e != 0 {
		d = e
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = n
b:
	o = *(*int32)(unsafe.Add(a, uint32(f+16)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = int32(uint32(o+-16)>>2) + p
	if g < 1 {
		goto c
	}
	c = l0 + 16
	h = g
d:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto e
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		d = j
		goto a
	}
e:
	k = h + -1
	if k != 0 {
		c = c + 4
		h = k
		goto d
	}
c:
	d = 0
a:
	return d
}
func Fn2555(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, d, k, b, l, n, e, g, h, o, p, c, i int32
	f = l0 + 16
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	if j == 0 {
		goto c
	}
	d = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn571(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	if b == d {
		i = d
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l == 0 {
		goto d
	}
	return b
b:
	return i
a:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 1
	i = c
	goto b
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = Fn571(m, o)
	a = m.M
	c = p
	goto a
d:
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = Fn571(m, n)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
		c = e
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	if h != 0 {
		c = e
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = e
	goto a
}
func Fn2593(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, g, h, f, l, c, i, d, j, k, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
		return 0
	}
	g = 8
	h = l0 + g
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(b+g)))
	if l <= f {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = f + 1
	c = *(*int32)(unsafe.Add(a, uint32(b+f<<2+16)))
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = i + 1
	return c
a:
	return e
b:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = d
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		e = d
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		e = d
		goto a
	}
	Fn2143(m, b)
	a = m.M
	e = d
	goto a
}
func Fn2667(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, h, o, i, p, c, d, y, z, f, q, l, A, B, C, D int32
	var E, e, F, G, H, I, n, r, s, t, g, j, u, b, v, w int32
	var k int32
	_ = D
	x = m.G0
	h = x - 16
	m.G0 = h
	o = 12
	i = h + o
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	d = p + (c^int32(uint32(l1)>>3))&4095*o
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42])))
	if y != c {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if z != l1 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43])))
	if f != 0 {
		goto i
	}
	l = 1
f:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
g:
	g = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if g == 1 {
		goto c
	}
	if g&1 == 0 {
		goto j
	}
	j = g & -2
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		b = j
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
	b = j
h:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		k = b
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		k = b
		goto d
	}
	Fn2143(m, b)
	a = m.M
	k = b
d:
	m.G0 = h + 16
	return k
e:
	if c != 0 {
		e = c
		goto b
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(l0+206))))
	if 999 < uint32(A) {
		e = c
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B != 20226624 {
		e = c
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < C {
		e = c
		goto b
	}
	D = Fn2616(m, p, l0)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	e = E
b:
	F = Fn2631(m, l0, l1, i)
	a = m.M
	if -1 < F {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto g
i:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if !(q < 1073741824) {
		l = f | 1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = q + 1
	l = f
	goto f
k:
	if e == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if G != 20226624 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 100 < H {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[43]))) = I & -2
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < r {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = r + 1
l:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[42]))) = e
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44]))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	if t != 0 {
		goto a
	}
	Fn2143(m, n)
	a = m.M
a:
	goto g
c:
	k = 0
	goto d
j:
	if g != 0 {
		b = g
		goto h
	}
	goto c
	goto c
}
func Fn2694(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, r, h, k, W, c, l, X, Y, Z, s, t, i, d, aa, u int32
	var v, ab, w, ac, x, y, ad, z, A, B, ae, af, b, n, ag, C int32
	var ah, D, E, F, ai, aj, ak, G, H, j, I, J, o, al, f, am int32
	var K, L, e, an, N, O, ao, P, ap, Q, R, aq, S, p, T, U int32
	var ar, g, q int32
	_, _, _, _ = ad, ae, aj, aq
	V = m.G0
	r = 16
	h = V - r
	m.G0 = h
	k = 20278728
	W = m.G0
	c = W - r
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20194384 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if X&536870912 != 0 {
		goto c
	}
	Y = Fn2626(m, l, 20194384)
	a = m.M
	if Y != 0 {
		goto c
	}
	Fn4146(m, 16961811, 2624)
	a = m.M
	b = 0
a:
	m.G0 = c + 16
	if b != 0 {
		goto i
	}
	n = 0
	ag = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if C == n {
		D = n
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ah
j:
	if D != 0 {
		goto k
	}
	E = n
l:
	q = E
e:
	m.G0 = h + 16
	return q
i:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if F == 20156808 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = F
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	aj = Fn4102(m, ai, 16980898, h)
	a = m.M
	q = -1
	goto e
c:
	Z = *(*int32)(unsafe.Add(a, _consts[45]))
	if Z != 20226624 {
		goto n
	}
	s = *(*int32)(unsafe.Add(a, _consts[46]))
	if s != -1 {
		B = s
		goto f
	}
n:
	t = Fn2164(m, k)
	a = m.M
	if t != -1 {
		B = t
		goto f
	}
	i = 0
	d = Fn4124(m)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(d+4)))
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	if aa == u {
		goto o
	}
	Fn4104(m, d)
	a = m.M
	b = i
	goto a
f:
	ae = Fn1780(m, l0, k, B, c+12)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = af
	goto a
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v != 20194384 {
		goto p
	}
	x = 17038132
	y = u
q:
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	ad = Fn4102(m, y, x, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		b = i
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		b = i
		goto a
	}
	Fn2143(m, d)
	a = m.M
	b = i
	goto a
p:
	ab = Fn2626(m, v, 20194384)
	a = m.M
	if ab != 0 {
		goto r
	}
	w = 17038173
s:
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	x = w
	y = ac
	goto q
r:
	w = 17038132
	goto s
k:
	E = -1
	goto l
m:
	ak = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ak == 20156808 {
		goto t
	}
	Fn4146(m, 16961921, 69)
	a = m.M
u:
	o = 20278728
	al = m.G0
	f = al - 16
	m.G0 = f
	am = *(*int32)(unsafe.Add(a, _consts[45]))
	if am != 20226624 {
		goto v
	}
	K = *(*int32)(unsafe.Add(a, _consts[46]))
	if K != -1 {
		U = K
		goto g
	}
v:
	L = Fn2164(m, o)
	a = m.M
	if L != -1 {
		U = L
		goto g
	}
	e = Fn4124(m)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(e+4)))
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	if an == N {
		goto w
	}
	Fn4104(m, e)
	a = m.M
	g = -1
b:
	m.G0 = f + 16
	q = g >> 31
	goto e
t:
	if l0 == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < G {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = G + 1
h:
	H = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = l0
	if j == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < I {
		goto d
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	if J != 0 {
		goto d
	}
	Fn2143(m, j)
	a = m.M
d:
	goto u
g:
	ar = Fn1812(m, l0, o, U)
	a = m.M
	g = ar
	goto b
w:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if O != 20194384 {
		goto x
	}
	Q = 17038132
	R = N
y:
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = e
	aq = Fn4102(m, R, Q, f)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		g = -1
		goto b
	}
	p = -1
	T = S + p
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		g = p
		goto b
	}
	Fn2143(m, e)
	a = m.M
	g = p
	goto b
x:
	ao = Fn2626(m, O, 20194384)
	a = m.M
	if ao != 0 {
		goto z
	}
	P = 17038173
A:
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	Q = P
	R = ap
	goto y
z:
	P = 17038132
	goto A
}
func Fn2736(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, b, l, c, h, n, o, p, q, r, d, s, e, i, t int32
	var u, v, w, x, y, j, z, A, B, g int32
	_ = r
	f = 0
	k = m.G0
	b = k - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = f
	if l2 == f {
		goto b
	}
	l = m.G0
	c = l - 16
	m.G0 = c
	h = 1
	if l2 == 0 {
		d = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if n == 20191392 {
		goto d
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	d = 0
a:
	m.G0 = c + 16
	if d != 0 {
		goto b
	}
	g = -1
c:
	m.G0 = b + 32
	return g
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = 20218436
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 28
	s = m.G0
	e = s - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	i = 4
	t = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&i != 0 {
		goto e
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, w, 16925506)
	a = m.M
	j = v
f:
	m.G0 = e + 16
	if j != 0 {
		goto g
	}
	g = -1
	goto c
d:
	o = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if o == 0 {
		d = h
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16868781
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn4102(m, q, 16806929, c)
	a = m.M
	d = p
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	A = *(*int32)(unsafe.Add(a, uint32(b)+24))
	B = Fn2737(m, l0, z, A)
	a = m.M
	g = B
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = Fn4229(m, l1, l1+16, x, 16868776, e+12, 0)
	a = m.M
	j = y
	goto f
}
func Fn2779(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, d, k, h, w, l, x, n, o, e, p, y, f, i, q, z int32
	var A, B, c, C, D, E, F, G, H, I, j, r, s, b, t, u int32
	var g int32
	_ = H
	v = m.G0
	d = v - 16
	m.G0 = d
	k = Fn4352(m, 20288508)
	a = m.M
	if k != 0 {
		e = k
		goto c
	}
	h = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if l == h {
		n = h
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = x
d:
	if n != 0 {
		g = h
		goto b
	}
	o = Fn4395(m, 20288508)
	a = m.M
	if o == 0 {
		g = h
		goto b
	}
	e = o
c:
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	y = m.G0
	f = y - 16
	m.G0 = f
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if e == p {
		goto e
	}
	c = Fn2165(m, e, 16785365)
	a = m.M
	if c != 0 {
		goto f
	}
	b = 0
a:
	m.G0 = f + 16
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		g = b
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		g = b
		goto b
	}
	Fn2143(m, e)
	a = m.M
	g = b
b:
	m.G0 = d + 16
	return g
e:
	q = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if q == 0 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if z != 0 {
		b = 0
		goto a
	}
g:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4114(m, i, B, 16921545)
	a = m.M
	b = A
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = d
	C = Fn2183(m, c)
	a = m.M
	if C != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = Fn4107(m, i, G, 16928891, f)
	a = m.M
	j = F
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		b = j
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		b = j
		goto a
	}
	Fn2143(m, c)
	a = m.M
	b = j
	goto a
h:
	I = Fn867(m, i, c, 16899295, d)
	a = m.M
	j = I
	goto i
}
func Fn2782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, e, c, h, i, j, b, k, l, n, f, o, p, q, r, s int32
	var t, u, v, d int32
	_, _ = o, u
	g = m.G0
	e = 16
	c = g - e
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&e != 0 {
		p = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if p < 1 {
			v = Fn2151(m, l0)
			a = m.M
			d = v
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			r = *(*int32)(unsafe.Add(a, uint32(q+12)))
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			s = 0
			t = *(*int32)(unsafe.Add(a, _consts[5]))
			u = Fn4102(m, t, 16965635, c)
			a = m.M
			d = s
		}
	} else {
		j = m.G0
		b = j - 16
		m.G0 = b
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		if l1 != 20199788 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			n = *(*int32)(unsafe.Add(a, uint32(l+12)))
			f = n
		} else {
			f = 16921210
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16861008
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(b))) = 16965716
		o = Fn4102(m, k, 16849158, b)
		a = m.M
		m.G0 = b + 16
		d = 0
	}
	m.G0 = c + 16
	return d
}
func Fn2792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, d, e, j, k, l, c int32
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 20217248 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 0 {
			l = m.T0[l2].(func(*base.Module, int32) int32)(m, l0)
			a = m.M
			c = l
		} else {
			e = 0
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16860558
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			j = *(*int32)(unsafe.Add(a, _consts[5]))
			k = Fn4102(m, j, 16939027, b)
			a = m.M
			c = e
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, i, 16925457)
		a = m.M
		c = h
	}
	m.G0 = b + 16
	return c
}
func Fn2907(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, f, k, b, g, e, h, i, j, d int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
	return c
a:
	return d
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn848(m, k)
	a = m.M
	if b == 0 {
		return 0
	}
	g = l0 + 24
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
c:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	if e == 0 {
		d = b
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		d = b
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		d = b
		goto a
	}
	Fn2143(m, e)
	a = m.M
	d = b
	goto a
}
func Fn2923(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, f, n, o, g, h, p, q, c, i, r, s, j int32
	var e int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+38))))
	if l != 1 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+36))))
		if n != 0 {
			h = 43
		} else {
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+37))))
			if o != 0 {
				g = 45
			} else {
				g = 126
			}
			h = g
		}
		p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		q = m.G0
		c = q - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		i = c + 12
		Fn2993(m, i)
		a = m.M
		r = Fn3064(m, i, 16971396, b)
		a = m.M
		if -1 < r {
			s = Fn3010(m, c+12)
			a = m.M
			j = s
		} else {
			Fn2997(m, c+12)
			a = m.M
			j = 0
		}
		m.G0 = c + 48
		e = j
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
			e = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
			e = d
		}
	}
	m.G0 = b + 16
	return e
}
func Fn2935(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, f, n, o, g, h, p, q, c, i, r, s, j int32
	var e int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+26))))
	if l != 1 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
		if n != 0 {
			h = 43
		} else {
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+25))))
			if o != 0 {
				g = 45
			} else {
				g = 126
			}
			h = g
		}
		p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		q = m.G0
		c = q - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		i = c + 12
		Fn2993(m, i)
		a = m.M
		r = Fn3064(m, i, 16971396, b)
		a = m.M
		if -1 < r {
			s = Fn3010(m, c+12)
			a = m.M
			j = s
		} else {
			Fn2997(m, c+12)
			a = m.M
			j = 0
		}
		m.G0 = c + 48
		e = j
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
			e = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
			e = d
		}
	}
	m.G0 = b + 16
	return e
}
func Fn2949(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, d, f, n, o, g, h, p, q, c, i, r, s, j int32
	var e int32
	k = m.G0
	b = k - 16
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+26))))
	if l != 1 {
		n = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
		if n != 0 {
			h = 43
		} else {
			o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+25))))
			if o != 0 {
				g = 45
			} else {
				g = 126
			}
			h = g
		}
		p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		q = m.G0
		c = q - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		i = c + 12
		Fn2993(m, i)
		a = m.M
		r = Fn3064(m, i, 16971396, b)
		a = m.M
		if -1 < r {
			s = Fn3010(m, c+12)
			a = m.M
			j = s
		} else {
			Fn2997(m, c+12)
			a = m.M
			j = 0
		}
		m.G0 = c + 48
		e = j
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		f = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < f {
			e = d
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = f + 1
			e = d
		}
	}
	m.G0 = b + 16
	return e
}
func Fn2955(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, t, c, d, g, h, u, v, i, j, b, k, w, l, n, o int32
	var p, q, e, r, x, s, y int32
	f = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[47])))
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d&4 == f {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c+444)))
		u = *(*int32)(unsafe.Add(a, uint32(h+16)))
		v = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = u + v
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4220(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != f))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = c
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
		}
		Fn2196(m, b)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
		if w&4 == 0 {
		} else {
			Fn1892(m, b, c)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
		}
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
		p = o + 4
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		e = b + -8
		*(*int32)(unsafe.Add(a, uint32(q))) = e
		r = b + -4
		x = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = q | x&3
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
		s = n + 3824
		y = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
		*(*int32)(unsafe.Add(a, uint32(e))) = o
		*(*int32)(unsafe.Add(a, uint32(p))) = e
	}
	return b
}
func Fn2956(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, t, c, d, g, h, u, v, i, j, b, k, w, l, n, o int32
	var p, q, e, r, x, s, y int32
	f = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[48])))
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d&4 == f {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c+444)))
		u = *(*int32)(unsafe.Add(a, uint32(h+16)))
		v = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = u + v
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4220(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != f))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = c
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
		}
		Fn2196(m, b)
		a = m.M
		w = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
		if w&4 == 0 {
		} else {
			Fn1892(m, b, c)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
		}
		n = *(*int32)(unsafe.Add(a, _consts[8]))
		o = *(*int32)(unsafe.Add(a, uint32(n+3836)))
		p = o + 4
		q = *(*int32)(unsafe.Add(a, uint32(p)))
		e = b + -8
		*(*int32)(unsafe.Add(a, uint32(q))) = e
		r = b + -4
		x = *(*int32)(unsafe.Add(a, uint32(r)))
		*(*int32)(unsafe.Add(a, uint32(r))) = q | x&3
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
		s = n + 3824
		y = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = y + 1
		*(*int32)(unsafe.Add(a, uint32(e))) = o
		*(*int32)(unsafe.Add(a, uint32(p))) = e
	}
	return b
}
func Fn2990(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, h, i, e, j, k, l, f, n, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = b & 32
	switch int32(uint32(b)>>2)&7 + -1 {
	case 0:
		if c == 0 {
			h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			return i
		}
		if b&64 != 0 {
			d = 20
		} else {
			d = 28
		}
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
		return g
	case 1:
		if c == 0 {
			k = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			l = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
			return l
		}
		if b&64 != 0 {
			e = 20
		} else {
			e = 28
		}
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l0+e))))
		return j
	default:
		if c == 0 {
			o = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			return p
		}
		if b&64 != 0 {
			f = 20
		} else {
			f = 28
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		return n
	}
}
func Fn3037(m *base.Module) int32 {
	b := m.M
	var c, h, a, i, d, j, e, k, l, f, n, g, o, p int32
	c = 0
	h = m.G0
	a = h - 16
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, _consts[8]))
	d = *(*int32)(unsafe.Add(b, uint32(i)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	j = Fn1784(m, d, a+4, a+12, a+8, c)
	b = m.M
	if j == 0 {
		g = c
	} else {
		e = 0
		for {
			k = *(*int32)(unsafe.Add(b, uint32(a)+12))
			l = *(*int32)(unsafe.Add(b, uint32(k+16)))
			f = e + base.B2i32(l&3 == 2)
			n = Fn1784(m, d, a+4, a+12, a+8, 0)
			b = m.M
			if n != 0 {
				e = f
				continue
			}
			break
			break
		}
		g = f
	}
	o = *(*int32)(unsafe.Add(b, _consts[50]))
	p = *(*int32)(unsafe.Add(b, uint32(o)))
	m.G0 = a + 16
	return p + g
}
func Fn3038(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, E, b, F, G, H, c, aj, d, e, I, f, J, K, L, g int32
	var ak, h, i, N, j, O, P, Q, k, al, l, n, R, o, S, T int32
	var U, p, am, q, r, V, s, W, X, Y, t, an, u, v, Z, w int32
	var aa, ab, ac, x, ao, y, z, ad, A, ae, af, ag, B, ap, C, D int32
	var aq, ah int32
	ai = 1
	if l0 == 0 {
		ah = ai
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b == 0 {
		d = E
		e = b
		goto b
	}
	if b != E&255 {
		d = E
		e = b
		goto b
	}
	F = l0 + 1
	G = 16798101
i:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if c == 0 {
		d = H
		e = c
		goto b
	}
	aj = 1
	if c == H&255 {
		F = F + aj
		G = G + aj
		goto i
	}
	d = H
	e = c
b:
	if e-d&255 == 0 {
		ah = ai
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if f == 0 {
		h = I
		i = f
		goto c
	}
	if f != I&255 {
		h = I
		i = f
		goto c
	}
	J = l0 + 1
	K = 16919916
j:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if g == 0 {
		h = L
		i = g
		goto c
	}
	ak = 1
	if g == L&255 {
		J = J + ak
		K = K + ak
		goto j
	}
	h = L
	i = g
c:
	if i-h&255 != 0 {
		goto k
	}
	return 2
a:
	return ah
k:
	N = int32(*(*uint8)(unsafe.Add(a, _consts[53])))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j == 0 {
		l = N
		n = j
		goto d
	}
	if j != N&255 {
		l = N
		n = j
		goto d
	}
	O = l0 + 1
	P = 16938036
l:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if k == 0 {
		l = Q
		n = k
		goto d
	}
	al = 1
	if k == Q&255 {
		O = O + al
		P = P + al
		goto l
	}
	l = Q
	n = k
d:
	if n-l&255 == 0 {
		return 3
	}
	R = int32(*(*uint8)(unsafe.Add(a, _consts[54])))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if o == 0 {
		q = R
		r = o
		goto e
	}
	if o != R&255 {
		q = R
		r = o
		goto e
	}
	S = l0 + 1
	T = 16917318
m:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	if p == 0 {
		q = U
		r = p
		goto e
	}
	am = 1
	if p == U&255 {
		S = S + am
		T = T + am
		goto m
	}
	q = U
	r = p
e:
	if r-q&255 == 0 {
		return 4
	}
	V = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if s == 0 {
		u = V
		v = s
		goto f
	}
	if s != V&255 {
		u = V
		v = s
		goto f
	}
	W = l0 + 1
	X = 16937997
n:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if t == 0 {
		u = Y
		v = t
		goto f
	}
	an = 1
	if t == Y&255 {
		W = W + an
		X = X + an
		goto n
	}
	u = Y
	v = t
f:
	if v-u&255 == 0 {
		return 5
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w == 0 {
		y = Z
		z = w
		goto g
	}
	if w != Z&255 {
		y = Z
		z = w
		goto g
	}
	aa = l0 + 1
	ab = 16809079
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if x == 0 {
		y = ac
		z = x
		goto g
	}
	ao = 1
	if x == ac&255 {
		aa = aa + ao
		ab = ab + ao
		goto o
	}
	y = ac
	z = x
g:
	if z-y&255 == 0 {
		return 6
	}
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if A == 0 {
		C = ad
		D = A
		goto h
	}
	if A != ad&255 {
		C = ad
		D = A
		goto h
	}
	ae = l0 + 1
	af = 16938014
p:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if B == 0 {
		C = ag
		D = B
		goto h
	}
	ap = 1
	if B == ag&255 {
		ae = ae + ap
		af = af + ap
		goto p
	}
	C = ag
	D = B
h:
	if D-C&255 != 0 {
		goto q
	}
	aq = 7
r:
	ah = aq
	goto a
q:
	aq = 8
	goto r
}
func Fn3054(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, n, o, p, c, q, h, i, r, s, b, j, k int32
	var t, l int32
	if l1 != 1 {
		if l1 != 0 {
			g = 1
			if -1 < l1 {
				if uint32(l1) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(g))%32))) {
					c = Fn2371(m, 20+g*(l1+1))
					a = m.M
					if c != 0 {
						*(*int32)(unsafe.Add(a, uint32(c+4))) = 20226624
						h = *(*int32)(unsafe.Add(a, _consts[58]))
						if 1073741823 < h {
						} else {
							*(*int32)(unsafe.Add(a, _consts[58])) = h + 1
						}
						Fn2196(m, c)
						a = m.M
						*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
						*(*int32)(unsafe.Add(a, uint32(c+8))) = l1
						i = c + 16
						r = *(*int32)(unsafe.Add(a, uint32(i)))
						*(*int32)(unsafe.Add(a, uint32(i))) = r&-256 | 4 | 64 | 32
						s = 0
						*(*uint8)(unsafe.Add(a, uint32(c+20+l1))) = uint8(s)
						b = c
					} else {
						q = Fn4136(m)
						a = m.M
						b = q
					}
				} else {
					p = Fn4136(m)
					a = m.M
					b = p
				}
			} else {
				n = 0
				o = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, o, 16786371)
				a = m.M
				b = n
			}
		} else {
			b = 20276568
		}
		if b != 0 {
			j = *(*int32)(unsafe.Add(a, uint32(b+16)))
			if j&32 == 0 {
				t = *(*int32)(unsafe.Add(a, uint32(b+28)))
				l = t
			} else {
				if j&64 != 0 {
					k = 20
				} else {
					k = 28
				}
				l = b + k
			}
			if l1 == 0 {
			} else {
				base.MemoryCopy(m, l, l0, l1)
			}
			return b
		}
		return 0
	}
	d = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	e = d & 255
	if d < 0 {
		f = e<<5 + 20302404
	} else {
		f = e*24 + 20303428
	}
	return f
}
func Fn3093(m *base.Module, l0 int32) int32 {
	a := m.M
	var ai, E, q, F, G, H, r, aj, b, c, I, s, J, K, L, t int32
	var ak, d, e, N, u, O, P, Q, v, al, f, g, R, w, S, T int32
	var U, x, am, h, i, V, y, W, X, Y, z, an, j, k, Z, A int32
	var aa, ab, ac, B, ao, l, n, ad, C, ae, af, ag, D, ap, o, p int32
	var aq, ah int32
	ai = 1
	if l0 == 0 {
		ah = ai
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[59]))
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q == 0 {
		b = E
		c = q
		goto b
	}
	if q != E {
		b = E
		c = q
		goto b
	}
	F = l0 + 4
	G = 17244908
i:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = *(*int32)(unsafe.Add(a, uint32(F)))
	if r == 0 {
		b = H
		c = r
		goto b
	}
	aj = 4
	if r == H {
		F = F + aj
		G = G + aj
		goto i
	}
	b = H
	c = r
b:
	if base.B2i32(b < c)-base.B2i32(c < b) == 0 {
		ah = ai
		goto a
	}
	I = *(*int32)(unsafe.Add(a, _consts[60]))
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		d = I
		e = s
		goto c
	}
	if s != I {
		d = I
		e = s
		goto c
	}
	J = l0 + 4
	K = 17244936
j:
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	t = *(*int32)(unsafe.Add(a, uint32(J)))
	if t == 0 {
		d = L
		e = t
		goto c
	}
	ak = 4
	if t == L {
		J = J + ak
		K = K + ak
		goto j
	}
	d = L
	e = t
c:
	if base.B2i32(d < e)-base.B2i32(e < d) != 0 {
		goto k
	}
	return 2
a:
	return ah
k:
	N = *(*int32)(unsafe.Add(a, _consts[61]))
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if u == 0 {
		f = N
		g = u
		goto d
	}
	if u != N {
		f = N
		g = u
		goto d
	}
	O = l0 + 4
	P = 17245000
l:
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	v = *(*int32)(unsafe.Add(a, uint32(O)))
	if v == 0 {
		f = Q
		g = v
		goto d
	}
	al = 4
	if v == Q {
		O = O + al
		P = P + al
		goto l
	}
	f = Q
	g = v
d:
	if base.B2i32(f < g)-base.B2i32(g < f) == 0 {
		return 3
	}
	R = *(*int32)(unsafe.Add(a, _consts[62]))
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		h = R
		i = w
		goto e
	}
	if w != R {
		h = R
		i = w
		goto e
	}
	S = l0 + 4
	T = 17245032
m:
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	x = *(*int32)(unsafe.Add(a, uint32(S)))
	if x == 0 {
		h = U
		i = x
		goto e
	}
	am = 4
	if x == U {
		S = S + am
		T = T + am
		goto m
	}
	h = U
	i = x
e:
	if base.B2i32(h < i)-base.B2i32(i < h) == 0 {
		return 4
	}
	V = *(*int32)(unsafe.Add(a, _consts[63]))
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y == 0 {
		j = V
		k = y
		goto f
	}
	if y != V {
		j = V
		k = y
		goto f
	}
	W = l0 + 4
	X = 17245060
n:
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	z = *(*int32)(unsafe.Add(a, uint32(W)))
	if z == 0 {
		j = Y
		k = z
		goto f
	}
	an = 4
	if z == Y {
		W = W + an
		X = X + an
		goto n
	}
	j = Y
	k = z
f:
	if base.B2i32(j < k)-base.B2i32(k < j) == 0 {
		return 5
	}
	Z = *(*int32)(unsafe.Add(a, _consts[64]))
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A == 0 {
		l = Z
		n = A
		goto g
	}
	if A != Z {
		l = Z
		n = A
		goto g
	}
	aa = l0 + 4
	ab = 17245128
o:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	B = *(*int32)(unsafe.Add(a, uint32(aa)))
	if B == 0 {
		l = ac
		n = B
		goto g
	}
	ao = 4
	if B == ac {
		aa = aa + ao
		ab = ab + ao
		goto o
	}
	l = ac
	n = B
g:
	if base.B2i32(l < n)-base.B2i32(n < l) == 0 {
		return 6
	}
	ad = *(*int32)(unsafe.Add(a, _consts[65]))
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C == 0 {
		o = ad
		p = C
		goto h
	}
	if C != ad {
		o = ad
		p = C
		goto h
	}
	ae = l0 + 4
	af = 17245184
p:
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	D = *(*int32)(unsafe.Add(a, uint32(ae)))
	if D == 0 {
		o = ag
		p = D
		goto h
	}
	ap = 4
	if D == ag {
		ae = ae + ap
		af = af + ap
		goto p
	}
	o = ag
	p = D
h:
	if base.B2i32(o < p)-base.B2i32(p < o) != 0 {
		goto q
	}
	aq = 7
r:
	ah = aq
	goto a
q:
	aq = 8
	goto r
}
func Fn3212(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, w, g, h, i, j, x, y, k, z, A, b, l, n int32
	var B, o, p, d, q, C, r, D, s, E, F, t, G, H, u, v int32
	e = 0
	f = -4
	c = l0 + f
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	g = w & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	k = y + 3824
	z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = z + -1
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = A & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == e {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(B+84)))
	p = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		q = -4
		C = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = C & q
		*(*int32)(unsafe.Add(a, uint32(r))) = d
		D = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = D
		s = d + 4
		E = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = E&3 | r
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		t = F + 3824
		G = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = G + -1
	}
	H = *(*int32)(unsafe.Add(a, _consts[8]))
	u = H + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2374(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn3226(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var bY, d, aW, e, x, b, aX, ag, y, g, k, n, o, z, bZ, ah int32
	var aY, ai, aZ, p, b0, F, aj, a0, A, G, H, ak, al, q, b1, b2 int32
	var a1, a2, I, b3, b4, a3, am, b5, J, a4, a5, a6, an, ao, ap, a7 int32
	var K, b6, a8, r, a9, L, aq, ar, ba, N, b7, b8, bb, bc, bd, be int32
	var as, at, bf, b9, ca, bg, bh, au, av, cb, bi, aw, ax, bj, O, cc int32
	var bk, P, bl, bm, ay, az, bn, cd, ce, bo, bp, bq, h, Q, R, br int32
	var bs, aA, aB, S, f, B, c, bt, aC, C, i, l, s, t, D, cf int32
	var aD, bu, aE, bv, u, cg, T, aF, bw, E, U, V, aG, aH, v, ch int32
	var ci, bx, by, W, cj, ck, bz, aI, cl, X, bA, bB, bC, aJ, aK, aL int32
	var bD, Y, cm, bE, w, bF, Z, aM, aN, bG, aa, cn, co, bH, bI, bJ int32
	var bK, aO, aP, bL, cp, cq, bM, bN, aQ, aR, cr, bO, aS, aT, bP, ab int32
	var cs, bQ, ac, bR, bS, aU, aV, bT, ct, cu, bU, bV, bW, j, ad, ae int32
	var bX, af int32
	bY = m.G0
	d = bY - 96
	m.G0 = d
	aW = d + 8
	Fn3228(m, l2, l3, aW)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(d+12)))
	x = *(*int32)(unsafe.Add(a, uint32(d+24)))
	b = *(*int32)(unsafe.Add(a, uint32(d+16)))
	aX = x + b
	if e < aX {
		goto u
	}
	ag = aX
v:
	y = d + 32
	g = l0 + l1
	k = -1
	n = l0 + e + k
	o = *(*int32)(unsafe.Add(a, uint32(d+20)))
	z = *(*int32)(unsafe.Add(a, uint32(aW)))
	bZ = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if bZ == 0 {
		goto w
	}
	if uint32(g) <= uint32(n) {
		h = k
		goto a
	}
	ah = e - o
	if ah < b {
		goto x
	}
	aY = ah
y:
	ai = 1
	aZ = aY - b + ai
	p = n
f:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(y+b0&63))))
	aj = p + F
	if F != 0 {
		goto z
	}
	a0 = 5
A:
	switch a0 {
	case 0:
		p = aj
		goto f
	default:
		h = k
	case 5:
		goto B
	}
a:
	R = h
g:
	if R != -1 {
		goto C
	}
	af = 0
e:
	m.G0 = d + 96
	return af
C:
	if l4 == 1 {
		af = l4
		goto e
	}
	br = 0
	bs = R
	aA = 1
D:
	aB = br + l3 + bs
	S = l0 + aB
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bt = B + c
	if f < bt {
		goto E
	}
	aC = bt
F:
	C = d + 32
	i = S + (l1 - aB)
	l = -1
	s = S + f + l
	t = *(*int32)(unsafe.Add(a, uint32(d+20)))
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cf = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if cf == 0 {
		goto G
	}
	if uint32(i) <= uint32(s) {
		j = l
		goto b
	}
	aD = f - t
	if aD < c {
		goto H
	}
	bu = aD
I:
	aE = 1
	bv = bu - c + aE
	u = s
h:
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(C+cg&63))))
	aF = u + T
	if T != 0 {
		goto J
	}
	bw = 5
K:
	switch bw {
	case 0:
		u = aF
		goto h
	default:
		j = l
	case 5:
		goto L
	}
b:
	ae = j
i:
	if ae == -1 {
		goto M
	}
	bX = aA + 1
	if l4 == bX {
		af = l4
		goto e
	}
	br = aB
	bs = ae
	aA = bX
	goto D
u:
	ag = e
	goto v
j:
	R = G + (0 - e) + 1 - l0
	goto g
c:
	R = Q - l0
	goto g
w:
	if uint32(g) <= uint32(n) {
		h = k
		goto a
	}
	if o < x {
		goto N
	}
	ao = o
O:
	ap = 0 - e
	if e <= b {
		goto P
	}
	a7 = -1
	K = n
k:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(y+b6&63))))
	r = K + a8
	if a8 != 0 {
		goto Q
	}
	a9 = 17
R:
	switch a9 {
	case 0:
		K = r
		goto k
	default:
		h = a7
		goto a
	case 17:
		goto S
	}
x:
	aY = b
	goto y
B:
	A = 0
	G = aj
	H = p + (ai - e) + F
	ak = p + (ai - b) + F
T:
	if A < b {
		goto U
	}
	al = A
V:
	if e <= al {
		goto l
	}
	q = al
W:
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(z+q))))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(H+q))))
	if b1 != b2 {
		goto X
	}
	a1 = q + 1
	if e == a1 {
		goto l
	}
	q = a1
	goto W
z:
	a0 = base.B2i32(uint32(g) <= uint32(aj))
	goto A
m:
	if uint32(an) < uint32(g) {
		p = an
		goto f
	}
	h = k
	goto a
Y:
	an = a6
	goto m
l:
	if b <= A {
		goto j
	}
	I = A
Z:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(z+I))))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(H+I))))
	if b3 != b4 {
		goto aa
	}
	a3 = I + 1
	if b == a3 {
		goto j
	}
	I = a3
	goto Z
U:
	al = b
	goto V
X:
	if q < ag {
		goto ab
	}
	a2 = ak + q
ac:
	an = a2
	goto m
ab:
	a2 = G + x
	goto ac
aa:
	am = G + o
	if uint32(g) <= uint32(am) {
		h = k
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(y+b5&63))))
	if J < aZ {
		goto ad
	}
	a4 = J
ae:
	if J != 0 {
		goto af
	}
	a5 = 0
ag:
	a6 = am + a5
	if J == 0 {
		A = ah
		G = a6
		H = H + o
		ak = ak + o
		goto T
	}
	goto Y
ad:
	a4 = aZ
	goto ae
af:
	a5 = a4
	goto ag
N:
	ao = x
	goto O
P:
	if 0 < b {
		goto ah
	}
	av = n
ai:
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(y+cb&63))))
	aw = av + bi
	if bi != 0 {
		goto aj
	}
	ax = 17
ak:
	if ax == 0 {
		av = aw
		goto ai
	}
	if ax != 17 {
		h = k
		goto a
	}
	Q = aw + ap + 1
	goto c
S:
	L = r + ap + 1
	aq = L
	ar = z
	ba = e
	N = 0
al:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(ar+b))))
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(aq+b))))
	if b7 == b8 {
		goto am
	}
	if b-N < ag {
		goto an
	}
	bb = r - N + 1
ao:
	au = bb
ap:
	if uint32(au) < uint32(g) {
		K = au
		goto k
	}
	h = a7
	goto a
Q:
	a9 = base.B2i32(uint32(g) <= uint32(r))
	goto R
aq:
	if b < 1 {
		Q = L
		goto c
	}
	as = L
	at = z
	bf = b
ar:
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if b9 != ca {
		goto as
	}
	bg = 1
	bh = bf + -1
	if bh == 0 {
		Q = L
		goto c
	}
	as = as + bg
	at = at + bg
	bf = bh
	goto ar
am:
	bc = 1
	bd = -1
	be = ba + bd
	if b != be {
		aq = aq + bc
		ar = ar + bc
		ba = be
		N = N + bd
		goto al
	}
	goto aq
an:
	bb = r + x
	goto ao
as:
	au = r + ao
	goto ap
ah:
	bj = -1
	O = n
n:
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(y+cc&63))))
	P = O + bk
	if bk != 0 {
		goto at
	}
	bl = 17
au:
	switch bl {
	case 0:
		O = P
		goto n
	default:
		h = bj
		goto a
	case 17:
		goto av
	}
aj:
	ax = base.B2i32(uint32(g) <= uint32(aw))
	goto ak
aw:
	h = bj
	goto a
av:
	bm = P + ap + 1
	ay = bm
	az = z
	bn = b
ax:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if cd != ce {
		goto ay
	}
	bo = 1
	bp = bn + -1
	if bp == 0 {
		Q = bm
		goto c
	}
	ay = ay + bo
	az = az + bo
	bn = bp
	goto ax
at:
	bl = base.B2i32(uint32(g) <= uint32(P))
	goto au
ay:
	bq = P + ao
	if uint32(bq) < uint32(g) {
		O = bq
		goto n
	}
	goto aw
M:
	af = aA
	goto e
E:
	aC = f
	goto F
o:
	ae = U + (0 - f) + 1 - S
	goto i
d:
	ae = ad - S
	goto i
G:
	if uint32(i) <= uint32(s) {
		j = l
		goto b
	}
	if t < B {
		goto az
	}
	aK = t
aA:
	aL = 0 - f
	if f <= c {
		goto aB
	}
	bD = -1
	Y = s
p:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(C+cm&63))))
	w = Y + bE
	if bE != 0 {
		goto aC
	}
	bF = 17
aD:
	switch bF {
	case 0:
		Y = w
		goto p
	default:
		j = bD
		goto b
	case 17:
		goto aE
	}
H:
	bu = c
	goto I
L:
	E = 0
	U = aF
	V = u + (aE - f) + T
	aG = u + (aE - c) + T
aF:
	if E < c {
		goto aG
	}
	aH = E
aH:
	if f <= aH {
		goto q
	}
	v = aH
aI:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(D+v))))
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(V+v))))
	if ch != ci {
		goto aJ
	}
	bx = v + 1
	if f == bx {
		goto q
	}
	v = bx
	goto aI
J:
	bw = base.B2i32(uint32(i) <= uint32(aF))
	goto K
r:
	if uint32(aJ) < uint32(i) {
		u = aJ
		goto h
	}
	j = l
	goto b
aK:
	aJ = bC
	goto r
q:
	if c <= E {
		goto o
	}
	W = E
aL:
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(D+W))))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(V+W))))
	if cj != ck {
		goto aM
	}
	bz = W + 1
	if c == bz {
		goto o
	}
	W = bz
	goto aL
aG:
	aH = c
	goto aH
aJ:
	if v < aC {
		goto aN
	}
	by = aG + v
aO:
	aJ = by
	goto r
aN:
	by = U + B
	goto aO
aM:
	aI = U + t
	if uint32(i) <= uint32(aI) {
		j = l
		goto b
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(C+cl&63))))
	if X < bv {
		goto aP
	}
	bA = X
aQ:
	if X != 0 {
		goto aR
	}
	bB = 0
aS:
	bC = aI + bB
	if X == 0 {
		E = aD
		U = bC
		V = V + t
		aG = aG + t
		goto aF
	}
	goto aK
aP:
	bA = bv
	goto aQ
aR:
	bB = bA
	goto aS
az:
	aK = B
	goto aA
aB:
	if 0 < c {
		goto aT
	}
	aR = s
aU:
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(C+cr&63))))
	aS = aR + bO
	if bO != 0 {
		goto aV
	}
	aT = 17
aW:
	if aT == 0 {
		aR = aS
		goto aU
	}
	if aT != 17 {
		j = l
		goto b
	}
	ad = aS + aL + 1
	goto d
aE:
	Z = w + aL + 1
	aM = Z
	aN = D
	bG = f
	aa = 0
aX:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(aN+c))))
	co = int32(*(*uint8)(unsafe.Add(a, uint32(aM+c))))
	if cn == co {
		goto aY
	}
	if c-aa < aC {
		goto aZ
	}
	bH = w - aa + 1
a0:
	aQ = bH
a1:
	if uint32(aQ) < uint32(i) {
		Y = aQ
		goto p
	}
	j = bD
	goto b
aC:
	bF = base.B2i32(uint32(i) <= uint32(w))
	goto aD
a2:
	if c < 1 {
		ad = Z
		goto d
	}
	aO = Z
	aP = D
	bL = c
a3:
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if cp != cq {
		goto a4
	}
	bM = 1
	bN = bL + -1
	if bN == 0 {
		ad = Z
		goto d
	}
	aO = aO + bM
	aP = aP + bM
	bL = bN
	goto a3
aY:
	bI = 1
	bJ = -1
	bK = bG + bJ
	if c != bK {
		aM = aM + bI
		aN = aN + bI
		bG = bK
		aa = aa + bJ
		goto aX
	}
	goto a2
aZ:
	bH = w + B
	goto a0
a4:
	aQ = w + aK
	goto a1
aT:
	bP = -1
	ab = s
s:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(C+cs&63))))
	ac = ab + bQ
	if bQ != 0 {
		goto a5
	}
	bR = 17
a6:
	switch bR {
	case 0:
		ab = ac
		goto s
	default:
		j = bP
		goto b
	case 17:
		goto a7
	}
aV:
	aT = base.B2i32(uint32(i) <= uint32(aS))
	goto aW
t:
	j = bP
	goto b
a7:
	bS = ac + aL + 1
	aU = bS
	aV = D
	bT = c
a8:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if ct != cu {
		goto a9
	}
	bU = 1
	bV = bT + -1
	if bV == 0 {
		ad = bS
		goto d
	}
	aU = aU + bU
	aV = aV + bU
	bT = bV
	goto a8
a5:
	bR = base.B2i32(uint32(i) <= uint32(ac))
	goto a6
a9:
	bW = ac + aK
	if uint32(bW) < uint32(i) {
		ab = bW
		goto s
	}
	goto t
	goto t
}
func Fn3231(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var co, d, a6, e, t, b, a7, ac, u, a8, g, n, B, v, cp, ad int32
	var a9, w, ba, ae, bb, af, o, cq, bc, ag, ah, bd, C, D, ai, k int32
	var cr, E, be, aj, ak, al, am, cs, ct, an, bf, bg, bh, bi, F, cu int32
	var cv, bj, ao, cw, G, bk, bl, bm, ap, bn, aq, ar, bo, bp, bq, H int32
	var cx, br, p, bs, bt, as, at, I, au, cy, cz, bu, bv, bw, av, aw int32
	var bx, cA, cB, by, bz, ax, ay, cC, bA, az, aA, bB, J, cD, bC, K int32
	var bD, bE, aB, aC, bF, cE, cF, bG, bH, bI, h, L, N, bJ, bK, aD int32
	var aE, O, f, x, c, bL, aF, y, bM, i, q, P, z, cG, aG, bN int32
	var A, bO, aH, bP, aI, r, cH, bQ, aJ, aK, bR, Q, R, aL, l, cI int32
	var S, bS, aM, aN, aO, aP, cJ, cK, aQ, bT, bU, bV, bW, T, cL, cM int32
	var bX, aR, cN, U, bY, bZ, b0, aS, b1, aT, aU, b2, b3, b4, V, cO int32
	var b5, s, b6, b7, aV, aW, W, aX, cP, cQ, b8, b9, ca, aY, aZ, cb int32
	var cR, cS, cc, cd, a0, a1, cT, ce, a2, a3, cf, X, cU, cg, Y, ch int32
	var ci, a4, a5, cj, cV, cW, ck, cl, cm, j, Z, aa, cn, ab int32
	_, _ = cr, cI
	co = m.G0
	d = co - 96
	m.G0 = d
	a6 = d + 8
	Fn3233(m, l2, l3, a6)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = *(*int32)(unsafe.Add(a, uint32(d+24)))
	b = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a7 = t + b
	if e < a7 {
		goto u
	}
	ac = a7
v:
	u = d + 32
	a8 = 1
	g = l0 + l1<<(uint(a8)%32)
	n = l0 + e<<(uint(a8)%32) + -2
	B = *(*int32)(unsafe.Add(a, uint32(d+20)))
	v = *(*int32)(unsafe.Add(a, uint32(a6)))
	cp = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if cp == 0 {
		goto w
	}
	if uint32(g) <= uint32(n) {
		h = -1
		goto a
	}
	ad = e - B
	if ad < b {
		goto x
	}
	a9 = ad
y:
	w = 1
	ba = a9 - b + w
	ae = B << (uint(w) % 32)
	bb = 2
	af = -1
	o = n
f:
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u+cq&63))))
	ag = bc << 1
	ah = o + ag
	if bc != 0 {
		goto z
	}
	bd = 5
A:
	switch bd {
	case 0:
		o = ah
		goto f
	default:
		h = af
	case 5:
		goto B
	}
a:
	N = h
g:
	if N != -1 {
		goto C
	}
	ab = 0
e:
	m.G0 = d + 96
	return ab
C:
	if l4 == 1 {
		ab = l4
		goto e
	}
	bJ = 0
	bK = N
	aD = 1
D:
	aE = bJ + l3 + bK
	O = l0 + aE<<1
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	x = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bL = x + c
	if f < bL {
		goto E
	}
	aF = bL
F:
	y = d + 32
	bM = 1
	i = O + (l1-aE)<<(uint(bM)%32)
	q = O + f<<(uint(bM)%32) + -2
	P = *(*int32)(unsafe.Add(a, uint32(d+20)))
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cG = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if cG == 0 {
		goto G
	}
	if uint32(i) <= uint32(q) {
		j = -1
		goto b
	}
	aG = f - P
	if aG < c {
		goto H
	}
	bN = aG
I:
	A = 1
	bO = bN - c + A
	aH = P << (uint(A) % 32)
	bP = 2
	aI = -1
	r = q
h:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+cH&63))))
	aJ = bQ << 1
	aK = r + aJ
	if bQ != 0 {
		goto J
	}
	bR = 5
K:
	switch bR {
	case 0:
		r = aK
		goto h
	default:
		j = aI
	case 5:
		goto L
	}
b:
	aa = j
i:
	if aa == -1 {
		goto M
	}
	cn = aD + 1
	if l4 == cn {
		ab = l4
		goto e
	}
	bJ = aE
	bK = aa
	aD = cn
	goto D
u:
	ac = e
	goto v
c:
	N = (L - l0) >> 1
	goto g
w:
	bn = -1
	if uint32(g) <= uint32(n) {
		h = bn
		goto a
	}
	if B < t {
		goto N
	}
	aq = B
O:
	ar = 0 - e
	if e <= b {
		goto P
	}
	bo = 1
	bp = b << (uint(bo) % 32)
	bq = -1
	H = n
j:
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u+cx&63))))
	p = H + br<<1
	if br != 0 {
		goto Q
	}
	bs = 17
R:
	switch bs {
	case 0:
		H = p
		goto j
	default:
		h = bq
		goto a
	case 17:
		goto S
	}
x:
	a9 = b
	goto y
B:
	C = ah
	D = o + (bb - e<<(uint(w)%32)) + ag
	ai = o + (bb - b<<(uint(w)%32)) + ag
	k = 0
T:
	cr = base.B2i32(k < b)
	if k < b {
		goto U
	}
	E = k
V:
	if e <= E {
		goto k
	}
	be = E << 1
	aj = D
	ak = v
	al = E
	am = ai
W:
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(ak+be))))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aj+be))))
	if cs != ct {
		goto X
	}
	an = 2
	bf = al + 1
	if e == bf {
		goto k
	}
	aj = aj + an
	ak = ak + an
	al = bf
	am = am + an
	goto W
z:
	bd = base.B2i32(uint32(g) <= uint32(ah))
	goto A
l:
	if uint32(ap) < uint32(g) {
		o = ap
		goto f
	}
	h = af
	goto a
Y:
	N = (C + (0-e)<<(uint(w)%32) + 2 - l0) >> 1
	goto g
k:
	if b <= k {
		goto m
	}
	bi = b - k
	F = k << 1
Z:
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(v+F))))
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(D+F))))
	if cu != cv {
		goto aa
	}
	bj = bi + -1
	if bj == 0 {
		goto m
	}
	bi = bj
	F = F + 2
	goto Z
U:
	E = b
	goto V
X:
	if k < b {
		goto ab
	}
	bg = k
ac:
	if al < ac {
		goto ad
	}
	bh = am + bg<<1
ae:
	ap = bh
	goto l
ab:
	bg = b
	goto ac
ad:
	bh = C + t<<1
	goto ae
m:
	goto Y
aa:
	ao = C + ae
	if uint32(g) <= uint32(ao) {
		h = af
		goto a
	}
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(ao))))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(u+cw&63))))
	if G < ba {
		goto af
	}
	bk = G
ag:
	if G != 0 {
		goto ah
	}
	bl = 0
ai:
	bm = ao + bl<<1
	if G == 0 {
		C = bm
		D = D + ae
		ai = ai + ae
		k = ad
		goto T
	}
	ap = bm
	goto l
af:
	bk = ba
	goto ag
ah:
	bl = bk
	goto ai
N:
	aq = t
	goto O
P:
	if 0 < b {
		goto aj
	}
	ay = n
ak:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(u+cC&63))))
	az = ay + bA<<1
	if bA != 0 {
		goto al
	}
	aA = 17
am:
	if aA == 0 {
		ay = az
		goto ak
	}
	if aA != 17 {
		h = bn
		goto a
	}
	L = az + ar<<1 + 2
	goto c
S:
	bt = 2
	as = p + ar<<1 + bt
	at = v + bp
	I = p + bt
	au = b
an:
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(I+(bp-e<<(uint(bo)%32))))))
	if cy == cz {
		goto ao
	}
	if au < ac {
		goto ap
	}
	bu = I
aq:
	ax = bu
ar:
	if uint32(ax) < uint32(g) {
		H = ax
		goto j
	}
	h = bq
	goto a
Q:
	bs = base.B2i32(uint32(g) <= uint32(p))
	goto R
as:
	if b < 1 {
		L = as
		goto c
	}
	av = as
	aw = v
	bx = b
at:
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	if cA != cB {
		goto au
	}
	by = 2
	bz = bx + -1
	if bz == 0 {
		L = as
		goto c
	}
	av = av + by
	aw = aw + by
	bx = bz
	goto at
ao:
	bv = 2
	bw = au + 1
	if e != bw {
		at = at + bv
		I = I + bv
		au = bw
		goto an
	}
	goto as
ap:
	bu = p + t<<1
	goto aq
au:
	ax = p + aq<<1
	goto ar
aj:
	bB = -1
	J = n
n:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u+cD&63))))
	K = J + bC<<1
	if bC != 0 {
		goto av
	}
	bD = 17
aw:
	switch bD {
	case 0:
		J = K
		goto n
	default:
		h = bB
		goto a
	case 17:
		goto ax
	}
al:
	aA = base.B2i32(uint32(g) <= uint32(az))
	goto am
ay:
	h = bB
	goto a
ax:
	bE = K + ar<<1 + 2
	aB = bE
	aC = v
	bF = b
az:
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(aB))))
	if cE != cF {
		goto aA
	}
	bG = 2
	bH = bF + -1
	if bH == 0 {
		L = bE
		goto c
	}
	aB = aB + bG
	aC = aC + bG
	bF = bH
	goto az
av:
	bD = base.B2i32(uint32(g) <= uint32(K))
	goto aw
aA:
	bI = K + aq<<1
	if uint32(bI) < uint32(g) {
		J = bI
		goto n
	}
	goto ay
M:
	ab = aD
	goto e
E:
	aF = f
	goto F
d:
	aa = (Z - O) >> 1
	goto i
G:
	b1 = -1
	if uint32(i) <= uint32(q) {
		j = b1
		goto b
	}
	if P < x {
		goto aB
	}
	aT = P
aC:
	aU = 0 - f
	if f <= c {
		goto aD
	}
	b2 = 1
	b3 = c << (uint(b2) % 32)
	b4 = -1
	V = q
o:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(y+cO&63))))
	s = V + b5<<1
	if b5 != 0 {
		goto aE
	}
	b6 = 17
aF:
	switch b6 {
	case 0:
		V = s
		goto o
	default:
		j = b4
		goto b
	case 17:
		goto aG
	}
H:
	bN = c
	goto I
L:
	Q = aK
	R = r + (bP - f<<(uint(A)%32)) + aJ
	aL = r + (bP - c<<(uint(A)%32)) + aJ
	l = 0
aH:
	cI = base.B2i32(l < c)
	if l < c {
		goto aI
	}
	S = l
aJ:
	if f <= S {
		goto p
	}
	bS = S << 1
	aM = R
	aN = z
	aO = S
	aP = aL
aK:
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(aN+bS))))
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(aM+bS))))
	if cJ != cK {
		goto aL
	}
	aQ = 2
	bT = aO + 1
	if f == bT {
		goto p
	}
	aM = aM + aQ
	aN = aN + aQ
	aO = bT
	aP = aP + aQ
	goto aK
J:
	bR = base.B2i32(uint32(i) <= uint32(aK))
	goto K
q:
	if uint32(aS) < uint32(i) {
		r = aS
		goto h
	}
	j = aI
	goto b
aM:
	aa = (Q + (0-f)<<(uint(A)%32) + 2 - O) >> 1
	goto i
p:
	if c <= l {
		goto r
	}
	bW = c - l
	T = l << 1
aN:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(z+T))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(R+T))))
	if cL != cM {
		goto aO
	}
	bX = bW + -1
	if bX == 0 {
		goto r
	}
	bW = bX
	T = T + 2
	goto aN
aI:
	S = c
	goto aJ
aL:
	if l < c {
		goto aP
	}
	bU = l
aQ:
	if aO < aF {
		goto aR
	}
	bV = aP + bU<<1
aS:
	aS = bV
	goto q
aP:
	bU = c
	goto aQ
aR:
	bV = Q + x<<1
	goto aS
r:
	goto aM
aO:
	aR = Q + aH
	if uint32(i) <= uint32(aR) {
		j = aI
		goto b
	}
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(y+cN&63))))
	if U < bO {
		goto aT
	}
	bY = U
aU:
	if U != 0 {
		goto aV
	}
	bZ = 0
aW:
	b0 = aR + bZ<<1
	if U == 0 {
		Q = b0
		R = R + aH
		aL = aL + aH
		l = aG
		goto aH
	}
	aS = b0
	goto q
aT:
	bY = bO
	goto aU
aV:
	bZ = bY
	goto aW
aB:
	aT = x
	goto aC
aD:
	if 0 < c {
		goto aX
	}
	a1 = q
aY:
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(y+cT&63))))
	a2 = a1 + ce<<1
	if ce != 0 {
		goto aZ
	}
	a3 = 17
a0:
	if a3 == 0 {
		a1 = a2
		goto aY
	}
	if a3 != 17 {
		j = b1
		goto b
	}
	Z = a2 + aU<<1 + 2
	goto d
aG:
	b7 = 2
	aV = s + aU<<1 + b7
	aW = z + b3
	W = s + b7
	aX = c
a1:
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(W+(b3-f<<(uint(b2)%32))))))
	if cP == cQ {
		goto a2
	}
	if aX < aF {
		goto a3
	}
	b8 = W
a4:
	a0 = b8
a5:
	if uint32(a0) < uint32(i) {
		V = a0
		goto o
	}
	j = b4
	goto b
aE:
	b6 = base.B2i32(uint32(i) <= uint32(s))
	goto aF
a6:
	if c < 1 {
		Z = aV
		goto d
	}
	aY = aV
	aZ = z
	cb = c
a7:
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(aY))))
	if cR != cS {
		goto a8
	}
	cc = 2
	cd = cb + -1
	if cd == 0 {
		Z = aV
		goto d
	}
	aY = aY + cc
	aZ = aZ + cc
	cb = cd
	goto a7
a2:
	b9 = 2
	ca = aX + 1
	if f != ca {
		aW = aW + b9
		W = W + b9
		aX = ca
		goto a1
	}
	goto a6
a3:
	b8 = s + x<<1
	goto a4
a8:
	a0 = s + aT<<1
	goto a5
aX:
	cf = -1
	X = q
s:
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(y+cU&63))))
	Y = X + cg<<1
	if cg != 0 {
		goto a9
	}
	ch = 17
ba:
	switch ch {
	case 0:
		X = Y
		goto s
	default:
		j = cf
		goto b
	case 17:
		goto bb
	}
aZ:
	a3 = base.B2i32(uint32(i) <= uint32(a2))
	goto a0
t:
	j = cf
	goto b
bb:
	ci = Y + aU<<1 + 2
	a4 = ci
	a5 = z
	cj = c
bc:
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(a5))))
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if cV != cW {
		goto bd
	}
	ck = 2
	cl = cj + -1
	if cl == 0 {
		Z = ci
		goto d
	}
	a4 = a4 + ck
	a5 = a5 + ck
	cj = cl
	goto bc
a9:
	ch = base.B2i32(uint32(i) <= uint32(Y))
	goto ba
bd:
	cm = Y + aT<<1
	if uint32(cm) < uint32(i) {
		X = cm
		goto s
	}
	goto t
	goto t
}
func Fn3236(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var co, d, a6, e, t, b, a7, ac, u, a8, g, n, z, v, cp, ad int32
	var a9, ba, A, ae, bb, af, o, cq, bc, ag, ah, bd, B, C, ai, k int32
	var cr, D, be, aj, ak, al, am, cs, ct, an, bf, bg, bh, bi, E, cu int32
	var cv, bj, ao, cw, F, bk, bl, bm, ap, bn, aq, ar, bo, bp, bq, G int32
	var cx, br, p, bs, bt, as, at, H, au, cy, cz, bu, bv, bw, av, aw int32
	var bx, cA, cB, by, bz, ax, ay, cC, bA, az, aA, bB, I, cD, bC, J int32
	var bD, bE, aB, aC, bF, cE, cF, bG, bH, bI, h, K, L, bJ, bK, aD int32
	var aE, N, f, w, c, bL, aF, x, bM, i, q, O, y, cG, aG, bN int32
	var bO, P, aH, bP, aI, r, cH, bQ, aJ, aK, bR, Q, R, aL, l, cI int32
	var S, bS, aM, aN, aO, aP, cJ, cK, aQ, bT, bU, bV, bW, T, cL, cM int32
	var bX, aR, cN, U, bY, bZ, b0, aS, b1, aT, aU, b2, b3, b4, V, cO int32
	var b5, s, b6, b7, aV, aW, W, aX, cP, cQ, b8, b9, ca, aY, aZ, cb int32
	var cR, cS, cc, cd, a0, a1, cT, ce, a2, a3, cf, X, cU, cg, Y, ch int32
	var ci, a4, a5, cj, cV, cW, ck, cl, cm, j, Z, aa, cn, ab int32
	_, _ = cr, cI
	co = m.G0
	d = co - 96
	m.G0 = d
	a6 = d + 8
	Fn3238(m, l2, l3, a6)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(d+12)))
	t = *(*int32)(unsafe.Add(a, uint32(d+24)))
	b = *(*int32)(unsafe.Add(a, uint32(d+16)))
	a7 = t + b
	if e < a7 {
		goto u
	}
	ac = a7
v:
	u = d + 32
	a8 = 2
	g = l0 + l1<<(uint(a8)%32)
	n = l0 + e<<(uint(a8)%32) + -4
	z = *(*int32)(unsafe.Add(a, uint32(d+20)))
	v = *(*int32)(unsafe.Add(a, uint32(a6)))
	cp = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if cp == 0 {
		goto w
	}
	if uint32(g) <= uint32(n) {
		h = -1
		goto a
	}
	ad = e - z
	if ad < b {
		goto x
	}
	a9 = ad
y:
	ba = a9 - b + 1
	A = 2
	ae = z << (uint(A) % 32)
	bb = 4
	af = -1
	o = n
f:
	cq = *(*int32)(unsafe.Add(a, uint32(o)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(u+cq&63))))
	ag = bc << 2
	ah = o + ag
	if bc != 0 {
		goto z
	}
	bd = 5
A:
	switch bd {
	case 0:
		o = ah
		goto f
	default:
		h = af
	case 5:
		goto B
	}
a:
	L = h
g:
	if L != -1 {
		goto C
	}
	ab = 0
e:
	m.G0 = d + 96
	return ab
C:
	if l4 == 1 {
		ab = l4
		goto e
	}
	bJ = 0
	bK = L
	aD = 1
D:
	aE = bJ + l3 + bK
	N = l0 + aE<<2
	f = *(*int32)(unsafe.Add(a, uint32(d+12)))
	w = *(*int32)(unsafe.Add(a, uint32(d+24)))
	c = *(*int32)(unsafe.Add(a, uint32(d+16)))
	bL = w + c
	if f < bL {
		goto E
	}
	aF = bL
F:
	x = d + 32
	bM = 2
	i = N + (l1-aE)<<(uint(bM)%32)
	q = N + f<<(uint(bM)%32) + -4
	O = *(*int32)(unsafe.Add(a, uint32(d+20)))
	y = *(*int32)(unsafe.Add(a, uint32(d+8)))
	cG = *(*int32)(unsafe.Add(a, uint32(d+28)))
	if cG == 0 {
		goto G
	}
	if uint32(i) <= uint32(q) {
		j = -1
		goto b
	}
	aG = f - O
	if aG < c {
		goto H
	}
	bN = aG
I:
	bO = bN - c + 1
	P = 2
	aH = O << (uint(P) % 32)
	bP = 4
	aI = -1
	r = q
h:
	cH = *(*int32)(unsafe.Add(a, uint32(r)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(x+cH&63))))
	aJ = bQ << 2
	aK = r + aJ
	if bQ != 0 {
		goto J
	}
	bR = 5
K:
	switch bR {
	case 0:
		r = aK
		goto h
	default:
		j = aI
	case 5:
		goto L
	}
b:
	aa = j
i:
	if aa == -1 {
		goto M
	}
	cn = aD + 1
	if l4 == cn {
		ab = l4
		goto e
	}
	bJ = aE
	bK = aa
	aD = cn
	goto D
u:
	ac = e
	goto v
c:
	L = (K - l0) >> 2
	goto g
w:
	bn = -1
	if uint32(g) <= uint32(n) {
		h = bn
		goto a
	}
	if z < t {
		goto N
	}
	aq = z
O:
	ar = 0 - e
	if e <= b {
		goto P
	}
	bo = 2
	bp = b << (uint(bo) % 32)
	bq = -1
	G = n
j:
	cx = *(*int32)(unsafe.Add(a, uint32(G)))
	br = int32(*(*uint8)(unsafe.Add(a, uint32(u+cx&63))))
	p = G + br<<2
	if br != 0 {
		goto Q
	}
	bs = 17
R:
	switch bs {
	case 0:
		G = p
		goto j
	default:
		h = bq
		goto a
	case 17:
		goto S
	}
x:
	a9 = b
	goto y
B:
	B = ah
	C = o + (bb - e<<(uint(A)%32)) + ag
	ai = o + (bb - b<<(uint(A)%32)) + ag
	k = 0
T:
	cr = base.B2i32(k < b)
	if k < b {
		goto U
	}
	D = k
V:
	if e <= D {
		goto k
	}
	be = D << 2
	aj = C
	ak = v
	al = D
	am = ai
W:
	cs = *(*int32)(unsafe.Add(a, uint32(ak+be)))
	ct = *(*int32)(unsafe.Add(a, uint32(aj+be)))
	if cs != ct {
		goto X
	}
	an = 4
	bf = al + 1
	if e == bf {
		goto k
	}
	aj = aj + an
	ak = ak + an
	al = bf
	am = am + an
	goto W
z:
	bd = base.B2i32(uint32(g) <= uint32(ah))
	goto A
l:
	if uint32(ap) < uint32(g) {
		o = ap
		goto f
	}
	h = af
	goto a
Y:
	L = (B + (0-e)<<(uint(A)%32) + 4 - l0) >> 2
	goto g
k:
	if b <= k {
		goto m
	}
	bi = b - k
	E = k << 2
Z:
	cu = *(*int32)(unsafe.Add(a, uint32(v+E)))
	cv = *(*int32)(unsafe.Add(a, uint32(C+E)))
	if cu != cv {
		goto aa
	}
	bj = bi + -1
	if bj == 0 {
		goto m
	}
	bi = bj
	E = E + 4
	goto Z
U:
	D = b
	goto V
X:
	if k < b {
		goto ab
	}
	bg = k
ac:
	if al < ac {
		goto ad
	}
	bh = am + bg<<2
ae:
	ap = bh
	goto l
ab:
	bg = b
	goto ac
ad:
	bh = B + t<<2
	goto ae
m:
	goto Y
aa:
	ao = B + ae
	if uint32(g) <= uint32(ao) {
		h = af
		goto a
	}
	cw = *(*int32)(unsafe.Add(a, uint32(ao)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(u+cw&63))))
	if F < ba {
		goto af
	}
	bk = F
ag:
	if F != 0 {
		goto ah
	}
	bl = 0
ai:
	bm = ao + bl<<2
	if F == 0 {
		B = bm
		C = C + ae
		ai = ai + ae
		k = ad
		goto T
	}
	ap = bm
	goto l
af:
	bk = ba
	goto ag
ah:
	bl = bk
	goto ai
N:
	aq = t
	goto O
P:
	if 0 < b {
		goto aj
	}
	ay = n
ak:
	cC = *(*int32)(unsafe.Add(a, uint32(ay)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(u+cC&63))))
	az = ay + bA<<2
	if bA != 0 {
		goto al
	}
	aA = 17
am:
	if aA == 0 {
		ay = az
		goto ak
	}
	if aA != 17 {
		h = bn
		goto a
	}
	K = az + ar<<2 + 4
	goto c
S:
	bt = 4
	as = p + ar<<2 + bt
	at = v + bp
	H = p + bt
	au = b
an:
	cy = *(*int32)(unsafe.Add(a, uint32(at)))
	cz = *(*int32)(unsafe.Add(a, uint32(H+(bp-e<<(uint(bo)%32)))))
	if cy == cz {
		goto ao
	}
	if au < ac {
		goto ap
	}
	bu = H
aq:
	ax = bu
ar:
	if uint32(ax) < uint32(g) {
		G = ax
		goto j
	}
	h = bq
	goto a
Q:
	bs = base.B2i32(uint32(g) <= uint32(p))
	goto R
as:
	if b < 1 {
		K = as
		goto c
	}
	av = as
	aw = v
	bx = b
at:
	cA = *(*int32)(unsafe.Add(a, uint32(aw)))
	cB = *(*int32)(unsafe.Add(a, uint32(av)))
	if cA != cB {
		goto au
	}
	by = 4
	bz = bx + -1
	if bz == 0 {
		K = as
		goto c
	}
	av = av + by
	aw = aw + by
	bx = bz
	goto at
ao:
	bv = 4
	bw = au + 1
	if e != bw {
		at = at + bv
		H = H + bv
		au = bw
		goto an
	}
	goto as
ap:
	bu = p + t<<2
	goto aq
au:
	ax = p + aq<<2
	goto ar
aj:
	bB = -1
	I = n
n:
	cD = *(*int32)(unsafe.Add(a, uint32(I)))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(u+cD&63))))
	J = I + bC<<2
	if bC != 0 {
		goto av
	}
	bD = 17
aw:
	switch bD {
	case 0:
		I = J
		goto n
	default:
		h = bB
		goto a
	case 17:
		goto ax
	}
al:
	aA = base.B2i32(uint32(g) <= uint32(az))
	goto am
ay:
	h = bB
	goto a
ax:
	bE = J + ar<<2 + 4
	aB = bE
	aC = v
	bF = b
az:
	cE = *(*int32)(unsafe.Add(a, uint32(aC)))
	cF = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cE != cF {
		goto aA
	}
	bG = 4
	bH = bF + -1
	if bH == 0 {
		K = bE
		goto c
	}
	aB = aB + bG
	aC = aC + bG
	bF = bH
	goto az
av:
	bD = base.B2i32(uint32(g) <= uint32(J))
	goto aw
aA:
	bI = J + aq<<2
	if uint32(bI) < uint32(g) {
		I = bI
		goto n
	}
	goto ay
M:
	ab = aD
	goto e
E:
	aF = f
	goto F
d:
	aa = (Z - N) >> 2
	goto i
G:
	b1 = -1
	if uint32(i) <= uint32(q) {
		j = b1
		goto b
	}
	if O < w {
		goto aB
	}
	aT = O
aC:
	aU = 0 - f
	if f <= c {
		goto aD
	}
	b2 = 2
	b3 = c << (uint(b2) % 32)
	b4 = -1
	V = q
o:
	cO = *(*int32)(unsafe.Add(a, uint32(V)))
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(x+cO&63))))
	s = V + b5<<2
	if b5 != 0 {
		goto aE
	}
	b6 = 17
aF:
	switch b6 {
	case 0:
		V = s
		goto o
	default:
		j = b4
		goto b
	case 17:
		goto aG
	}
H:
	bN = c
	goto I
L:
	Q = aK
	R = r + (bP - f<<(uint(P)%32)) + aJ
	aL = r + (bP - c<<(uint(P)%32)) + aJ
	l = 0
aH:
	cI = base.B2i32(l < c)
	if l < c {
		goto aI
	}
	S = l
aJ:
	if f <= S {
		goto p
	}
	bS = S << 2
	aM = R
	aN = y
	aO = S
	aP = aL
aK:
	cJ = *(*int32)(unsafe.Add(a, uint32(aN+bS)))
	cK = *(*int32)(unsafe.Add(a, uint32(aM+bS)))
	if cJ != cK {
		goto aL
	}
	aQ = 4
	bT = aO + 1
	if f == bT {
		goto p
	}
	aM = aM + aQ
	aN = aN + aQ
	aO = bT
	aP = aP + aQ
	goto aK
J:
	bR = base.B2i32(uint32(i) <= uint32(aK))
	goto K
q:
	if uint32(aS) < uint32(i) {
		r = aS
		goto h
	}
	j = aI
	goto b
aM:
	aa = (Q + (0-f)<<(uint(P)%32) + 4 - N) >> 2
	goto i
p:
	if c <= l {
		goto r
	}
	bW = c - l
	T = l << 2
aN:
	cL = *(*int32)(unsafe.Add(a, uint32(y+T)))
	cM = *(*int32)(unsafe.Add(a, uint32(R+T)))
	if cL != cM {
		goto aO
	}
	bX = bW + -1
	if bX == 0 {
		goto r
	}
	bW = bX
	T = T + 4
	goto aN
aI:
	S = c
	goto aJ
aL:
	if l < c {
		goto aP
	}
	bU = l
aQ:
	if aO < aF {
		goto aR
	}
	bV = aP + bU<<2
aS:
	aS = bV
	goto q
aP:
	bU = c
	goto aQ
aR:
	bV = Q + w<<2
	goto aS
r:
	goto aM
aO:
	aR = Q + aH
	if uint32(i) <= uint32(aR) {
		j = aI
		goto b
	}
	cN = *(*int32)(unsafe.Add(a, uint32(aR)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(x+cN&63))))
	if U < bO {
		goto aT
	}
	bY = U
aU:
	if U != 0 {
		goto aV
	}
	bZ = 0
aW:
	b0 = aR + bZ<<2
	if U == 0 {
		Q = b0
		R = R + aH
		aL = aL + aH
		l = aG
		goto aH
	}
	aS = b0
	goto q
aT:
	bY = bO
	goto aU
aV:
	bZ = bY
	goto aW
aB:
	aT = w
	goto aC
aD:
	if 0 < c {
		goto aX
	}
	a1 = q
aY:
	cT = *(*int32)(unsafe.Add(a, uint32(a1)))
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(x+cT&63))))
	a2 = a1 + ce<<2
	if ce != 0 {
		goto aZ
	}
	a3 = 17
a0:
	if a3 == 0 {
		a1 = a2
		goto aY
	}
	if a3 != 17 {
		j = b1
		goto b
	}
	Z = a2 + aU<<2 + 4
	goto d
aG:
	b7 = 4
	aV = s + aU<<2 + b7
	aW = y + b3
	W = s + b7
	aX = c
a1:
	cP = *(*int32)(unsafe.Add(a, uint32(aW)))
	cQ = *(*int32)(unsafe.Add(a, uint32(W+(b3-f<<(uint(b2)%32)))))
	if cP == cQ {
		goto a2
	}
	if aX < aF {
		goto a3
	}
	b8 = W
a4:
	a0 = b8
a5:
	if uint32(a0) < uint32(i) {
		V = a0
		goto o
	}
	j = b4
	goto b
aE:
	b6 = base.B2i32(uint32(i) <= uint32(s))
	goto aF
a6:
	if c < 1 {
		Z = aV
		goto d
	}
	aY = aV
	aZ = y
	cb = c
a7:
	cR = *(*int32)(unsafe.Add(a, uint32(aZ)))
	cS = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cR != cS {
		goto a8
	}
	cc = 4
	cd = cb + -1
	if cd == 0 {
		Z = aV
		goto d
	}
	aY = aY + cc
	aZ = aZ + cc
	cb = cd
	goto a7
a2:
	b9 = 4
	ca = aX + 1
	if f != ca {
		aW = aW + b9
		W = W + b9
		aX = ca
		goto a1
	}
	goto a6
a3:
	b8 = s + w<<2
	goto a4
a8:
	a0 = s + aT<<2
	goto a5
aX:
	cf = -1
	X = q
s:
	cU = *(*int32)(unsafe.Add(a, uint32(X)))
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(x+cU&63))))
	Y = X + cg<<2
	if cg != 0 {
		goto a9
	}
	ch = 17
ba:
	switch ch {
	case 0:
		X = Y
		goto s
	default:
		j = cf
		goto b
	case 17:
		goto bb
	}
aZ:
	a3 = base.B2i32(uint32(i) <= uint32(a2))
	goto a0
t:
	j = cf
	goto b
bb:
	ci = Y + aU<<2 + 4
	a4 = ci
	a5 = y
	cj = c
bc:
	cV = *(*int32)(unsafe.Add(a, uint32(a5)))
	cW = *(*int32)(unsafe.Add(a, uint32(a4)))
	if cV != cW {
		goto bd
	}
	ck = 4
	cl = cj + -1
	if cl == 0 {
		Z = ci
		goto d
	}
	a4 = a4 + ck
	a5 = a5 + ck
	cj = cl
	goto bc
a9:
	ch = base.B2i32(uint32(i) <= uint32(Y))
	goto ba
bd:
	cm = Y + aT<<2
	if uint32(cm) < uint32(i) {
		X = cm
		goto s
	}
	goto t
	goto t
}
func Fn3253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, R, e, v, S, T, U, d, V, w, x, W, X, c, y int32
	var z, A, B, f, g, h, Y, Z, C, aa, ab, D, ac, ad, E, ae int32
	var af, l, n, o, F, p, ag, ah, G, H, I, J, i, j, k, ai int32
	var aj, K, ak, al, L, am, an, N, ao, ap, q, r, s, O, t, aq int32
	var ar, P, Q, as int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u&64 == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u&32 == 0 {
		goto e
	}
	e = l0 + 20
f:
	if b != 0 {
		goto g
	}
	c = 20276568
a:
	if c != 0 {
		goto h
	}
	return 0
d:
	as = Fn3252(m, l0, 1415)
	a = m.M
	return as
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e = R
	goto f
h:
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if y&32 == 0 {
		goto i
	}
	if y&64 != 0 {
		goto j
	}
	z = 28
k:
	A = c + z
	if b < 1 {
		goto b
	}
	B = b & 3
	if uint32(b) < 4 {
		n = 0
		goto l
	}
	f = 0
m:
	g = A + f
	h = e + f
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Z)
	C = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h+C))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(g+C))) = uint8(ab)
	D = 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(g+D))) = uint8(ad)
	E = 3
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(af)
	l = f + 4
	if b&2147483644 != l {
		f = l
		goto m
	}
	if B == 0 {
		goto b
	}
	n = l
l:
	o = e + n
	F = B
	p = A + n
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ah)
	G = 1
	H = F + -1
	if H != 0 {
		o = o + G
		F = H
		p = p + G
		goto n
	}
b:
	return c
g:
	v = 1
	if !(-1 < b) {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, T, 16786371)
		a = m.M
		c = S
		goto a
	}
	if !(uint32(b) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(v))%32)))) {
		U = Fn4136(m)
		a = m.M
		c = U
		goto a
	}
	d = Fn2371(m, 20+v*(b+1))
	a = m.M
	if d == 0 {
		V = Fn4136(m)
		a = m.M
		c = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20226624
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = w + 1
o:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	x = d + 16
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W&-256 | 4 | 64 | 32
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(d+20+b))) = uint8(X)
	c = d
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if b < 1 {
		goto c
	}
	J = b & 3
	if uint32(b) < 4 {
		r = 0
		goto p
	}
	i = 0
q:
	j = I + i
	k = e + i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aj)
	K = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k+K))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(j+K))) = uint8(al)
	L = 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k+L))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(j+L))) = uint8(an)
	N = 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k+N))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(j+N))) = uint8(ap)
	q = i + 4
	if b&2147483644 != q {
		i = q
		goto q
	}
	if J == 0 {
		goto c
	}
	r = q
p:
	s = e + r
	O = J
	t = I + r
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ar)
	P = 1
	Q = O + -1
	if Q != 0 {
		s = s + P
		O = Q
		t = t + P
		goto r
	}
c:
	return c
j:
	z = 20
	goto k
}
func Fn3266(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, R, e, v, S, T, U, d, V, w, x, W, X, c, y int32
	var z, A, B, f, g, h, Y, Z, C, aa, ab, D, ac, ad, E, ae int32
	var af, l, n, o, F, p, ag, ah, G, H, I, J, i, j, k, ai int32
	var aj, K, ak, al, L, am, an, N, ao, ap, q, r, s, O, t, aq int32
	var ar, P, Q, as int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u&64 == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u&32 == 0 {
		goto e
	}
	e = l0 + 20
f:
	if b != 0 {
		goto g
	}
	c = 20276568
a:
	if c != 0 {
		goto h
	}
	return 0
d:
	as = Fn3252(m, l0, 1417)
	a = m.M
	return as
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e = R
	goto f
h:
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if y&32 == 0 {
		goto i
	}
	if y&64 != 0 {
		goto j
	}
	z = 28
k:
	A = c + z
	if b < 1 {
		goto b
	}
	B = b & 3
	if uint32(b) < 4 {
		n = 0
		goto l
	}
	f = 0
m:
	g = A + f
	h = e + f
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Z)
	C = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h+C))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(g+C))) = uint8(ab)
	D = 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(g+D))) = uint8(ad)
	E = 3
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(af)
	l = f + 4
	if b&2147483644 != l {
		f = l
		goto m
	}
	if B == 0 {
		goto b
	}
	n = l
l:
	o = e + n
	F = B
	p = A + n
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ah)
	G = 1
	H = F + -1
	if H != 0 {
		o = o + G
		F = H
		p = p + G
		goto n
	}
b:
	return c
g:
	v = 1
	if !(-1 < b) {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, T, 16786371)
		a = m.M
		c = S
		goto a
	}
	if !(uint32(b) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(v))%32)))) {
		U = Fn4136(m)
		a = m.M
		c = U
		goto a
	}
	d = Fn2371(m, 20+v*(b+1))
	a = m.M
	if d == 0 {
		V = Fn4136(m)
		a = m.M
		c = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20226624
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = w + 1
o:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	x = d + 16
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W&-256 | 4 | 64 | 32
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(d+20+b))) = uint8(X)
	c = d
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if b < 1 {
		goto c
	}
	J = b & 3
	if uint32(b) < 4 {
		r = 0
		goto p
	}
	i = 0
q:
	j = I + i
	k = e + i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aj)
	K = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k+K))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(j+K))) = uint8(al)
	L = 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k+L))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(j+L))) = uint8(an)
	N = 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k+N))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(j+N))) = uint8(ap)
	q = i + 4
	if b&2147483644 != q {
		i = q
		goto q
	}
	if J == 0 {
		goto c
	}
	r = q
p:
	s = e + r
	O = J
	t = I + r
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[66]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ar)
	P = 1
	Q = O + -1
	if Q != 0 {
		s = s + P
		O = Q
		t = t + P
		goto r
	}
c:
	return c
j:
	z = 20
	goto k
}
func Fn3275(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var o, d, p, c, e, a, g, h, i, j, k, q, l, n, r, f int32
	o = m.G0
	d = o - 16
	m.G0 = d
	if l3 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l3+8)))
	e = p
a:
	a = 0
	g = Fn4243(m, l1, l2, a, l3, 20228036, a, 1, a, a, d+12)
	b = m.M
	if g == a {
		f = a
		goto b
	}
	h = g
	i = e
d:
	j = 0
	if l2 == j-i {
		n = j
		goto e
	}
	k = 0
	q = *(*int32)(unsafe.Add(b, uint32(h)))
	l = Fn2162(m, q)
	b = m.M
	if l < k {
		f = k
		goto b
	}
	n = l
e:
	r = Fn3164(m, l0, n)
	b = m.M
	f = r
b:
	m.G0 = d + 16
	return f
c:
	c = 0
	if l1 == c {
		e = c
		goto a
	}
	if uint32(l2) < 2 {
		h = l1
		i = c
		goto d
	}
	e = c
	goto a
}
func Fn3280(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, R, e, v, S, T, U, d, V, w, x, W, X, c, y int32
	var z, A, B, f, g, h, Y, Z, C, aa, ab, D, ac, ad, E, ae int32
	var af, l, n, o, F, p, ag, ah, G, H, I, J, i, j, k, ai int32
	var aj, K, ak, al, L, am, an, N, ao, ap, q, r, s, O, t, aq int32
	var ar, P, Q, as int32
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if u&64 == 0 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if u&32 == 0 {
		goto e
	}
	e = l0 + 20
f:
	if b != 0 {
		goto g
	}
	c = 20276568
a:
	if c != 0 {
		goto h
	}
	return 0
d:
	as = Fn3252(m, l0, 1419)
	a = m.M
	return as
e:
	R = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e = R
	goto f
h:
	y = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if y&32 == 0 {
		goto i
	}
	if y&64 != 0 {
		goto j
	}
	z = 28
k:
	A = c + z
	if b < 1 {
		goto b
	}
	B = b & 3
	if uint32(b) < 4 {
		n = 0
		goto l
	}
	f = 0
m:
	g = A + f
	h = e + f
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(Z)
	C = 1
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(h+C))))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(g+C))) = uint8(ab)
	D = 2
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(h+D))))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(g+D))) = uint8(ad)
	E = 3
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(h+E))))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(g+E))) = uint8(af)
	l = f + 4
	if b&2147483644 != l {
		f = l
		goto m
	}
	if B == 0 {
		goto b
	}
	n = l
l:
	o = e + n
	F = B
	p = A + n
n:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(ah)
	G = 1
	H = F + -1
	if H != 0 {
		o = o + G
		F = H
		p = p + G
		goto n
	}
b:
	return c
g:
	v = 1
	if !(-1 < b) {
		S = 0
		T = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, T, 16786371)
		a = m.M
		c = S
		goto a
	}
	if !(uint32(b) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(v))%32)))) {
		U = Fn4136(m)
		a = m.M
		c = U
		goto a
	}
	d = Fn2371(m, 20+v*(b+1))
	a = m.M
	if d == 0 {
		V = Fn4136(m)
		a = m.M
		c = V
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20226624
	w = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = w + 1
o:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	x = d + 16
	W = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = W&-256 | 4 | 64 | 32
	X = 0
	*(*uint8)(unsafe.Add(a, uint32(d+20+b))) = uint8(X)
	c = d
	goto a
i:
	I = *(*int32)(unsafe.Add(a, uint32(c+28)))
	if b < 1 {
		goto c
	}
	J = b & 3
	if uint32(b) < 4 {
		r = 0
		goto p
	}
	i = 0
q:
	j = I + i
	k = e + i
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(aj)
	K = 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(k+K))))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(j+K))) = uint8(al)
	L = 2
	am = int32(*(*uint8)(unsafe.Add(a, uint32(k+L))))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(j+L))) = uint8(an)
	N = 3
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(k+N))))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(j+N))) = uint8(ap)
	q = i + 4
	if b&2147483644 != q {
		i = q
		goto q
	}
	if J == 0 {
		goto c
	}
	r = q
p:
	s = e + r
	O = J
	t = I + r
r:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+uint32(_consts[67]))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(ar)
	P = 1
	Q = O + -1
	if Q != 0 {
		s = s + P
		O = Q
		t = t + P
		goto r
	}
c:
	return c
j:
	z = 20
	goto k
}
func Fn3302(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, z, A, B, d, C, D, E, l, F, e, n, G, H, o int32
	var f, p, q, i, b, j, r, s, I, t, J, K, u, v, w, x int32
	var L, g, k int32
	var h int64
	_ = F
	y = m.G0
	c = y - 48
	m.G0 = c
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&16 != 0 {
		goto f
	}
	B = m.G0
	d = B - 16
	m.G0 = d
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if l1 != 20199788 {
		goto g
	}
	l = 16921210
h:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(d))) = 16965716
	F = Fn4102(m, C, 16849158, d)
	a = m.M
	m.G0 = d + 16
	k = 0
d:
	m.G0 = c + 48
	return k
f:
	e = c + 12
	h = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(c+40))) = 127
	n = 0
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	H = Fn2978(m, c+12, l0, l1, n, G)
	a = m.M
	if H != -1 {
		goto i
	}
	o = c + 12
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
a:
	k = n
	goto d
g:
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	l = E
	goto h
i:
	i = c + 12
	b = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(c+32)))
	if j != 0 {
		goto j
	}
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	I = Fn3035(m)
	a = m.M
	g = I
c:
	k = g
	goto d
j:
	t = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	J = int32(*(*uint8)(unsafe.Add(a, uint32(c+45))))
	if J != t {
		g = b
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if K != j {
		goto k
	}
	x = b
l:
	L = Fn3039(m, x)
	a = m.M
	g = L
	goto c
k:
	u = Fn3040(m, b, j)
	a = m.M
	if u != 0 {
		x = u
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	g = 0
	goto c
}
func Fn3319(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, d, n, D, f, o, p, e, q, E, F, r, G, s, H int32
	var t, I, J, K, u, v, L, w, x, y, k, N, b, g, O, P int32
	var Q, h, z, l, R, c, i, S, T, U, j, A int32
	B = 0
	C = m.G0
	d = C - 32
	m.G0 = d
	n = 20293796
	D = m.G0
	f = D - 16
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(o+56)))
	if p == B {
		goto d
	}
	e = p
e:
	q = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < q {
		goto f
	}
	if q == 1 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+28)))
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	r = F & -2
	G = *(*int32)(unsafe.Add(a, uint32(r+120)))
	if uint32(r+G<<1+128) <= uint32(E) {
		goto c
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if s != 0 {
		e = s
		goto e
	}
d:
	H = *(*int32)(unsafe.Add(a, uint32(o+8)))
	t = H + 3844
g:
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	J = Fn507(m, I, n, f+12)
	a = m.M
	if J != 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, _consts[18]))
	Fn4110(m, K, n)
	a = m.M
h:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	m.G0 = f + 16
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = u
	w = 16891893
	x = 16
	y = d + x
	k = 0
	N = m.G0
	b = N - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	g = Fn4647(m, w, k)
	a = m.M
	if g < k {
		h = k
		goto a
	}
	if g != 0 {
		goto j
	}
	h = 20199788
a:
	m.G0 = b + 16
	A = h
k:
	m.G0 = d + 32
	return A
c:
	t = e + 16
	goto g
i:
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 20276568
	z = 17038945
	l = 0
	R = m.G0
	c = R - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = Fn4647(m, z, l)
	a = m.M
	if i < l {
		j = l
		goto b
	}
	if i != 0 {
		goto l
	}
	j = 20199788
b:
	m.G0 = c + 16
	A = j
	goto k
j:
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = O
	if g == 1 {
		P = Fn4648(m, b+8, b+4)
		a = m.M
		h = P
		goto a
	}
	Q = Fn4649(m, b+8, b+4, 0, g)
	a = m.M
	h = Q
	goto a
l:
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = S
	if i == 1 {
		T = Fn4648(m, c+8, c+4)
		a = m.M
		j = T
		goto b
	}
	U = Fn4649(m, c+8, c+4, 0, i)
	a = m.M
	j = U
	goto b
}
func Fn3333(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	b = 0
a:
	return b
}
func Fn3407(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, c, g, h, d, e, f, i int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20199788 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c < 1 {
		goto a
	}
	if 1073741823 < uint32(c) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
c:
	if l2 != 0 {
		goto d
	}
	g = Fn511(m, b, l1)
	a = m.M
	d = g
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	return d
a:
	i = *(*int32)(unsafe.Add(a, _consts[68]))
	Fn4115(m, i, 16804332)
	a = m.M
	return -1
d:
	h = Fn509(m, b, l1, l2)
	a = m.M
	d = h
	goto e
}
func Fn3438(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, D, h, n, E, i, o, F, G, p, H, I, q, J, K, L int32
	var N, c, r, O, j, s, P, Q, t, R, S, u, T, U, V, W int32
	var d, v, X, k, w, Y, Z, x, aa, ab, y, ac, ad, ae, af, e int32
	var z, ag, l, A, ah, ai, B, aj, ak, C, al, am, an, ao, f, g int32
	_, _, _, _ = L, V, ae, an
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	if b == 0 {
		D = *(*int32)(unsafe.Add(a, _consts[70]))
		Fn4115(m, D, 16867002)
		a = m.M
		return -1
	}
	h = -1
	if b+5560 == 0 {
		g = h
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[69])))
	E = m.G0
	i = E - 16
	m.G0 = i
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 20199196 {
		goto f
	}
	F = Fn2626(m, o, 20199196)
	a = m.M
	if F != 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, G, 16924663)
	a = m.M
	c = -1
b:
	m.G0 = i + 16
	if c < 0 {
		g = h
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[71])))
	O = m.G0
	j = O - 16
	m.G0 = j
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 20199196 {
		goto g
	}
	P = Fn2626(m, s, 20199196)
	a = m.M
	if P != 0 {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, Q, 16924663)
	a = m.M
	d = -1
c:
	m.G0 = j + 16
	if d < 0 {
		g = h
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[72])))
	X = m.G0
	k = X - 16
	m.G0 = k
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if w == 20199196 {
		goto h
	}
	Y = Fn2626(m, w, 20199196)
	a = m.M
	if Y != 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, Z, 16924663)
	a = m.M
	e = -1
d:
	m.G0 = k + 16
	if e < 0 {
		g = h
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[73])))
	ag = m.G0
	l = ag - 16
	m.G0 = l
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A == 20199196 {
		goto i
	}
	ah = Fn2626(m, A, 20199196)
	a = m.M
	if ah != 0 {
		goto i
	}
	ai = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, ai, 16924663)
	a = m.M
	f = -1
e:
	m.G0 = l + 16
	g = f >> 31
a:
	return g
f:
	if n != 0 {
		goto j
	}
	p = -1
	H = Fn4116(m)
	a = m.M
	if H != 0 {
		c = p
		goto b
	}
	I = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, I, 16987568)
	a = m.M
	c = p
	goto b
j:
	q = Fn2104(m, l0)
	a = m.M
	if q == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[2]))
		K = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(i))) = K
		L = Fn4102(m, J, 16965560, i)
		a = m.M
		c = -1
		goto b
	}
	N = Fn1869(m, q, 16810151, n)
	a = m.M
	c = N
	goto b
g:
	if r != 0 {
		goto k
	}
	t = -1
	R = Fn4116(m)
	a = m.M
	if R != 0 {
		d = t
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, S, 16987568)
	a = m.M
	d = t
	goto c
k:
	u = Fn2104(m, l0)
	a = m.M
	if u == 0 {
		T = *(*int32)(unsafe.Add(a, _consts[2]))
		U = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(j))) = U
		V = Fn4102(m, T, 16965560, j)
		a = m.M
		d = -1
		goto c
	}
	W = Fn1869(m, u, 16782103, r)
	a = m.M
	d = W
	goto c
h:
	if v != 0 {
		goto l
	}
	x = -1
	aa = Fn4116(m)
	a = m.M
	if aa != 0 {
		e = x
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ab, 16987568)
	a = m.M
	e = x
	goto d
l:
	y = Fn2104(m, l0)
	a = m.M
	if y == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[2]))
		ad = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = ad
		ae = Fn4102(m, ac, 16965560, k)
		a = m.M
		e = -1
		goto d
	}
	af = Fn1869(m, y, 16881697, v)
	a = m.M
	e = af
	goto d
i:
	if z != 0 {
		goto m
	}
	B = -1
	aj = Fn4116(m)
	a = m.M
	if aj != 0 {
		f = B
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ak, 16987568)
	a = m.M
	f = B
	goto e
m:
	C = Fn2104(m, l0)
	a = m.M
	if C == 0 {
		al = *(*int32)(unsafe.Add(a, _consts[2]))
		am = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = am
		an = Fn4102(m, al, 16965560, l)
		a = m.M
		f = -1
		goto e
	}
	ao = Fn1869(m, C, 16787192, z)
	a = m.M
	f = ao
	goto e
}
func Fn3458(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var s, t, g, h, d, i, j, u, v, c, k, e, f, l, n, o int32
	var p, q, w, x, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, t, 16907334)
		a = m.M
		return s
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l10+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(u) < uint32(j) {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = v
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	w = Fn4136(m)
	a = m.M
	b = w
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 3
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l9
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l8
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	x = *(*int32)(unsafe.Add(a, uint32(l10+4)))
	r = *(*int32)(unsafe.Add(a, uint32(x+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l10+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3462(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, t, 16848667)
		a = m.M
		return s
	}
	if l2 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, v, 16848627)
		a = m.M
		return u
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l7+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < uint32(j) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = x
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	y = Fn4136(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 7
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l7+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l7+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3464(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, t, 16889931)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, v, 16889972)
		a = m.M
		return u
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l8+h)))
	i = *(*int32)(unsafe.Add(a, uint32(d+h)))
	j = i + g
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < uint32(j) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = i
	o = j
	p = x
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	y = Fn4136(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 9
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l8+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + g
	p = e
	goto b
}
func Fn3502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, t, u, v, g, d, h, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, t, 16887279)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, v, 16887237)
		a = m.M
		return u
	}
	g = 4
	d = *(*int32)(unsafe.Add(a, uint32(l8+g)))
	h = *(*int32)(unsafe.Add(a, uint32(d+g)))
	i = 40
	j = h + i
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(w) < uint32(j) {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	l = d
	n = h
	o = j
	p = x
b:
	*(*int32)(unsafe.Add(a, uint32(l+4))) = o
	q = p + n
	if q != 0 {
		goto c
	}
d:
	y = Fn4136(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 19
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l8+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l8+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2361(m, 8208)
	a = m.M
	if c == 0 {
		goto d
	}
	k = 8
	*(*int32)(unsafe.Add(a, uint32(c+k))) = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = 8192
	e = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	*(*int32)(unsafe.Add(a, uint32(d+k))) = c
	f = (c+23)&-8 - e
	*(*int32)(unsafe.Add(a, uint32(c+4))) = f
	l = c
	n = f
	o = f + i
	p = e
	goto b
}
func Fn3587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, g, h, d, i, j, e, k, l, b int32
	_ = l
	f = m.G0
	c = f - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	d = Fn585(m, h, l1, g)
	a = m.M
	switch d + 1 {
	case 0:
		b = d
	case 1:
		i = *(*int32)(unsafe.Add(a, uint32(l0+424)))
		j = *(*int32)(unsafe.Add(a, _consts[0]))
		e = Fn585(m, j, l1, i)
		a = m.M
		switch e + 1 {
		case 0:
			b = e
		case 1:
			*(*int32)(unsafe.Add(a, uint32(c))) = l1
			k = *(*int32)(unsafe.Add(a, _consts[5]))
			l = Fn4102(m, k, 16981837, c)
			a = m.M
			b = -1
		default:
			*(*int32)(unsafe.Add(a, uint32(l2))) = 2
			b = 0
		}
	default:
		*(*int32)(unsafe.Add(a, uint32(l2))) = 1
		b = 0
	}
	m.G0 = c + 16
	return b
}
func Fn3739(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, b, f, d, g, h, i, e int32
	c = l0 + 164
	b = *(*int32)(unsafe.Add(a, uint32(c)))
	f = *(*int32)(unsafe.Add(a, _consts[74]))
	d = 2
	*(*int32)(unsafe.Add(a, uint32(c))) = b + f<<(uint(d)%32)
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+28))) = 17486280
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b+36))) = g
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 20199789
	h = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(b+32))) = b + h<<(uint(d)%32) + 44
	i = *(*int32)(unsafe.Add(a, _consts[76]))
	if i < 1073741824 {
		e = 17486152
	} else {
		e = 17486153
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	return b
}
func Fn3744(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var Q, e, u, v, R, p, w, j, x, y, f, z, A, S, T, U int32
	var B, c, q, d, V, C, r, s, W, k, X, D, Y, g, E, F int32
	var h, l, G, H, I, t, J, Z, aa, K, L, ab, i, ac, ad, ae int32
	var af, ag, b, n, ah, ai, aj, ak, N, o, O, P int32
	_ = ai
	Q = m.G0
	e = Q - 16
	m.G0 = e
	if l3 == 0 {
		goto b
	}
	u = Fn3113(m, l3, 0)
	a = m.M
	if u == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	v = 0
	R = m.G0
	p = R - 16
	m.G0 = p
	w = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = e
	if j == v {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = y
	if y != 0 {
		goto d
	}
	Fn2143(m, j)
	a = m.M
d:
	f = Fn3063(m, l2, e)
	a = m.M
	if f == 0 {
		goto e
	}
	Fn4106(m, l0, l1, f)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto e
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto e
	}
	Fn2143(m, f)
	a = m.M
e:
	m.G0 = p + 16
	S = *(*int32)(unsafe.Add(a, _consts[77]))
	if l1 != S {
		goto b
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	B = U + 88
	c = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = T
	q = 0
	d = *(*int32)(unsafe.Add(a, _consts[77]))
	if c == q {
		b = q
		goto a
	}
	if d == 0 {
		b = q
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(d+4)))
	C = *(*int32)(unsafe.Add(a, uint32(V+84)))
	if C&67108864 == 0 {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	W = Fn3720(m, s, 2)
	a = m.M
	if W == r {
		goto j
	}
	k = s + 88
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	D = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = D
	Y = *(*int32)(unsafe.Add(a, _consts[17]))
	g = Fn3051(m, 16925332)
	a = m.M
	if g == D {
		goto f
	}
	Fn4106(m, s, Y, g)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto f
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto f
	}
	Fn2143(m, g)
	a = m.M
f:
	h = 0
	Fn4118(m, 16925283, h)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	if l == h {
		b = h
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		b = h
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		b = h
		goto a
	}
	Fn2143(m, l)
	a = m.M
	n = 0
g:
	if n == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if ah != 0 {
		goto h
	}
	ai = Fn2170(m, c, 20296084, l3)
	a = m.M
h:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[0]))
	N = ak + 88
	o = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	if o == aj {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < O {
		goto b
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = P
	if P != 0 {
		goto b
	}
	Fn2143(m, o)
	a = m.M
b:
	m.G0 = e + 16
	return
a:
	n = b
	goto g
i:
	L = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if ab&64 != 0 {
		goto k
	}
	i = c
l:
	ac = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	if -1 < ad {
		goto c
	}
	if -1 < C {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if ae&1073741824 == 0 {
		goto c
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if af&64 == 0 {
		goto c
	}
	ag = Fn2626(m, i, d)
	a = m.M
	n = ag
	goto g
j:
	I = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if I < 1 {
		b = r
		goto a
	}
	t = d + 16
	J = I
m:
	Z = *(*int32)(unsafe.Add(a, uint32(t)))
	aa = Fn4117(m, c, Z)
	a = m.M
	if aa != 0 {
		goto n
	}
	K = J + -1
	if K == 0 {
		b = r
		goto a
	}
	t = t + 4
	J = K
	goto m
n:
	n = 1
	goto g
c:
	b = base.B2i32(i == d)
	goto a
k:
	i = L
	goto l
}
func Fn3883(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, g, h, i, e, j, k, l, f, n, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = b & 32
	switch int32(uint32(b)>>2)&7 + -1 {
	case 0:
		if c == 0 {
			h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
			return i
		}
		if b&64 != 0 {
			d = 20
		} else {
			d = 28
		}
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
		return g
	case 1:
		if c == 0 {
			k = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			l = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
			return l
		}
		if b&64 != 0 {
			e = 20
		} else {
			e = 28
		}
		j = int32(*(*uint16)(unsafe.Add(a, uint32(l0+e))))
		return j
	default:
		if c == 0 {
			o = *(*int32)(unsafe.Add(a, uint32(l0+28)))
			p = *(*int32)(unsafe.Add(a, uint32(o)))
			return p
		}
		if b&64 != 0 {
			f = 20
		} else {
			f = 28
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
		return n
	}
}
func Fn3937(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var x, g, y, z, c, h, A, B, b, i, j, C, k, D, E, F int32
	var l, G, H, n, I, J, o, K, p, q, L, r, N, s, f, t int32
	var u, d, v, w, e int32
	x = m.G0
	g = x - 16
	m.G0 = g
	y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if y != 0 {
		e = 0
	} else {
		*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
		z = m.G0
		c = z - 48
		m.G0 = c
		h = c + 12
		Fn2993(m, h)
		a = m.M
		A = Fn3064(m, h, l2, l3)
		a = m.M
		if -1 < A {
			B = Fn3010(m, c+12)
			a = m.M
			b = B
		} else {
			Fn2997(m, c+12)
			a = m.M
			b = 0
		}
		m.G0 = c + 48
		if b != 0 {
			i = *(*int32)(unsafe.Add(a, uint32(l0)))
			j = *(*int32)(unsafe.Add(a, uint32(l1)))
			C = *(*int32)(unsafe.Add(a, uint32(l1)+8))
			k = 1
			D = *(*int32)(unsafe.Add(a, uint32(l1)+4))
			E = *(*int32)(unsafe.Add(a, uint32(l1)+12))
			F = *(*int32)(unsafe.Add(a, uint32(l0+64)))
			l = 0
			G = *(*int32)(unsafe.Add(a, _consts[78]))
			H = Fn3418(m, G, b, i, j, F, l)
			a = m.M
			if -1 < H {
				d = l
			} else {
				n = 0
				I = *(*int32)(unsafe.Add(a, _consts[78]))
				J = *(*int32)(unsafe.Add(a, _consts[0]))
				o = *(*int32)(unsafe.Add(a, uint32(J+88)))
				if o == n {
					p = n
				} else {
					K = *(*int32)(unsafe.Add(a, uint32(o+4)))
					p = K
				}
				q = -1
				L = Fn4117(m, p, I)
				a = m.M
				if L == 0 {
					d = q
				} else {
					r = 0
					N = *(*int32)(unsafe.Add(a, _consts[0]))
					s = N + 88
					f = *(*int32)(unsafe.Add(a, uint32(s)))
					*(*int32)(unsafe.Add(a, uint32(s))) = r
					if f == r {
					} else {
						t = *(*int32)(unsafe.Add(a, uint32(f)))
						if 1073741823 < t {
						} else {
							u = t + -1
							*(*int32)(unsafe.Add(a, uint32(f))) = u
							if u != 0 {
							} else {
								Fn2143(m, f)
								a = m.M
							}
						}
					}
					Fn4160(m, b, i, j, C+k, D, E+k)
					a = m.M
					d = q
				}
			}
			v = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < v {
				e = d
			} else {
				w = v + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = w
				if w != 0 {
					e = d
				} else {
					Fn2143(m, b)
					a = m.M
					e = d
				}
			}
		} else {
			e = -1
		}
	}
	m.G0 = g + 16
	return e
}
func Fn3982(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, e, f, g, c, h, i, j int32
	var k int64
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = k
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = j
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = k
	return j
}
func Fn4022(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, l, n, E, F, b, o, p, k, q, r, s, h, t, d int32
	var u, v, G, H, w, I, e, i, x, g, J, K, j, y, z, A int32
	var B, C, D int32
	f = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	E = *(*int32)(unsafe.Add(a, uint32(l+4)))
	F = m.G0
	b = F - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = n + E
	o = Fn1557(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = o
	if o == f {
		h = f
		goto d
	}
	p = Fn4620(m, b+12)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)+40))
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < q {
		goto e
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	if r != 0 {
		goto e
	}
	Fn2143(m, k)
	a = m.M
e:
	s = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if s == 0 {
		h = p
		goto d
	}
	Fn2364(m, s)
	a = m.M
	h = p
d:
	m.G0 = b + 48
	if h != 0 {
		goto a
	}
	t = c + 88
	d = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	u = 16953472
	v = Fn12684(m, u)
	a = m.M
	if -1 < v {
		goto f
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, H, 16901505)
	a = m.M
	e = G
g:
	if e == 0 {
		goto b
	}
	i = Fn4109(m, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x != -5524 {
		goto h
	}
	Fn4126(m)
	a = m.M
i:
	K = *(*int32)(unsafe.Add(a, _consts[5]))
	j = K
c:
	Fn4106(m, c, j, e)
	a = m.M
	Fn4129(m, c, i)
	a = m.M
	if d == 0 {
		goto j
	}
	y = Fn4109(m, c)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
k:
	Fn1101(m, y, d)
	a = m.M
	Fn4099(m, c, y)
	a = m.M
j:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
b:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	if D != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
a:
	return h
f:
	w = 0
	I = Fn3049(m, u, v, 1, w, w)
	a = m.M
	e = I
	goto g
h:
	g = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[79])))
	if g == 0 {
		goto i
	}
	if i == 0 {
		j = g
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if J != g {
		j = g
		goto c
	}
	Fn4099(m, c, i)
	a = m.M
	j = g
	goto c
}
func Fn4050(m *base.Module, l0 int32) {
	a := m.M
	var c, d, e, f, g int32
	var h, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if c == 0 {
	} else {
		Fn2360(m, c)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d == 0 {
	} else {
		Fn2360(m, d)
		a = m.M
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == 0 {
	} else {
		Fn2360(m, e)
		a = m.M
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f == 0 {
	} else {
		Fn2360(m, f)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g == 0 {
	} else {
		Fn2360(m, g)
		a = m.M
	}
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	Fn2360(m, l0)
	a = m.M
	return
}
func Fn4087(m *base.Module, l0 int32) {
	a := m.M
	var b, k, l, c, n, o, d, p, q, C, i, r, e, s, f, t int32
	var u, D, v, w, E, j, x, y, g, z, h, A, B int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80]))) = 0
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81]))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79]))) = 0
		p = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < p {
		} else {
			q = p + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = q
			if q != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82])))
	if C == 0 {
	} else {
		i = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82]))) = i
		r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83])))
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))) = i
		if r == i {
		} else {
			e = r
			for {
				s = *(*int32)(unsafe.Add(a, uint32(e+4)))
				f = *(*int32)(unsafe.Add(a, uint32(e+12)))
				if f == 0 {
				} else {
					t = *(*int32)(unsafe.Add(a, uint32(f)))
					if 1073741823 < t {
					} else {
						u = t + -1
						*(*int32)(unsafe.Add(a, uint32(f))) = u
						if u != 0 {
						} else {
							Fn2143(m, f)
							a = m.M
						}
					}
				}
				Fn2360(m, e)
				a = m.M
				if s != 0 {
					e = s
					continue
				}
				break
				break
			}
		}
	}
	D = *(*int32)(unsafe.Add(a, _consts[84]))
	if l0 != D {
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0+3720)))
		w = v + 956
		E = *(*int32)(unsafe.Add(a, uint32(w)))
		if E == 0 {
		} else {
			j = 0
			*(*int32)(unsafe.Add(a, uint32(w))) = j
			x = v + 964
			y = *(*int32)(unsafe.Add(a, uint32(x)))
			*(*int32)(unsafe.Add(a, uint32(x))) = j
			if y == j {
			} else {
				g = y
				for {
					z = *(*int32)(unsafe.Add(a, uint32(g+4)))
					h = *(*int32)(unsafe.Add(a, uint32(g+12)))
					if h == 0 {
					} else {
						A = *(*int32)(unsafe.Add(a, uint32(h)))
						if 1073741823 < A {
						} else {
							B = A + -1
							*(*int32)(unsafe.Add(a, uint32(h))) = B
							if B != 0 {
							} else {
								Fn2143(m, h)
								a = m.M
							}
						}
					}
					Fn2360(m, g)
					a = m.M
					if z != 0 {
						g = z
						continue
					}
					break
					break
				}
			}
		}
	}
	return
}
func Fn4111(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, c, g, h, k, l, b, n, i, j int32
	d = 0
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	f = e + 88
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = d
	if c == d {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[85]))
	b = Fn861(m, l, l0)
	a = m.M
	if b == k {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(b+4)))
		Fn4106(m, e, n, b)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn4221(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, y, i, c, z, A, B, j, C, D, k, l, n, e, o, E int32
	var f, F, p, g, d, q, G, r, s, H, I, t, J, h, K, L int32
	var b, u, v int32
	var w int64
	_, _ = x, B
	if !(-1 < l1) {
		x = 0
		y = m.G0
		i = 16
		c = y - i
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = 16962569
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2056
		z = *(*int32)(unsafe.Add(a, _consts[0]))
		A = *(*int32)(unsafe.Add(a, _consts[2]))
		B = Fn4107(m, z, A, 16881121, c)
		a = m.M
		m.G0 = c + i
		return 0
	}
	j = 0
	C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = 3
	l = (C + D*l1 + k) & -4
	n = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	e = (int32(uint32(n)>>14)&1 + base.B2i32(n&24 != j)) << (uint(k) % 32)
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if uint32(l) <= uint32(e^2147483647) {
		goto c
	}
	E = Fn1131(m, o)
	a = m.M
	b = E
b:
	if b == 0 {
		v = j
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
e:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	v = b
d:
	return v
c:
	f = Fn2371(m, e+l)
	a = m.M
	if f == 0 {
		F = Fn1131(m, o)
		a = m.M
		b = F
		goto b
	}
	w = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = w
	p = f + e
	*(*int64)(unsafe.Add(a, uint32(p+-8))) = w
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	d = *(*int32)(unsafe.Add(a, uint32(g+8)))
	q = d + 3752
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	r = G + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = r
	s = *(*int32)(unsafe.Add(a, uint32(d+3748)))
	if r <= s {
		goto a
	}
	if s == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d+3732)))
	if H == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d+3808)))
	if I != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if t == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if J != 0 {
		goto a
	}
f:
	h = g + 12
	K = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if K&16 != 0 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = L | 16
a:
	b = p
	goto b
}
func Fn4251(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, b, h, i, c, j, k, l, n, o, e, f, p, d, q, r int32
	var s int32
	_, _ = k, r
	g = m.G0
	b = g - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h != 40 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	i = m.G0
	c = i - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	if 2147483646 < uint32(l3) {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	k = Fn12660(m, l2, l3, 16857667, j)
	a = m.M
	if l3 == 0 {
		goto c
	}
b:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+l3+-1))) = uint8(l)
c:
	m.G0 = c + 16
d:
	m.G0 = b + 32
	return l2
a:
	if l1 != 20199788 {
		goto e
	}
	e = 16921210
f:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	f = 16
	p = m.G0
	d = p - f
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + f
	if 2147483646 < uint32(l3) {
		goto g
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = Fn12660(m, l2, l3, 16849174, q)
	a = m.M
	if l3 == 0 {
		goto h
	}
g:
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(l2+l3+-1))) = uint8(s)
h:
	m.G0 = d + 16
	goto d
e:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = *(*int32)(unsafe.Add(a, uint32(n+12)))
	e = o
	goto f
}
func Fn4254(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, h, e, i, f, j, k, l, d int32
	c = 0
	g = m.G0
	b = g - 48
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(h+80)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = c
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	if e == c {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16800589
	d = -1
b:
	m.G0 = b + 48
	return d
a:
	f = 0
	j = Fn515(m, l0, b+4, f)
	a = m.M
	if j != f {
		*(*int32)(unsafe.Add(a, uint32(l2))) = 16800679
		d = -1
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn514(m, b+4)
	a = m.M
	d = l
	goto b
}
func Fn4278(m *base.Module) int32 {
	a := m.M
	var o, b, E, F, G, H, I, J, p, K, L, q, N, O, P, Q int32
	var R, S, r, T, U, d, j, c, k, s, e, t, u, v, V, w int32
	var W, l, g, X, x, h, Y, y, z, i, Z, aa, ab, ac, A, ad int32
	var ae, af, ag, B, ah, ai, C, aj, D, f, n int32
	_, _ = X, Y
	o = 0
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	E = Fn5114(m)
	a = m.M
	F = *(*int32)(unsafe.Add(a, _consts[86]))
	if base.B2i32(E == F) == 0 {
		n = o
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	H = *(*int32)(unsafe.Add(a, _consts[84]))
	if G != H {
		n = o
		goto d
	}
	I = Fn5114(m)
	a = m.M
	J = *(*int32)(unsafe.Add(a, _consts[86]))
	if base.B2i32(I == J) == 0 {
		goto a
	}
	p = b + 8
	K = *(*int32)(unsafe.Add(a, uint32(p)))
	L = *(*int32)(unsafe.Add(a, _consts[84]))
	if K != L {
		goto a
	}
	q = b + 12
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N & -3
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = Fn5114(m)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, _consts[86]))
	if base.B2i32(P == Q) == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, _consts[84]))
	if O != R {
		goto a
	}
	S = Fn6923(m, b)
	a = m.M
	if -1 < S {
		goto a
	}
	r = b + 12
	T = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = T | 2
	return -1
d:
	return n
a:
	U = m.G0
	d = U - 16
	m.G0 = d
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = j + 20
	k = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if k != 0 {
		goto e
	}
	s = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(s)
	e = j + 16
	if k == 0 {
		goto g
	}
	Fn4609(m, c)
	a = m.M
g:
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if t == 0 {
		goto h
	}
	u = 12
	v = t + u
	V = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = V | 4
	w = b + u
	W = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = W & -5
	l = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	X = base.B2i32(g == 1)
	if g == 1 {
		goto i
	}
	x = g
j:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
	if g == 1 {
		f = l
		goto b
	}
	Fn4610(m, c)
	a = m.M
	f = l
b:
	m.G0 = d + 16
	n = f
	goto d
e:
	s = k
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	Y = base.B2i32(h == 1)
	if h == 1 {
		goto k
	}
	y = h
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(y)
	if h == 1 {
		goto m
	}
	Fn4610(m, c)
	a = m.M
m:
	z = 12
	i = b + z
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Z & -5
	aa = Fn4277(m, e, d+z)
	a = m.M
	if aa == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	ab = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ab | 4
	f = -1
	goto b
i:
	x = l
	goto j
k:
	y = 0
	goto l
n:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ac < 1 {
		goto o
	}
	A = b + 12
	ad = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = ad | 4
o:
	ae = Fn4828(m)
	a = m.M
	if ae == 0 {
		goto c
	}
	af = Fn4808(m)
	a = m.M
	if j != af {
		goto c
	}
	ag = Fn4277(m, 20246132, d+12)
	a = m.M
	if ag == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 0
	B = b + 12
	ah = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ah | 4
	f = -1
	goto b
c:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	f = D
	goto b
p:
	ai = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ai < 1 {
		goto c
	}
	C = b + 12
	aj = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = aj | 4
	goto c
}
func Fn4315(m *base.Module, l0 int32) {
	a := m.M
	var b, g, d, h, e, q, i, j, r, s, t, k, u, v, f, l int32
	var c, n, o, p, w, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		g = l0 + -8
		d = *(*int32)(unsafe.Add(a, uint32(g)))
		if d == 0 {
		} else {
			h = -4
			e = l0 + h
			q = *(*int32)(unsafe.Add(a, uint32(e)))
			i = q & h
			*(*int32)(unsafe.Add(a, uint32(i))) = d
			j = d + 4
			r = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = r&3 | i
			s = 0
			*(*int32)(unsafe.Add(a, uint32(g))) = s
			t = *(*int32)(unsafe.Add(a, _consts[8]))
			k = t + 3824
			u = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = u + -1
			v = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
		}
		if b < 1 {
		} else {
			f = b<<2 + l0 + 12
			l = b + 1
			for {
				c = *(*int32)(unsafe.Add(a, uint32(f)))
				if c == 0 {
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < n {
					} else {
						o = n + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = o
						if o != 0 {
						} else {
							Fn2143(m, c)
							a = m.M
						}
					}
				}
				p = l + -1
				if 1 < uint32(p) {
					f = f + -4
					l = p
					continue
				}
				break
				break
			}
		}
		w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		x = *(*int32)(unsafe.Add(a, uint32(w+160)))
		m.T0[x].(func(*base.Module, int32))(m, l0)
		a = m.M
	}
	return
}
func Fn4374(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, i, c, g, h, j int32
	if l0 == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if d == 0 {
		} else {
			b = *(*int32)(unsafe.Add(a, uint32(d)))
			if b == 0 {
			} else {
				e = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < e {
				} else {
					f = e + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = f
					if f != 0 {
					} else {
						Fn2143(m, b)
						a = m.M
					}
				}
			}
			*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
		}
		i = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = *(*int32)(unsafe.Add(a, uint32(i+16)))
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					Fn2143(m, c)
					a = m.M
				}
			}
		}
		j = *(*int32)(unsafe.Add(a, uint32(l0)))
		*(*int32)(unsafe.Add(a, uint32(j+16))) = 0
		Fn2360(m, l0)
		a = m.M
	}
	return
}
func Fn4407(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, c, b, k, e, f, d, l int32
	var g int64
	h = *(*int32)(unsafe.Add(a, _consts[87]))
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[88]))
		c = i
		for {
			b = c + 8
			k = *(*int32)(unsafe.Add(a, uint32(j+c)))
			if k != 0 {
				c = b
				continue
			}
			break
			break
		}
		e = 1
		if uint32(e) < uint32(b) {
			f = b
		} else {
			f = e
		}
		d = Fn12721(m, f)
		a = m.M
		if d != 0 {
			if b == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, _consts[88]))
				base.MemoryCopy(m, d, l, b)
			}
			g = 0
			*(*int64)(unsafe.Add(a, uint32(l0))) = g
			*(*int32)(unsafe.Add(a, _consts[87])) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16953999
		*(*int64)(unsafe.Add(a, uint32(l0))) = 1
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16948247
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795567
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn4481(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, as, h, U, i, y, at, au, z, V, A, B, av, W, aw, X int32
	var b, c, ax, ay, az, j, Y, k, C, aA, aB, D, Z, E, F, aC int32
	var aa, aD, ab, d, ac, l, ad, n, G, aE, aF, H, ae, I, J, aG int32
	var af, aH, ag, e, ah, o, ai, p, K, aI, aJ, L, aj, N, O, aK int32
	var ak, aL, al, f, q, P, r, Q, R, S, s, am, t, u, aM, aN int32
	var aO, an, v, ao, aP, g, ap, aq, aQ, aR, T, aS, ar, w int32
	x = 0
	as = *(*int32)(unsafe.Add(a, _consts[89]))
	if as != 0 {
		goto a
	}
	h = 16979053
	Fn12407(m)
	a = m.M
	U = Fn12677(m, h, 61)
	a = m.M
	if U != h {
		goto j
	}
	c = 0
k:
	if c == 0 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch ax + -48 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
a:
	j = 16980414
	Fn12407(m)
	a = m.M
	Y = Fn12677(m, j, 61)
	a = m.M
	if Y != j {
		goto n
	}
	ac = 0
o:
	if ac != 0 {
		w = x
		goto b
	}
	l = 16980423
	Fn12407(m)
	a = m.M
	ad = Fn12677(m, l, 61)
	a = m.M
	if ad != l {
		goto p
	}
	ah = 0
q:
	if ah == 0 {
		goto r
	}
	return 1
b:
	return w
j:
	i = 0
	y = U - h
	at = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[90]))))
	if at != 0 {
		b = i
		goto c
	}
	au = 0
	z = *(*int32)(unsafe.Add(a, _consts[91]))
	if z == au {
		b = i
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if V == 0 {
		b = i
		goto c
	}
	A = V
	B = z + 4
s:
	av = Fn12686(m, h, A, y)
	a = m.M
	if av != 0 {
		goto t
	}
	W = A + y
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if aw == 61 {
		goto u
	}
t:
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if X != 0 {
		A = X
		B = B + 4
		goto s
	}
	b = i
c:
	c = b
	goto k
u:
	b = W + 1
	goto c
m:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if az != 0 {
		goto a
	}
	return 1
l:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ay == 0 {
		w = x
		goto b
	}
	goto a
n:
	k = 0
	C = Y - j
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[92]))))
	if aA != 0 {
		d = k
		goto d
	}
	aB = 0
	D = *(*int32)(unsafe.Add(a, _consts[91]))
	if D == aB {
		d = k
		goto d
	}
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	if Z == 0 {
		d = k
		goto d
	}
	E = Z
	F = D + 4
v:
	aC = Fn12686(m, j, E, C)
	a = m.M
	if aC != 0 {
		goto w
	}
	aa = E + C
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if aD == 61 {
		goto x
	}
w:
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	if ab != 0 {
		E = ab
		F = F + 4
		goto v
	}
	d = k
d:
	ac = d
	goto o
x:
	d = aa + 1
	goto d
r:
	o = 16987125
	Fn12407(m)
	a = m.M
	ai = Fn12677(m, o, 61)
	a = m.M
	if ai != o {
		goto y
	}
	q = 0
z:
	if q == 0 {
		goto A
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[93])))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if r == 0 {
		t = P
		u = r
		goto g
	}
	if r != P&255 {
		t = P
		u = r
		goto g
	}
	Q = q + 1
	R = 16962783
B:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if s == 0 {
		t = S
		u = s
		goto g
	}
	am = 1
	if s == S&255 {
		Q = Q + am
		R = R + am
		goto B
	}
	t = S
	u = s
g:
	if u-t&255 == 0 {
		w = x
		goto b
	}
A:
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if -1 < aM {
		goto C
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	v = aN
i:
	if -1 < v {
		ao = v
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 8
	ao = -1
D:
	aP = m.G0
	g = aP - 32
	m.G0 = g
	ap = Fn12345(m, ao, g+8)
	a = m.M
	if ap != 0 {
		T = ap
		goto h
	}
	aq = 59
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if aQ != 2 {
		T = aq
		goto h
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if aR&36 != 0 {
		T = aq
		goto h
	}
	ar = 1
E:
	m.G0 = g + 32
	w = ar
	goto b
p:
	n = 0
	G = ad - l
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[95]))))
	if aE != 0 {
		e = n
		goto e
	}
	aF = 0
	H = *(*int32)(unsafe.Add(a, _consts[91]))
	if H == aF {
		e = n
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if ae == 0 {
		e = n
		goto e
	}
	I = ae
	J = H + 4
F:
	aG = Fn12686(m, l, I, G)
	a = m.M
	if aG != 0 {
		goto G
	}
	af = I + G
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if aH == 61 {
		goto H
	}
G:
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	if ag != 0 {
		I = ag
		J = J + 4
		goto F
	}
	e = n
e:
	ah = e
	goto q
H:
	e = af + 1
	goto e
y:
	p = 0
	K = ai - o
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(K)+uint32(_consts[96]))))
	if aI != 0 {
		f = p
		goto f
	}
	aJ = 0
	L = *(*int32)(unsafe.Add(a, _consts[91]))
	if L == aJ {
		f = p
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(L)))
	if aj == 0 {
		f = p
		goto f
	}
	N = aj
	O = L + 4
I:
	aK = Fn12686(m, o, N, K)
	a = m.M
	if aK != 0 {
		goto J
	}
	ak = N + K
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if aL == 61 {
		goto K
	}
J:
	al = *(*int32)(unsafe.Add(a, uint32(O)))
	if al != 0 {
		N = al
		O = O + 4
		goto I
	}
	f = p
f:
	q = f
	goto z
K:
	f = ak + 1
	goto f
C:
	aO = Fn12613(m, l0)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if aO == 0 {
		v = an
		goto i
	}
	Fn12614(m, l0)
	a = m.M
	v = an
	goto i
h:
	aS = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = T
	ar = aS
	goto E
}
func Fn4493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, H, b, q, c, r, s, t, d, D, e, f, u, g, v, w int32
	var x, h, E, i, j, y, k, z, A, B, l, F, n, o, C, I int32
	var J, G int32
	_ = J
	p = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, _consts[97])))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c == p {
		e = q
		f = c
		goto a
	}
	if c != q&255 {
		e = q
		f = c
		goto a
	}
	r = l0 + 1
	s = 16795238
e:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if d == 0 {
		e = t
		f = d
		goto a
	}
	D = 1
	if d == t&255 {
		r = r + D
		s = s + D
		goto e
	}
	e = t
	f = d
a:
	if f-e&255 == 0 {
		C = p
		goto d
	}
	u = int32(*(*uint8)(unsafe.Add(a, _consts[98])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g == 0 {
		i = u
		j = g
		goto b
	}
	if g != u&255 {
		i = u
		j = g
		goto b
	}
	v = l0 + 1
	w = 16952913
f:
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if h == 0 {
		i = x
		j = h
		goto b
	}
	E = 1
	if h == x&255 {
		v = v + E
		w = w + E
		goto f
	}
	i = x
	j = h
b:
	if j-i&255 != 0 {
		goto g
	}
	C = 1
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = C
	G = p
h:
	m.G0 = b + 16
	return G
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	J = Fn4102(m, I, 17047923, b)
	a = m.M
	G = -1
	goto h
g:
	y = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 0 {
		n = y
		o = k
		goto c
	}
	if k != y&255 {
		n = y
		o = k
		goto c
	}
	z = l0 + 1
	A = 16877987
j:
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if l == 0 {
		n = B
		o = l
		goto c
	}
	F = 1
	if l == B&255 {
		z = z + F
		A = A + F
		goto j
	}
	n = B
	o = l
c:
	if o-n&255 != 0 {
		goto i
	}
	C = 2
	goto d
}
func Fn4504(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var e, l, b, f, c, n, g, h, i, d, j, k int32
	e = 0
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	f = l0 + 88
	c = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	n = Fn4499(m, l3, l0, l1, l2, l3, 4, b)
	a = m.M
	if n == 0 {
		i = l0 + 88
		d = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = c
		if d == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < j {
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = k
				if k != 0 {
				} else {
					Fn2143(m, d)
					a = m.M
				}
			}
		}
	} else {
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					Fn2143(m, c)
					a = m.M
				}
			}
		}
	}
	m.G0 = b + 32
	return
}
func Fn4524(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, j, e, I, f, J, K, L, d, k, N, l, O, n, P, Q int32
	var R, g, S, T, U, c, b, V, o, W, X, p, Y, q, Z, r int32
	var aa, s, ab, t, ac, u, ad, v, ae, w, af, x, ag, y, ah, z int32
	var ai, A, aj, B, ak, C, h, D, al, E, am, F, G, an, i int32
	_, _ = Q, T
	H = m.G0
	j = 16
	e = H - j
	m.G0 = e
	I = m.G0
	f = I - j
	m.G0 = f
	J = Fn1652(m, l1, f+12)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if K == 0 {
		d = J
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, L, 16791302)
	a = m.M
	d = -1
d:
	m.G0 = f + 16
	if d != -1 {
		goto e
	}
	k = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if l == k {
		n = k
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = O
f:
	if n == 0 {
		goto g
	}
	i = 0
a:
	m.G0 = e + 16
	return i
b:
	an = Fn1647(m, G)
	a = m.M
	i = an
	goto a
c:
	D = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(al+88)))
	if E == D {
		F = D
		goto h
	}
	am = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = am
h:
	if F == 0 {
		goto i
	}
	i = 0
	goto a
e:
	R = m.G0
	g = R - 16
	m.G0 = g
	if uint32(d) < 6 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = Fn4102(m, S, 17039502, g)
	a = m.M
	h = -1
k:
	m.G0 = g + 16
	if h != -1 {
		G = h
		goto b
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(e))) = -1
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Q = Fn4102(m, P, 17039502, e)
	a = m.M
	goto c
j:
	U = 0
	c = int32(1) << (uint(d) % 32)
	b = *(*int32)(unsafe.Add(a, _consts[8]))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[100]))))
	if c&V != 0 {
		goto l
	}
	o = U
m:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[101]))))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[102]))))
	if c&X != 0 {
		goto n
	}
	p = 0
o:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[103]))))
	if c&Y != 0 {
		goto p
	}
	q = 0
q:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[104]))))
	if c&Z != 0 {
		goto r
	}
	r = 0
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[105]))))
	if c&aa != 0 {
		goto t
	}
	s = 0
u:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[106]))))
	if c&ab != 0 {
		goto v
	}
	t = 0
w:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[107]))))
	if c&ac != 0 {
		goto x
	}
	u = 0
y:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[108]))))
	if c&ad != 0 {
		goto z
	}
	v = 0
A:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[109]))))
	if c&ae != 0 {
		goto B
	}
	w = 0
C:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[110]))))
	if c&af != 0 {
		goto D
	}
	x = 0
E:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[111]))))
	if c&ag != 0 {
		goto F
	}
	y = 0
G:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[112]))))
	if c&ah != 0 {
		goto H
	}
	z = 0
I:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[113]))))
	if c&ai != 0 {
		goto J
	}
	A = 0
K:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[114]))))
	if c&aj != 0 {
		goto L
	}
	B = 0
M:
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[115]))))
	if c&ak != 0 {
		goto N
	}
	C = 0
O:
	h = o | int32(uint32(W)>>(uint(d)%32))&1 | p | q | r | s | t | u | v | w | x | y | z | A | B | C
	goto k
l:
	o = 2
	goto m
n:
	p = 4
	goto o
p:
	q = 8
	goto q
r:
	r = 16
	goto s
t:
	s = 32
	goto u
v:
	t = 64
	goto w
x:
	u = 128
	goto y
z:
	v = 256
	goto A
B:
	w = 512
	goto C
D:
	x = 1024
	goto E
F:
	y = 2048
	goto G
H:
	z = 4096
	goto I
J:
	A = 8192
	goto K
L:
	B = 16384
	goto M
N:
	C = 32768
	goto O
i:
	G = -1
	goto b
}
func Fn4545(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, n, d, e, x, y, o, b, p, q, r, s, g, t int32
	var z, u, A, f, c, B, C, v, D, w, h, E, F, i int32
	j = l0 + 32
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		c = k
		goto a
	}
	l = 0
	n = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116])))
	if e == n {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[116]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[117]))) = y + -1
	Fn2196(m, e)
	a = m.M
	b = e
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	t = b + -4
	z = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | z&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l
	u = p + 3824
	A = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = A + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	f = b
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	if f != 0 {
		c = f
		goto a
	}
	return -1
a:
	if l1 == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+84)))
	if C&33554432 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
g:
	D = *(*int32)(unsafe.Add(a, uint32(c+16)))
	w = c + 8
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if D <= h {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = h + 1
	E = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(E+h<<2))) = l1
	i = 0
c:
	return i >> 31
i:
	f = n
	goto f
d:
	o = Fn4219(m, 20188816)
	a = m.M
	if o == 0 {
		goto i
	}
	b = o
	goto e
b:
	Fn4146(m, 16961758, 569)
	a = m.M
	i = -1
	goto c
h:
	F = Fn1565(m, c, l1)
	a = m.M
	i = F
	goto c
}
func Fn4646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, R, b, w, x, k, d, f, o, S, g, h, p, y, z, c int32
	var T, U, i, q, l, e, r, s, A, B, C, D, E, t, F, G int32
	var H, I, J, K, V, L, N, u, O, P, Q, v, n int32
	j = 0
	R = m.G0
	b = R - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if w == j {
		z = j
		goto l
	}
	x = 0
	k = l0 + 1
	d = x
	f = x
	o = w
d:
	switch o & 255 {
	case 0:
		goto m
	default:
	case 9, 32, 35, 38, 44, 58:
		g = d
		h = f
		goto b
	case 40, 91, 123:
		goto n
	case 41, 93, 125:
		goto o
	}
	g = d
	h = f + base.B2i32(d == 0)
b:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	y = k + 1
	if 0 < g {
		k = y
		d = g
		f = h
		o = p
		goto d
	}
	if p&255 != j {
		k = y
		d = g
		f = h
		o = p
		goto d
	}
	z = h
l:
	c = z
p:
	if c < 0 {
		n = j
		goto c
	}
	if c != 0 {
		goto q
	}
	n = 20199788
c:
	m.G0 = b + 16
	return n
o:
	g = d + -1
	h = f
	goto b
n:
	g = d + 1
	h = f + base.B2i32(d == 0)
	goto b
m:
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, S, 16802932)
	a = m.M
	c = -1
	goto p
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = T
	if c == 1 {
		U = Fn4648(m, b+8, b+4)
		a = m.M
		n = U
		goto c
	}
	i = b + 8
	q = b + 4
	l = 0
	if c < l {
		Q = l
		goto e
	}
	e = Fn2566(m, c)
	a = m.M
	if e == 0 {
		goto r
	}
	if c == 0 {
		goto f
	}
	r = e + 16
	s = 1 - c
s:
	A = Fn4648(m, i, q)
	a = m.M
	if A != 0 {
		goto t
	}
	Fn4652(m, i, q, l, 0-s)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C == 0 {
		goto g
	}
a:
	v = 0
h:
	n = v
	goto c
g:
	Fn2143(m, e)
	a = m.M
	goto a
r:
	Fn4652(m, i, q, l, c)
	a = m.M
	v = 0
	goto h
e:
	v = Q
	goto h
f:
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	G = 0
	if F == G {
		P = t
		goto i
	}
	H = t
	I = F
u:
	J = I & 255
	K = J + -32
	if 26 < uint32(K) {
		goto v
	}
	if int32(1)<<(uint(K)%32)&67112961 != 0 {
		goto j
	}
v:
	if J == 9 {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, V, 16802958)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = N
	if N != 0 {
		goto a
	}
	goto g
t:
	*(*int32)(unsafe.Add(a, uint32(r))) = A
	D = 1
	E = s + D
	if E != D {
		r = r + 4
		s = E
		goto s
	}
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(i))) = P + 0
	Q = e
	goto e
k:
	P = u
	goto i
j:
	u = H + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if O != G {
		H = u
		I = O
		goto u
	}
	goto k
	goto k
}
func Fn4843(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, y, z, j, k, b, l, A, B, e, C, c, g, n, o, p int32
	var D, E, q, r, h, s, t, F, i, f, u, v, G, w, x int32
	d = Fn3051(m, 16966911)
	a = m.M
	if d != 0 {
		goto g
	}
	b = 0
h:
	if b == 0 {
		goto i
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l == 20199196 {
		goto b
	}
	A = Fn2626(m, l, 20199196)
	a = m.M
	if A != 0 {
		goto b
	}
	Fn4146(m, 16962032, 833)
	a = m.M
	e = 0
j:
	C = m.G0
	c = C - 16
	m.G0 = c
	g = Fn4695(m)
	a = m.M
	if g != 0 {
		goto k
	}
	f = 0
l:
	m.G0 = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	if f != 0 {
		goto m
	}
i:
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4835(m, G, 1)
	a = m.M
	return -1
m:
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	return 0
g:
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	z = Fn4358(m, y, d)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto e
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto e
	}
	Fn2143(m, d)
	a = m.M
e:
	b = z
	goto h
b:
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	e = B
	goto j
k:
	n = 20276368
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	if e == o {
		q = 0
		goto n
	}
	p = 0
	D = Fn1868(m, e, 16967806, c+12)
	a = m.M
	if D < p {
		i = p
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	q = E
n:
	r = Fn444(m, l0, n, 257, l1, g, q)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto a
	}
	Fn2143(m, h)
	a = m.M
a:
	if r != 0 {
		goto o
	}
	i = 0
f:
	Fn4696(m, g)
	a = m.M
	f = i
	goto l
o:
	F = Fn4838(m, r, n, e, e, l1, g, 0, 0)
	a = m.M
	i = F
	goto f
}
func Fn4850(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, c, d, s, t, N, b, O, l, P, Q, R, S, T, u, U int32
	var v, V, W, w, X, o, Y, x, Z, y, h, p, z, A, e, B int32
	var C, aa, D, i, q, E, F, f, G, H, ab, I, j, r, J, K int32
	var g, L, k int32
	_, _ = T, X
	n = m.G0
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(d+788)))
	if uint32(s) <= uint32(n) {
		goto e
	}
	if uint32(n) < uint32(s+-16384) {
		goto e
	}
	t = 16953236
	N = m.G0
	b = N - 112
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if uint32(b) < uint32(O) {
		goto f
	}
	l = d + 44
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P != 0 {
		v = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	R = base.I32_div_s(Q-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	S = *(*int32)(unsafe.Add(a, _consts[17]))
	T = Fn4107(m, d, S, 16858369, b+16)
	a = m.M
	u = -1
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = U + u
	v = u
g:
	m.G0 = b + 112
	if v != 0 {
		k = -1
		goto d
	}
e:
	o = -1
	Y = Fn4849(m, l0, l1)
	a = m.M
	if Y < 0 {
		k = o
		goto d
	}
	x = Fn4116(m)
	a = m.M
	if c != 0 {
		goto h
	}
	if x != 0 {
		e = -1
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, Z, 16904115)
	a = m.M
	B = -1
i:
	if B < 0 {
		k = o
		goto d
	}
	C = Fn4116(m)
	a = m.M
	if c != 0 {
		goto j
	}
	if C != 0 {
		f = -1
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, aa, 16904115)
	a = m.M
	G = -1
k:
	if G < 0 {
		k = o
		goto d
	}
	H = Fn4116(m)
	a = m.M
	if c != 0 {
		goto l
	}
	if H != 0 {
		g = -1
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ab, 16904115)
	a = m.M
	L = -1
m:
	k = L >> 31
d:
	m.G0 = n
	return k
f:
	V = *(*int32)(unsafe.Add(a, uint32(d+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	W = base.I32_div_s(V-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = W
	w = b + 32
	X = Fn12656(m, w, 80, 16858325, b)
	a = m.M
	Fn4733(m, 16894494, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = e
	goto i
h:
	y = -1
	if x != 0 {
		e = y
		goto a
	}
	h = Fn3051(m, 17064828)
	a = m.M
	if h == 0 {
		e = y
		goto a
	}
	p = Fn1319(m, h, c, 1)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		e = p
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		e = p
		goto a
	}
	Fn2143(m, h)
	a = m.M
	e = p
	goto a
b:
	G = f
	goto k
j:
	D = -1
	if C != 0 {
		f = D
		goto b
	}
	i = Fn3051(m, l2)
	a = m.M
	if i == 0 {
		f = D
		goto b
	}
	q = Fn1319(m, i, c, 1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < E {
		f = q
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = F
	if F != 0 {
		f = q
		goto b
	}
	Fn2143(m, i)
	a = m.M
	f = q
	goto b
c:
	L = g
	goto m
l:
	I = -1
	if H != 0 {
		g = I
		goto c
	}
	j = Fn3051(m, 17064828)
	a = m.M
	if j == 0 {
		g = I
		goto c
	}
	r = Fn1319(m, j, c, 1)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < J {
		g = r
		goto c
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = K
	if K != 0 {
		g = r
		goto c
	}
	Fn2143(m, j)
	a = m.M
	g = r
	goto c
}
func Fn4920(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, f, g, c, h, i, d, j, k, l, n, o, p, e, q, r int32
	b = l0 & -2
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if f != 20185808 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if g != 626 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[118])))
	if h != 0 {
		goto b
	}
	d = 1
c:
	if d != 0 {
		j = 152
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
		k = 416
		*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(k)
		return
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[119]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(p)
	e = l1 + 2
	q = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q&7<<1)+uint32(_consts[120]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(r)
	return
a:
	l = 151
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(l)
	n = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(n)
	return
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[121])))
	d = base.B2i32(i != 0)
	goto c
}
func Fn4923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, i, c, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0&-2+4)))
	if b == 20191392 {
		goto a
	}
	if b != 20194384 {
		goto b
	}
a:
	d = 172
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(d)
	e = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(e)
	return
b:
	if b == 20214736 {
		goto c
	}
	if b != 20215312 {
		goto d
	}
c:
	f = 173
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(f)
	g = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(g)
	return
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[119]))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(i)
	c = l1 + 2
	j = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	k = int32(*(*uint16)(unsafe.Add(a, uint32(j&7<<1)+uint32(_consts[120]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(k)
	return
}
func Fn4924(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, e, b, f, g, h, i, j, k, l, n, d, o, p int32
	c = 3
	if l0&c == c {
		b = 20190420
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0&-2+4)))
		b = e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+208)))
	if f == 0 {
		i = *(*int32)(unsafe.Add(a, uint32(b+108)))
		if i != 143 {
			l = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
			n = int32(*(*uint8)(unsafe.Add(a, uint32(l)+uint32(_consts[119]))))
			*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(n)
			d = l1 + 2
			o = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
			p = int32(*(*uint16)(unsafe.Add(a, uint32(o&7<<1)+uint32(_consts[120]))))
			*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(p)
			return
		}
		j = 179
		*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(j)
		k = 416
		*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(k)
		return
	}
	g = 180
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(g)
	h = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(h)
	return
}
func Fn5008(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, l, e, B, C, D, E, F, G, H, I, f, J, b, i, K int32
	var L, N, n, o, c, O, p, q, P, r, Q, s, t, R, u, v int32
	var w, S, d, x, y, z, g, h, j, k int32
	_, _ = F, R
	A = m.G0
	l = 16
	e = A - l
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&l != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l0
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	F = Fn4102(m, E, 17051167, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = D
	k = -1
d:
	m.G0 = e + 16
	return k
g:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	f = *(*int32)(unsafe.Add(a, uint32(I+3840)))
	if f == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 0
		k = G
		goto d
	}
	J = m.G0
	b = J - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if i == 20194384 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if K&536870912 != 0 {
		goto a
	}
	L = Fn2626(m, i, 20194384)
	a = m.M
	if L != 0 {
		goto a
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	j = -1
e:
	m.G0 = b + 16
	k = j
	goto d
a:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if N != 20226624 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != -1 {
		w = n
		goto f
	}
h:
	o = Fn2164(m, l0)
	a = m.M
	if o != -1 {
		w = o
		goto f
	}
	c = Fn4124(m)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c+4)))
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if O == p {
		goto i
	}
	Fn4104(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 0
	j = -1
	goto e
f:
	S = Fn1780(m, f, l0, w, b+12)
	a = m.M
	if S != -3 {
		goto j
	}
	g = 0
	h = -1
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	j = h
	goto e
i:
	q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if q != 20194384 {
		goto k
	}
	s = 17038132
	t = p
l:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	R = Fn4102(m, t, s, b)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
	goto b
k:
	P = Fn2626(m, q, 20194384)
	a = m.M
	if P != 0 {
		goto m
	}
	r = 17038173
n:
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	s = r
	t = Q
	goto l
m:
	r = 17038132
	goto n
j:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		x = 0
		g = x
		h = x
		goto c
	}
	y = 1
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		g = d
		h = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = z + 1
	g = d
	h = y
	goto c
}
func Fn5019(m *base.Module, l0 int32) {
	a := m.M
	var h, c, t, u, i, v, j, d, w, e, x, k, f, y, l, n int32
	var b, o, p, q, r, g, s int32
	_ = y
	if l0 == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		c = *(*int32)(unsafe.Add(a, uint32(h+3720)))
		t = *(*int32)(unsafe.Add(a, uint32(c+908)))
		if t != l0 {
		} else {
			u = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
			if u == 0 {
			} else {
				i = 0
				v = m.G0
				j = 16
				d = v - j
				m.G0 = d
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
				w = *(*int32)(unsafe.Add(a, _consts[41]))
				Fn5015(m, 20300948, w, 17055197, i)
				a = m.M
				m.G0 = d + j
			}
			e = 0
			x = m.G0
			k = 16
			f = x - k
			m.G0 = f
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = e
			y = Fn5017(m, l0, 16838926, e, e)
			a = m.M
			m.G0 = f + k
			l = 0
			n = l0 + 88
			b = *(*int32)(unsafe.Add(a, uint32(n)))
			*(*int32)(unsafe.Add(a, uint32(n))) = l
			if b == l {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < o {
				} else {
					p = o + -1
					*(*int32)(unsafe.Add(a, uint32(b))) = p
					if p != 0 {
					} else {
						Fn2143(m, b)
						a = m.M
					}
				}
			}
			q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123])))
			r = 0
			*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[123]))) = r
			if q == r {
			} else {
				g = q
				for {
					s = *(*int32)(unsafe.Add(a, uint32(g)))
					Fn2360(m, g)
					a = m.M
					if s != 0 {
						g = s
						continue
					}
					break
					break
				}
			}
		}
	}
	return
}
func Fn5080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, d, b, i, j, k, s, t, c, u, v, w, e, f, x, l int32
	var y, n, g, z, o, A, p, q, h int32
	r = m.G0
	d = r - 16
	m.G0 = d
	if l1 == 0 {
		goto a
	}
	if l2 != 1 {
		goto a
	}
	if l3 == 0 {
		k = l1
		goto c
	}
a:
	b = 0
	i = 1
	j = Fn4243(m, l1, l2, b, l3, 20429216, i, i, b, b, d+12)
	a = m.M
	if j == b {
		h = b
		goto b
	}
	k = j
c:
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	t = m.G0
	c = t - 16
	m.G0 = c
	u = Fn1652(m, s, c+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == 0 {
		e = u
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, w, 16791302)
	a = m.M
	e = -1
d:
	m.G0 = c + 16
	if e != -1 {
		g = e
		goto e
	}
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if l == f {
		n = f
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = y
f:
	if n != 0 {
		h = f
		goto b
	}
	g = -1
e:
	z = 0
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	if -1 < g {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, o, A, 17004677)
	a = m.M
	p = -1
h:
	if p < 0 {
		goto i
	}
	q = 20199788
j:
	h = q
b:
	m.G0 = d + 16
	return h
g:
	*(*int32)(unsafe.Add(a, uint32(o+124))) = g
	p = 0
	goto h
i:
	q = z
	goto j
}
func Fn5084(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, n, f, C, D, E, c, F, G, H, o, I, b, J, p, K int32
	var g, L, h, N, q, i, O, j, d, r, s, t, u, k, v, w int32
	var x, l, y, z, P, e, A, Q int32
	_ = I
	B = m.G0
	n = 16
	f = B - n
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&n != 0 {
		goto d
	}
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	if l1 != 20199788 {
		goto e
	}
	o = 16921210
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(c))) = 16921589
	I = Fn4102(m, F, 16849158, c)
	a = m.M
	m.G0 = c + 16
c:
	m.G0 = f + 16
	return 0
d:
	b = Fn3113(m, l1, f+12)
	a = m.M
	if b == 0 {
		goto c
	}
	J = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if b&3 == J {
		d = b
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if K != 0 {
		goto g
	}
	A = b - b
h:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A == Q {
		goto i
	}
	Fn4115(m, p, 16868217)
	a = m.M
	goto c
e:
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	o = H
	goto f
i:
	Fn4115(m, p, 16929149)
	a = m.M
	goto c
b:
	A = e - b
	goto h
a:
	r = d + -5
	s = d + -4
j:
	t = 4
	u = r + t
	k = s + t
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = k
		goto j
	}
	x = u
	l = k
k:
	y = 1
	z = x + y
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if P != 0 {
		x = z
		l = l + y
		goto k
	}
	e = z
	goto b
g:
	g = b + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L == 0 {
		e = g
		goto b
	}
	h = b + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N == 0 {
		e = h
		goto b
	}
	q = 3
	i = b + q
	if i&q == 0 {
		d = i
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O == 0 {
		e = i
		goto b
	}
	j = b + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
	goto a
}
func Fn5088(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var F, f, d, o, p, g, G, H, e, I, J, K, h, i, L, q int32
	var N, r, j, s, O, b, P, t, Q, R, u, S, v, T, U, V int32
	var w, W, k, x, y, z, X, l, A, B, C, D, E, c, n int32
	_ = V
	F = m.G0
	f = F - 16
	m.G0 = f
	if l1 == 0 {
		goto c
	}
	if l2 != 2 {
		goto c
	}
	if l3 == 0 {
		g = l1
		goto e
	}
c:
	d = 0
	o = 2
	p = Fn4243(m, l1, l2, d, l3, 20429304, o, o, d, d, f+8)
	a = m.M
	if p == d {
		n = d
		goto d
	}
	g = p
e:
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = m.G0
	e = H - 16
	m.G0 = e
	I = Fn1652(m, G, e+12)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if J == 0 {
		h = I
		goto f
	}
	K = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, K, 16791302)
	a = m.M
	h = -1
f:
	m.G0 = e + 16
	if h != -1 {
		j = h
		goto g
	}
	i = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if q == i {
		r = i
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = N
h:
	if r != 0 {
		n = i
		goto d
	}
	j = -1
g:
	s = *(*int32)(unsafe.Add(a, uint32(g+4)))
	O = m.G0
	b = O - 16
	m.G0 = b
	P = Fn3109(m, s, b+12)
	a = m.M
	if P != 0 {
		goto i
	}
	c = 0
a:
	m.G0 = b + 16
	n = c
d:
	m.G0 = f + 16
	return n
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	t = 0
	Q = Fn5018(m, 16961033, 16985792, b)
	a = m.M
	if Q < t {
		goto b
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = R + 16
	S = Fn12421(m, u, 4)
	a = m.M
	if S == 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, _consts[94]))
	if v == 2 {
		goto k
	}
	if v != 44 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, _consts[124]))
	Fn4115(m, T, 16787974)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < A {
		c = t
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = B
	C = 0
	if B != 0 {
		c = C
		goto a
	}
	D = l
	E = C
m:
	Fn2143(m, D)
	a = m.M
	c = E
	goto a
k:
	X = *(*int32)(unsafe.Add(a, _consts[125]))
	Fn4115(m, X, 16957318)
	a = m.M
	goto b
j:
	w = 0
	W = Fn5263(m, j, w, u)
	a = m.M
	if W < w {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	if x <= 1073741823 {
		goto n
	}
	c = 20199788
	goto a
l:
	U = *(*int32)(unsafe.Add(a, _consts[126]))
	V = Fn4140(m, U)
	a = m.M
	goto b
n:
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = y
	z = 20199788
	if y == 0 {
		D = k
		E = z
		goto m
	}
	c = z
	goto a
}
func Fn5100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, f, d, n, o, p, g, q, h, B, b, C, D, E, F, e int32
	var G, r, s, t, H, I, J, u, v, i, w, x, K, L, N, j int32
	var y, k, z, O, P, Q, R, c, S, T, l int32
	_, _, _, _ = N, Q, R, T
	A = m.G0
	f = A - 16
	m.G0 = f
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		p = l1
		goto f
	}
b:
	d = 0
	n = 1
	o = Fn4243(m, l1, l2, d, l3, 20429592, n, n, d, d, f+12)
	a = m.M
	if o == d {
		l = d
		goto c
	}
	p = o
f:
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	q = 16962729
	h = 0
	B = m.G0
	b = B - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	C = Fn5018(m, 16891150, 16898921, b+16)
	a = m.M
	if C < h {
		c = h
		goto a
	}
	D = Fn3109(m, g, b+28)
	a = m.M
	if D != 0 {
		goto g
	}
	c = 0
a:
	m.G0 = b + 32
	if c != 0 {
		goto h
	}
	l = 0
c:
	m.G0 = f + 16
	return l
h:
	S = *(*int32)(unsafe.Add(a, _consts[127]))
	Fn4115(m, S, 16929208)
	a = m.M
	T = Fn12616(m, c)
	a = m.M
	l = 0
	goto c
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)+28))
i:
	F = Fn4271(m)
	a = m.M
	e = Fn12627(m, E+16, q)
	a = m.M
	Fn4272(m, F)
	a = m.M
	G = 0
	r = base.B2i32(e != G)
	s = *(*int32)(unsafe.Add(a, _consts[94]))
	t = r | base.B2i32(s != 27)
	if t != 0 {
		u = r
		v = s
		goto j
	}
	H = Fn6922(m)
	a = m.M
	if H == 0 {
		goto i
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[94]))
	u = I
	v = J
j:
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = x
	if x != 0 {
		goto d
	}
	Fn2143(m, i)
	a = m.M
d:
	if t == 0 {
		c = 0
		goto a
	}
	if u == 0 {
		K = 0
		*(*int32)(unsafe.Add(a, _consts[94])) = v
		L = *(*int32)(unsafe.Add(a, _consts[126]))
		N = Fn4137(m, L, g)
		a = m.M
		c = K
		goto a
	}
	j = 0
	y = Fn12624(m, e)
	a = m.M
	k = Fn12310(m, y, 1, j)
	a = m.M
	if k < j {
		goto e
	}
	z = k | 1
	if z != k {
		goto k
	}
	c = e
	goto a
e:
	P = *(*int32)(unsafe.Add(a, _consts[126]))
	Q = Fn4140(m, P)
	a = m.M
	R = Fn12616(m, e)
	a = m.M
	c = j
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	O = Fn12310(m, y, 2, b)
	a = m.M
	if O <= -1 {
		goto e
	}
	c = e
	goto a
}
func Fn5174(m *base.Module) {
	a := m.M
	var b, c, d, e, f, g, h, i, j, k, l, n, o int32
	_, _, _ = g, j, l
	b = *(*int32)(unsafe.Add(a, _consts[128]))
	if b != 1 {
	} else {
		*(*int32)(unsafe.Add(a, _consts[128])) = 2
		Fn5172(m)
		a = m.M
		c = *(*int32)(unsafe.Add(a, _consts[129]))
		Fn4342(m, c)
		a = m.M
		d = *(*int32)(unsafe.Add(a, _consts[130]))
		Fn4342(m, d)
		a = m.M
		e = *(*int32)(unsafe.Add(a, _consts[131]))
		Fn4342(m, e)
		a = m.M
		f = *(*int32)(unsafe.Add(a, _consts[132]))
		Fn4342(m, f)
		a = m.M
		g = 20249972
		h = *(*int32)(unsafe.Add(a, _consts[133]))
		if h == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, _consts[134]))
			j = Fn12484(m, i)
			a = m.M
			*(*int32)(unsafe.Add(a, _consts[133])) = 0
		}
		k = *(*int32)(unsafe.Add(a, _consts[135]))
		l = 5776
		n = *(*int32)(unsafe.Add(a, _consts[136]))
		o = *(*int32)(unsafe.Add(a, _consts[137]))
		m.T0[o].(func(*base.Module, int32, int32))(m, k, n)
		a = m.M
		*(*int32)(unsafe.Add(a, _consts[136])) = 0
	}
	return
}
func Fn5192(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, c, h, i, j, l, n, g, k, d, e, o, p, q, r int32
	if l2 == 0 {
		return 0
	}
	f = l2 + -1
	if f < 1 {
		d = l0
		e = l1
		goto a
	}
	b = l0
	c = l1
	h = l2
b:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if i == 0 {
		d = b
		e = c
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if j == 0 {
		d = b
		e = c
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[66]))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[66]))))
	if l != n {
		d = b
		e = c
		goto a
	}
	g = 1
	k = h + -1
	if g < k {
		b = b + g
		c = c + g
		h = k
		goto b
	}
	d = l0 + f
	e = l1 + f
a:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o)+uint32(_consts[66]))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[66]))))
	return p - r
}
func Fn5218(m *base.Module) int32 {
	a := m.M
	var j, b, f, g, h, d, k, l, e, n, o, c, p, q, r, i int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[138]))
	if f != 0 {
		h = f
		goto a
	}
	g = 20541344
	*(*int32)(unsafe.Add(a, _consts[138])) = g
	h = g
a:
	d = Fn12543(m, 14, h)
	a = m.M
	if d == 0 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if k != 0 {
		goto c
	}
b:
	l = Fn2365(m, 17505428)
	a = m.M
	c = l
d:
	if c != 0 {
		goto e
	}
f:
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	q = Fn1131(m, p)
	a = m.M
	i = 0
g:
	m.G0 = b + 16
	return i
e:
	r = Fn3046(m, c, -1)
	a = m.M
	Fn2360(m, c)
	a = m.M
	i = r
	goto g
c:
	e = 0
	n = Fn5219(m, d, b+12, e, e, 2)
	a = m.M
	if n < e {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = o
	goto d
}
func Fn5239(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, e, k, s, b, f, l, t, d, n, u, c, g, o, v int32
	var w, x, y, z, A, h, p, B, C, q, r int32
	_ = C
	i = 2147483647
	if uint32(l2) < uint32(i) {
		goto h
	}
	j = i
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, e)
	a = m.M
	k = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = k
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = Fn12354(m, l0, b+8, 1, b+4)
	a = m.M
	if f == k {
		goto i
	}
	if f == 76 {
		goto j
	}
	l = f
k:
	*(*int32)(unsafe.Add(a, _consts[94])) = l
	d = -1
l:
	m.G0 = b + 16
	n = *(*int32)(unsafe.Add(a, _consts[94]))
	if e != 0 {
		goto m
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = l2
	goto a
b:
	return r
c:
	*(*int32)(unsafe.Add(a, _consts[94])) = q
	r = -1
	goto b
d:
	if -1 < d {
		r = d
		goto b
	}
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[126]))
	C = Fn4138(m, B, p, p)
	a = m.M
	q = n
	goto c
n:
	q = 27
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = t
	goto l
j:
	l = 8
	goto k
o:
	if -1 < d {
		goto d
	}
	if n != 27 {
		goto d
	}
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + 12
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o&16 == u {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v & -17
	Fn4218(m, c)
	a = m.M
p:
	if o&8 == 0 {
		goto e
	}
	w = Fn4281(m, c)
	a = m.M
	if 0 <= w {
		goto e
	}
	h = -1
f:
	if h == 0 {
		goto a
	}
	goto n
m:
	Fn4780(m, e)
	a = m.M
	goto o
e:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = Fn4828(m)
	a = m.M
	if y == 0 {
		goto g
	}
	z = Fn4808(m)
	a = m.M
	if x != z {
		goto g
	}
	A = Fn6923(m, c)
	a = m.M
	if !(0 <= A) {
		h = -1
		goto f
	}
g:
	h = 0
	goto f
}
func Fn5240(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, j, e, k, s, b, f, l, t, d, n, u, c, g, o, v int32
	var w, x, y, z, A, h, p, B, C, q, r int32
	_ = C
	i = 2147483647
	if uint32(l2) < uint32(i) {
		goto h
	}
	j = i
a:
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, e)
	a = m.M
	k = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = k
	s = m.G0
	b = s - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = Fn12359(m, l0, b+8, 1, b+4)
	a = m.M
	if f == k {
		goto i
	}
	if f == 76 {
		goto j
	}
	l = f
k:
	*(*int32)(unsafe.Add(a, _consts[94])) = l
	d = -1
l:
	m.G0 = b + 16
	n = *(*int32)(unsafe.Add(a, _consts[94]))
	if e != 0 {
		goto m
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = l2
	goto a
b:
	return r
c:
	*(*int32)(unsafe.Add(a, _consts[94])) = q
	r = -1
	goto b
d:
	if -1 < d {
		r = d
		goto b
	}
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[126]))
	C = Fn4138(m, B, p, p)
	a = m.M
	q = n
	goto c
n:
	q = 27
	goto c
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = t
	goto l
j:
	l = 8
	goto k
o:
	if -1 < d {
		goto d
	}
	if n != 27 {
		goto d
	}
	u = 0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = c + 12
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if o&16 == u {
		goto p
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = v & -17
	Fn4218(m, c)
	a = m.M
p:
	if o&8 == 0 {
		goto e
	}
	w = Fn4281(m, c)
	a = m.M
	if 0 <= w {
		goto e
	}
	h = -1
f:
	if h == 0 {
		goto a
	}
	goto n
m:
	Fn4780(m, e)
	a = m.M
	goto o
e:
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	y = Fn4828(m)
	a = m.M
	if y == 0 {
		goto g
	}
	z = Fn4808(m)
	a = m.M
	if x != z {
		goto g
	}
	A = Fn6923(m, c)
	a = m.M
	if !(0 <= A) {
		h = -1
		goto f
	}
g:
	h = 0
	goto f
}
func Fn5245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var X, b, y, o, z, Y, Z, aa, ab, A, p, e, f, B, d, C int32
	var ac, ad, ae, D, E, F, af, G, H, c, q, r, s, t, I, J int32
	var K, L, h, u, v, N, O, ag, i, j, P, k, l, ah, Q, w int32
	var x, n, R, ai, S, T, U, V, W, aj, g int32
	_, _ = ai, aj
	X = m.G0
	b = X - 4128
	m.G0 = b
	y = b + 16
	o = *(*int32)(unsafe.Add(a, _consts[139]))
	if y != 0 {
		goto i
	}
	z = Fn12682(m, o)
	a = m.M
	if z != 0 {
		A = z
		goto e
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	p = Y
f:
	if p != 0 {
		goto j
	}
	g = 0
a:
	m.G0 = b + 4128
	return g
j:
	e = 0
	f = b + 16
	B = b + 4124
	d = b + 12
	C = 2
	ac = *(*int32)(unsafe.Add(a, _consts[140]))
	if ac < 1 {
		goto k
	}
	ad = Fn12684(m, f)
	a = m.M
	ae = Fn3125(m, f, ad, B, d, e, C)
	a = m.M
	k = ae
c:
	if k != 0 {
		g = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141])))
	if l == 0 {
		g = e
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(ah) < uint32(l1) {
		goto l
	}
	Fn2360(m, l)
	a = m.M
	g = e
	goto a
e:
	p = A
	goto f
i:
	Z = Fn12684(m, o)
	a = m.M
	if !(uint32(Z+1) <= 4096) {
		aa = 0
		*(*int32)(unsafe.Add(a, _consts[94])) = 68
		p = aa
		goto f
	}
	ab = Fn12680(m, y, o)
	a = m.M
	A = ab
	goto e
d:
	P = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if d == P {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = (j - c) >> 2
m:
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[141]))) = c
	k = 0
	goto c
b:
	k = i
	goto c
n:
	ag = Fn5219(m, f, B, d, e, C)
	a = m.M
	i = ag
	goto b
k:
	D = *(*int32)(unsafe.Add(a, _consts[142]))
	if D != -1 {
		F = D
		goto o
	}
	E = Fn5221(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[142])) = E
	F = E
o:
	if F == 0 {
		goto n
	}
	af = Fn12684(m, f)
	a = m.M
	switch int32(1) {
	case 0:
		goto p
	case 1:
		G = 0
	default:
		i = -3
		goto b
	}
q:
	H = af + 1
	if uint32(H) <= 536870911 {
		goto r
	}
	k = -1
	goto c
p:
	G = 1
	goto q
r:
	c = Fn2357(m, H<<2)
	a = m.M
	if c == 0 {
		i = -1
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if q == 0 {
		j = c
		goto d
	}
	if G != 0 {
		goto s
	}
	r = b + 17
	s = c
	t = q
t:
	I = t & 255
	if base.I32_extend8_s(t) < 0 {
		goto u
	}
	J = I
v:
	*(*int32)(unsafe.Add(a, uint32(s))) = J
	K = s + 4
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if L != 0 {
		r = r + 1
		s = K
		t = L
		goto t
	}
	j = K
	goto d
s:
	h = 0
	u = c
	v = q
w:
	if base.I32_extend8_s(v) < 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = v & 255
	N = u + 4
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+17+h))))
	if O == 0 {
		j = N
		goto d
	}
	h = h + 1
	u = N
	v = O
	goto w
u:
	J = I | 56320
	goto v
x:
	Fn2360(m, c)
	a = m.M
	if d == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = h
y:
	i = -2
	goto b
l:
	Q = 0
	if l1 == Q {
		V = Q
		W = l0
		goto g
	}
	w = l
	x = l1
	n = l0
z:
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	if R != 0 {
		goto A
	}
	ai = Fn12709(m, n, 0, x)
	a = m.M
B:
	Fn2360(m, l)
	a = m.M
	g = l0
	goto a
g:
	aj = Fn12709(m, W, 0, V)
	a = m.M
	goto B
h:
	V = 0
	W = T
	goto g
A:
	*(*int32)(unsafe.Add(a, uint32(n))) = R
	S = 4
	T = n + S
	U = x + -1
	if U != 0 {
		w = w + S
		x = U
		n = T
		goto z
	}
	goto h
	goto h
}
func Fn5279(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, d, I, J, e, f, K, L, p, q, k, c, r, s, g, t int32
	var u, h, N, O, l, v, w, x, y, z, A, n, B, P, C, Q int32
	var D, b, R, S, E, o, T, U, V, W, i, F, G, j int32
	H = m.G0
	d = H - 16
	m.G0 = d
	if l2 != 0 {
		goto g
	}
	b = 20310604
c:
	if b != 0 {
		goto h
	}
	j = 0
a:
	m.G0 = d + 16
	return j
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	R = 0
	S = m.G0
	E = 16
	o = S - E
	m.G0 = o
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	U = Fn5017(m, T, 16810978, 17038851, d)
	a = m.M
	m.G0 = o + E
	if U < 0 {
		i = R
		goto i
	}
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	W = Fn4196(m, V, b)
	a = m.M
	i = W
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		j = i
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		j = i
		goto a
	}
	Fn2143(m, b)
	a = m.M
	j = i
	goto a
g:
	if -1 < l2 {
		goto j
	}
	Fn4146(m, 16962061, 40)
	a = m.M
d:
	D = 0
k:
	b = D
	goto c
e:
	r = 0
	s = l2
	g = r
	t = r
l:
	u = 1
	h = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	if t&u != 0 {
		l = u
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(h+4)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N+85))))
	l = int32(uint32(O&64) >> 6)
m:
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < v {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = v + 1
n:
	*(*int32)(unsafe.Add(a, uint32(c+g+16))) = h
	w = s + -1
	if w != 0 {
		s = w
		g = g + 4
		t = l
		goto l
	}
	if l == 0 {
		D = c
		goto k
	}
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = *(*int32)(unsafe.Add(a, uint32(x+3836)))
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	n = c + -8
	*(*int32)(unsafe.Add(a, uint32(A))) = n
	B = c + -4
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = A | P&3
	C = x + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = y
	*(*int32)(unsafe.Add(a, uint32(z))) = n
	b = c
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	c = k
	goto e
j:
	if 20 < uint32(l2) {
		goto o
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	e = J + l2<<3
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31])))
	if f == I {
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[31]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[30]))) = L + -1
	Fn2196(m, f)
	a = m.M
	k = f
	goto f
p:
	q = Fn4136(m)
	a = m.M
	if q != 0 {
		c = q
		goto e
	}
	goto d
b:
	p = Fn4221(m, 20217248, l2)
	a = m.M
	if p != 0 {
		k = p
		goto f
	}
	goto d
o:
	if 536870907 < uint32(l2) {
		goto p
	}
	goto b
	goto b
}
func Fn5287(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, o, p, b, e, f, g, h, i, j, k, l, c int32
	_ = o
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20199196 {
		goto b
	}
	n = Fn2626(m, d, 20199196)
	a = m.M
	if n != 0 {
		goto b
	}
	o = Fn4135(m)
	a = m.M
	b = 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto d
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g == 0 {
		goto e
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		c = h
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i == 0 {
		goto f
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		c = j
		goto a
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if k == 0 {
		goto g
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		c = l
		goto a
	}
g:
	c = 0
a:
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = p
	goto c
}
func Fn5349(m *base.Module, l0 int32) {
	a := m.M
	var C, l, D, b, E, j, n, F, o, p, c, q, d, G, e, H int32
	var r, I, J, K, L, f, s, N, t, g, u, v, O, P, Q, w int32
	var R, x, h, y, z, i, S, A, B int32
	var k, T int64
	_, _, _, _, _ = E, F, G, H, L
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C == 0 {
		goto a
	}
	l = 16
	k = *(*int64)(unsafe.Add(a, uint32(l0+l)))
	D = m.G0
	b = D - l
	m.G0 = b
	if k < 0 {
		goto g
	}
	E = 920
	j = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if j != 0 {
		goto h
	}
	n = 1
i:
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(n)
	if j == 0 {
		goto j
	}
	F = Fn4594(m, 20245112, -1, 0)
	a = m.M
j:
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[144]))
	if p == o {
		d = o
		goto d
	}
	c = p
k:
	T = *(*int64)(unsafe.Add(a, uint32(c+3648)))
	if k != T {
		goto l
	}
	d = c
d:
	G = 920
	e = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	H = base.B2i32(e == 1)
	if e == 1 {
		goto m
	}
	r = e
n:
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(r)
	if e == 1 {
		goto o
	}
	Fn4610(m, 20245112)
	a = m.M
o:
	if d != 0 {
		f = d
		goto e
	}
g:
	I = Fn4116(m)
	a = m.M
	if I != 0 {
		f = 0
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[145]))
	L = Fn4102(m, K, 16946547, b)
	a = m.M
	f = J
e:
	m.G0 = b + 16
	if f != 0 {
		goto p
	}
	s = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	t = N + 88
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s
	if g == s {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto b
	}
	Fn2143(m, g)
	a = m.M
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Fn2360(m, O)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(i+160)))
	m.T0[S].(func(*base.Module, int32))(m, l0)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		goto f
	}
	Fn2143(m, i)
	a = m.M
f:
	return
p:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = Fn4010(m, f, 49, P)
	a = m.M
	if -1 < Q {
		goto a
	}
	w = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	x = R + 88
	h = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w
	if h == w {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = z
	if z != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	goto a
h:
	n = j
	goto i
q:
	d = 0
	goto d
l:
	q = *(*int32)(unsafe.Add(a, uint32(c+3644)))
	if q != 0 {
		c = q
		goto k
	}
	goto q
m:
	r = 0
	goto n
}
func Fn5426(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, k, e, b, g, l, c, n, h, i, o, p, j, q, d int32
	var r float32
	f = 0
	k = m.G0
	e = 16
	b = k - e
	m.G0 = b
	g = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + g
	l = m.G0
	c = l - e
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	n = Fn4229(m, l2, f, f, 16802292, c+g, 1)
	a = m.M
	m.G0 = c + e
	if n == 0 {
		d = -1
		goto a
	}
	h = 0
	if l1 < h {
		d = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < o {
		goto c
	}
b:
	p = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4115(m, p, 16930464)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
c:
	r = *(*float32)(unsafe.Add(a, uint32(b)+12))
	j = 1
	q = Fn1352(m, base.F64_promote_f32(r), i+l1<<(uint(j)%32), j)
	a = m.M
	d = q
	goto a
}
func Fn5434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, j, b, d, g, k, c, l, h, n, o, i, e int32
	var p, q float64
	f = 0
	j = m.G0
	b = j - 32
	m.G0 = b
	d = 16
	*(*int32)(unsafe.Add(a, uint32(b))) = b + d
	g = -1
	k = m.G0
	c = k - d
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn4229(m, l2, f, f, 16785180, c+12, 1)
	a = m.M
	m.G0 = c + d
	if l == 0 {
		e = g
		goto a
	}
	if l1 < 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < n {
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4115(m, o, 16930464)
	a = m.M
	e = g
a:
	m.G0 = b + 32
	return e
b:
	e = 0
	goto a
d:
	p = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = h + l1<<4
	q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float64)(unsafe.Add(a, uint32(i)+8)) = q
	*(*float64)(unsafe.Add(a, uint32(i))) = p
	goto b
}
func Fn5501(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, f, k, l, n, o, c, p, q, r, e, g, s, h, t int32
	var i, d int32
	_ = n
	j = m.G0
	b = j - 16
	m.G0 = b
	if l1 != 0 {
		goto b
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	d = f
a:
	m.G0 = b + 16
	return d
b:
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k != 20190420 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 16902418
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		n = Fn4102(m, l, 16976205, b)
		a = m.M
		d = -1
		goto a
	}
	o = m.G0
	c = o - 16
	m.G0 = c
	p = Fn1652(m, l1, c+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q == 0 {
		e = p
		goto c
	}
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, r, 16791302)
	a = m.M
	e = -1
c:
	m.G0 = c + 16
	if e != -1 {
		goto d
	}
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if h == g {
		i = g
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = t
e:
	if i != 0 {
		d = -1
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	d = 0
	goto a
}
func Fn5502(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, c, i, d, e, b, j, k, l, f, n, g, o, p, x, q int32
	var r, s, t, u, h, y, z, v int32
	_ = z
	w = m.G0
	c = w - 16
	m.G0 = c
	i = 16912729
	switch l1 + -10 {
	case 0, 3:
		h = i
		goto a
	default:
	}
	if l1 != 32 {
		goto c
	}
	if l3 == 0 {
		h = i
		goto a
	}
c:
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	b = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b < b {
		f = b
		goto b
	}
	if b <= -1 {
		goto d
	}
	f = b
b:
	n = f - d
	if 1 <= n {
		goto e
	}
	u = -1
f:
	if u < 0 {
		v = d
		goto g
	}
	h = 16912742
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = Fn4102(m, y, h, c)
	a = m.M
	v = -1
g:
	m.G0 = c + 16
	return v
d:
	j = b + b
	k = 0
	if k < j {
		goto h
	}
	l = k
i:
	f = l
	goto b
h:
	l = j
	goto i
e:
	g = *(*int32)(unsafe.Add(a, uint32(e+16)))
	o = int32(uint32(g)>>2) & 7
	if g&32 == 0 {
		goto j
	}
	if g&64 != 0 {
		goto k
	}
	p = 28
l:
	q = e + p
m:
	r = -1
	s = Fn3111(m, q+o*d, o, n, l1, 1)
	a = m.M
	if s == r {
		goto n
	}
	t = s + d
o:
	u = t
	goto f
j:
	x = *(*int32)(unsafe.Add(a, uint32(e+28)))
	q = x
	goto m
k:
	p = 20
	goto l
n:
	t = r
	goto o
}
func Fn5512(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	b = 0
a:
	return b
}
func Fn5519(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	b = 0
a:
	return b
}
func Fn5534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, d, e, p, q, r, f, s, J, K, L, j, t, k, l, N int32
	var b, n, O, P, Q, u, v, c, R, w, x, S, y, T, z, A int32
	var U, B, C, D, V, g, E, F, G, h, i, o, W, X, H int32
	_, _ = K, U
	I = m.G0
	d = I - 16
	m.G0 = d
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		r = l1
		goto h
	}
d:
	e = 0
	p = 1
	q = Fn4243(m, l1, l2, e, l3, 20438956, p, p, e, e, d+8)
	a = m.M
	if q == e {
		H = e
		goto i
	}
	r = q
h:
	f = *(*int32)(unsafe.Add(a, uint32(r)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s == 20199196 {
		goto e
	}
	J = Fn2626(m, s, 20199196)
	a = m.M
	if J != 0 {
		goto e
	}
	K = Fn4135(m)
	a = m.M
	j = 0
j:
	t = 4
	k = *(*int32)(unsafe.Add(a, uint32(j+t)))
	l = d + 12
	N = m.G0
	b = N - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, uint32(k+t)))
	if n == 20194384 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(n+84)))
	if O&536870912 != 0 {
		goto a
	}
	P = Fn2626(m, n, 20194384)
	a = m.M
	if P != 0 {
		goto a
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	o = -1
f:
	m.G0 = b + 16
	if o != 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn4115(m, W, 16798815)
	a = m.M
k:
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	H = X
i:
	m.G0 = d + 16
	return H
e:
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = L
	goto j
a:
	Q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if Q != 20226624 {
		goto l
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+12)))
	if u != -1 {
		D = u
		goto g
	}
l:
	v = Fn2164(m, f)
	a = m.M
	if v != -1 {
		D = v
		goto g
	}
	c = Fn4124(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	w = *(*int32)(unsafe.Add(a, _consts[5]))
	if R == w {
		goto m
	}
	Fn4104(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	o = -1
	goto f
g:
	V = Fn1780(m, k, f, D, b+12)
	a = m.M
	if V != -3 {
		goto n
	}
	h = 0
	i = -1
c:
	*(*int32)(unsafe.Add(a, uint32(l))) = h
	o = i
	goto f
m:
	x = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if x != 20194384 {
		goto o
	}
	z = 17038132
	A = w
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	U = Fn4102(m, A, z, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
	goto b
o:
	S = Fn2626(m, x, 20194384)
	a = m.M
	if S != 0 {
		goto q
	}
	y = 17038173
r:
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	z = y
	A = T
	goto p
q:
	y = 17038132
	goto r
n:
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if g == 0 {
		E = 0
		h = E
		i = E
		goto c
	}
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		h = g
		i = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = G + 1
	h = g
	i = F
	goto c
}
func Fn5556(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, aa, ab, b, ac, ad, ae, v, af, c, j, w, ag, d, k, l int32
	var n, x, o, y, z, ah, A, B, C, D, f, E, F, p, q, G int32
	var e, H, I, J, K, L, g, N, O, r, s, P, t, Q, R, ai int32
	var S, T, U, V, h, W, X, aj, u, i, ak, Y int32
	_ = af
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&16 != 0 {
		goto g
	}
	ab = m.G0
	b = ab - 16
	m.G0 = b
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	if l1 != 20199788 {
		goto h
	}
	v = 16921210
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(b))) = 16899149
	af = Fn4102(m, ac, 16849158, b)
	a = m.M
	m.G0 = b + 16
	return 0
g:
	c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if j&32 == 0 {
		goto j
	}
	if j&64 != 0 {
		goto k
	}
	w = 28
l:
	d = l1 + w
m:
	k = int32(uint32(j)>>2) & 7
	if 1 <= c {
		goto n
	}
	i = 2
b:
	if i < 0 {
		Y = 0
		goto o
	}
	ak = Fn5558(m, d, k, c, i)
	a = m.M
	Y = ak
o:
	return Y
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	v = ae
	goto i
j:
	ag = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	d = ag
	goto m
k:
	w = 20
	goto l
n:
	switch k + -1 {
	case 0:
		goto p
	case 1:
		goto q
	default:
	}
	p = d
	q = 2
	G = c
r:
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if 94 < uint32(e+-32) {
		goto s
	}
	H = 2
	if e == 34 {
		goto t
	}
	I = 1
u:
	if e == 92 {
		goto v
	}
	J = I
w:
	g = J
c:
	if g^2147483647 < q {
		goto a
	}
	N = g + q
	O = G + -1
	if O != 0 {
		p = p + 4
		q = N
		G = O
		goto r
	}
	u = N
d:
	i = u
	goto b
a:
	aj = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, aj, 16919994)
	a = m.M
	i = -1
	goto b
q:
	r = d
	s = k
	P = c
x:
	t = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	if uint32((t+-32)&65535) < 95 {
		goto y
	}
	Q = 6
	R = (t + -8) & 65535
	if uint32(Q) <= uint32(R) {
		h = Q
		goto e
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[146]))))
	h = ai
e:
	if h^2147483647 < s {
		goto a
	}
	W = h + s
	X = P + -1
	if X != 0 {
		r = r + 2
		s = W
		P = X
		goto x
	}
	u = W
	goto d
p:
	l = d
	n = 2
	x = c
z:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if uint32((o+-32)&255) < 95 {
		goto A
	}
	y = 6
	z = (o + -8) & 255
	if uint32(y) <= uint32(z) {
		f = y
		goto f
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(z)+uint32(_consts[146]))))
	f = ah
f:
	if f^2147483647 < n {
		goto a
	}
	E = f + n
	F = x + -1
	if F != 0 {
		l = l + 1
		n = E
		x = F
		goto z
	}
	u = E
	goto d
A:
	A = 2
	B = o & 255
	if B == 34 {
		goto B
	}
	C = 1
C:
	if B == 92 {
		goto D
	}
	D = C
E:
	f = D
	goto f
B:
	C = A
	goto C
D:
	D = A
	goto E
s:
	K = e + -8
	if 5 < uint32(K) {
		goto F
	}
	if int32(base.Ui32(int32(55))>>(uint(K&255)%32))&1 != 0 {
		g = 2
		goto c
	}
F:
	if 65535 < uint32(e) {
		goto G
	}
	L = 6
H:
	g = L
	goto c
t:
	I = H
	goto u
v:
	J = H
	goto w
G:
	L = 12
	goto H
y:
	S = 2
	T = t & 65535
	if T == 34 {
		goto I
	}
	U = 1
J:
	if T == 92 {
		goto K
	}
	V = U
L:
	h = V
	goto e
I:
	U = S
	goto J
K:
	V = S
	goto L
}
func Fn5693(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, b, j, h, c, d, k, l, n, i, e int32
	_ = l
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b != j {
		i = f
		e = b
		goto a
	}
	h = int32(uint32(b)>>3) + 6
	if uint32(b^2147483647) < uint32(h) {
		goto b
	}
	c = h + b
	if 536870911 < uint32(c) {
		goto b
	}
	d = Fn2363(m, f, c<<2)
	a = m.M
	if d != 0 {
		goto c
	}
b:
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	l = Fn1131(m, k)
	a = m.M
	return -1
a:
	*(*int32)(unsafe.Add(a, uint32(g))) = e + 1
	*(*int32)(unsafe.Add(a, uint32(i+e<<2))) = l1
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = d
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = d
	e = n
	goto a
}
func Fn5715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, e, l, n, f, g, b, c, h, i, o, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if k&16 == 0 {
		goto b
	}
	e = 16947638
	l = Fn12684(m, e)
	a = m.M
	n = Fn3170(m, l1, e, l)
	a = m.M
	if n == 0 {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
c:
	g = l0 + 16
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	c = 0
	if b == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		d = c
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		d = c
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return d
b:
	o = Fn2179(m, l0, l1, l2, 0)
	a = m.M
	d = o
	goto a
}
func Fn5726(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, e, l, n, f, g, b, c, h, i, o, d int32
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if k&16 == 0 {
		goto b
	}
	e = 16956183
	l = Fn12684(m, e)
	a = m.M
	n = Fn3170(m, l1, e, l)
	a = m.M
	if n == 0 {
		goto b
	}
	if l2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
c:
	g = l0 + 32
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	c = 0
	if b == c {
		d = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		d = c
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		d = c
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return d
b:
	o = Fn2179(m, l0, l1, l2, 0)
	a = m.M
	d = o
	goto a
}
func Fn5741(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, b, j, k, l, n, e, f, g, h, i, c int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if d < 1 {
		goto b
	}
	b = 0
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	n = base.I32_rem_s(b+k, l)
	e = *(*int32)(unsafe.Add(a, uint32(j+n<<2)))
	if e == 0 {
		goto d
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
d:
	g = b + 1
	if d != g {
		b = g
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h == 0 {
		goto e
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		c = i
		goto a
	}
e:
	c = 0
a:
	return c
}
func Fn5768(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, i, j, k, c int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		c = e
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if f == 0 {
		goto d
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		c = g
		goto a
	}
d:
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if h == 0 {
		goto e
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		c = i
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if j == 0 {
		goto b
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		c = k
		goto a
	}
b:
	c = 0
a:
	return c
}
func Fn5855(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, e, f, c, g, h, i, j, w, k, l int32
	var n, x, y, o, z, p, A, B, C, D, q, E, F, d int32
	_ = E
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&1 != 0 {
		goto d
	}
	u = Fn558(m, l2)
	a = m.M
	if u != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, v, 16871316)
	a = m.M
f:
	k = -1
g:
	l = k
h:
	if -1 < l {
		goto i
	}
	n = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if o == n {
		p = n
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = z
j:
	A = Fn4117(m, p, x)
	a = m.M
	if A == 0 {
		d = -1
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(q) >> (uint(32-C<<3) % 32))
	E = Fn4102(m, B, 16786814, b)
	a = m.M
	d = q
b:
	m.G0 = b + 16
	return d
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	d = 0
	goto b
a:
	g = Fn1656(m, c)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	j = -1
	if g != j {
		goto k
	}
	w = Fn4116(m)
	a = m.M
	if w != 0 {
		k = j
		goto g
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	l = 0
	goto h
e:
	f = Fn506(m, l2)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
	goto f
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		c = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
	c = l2
	goto a
}
func Fn5859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var r, b, s, t, u, v, e, f, c, g, h, i, j, w, k, l int32
	var n, x, y, o, z, p, A, B, C, D, q, E, F, d int32
	_ = E
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&1 != 0 {
		goto d
	}
	u = Fn558(m, l2)
	a = m.M
	if u != 0 {
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, v, 16871316)
	a = m.M
f:
	k = -1
g:
	l = k
h:
	if -1 < l {
		goto i
	}
	n = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if o == n {
		p = n
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = z
j:
	A = Fn4117(m, p, x)
	a = m.M
	if A == 0 {
		d = -1
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	D = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	q = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(q) >> (uint(32-C<<3) % 32))
	E = Fn4102(m, B, 16786814, b)
	a = m.M
	d = q
b:
	m.G0 = b + 16
	return d
i:
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	d = 0
	goto b
a:
	g = Fn1656(m, c)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	j = -1
	if g != j {
		goto k
	}
	w = Fn4116(m)
	a = m.M
	if w != 0 {
		k = j
		goto g
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	l = 0
	goto h
e:
	f = Fn506(m, l2)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
	goto f
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		c = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
	c = l2
	goto a
}
func Fn5888(m *base.Module, l0 int32, l1 int32) int64 {
	c := m.M
	var a, e, f, g, b, d, h, i, j int32
	var k, l, n int64
	a = int32(*(*uint16)(unsafe.Add(c, uint32(l0+6))))
	e = int32(*(*uint8)(unsafe.Add(c, uint32(l0+4))))
	if e == 0 {
		b = a
	} else {
		if uint32(a&65535) < 60 {
			b = a
		} else {
			if l1&3 != 0 {
				b = a
			} else {
				f = base.I32_rem_u_s(l1, int32(100))
				if f == 0 {
					g = base.I32_rem_u_s(l1, int32(400))
					if g != 0 {
						b = a
					} else {
						b = a + 1
					}
				} else {
					b = a + 1
				}
			}
		}
	}
	d = l1 + -1
	h = base.I32_div_s(d, int32(4))
	i = base.I32_div_s(d, int32(-100))
	j = base.I32_div_s(d, int32(400))
	k = int64(*(*int16)(unsafe.Add(c, uint32(l0+8))))
	l = int64(*(*int8)(unsafe.Add(c, uint32(l0+10))))
	n = int64(*(*int8)(unsafe.Add(c, uint32(l0+11))))
	return (base.I64_extend_i32_u(b)&65535+base.I64_extend_i32_s(l1*365+h+i+j+-719528))*86400 + k*3600 + l*60 + n
}
func Fn5914(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, l, n, i, g, j, o, p, d, q, r, s, t, u int32
	var b, h, v, w, B, x, y, z, A, k int32
	e = 0
	c = Fn3051(m, 16907222)
	a = m.M
	if c == e {
		b = e
		goto a
	}
	f = Fn3051(m, 16782980)
	a = m.M
	if f != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < l {
		b = e
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	i = 0
	if n == i {
		u = i
		goto c
	}
	b = i
a:
	if b == 0 {
		k = e
		goto d
	}
	h = Fn848(m, b)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	if h == 0 {
		k = e
		goto d
	}
	B = Fn2169(m, l0, 16929996, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	if y != 0 {
		goto f
	}
	Fn2143(m, h)
	a = m.M
f:
	z = 0
	if B < z {
		goto i
	}
	A = 20199788
j:
	k = A
d:
	return k
c:
	Fn2143(m, c)
	a = m.M
	b = u
	goto a
h:
	g = Fn4395(m, c)
	a = m.M
	if g != 0 {
		goto k
	}
	d = 0
b:
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto g
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto g
	}
	Fn2143(m, f)
	a = m.M
g:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		b = d
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		b = d
		goto a
	}
	u = d
	goto c
k:
	j = Fn2166(m, g, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		d = j
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		d = j
		goto b
	}
	Fn2143(m, g)
	a = m.M
	d = j
	goto b
i:
	A = z
	goto j
}
func Fn5929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, v, l, w, n, o, x, d, e float64
	var i, y, p, z, q, A, j, B, g, k, C, D, h, E, r, f int32
	var s, F, G, t int32
	var u int64
	b = Fn1340(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto e
	}
	i = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if p == i {
		q = i
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = z
f:
	if q != 0 {
		t = i
		goto b
	}
e:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = A
	c = base.F64_abs(b)
	u = base.I64_reinterpret_f64(b)
	j = base.I32_wrap_i64(int64(uint64(u)>>52)) & 2047
	if uint32(j) < 1049 {
		goto g
	}
	v = Fn12585(m, c)
	a = m.M
	d = base.F64_add(v, float64(0.6931471805599453))
a:
	if u < 0 {
		goto h
	}
	e = d
i:
	if base.F64_ne(b, b) != 0 {
		goto j
	}
	if base.F64_ne(e, e) != 0 {
		goto c
	}
j:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto k
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
k:
	B = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if k == B {
		goto l
	}
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = C
	D = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = D + -1
	f = k
d:
	Fn2196(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = e
	s = f
m:
	return s
b:
	return t
g:
	if !(uint32(j) < 1024) {
		l = float64(1)
		w = Fn12585(m, base.F64_add(base.F64_add(c, c), base.F64_div(l, base.F64_add(c, base.F64_sqrt(base.F64_add(base.F64_mul(b, b), l))))))
		a = m.M
		d = w
		goto a
	}
	if uint32(j) < 997 {
		d = c
		goto a
	}
	n = base.F64_mul(b, b)
	o = float64(1)
	x = Fn12587(m, base.F64_add(c, base.F64_div(n, base.F64_add(base.F64_sqrt(base.F64_add(n, o)), o))))
	a = m.M
	d = x
	goto a
h:
	e = base.F64_neg(d)
	goto i
c:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, G, 16863694)
	a = m.M
	t = F
	goto b
l:
	h = Fn2371(m, 16)
	a = m.M
	if h == 0 {
		E = Fn4136(m)
		a = m.M
		s = E
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20184012
	r = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < r {
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = r + 1
	f = h
	goto d
}
func Fn5934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, n, o, g, d, c, p, q, e float64
	var j, z, r, A, s, B, k, t, u, v, C, D, h, l, E, F int32
	var i, G, w, f, x, H, I, y int32
	b = Fn1340(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto d
	}
	j = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if r == j {
		s = j
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = A
e:
	if s != 0 {
		y = j
		goto a
	}
d:
	B = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = B
	k = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(b))>>32)) & 2147483647
	if uint32(k) < 2146435072 {
		goto f
	}
	e = base.F64_add(b, b)
g:
	if base.F64_ne(b, b) != 0 {
		goto h
	}
	if base.F64_ne(e, e) != 0 {
		goto b
	}
h:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto i
	}
	if base.F64_eq(base.F64_abs(e), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
i:
	D = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	if l == D {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[29]))) = F + -1
	f = l
c:
	Fn2196(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = e
	x = f
k:
	return x
a:
	return y
f:
	if uint32(k) <= 1048575 {
		goto l
	}
	u = k
	v = 715094163
	o = b
m:
	C = base.I32_div_u_s(u, int32(3))
	g = base.F64_copysign(base.F64_reinterpret_i64(base.I64_extend_i32_u(C+v)<<32), o)
	d = base.F64_mul(base.F64_mul(g, g), base.F64_div(g, b))
	c = base.F64_reinterpret_i64(base.I64_reinterpret_f64(base.F64_mul(g, base.F64_add(base.F64_mul(base.F64_mul(d, base.F64_mul(d, d)), base.F64_add(base.F64_mul(d, float64(0.14599619288661245)), float64(-0.758397934778766))), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(1.6214297201053545)), float64(-1.8849797954337717))), float64(1.87595182427177)))))&-1073741824 + 2147483648)
	p = base.F64_div(b, base.F64_mul(c, c))
	q = base.F64_add(base.F64_mul(c, base.F64_div(base.F64_sub(p, c), base.F64_add(base.F64_add(c, c), p))), c)
n:
	e = q
	goto g
l:
	n = base.F64_mul(b, float64(1.8014398509481984e+16))
	t = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(n))>>32)) & 2147483647
	if t == 0 {
		q = b
		goto n
	}
	u = t
	v = 696219795
	o = n
	goto m
b:
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, I, 16863694)
	a = m.M
	y = H
	goto a
j:
	i = Fn2371(m, 16)
	a = m.M
	if i == 0 {
		G = Fn4136(m)
		a = m.M
		x = G
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20184012
	w = *(*int32)(unsafe.Add(a, _consts[28]))
	if 1073741823 < w {
		f = i
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[28])) = w + 1
	f = i
	goto c
}
func Fn5989(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, b, i, j, k, l, e, d, n, f, o, g, p, q, r, s int32
	var t, c int32
	_ = t
	h = m.G0
	b = h - 16
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if i != 20184012 {
		e = Fn2633(m, l1, 20282952, 0)
		a = m.M
		if e != 0 {
			c = e
		} else {
			d = 0
			n = *(*int32)(unsafe.Add(a, _consts[0]))
			f = *(*int32)(unsafe.Add(a, uint32(n+88)))
			if f == d {
				g = d
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(f+4)))
				g = o
			}
			if g != 0 {
				c = d
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
				q = *(*int32)(unsafe.Add(a, uint32(p+12)))
				*(*int32)(unsafe.Add(a, uint32(b))) = q
				r = 0
				s = *(*int32)(unsafe.Add(a, _consts[5]))
				t = Fn4102(m, s, 16944679, b)
				a = m.M
				c = r
			}
		}
	} else {
		j = *(*int32)(unsafe.Add(a, _consts[147]))
		k = *(*int32)(unsafe.Add(a, uint32(j+64)))
		l = m.T0[k].(func(*base.Module, int32) int32)(m, l1)
		a = m.M
		c = l
	}
	m.G0 = b + 16
	return c
}
func Fn6087(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if d == 0 {
		goto b
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if f == 0 {
		goto c
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if h == 0 {
		goto d
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if j == 0 {
		goto e
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
e:
	b = 0
a:
	return b
}
func Fn6139(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, g, e, n, h, i, o, p, q, j, r, s, b, t int32
	var u, v, w, x, y, z, A, k, l int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto d
	}
	g = -4
	e = l0 + g
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	h = n & g
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	i = d + 4
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o&3 | h
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	j = q + 3824
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r + -1
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = s & 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t != 1 {
		goto e
	}
	if b == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12724(m, w)
	a = m.M
	Fn12724(m, v)
	a = m.M
	Fn12724(m, u)
	a = m.M
	Fn12724(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
a:
	A = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	return
e:
	if b == 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12724(m, z)
	a = m.M
	Fn12724(m, y)
	a = m.M
	Fn12724(m, x)
	a = m.M
	Fn12724(m, b)
	a = m.M
	goto b
	goto b
}
func Fn6151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, n, o, p, c, g, h, i, j, k, l, b int32
	_ = o
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 0 {
		goto c
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if f == 20199196 {
		goto b
	}
	n = Fn2626(m, f, 20199196)
	a = m.M
	if n != 0 {
		goto b
	}
	o = Fn4135(m)
	a = m.M
	c = 0
d:
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if g == 0 {
		goto e
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if i == 0 {
		goto f
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if k == 0 {
		goto g
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		b = l
		goto a
	}
g:
	b = 0
a:
	return b
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = p
	goto d
}
func Fn6378(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, c, v, w, k, x, d, e, y, z, l, b, n, o, p int32
	var q, r, h, s, A, t, B, f, C, g, u int32
	_ = w
	i = l0 + 20
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		goto c
	}
	c = Fn2361(m, 32)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	if c != 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Fn1131(m, v)
	a = m.M
	return 0
a:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = u + 1
e:
	return g
b:
	x = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36])))
	if e == x {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[36]))) = y
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[37]))) = z + -1
	Fn2196(m, e)
	a = m.M
	b = e
g:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = h
	s = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | A&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = n
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	t = o + 3824
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	f = b
h:
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	if f != 0 {
		g = f
		goto a
	}
	return 0
c:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		g = k
		goto a
	}
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+12))) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 4
	goto b
f:
	l = Fn4219(m, 20191392)
	a = m.M
	if l != 0 {
		b = l
		goto g
	}
	Fn1776(m, 20194596)
	a = m.M
	f = 0
	goto h
}
func Fn6437(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, h, b, i, j, c, k, l, n, o, p, q, d, r int32
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if e&1 == 0 {
		c = l3
		goto a
	}
	if 1 <= l3 {
		goto c
	}
	return -1
a:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 66 {
		goto b
	}
	if 3 <= c {
		goto d
	}
	return -1
c:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	g = 15
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(g)
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	b = l0 + 4
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	j = i & 254
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	c = l3 + -1
	goto a
b:
	return 0
d:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	n = 27
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(n)
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = 40
	*(*uint8)(unsafe.Add(a, uint32(o+1))) = uint8(p)
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	d = 66
	*(*uint8)(unsafe.Add(a, uint32(q+2))) = uint8(d)
	r = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = r + 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
	goto b
}
func Fn6522(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, c, g, h, d, r, s, t, i, j, e, k, l, n, o int32
	var p, u, q int32
	_ = s
	b = l0 + 24
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	c = *(*int32)(unsafe.Add(a, uint32(f+8)))
	g = 1
	h = c >> (uint(g) % 32)
	if l1 < h {
		d = h | g
	} else {
		d = l1
	}
	if c <= d^2147483647 {
		t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		i = -1
		j = Fn778(m, b, d+c)
		a = m.M
		if i < j {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(b)))
			*(*int32)(unsafe.Add(a, uint32(b))) = 0
			k = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < k {
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = l
				if l != 0 {
				} else {
					Fn2143(m, e)
					a = m.M
				}
			}
		}
		if j == -1 {
			q = i
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
			o = 16
			p = n + o
			*(*int32)(unsafe.Add(a, uint32(l0+12))) = p + (t - f + -16)
			u = *(*int32)(unsafe.Add(a, uint32(n+8)))
			*(*int32)(unsafe.Add(a, uint32(l0+o))) = p + u
			q = 0
		}
		return q
	}
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	s = Fn1131(m, r)
	a = m.M
	return -1
}
func Fn6534(m *base.Module, l0 int32) {
	a := m.M
	var c, f, d, g, e, p, h, i, q, r, s, j, t, u, b, k int32
	var l, v, n, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
		goto c
	}
	g = -4
	e = l0 + g
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	h = p & g
	*(*int32)(unsafe.Add(a, uint32(h))) = d
	i = d + 4
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = q&3 | h
	r = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	j = s + 3824
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t + -1
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = u & 1
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto d
	}
	if uint32(b) < 4 {
		goto a
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
b:
	return
}
func Fn6539(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, f, i, d, w, x, y, z, A, e, p, B, q, g, n, c int32
	var j, r, s, t, u, o, C, b, k, D, E, F, l, h int32
	v = m.G0
	f = v - 16
	m.G0 = f
	i = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if -1 < d {
		goto e
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, x, 16908936)
	a = m.M
	c = w
a:
	if c != 0 {
		goto f
	}
	h = 0
b:
	m.G0 = f + 16
	return h
f:
	j = 0
	r = Fn1660(m, l0+12, 8, 1, j)
	a = m.M
	if r != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		h = j
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		h = j
		goto b
	}
	Fn2143(m, c)
	a = m.M
	h = j
	goto b
e:
	if i == 0 {
		goto h
	}
	if d == 1 {
		y = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		c = y*24 + 20270004
		goto a
	}
h:
	if d == 0 {
		c = 20269984
		goto a
	}
	if !(uint32(d) < 2147483631) {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, A, 16930143)
		a = m.M
		c = z
		goto a
	}
	e = Fn2371(m, d+17)
	a = m.M
	if e == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20155376
	p = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < p {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = p + 1
j:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(e+d+16))) = uint8(B)
	g = e
k:
	if i == 0 {
		n = g
		goto c
	}
	if d == 0 {
		n = g
		goto c
	}
	base.MemoryCopy(m, g+16, i, d)
	c = g
	goto a
c:
	c = n
	goto a
i:
	q = Fn4136(m)
	a = m.M
	if q != 0 {
		g = q
		goto k
	}
	n = 0
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(f))) = c
	u = 16986767
	o = 0
	C = m.G0
	b = C - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u
	k = Fn4647(m, u, o)
	a = m.M
	if k < o {
		l = o
		goto d
	}
	if k != 0 {
		goto l
	}
	l = 20199788
d:
	m.G0 = b + 16
	h = l
	goto b
l:
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = D
	if k == 1 {
		E = Fn4648(m, b+8, b+4)
		a = m.M
		l = E
		goto d
	}
	F = Fn4649(m, b+8, b+4, 0, k)
	a = m.M
	l = F
	goto d
}
func Fn6602(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, n, o, p, b, e, f, g, h, i, j, k, l, c int32
	_ = o
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20199196 {
		goto b
	}
	n = Fn2626(m, d, 20199196)
	a = m.M
	if n != 0 {
		goto b
	}
	o = Fn4135(m)
	a = m.M
	b = 0
c:
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == 0 {
		goto d
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
d:
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if g == 0 {
		goto e
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		c = h
		goto a
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if i == 0 {
		goto f
	}
	j = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, i, l2)
	a = m.M
	if j != 0 {
		c = j
		goto a
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if k == 0 {
		goto g
	}
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	if l != 0 {
		c = l
		goto a
	}
g:
	c = 0
a:
	return c
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = p
	goto c
}
func Fn6613(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, b, k, y, e, z, l, n, c, A, o, p, B, q, C int32
	var r, s, D, t, i, u, v, E, f, h, w, x, g int32
	_ = D
	d = 0
	j = Fn1321(m, l1)
	a = m.M
	if j < d {
		g = d
		goto a
	}
	b = Fn1647(m, j)
	a = m.M
	if b == 0 {
		g = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	y = m.G0
	e = y - 16
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if z != 20226624 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if l != -1 {
		v = l
		goto c
	}
e:
	n = Fn2164(m, b)
	a = m.M
	if n != -1 {
		v = n
		goto c
	}
	c = Fn4124(m)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c+4)))
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	if A == o {
		goto f
	}
	Fn4104(m, c)
	a = m.M
	f = -1
b:
	m.G0 = e + 16
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != -1 {
		goto g
	}
	if 1073741823 < h {
		g = d
		goto a
	}
	w = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		g = d
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return g
c:
	E = Fn1812(m, k, b, v)
	a = m.M
	f = E
	goto b
f:
	p = *(*int32)(unsafe.Add(a, uint32(k+4)))
	if p != 20194384 {
		goto h
	}
	r = 17038132
	s = o
i:
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c
	D = Fn4102(m, s, r, e)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		f = -1
		goto b
	}
	i = -1
	u = t + i
	*(*int32)(unsafe.Add(a, uint32(c))) = u
	if u != 0 {
		f = i
		goto b
	}
	Fn2143(m, c)
	a = m.M
	f = i
	goto b
h:
	B = Fn2626(m, p, 20194384)
	a = m.M
	if B != 0 {
		goto j
	}
	q = 17038173
k:
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	r = q
	s = C
	goto i
j:
	q = 17038132
	goto k
g:
	if 1073741823 < h {
		goto d
	}
	x = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	g = 20199788
	goto a
}
func Fn6631(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, c int32
	var d, e int64
	f = m.G0
	b = f - 16
	m.G0 = b
	if l1 != 20199788 {
		goto b
	}
	e = base.I64_extend_i32_s(int32(-1)) * 1000000000
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int64)(unsafe.Add(a, uint32(j+16))) = e
	c = 20199788
a:
	m.G0 = b + 16
	return c
b:
	g = Fn4872(m, b+8, l1, 3, 1000000000)
	a = m.M
	if g < 0 {
		c = 0
		goto a
	}
	d = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if -1 < d {
		e = d
		goto c
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, i, 16931035)
	a = m.M
	c = h
	goto a
}
func Fn6634(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, i, j, c, f, d, g, e, h int32
	_ = j
	b = Fn2361(m, 12)
	a = m.M
	if b != 0 {
		c = *(*int32)(unsafe.Add(a, uint32(l0)))
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		d = *(*int32)(unsafe.Add(a, _consts[126]))
		g = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+4))) = d
		e = *(*int32)(unsafe.Add(a, _consts[148]))
		h = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b+8))) = e
		return b
	}
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	j = Fn1131(m, i)
	a = m.M
	return b
}
func Fn6636(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, d, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
	} else {
		h = g + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = h
		if h != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
	} else {
		j = i + -1
		*(*int32)(unsafe.Add(a, uint32(d))) = j
		if j != 0 {
		} else {
			Fn2143(m, d)
			a = m.M
		}
	}
	Fn2364(m, l0)
	a = m.M
	return
}
func Fn6701(m *base.Module, l0 int32) {
	a := m.M
	var b, g, d, h, e, x, i, j, y, z, A, k, B, C, D, E int32
	var c, l, F, G, n, o, f, p, H, q, I, r, J, K, s, L int32
	var N, t, u, v, w int32
	_ = E
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		x = *(*int32)(unsafe.Add(a, uint32(e)))
		i = x & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		y = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = y&3 | i
		z = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = z
		A = *(*int32)(unsafe.Add(a, _consts[8]))
		k = A + 3824
		B = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = B + -1
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = C & 1
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+96)))
	E = m.T0[D].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	c = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149])))
	if 254 < uint32(l) {
		G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		n = *(*int32)(unsafe.Add(a, uint32(G+84)))
		o = l0 + -8
		f = *(*int32)(unsafe.Add(a, uint32(o)))
		if f == 0 {
		} else {
			p = -4
			H = *(*int32)(unsafe.Add(a, uint32(l0+p)))
			q = H & p
			*(*int32)(unsafe.Add(a, uint32(q))) = f
			I = 0
			*(*int32)(unsafe.Add(a, uint32(o))) = I
			r = f + 4
			J = *(*int32)(unsafe.Add(a, uint32(r)))
			*(*int32)(unsafe.Add(a, uint32(r))) = J&3 | q
			K = *(*int32)(unsafe.Add(a, _consts[8]))
			s = K + 3824
			L = *(*int32)(unsafe.Add(a, uint32(s)))
			*(*int32)(unsafe.Add(a, uint32(s))) = L + -1
		}
		N = *(*int32)(unsafe.Add(a, _consts[8]))
		t = N + 3752
		u = *(*int32)(unsafe.Add(a, uint32(t)))
		if u < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
		}
		Fn2374(m, l0+(n<<17>>31-base.B2i32(n&24 != 0))<<3)
		a = m.M
		v = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = w
			if w != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
		return
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = F
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[149]))) = l + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[150]))) = l0
	return
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var h, c, b, e, f, g, i, j, k, l, n, o, p, d int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l2 == 0 {
		goto a
	}
	if l3 != 1 {
		goto a
	}
	if l4 == 0 {
		g = l2
		goto c
	}
a:
	b = 0
	e = 1
	f = Fn4243(m, l2, l3, b, l4, 20467096, e, e, b, b, c+12)
	a = m.M
	if f == b {
		d = b
		goto b
	}
	g = f
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i != 0 {
		goto d
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[70]))
	Fn4115(m, k, 17017778)
	a = m.M
	d = j
b:
	m.G0 = c + 16
	return d
d:
	l = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	p = Fn6695(m, n, l0, o)
	a = m.M
	d = p
	goto b
}
func Fn6737(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, d, e, l, f, n, o, c int32
	_ = k
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		d = -1
		e = Fn2162(m, l1)
		a = m.M
		if e < 0 {
			c = d
		} else {
			if e == 0 {
				f = l0 + 58
				n = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				o = n & 254
				*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(o)
				c = 0
			} else {
				l = *(*int32)(unsafe.Add(a, _consts[6]))
				Fn4115(m, l, 16916565)
				a = m.M
				c = d
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		i = *(*int32)(unsafe.Add(a, uint32(h+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		j = *(*int32)(unsafe.Add(a, _consts[18]))
		k = Fn4102(m, j, 16950478, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn6768(m *base.Module, l0 int32) {
	a := m.M
	var e, v, w, i, f, j, g, k, h, l, c, n, o, p, d, q int32
	var r, s, t, b, u, x, y int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[151])))
	v = *(*int32)(unsafe.Add(a, uint32(e+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&2 != 0 {
		i = e + 12
		f = *(*int32)(unsafe.Add(a, uint32(i)))
		if f != 0 {
			*(*int64)(unsafe.Add(a, uint32(i))) = 0
			j = e + 8
			g = *(*int32)(unsafe.Add(a, uint32(j)))
			k = 0
			*(*int32)(unsafe.Add(a, uint32(j))) = k
			if g+-1 < k {
			} else {
				h = g<<2 + f + -4
				l = g
				for {
					c = *(*int32)(unsafe.Add(a, uint32(h)))
					if c == 0 {
					} else {
						n = *(*int32)(unsafe.Add(a, uint32(c)))
						if 1073741823 < n {
						} else {
							o = n + -1
							*(*int32)(unsafe.Add(a, uint32(c))) = o
							if o != 0 {
							} else {
								Fn2143(m, c)
								a = m.M
							}
						}
					}
					p = l + -1
					if 0 < p {
						h = h + -4
						l = p
						continue
					}
					break
					break
				}
			}
			Fn2364(m, f)
			a = m.M
		} else {
		}
	} else {
		Fn4146(m, 16961758, 1574)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[151])))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[151]))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = r
			if r != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[152])))
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[152]))) = t
	if s == t {
	} else {
		b = s
		for {
			u = *(*int32)(unsafe.Add(a, uint32(b+8)))
			x = *(*int32)(unsafe.Add(a, uint32(b+4)))
			y = *(*int32)(unsafe.Add(a, uint32(b)))
			Fn2364(m, b)
			a = m.M
			m.T0[y].(func(*base.Module, int32))(m, x)
			a = m.M
			if u != 0 {
				b = u
				continue
			}
			break
			break
		}
	}
	return
}
func Fn6844(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, t, u, v, b, w, x, y, c, k, z, l, A, n, B, C int32
	var d, D, E, F, e, o, G, p, H, q, f, g, r, h, i, I int32
	var s int32
	_ = I
	if l2 == 2 {
		goto a
	}
	j = 2
	t = Fn4244(m, 16930369, l2, j, j)
	a = m.M
	if t == 0 {
		return 0
	}
a:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = m.G0
	b = v - 16
	m.G0 = b
	w = Fn1652(m, u, b+12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if x == 0 {
		c = w
		goto b
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, y, 16791302)
	a = m.M
	c = -1
b:
	m.G0 = b + 16
	if c != -1 {
		goto c
	}
	k = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if l == k {
		n = k
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = A
d:
	if n != 0 {
		return 0
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = m.G0
	d = C - 16
	m.G0 = d
	D = Fn1652(m, B, d+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		e = D
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, F, 16791302)
	a = m.M
	e = -1
e:
	m.G0 = d + 16
	if e == -1 {
		goto f
	}
	f = e + -1
g:
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, g)
	a = m.M
	r = 0
	if r < c {
		goto h
	}
	h = r
i:
	if f < h {
		goto j
	}
	i = h
k:
	I = Fn12337(m, i)
	a = m.M
	s = i + 1
	if s <= f {
		i = s
		goto k
	}
j:
	if g != 0 {
		goto l
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = 0
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if p == o {
		q = o
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = H
m:
	if q != 0 {
		return 0
	}
	f = -2
	goto g
h:
	h = c
	goto i
n:
	return 20199788
l:
	Fn4780(m, g)
	a = m.M
	goto n
}
func Fn6869(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, j, e, z, A, d, k, l, n, B, C, o, c, D, E, F int32
	var p, G, g, q, r, h, H, s, f, t, b, I, J, K, u, L int32
	var N, v, O, w, P, x, Q, i int32
	_, _ = I, N
	y = m.G0
	j = 16
	e = y - j
	m.G0 = e
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&j == 0 {
		goto j
	}
	d = Fn2165(m, l0, 16845591)
	a = m.M
	if d != 0 {
		goto k
	}
	h = 0
c:
	if h != 0 {
		goto l
	}
	i = 0
d:
	m.G0 = e + 16
	return i
l:
	H = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = H
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if 250 < uint32(s) {
		goto m
	}
	f = int32(*(*int16)(unsafe.Add(a, uint32(s<<1)+uint32(_consts[153]))))
	if f != 0 {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
	b = -1
a:
	I = base.B2i32(b != -1)
	if b != -1 {
		goto e
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[94]))
	if K == J {
		goto e
	}
	u = 0
	L = *(*int32)(unsafe.Add(a, _consts[126]))
	N = Fn4138(m, L, u, u)
	a = m.M
o:
	v = 0
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if w == v {
		x = v
		goto p
	}
	P = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = P
p:
	if x == 0 {
		goto f
	}
	i = 0
	goto d
b:
	D = Fn558(m, c)
	a = m.M
	if D != 0 {
		goto q
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, F, 16811188)
	a = m.M
	g = E
g:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto h
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto h
	}
	Fn2143(m, c)
	a = m.M
h:
	h = g
	goto c
j:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < o {
		c = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = o + 1
	c = l1
	goto b
k:
	k = Fn503(m, d, l1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto i
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto i
	}
	Fn2143(m, d)
	a = m.M
i:
	if k != 0 {
		c = k
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, C, 16923263)
	a = m.M
	h = B
	goto c
q:
	p = Fn1654(m, c)
	a = m.M
	if p != -1 {
		goto r
	}
	G = Fn4116(m)
	a = m.M
	if G != 0 {
		g = 0
		goto g
	}
r:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = p
	g = 1
	goto g
f:
	Q = Fn1647(m, b)
	a = m.M
	i = Q
	goto d
e:
	if b != -1 {
		goto f
	}
	goto o
n:
	if -2 < f {
		goto s
	}
	switch f&255 + -1 {
	case 0:
		t = 200809
		goto t
	case 1:
		goto u
	default:
	case 3:
		goto v
	case 5, 6:
		goto w
	case 9:
		goto x
	case 10:
		goto y
	}
s:
	t = f
t:
	b = t
	goto a
x:
	b = 0
	goto a
w:
	b = 1
	goto a
y:
	b = 2147483647
	goto a
v:
	b = 65536
	goto a
u:
	b = 131072
	goto a
}
func Fn6904(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var J, h, K, g, i, b, q, r, s, t, L, u, v, w, x, j int32
	var N, k, c, y, z, A, B, C, D, E, F, O, l, G, d, H int32
	var P, n, o, e, I, f, p int32
	J = m.G0
	h = J - 16
	m.G0 = h
	if l4 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	i = K
d:
	b = 0
	q = Fn4243(m, l2, l3, b, l4, 20474616, b, b, b, b, h+12)
	a = m.M
	if q == b {
		p = b
		goto e
	}
	r = q
	s = i
h:
	t = 0
	if l3 == t-s {
		v = 1
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	u = Fn2162(m, L)
	a = m.M
	if u < 0 {
		p = t
		goto e
	}
	v = u
i:
	if v != 0 {
		goto j
	}
	w = l0 + 20
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		c = x
		goto k
	}
	j = 0
	N = Fn2660(m, l1)
	a = m.M
	k = Fn6908(m, N, l0, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(w))) = k
	if k == j {
		o = j
		goto b
	}
	c = k
k:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y <= 1073741823 {
		goto l
	}
	f = c
a:
	p = f
e:
	m.G0 = h + 16
	return p
g:
	g = 0
	if l2 == g {
		i = g
		goto d
	}
	if l3 == 0 {
		r = l2
		s = g
		goto h
	}
	i = g
	goto d
c:
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 1
m:
	f = e
	goto a
b:
	f = o
	goto a
j:
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z != 0 {
		e = z
		goto c
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if A == 0 {
		goto n
	}
	D = base.B2i32(A == 7)
o:
	if D != 0 {
		goto p
	}
	E = l0 + 20
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		d = F
		goto f
	}
	O = Fn2660(m, l1)
	a = m.M
	l = Fn6908(m, O, l0, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	if l != 0 {
		d = l
		goto f
	}
	G = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = G
	f = G
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
	f = c
	goto a
n:
	B = 0
	C = Fn6900(m, l1, l0, B, 40960)
	a = m.M
	if C == -1 {
		o = B
		goto b
	}
	D = C
	goto o
p:
	P = Fn2660(m, l1)
	a = m.M
	n = Fn6908(m, P, l0, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
	if n != 0 {
		e = n
		goto c
	}
	o = 0
	goto b
f:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = H + 1
q:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = d
	e = d
	goto c
}
func Fn6933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, i, aa, ab, ac, d, u, ad, ae, af, v, j, ag, w, x, y int32
	var e, k, ah, z, A, l, f, b, n, o, B, ai, C, D, E, p int32
	var F, G, q, H, I, J, aj, K, L, ak, N, O, P, r, Q, R int32
	var s, S, T, al, am, an, ao, g, c, U, ap, aq, V, ar, W, t int32
	var as, X, at, Y, au, av, h int32
	Z = m.G0
	i = Z - 16
	m.G0 = i
	aa = Fn1652(m, l1, i+12)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ab == 0 {
		d = aa
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, ac, 16791302)
	a = m.M
	d = -1
d:
	m.G0 = i + 16
	if d == -1 {
		goto e
	}
	u = -65
	if uint32(u) < uint32(d+u) {
		goto f
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ae, 16930881)
	a = m.M
	return ad
b:
	return h
e:
	t = 0
	as = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(as+88)))
	if X == t {
		Y = t
		goto g
	}
	at = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = at
g:
	if Y != 0 {
		h = t
		goto b
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, av, 16930881)
	a = m.M
	h = au
	goto b
f:
	af = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = af
	if uint32(d+-65) < 4294967232 {
		y = 19556624
		goto h
	}
	v = d
	j = 19556624
i:
	ag = Fn12684(m, j)
	a = m.M
	w = j + ag + 1
	x = v + -1
	if x != 0 {
		v = x
		j = w
		goto i
	}
	y = w
h:
	e = Fn12542(m, y)
	a = m.M
	k = 20199788
	ah = *(*int32)(unsafe.Add(a, _consts[94]))
	if ah != 0 {
		h = k
		goto b
	}
	if e == 0 {
		h = k
		goto b
	}
	z = 16895941
	A = int32(*(*int8)(unsafe.Add(a, _consts[154])))
	l = A & 255
	if l != 0 {
		goto j
	}
	c = e
a:
	if c != 0 {
		h = k
		goto b
	}
	U = Fn12684(m, e)
	a = m.M
	if -1 < U {
		goto k
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, aq, 16901505)
	a = m.M
	W = ap
l:
	return W
j:
	f = 0
	b = Fn12676(m, e, A)
	a = m.M
	if b == f {
		g = f
		goto c
	}
	n = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	if n != 0 {
		goto m
	}
	c = b
	goto a
c:
	c = g
	goto a
m:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if o == 0 {
		g = f
		goto c
	}
	B = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if B != 0 {
		goto n
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	C = 8
	D = ai<<(uint(C)%32) | o
	E = l<<(uint(C)%32) | n
	if D != E {
		goto o
	}
	c = b
	goto a
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if J == 0 {
		g = f
		goto c
	}
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if aj != 0 {
		goto p
	}
	K = 8
	L = 16
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	N = 24
	O = J<<(uint(K)%32) | o<<(uint(L)%32) | ak<<(uint(N)%32)
	P = n<<(uint(L)%32) | l<<(uint(N)%32) | B<<(uint(K)%32)
	if O != P {
		goto q
	}
	c = b
	goto a
o:
	p = b
	F = D
r:
	G = p + 1
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+2))))
	if q == 0 {
		goto s
	}
	H = F<<8&65280 | q
	if H != E {
		p = G
		F = H
		goto r
	}
s:
	if q&255 != 0 {
		goto t
	}
	I = 0
u:
	c = I
	goto a
t:
	I = G
	goto u
p:
	al = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if al == 0 {
		g = f
		goto c
	}
	am = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if am != 0 {
		goto v
	}
	an = Fn12694(m, b, z)
	a = m.M
	c = an
	goto a
q:
	r = b
	Q = O
w:
	R = r + 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+3))))
	if s == 0 {
		goto x
	}
	S = (Q | s) << 8
	if S != P {
		r = R
		Q = S
		goto w
	}
x:
	if s&255 != 0 {
		goto y
	}
	T = 0
z:
	c = T
	goto a
y:
	T = R
	goto z
v:
	ao = Fn12695(m, b, z)
	a = m.M
	g = ao
	goto c
k:
	V = 0
	ar = Fn3049(m, e, U, 1, V, V)
	a = m.M
	W = ar
	goto l
}
func Fn6934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, c, l, n, o, d, e, p, q, b, f, g, r, h, s, i int32
	var t, u, j int32
	k = m.G0
	c = k - 16
	m.G0 = c
	l = Fn1652(m, l1, c+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		d = l
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, o, 16791302)
	a = m.M
	d = -1
b:
	m.G0 = c + 16
	if d == -1 {
		goto c
	}
	e = -65
	if uint32(e) < uint32(d+e) {
		goto d
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, q, 16930881)
	a = m.M
	return p
a:
	return j
c:
	g = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if h == g {
		i = g
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = s
e:
	if i == 0 {
		goto f
	}
	return 0
d:
	b = *(*int32)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[159])))
	if b == 0 {
		return 20199788
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		j = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f + 1
	return b
f:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, u, 16930881)
	a = m.M
	j = t
	goto a
}
func Fn6973(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, d, i, o, j, h, p, b, f, q, r, s, c, g, k, l int32
	var e int32
	var t int64
	n = m.G0
	d = n - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i != -1 {
		e = i
	} else {
		t = *(*int64)(unsafe.Add(a, uint32(l0+12)))
		o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
		*(*int64)(unsafe.Add(a, uint32(d))) = t
		j = 16899128
		h = 0
		p = m.G0
		b = p - 16
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = j
		f = Fn4647(m, j, h)
		a = m.M
		if f < h {
			c = h
		} else {
			if f != 0 {
				q = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
				if f != 1 {
					s = Fn4649(m, b+8, b+4, 0, f)
					a = m.M
					c = s
				} else {
					r = Fn4648(m, b+8, b+4)
					a = m.M
					c = r
				}
			} else {
				c = 20199788
			}
		}
		m.G0 = b + 16
		if c == 0 {
			e = -1
		} else {
			g = Fn2164(m, c)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
			k = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < k {
				e = g
			} else {
				l = k + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = l
				if l != 0 {
					e = g
				} else {
					Fn2143(m, c)
					a = m.M
					e = g
				}
			}
		}
	}
	m.G0 = d + 16
	return e
}
func Fn7017(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, c, i, j, k, b, l, n, o, f, p, q, r, s, t int32
	var g, u, v, d int32
	_, _ = p, s
	h = m.G0
	e = 16
	c = h - e
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
		if r&16 != 0 {
			t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
			g = t
		} else {
			s = Fn4135(m)
			a = m.M
			g = -1
		}
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
			v = Fn872(m, 20301152, c+8, -2147483646, 0)
			a = m.M
			d = v
		} else {
			u = Fn2151(m, l0)
			a = m.M
			d = u
		}
	} else {
		k = m.G0
		b = k - 16
		m.G0 = b
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		if l1 != 20199788 {
			n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			o = *(*int32)(unsafe.Add(a, uint32(n+12)))
			f = o
		} else {
			f = 16921210
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16861008
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(b))) = 16965716
		p = Fn4102(m, l, 16849158, b)
		a = m.M
		m.G0 = b + 16
		d = 0
	}
	m.G0 = c + 16
	return d
}
func Fn7023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, f, d, i, g, b, j, k, c, e, l, n, o, p, q int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	d = h<<8 | f
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	b = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[160])))
	if uint32(g) < 3 {
		c = b
	} else {
		if f&3 != 0 {
			c = b
		} else {
			j = base.I32_rem_u_s(d, int32(100))
			if j == 0 {
				k = base.I32_rem_u_s(d, int32(400))
				if k != 0 {
					c = b
				} else {
					c = b + 1
				}
			} else {
				c = b + 1
			}
		}
	}
	e = d + -1
	l = base.I32_div_s(e, int32(4))
	n = base.I32_div_s(e, int32(-100))
	o = base.I32_div_s(e, int32(400))
	p = base.I32_rem_s(d*365+(i+l)+n+o+c+-359, int32(7))
	q = Fn1647(m, p+1)
	a = m.M
	return q
}
func Fn7024(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, f, e, i, g, b, j, k, c, d, l, n, o, p int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	e = h<<8 | f
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	b = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[160])))
	if uint32(g) < 3 {
		c = b
	} else {
		if f&3 != 0 {
			c = b
		} else {
			j = base.I32_rem_u_s(e, int32(100))
			if j == 0 {
				k = base.I32_rem_u_s(e, int32(400))
				if k != 0 {
					c = b
				} else {
					c = b + 1
				}
			} else {
				c = b + 1
			}
		}
	}
	d = e + -1
	l = base.I32_div_s(d, int32(4))
	n = base.I32_div_s(d, int32(-100))
	o = base.I32_div_s(d, int32(400))
	p = Fn1647(m, l+i+d*365+n+o+c)
	a = m.M
	return p
}
func Fn7025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, f, d, i, g, b, j, k, c, e, l, n, o, p, q int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	d = h<<8 | f
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	b = *(*int32)(unsafe.Add(a, uint32(g<<2)+uint32(_consts[160])))
	if uint32(g) < 3 {
		c = b
	} else {
		if f&3 != 0 {
			c = b
		} else {
			j = base.I32_rem_u_s(d, int32(100))
			if j == 0 {
				k = base.I32_rem_u_s(d, int32(400))
				if k != 0 {
					c = b
				} else {
					c = b + 1
				}
			} else {
				c = b + 1
			}
		}
	}
	e = d + -1
	l = base.I32_div_s(e, int32(4))
	n = base.I32_div_s(e, int32(-100))
	o = base.I32_div_s(e, int32(400))
	p = base.I32_rem_s(d*365+(i+l)+n+o+c+-359, int32(7))
	q = Fn1647(m, p)
	a = m.M
	return q
}
func Fn7049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, e, c, i, j, k, b, l, n, o, f, p, q, r, s, t int32
	var g, u, v, d int32
	_, _ = p, s
	h = m.G0
	e = 16
	c = h - e
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
		if r&16 != 0 {
			t = *(*int32)(unsafe.Add(a, uint32(l1+8)))
			g = t
		} else {
			s = Fn4135(m)
			a = m.M
			g = -1
		}
		if g != 0 {
			*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1
			*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0
			v = Fn872(m, 20301152, c+8, -2147483646, 0)
			a = m.M
			d = v
		} else {
			u = Fn2151(m, l0)
			a = m.M
			d = u
		}
	} else {
		k = m.G0
		b = k - 16
		m.G0 = b
		l = *(*int32)(unsafe.Add(a, _consts[5]))
		if l1 != 20199788 {
			n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			o = *(*int32)(unsafe.Add(a, uint32(n+12)))
			f = o
		} else {
			f = 16921210
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16861008
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(b))) = 16965716
		p = Fn4102(m, l, 16849158, b)
		a = m.M
		m.G0 = b + 16
		d = 0
	}
	m.G0 = c + 16
	return d
}
func Fn7074(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, u, c, d, v, w, x, e, y, N, z, f, g, h, A, i int32
	var j, B, C, D, k, E, O, F, l, n, P, o, G, p, q, H int32
	var I, J, r, K, Q, L, s, t, R int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 20479068 {
		goto i
	}
	u = 20479068
	c = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if c != 0 {
		goto j
	}
	d = b
k:
	if d != u {
		goto l
	}
	g = 1
d:
	if g == 0 {
		goto m
	}
i:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 20476112 {
		goto e
	}
	A = 20476112
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto n
	}
	j = h
o:
	if j != A {
		goto p
	}
	n = 1
f:
	if n != 0 {
		goto e
	}
	return 20200580
m:
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if o == 20476112 {
		goto g
	}
	G = 20476112
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto q
	}
	q = o
r:
	if q != G {
		goto s
	}
	t = 1
h:
	if t != 0 {
		goto g
	}
	return 20200580
a:
	g = f
	goto d
j:
	w = 0
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if x < 1 {
		f = w
		goto a
	}
	e = c + 16
	y = x
t:
	N = *(*int32)(unsafe.Add(a, uint32(e)))
	if N == u {
		goto u
	}
	z = y + -1
	if z == 0 {
		f = w
		goto a
	}
	e = e + 4
	y = z
	goto t
v:
	f = 0
	goto a
l:
	v = *(*int32)(unsafe.Add(a, uint32(d+128)))
	if v != 0 {
		d = v
		goto k
	}
	goto v
u:
	g = 1
	goto d
e:
	P = Fn6964(m, l0, l1, 1)
	a = m.M
	return P
b:
	n = l
	goto f
n:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if D < 1 {
		l = C
		goto b
	}
	k = i + 16
	E = D
w:
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	if O == A {
		goto x
	}
	F = E + -1
	if F == 0 {
		l = C
		goto b
	}
	k = k + 4
	E = F
	goto w
y:
	l = 0
	goto b
p:
	B = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if B != 0 {
		j = B
		goto o
	}
	goto y
x:
	n = 1
	goto f
g:
	R = Fn6964(m, l1, l0, 1)
	a = m.M
	return R
c:
	t = s
	goto h
q:
	I = 0
	J = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if J < 1 {
		s = I
		goto c
	}
	r = p + 16
	K = J
z:
	Q = *(*int32)(unsafe.Add(a, uint32(r)))
	if Q == G {
		goto A
	}
	L = K + -1
	if L == 0 {
		s = I
		goto c
	}
	r = r + 4
	K = L
	goto z
B:
	s = 0
	goto c
s:
	H = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if H != 0 {
		q = H
		goto r
	}
	goto B
A:
	t = 1
	goto h
}
func Fn7109(m *base.Module, l0 int32) {
	a := m.M
	var d, b, e, f, g, c, h, i, j, k int32
	d = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(d))) = 0
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	g = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(g))) = 0
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = i
			if i != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(j+160)))
	m.T0[k].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn7115(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, b, c, i, d, e, j, k, l, f, n, r, o, g, h, s int32
	var t, u, v, w, x, p int32
	_ = w
	q = m.G0
	b = q - 16
	m.G0 = b
	if l1 == 20199788 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20479068 {
		goto a
	}
	i = 20479068
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto d
	}
	e = c
e:
	if e != i {
		goto f
	}
	h = 1
c:
	if h != 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16922735
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[5]))
	w = Fn4102(m, v, 16851848, b)
	a = m.M
	p = u
g:
	m.G0 = b + 16
	return p
a:
	x = Fn7112(m, l0)
	a = m.M
	p = x
	goto g
b:
	h = g
	goto c
d:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto b
	}
	f = d + 16
	n = l
h:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if r == i {
		goto i
	}
	o = n + -1
	if o == 0 {
		g = k
		goto b
	}
	f = f + 4
	n = o
	goto h
j:
	g = 0
	goto b
f:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto e
	}
	goto j
i:
	h = 1
	goto c
}
func Fn7190(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, G, e, H, g, I, n, o, h, p, q, J, i, K, r int32
	var L, N, O, P, j, Q, c, s, k, t, u, R, S, v, w, b int32
	var x, T, y, U, V, z, W, X, f, Y, A, B, C, D, E, Z int32
	var F, aa int32
	_ = P
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = 20481668
	G = m.G0
	e = G - 16
	m.G0 = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if H&2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+448)))
	if g == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if I == l {
		j = g
		goto b
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(d+172)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 2 {
		goto a
	}
	h = n + 20
	p = o + -1
g:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q+85))))
	if J&2 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(q+448)))
	if i == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if K == l {
		j = i
		goto b
	}
c:
	r = p + -1
	if r != 0 {
		h = h + 4
		p = r
		goto g
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = Fn4102(m, O, 16924376, e)
	a = m.M
	j = N
b:
	m.G0 = e + 16
	Q = *(*int32)(unsafe.Add(a, uint32(j+12)))
	c = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	s = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+84)))
	t = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if k&4 == s {
		w = t
		goto h
	}
	u = *(*int32)(unsafe.Add(a, uint32(c+444)))
	R = *(*int32)(unsafe.Add(a, uint32(u+16)))
	S = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = R + S
	w = t + v<<2 + (v+3)&-4 + 4
h:
	b = Fn4220(m, w, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != s))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = x + 1
i:
	Fn2196(m, b)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if T&4 == 0 {
		goto d
	}
	Fn1892(m, b, c)
	a = m.M
d:
	if b == 0 {
		goto e
	}
	y = 12
	U = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = U
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b+y))) = V
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < z {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	W = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = X
	f = b + -8
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y == 0 {
		goto k
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return b
k:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	E = b + -4
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | Z&3
	F = A + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	goto e
}
func Fn7226(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, l, G, e, H, g, I, n, o, h, p, q, J, i, K, r int32
	var L, N, O, P, j, s, Q, c, t, k, u, v, R, S, w, x int32
	var b, y, T, U, V, z, W, X, f, Y, A, B, C, D, E, Z int32
	var F, aa int32
	_ = P
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = 20481668
	G = m.G0
	e = G - 16
	m.G0 = e
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if H&2 == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(d+448)))
	if g == 0 {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(g+44)))
	if I == l {
		j = g
		goto b
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(d+172)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 2 {
		goto a
	}
	h = n + 20
	p = o + -1
g:
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(q+85))))
	if J&2 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(q+448)))
	if i == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if K == l {
		j = i
		goto b
	}
c:
	r = p + -1
	if r != 0 {
		h = h + 4
		p = r
		goto g
	}
a:
	L = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[5]))
	P = Fn4102(m, O, 16924376, e)
	a = m.M
	j = N
b:
	m.G0 = e + 16
	s = 12
	Q = *(*int32)(unsafe.Add(a, uint32(j+s)))
	c = *(*int32)(unsafe.Add(a, uint32(Q+s)))
	t = 0
	k = *(*int32)(unsafe.Add(a, uint32(c+84)))
	u = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if k&4 == t {
		x = u
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+444)))
	R = *(*int32)(unsafe.Add(a, uint32(v+16)))
	S = *(*int32)(unsafe.Add(a, uint32(v+12)))
	w = R + S
	x = u + w<<2 + (w+3)&-4 + 4
h:
	b = Fn4220(m, x, (int32(uint32(k)>>14)&1+base.B2i32(k&24 != t))<<3)
	a = m.M
	if b == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = y + 1
i:
	Fn2196(m, b)
	a = m.M
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if T&4 == 0 {
		goto d
	}
	Fn1892(m, b, c)
	a = m.M
d:
	if b == 0 {
		goto e
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(b+8))) = U
	V = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = V
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < z {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = z + 1
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	W = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = W
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = X
	f = b + -8
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	if Y == 0 {
		goto k
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	return b
k:
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = f
	E = b + -4
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | Z&3
	F = A + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = f
	goto e
}
func Fn7266(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, e, c, g, h, i, d, l, n, o, b, p, q, r, j, s int32
	var t, f int32
	_ = s
	k = m.G0
	e = k - 16
	m.G0 = e
	if l1 == 0 {
		goto a
	}
	if l2 != 1 {
		goto a
	}
	if l3 == 0 {
		i = l1
		goto c
	}
a:
	c = 0
	g = 1
	h = Fn4243(m, l1, l2, c, l3, 20483612, g, g, c, c, e+12)
	a = m.M
	if h == c {
		f = c
		goto b
	}
	i = h
c:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if n&16 != 0 {
		goto d
	}
	o = m.G0
	b = o - 16
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, _consts[5]))
	if d != 20199788 {
		goto e
	}
	j = 16921210
f:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17049156
	*(*int32)(unsafe.Add(a, uint32(b))) = 16935691
	s = Fn4102(m, p, 16849158, b)
	a = m.M
	m.G0 = b + 16
	f = 0
b:
	m.G0 = e + 16
	return f
d:
	t = Fn1325(m, d)
	a = m.M
	f = t
	goto b
e:
	q = *(*int32)(unsafe.Add(a, uint32(d+4)))
	r = *(*int32)(unsafe.Add(a, uint32(q+12)))
	j = r
	goto f
}
func Fn7326(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, E, F, k, G, l, n, H, h, o, d, I, p int32
	var e, i, q, r, c, s, t, f, u, J, K, v, L, w, N, O int32
	var x, j, P, Q, y, g, z, A int32
	B = m.G0
	b = B - 32
	m.G0 = b
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if C < 0 {
	} else {
		D = int32(*(*int8)(unsafe.Add(a, uint32(l0+12))))
		if -1 < D {
		} else {
			E = 0
			F = *(*int32)(unsafe.Add(a, _consts[0]))
			k = F + 88
			G = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = E
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
			l = 16
			n = b + l
			H = m.G0
			h = H - l
			m.G0 = h
			*(*int32)(unsafe.Add(a, uint32(h)+12)) = n
			o = *(*int32)(unsafe.Add(a, _consts[161]))
			d = Fn3063(m, 16984230, n)
			a = m.M
			if d != 0 {
				I = *(*int32)(unsafe.Add(a, _consts[22]))
				if o != 0 {
					p = o
				} else {
					p = I
				}
				e = Fn3415(m, d, p, 1, l1, 0)
				a = m.M
				if e != 0 {
					i = 0
					q = *(*int32)(unsafe.Add(a, uint32(e)))
					if 1073741823 < q {
						c = i
					} else {
						r = q + -1
						*(*int32)(unsafe.Add(a, uint32(e))) = r
						if r != 0 {
							c = i
						} else {
							Fn2143(m, e)
							a = m.M
							c = i
						}
					}
				} else {
					c = -1
				}
				s = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < s {
					f = c
				} else {
					t = s + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = t
					if t != 0 {
						f = c
					} else {
						Fn2143(m, d)
						a = m.M
						f = c
					}
				}
			} else {
				f = -1
			}
			m.G0 = h + 16
			if f == 0 {
			} else {
				u = 0
				J = *(*int32)(unsafe.Add(a, _consts[162]))
				K = *(*int32)(unsafe.Add(a, _consts[0]))
				v = *(*int32)(unsafe.Add(a, uint32(K+88)))
				if v == u {
					w = u
				} else {
					L = *(*int32)(unsafe.Add(a, uint32(v+4)))
					w = L
				}
				N = Fn4117(m, w, J)
				a = m.M
				if N == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = l0
					O = m.G0
					x = 16
					j = O - x
					m.G0 = j
					*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
					Fn4119(m, 16984187, b, 0)
					a = m.M
					m.G0 = j + x
				}
			}
			P = 0
			Q = *(*int32)(unsafe.Add(a, _consts[0]))
			y = Q + 88
			g = *(*int32)(unsafe.Add(a, uint32(y)))
			*(*int32)(unsafe.Add(a, uint32(y))) = G
			if g == P {
			} else {
				z = *(*int32)(unsafe.Add(a, uint32(g)))
				if 1073741823 < z {
				} else {
					A = z + -1
					*(*int32)(unsafe.Add(a, uint32(g))) = A
					if A != 0 {
					} else {
						Fn2143(m, g)
						a = m.M
					}
				}
			}
		}
	}
	m.G0 = b + 32
	return 20199788
}
func Fn7367(m *base.Module) int32 {
	a := m.M
	var e, Q, k, R, S, q, T, r, U, V, W, s, c, d, t, X int32
	var Y, u, v, b, f, Z, w, x, y, z, A, aa, l, n, B, ab int32
	var g, C, D, h, E, F, o, G, ac, H, i, I, J, K, L, ad int32
	var ae, N, j, O, P, p int32
	e = 0
	Q = m.G0
	k = Q - 16
	m.G0 = k
	R = *(*int32)(unsafe.Add(a, _consts[126]))
	S = *(*int32)(unsafe.Add(a, _consts[0]))
	q = *(*int32)(unsafe.Add(a, uint32(S+88)))
	if q == e {
		r = e
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = T
k:
	U = Fn4117(m, r, R)
	a = m.M
	if U == 0 {
		p = e
		goto f
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[0]))
	s = W + 88
	c = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	d = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if d == 0 {
		goto g
	}
	t = k + 12
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if d != 0 {
		goto l
	}
	Fn4146(m, 16961948, 604)
	a = m.M
	o = -1
h:
	G = 0
	ac = *(*int32)(unsafe.Add(a, _consts[0]))
	H = ac + 88
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if i == G {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	if J != 0 {
		goto b
	}
	Fn2143(m, i)
	a = m.M
b:
	if o != 27 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto i
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto i
	}
	Fn2143(m, c)
	a = m.M
i:
	p = 1
f:
	m.G0 = k + 16
	return p
g:
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[0]))
	N = ae + 88
	j = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = c
	if j == ad {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < O {
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = P
	if P != 0 {
		goto c
	}
	Fn2143(m, j)
	a = m.M
c:
	p = e
	goto f
l:
	X = *(*int32)(unsafe.Add(a, uint32(d+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+84)))
	u = Y & 16777216
	if u != 0 {
		b = d
		goto j
	}
	v = Fn506(m, d)
	a = m.M
	if v != 0 {
		b = v
		goto j
	}
	o = -1
	goto h
j:
	f = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(f) {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+12)))
	h = Z * (1 - f&3)
d:
	if u != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	o = h
	goto h
m:
	w = 3
	x = int32(uint32(f) >> (uint(w) % 32))
	y = f & w
	z = 1 - y
	A = x<<2 + b
	aa = *(*int32)(unsafe.Add(a, uint32(A+8)))
	l = aa
	n = A + 4
	B = x + -1
n:
	if 4 <= uint32(l) {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)))
	g = ab | l<<30
	C = B + -1
	if 0 < C {
		l = g
		n = n + -4
		B = C
		goto n
	}
	if g < 0 {
		goto o
	}
	h = g * z
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(t))) = z
	h = -1
	goto d
o:
	if uint32(y) < 2 {
		goto a
	}
	D = -2147483648
	if g == D {
		h = D
		goto d
	}
	goto a
	goto a
}
func Fn7369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, d, b, e, f, l, n, c, o, p, q, g, h, r, i, s int32
	var j, t, u, v int32
	k = m.G0
	d = k - 16
	m.G0 = d
	if l2 == 0 {
		goto a
	}
	if 1 < uint32(l3) {
		goto a
	}
	if l4 == 0 {
		f = l2
		goto d
	}
a:
	b = 0
	e = Fn4243(m, l2, l3, b, l4, 20486608, b, 1, b, b, d+12)
	a = m.M
	if e == b {
		goto b
	}
	f = e
d:
	if l3 < 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = m.G0
	c = n - 16
	m.G0 = c
	o = Fn1652(m, l, c+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		g = o
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, q, 16791302)
	a = m.M
	g = -1
e:
	m.G0 = c + 16
	if g != -1 {
		goto c
	}
	h = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if i == h {
		j = h
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = s
f:
	if j != 0 {
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Fn4115(m, v, 16957340)
	a = m.M
b:
	m.G0 = d + 16
	return 0
}
func Fn7370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, d, b, e, f, l, n, c, o, p, q, g, h, r, i, s int32
	var j, t, u, v int32
	k = m.G0
	d = k - 16
	m.G0 = d
	if l2 == 0 {
		goto a
	}
	if 1 < uint32(l3) {
		goto a
	}
	if l4 == 0 {
		f = l2
		goto d
	}
a:
	b = 0
	e = Fn4243(m, l2, l3, b, l4, 20486652, b, 1, b, b, d+12)
	a = m.M
	if e == b {
		goto b
	}
	f = e
d:
	if l3 < 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = m.G0
	c = n - 16
	m.G0 = c
	o = Fn1652(m, l, c+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		g = o
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, q, 16791302)
	a = m.M
	g = -1
e:
	m.G0 = c + 16
	if g != -1 {
		goto c
	}
	h = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if i == h {
		j = h
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = s
f:
	if j != 0 {
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Fn4115(m, v, 17003237)
	a = m.M
b:
	m.G0 = d + 16
	return 0
}
func Fn7371(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, v, b, w, x, d, y, z, A, k, B, C, e, D, c, E int32
	var F, l, n, G, H, o, g, p, i, I, J, q, r, K, s, t int32
	var L, f, u, N int32
	var h int64
	_, _ = B, J
	j = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	w = Fn515(m, l1, b, 1)
	a = m.M
	if -1 < w {
		C = m.G0
		e = C - 32
		m.G0 = e
		D = *(*int32)(unsafe.Add(a, uint32(b+8)))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
		c = Fn869(m, l0, 20298544, 16891897, e+16)
		a = m.M
		if c != 0 {
			E = *(*int32)(unsafe.Add(a, uint32(c+4)))
			F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
			if F&8 != 0 {
				o = 8
				g = *(*int32)(unsafe.Add(a, uint32(c+o)))
				p = *(*int32)(unsafe.Add(a, uint32(b+o)))
				if g <= p {
					if g == 0 {
					} else {
						K = *(*int32)(unsafe.Add(a, uint32(b)))
						base.MemoryCopy(m, K, c+16, g)
					}
					s = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < s {
					} else {
						t = s + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = t
						if t != 0 {
						} else {
							Fn2143(m, c)
							a = m.M
						}
					}
					L = Fn1669(m, g)
					a = m.M
					f = L
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = p
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
					i = 0
					I = *(*int32)(unsafe.Add(a, _consts[6]))
					J = Fn4102(m, I, 16953030, e)
					a = m.M
					q = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < q {
						f = i
					} else {
						r = q + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = r
						if r != 0 {
							f = i
						} else {
							Fn2143(m, c)
							a = m.M
							f = i
						}
					}
				}
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < l {
				} else {
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = n
					if n != 0 {
					} else {
						Fn2143(m, c)
						a = m.M
					}
				}
				G = 0
				H = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4115(m, H, 16842345)
				a = m.M
				f = G
			}
		} else {
			f = 0
		}
		m.G0 = e + 32
		u = f
	} else {
		x = m.G0
		d = x - 16
		m.G0 = d
		y = *(*int32)(unsafe.Add(a, _consts[5]))
		if l1 != 20199788 {
			z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			A = *(*int32)(unsafe.Add(a, uint32(z+12)))
			k = A
		} else {
			k = 16921210
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16800617
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(d))) = 16876682
		B = Fn4102(m, y, 16849158, d)
		a = m.M
		m.G0 = d + 16
		u = j
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N == 0 {
	} else {
		Fn514(m, b)
		a = m.M
	}
	m.G0 = b + 48
	return u
}
func Fn7373(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, v, b, w, x, d, y, z, A, k, B, C, e, D, c, E int32
	var F, l, n, G, H, o, g, p, i, I, J, q, r, K, s, t int32
	var L, f, u, N int32
	var h int64
	_, _ = B, J
	j = 0
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = j
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	w = Fn515(m, l1, b, 1)
	a = m.M
	if -1 < w {
		C = m.G0
		e = C - 32
		m.G0 = e
		D = *(*int32)(unsafe.Add(a, uint32(b+8)))
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = D
		c = Fn869(m, l0, 20298572, 16891897, e+16)
		a = m.M
		if c != 0 {
			E = *(*int32)(unsafe.Add(a, uint32(c+4)))
			F = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
			if F&8 != 0 {
				o = 8
				g = *(*int32)(unsafe.Add(a, uint32(c+o)))
				p = *(*int32)(unsafe.Add(a, uint32(b+o)))
				if g <= p {
					if g == 0 {
					} else {
						K = *(*int32)(unsafe.Add(a, uint32(b)))
						base.MemoryCopy(m, K, c+16, g)
					}
					s = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < s {
					} else {
						t = s + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = t
						if t != 0 {
						} else {
							Fn2143(m, c)
							a = m.M
						}
					}
					L = Fn1669(m, g)
					a = m.M
					f = L
				} else {
					*(*int32)(unsafe.Add(a, uint32(e))) = p
					*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
					i = 0
					I = *(*int32)(unsafe.Add(a, _consts[6]))
					J = Fn4102(m, I, 16953030, e)
					a = m.M
					q = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < q {
						f = i
					} else {
						r = q + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = r
						if r != 0 {
							f = i
						} else {
							Fn2143(m, c)
							a = m.M
							f = i
						}
					}
				}
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < l {
				} else {
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = n
					if n != 0 {
					} else {
						Fn2143(m, c)
						a = m.M
					}
				}
				G = 0
				H = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4115(m, H, 16842345)
				a = m.M
				f = G
			}
		} else {
			f = 0
		}
		m.G0 = e + 32
		u = f
	} else {
		x = m.G0
		d = x - 16
		m.G0 = d
		y = *(*int32)(unsafe.Add(a, _consts[5]))
		if l1 != 20199788 {
			z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			A = *(*int32)(unsafe.Add(a, uint32(z+12)))
			k = A
		} else {
			k = 16921210
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16800617
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(d))) = 17003221
		B = Fn4102(m, y, 16849158, d)
		a = m.M
		m.G0 = d + 16
		u = j
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if N == 0 {
	} else {
		Fn514(m, b)
		a = m.M
	}
	m.G0 = b + 48
	return u
}
func Fn7389(m *base.Module, l0 int32) {
	a := m.M
	var f, n, b, o, g, d, h, i, p, q, r, s, j, e, t, c int32
	var u, v, w, k, l int32
	_, _ = p, u
	f = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	g = o + 88
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if d == f {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = i
			if i != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16905336
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[94]))
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = *(*int32)(unsafe.Add(a, _consts[163]))
	s = m.G0
	j = 16
	e = s - j
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	c = Fn867(m, t, r, 16878078, b)
	a = m.M
	m.G0 = e + j
	if c == 0 {
	} else {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[163]))
		w = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4106(m, w, v, c)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = l
			if l != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	m.G0 = b + 16
	return
}
func Fn7391(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, i, j, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < f {
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		j = Fn872(m, 20291276, b+12, -2147483647, 0)
		a = m.M
		c = j
	} else {
		g = 0
		d = *(*int32)(unsafe.Add(a, _consts[6]))
		h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if h == g {
			Fn4115(m, d, 16801249)
			a = m.M
			c = 0
		} else {
			Fn4115(m, d, 16955244)
			a = m.M
			c = 0
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7393(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, i, j, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < f {
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		j = Fn872(m, 20299744, b+12, -2147483647, 0)
		a = m.M
		c = j
	} else {
		g = 0
		d = *(*int32)(unsafe.Add(a, _consts[6]))
		h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if h == g {
			Fn4115(m, d, 16801249)
			a = m.M
			c = 0
		} else {
			Fn4115(m, d, 16955244)
			a = m.M
			c = 0
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, i, j, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < f {
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		j = Fn872(m, 20298600, b+12, -2147483647, 0)
		a = m.M
		c = j
	} else {
		g = 0
		d = *(*int32)(unsafe.Add(a, _consts[6]))
		h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if h == g {
			Fn4115(m, d, 16801249)
			a = m.M
			c = 0
		} else {
			Fn4115(m, d, 16955244)
			a = m.M
			c = 0
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, i, j, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < f {
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		j = Fn872(m, 20291008, b+12, -2147483647, 0)
		a = m.M
		c = j
	} else {
		g = 0
		d = *(*int32)(unsafe.Add(a, _consts[6]))
		h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if h == g {
			Fn4115(m, d, 16801249)
			a = m.M
			c = 0
		} else {
			Fn4115(m, d, 16955244)
			a = m.M
			c = 0
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7396(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, i, j, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < f {
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		j = Fn872(m, 20293584, b+12, -2147483647, 0)
		a = m.M
		c = j
	} else {
		g = 0
		d = *(*int32)(unsafe.Add(a, _consts[6]))
		h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if h == g {
			Fn4115(m, d, 16801249)
			a = m.M
			c = 0
		} else {
			Fn4115(m, d, 16955244)
			a = m.M
			c = 0
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, o, e, f, c, g, h, i, p, j, d, k, l int32
	n = m.G0
	b = n - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
			f = 0
			c = Fn872(m, 20283696, b+8, -2147483646, f)
			a = m.M
			if c == f {
				i = 0
				p = *(*int32)(unsafe.Add(a, _consts[0]))
				j = p + 88
				d = *(*int32)(unsafe.Add(a, uint32(j)))
				*(*int32)(unsafe.Add(a, uint32(j))) = i
				if d == i {
				} else {
					k = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < k {
					} else {
						l = k + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = l
						if l != 0 {
						} else {
							Fn2143(m, d)
							a = m.M
						}
					}
				}
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = h
					if h != 0 {
					} else {
						Fn2143(m, c)
						a = m.M
					}
				}
			}
		}
	}
	m.G0 = b + 16
	return 20199788
}
func Fn7401(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, c, k, l, n, f, o, p, g, q int32
	var d int64
	_ = o
	e = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	i = Fn515(m, l1, b, 1)
	a = m.M
	if -1 < i {
		p = Fn7402(m, l0, b, 0)
		a = m.M
		g = p
	} else {
		j = m.G0
		c = j - 16
		m.G0 = c
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		if l1 != 20199788 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			n = *(*int32)(unsafe.Add(a, uint32(l+12)))
			f = n
		} else {
			f = 16921210
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16800617
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(c))) = 16876682
		o = Fn4102(m, k, 16849158, c)
		a = m.M
		m.G0 = c + 16
		g = e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
	} else {
		Fn514(m, b)
		a = m.M
	}
	m.G0 = b + 48
	return g
}
func Fn7403(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, h, b, i, j, c, k, l, n, f, o, p, g, q int32
	var d int64
	_ = o
	e = 0
	h = m.G0
	b = h - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = e
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = d
	i = Fn515(m, l1, b, 1)
	a = m.M
	if -1 < i {
		p = Fn7402(m, l0, b, 1)
		a = m.M
		g = p
	} else {
		j = m.G0
		c = j - 16
		m.G0 = c
		k = *(*int32)(unsafe.Add(a, _consts[5]))
		if l1 != 20199788 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			n = *(*int32)(unsafe.Add(a, uint32(l+12)))
			f = n
		} else {
			f = 16921210
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16800617
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(c))) = 17003221
		o = Fn4102(m, k, 16849158, c)
		a = m.M
		m.G0 = c + 16
		g = e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
	} else {
		Fn514(m, b)
		a = m.M
	}
	m.G0 = b + 48
	return g
}
func Fn7414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, d, h, i, j, c int32
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < f {
		i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
		j = Fn872(m, 20303244, b+12, -2147483647, 0)
		a = m.M
		c = j
	} else {
		g = 0
		d = *(*int32)(unsafe.Add(a, _consts[6]))
		h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		if h == g {
			Fn4115(m, d, 16801249)
			a = m.M
			c = 0
		} else {
			Fn4115(m, d, 16955244)
			a = m.M
			c = 0
		}
	}
	m.G0 = b + 16
	return c
}
func Fn7418(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	b = 0
a:
	return b
}
func Fn7435(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, c, e, i, j, k, l, f, d, g, b int32
	_ = l
	h = m.G0
	c = h - 16
	m.G0 = c
	if l0 == 0 {
		b = -1
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		i = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
		if i&16 != 0 {
			b = 0
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(e+12)))
			*(*int32)(unsafe.Add(a, uint32(c))) = j
			k = *(*int32)(unsafe.Add(a, _consts[5]))
			l = Fn4102(m, k, 17044266, c)
			a = m.M
			f = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < f {
				b = -1
			} else {
				d = -1
				g = f + d
				*(*int32)(unsafe.Add(a, uint32(l0))) = g
				if g != 0 {
					b = d
				} else {
					Fn2143(m, l0)
					a = m.M
					b = d
				}
			}
		}
	}
	m.G0 = c + 16
	return b
}
func Fn7438(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, d, b, e, f, l, n, c, o, p, q, g, h, r, i, s int32
	var j, t, u, v int32
	k = m.G0
	d = k - 16
	m.G0 = d
	if l2 == 0 {
		goto a
	}
	if 1 < uint32(l3) {
		goto a
	}
	if l4 == 0 {
		f = l2
		goto d
	}
a:
	b = 0
	e = Fn4243(m, l2, l3, b, l4, 20489264, b, 1, b, b, d+12)
	a = m.M
	if e == b {
		goto b
	}
	f = e
d:
	if l3 < 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = m.G0
	c = n - 16
	m.G0 = c
	o = Fn1652(m, l, c+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		g = o
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, q, 16791302)
	a = m.M
	g = -1
e:
	m.G0 = c + 16
	if g != -1 {
		goto c
	}
	h = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if i == h {
		j = h
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = s
f:
	if j != 0 {
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Fn4115(m, v, 16957340)
	a = m.M
b:
	m.G0 = d + 16
	return 0
}
func Fn7439(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, d, b, e, f, l, n, c, o, p, q, g, h, r, i, s int32
	var j, t, u, v int32
	k = m.G0
	d = k - 16
	m.G0 = d
	if l2 == 0 {
		goto a
	}
	if 1 < uint32(l3) {
		goto a
	}
	if l4 == 0 {
		f = l2
		goto d
	}
a:
	b = 0
	e = Fn4243(m, l2, l3, b, l4, 20489308, b, 1, b, b, d+12)
	a = m.M
	if e == b {
		goto b
	}
	f = e
d:
	if l3 < 1 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	n = m.G0
	c = n - 16
	m.G0 = c
	o = Fn1652(m, l, c+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if p == 0 {
		g = o
		goto e
	}
	q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, q, 16791302)
	a = m.M
	g = -1
e:
	m.G0 = c + 16
	if g != -1 {
		goto c
	}
	h = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	i = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if i == h {
		j = h
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = s
f:
	if j != 0 {
		goto b
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	v = *(*int32)(unsafe.Add(a, uint32(u+4)))
	Fn4115(m, v, 16921672)
	a = m.M
b:
	m.G0 = d + 16
	return 0
}
func Fn7451(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, h, i, j, d, k, l, e, f, n, c int32
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h != 0 {
		d = l0 + 16
		k = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
		l = k & 226
		*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(l)
		e = 20199788
		f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if f == e {
			c = e
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
			n = Fn872(m, 20299212, b+12, -2147483647, 0)
			a = m.M
			c = n
		}
	} else {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, j, 16953536)
		a = m.M
		c = i
	}
	m.G0 = b + 16
	return c
}
func Fn7478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, F, G, c, g, p, h, i, j, H, n, I, J, q, f, k int32
	var K, r, s, t, u, v, e, w, x, L, y, z, A, N, B, O int32
	var l, d, C, o, D, P, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if b == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[164]))
		return F
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	g = G - c
	if l1 < g {
		goto e
	}
	p = g
f:
	if l1 < 0 {
		goto g
	}
	h = p
h:
	if 0 < c {
		goto i
	}
	if g <= h {
		goto j
	}
i:
	i = h + c
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if c != 0 {
		goto d
	}
	if i < j {
		goto d
	}
	H = Fn3181(m, b)
	a = m.M
	d = H
a:
	if d != 0 {
		o = d
		goto c
	}
	E = 0
k:
	return E
e:
	p = l1
	goto f
g:
	h = g
	goto h
c:
	D = l0 + 72
	P = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = P + h
	E = o
	goto k
j:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		o = b
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = C + 1
	o = b
	goto c
d:
	if c < 0 {
		goto l
	}
	if i < j {
		goto m
	}
	n = j
n:
	if -1 < n {
		goto o
	}
l:
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4115(m, J, 16930626)
	a = m.M
	d = I
	goto a
o:
	q = 20276568
	if i < c {
		l = q
		goto b
	}
	if j <= c {
		l = q
		goto b
	}
	f = n - c
	k = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if k&64 == 0 {
		goto p
	}
	if k&32 == 0 {
		goto q
	}
	r = b + 20
r:
	s = r + c
	if f != 1 {
		goto s
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	u = t & 255
	if t < 0 {
		goto t
	}
	v = u*24 + 20303428
u:
	d = v
	goto a
m:
	n = i
	goto n
b:
	d = l
	goto a
p:
	z = b + 28
	A = int32(uint32(k)>>2) & 7
	if k&32 != 0 {
		B = z
		goto v
	}
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	B = N
v:
	O = Fn3055(m, A, B+A*c, f)
	a = m.M
	l = O
	goto b
q:
	K = *(*int32)(unsafe.Add(a, uint32(b+28)))
	r = K
	goto r
s:
	e = Fn3041(m, f, 127)
	a = m.M
	if e != 0 {
		goto w
	}
	d = 0
	goto a
t:
	v = u<<5 + 20302404
	goto u
w:
	w = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if w&32 == 0 {
		goto x
	}
	if w&64 != 0 {
		goto y
	}
	x = 28
z:
	y = e + x
A:
	if f == 0 {
		l = e
		goto b
	}
	base.MemoryCopy(m, y, s, f)
	d = e
	goto a
x:
	L = *(*int32)(unsafe.Add(a, uint32(e+28)))
	y = L
	goto A
y:
	x = 20
	goto z
}
func Fn7502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, c, i, d, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 1 <= f {
		b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if b != 0 {
			c = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < c {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
			}
			i = Fn2166(m, b, 20287388)
			a = m.M
			d = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < d {
			} else {
				e = d + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = e
				if e != 0 {
				} else {
					Fn2143(m, b)
					a = m.M
				}
			}
			return i
		}
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, h, 16955208)
		a = m.M
		return g
	}
	return 20151768
}
func Fn7599(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn7613(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, b, f, g, s, t, h, i, e, j, u, c, k, v, w, l int32
	var x, n, y, d, o, z, A, p, q int32
	r = m.G0
	b = r - 32
	m.G0 = b
	f = 12
	g = l0 + f
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(t+f)))
	i = Fn12691(m, h, 46)
	a = m.M
	if i != 0 {
		e = i + 1
	} else {
		e = h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if s != -1 {
		x = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = e
		n = b + 16
		y = m.G0
		d = y - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
		o = d + 12
		Fn2993(m, o)
		a = m.M
		z = Fn3064(m, o, 17035740, n)
		a = m.M
		if -1 < z {
			A = Fn3010(m, d+12)
			a = m.M
			p = A
		} else {
			Fn2997(m, d+12)
			a = m.M
			p = 0
		}
		m.G0 = d + 48
		q = p
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = j
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		u = m.G0
		c = u - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		k = c + 12
		Fn2993(m, k)
		a = m.M
		v = Fn3064(m, k, 17038503, b)
		a = m.M
		if -1 < v {
			w = Fn3010(m, c+12)
			a = m.M
			l = w
		} else {
			Fn2997(m, c+12)
			a = m.M
			l = 0
		}
		m.G0 = c + 48
		q = l
	}
	m.G0 = b + 32
	return q
}
func Fn7626(m *base.Module, l0 int32) {
	a := m.M
	var c, g, d, h, e, z, i, j, A, B, C, k, D, E, F, l int32
	var b, n, o, G, p, q, f, r, H, s, I, t, J, K, u, L int32
	var N, v, w, x, y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == 0 {
	} else {
		h = -4
		e = l0 + h
		z = *(*int32)(unsafe.Add(a, uint32(e)))
		i = z & h
		*(*int32)(unsafe.Add(a, uint32(i))) = d
		j = d + 4
		A = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = A&3 | i
		B = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = B
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		k = C + 3824
		D = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = D + -1
		E = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = E & 1
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if F == 0 {
	} else {
		Fn3366(m, l0)
		a = m.M
	}
	l = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(G+84)))
	q = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	if f == 0 {
	} else {
		r = -4
		H = *(*int32)(unsafe.Add(a, uint32(l0+r)))
		s = H & r
		*(*int32)(unsafe.Add(a, uint32(s))) = f
		I = 0
		*(*int32)(unsafe.Add(a, uint32(q))) = I
		t = f + 4
		J = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = J&3 | s
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		u = K + 3824
		L = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = L + -1
	}
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	v = N + 3752
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
	}
	Fn2374(m, l0+(p<<17>>31-base.B2i32(p&24 != 0))<<3)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
	} else {
		y = x + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = y
		if y != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	return
}
func Fn7630(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, Q, g, R, k, S, u, v, l, w, x, T, n, U, y, V int32
	var W, X, Y, o, Z, z, A, aa, ab, ac, h, B, ad, ae, af, ag int32
	var ah, i, C, D, ai, aj, j, ak, b, p, E, al, am, F, d, q int32
	var G, H, an, I, ao, ap, c, J, aq, f, r, K, L, s, e, N int32
	var O, P int32
	_, _ = Y, ah
	t = 20490988
	Q = m.G0
	g = Q - 16
	m.G0 = g
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if R&2 == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if k == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if S == t {
		o = k
		goto e
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	v = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if v < 2 {
		goto d
	}
	l = u + 20
	w = v + -1
l:
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(x+85))))
	if T&2 == 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(x+448)))
	if n == 0 {
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if U == t {
		o = n
		goto e
	}
f:
	y = w + -1
	if y != 0 {
		l = l + 4
		w = y
		goto l
	}
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Y = Fn4102(m, X, 16924376, g)
	a = m.M
	o = W
e:
	m.G0 = g + 16
	Z = *(*int32)(unsafe.Add(a, uint32(o+12)))
	z = *(*int32)(unsafe.Add(a, uint32(Z+76)))
	if l0 == z {
		goto m
	}
	if l2 == 0 {
		goto b
	}
	A = 148
	aa = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	ab = *(*int32)(unsafe.Add(a, uint32(z+A)))
	if aa == ab {
		goto g
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if C == 1 {
		goto h
	}
	D = 1
	ai = Fn4244(m, 16931715, C, D, D)
	a = m.M
	if ai != 0 {
		goto h
	}
	return 0
g:
	ac = m.G0
	h = ac - 16
	m.G0 = h
	B = 1
	if l2 == 0 {
		i = B
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ad == 20191392 {
		goto n
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	i = 0
c:
	m.G0 = h + 16
	if i != 0 {
		goto b
	}
	return 0
m:
	if l2 == 0 {
		goto b
	}
	goto g
n:
	ae = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ae == 0 {
		i = B
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16931715
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	ah = Fn4102(m, ag, 16806929, h)
	a = m.M
	i = af
	goto c
h:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	j = *(*int32)(unsafe.Add(a, uint32(aj+12)))
	ak = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	b = Fn570(m, ak)
	a = m.M
	if b != 0 {
		goto o
	}
	P = 0
p:
	return P
o:
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = *(*int32)(unsafe.Add(a, uint32(j+76)))
	if p == E {
		F = p
		goto q
	}
	al = Fn2626(m, p, E)
	a = m.M
	if al == 0 {
		goto r
	}
	am = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = am
q:
	d = Fn4219(m, F)
	a = m.M
	if d != 0 {
		goto s
	}
	e = 0
a:
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < N {
		goto i
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	if O != 0 {
		goto i
	}
	Fn2143(m, b)
	a = m.M
i:
	P = e
	goto p
j:
	Fn4214(m, s)
	a = m.M
	e = s
	goto a
r:
	ap = *(*int32)(unsafe.Add(a, uint32(j+80)))
	c = Fn4219(m, ap)
	a = m.M
	if c != 0 {
		goto t
	}
	e = 0
	goto a
s:
	q = *(*int32)(unsafe.Add(a, uint32(b+8)))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < G {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = G + 1
u:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = q
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 0
	H = 12
	an = *(*int32)(unsafe.Add(a, uint32(b+H)))
	*(*int32)(unsafe.Add(a, uint32(d+H))) = an
	I = 20
	ao = *(*int32)(unsafe.Add(a, uint32(b+I)))
	*(*int32)(unsafe.Add(a, uint32(d+I))) = ao
	s = d
	goto j
t:
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(c+12))) = 0
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = J + 1
v:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	Fn4214(m, c)
	a = m.M
	aq = *(*int32)(unsafe.Add(a, uint32(j+76)))
	f = Fn4219(m, aq)
	a = m.M
	if f != 0 {
		goto w
	}
	r = 0
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		e = r
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		e = r
		goto a
	}
	Fn2143(m, c)
	a = m.M
	e = r
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(f+20))) = j
	*(*int64)(unsafe.Add(a, uint32(f+12))) = 0
	*(*int32)(unsafe.Add(a, uint32(f+8))) = c
	s = f
	goto j
}
func Fn7636(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn7658(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn7695(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, d, n, A, b, o, p, B, q, r, s, h, i, t, g, e int32
	var C, D, E, u, F, G, j, H, c, I, v, J, K, f, w, L int32
	var N, k, x, y, l int32
	var O int64
	z = m.G0
	d = z - 16
	m.G0 = d
	n = 20199788
	A = m.G0
	b = A - 64
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o == n {
		goto e
	}
	p = l0 + 40
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	if -1 < B {
		goto f
	}
e:
	q = *(*int32)(unsafe.Add(a, _consts[165]))
	if 1073741823 < q {
		c = n
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[165])) = q + 1
	c = n
a:
	m.G0 = b + 64
	if c == 0 {
		l = 0
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = 12
	J = *(*int32)(unsafe.Add(a, uint32(I+v)))
	O = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	K = m.G0
	f = K - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d
	w = f + v
	Fn2993(m, w)
	a = m.M
	L = Fn3064(m, w, 17000016, d)
	a = m.M
	if -1 < L {
		goto g
	}
	Fn2997(m, f+12)
	a = m.M
	k = 0
h:
	m.G0 = f + 48
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		l = k
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		l = k
		goto b
	}
	Fn2143(m, c)
	a = m.M
	l = k
b:
	m.G0 = d + 16
	return l
f:
	r = Fn7644(m, o, b+60, b+56, b+52, b+8)
	a = m.M
	if r == 0 {
		c = 0
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	h = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if s < h {
		goto i
	}
	i = h
j:
	t = *(*int32)(unsafe.Add(a, uint32(p)))
	if t < h {
		goto k
	}
	g = h
l:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if C == 0 {
		goto m
	}
	if g != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if D != 20155376 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if i != E {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		j = e
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = u + 1
	j = e
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H == 0 {
		c = j
		goto a
	}
	Fn514(m, b+8)
	a = m.M
	c = j
	goto a
i:
	i = s
	goto j
k:
	g = t
	goto l
c:
	G = Fn739(m, r+g, i-g)
	a = m.M
	j = G
	goto d
m:
	F = Fn3180(m, e, g, i)
	a = m.M
	c = F
	goto a
g:
	N = Fn3010(m, f+12)
	a = m.M
	k = N
	goto h
}
func Fn7696(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	b = 0
a:
	return b
}
func Fn7699(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Z, s, aa, t, ab, u, d, v, ac, w, x, y, ad, ae, af, ag int32
	var z, f, A, B, g, ah, h, ai, c, n, aj, ak, al, C, D, i int32
	var e, am, E, F, an, G, ao, H, I, ap, J, K, L, aq, ar, b int32
	var as, at, au, av, aw, j, ax, N, O, P, Q, ay, o, p, R, az int32
	var k, S, T, aA, U, q, l, aB, V, W, aC, X, aD, Y, aE, r int32
	_, _ = ap, aq
	if l1 == 0 {
		return 0
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = *(*int32)(unsafe.Add(a, uint32(Z+48)))
	if s != 0 {
		goto l
	}
	t = 0
m:
	if t == 0 {
		goto n
	}
	ab = m.G0
	u = ab - 16
	m.G0 = u
	d = Fn506(m, l1)
	a = m.M
	if d != 0 {
		goto o
	}
	g = -1
d:
	m.G0 = u + 16
	l = g
p:
	if l < 0 {
		goto b
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if l < aB {
		r = l
		goto g
	}
b:
	V = -1
	W = 0
	aC = *(*int32)(unsafe.Add(a, _consts[0]))
	X = *(*int32)(unsafe.Add(a, uint32(aC+88)))
	if X == W {
		Y = W
		goto q
	}
	aD = *(*int32)(unsafe.Add(a, uint32(X+4)))
	Y = aD
q:
	if Y != 0 {
		r = V
		goto g
	}
	aE = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4115(m, aE, 16874696)
	a = m.M
	r = V
g:
	return r
n:
	ah = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = *(*int32)(unsafe.Add(a, uint32(ah+16)))
	if h == 0 {
		goto b
	}
	ai = m.G0
	c = ai - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if n == 20194384 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n+84)))
	if aj&536870912 != 0 {
		goto e
	}
	ak = Fn2626(m, n, 20194384)
	a = m.M
	if ak != 0 {
		goto e
	}
	Fn4146(m, 16961811, 2624)
	a = m.M
	b = 0
a:
	m.G0 = c + 16
	if b == 0 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(b+4)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as+87))))
	if at&1 == 0 {
		goto b
	}
	if b != 0 {
		goto r
	}
	Fn4146(m, 16961948, 714)
	a = m.M
h:
	U = -1
s:
	q = U
i:
	l = q
	goto p
l:
	aa = *(*int32)(unsafe.Add(a, uint32(s+132)))
	t = base.B2i32(aa != 0)
	goto m
o:
	v = Fn1655(m, d)
	a = m.M
	if v != -1 {
		f = v
		goto j
	}
	ac = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if x == ac {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(x+4)))
	if y == 0 {
		goto f
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[3]))
	af = Fn4117(m, y, ae)
	a = m.M
	if af == ad {
		goto f
	}
	Fn4108(m, w)
	a = m.M
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if ag&3 == 2 {
		goto t
	}
	z = 2147483647
u:
	f = z
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		g = f
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		g = f
		goto d
	}
	Fn2143(m, d)
	a = m.M
	g = f
	goto d
f:
	f = -1
	goto j
t:
	z = -2147483648
	goto u
e:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if al != 20226624 {
		goto v
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if C != -1 {
		L = C
		goto k
	}
v:
	D = Fn2164(m, l1)
	a = m.M
	if D != -1 {
		L = D
		goto k
	}
	i = 0
	e = Fn4124(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(e+4)))
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	if am == E {
		goto w
	}
	Fn4104(m, e)
	a = m.M
	b = i
	goto a
k:
	aq = Fn1780(m, h, l1, L, c+12)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = ar
	goto a
w:
	F = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if F != 20194384 {
		goto x
	}
	H = 17038132
	I = E
y:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	ap = Fn4102(m, I, H, c)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < J {
		b = i
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = K
	if K != 0 {
		b = i
		goto a
	}
	Fn2143(m, e)
	a = m.M
	b = i
	goto a
x:
	an = Fn2626(m, F, 20194384)
	a = m.M
	if an != 0 {
		goto z
	}
	G = 17038173
A:
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	H = G
	I = ao
	goto y
z:
	G = 17038132
	goto A
r:
	au = *(*int32)(unsafe.Add(a, uint32(b+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+87))))
	if av&1 == 0 {
		aw = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, aw, 16952475)
		a = m.M
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(j)) {
		ax = *(*int32)(unsafe.Add(a, uint32(b+12)))
		q = ax * (1 - j&3)
		goto i
	}
	N = 3
	O = int32(uint32(j) >> (uint(N) % 32))
	P = j & N
	Q = O<<2 + b
	ay = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	o = ay
	p = Q + 4
	R = O + -1
B:
	if 3 < uint32(o) {
		goto c
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	k = az | o<<30
	S = R + -1
	if 0 < S {
		o = k
		p = p + -4
		R = S
		goto B
	}
	if k < 0 {
		goto C
	}
	q = k * (1 - P)
	goto i
c:
	aA = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, aA, 16803312)
	a = m.M
	goto h
C:
	if uint32(P) < 2 {
		goto c
	}
	T = -2147483648
	if k == T {
		U = T
		goto s
	}
	goto c
	goto c
}
func Fn7712(m *base.Module, l0 int32) {
	a := m.M
	var b, j, e, k, f, H, l, n, I, J, K, o, L, N, p, O int32
	var c, q, r, s, t, u, P, g, v, w, h, x, y, z, A, i int32
	var B, C, d, D, E, Q, F, G int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
	} else {
		k = -4
		f = l0 + k
		H = *(*int32)(unsafe.Add(a, uint32(f)))
		l = H & k
		*(*int32)(unsafe.Add(a, uint32(l))) = e
		n = e + 4
		I = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = I&3 | l
		J = 0
		*(*int32)(unsafe.Add(a, uint32(j))) = J
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		o = K + 3824
		L = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = L + -1
		N = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = N & 1
	}
	p = l0 + 32
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	if O == 0 {
	} else {
		Fn514(m, p)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if c == 0 {
	} else {
		q = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = r
			if r != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	s = l0 + 116
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 0 {
	} else {
		Fn2364(m, t)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
	}
	*(*int64)(unsafe.Add(a, uint32(l0+120))) = 0
	u = l0 + 112
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	Fn2364(m, P)
	a = m.M
	g = 0
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	v = l0 + 132
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	if w == g {
	} else {
		h = w
		for {
			x = *(*int32)(unsafe.Add(a, uint32(h+20)))
			Fn2364(m, h)
			a = m.M
			if x != 0 {
				h = x
				continue
			}
			break
			break
		}
	}
	y = l0 + 136
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	A = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = A
	if z == A {
	} else {
		i = z
		for {
			B = *(*int32)(unsafe.Add(a, uint32(i+20)))
			Fn2364(m, i)
			a = m.M
			if B != 0 {
				i = B
				continue
			}
			break
			break
		}
	}
	C = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(C)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(C))) = 0
		D = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < D {
		} else {
			E = D + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = E
			if E != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[Q].(func(*base.Module, int32))(m, l0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
	} else {
		G = F + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = G
		if G != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7718(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, c, i, j, k, l, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 0 {
		goto b
	}
	e = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, d, l2)
	a = m.M
	if e != 0 {
		b = e
		goto a
	}
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f == 0 {
		goto c
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < 1 {
		goto d
	}
	c = l0 + 24
	i = h
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if j == 0 {
		goto f
	}
	k = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, j, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
f:
	l = i + -1
	if l != 0 {
		c = c + 8
		i = l
		goto e
	}
d:
	b = 0
a:
	return b
}
func Fn7721(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, h, i, S, T, t, c, u, v, w, x, y, l, z, U, A int32
	var V, b, B, W, d, C, X, n, Y, Z, aa, o, D, E, ab, f int32
	var p, F, G, j, H, I, ac, e, J, ad, q, ae, af, ag, r, K int32
	var L, ah, g, s, N, O, k, P, Q int32
	R = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36])))
	if i == R {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[36]))) = S
	T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[37]))) = T + -1
	Fn2196(m, i)
	a = m.M
	c = i
h:
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	w = *(*int32)(unsafe.Add(a, uint32(v+3836)))
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(y))) = l
	z = c + -4
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = y | U&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = u
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = u
	A = v + 3824
	V = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = V + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	b = c
i:
	if b == 0 {
		goto a
	}
	B = 20253584
	W = m.G0
	d = W - 16
	m.G0 = d
	C = Fn3051(m, 16993694)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	if C != 0 {
		goto j
	}
	j = -1
b:
	m.G0 = d + 16
	if -1 < j {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I == 0 {
		goto d
	}
a:
	return 0
g:
	t = Fn4219(m, 20191392)
	a = m.M
	if t != 0 {
		c = t
		goto h
	}
	Fn1776(m, 20194596)
	a = m.M
	b = 0
	goto i
d:
	Fn2143(m, b)
	a = m.M
	goto a
k:
	ac = m.G0
	e = ac - 16
	m.G0 = e
	J = Fn3051(m, 16989361)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	if J != 0 {
		goto l
	}
	k = -1
c:
	m.G0 = e + 16
	if k <= -1 {
		goto m
	}
	return b
j:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3053(m, X, d+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if Y&32 != 0 {
		goto n
	}
	if n == 20194384 {
		goto o
	}
	Z = Fn2626(m, n, 20194384)
	a = m.M
	if Z == 0 {
		goto p
	}
o:
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aa, 16792923)
	a = m.M
	f = -1
e:
	p = *(*int32)(unsafe.Add(a, uint32(d)+12))
	F = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < F {
		j = f
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(p))) = G
	if G != 0 {
		j = f
		goto b
	}
	Fn2143(m, p)
	a = m.M
	j = f
	goto b
n:
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = D + 1
q:
	E = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741823 < E {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = E + 1
r:
	ab = Fn1791(m, b, o, B)
	a = m.M
	f = ab
	goto e
p:
	Fn4146(m, 16961811, 2799)
	a = m.M
	f = -1
	goto e
m:
	P = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < P {
		goto a
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	if Q != 0 {
		goto a
	}
	goto d
l:
	ad = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3053(m, ad, e+12)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if ae&32 != 0 {
		goto s
	}
	if q == 20194384 {
		goto t
	}
	af = Fn2626(m, q, 20194384)
	a = m.M
	if af == 0 {
		goto u
	}
t:
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, ag, 16792923)
	a = m.M
	g = -1
f:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	N = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < N {
		k = g
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = O
	if O != 0 {
		k = g
		goto c
	}
	Fn2143(m, s)
	a = m.M
	k = g
	goto c
s:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	K = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < K {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = K + 1
v:
	L = *(*int32)(unsafe.Add(a, _consts[166]))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[166])) = L + 1
w:
	ah = Fn1791(m, b, r, B)
	a = m.M
	g = ah
	goto f
u:
	Fn4146(m, 16961811, 2799)
	a = m.M
	g = -1
	goto f
}
func Fn7853(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	b = 0
a:
	return b
}
func Fn8011(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, e, k, l, n, o, p, d, f, g, q, r, s, b, t int32
	var u, v, w, h, i int32
	_ = p
	if l2 == 0 {
		goto d
	}
	j = m.G0
	c = j - 16
	m.G0 = c
	e = 1
	if l2 == 0 {
		d = e
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if k == 20191392 {
		goto e
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	d = 0
a:
	m.G0 = c + 16
	if d == 0 {
		return 0
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f == 1 {
		goto b
	}
	g = 1
	q = Fn4244(m, 16869260, f, g, g)
	a = m.M
	if q != 0 {
		goto b
	}
	return 0
e:
	l = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if l == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16869260
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	p = Fn4102(m, o, 16806929, c)
	a = m.M
	d = n
	goto a
b:
	r = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn2166(m, r, s)
	a = m.M
	if b == 0 {
		return 0
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	w = Fn859(m, v, b, t, u)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	return w
}
func Fn8043(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, u, d, W, i, v, X, Y, Z, aa, ab, ac, w, j, p, b int32
	var x, y, z, q, A, r, B, C, ad, D, E, F, G, s, c, H int32
	var e, k, ae, t, af, ag, I, h, l, ah, J, K, L, N, O, f int32
	var P, Q, ai, R, S, T, aj, U, ak, n, g, o int32
	V = m.G0
	u = 16
	d = V - u
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	W = m.G0
	i = W - u
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = d
	v = 4
	X = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&v != 0 {
		goto f
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, aa, 16925506)
	a = m.M
	w = Z
g:
	m.G0 = i + 16
	if w != 0 {
		goto h
	}
	o = 0
c:
	m.G0 = d + 16
	return o
h:
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	p = 0
	b = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if b < b {
		q = b
		goto d
	}
	if b <= -1 {
		goto i
	}
	q = b
d:
	A = q - p
	if 1 <= A {
		goto j
	}
	s = -1
k:
	c = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if -1 < s {
		goto l
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < H {
		o = c
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = H + 1
	o = c
	goto c
f:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ac = Fn4229(m, l1, l1+16, ab, 16972231, i+12, 0)
	a = m.M
	w = ac
	goto g
i:
	x = b + b
	y = 0
	if y < x {
		goto m
	}
	z = y
n:
	q = z
	goto d
m:
	z = x
	goto n
j:
	r = *(*int32)(unsafe.Add(a, uint32(j+16)))
	B = int32(uint32(r)>>2) & 7
	if r&32 == 0 {
		goto o
	}
	if r&64 != 0 {
		goto p
	}
	C = 28
q:
	D = j + C
r:
	E = -1
	F = Fn3111(m, D+B*p, B, A, 47, -1)
	a = m.M
	if F == E {
		goto s
	}
	G = F + p
t:
	s = G
	goto k
o:
	ad = *(*int32)(unsafe.Add(a, uint32(j+28)))
	D = ad
	goto r
p:
	C = 20
	goto q
s:
	G = E
	goto t
l:
	e = s + 1
	k = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if e != 0 {
		goto e
	}
	if b < k {
		goto e
	}
	ae = Fn3181(m, c)
	a = m.M
	g = ae
a:
	o = g
	goto c
e:
	if e < 0 {
		goto u
	}
	if b < k {
		goto v
	}
	t = k
w:
	if -1 < t {
		goto x
	}
u:
	af = 0
	ag = *(*int32)(unsafe.Add(a, _consts[34]))
	Fn4115(m, ag, 16930626)
	a = m.M
	g = af
	goto a
x:
	I = 20276568
	if b < e {
		n = I
		goto b
	}
	if k <= e {
		n = I
		goto b
	}
	h = t - e
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if l&64 == 0 {
		goto y
	}
	if l&32 == 0 {
		goto z
	}
	J = c + 20
A:
	K = J + e
	if h != 1 {
		goto B
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(K))))
	N = L & 255
	if L < 0 {
		goto C
	}
	O = N*24 + 20303428
D:
	g = O
	goto a
v:
	t = b
	goto w
b:
	g = n
	goto a
y:
	S = c + 28
	T = int32(uint32(l)>>2) & 7
	if l&32 != 0 {
		U = S
		goto E
	}
	aj = *(*int32)(unsafe.Add(a, uint32(S)))
	U = aj
E:
	ak = Fn3055(m, T, U+T*e, h)
	a = m.M
	n = ak
	goto b
z:
	ah = *(*int32)(unsafe.Add(a, uint32(c+28)))
	J = ah
	goto A
B:
	f = Fn3041(m, h, 127)
	a = m.M
	if f != 0 {
		goto F
	}
	g = 0
	goto a
C:
	O = N<<5 + 20302404
	goto D
F:
	P = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if P&32 == 0 {
		goto G
	}
	if P&64 != 0 {
		goto H
	}
	Q = 28
I:
	R = f + Q
J:
	if h == 0 {
		n = f
		goto b
	}
	base.MemoryCopy(m, R, K, h)
	g = f
	goto a
G:
	ai = *(*int32)(unsafe.Add(a, uint32(f+28)))
	R = ai
	goto J
H:
	Q = 20
	goto I
}
func Fn8149(m *base.Module) int32 {
	a := m.M
	var e, c, g, f, b, h, d int32
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	c = Fn12722(m, e)
	a = m.M
	if c == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if g&3 == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), e)
a:
	if c == 0 {
		goto d
	}
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(int32(4)))
	b = Fn12722(m, f)
	a = m.M
	if b == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if h&3 == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), f)
b:
	if b == 0 {
		goto c
	}
	d = Fn12722(m, 16)
	a = m.M
	if d == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(b))) = -4942790177982912921
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 6620516960021240235
	*(*int64)(unsafe.Add(a, uint32(b+16))) = -7276294671082564993
	*(*int64)(unsafe.Add(a, uint32(b+8))) = -6534734903820487822
	return d
d:
	return 0
c:
	Fn12725(m, c)
	a = m.M
	goto d
e:
	Fn12725(m, b)
	a = m.M
	goto c
	goto c
}
func Fn8156(m *base.Module) int32 {
	a := m.M
	var e, c, g, f, b, h, d int32
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	c = Fn12722(m, e)
	a = m.M
	if c == 0 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if g&3 == 0 {
		goto a
	}
	if e == 0 {
		goto a
	}
	base.MemoryFill(m, c, int32(0), e)
a:
	if c == 0 {
		goto d
	}
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(int32(4)))
	b = Fn12722(m, f)
	a = m.M
	if b == 0 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if h&3 == 0 {
		goto b
	}
	if f == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), f)
b:
	if b == 0 {
		goto c
	}
	d = Fn12722(m, 16)
	a = m.M
	if d == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	*(*int64)(unsafe.Add(a, uint32(b))) = 3926247204440088280
	*(*int64)(unsafe.Add(a, uint32(b+24))) = -4685344894838272089
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 7518782744944446257
	*(*int64)(unsafe.Add(a, uint32(b+8))) = -644479594506691305
	return d
d:
	return 0
c:
	Fn12725(m, c)
	a = m.M
	goto d
e:
	Fn12725(m, b)
	a = m.M
	goto c
	goto c
}
func Fn8204(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, c, e, i, d, p, f, q, r, s, g, j, h, k int32
	var t, u, l int32
	var v, w, x, y, z, A, B, C int64
	n = m.G0
	b = n - 64
	m.G0 = b
	v = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = v
	w = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(l2+16)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = x
	y = *(*int64)(unsafe.Add(a, uint32(l2+24)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = y
	z = *(*int64)(unsafe.Add(a, uint32(l2+32)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(l2+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = A
	B = *(*int64)(unsafe.Add(a, uint32(l2+48)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = B
	C = *(*int64)(unsafe.Add(a, uint32(l2+56)))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = C
	if l0 == 0 {
		goto b
	}
	base.MemoryCopy(m, l1, b, l0)
b:
	o = m.G0
	c = o - 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	e = base.I32_wrap_i64(int64(64))
	if e == 0 {
		goto a
	}
	i = e & 3
	if uint32(e) < 4 {
		j = 0
		goto c
	}
	d = 0
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(p+d))) = uint8(f)
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+d+1))) = uint8(f)
	r = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(r+d+2))) = uint8(f)
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(s+d+3))) = uint8(f)
	g = d + 4
	if e&-4 != g {
		d = g
		goto d
	}
	if i == 0 {
		goto a
	}
	j = g
c:
	h = j
	k = i
e:
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(t+h))) = uint8(u)
	l = k + -1
	if l != 0 {
		h = h + 1
		k = l
		goto e
	}
a:
	m.G0 = b + 64
	return
}
func Fn8301(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, d, e, c, f, g, j, k, h, i int32
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = l1 + l2
	b = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if b == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+28))) = l1
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = l1
		i = l1
	} else {
		d = l0 + 28
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if e != 0 {
			c = e - b
		} else {
			c = 0
		}
		f = c + l3
		if f == 0 {
		} else {
			base.MemoryCopy(m, l1, b-l3, f)
		}
		g = l0 + 8
		j = *(*int32)(unsafe.Add(a, uint32(g)))
		k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		m.T0[k].(func(*base.Module, int32))(m, j)
		a = m.M
		h = l1 + l3
		*(*int32)(unsafe.Add(a, uint32(d))) = h + c
		*(*int32)(unsafe.Add(a, uint32(g))) = l1
		i = h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = i
	return
}
func Fn8365(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	switch l1 + -11 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	case 3, 4:
		b = 0
		goto b
	case 5:
		goto e
	case 18:
		goto f
	}
	if l1 != 28 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f != 0 {
		goto a
	}
	return 59
b:
	return b
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	return 2
e:
	c = *(*int32)(unsafe.Add(a, uint32(l4+64)))
	d = *(*int32)(unsafe.Add(a, uint32(l4+24)))
	e = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+c<<1, l3, 19570044)
	a = m.M
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4478
	return 3
d:
	return 56
c:
	return 55
}
func Fn8370(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, b int32
	c = 0
	switch l1 + 4 {
	case 0:
		goto c
	default:
	case 19:
		b = c
		goto a
	case 30:
		goto b
	case 37:
		goto d
	case 38:
		goto e
	}
	f = Fn8372(m, l0, l1, l2, l3, l4)
	a = m.M
	return f
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
	goto a
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == 0 {
		b = c
		goto a
	}
	goto b
e:
	d = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + -1
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4483
	return 0
}
func Fn8386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, g, h, i, j, k, b, c, f int32
	switch l1 + -15 {
	case 0:
		f = 17
		goto c
	default:
	case 3:
		goto d
	}
	if l1 != 28 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k != 0 {
		goto a
	}
	return 59
c:
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	f = c
	goto c
a:
	b = 4479
	c = -1
	goto b
d:
	d = 17
	e = l4 + 24
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19570052)
	a = m.M
	if h != 0 {
		b = 4505
		c = d
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19570059)
	a = m.M
	if j == 0 {
		goto a
	}
	b = 4506
	c = d
	goto b
}
func Fn8394(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, e, g, h, i, j, k, c, d, f int32
	switch l1 + -15 {
	case 0:
		f = 0
		goto c
	default:
	case 3:
		goto d
	}
	if l1 != 28 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k != 0 {
		goto a
	}
	return 59
c:
	return f
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	f = d
	goto c
a:
	c = 4479
	d = -1
	goto b
d:
	b = 0
	e = l4 + 24
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19570098)
	a = m.M
	if h != b {
		c = 4511
		d = b
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19570106)
	a = m.M
	if j == 0 {
		goto a
	}
	c = 4512
	d = b
	goto b
}
func Fn8409(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, b int32
	switch l1 + -15 {
	case 0:
		b = 39
		goto a
	default:
	case 6:
		goto b
	case 9:
		goto c
	case 21:
		goto d
	}
	if l1 != 28 {
		goto e
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == 0 {
		b = 59
		goto a
	}
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
a:
	return b
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4524
	return 39
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 46
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 45
}
func Fn8503(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, c, h, d, e, i, f int32
	*(*int32)(unsafe.Add(a, uint32(l2))) = 11
	if l1-l0 != 6 {
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+1))))
	if g != 0 {
		goto a
	}
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if b != 120 {
		goto b
	}
	c = 0
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+3))))
	if h != 0 {
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0+2))))
	if d == 109 {
		e = c
		goto d
	}
	if d != 77 {
		goto a
	}
	e = 1
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+5))))
	if i != 0 {
		goto a
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	if f == 108 {
		goto e
	}
	if f == 76 {
		return 0
	}
a:
	return 1
b:
	if b != 88 {
		goto a
	}
	c = 1
	goto c
e:
	if e != 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 12
	goto a
}
func Fn8529(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, j, f, k, l, n, t, o, g, d, b, h, p, q, r, i int32
	var s, u, e int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = (l2 - c) & -2
	f = c + j
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	if j <= l4-k {
		g = f
		d = 0
		goto b
	}
	l = f + -2
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	t = base.B2i32(n&252 == 216)
	if n&252 == 216 {
		goto c
	}
	o = f
d:
	g = o
	d = t
b:
	if uint32(g) <= uint32(c) {
		e = d
		goto a
	}
	b = k
	h = c
e:
	if uint32(l4) <= uint32(b) {
		goto f
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	q = 2
	r = b + q
	*(*int32)(unsafe.Add(a, uint32(l3))) = r
	i = h + q
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	s = 8
	u = p<<(uint(s)%32) | int32(uint32(p)>>(uint(s)%32))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(u)
	if uint32(i) < uint32(g) {
		b = r
		h = i
		goto e
	}
	e = d
a:
	return e
c:
	o = l
	goto d
f:
	if b != l4 {
		e = d
		goto a
	}
	e = 2
	goto a
}
func Fn8590(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D int64
	_ = A
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540332
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540328, b+16, 19578124)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8618(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, v, w, x, y, b, d, i, z, j, k, l, n, o, p, A int32
	var e, f, q, r, s, B, C, g, t, D, u, E, F, G, h int32
	_, _ = z, E
	c = *(*int32)(unsafe.Add(a, _consts[167]))
	if c <= -1 {
		goto c
	}
	v = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = c + 1
	w = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if w == v {
		goto d
	}
	x = 0
	y = m.G0
	b = y - 16
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto e
	}
	i = d
f:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(i)
	if d != 1 {
		goto a
	}
	z = 0
	j = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(j)
	if j == k {
		goto g
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[170]))
	if n == l {
		goto h
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[171]))
	A = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = o
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(o)
	e = l
i:
	f = *(*int32)(unsafe.Add(a, uint32(p+e)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
b:
	s = e + 4
	if n<<2 != s {
		e = s
		goto i
	}
	if A == 0 {
		goto a
	}
	Fn12724(m, p)
	a = m.M
a:
	m.G0 = b + 16
d:
	C = *(*int32)(unsafe.Add(a, _consts[173]))
	if C != 2 {
		goto j
	}
	g = *(*int32)(unsafe.Add(a, _consts[174]))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741824 <= t {
		u = g
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t + 1
	D = *(*int32)(unsafe.Add(a, _consts[174]))
	u = D
k:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = F + -1
	return u
j:
	Fn8668(m, 19632748, 43, 19596092)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	G = m.G0
	h = G - 16
	m.G0 = h
	if c != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, h+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	i = x
	goto f
h:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(B)
	goto a
g:
	Fn10196(m, b+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8627(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, d, g, t, e, h, i, j, u, k, l, F, c, n, v, b int32
	var w, x, G, o, y, H, z, A, I, J, K, f, p, B, q, r int32
	var s, L, C, N, O int32
	var D int64
	E = m.G0
	d = E - 16
	m.G0 = d
	g = l2 + l1
	if uint32(l2) <= uint32(g) {
		goto e
	}
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = 4
	e = d + t
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 == 1 {
		goto f
	}
	j = t
g:
	u = h << 1
	if uint32(g) < uint32(u) {
		goto h
	}
	k = g
i:
	if uint32(k) < uint32(j) {
		goto j
	}
	l = k
k:
	F = m.G0
	c = F - 16
	m.G0 = c
	n = 1
	v = 4
	D = base.I64_extend_i32_u(l4) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(D)>>32)) == 0 {
		goto l
	}
	q = 0
	r = n
	s = v
c:
	*(*int32)(unsafe.Add(a, uint32(e+s))) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	m.G0 = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L != 1 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == 0 {
		goto n
	}
	Fn8566(m, C, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 8
	goto g
h:
	k = u
	goto i
j:
	l = j
	goto k
l:
	b = base.I32_wrap_i64(D)
	if !(uint32(b) <= uint32(-2147483648-l3)) {
		q = 0
		r = n
		s = v
		goto c
	}
	if h == 0 {
		goto o
	}
	if uint32(l3) <= uint32(b) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = 4
	if uint32(w) < uint32(l3) {
		goto q
	}
	x = w
r:
	G = Fn12729(m, c+12, x, b)
	a = m.M
	if G != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	y = l4 * h
	if y == 0 {
		goto s
	}
	base.MemoryCopy(m, o, i, y)
s:
	Fn12724(m, i)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	B = 0
t:
	q = b
	r = B
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	B = n
	goto t
b:
	if f != 0 {
		p = f
		goto d
	}
	goto a
o:
	if b != 0 {
		goto u
	}
	p = l3
	goto d
p:
	H = Fn12727(m, i, b)
	a = m.M
	f = H
	goto b
q:
	x = l3
	goto r
u:
	if uint32(l3) <= uint32(b) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	z = 4
	if uint32(z) < uint32(l3) {
		goto w
	}
	A = z
x:
	I = Fn12729(m, c+8, A, b)
	a = m.M
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = J
	goto b
v:
	K = Fn12721(m, b)
	a = m.M
	f = K
	goto b
w:
	A = l3
	goto x
m:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	m.G0 = d + 16
	return
n:
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8643(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, b, d, e, f int32
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
	}
	b = Fn12722(m, 8)
	a = m.M
	if b == 0 {
		Fn11116(m, 8, 4)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(b))) = l1
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19767084
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d)
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(l1))) = f
			if f != 0 {
			} else {
				Fn2143(m, l1)
				a = m.M
			}
		}
		return
	}
}
func Fn8644(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, c, j, d, y, z, A, B, C, D, e, f, k, E, l int32
	var n, o, p, q, r, F, g, h, s, t, u, G, v, i, H, b int32
	var I, J, K, L, N, O int32
	var P, Q, R int64
	_ = E
	w = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = w
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return l0 + 4
e:
	v = 8
	i = c + v
	H = m.G0
	b = H - 48
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	Q = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + v
	Fn8591(m, l0, b+32, 19578244)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4272(m, L)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = K
	O = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if O == N {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 48
	goto a
g:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = j
	B = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if B == A {
		goto a
	}
	C = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if f == 1 {
		goto h
	}
	k = f
i:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(k)
	if f != 1 {
		goto b
	}
	E = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(l)
	if l == n {
		goto j
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[170]))
	if p == o {
		goto k
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[171]))
	F = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = q
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(q)
	g = o
l:
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	u = g + 4
	if p<<2 != u {
		g = u
		goto l
	}
	if F == 0 {
		goto b
	}
	Fn12724(m, r)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	k = C
	goto i
k:
	G = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(G)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8647(m *base.Module, l0 int32) {
	a := m.M
	var G, j, v, w, x, k, y, e, H, l, I, b, J, f, K, z int32
	var n, g, h, o, A, B, C, D, p, E, q, F, r, s, t, c int32
	var d, u, L, i, N int32
	_ = J
	G = m.G0
	j = G - 16
	m.G0 = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(v) < 9 {
		x = v
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w < 0 {
		goto f
	}
	x = w
e:
	k = 8
	y = j + k
	e = int32(1) << (uint(32-base.I32_clz(x)) % 32)
	H = m.G0
	l = H - 16
	m.G0 = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	J = base.B2i32(uint32(k) < uint32(b))
	if uint32(k) < uint32(b) {
		goto g
	}
	f = b
h:
	if uint32(e) < uint32(f) {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = l0 + 4
	if uint32(k) < uint32(b) {
		goto j
	}
	n = z
k:
	if uint32(k) < uint32(b) {
		goto l
	}
	g = 8
m:
	if uint32(e) < 9 {
		goto n
	}
	if b == e {
		r = -1
		goto b
	}
	h = e << 2
	o = 0
	if uint32(e) <= 1073741823 {
		goto o
	}
	c = o
	d = h
a:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	m.G0 = l + 16
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u == -1 {
		goto p
	}
	if u != 0 {
		goto q
	}
	Fn8589(m, 19760164, 35, 19760184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn11116(m, N, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = m.G0
	i = L - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19760164
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8589(m, 16780778, i+8, 19761048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c = -1
	d = t
	goto a
i:
	Fn8668(m, 19761064, 32, 19761096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = I
	goto h
j:
	n = K
	goto k
l:
	g = b
	goto m
b:
	c = r
	d = g
	goto a
r:
	Fn12724(m, n)
	a = m.M
	r = A
	goto b
o:
	if uint32(h) <= 2147483644 {
		goto s
	}
	c = o
	d = h
	goto a
n:
	A = -1
	if uint32(b) < 9 {
		r = A
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = f << 2
	if C == B {
		goto t
	}
	base.MemoryCopy(m, z, n, C)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f
	D = g << 2
	if 1073741823 < uint32(b) {
		goto u
	}
	if uint32(D) < 2147483645 {
		goto r
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	Fn8595(m, 20106412, 43, l+8, 19576808, 19760148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if uint32(b) < 9 {
		goto v
	}
	p = g << 2
	if 1073741823 < uint32(b) {
		c = o
		d = p
		goto a
	}
	if 2147483645 <= uint32(p) {
		c = o
		d = p
		goto a
	}
	E = Fn12727(m, n, h)
	a = m.M
	if E == 0 {
		goto d
	}
	s = E
	t = p
	goto c
w:
	F = f << 2
	if F == 0 {
		s = q
		t = g
		goto c
	}
	base.MemoryCopy(m, q, n, F)
	s = q
	t = g
	goto c
d:
	c = 4
	d = h
	goto a
v:
	q = Fn12721(m, h)
	a = m.M
	if q != 0 {
		goto w
	}
	goto d
p:
	m.G0 = j + 16
	return
}
func Fn8649(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, s, c, b, t, d, k, u, e, v, w, x, f, l, h, n int32
	var o, i, p, y, g, q, r int32
	var z, A, B, C, D, E, F, G int64
	j = 0
	s = m.G0
	c = s - 48
	m.G0 = c
	b = c + 8
	t = m.G0
	d = t - 64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
	k = Fn1798(m, l2, l3, d+12)
	a = m.M
	if k < j {
		goto c
	}
	if k == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = u
	i = 0
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	m.G0 = d + 64
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != 1 {
		goto e
	}
	D = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 48
	return
f:
	p = 4
	Fn8566(m, p, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8565(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l + 1
h:
	h = Fn12721(m, 4)
	a = m.M
	if h == 0 {
		goto f
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19599188
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	o = 1
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(h))) = l3
	i = o
	goto b
c:
	e = Fn4124(m)
	a = m.M
	if e == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)+4))
	w = *(*int32)(unsafe.Add(a, _consts[175]))
	if w == 2 {
		goto j
	}
	Fn8559(m, d+63)
	a = m.M
j:
	x = *(*int32)(unsafe.Add(a, _consts[176]))
	if v == x {
		goto g
	}
	Fn8560(m, d+24, e)
	a = m.M
k:
	f = d + 24
	z = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = C
	i = 1
	goto b
i:
	Fn8561(m, d+24)
	a = m.M
	goto k
e:
	g = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8653(m, l0, l1, g)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto a
	}
	Fn2143(m, g)
	a = m.M
	goto a
}
func Fn8663(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, i, t, b, j, k, l, e, u, v, f, w, n, x, c, o int32
	var p, q, g, y, z, A, h, r, s, B int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(d) < 9 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i != d {
		f = i
		goto a
	}
	t = m.G0
	b = t - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(j) < 9 {
		l = j
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if k < 0 {
		goto d
	}
	l = k
c:
	Fn8667(m, b+8, l0, int32(1)<<(uint(32-base.I32_clz(l))%32))
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e == -1 {
		goto e
	}
	if e != 0 {
		goto f
	}
	Fn8668(m, 19760164, 17, 19760184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	n = l0 + 4
	if d == 8 {
		goto g
	}
	h = l0 + 36
	r = d
	s = n
h:
	*(*int32)(unsafe.Add(a, uint32(s+r<<2))) = l1
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	return
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(w+f<<2))) = l1
	return
i:
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = v
	goto a
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8566(m, e, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8563(m, 19760164, 17, 19761048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = b + 16
	goto i
g:
	x = m.G0
	c = x - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(o) < 9 {
		q = o
		goto j
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if p < 0 {
		goto k
	}
	q = p
j:
	Fn8667(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(q))%32))
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if g == -1 {
		goto l
	}
	if g != 0 {
		goto m
	}
	Fn8668(m, 19760164, 17, 19760184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h = n
	r = z
	s = A
	goto h
m:
	y = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8566(m, g, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8563(m, 19760164, 17, 19761048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = c + 16
	goto n
}
func Fn8696(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D int64
	_ = A
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540392
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540528, b+16, 19578304)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8699(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, c, d, e, h, i, f int32
	if l1 != 0 {
		goto c
	}
	f = 0
b:
	return f
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741824 <= g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
d:
	c = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d + 1
	if d == 1073741823 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	if d != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	e = base.B2i32(c == b)
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		f = e
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		f = e
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return e
}
func Fn8702(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, b, d, k, e, l, f, g, h int32
	i = m.G0
	c = i - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	k = Fn8686(m, l0, l1, c+12)
	a = m.M
	e = k & 255
	if e != 39 {
		f = e
	} else {
		l = Fn8687(m, l0, l1)
		a = m.M
		f = l & 255
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < g {
	} else {
		h = g + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = h
		if h != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	m.G0 = c + 16
	return f
}
func Fn8735(m *base.Module, l0 int32) {
	a := m.M
	var i, j, d, b, c, e, f, g, h int32
	var k int64
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = m.T0[j].(func(*base.Module, int32) int32)(m, i)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	if c == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return
}
func Fn8867(m *base.Module, l0 int32) {
	a := m.M
	var h, b, i, j, d, e, c, k, l, f, g int32
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch h {
	case 0:
		goto a
	case 1:
		goto b
	default:
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = 0
	j = *(*int32)(unsafe.Add(a, _consts[167]))
	if i < j {
		goto c
	}
	Fn8596(m, b)
	a = m.M
	return
a:
	return
b:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	if k < l {
		goto d
	}
	Fn8596(m, c)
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
	Fn2143(m, b)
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
	Fn2143(m, c)
	a = m.M
	return
}
func Fn8997(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var n, b, o, c, p, g, q, e, k, h, f, i, l, j, r, s int32
	var d int32
	n = m.G0
	b = n - 16
	m.G0 = b
	if l4 == 20199788 {
		goto d
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+216)))
	if o&255 != 0 {
		goto e
	}
	c = l1 + 144
	p = *(*int32)(unsafe.Add(a, uint32(l1)+212))
	if p != 0 {
		goto f
	}
	g = 0
g:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if q == 0 {
		goto h
	}
	if g != 0 {
		goto i
	}
	h = 0
a:
	if l3 != 0 {
		goto j
	}
	i = 1
b:
	l = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 1073741824 <= l {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = l + 1
k:
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if j != r {
		goto l
	}
	Fn8919(m, c)
	a = m.M
l:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = j + 1
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = s + j*36
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l4
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l3
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
c:
	m.G0 = b + 16
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(b))) = 19600080
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8586(m, l0, 16780778, b+8)
	a = m.M
	goto c
f:
	g = l1 + 212
	goto g
m:
	Fn8629(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741824 <= k {
		h = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = k + 1
	h = e
	goto a
j:
	f = Fn12721(m, l3)
	a = m.M
	if f == 0 {
		goto m
	}
	if l3 == 0 {
		i = f
		goto b
	}
	base.MemoryCopy(m, f, l2, l3)
	i = f
	goto b
}
func Fn9130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, b, c, f, g, h, i, d, j int32
	e = m.G0
	b = e - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4665))<<32 | base.I64_extend_i32_u(b+4)
	Fn8586(m, l0, 16780778, b+8)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	switch f {
	case 0:
		g = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if g == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(c)+4))
			Fn12725(m, h)
			a = m.M
		}
	case 1:
		i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
		if i != 3 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(c)+8))
			j = *(*int32)(unsafe.Add(a, uint32(d)+12))
			m.T0[j].(func(*base.Module, int32))(m, d)
			a = m.M
		}
	default:
	}
	Fn12725(m, c)
	a = m.M
	m.G0 = b + 16
	return
}
func Fn9134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, c, g, h, i, n, d, e, j, o, f, k, p int32
	l = m.G0
	b = l - 16
	m.G0 = b
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(c) < 10 {
		d = 3
		e = c
		goto a
	}
	g = 1
	h = 100
	i = base.I32_div_u_s(c, h)
	n = int32(*(*uint16)(unsafe.Add(a, uint32((c-i*h)&255<<(uint(g)%32))+uint32(_consts[177]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+14)) = uint16(n)
	d = g
	e = i
a:
	if c == 0 {
		goto b
	}
	if e == 0 {
		f = d
		goto c
	}
b:
	j = d + -1
	o = int32(*(*uint8)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[178]))))
	*(*uint8)(unsafe.Add(a, uint32(b+13+j))) = uint8(o)
	f = j
c:
	k = 1
	p = Fn9158(m, l1, k, k, 0, b+13+f, f^3)
	a = m.M
	m.G0 = b + 16
	return p
}
func Fn9148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, g, h, b, i, j, k, l, c int32
	switch l1 + -2 {
	case 0:
		goto a
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	default:
		c = 0
	}
e:
	return c
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = base.B2i32(l == 1701603686)
	goto e
b:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	b = l0 + 2
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if (h^29559|(i^115))&65535 != 0 {
		goto g
	}
	return 1
a:
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	return base.B2i32(g == 29559)
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+4))))
	return base.B2i32(e^1886680168|(f^115) == 0)
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d != 1886680168 {
		goto f
	}
	return 1
g:
	j = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	return base.B2i32((j^29798|(k^112))&65535 == 0)
}
func Fn9363(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D int64
	_ = A
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20505692
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20505688, b+16, 19578324)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9384(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D int64
	_ = A
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20505820
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20505816, b+16, 19578264)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9385(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D int64
	_ = A
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20505676
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20505672, b+16, 19578284)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9414(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D int64
	_ = A
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540636
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540632, b+16, 19578224)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9425(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, e, j, f, g, k, d, c, l, n, o, h, p, q, r int32
	var s int32
	var t, u, v, w int64
	i = m.G0
	b = i - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	f = Fn2151(m, j)
	a = m.M
	if f != 0 {
		goto a
	}
	g = b + 48
	k = m.G0
	d = k - 16
	m.G0 = d
	c = Fn4124(m)
	a = m.M
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, _consts[175]))
	if n == 2 {
		goto c
	}
	Fn8559(m, d+15)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, _consts[176]))
	if l == o {
		goto d
	}
	Fn8560(m, g, c)
	a = m.M
e:
	m.G0 = d + 16
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	h = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = Fn8794(m, p, b, q, r)
	a = m.M
	m.G0 = b + 80
	return s
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	h = 0
	goto f
d:
	Fn8565(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8561(m, g)
	a = m.M
	goto e
}
func Fn9519(m *base.Module, l0 int32) {
	a := m.M
	var h, c, e, f, g, d, i, b, j int32
	h = m.G0
	c = h - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if uint32(e) < 2 {
		g = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f < 0 {
		goto b
	}
	g = f
a:
	Fn9518(m, c+8, l0, int32(1)<<(uint(32-base.I32_clz(g))%32))
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == -1 {
		goto c
	}
	if d != 0 {
		goto d
	}
	Fn8589(m, 19760164, 35, 19760184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn11116(m, j, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(b))) = 19760164
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8589(m, 16780778, b+8, 19761048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 16
	return
}
func Fn9547(m *base.Module, l0 int32) {
	a := m.M
	var G, j, v, w, x, y, e, H, k, l, I, b, J, f, K, z int32
	var n, g, h, o, A, B, C, D, p, E, q, F, r, s, t, c int32
	var d, u, L, i, N int32
	_ = J
	G = m.G0
	j = G - 16
	m.G0 = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	if uint32(v) < 17 {
		x = v
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w < 0 {
		goto f
	}
	x = w
e:
	y = j + 8
	e = int32(1) << (uint(32-base.I32_clz(x)) % 32)
	H = m.G0
	k = 16
	l = H - k
	m.G0 = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	J = base.B2i32(uint32(k) < uint32(b))
	if uint32(k) < uint32(b) {
		goto g
	}
	f = b
h:
	if uint32(e) < uint32(f) {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = l0 + 4
	if uint32(k) < uint32(b) {
		goto j
	}
	n = z
k:
	if uint32(k) < uint32(b) {
		goto l
	}
	g = 16
m:
	if uint32(e) < 17 {
		goto n
	}
	if b == e {
		r = -1
		goto b
	}
	h = e << 3
	o = 0
	if uint32(e) <= 536870911 {
		goto o
	}
	c = o
	d = h
a:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	m.G0 = l + 16
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u == -1 {
		goto p
	}
	if u != 0 {
		goto q
	}
	Fn8589(m, 19760164, 35, 19760184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn11116(m, N, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = m.G0
	i = L - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19760164
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8589(m, 16780778, i+8, 19761048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c = -1
	d = t
	goto a
i:
	Fn8668(m, 19761064, 32, 19761096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = I
	goto h
j:
	n = K
	goto k
l:
	g = b
	goto m
b:
	c = r
	d = g
	goto a
r:
	Fn12724(m, n)
	a = m.M
	r = A
	goto b
o:
	if uint32(h) <= 2147483644 {
		goto s
	}
	c = o
	d = h
	goto a
n:
	A = -1
	if uint32(b) < 17 {
		r = A
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = f << 3
	if C == B {
		goto t
	}
	base.MemoryCopy(m, z, n, C)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+132)) = f
	D = g << 3
	if 536870911 < uint32(b) {
		goto u
	}
	if uint32(D) < 2147483645 {
		goto r
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	Fn8595(m, 20106412, 43, l+8, 19576808, 19760148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if uint32(b) < 17 {
		goto v
	}
	p = g << 3
	if 536870911 < uint32(b) {
		c = o
		d = p
		goto a
	}
	if 2147483645 <= uint32(p) {
		c = o
		d = p
		goto a
	}
	E = Fn12727(m, n, h)
	a = m.M
	if E == 0 {
		goto d
	}
	s = E
	t = p
	goto c
w:
	F = f << 3
	if F == 0 {
		s = q
		t = g
		goto c
	}
	base.MemoryCopy(m, q, n, F)
	s = q
	t = g
	goto c
d:
	c = 4
	d = h
	goto a
v:
	q = Fn12721(m, h)
	a = m.M
	if q != 0 {
		goto w
	}
	goto d
p:
	m.G0 = j + 16
	return
}
func Fn9638(m *base.Module, l0 int32) {
	a := m.M
	var f, h, i, j, c, k, A, e, l, B, C, n, D, E, o, F int32
	var G, H, p, q, d, r, I, b, s, g, t, u, v, J, K, L int32
	var w, x, y, N, O, z int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if f < 0 {
		goto d
	}
	h = 3
e:
	switch h {
	case 0, 1, 2, 4:
		goto b
	case 3:
		goto f
	case 5:
		goto g
	case 6:
		goto h
	default:
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	if j != 1 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k == 0 {
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = A
	l = k
j:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if B < 1 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(e+4)))
	Fn12724(m, C)
	a = m.M
k:
	Fn11348(m, e+16)
	a = m.M
	n = l + -1
	if n != 0 {
		e = e + 32
		l = n
		goto j
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if D == 0 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn12724(m, E)
	a = m.M
l:
	if c == -1 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = o + -1
	if o != 1 {
		goto b
	}
	Fn12724(m, c)
	a = m.M
b:
	return
h:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + -1
	if q != 1 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if r == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	b = I + 4
	s = r
n:
	g = *(*int32)(unsafe.Add(a, uint32(b+-4)))
	if g < 0 {
		goto o
	}
	t = 3
p:
	switch t {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	if v != 1 {
		goto a
	}
	Fn9639(m, b)
	a = m.M
a:
	y = s + -1
	if y != 0 {
		b = b + 16
		s = y
		goto n
	}
m:
	N = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if N == 0 {
		goto t
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn12724(m, O)
	a = m.M
t:
	if d == -1 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z + -1
	if z != 1 {
		goto c
	}
	Fn12724(m, d)
	a = m.M
c:
	return
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if G < 1 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12725(m, H)
	a = m.M
	return
f:
	if f == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn12725(m, F)
	a = m.M
	return
d:
	h = f ^ -2147483648
	goto e
s:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
	if x != 1 {
		goto a
	}
	Fn9640(m, b)
	a = m.M
	goto a
r:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if K < 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn12724(m, L)
	a = m.M
	goto a
q:
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	Fn12724(m, J)
	a = m.M
	goto a
o:
	t = g ^ -2147483648
	goto p
}
func Fn9673(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var y, z, b, A, f, l, n, B, c, g, o, p, C, q, r, h int32
	var i, D, E, F, G, H, j, I, J, K, e, L, N, s, k, O int32
	var d, t, P, u, Q, v, w, x, R, S, T, U, V int32
	Fn9077(m, l0, l1, l2, l3)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y != -1 {
		goto a
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if z == 1 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(A-f) {
		j = f
		goto b
	}
	l = 2
	n = 1
	B = m.G0
	c = B - 16
	m.G0 = c
	g = l + f
	if uint32(l) <= uint32(g) {
		goto e
	}
	o = 0
	Fn8629(m, o, o)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8589(m, 19780656, 81, 19581836)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 2
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = 8250
	*(*uint16)(unsafe.Add(a, uint32(I+j))) = uint16(J)
	K = m.G0
	e = K - 16
	m.G0 = e
	L = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if L != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = -1
	N = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	s = *(*int32)(unsafe.Add(a, uint32(N)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l4)))
	O = *(*int32)(unsafe.Add(a, uint32(k)))
	d = *(*int32)(unsafe.Add(a, uint32(O)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	P = Fn8686(m, s, k, e+12)
	a = m.M
	u = P & 255
	if u != 39 {
		v = u
		goto h
	}
	Q = Fn8687(m, s, k)
	a = m.M
	v = Q & 255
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
	Fn2143(m, d)
	a = m.M
c:
	R = *(*int32)(unsafe.Add(a, uint32(l4)))
	S = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	Fn9067(m, l0, v, R, b, S)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = T + 1
	m.G0 = e + 16
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	if U != -1 {
		goto a
	}
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(V)
	goto a
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = H
	goto b
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	q = 8
	r = p << 1
	if uint32(g) < uint32(r) {
		goto j
	}
	h = g
k:
	if uint32(h) < uint32(q) {
		goto l
	}
	i = h
m:
	Fn8631(m, c+4, p, C, i, n, n)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if D != 1 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, E, F)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = r
	goto k
l:
	i = q
	goto m
n:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = G
	m.G0 = c + 16
	goto i
f:
	Fn9137(m, 19582288)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9698(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, g, v, w, x, y, c, d, h, z, i, j, k int32
	var l, n, o, A, e, f, p, q, r, B int32
	_ = z
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540576
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540624, b+16, 19578104)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = u
	w = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if w == v {
		goto a
	}
	x = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	z = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	A = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if A == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = x
	goto g
i:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(B)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9767(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, c, d, g, h, i, j, k, l int32
	e = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f = *(*int32)(unsafe.Add(a, _consts[167]))
	if e < f {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < c {
		} else {
			d = c + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = d
			if d != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	} else {
		Fn8596(m, b)
		a = m.M
	}
	Fn9781(m, l0+40)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12725(m, h)
		a = m.M
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Fn12725(m, j)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if k == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		Fn12725(m, l)
		a = m.M
	}
	return
}
func Fn9831(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var h, c, b, a, e, f, g, i int32
	h = m.G0
	c = 16
	b = h - c
	m.G0 = b
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = a + 24
	e = 4
	f = 12
	g = 4686
	i = Fn9307(m, l1, 19620441, 22, 19602317, e, a+f, g, 19778076, 6, a+c, g, 20111542, e, a, 4716, 19593648, 10, a+20, 4835, 19602087, 8, b+f, 4687)
	d = m.M
	m.G0 = b + c
	return i
}
func Fn9920(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var i, e, b, a, f, g, c, h, j int32
	i = m.G0
	e = 16
	b = i - e
	m.G0 = b
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = a
	f = 4
	g = 12
	c = 4868
	h = 6
	j = Fn9307(m, l1, 19614916, f, 19601979, f, a+g, c, 19601956, h, a+13, c, 19601962, h, a+14, c, 19601968, 11, a+8, 4637, 19614920, 9, b+g, 4864)
	d = m.M
	m.G0 = b + e
	return j
}
func Fn9975(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.M
	var f, c, b, a, e, g int32
	f = m.G0
	c = 16
	b = f - c
	m.G0 = b
	a = *(*int32)(unsafe.Add(d, uint32(l0)))
	*(*int32)(unsafe.Add(d, uint32(b)+12)) = a + 48
	e = 4883
	g = Fn9307(m, l1, 19620774, c, 19601660, 6, a+96, e, 19620790, 11, a+112, 4637, 19620801, 8, a+104, e, 19620809, 3, a, 4879, 19594688, 4, b+12, 4884)
	d = m.M
	m.G0 = b + c
	return g
}
func Fn9990(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch g + 3 {
	case 0:
		goto b
	case 1:
		goto a
	default:
	}
	Fn9745(m, l0)
	a = m.M
	return
a:
	return
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto d
	}
	m.T0[d].(func(*base.Module, int32))(m, c)
	a = m.M
d:
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if i == 0 {
		goto a
	}
	Fn12725(m, c)
	a = m.M
	return
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(j < k) {
		Fn8596(m, b)
		a = m.M
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto a
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn10074(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, b, e, c, f int32
	var g, h, i, j int64
	d = m.G0
	b = d - 48
	m.G0 = b
	Fn9332(m, b+8, l1, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if e != 1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if c == 0 {
			if l2 == 0 {
				*(*int64)(unsafe.Add(a, uint32(l0))) = 0
			} else {
				f = *(*int32)(unsafe.Add(a, uint32(l2)))
				Fn9332(m, l0, f, l3)
				a = m.M
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		}
	} else {
		g = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 48
	return
}
func Fn10143(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, b, d, e int32
	c = l2 & 255
	f = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[179]))))
	g = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[180])))
	b = Fn12722(m, 72)
	a = m.M
	if b == 0 {
		Fn11116(m, 72, 8)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = d + 1
		}
		e = -1
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = e
		*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = g
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = -2147483566
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		*(*int32)(unsafe.Add(a, uint32(b))) = e
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
		return
	}
}
func Fn10342(m *base.Module, l0 int32) {
	a := m.M
	var c, d, h, e, i, j, b, k, l, f, g int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if c == 0 {
		goto b
	}
	d = c << 3
	if d+c != -17 {
		h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Fn12725(m, h-d+-8)
		a = m.M
	}
b:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
		goto a
	}
	switch e {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	return
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[167]))
	if k < l {
		goto e
	}
	Fn8596(m, b)
	a = m.M
	return
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if i == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12725(m, j)
	a = m.M
	return
e:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn10448(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, l, d, g, n, b, h, e, o, p, q, r, f, s, t int32
	var i, u, j int32
	var v, w, x, y, z, A, B, C, D, E, F, G int64
	k = m.G0
	c = k - 80
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
d:
	d = c + 40
	g = 0
	n = m.G0
	b = n - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	h = Fn596(m, l, b+8)
	a = m.M
	if h < g {
		goto e
	}
	if h != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
a:
	m.G0 = b + 96
	t = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if t != 2 {
		goto g
	}
	j = -1
h:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	m.G0 = c + 80
	return
b:
	u = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = u
	D = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = E
	F = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = F
	G = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = G
	j = i
	goto h
c:
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	f = b + 56
	v = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = w
	x = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = y
	z = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = A
	B = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = C
	s = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = s
	goto a
i:
	Fn8561(m, b+56)
	a = m.M
	goto c
j:
	Fn8560(m, b+56, e)
	a = m.M
	goto c
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	goto a
e:
	e = Fn4124(m)
	a = m.M
	if e == 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = *(*int32)(unsafe.Add(a, _consts[175]))
	if p == 2 {
		goto k
	}
	Fn8559(m, b+95)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, _consts[176]))
	if o != q {
		goto j
	}
	Fn8565(m, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10757(m, c, l2, c+40)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == -1 {
		goto d
	}
	goto b
	goto b
}
func Fn10471(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D int64
	_ = A
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540356
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540352, b+16, 19578144)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10681(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d int32
	b = Fn12722(m, 72)
	a = m.M
	if b == 0 {
		goto b
	}
	if l2 == 0 {
		d = 1
		goto a
	}
	c = Fn12722(m, l2)
	a = m.M
	if c == 0 {
		goto c
	}
	if l2 == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, l1, l2)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 2147483711
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
c:
	Fn8566(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10749(m *base.Module, l0 int32) {
	a := m.M
	var G, j, v, w, x, y, e, H, k, l, I, b, J, f, K, z int32
	var n, g, h, o, A, B, C, D, p, E, q, F, r, s, t, c int32
	var d, u, L, i, N int32
	_ = J
	G = m.G0
	j = G - 16
	m.G0 = j
	v = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	if uint32(v) < 17 {
		x = v
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if w < 0 {
		goto f
	}
	x = w
e:
	y = j + 8
	e = int32(1) << (uint(32-base.I32_clz(x)) % 32)
	H = m.G0
	k = 16
	l = H - k
	m.G0 = l
	I = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+260))
	J = base.B2i32(uint32(k) < uint32(b))
	if uint32(k) < uint32(b) {
		goto g
	}
	f = b
h:
	if uint32(e) < uint32(f) {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = l0 + 4
	if uint32(k) < uint32(b) {
		goto j
	}
	n = z
k:
	if uint32(k) < uint32(b) {
		goto l
	}
	g = 16
m:
	if uint32(e) < 17 {
		goto n
	}
	if b == e {
		r = -1
		goto b
	}
	h = e << 4
	o = 0
	if uint32(e) <= 268435455 {
		goto o
	}
	c = o
	d = h
a:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(y))) = c
	m.G0 = l + 16
	u = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if u == -1 {
		goto p
	}
	if u != 0 {
		goto q
	}
	Fn8589(m, 19760164, 35, 19760184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	N = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn11116(m, N, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	L = m.G0
	i = L - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19760164
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8589(m, 16780778, i+8, 19761048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c = -1
	d = t
	goto a
i:
	Fn8668(m, 19761064, 32, 19761096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = I
	goto h
j:
	n = K
	goto k
l:
	g = b
	goto m
b:
	c = r
	d = g
	goto a
r:
	Fn12724(m, n)
	a = m.M
	r = A
	goto b
o:
	if uint32(h) <= 2147483644 {
		goto s
	}
	c = o
	d = h
	goto a
n:
	A = -1
	if uint32(b) < 17 {
		r = A
		goto b
	}
	B = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = B
	C = f << 4
	if C == B {
		goto t
	}
	base.MemoryCopy(m, z, n, C)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = f
	D = g << 4
	if 268435455 < uint32(b) {
		goto u
	}
	if uint32(D) < 2147483645 {
		goto r
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = D
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 0
	Fn8595(m, 20106412, 43, l+8, 19576808, 19760148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if uint32(b) < 17 {
		goto v
	}
	p = g << 4
	if 268435455 < uint32(b) {
		c = o
		d = p
		goto a
	}
	if 2147483645 <= uint32(p) {
		c = o
		d = p
		goto a
	}
	E = Fn12727(m, n, h)
	a = m.M
	if E == 0 {
		goto d
	}
	s = E
	t = p
	goto c
w:
	F = f << 4
	if F == 0 {
		s = q
		t = g
		goto c
	}
	base.MemoryCopy(m, q, n, F)
	s = q
	t = g
	goto c
d:
	c = 4
	d = h
	goto a
v:
	q = Fn12721(m, h)
	a = m.M
	if q != 0 {
		goto w
	}
	goto d
p:
	m.G0 = j + 16
	return
}
func Fn10959(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, c int32
	var l int64
	d = m.G0
	b = d - 32
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19614580
		l = *(*int64)(unsafe.Add(a, uint32(l0)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4915))<<32 | base.I64_extend_i32_u(b+8)
		i = *(*int32)(unsafe.Add(a, uint32(l1)))
		j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		k = Fn8793(m, i, j, 16780778, b+24)
		a = m.M
		c = k
	} else {
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(l0)
		f = *(*int32)(unsafe.Add(a, uint32(l1)))
		g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		h = Fn8793(m, f, g, 16780778, b+8)
		a = m.M
		c = h
	}
	m.G0 = b + 32
	return c
}
func Fn10964(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, d, e, f, g, h, i, q, c, j, k, l, r, n, o, p int32
	var s, t int64
	d = l0
	f = l0 + 8
	h = 0
	b = d
	e = f
	g = h
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(q) <= uint32(i) {
		goto c
	}
	s = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	c = g
d:
	j = l0 + c
	t = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j+8))) = t
	if c != 0 {
		goto e
	}
	n = l0
f:
	*(*int64)(unsafe.Add(a, uint32(n))) = s<<32 | base.I64_extend_i32_u(i)
c:
	o = 8
	p = e + o
	if p != l0+l1<<3 {
		d = e
		f = p
		h = g + o
		b = d
		e = f
		g = h
		goto b
	}
	return
a:
	n = l + 8
	goto f
e:
	k = c + -8
	l = k + l0
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(i) < uint32(r) {
		c = k
		goto d
	}
	goto a
	goto a
}
func Fn11057(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, d, b, a, e, f, h int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = a + 36
	e = 8
	f = 5
	h = Fn9307(m, l1, 19777124, e, 20091197, 4, a+40, 4927, 19777132, f, a+e, 4928, 19777137, f, a+20, 4929, 19776460, 11, a+32, 4637, 19777142, 19, b+12, 4710)
	c = m.M
	m.G0 = b + d
	return h
}
func Fn11084(m *base.Module, l0 int32) {
	a := m.M
	var c, t, b, e, u, i, f, j, v, w, x, y, g, k, l, d int32
	var h, n, o, p, q, r, s int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	t = m.G0
	b = t - 16
	m.G0 = b
	e = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = c << 1
	if uint32(e) < uint32(i) {
		goto b
	}
	f = e
c:
	j = 4
	Fn11023(m, b+e, c, u, f, j, j)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 1 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, w, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(g) <= uint32(c-k) {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = c - g
	h = k - d
	if uint32(d) <= uint32(h) {
		goto f
	}
	if uint32(h) <= uint32(l-c) {
		goto g
	}
f:
	n = l - d
	o = d << 2
	if o == 0 {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	q = 2
	base.MemoryCopy(m, p+n<<(uint(q)%32), p+g<<(uint(q)%32), o)
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	return
b:
	f = i
	goto c
d:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	m.G0 = b + 16
	goto e
a:
	return
g:
	r = h << 2
	if r == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	base.MemoryCopy(m, s+c<<2, s, r)
	goto a
}
func Fn11085(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, q, b, c, e, k, d, l, h, n int32
	var o, f, p, i, j, r int64
	g = 0
	q = m.G0
	b = q - 16
	m.G0 = b
	base.MemoryFill(m, l0, g, int32(256))
	c = g
	e = g
b:
	k = l1 + int32(uint32(c)>>3)&16
	o = *(*int64)(unsafe.Add(a, uint32(k)))
	f = *(*int64)(unsafe.Add(a, uint32(k)+8))
	d = c & 127
	if d&64 == 0 {
		goto c
	}
	i = int64(uint64(f) >> (uint(base.I64_extend_i32_u(d+-64)) % 64))
	j = 0
a:
	*(*int64)(unsafe.Add(a, uint32(b))) = i
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = j
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	if r&1 == 0 {
		h = e
		goto d
	}
	l = 255
	if e&l == l {
		goto e
	}
	h = e + 1
d:
	*(*uint8)(unsafe.Add(a, uint32(l0+1+c))) = uint8(h)
	n = c + 1
	if n != 255 {
		c = n
		e = h
		goto b
	}
	m.G0 = b + 16
	return
e:
	Fn8668(m, 19632748, 43, 19623136)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	if d == 0 {
		i = o
		j = f
		goto a
	}
	p = base.I64_extend_i32_u(d)
	i = f<<(uint(base.I64_extend_i32_u(64-d))%64) | int64(uint64(o)>>(uint(p)%64))
	j = int64(uint64(f) >> (uint(p) % 64))
	goto a
}
func Fn11117(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, e, d, h, s, i, f, j, c, t, u, g, k, l, n int32
	var o, p, v, q, w, x int32
	r = m.G0
	b = r - 16
	m.G0 = b
	e = l2 + l1
	if uint32(l2) <= uint32(e) {
		d = b + 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		i = h << 1
		if uint32(e) < uint32(i) {
			f = i
		} else {
			f = e
		}
		j = 8
		if uint32(j) < uint32(f) {
			c = f
		} else {
			c = j
		}
		if -1 < c {
			if h == 0 {
				u = Fn12721(m, c)
				a = m.M
				g = u
			} else {
				t = Fn12727(m, s, c)
				a = m.M
				g = t
			}
			if g != 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
				l = 0
			} else {
				k = 1
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = k
				l = k
			}
			n = l
			o = 8
			p = c
		} else {
			n = 1
			o = 4
			p = 0
		}
		*(*int32)(unsafe.Add(a, uint32(d+o))) = p
		*(*int32)(unsafe.Add(a, uint32(d))) = n
		v = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if v != 1 {
			x = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
			m.G0 = b + 16
			return
		}
		q = *(*int32)(unsafe.Add(a, uint32(b)+8))
		w = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if q == 0 {
			Fn8628(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn8566(m, q, w)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn8628(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn11134(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var q, c, f, l, a, r, g, n, o, p, s, h, d, i, j, k int32
	var t, e int32
	q = m.G0
	c = q - 16
	m.G0 = c
	if 8 < uint32(l2) {
		goto d
	}
	if uint32(l2) <= uint32(l3) {
		goto e
	}
d:
	f = 0
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = f
	l = 4
	if uint32(l) < uint32(l2) {
		goto f
	}
	a = l
g:
	if a != 16 {
		goto h
	}
	r = Fn12722(m, l3)
	b = m.M
	h = r
i:
	if h != 0 {
		goto j
	}
	i = 48
c:
	if i != 0 {
		e = f
		goto b
	}
	j = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if j == 0 {
		e = f
		goto b
	}
	if uint32(l1) < uint32(l3) {
		goto k
	}
	k = l3
l:
	if k == 0 {
		goto m
	}
	base.MemoryCopy(m, j, l0, k)
m:
	Fn12725(m, l0)
	b = m.M
	e = j
b:
	m.G0 = c + 16
	return e
e:
	t = Fn12727(m, l0, l3)
	b = m.M
	e = t
	goto b
f:
	a = l2
	goto g
a:
	i = d
	goto c
h:
	g = 28
	if a&3 != 0 {
		d = g
		goto a
	}
	n = int32(uint32(a) >> 2)
	if n == 0 {
		d = g
		goto a
	}
	if 1 < uint32(base.I32_popcnt(n)) {
		d = g
		goto a
	}
	if !(uint32(l3) <= uint32(-64-a)) {
		i = 48
		goto c
	}
	o = 16
	if uint32(o) < uint32(a) {
		goto n
	}
	p = o
o:
	s = Fn12730(m, p, l3)
	b = m.M
	h = s
	goto i
n:
	p = a
	goto o
j:
	*(*int32)(unsafe.Add(b, uint32(c+12))) = h
	d = 0
	goto a
k:
	k = l1
	goto l
}
func Fn11223(m *base.Module, l0 int32) {
	a := m.M
	var F, j, u, v, w, x, e, G, k, H, b, I, f, J, y, l int32
	var g, h, n, z, A, B, C, o, D, p, E, q, r, s, c, d int32
	var t, K, i, L int32
	_ = I
	F = m.G0
	j = F - 16
	m.G0 = j
	u = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	if uint32(u) < 60 {
		w = u
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v < 0 {
		goto f
	}
	w = v
e:
	x = j + 8
	e = int32(1) << (uint(32-base.I32_clz(w)) % 32)
	G = m.G0
	k = G - 16
	m.G0 = k
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+240))
	I = base.B2i32(59 < uint32(b))
	if 59 < uint32(b) {
		goto g
	}
	f = b
h:
	if uint32(e) < uint32(f) {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = l0 + 4
	if 59 < uint32(b) {
		goto j
	}
	l = y
k:
	if 59 < uint32(b) {
		goto l
	}
	g = 59
m:
	if uint32(e) < 60 {
		goto n
	}
	if b == e {
		q = -1
		goto b
	}
	h = e << 2
	n = 0
	if uint32(e) <= 1073741823 {
		goto o
	}
	c = n
	d = h
a:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	m.G0 = k + 16
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t == -1 {
		goto p
	}
	if t != 0 {
		goto q
	}
	Fn8589(m, 19760164, 35, 19760184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn11116(m, L, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = m.G0
	i = K - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19760164
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8589(m, 16780778, i+8, 19761048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c = -1
	d = s
	goto a
i:
	Fn8668(m, 19761064, 32, 19761096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = H
	goto h
j:
	l = J
	goto k
l:
	g = b
	goto m
b:
	c = q
	d = g
	goto a
r:
	Fn12724(m, l)
	a = m.M
	q = z
	goto b
o:
	if uint32(h) <= 2147483644 {
		goto s
	}
	c = n
	d = h
	goto a
n:
	z = -1
	if uint32(b) < 60 {
		q = z
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	B = f << 2
	if B == A {
		goto t
	}
	base.MemoryCopy(m, y, l, B)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+240)) = f
	C = g << 2
	if 1073741823 < uint32(b) {
		goto u
	}
	if uint32(C) < 2147483645 {
		goto r
	}
u:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	Fn8595(m, 20106412, 43, k+8, 19698408, 19760148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if uint32(b) < 60 {
		goto v
	}
	o = g << 2
	if 1073741823 < uint32(b) {
		c = n
		d = o
		goto a
	}
	if 2147483645 <= uint32(o) {
		c = n
		d = o
		goto a
	}
	D = Fn12727(m, l, h)
	a = m.M
	if D == 0 {
		goto d
	}
	r = D
	s = o
	goto c
w:
	E = f << 2
	if E == 0 {
		r = p
		s = g
		goto c
	}
	base.MemoryCopy(m, p, l, E)
	r = p
	s = g
	goto c
d:
	c = 4
	d = h
	goto a
v:
	p = Fn12721(m, h)
	a = m.M
	if p != 0 {
		goto w
	}
	goto d
p:
	m.G0 = j + 16
	return
}
func Fn11229(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, e, d, h, t, i, f, j, c, k, u, v, g, l, n int32
	var o, p, q, w, r, x, y int32
	s = m.G0
	b = s - 16
	m.G0 = b
	e = l2 + l1
	if uint32(l2) <= uint32(e) {
		d = b + 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		i = h << 1
		if uint32(e) < uint32(i) {
			f = i
		} else {
			f = e
		}
		j = 8
		if uint32(j) < uint32(f) {
			c = f
		} else {
			c = j
		}
		k = 0
		if k <= c {
			if h == 0 {
				v = Fn12721(m, c)
				a = m.M
				g = v
			} else {
				u = Fn12727(m, t, c)
				a = m.M
				g = u
			}
			if g != 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
				n = 0
			} else {
				l = 1
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
				n = l
			}
			o = n
			p = 8
			q = c
		} else {
			o = 1
			p = 4
			q = k
		}
		*(*int32)(unsafe.Add(a, uint32(d+p))) = q
		*(*int32)(unsafe.Add(a, uint32(d))) = o
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if w != 1 {
			y = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
			m.G0 = b + 16
			return
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if r == 0 {
			Fn8628(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn8566(m, r, x)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn8628(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn11233(m *base.Module, l0 int32) {
	a := m.M
	var F, j, u, v, w, x, e, G, k, H, b, I, f, J, y, l int32
	var g, h, n, z, A, B, C, o, D, p, E, q, r, s, c, d int32
	var t, K, i, L int32
	_ = I
	F = m.G0
	j = F - 16
	m.G0 = j
	u = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if uint32(u) < 18 {
		w = u
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v < 0 {
		goto f
	}
	w = v
e:
	x = j + 8
	e = int32(1) << (uint(32-base.I32_clz(w)) % 32)
	G = m.G0
	k = G - 16
	m.G0 = k
	H = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	I = base.B2i32(17 < uint32(b))
	if 17 < uint32(b) {
		goto g
	}
	f = b
h:
	if uint32(e) < uint32(f) {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = l0 + 4
	if 17 < uint32(b) {
		goto j
	}
	l = y
k:
	if 17 < uint32(b) {
		goto l
	}
	g = 17
m:
	if uint32(e) < 18 {
		goto n
	}
	if b == e {
		q = -1
		goto b
	}
	h = e << 2
	n = 0
	if uint32(e) <= 1073741823 {
		goto o
	}
	c = n
	d = h
a:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(x))) = c
	m.G0 = k + 16
	t = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if t == -1 {
		goto p
	}
	if t != 0 {
		goto q
	}
	Fn8589(m, 19760164, 35, 19760184)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(j)+12))
	Fn11116(m, L, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	K = m.G0
	i = K - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(i))) = 19760164
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(i)
	Fn8589(m, 16780778, i+8, 19761048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	c = -1
	d = s
	goto a
i:
	Fn8668(m, 19761064, 32, 19761096)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	f = H
	goto h
j:
	l = J
	goto k
l:
	g = b
	goto m
b:
	c = q
	d = g
	goto a
r:
	Fn12724(m, l)
	a = m.M
	q = z
	goto b
o:
	if uint32(h) <= 2147483644 {
		goto s
	}
	c = n
	d = h
	goto a
n:
	z = -1
	if uint32(b) < 18 {
		q = z
		goto b
	}
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = A
	B = f << 2
	if B == A {
		goto t
	}
	base.MemoryCopy(m, y, l, B)
t:
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = f
	C = g << 2
	if 1073741823 < uint32(b) {
		goto u
	}
	if uint32(C) < 2147483645 {
		goto r
	}
u:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 0
	Fn8595(m, 20106412, 43, k+8, 19698408, 19760148)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	if uint32(b) < 18 {
		goto v
	}
	o = g << 2
	if 1073741823 < uint32(b) {
		c = n
		d = o
		goto a
	}
	if 2147483645 <= uint32(o) {
		c = n
		d = o
		goto a
	}
	D = Fn12727(m, l, h)
	a = m.M
	if D == 0 {
		goto d
	}
	r = D
	s = o
	goto c
w:
	E = f << 2
	if E == 0 {
		r = p
		s = g
		goto c
	}
	base.MemoryCopy(m, p, l, E)
	r = p
	s = g
	goto c
d:
	c = 4
	d = h
	goto a
v:
	p = Fn12721(m, h)
	a = m.M
	if p != 0 {
		goto w
	}
	goto d
p:
	m.G0 = j + 16
	return
}
func Fn11237(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b, n, o, p, q, r int32
	var s, t int32
	d = l0
	f = l0 + 4
	h = 0
	c = d
	e = f
	g = h
b:
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = 24
	k = int32(uint32(i) >> (uint(j) % 32))
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(int32(uint32(l)>>(uint(j)%32))) <= uint32(k) {
		goto c
	}
	b = g
	n = l
d:
	*(*int32)(unsafe.Add(a, uint32(l0+b+4))) = n
	if b != 0 {
		goto e
	}
	r = l0
f:
	*(*int32)(unsafe.Add(a, uint32(r))) = i
c:
	s = 4
	t = e + s
	if t != l0+l1<<2 {
		d = e
		f = t
		h = g + s
		c = d
		e = f
		g = h
		goto b
	}
	return
a:
	r = p + 4
	goto f
e:
	o = b + -4
	p = o + l0
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(k) < uint32(int32(uint32(q)>>24)) {
		b = o
		n = q
		goto d
	}
	goto a
	goto a
}
func Fn11253(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var e, c, f, g, h, b, i, j, d, k int32
	var l, n int64
	e = m.G0
	c = e - 32
	m.G0 = c
	if uint32(l2) <= uint32(l3) {
		j = m.G0
		d = j - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 35
		*(*int32)(unsafe.Add(a, uint32(d))) = 19761204
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
		Fn8589(m, 16780778, d+8, 19761240)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = int32(*(*uint8)(unsafe.Add(a, uint32(l1+l3))))
		Fn11269(m, c+12, l1, l2, l3, f, l4)
		a = m.M
		g = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if g != -1 {
			k = *(*int32)(unsafe.Add(a, uint32(c)+28))
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = k
			l = *(*int64)(unsafe.Add(a, uint32(c)+20))
			*(*int64)(unsafe.Add(a, uint32(l0)+12)) = l
			n = *(*int64)(unsafe.Add(a, uint32(c)+12))
			*(*int64)(unsafe.Add(a, uint32(l0)+4)) = n
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
			m.G0 = c + 32
			return
		}
		h = m.G0
		b = h - 32
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 207
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19761256
		i = 1
		*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(i)
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19761360
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
		Fn11141(m, b+20)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn11305(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, e, i, c, j, f, k, l, d, g, h, n int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if uint32(b) < 9 {
		f = l0 + 4
		if b == 8 {
			Fn11306(m, l0)
			a = m.M
			k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
			d = f
			g = k
			h = l
		} else {
			d = l0 + 36
			g = b
			h = f
		}
		*(*int32)(unsafe.Add(a, uint32(h+g<<2))) = l1
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
		return
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if e != b {
		c = e
	} else {
		Fn11306(m, l0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		c = i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c + 1
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(j+c<<2))) = l1
	return
}
func Fn11309(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var d, f, b, g, h, c, i int32
	var e, j int64
	d = 0
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19762232
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	g = Fn8807(m, l1, b+12)
	a = m.M
	if g == d {
		i = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i
		j = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = j
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l2
		*(*int32)(unsafe.Add(a, uint32(l0))) = 2
		m.G0 = b + 32
		return
	}
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19762256
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	e = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(e)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11324(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, t, u, v, k, w, x, y, f, l, z, A, B, d, C int32
	var n, o, D, E, c, F, p, h, G, H, I, J, K, q, r, L int32
	var i, N, O, P, s, Q, R, S, g, j int32
	_ = K
	b = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if t != 0 {
		goto f
	}
	if -1 < b {
		goto g
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, v, 16908986)
	a = m.M
	f = u
b:
	if f != 0 {
		j = f
		goto c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return j
f:
	if uint32(b) < 2 {
		goto h
	}
	if b != 0 {
		goto i
	}
	c = 20276568
a:
	if c == 0 {
		goto j
	}
	F = m.G0
	p = 16
	h = F - p
	m.G0 = h
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&p != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[5]))
	K = Fn4102(m, J, 16978213, h)
	a = m.M
	i = I
e:
	m.G0 = h + 16
	if b == 0 {
		goto l
	}
	base.MemoryCopy(m, i, e, b)
l:
	N = 0
	*(*uint8)(unsafe.Add(a, uint32(i+b))) = uint8(N)
	j = c
	goto c
g:
	if e != 0 {
		k = 0
		w = Fn3049(m, e, b, 1, k, k)
		a = m.M
		f = w
		goto b
	}
	if b == 0 {
		f = 20276568
		goto b
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, y, 16909038)
	a = m.M
	f = x
	goto b
j:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if -1 < b {
		goto m
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, P, 16908986)
	a = m.M
	g = O
d:
	if g != 0 {
		j = g
		goto c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = 1
	if !(-1 < b) {
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, A, 16786371)
		a = m.M
		c = z
		goto a
	}
	if !(uint32(b) < uint32(int32(base.Ui32(int32(2147483627))>>(uint(base.I32_ctz(l))%32)))) {
		B = Fn4136(m)
		a = m.M
		c = B
		goto a
	}
	d = Fn2371(m, 20+l*(b+1))
	a = m.M
	if d == 0 {
		C = Fn4136(m)
		a = m.M
		c = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20226624
	n = *(*int32)(unsafe.Add(a, _consts[58]))
	if 1073741823 < n {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[58])) = n + 1
n:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	o = d + 16
	D = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = D&-256 | 4 | 64 | 32
	E = 0
	*(*uint8)(unsafe.Add(a, uint32(d+20+b))) = uint8(E)
	c = d
	goto a
k:
	q = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if q&32 == 0 {
		goto o
	}
	if q&64 != 0 {
		goto p
	}
	r = 28
q:
	i = c + r
	goto e
o:
	L = *(*int32)(unsafe.Add(a, uint32(c+28)))
	i = L
	goto e
p:
	r = 20
	goto q
m:
	if e != 0 {
		s = 0
		Q = Fn3049(m, e, b, 1, s, s)
		a = m.M
		g = Q
		goto d
	}
	if b == 0 {
		g = 20276568
		goto d
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, S, 16909038)
	a = m.M
	g = R
	goto d
}
func Fn11332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, d, g, t, e, h, i, j, u, k, l, F, c, n, v, b int32
	var w, x, G, o, y, H, z, A, I, J, K, f, p, B, q, r int32
	var s, L, C, N, O int32
	var D int64
	E = m.G0
	d = E - 16
	m.G0 = d
	g = l2 + l1
	if uint32(l2) <= uint32(g) {
		goto e
	}
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = 4
	e = d + t
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 == 1 {
		goto f
	}
	j = t
g:
	u = h << 1
	if uint32(g) < uint32(u) {
		goto h
	}
	k = g
i:
	if uint32(k) < uint32(j) {
		goto j
	}
	l = k
k:
	F = m.G0
	c = F - 16
	m.G0 = c
	n = 1
	v = 4
	D = base.I64_extend_i32_u(l4) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(D)>>32)) == 0 {
		goto l
	}
	q = 0
	r = n
	s = v
c:
	*(*int32)(unsafe.Add(a, uint32(e+s))) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	m.G0 = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L != 1 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == 0 {
		goto n
	}
	Fn8566(m, C, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 8
	goto g
h:
	k = u
	goto i
j:
	l = j
	goto k
l:
	b = base.I32_wrap_i64(D)
	if !(uint32(b) <= uint32(-2147483648-l3)) {
		q = 0
		r = n
		s = v
		goto c
	}
	if h == 0 {
		goto o
	}
	if uint32(l3) <= uint32(b) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = 4
	if uint32(w) < uint32(l3) {
		goto q
	}
	x = w
r:
	G = Fn12729(m, c+12, x, b)
	a = m.M
	if G != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	y = l4 * h
	if y == 0 {
		goto s
	}
	base.MemoryCopy(m, o, i, y)
s:
	Fn12724(m, i)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	B = 0
t:
	q = b
	r = B
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	B = n
	goto t
b:
	if f != 0 {
		p = f
		goto d
	}
	goto a
o:
	if b != 0 {
		goto u
	}
	p = l3
	goto d
p:
	H = Fn12727(m, i, b)
	a = m.M
	f = H
	goto b
q:
	x = l3
	goto r
u:
	if uint32(l3) <= uint32(b) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	z = 4
	if uint32(z) < uint32(l3) {
		goto w
	}
	A = z
x:
	I = Fn12729(m, c+8, A, b)
	a = m.M
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = J
	goto b
v:
	K = Fn12721(m, b)
	a = m.M
	f = K
	goto b
w:
	A = l3
	goto x
m:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	m.G0 = d + 16
	return
n:
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11364(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var t, b, f, c, n, u, o, g, p, d, h, q, e, v, w, i int32
	var r, j, k, l, x, s, y, z int32
	t = m.G0
	b = t - 16
	m.G0 = b
	f = l2 + l1
	if uint32(l2) <= uint32(f) {
		c = b + 4
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		o = n << 1
		if uint32(f) < uint32(o) {
			g = o
		} else {
			g = f
		}
		p = 4
		if uint32(p) < uint32(g) {
			d = g
		} else {
			d = p
		}
		h = 1
		q = 4
		if uint32(d) <= 1073741823 {
			e = d << 2
			if uint32(e) <= 2147483644 {
				if n == 0 {
					w = Fn12721(m, e)
					a = m.M
					i = w
				} else {
					v = Fn12727(m, u, e)
					a = m.M
					i = v
				}
				if i != 0 {
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
					r = 0
				} else {
					*(*int32)(unsafe.Add(a, uint32(c)+4)) = 4
					r = h
				}
				j = e
				k = r
				l = 8
			} else {
				j = 0
				k = h
				l = q
			}
		} else {
			j = 0
			k = h
			l = q
		}
		*(*int32)(unsafe.Add(a, uint32(c+l))) = j
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		x = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if x != 1 {
			z = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
			m.G0 = b + 16
			return
		}
		s = *(*int32)(unsafe.Add(a, uint32(b)+8))
		y = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if s == 0 {
			Fn8628(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn8566(m, s, y)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn8628(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn11388(m *base.Module, l0 int32) int32 {
	var b, j, d, c, k, e, f, g, a, l, i, h int32
	if uint32(l0) < 4 {
		goto b
	}
	b = base.I32_trunc_sat_f64_u(base.F64_sqrt(base.F64_convert_i32_u(l0)))
	if b == 0 {
		goto c
	}
	j = base.I32_div_u_s(l0, b)
	d = int32(uint32(j+b) >> 1)
	if uint32(b) < uint32(d) {
		goto d
	}
	f = b
	g = d
e:
	if uint32(f) <= uint32(g) {
		h = f
		goto a
	}
	a = g
f:
	if a == 0 {
		goto g
	}
	l = base.I32_div_u_s(l0, a)
	i = int32(uint32(l+a) >> 1)
	if uint32(i) < uint32(a) {
		a = i
		goto f
	}
	h = a
a:
	return h
g:
	Fn8589(m, 19763140, 51, 19763312)
	base.Wasm_trap_unreachable()
	for {
	}
d:
	c = d
h:
	k = base.I32_div_u_s(l0, c)
	e = int32(uint32(k+c) >> 1)
	if uint32(c) < uint32(e) {
		c = e
		goto h
	}
	f = c
	g = e
	goto e
c:
	Fn8589(m, 19763140, 51, 19763312)
	base.Wasm_trap_unreachable()
	for {
	}
b:
	h = base.B2i32(l0 != 0)
	goto a
}
func Fn11393(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, c, e, b, h, o, i, f, j, d, p, q, g, k, r, l int32
	var s, t int32
	n = m.G0
	c = n - 16
	m.G0 = c
	e = l2 + l1
	if uint32(l2) <= uint32(e) {
		b = c + 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		i = h << 1
		if uint32(e) < uint32(i) {
			f = i
		} else {
			f = e
		}
		j = 8
		if uint32(j) < uint32(f) {
			d = f
		} else {
			d = j
		}
		if -1 < d {
			if h == 0 {
				q = Fn12721(m, d)
				a = m.M
				g = q
			} else {
				p = Fn12727(m, o, d)
				a = m.M
				g = p
			}
			if g != 0 {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
				*(*int32)(unsafe.Add(a, uint32(b))) = 0
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
				k = 1
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = k
				*(*int32)(unsafe.Add(a, uint32(b))) = k
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
		}
		r = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if r != 1 {
			t = *(*int32)(unsafe.Add(a, uint32(c)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
			m.G0 = c + 16
			return
		}
		l = *(*int32)(unsafe.Add(a, uint32(c)+8))
		s = *(*int32)(unsafe.Add(a, uint32(c)+12))
		if l == 0 {
			Fn8628(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn8566(m, l, s)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn8628(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn11397(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var w, x, c, j, d, y, z, A, B, C, D, e, f, k, E, l int32
	var n, o, p, q, r, F, g, h, s, t, u, G, v, i, H, b int32
	var I, J, K, L, N, O int32
	var P, Q, R int64
	_ = E
	w = 0
	x = m.G0
	c = x - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[167]))
	*(*int32)(unsafe.Add(a, _consts[167])) = w
	d = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4763(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	y = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = y
	P = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = P
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z != 2 {
		goto e
	}
	if d != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	return l0 + 4
e:
	v = 8
	i = c + v
	H = m.G0
	b = H - 48
	m.G0 = b
	I = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = I
	Q = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + v
	Fn8591(m, l0, b+32, 19764336)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if J == 0 {
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Fn4272(m, L)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = K
	O = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if O == N {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 48
	goto a
g:
	A = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = j
	B = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if B == A {
		goto a
	}
	C = 0
	D = m.G0
	e = D - 16
	m.G0 = e
	f = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if f == 1 {
		goto h
	}
	k = f
i:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(k)
	if f != 1 {
		goto b
	}
	E = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(l)
	if l == n {
		goto j
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[170]))
	if p == o {
		goto k
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[171]))
	F = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = q
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(q)
	g = o
l:
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	u = g + 4
	if p<<2 != u {
		g = u
		goto l
	}
	if F == 0 {
		goto b
	}
	Fn12724(m, r)
	a = m.M
b:
	m.G0 = e + 16
	goto a
f:
	Fn4780(m, d)
	a = m.M
	goto g
h:
	k = C
	goto i
k:
	G = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(G)
	goto b
j:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11405(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D int64
	_ = A
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540872
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540868, b+16, 19764276)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11419(m *base.Module, l0 int32) {
	a := m.M
	var h, b, c, i, d, e, j, k, f, g int32
	h = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, _consts[167]))
	if h < i {
		goto c
	}
	Fn8596(m, c)
	a = m.M
a:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(j < k) {
		Fn8596(m, b)
		a = m.M
		return
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	return
c:
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < d {
		goto d
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = e
	if e != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
	goto a
}
func Fn11427(m *base.Module, l0 int32) {
	a := m.M
	var i, b, j, d, k, e, f, l, n, c, g, h int32
	i = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, _consts[167]))
	if i < j {
		goto d
	}
	Fn8596(m, b)
	a = m.M
a:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[167]))
	if l < n {
		c = f
		goto b
	}
	Fn8596(m, f)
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
	Fn2143(m, c)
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
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn11433(m *base.Module, l0 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D int64
	_ = A
	s = m.G0
	b = s - 32
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b))) = D
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20540684
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20540680, b+16, 19764356)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	B = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if B == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11436(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, d, g, t, e, h, i, j, u, k, l, F, c, n, v, b int32
	var w, x, G, o, y, H, z, A, I, J, K, f, p, B, q, r int32
	var s, L, C, N, O int32
	var D int64
	E = m.G0
	d = E - 16
	m.G0 = d
	g = l2 + l1
	if uint32(l2) <= uint32(g) {
		goto e
	}
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = 4
	e = d + t
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 == 1 {
		goto f
	}
	j = t
g:
	u = h << 1
	if uint32(g) < uint32(u) {
		goto h
	}
	k = g
i:
	if uint32(k) < uint32(j) {
		goto j
	}
	l = k
k:
	F = m.G0
	c = F - 16
	m.G0 = c
	n = 1
	v = 4
	D = base.I64_extend_i32_u(l4) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(D)>>32)) == 0 {
		goto l
	}
	q = 0
	r = n
	s = v
c:
	*(*int32)(unsafe.Add(a, uint32(e+s))) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	m.G0 = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L != 1 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == 0 {
		goto n
	}
	Fn8566(m, C, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 8
	goto g
h:
	k = u
	goto i
j:
	l = j
	goto k
l:
	b = base.I32_wrap_i64(D)
	if !(uint32(b) <= uint32(-2147483648-l3)) {
		q = 0
		r = n
		s = v
		goto c
	}
	if h == 0 {
		goto o
	}
	if uint32(l3) <= uint32(b) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = 4
	if uint32(w) < uint32(l3) {
		goto q
	}
	x = w
r:
	G = Fn12729(m, c+12, x, b)
	a = m.M
	if G != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	y = l4 * h
	if y == 0 {
		goto s
	}
	base.MemoryCopy(m, o, i, y)
s:
	Fn12724(m, i)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	B = 0
t:
	q = b
	r = B
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	B = n
	goto t
b:
	if f != 0 {
		p = f
		goto d
	}
	goto a
o:
	if b != 0 {
		goto u
	}
	p = l3
	goto d
p:
	H = Fn12727(m, i, b)
	a = m.M
	f = H
	goto b
q:
	x = l3
	goto r
u:
	if uint32(l3) <= uint32(b) {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	z = 4
	if uint32(z) < uint32(l3) {
		goto w
	}
	A = z
x:
	I = Fn12729(m, c+8, A, b)
	a = m.M
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = J
	goto b
v:
	K = Fn12721(m, b)
	a = m.M
	f = K
	goto b
w:
	A = l3
	goto x
m:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	m.G0 = d + 16
	return
n:
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11448(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, e, j, f, g, k, d, c, l, n, o, h, p, q, r int32
	var s int32
	var t, u, v, w int64
	i = m.G0
	b = i - 80
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	f = Fn2151(m, j)
	a = m.M
	if f != 0 {
		goto a
	}
	g = b + 48
	k = m.G0
	d = k - 16
	m.G0 = d
	c = Fn4124(m)
	a = m.M
	if c == 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	n = *(*int32)(unsafe.Add(a, _consts[175]))
	if n == 2 {
		goto c
	}
	Fn8559(m, d+15)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, _consts[176]))
	if l == o {
		goto d
	}
	Fn8560(m, g, c)
	a = m.M
e:
	m.G0 = d + 16
	t = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = w
	h = 1
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = Fn8794(m, p, b, q, r)
	a = m.M
	m.G0 = b + 80
	return s
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	h = 0
	goto f
d:
	Fn8565(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8561(m, g)
	a = m.M
	goto e
}
func Fn11465(m *base.Module, l0 int32) {
	a := m.M
	var b, d, g, h, e, l, n, o, c, f, i, p, q, r, j, k int32
	var s int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if b == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181])))
	if l != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182])))
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[181]))) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[182]))) = b
e:
	s = *(*int64)(unsafe.Add(a, uint32(l0)))
	if s == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 0 {
		goto g
	}
	m.T0[i].(func(*base.Module, int32))(m, f)
	a = m.M
g:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if p == 0 {
		goto a
	}
	Fn12725(m, f)
	a = m.M
	return
c:
	goto e
d:
	Fn2364(m, b)
	a = m.M
	goto c
a:
	return
f:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[167]))
	if !(q < r) {
		Fn8596(m, c)
		a = m.M
		return
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
	goto a
}
func Fn11484(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, g, v, w, x, y, c, d, h, z, i, j, k int32
	var l, n, o, A, e, f, p, q, r, B int32
	_ = z
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20516316
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 31
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b
	Fn8591(m, 20516312, b+16, 19764376)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	return
e:
	v = 0
	*(*int32)(unsafe.Add(a, _consts[167])) = u
	w = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if w == v {
		goto a
	}
	x = 0
	y = m.G0
	c = y - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[168])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[168])) = uint8(h)
	if d != 1 {
		goto b
	}
	z = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[169])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[170]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[171]))
	A = *(*int32)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, _consts[172])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[170])) = n
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(n)
	e = k
j:
	f = *(*int32)(unsafe.Add(a, uint32(o+e)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto c
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	r = e + 4
	if l<<2 != r {
		e = r
		goto j
	}
	if A == 0 {
		goto b
	}
	Fn12724(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4780(m, g)
	a = m.M
	goto e
f:
	h = x
	goto g
i:
	B = 0
	*(*uint8)(unsafe.Add(a, _consts[169])) = uint8(B)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, d, g, t, e, h, i, j, u, k, l, B, c, n, v, b int32
	var C, o, w, D, E, F, G, f, p, x, q, r, s, H, y, I int32
	var J int32
	var z int64
	A = m.G0
	d = A - 16
	m.G0 = d
	g = l2 + l1
	if uint32(l2) <= uint32(g) {
		goto e
	}
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = 4
	e = d + t
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 == 1 {
		goto f
	}
	j = t
g:
	u = h << 1
	if uint32(g) < uint32(u) {
		goto h
	}
	k = g
i:
	if uint32(k) < uint32(j) {
		goto j
	}
	l = k
k:
	B = m.G0
	c = B - 16
	m.G0 = c
	n = 1
	v = 4
	z = base.I64_extend_i32_u(l4) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(z)>>32)) == 0 {
		goto l
	}
	q = 0
	r = n
	s = v
c:
	*(*int32)(unsafe.Add(a, uint32(e+s))) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	m.G0 = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != 1 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == 0 {
		goto n
	}
	Fn8566(m, y, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 8
	goto g
h:
	k = u
	goto i
j:
	l = j
	goto k
l:
	b = base.I32_wrap_i64(z)
	if !(uint32(b) <= uint32(-2147483648-l3)) {
		q = 0
		r = n
		s = v
		goto c
	}
	if h == 0 {
		goto o
	}
	if uint32(l3) <= uint32(b) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	C = Fn12729(m, c+12, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	w = l4 * h
	if w == 0 {
		goto q
	}
	base.MemoryCopy(m, o, i, w)
q:
	Fn12724(m, i)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	x = 0
r:
	q = b
	r = x
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	x = n
	goto r
b:
	if f != 0 {
		p = f
		goto d
	}
	goto a
o:
	if b != 0 {
		goto s
	}
	p = l3
	goto d
p:
	D = Fn12727(m, i, b)
	a = m.M
	f = D
	goto b
s:
	if uint32(l3) <= uint32(b) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	E = Fn12729(m, c+8, 4, b)
	a = m.M
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = F
	goto b
t:
	G = Fn12721(m, b)
	a = m.M
	f = G
	goto b
m:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	m.G0 = d + 16
	return
n:
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11499(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, d, g, t, e, h, i, j, u, k, l, B, c, n, v, b int32
	var C, o, w, D, E, F, G, f, p, x, q, r, s, H, y, I int32
	var J int32
	var z int64
	A = m.G0
	d = A - 16
	m.G0 = d
	g = l2 + l1
	if uint32(l2) <= uint32(g) {
		goto e
	}
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = 4
	e = d + t
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 == 1 {
		goto f
	}
	j = t
g:
	u = h << 1
	if uint32(g) < uint32(u) {
		goto h
	}
	k = g
i:
	if uint32(k) < uint32(j) {
		goto j
	}
	l = k
k:
	B = m.G0
	c = B - 16
	m.G0 = c
	n = 1
	v = 4
	z = base.I64_extend_i32_u(l4) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(z)>>32)) == 0 {
		goto l
	}
	q = 0
	r = n
	s = v
c:
	*(*int32)(unsafe.Add(a, uint32(e+s))) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	m.G0 = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != 1 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == 0 {
		goto n
	}
	Fn8566(m, y, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 8
	goto g
h:
	k = u
	goto i
j:
	l = j
	goto k
l:
	b = base.I32_wrap_i64(z)
	if !(uint32(b) <= uint32(-2147483648-l3)) {
		q = 0
		r = n
		s = v
		goto c
	}
	if h == 0 {
		goto o
	}
	if uint32(l3) <= uint32(b) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	C = Fn12729(m, c+12, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	w = l4 * h
	if w == 0 {
		goto q
	}
	base.MemoryCopy(m, o, i, w)
q:
	Fn12724(m, i)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	x = 0
r:
	q = b
	r = x
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	x = n
	goto r
b:
	if f != 0 {
		p = f
		goto d
	}
	goto a
o:
	if b != 0 {
		goto s
	}
	p = l3
	goto d
p:
	D = Fn12727(m, i, b)
	a = m.M
	f = D
	goto b
s:
	if uint32(l3) <= uint32(b) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	E = Fn12729(m, c+8, 4, b)
	a = m.M
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = F
	goto b
t:
	G = Fn12721(m, b)
	a = m.M
	f = G
	goto b
m:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	m.G0 = d + 16
	return
n:
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11524(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var E, d, g, t, e, h, i, j, u, k, l, F, c, n, v, b int32
	var w, x, G, o, y, H, z, A, I, J, K, f, p, B, q, r int32
	var s, L, C, N, O int32
	var D int64
	E = m.G0
	d = E - 16
	m.G0 = d
	g = l2 + l1
	if uint32(l2) <= uint32(g) {
		goto e
	}
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = 4
	e = d + t
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 == 1 {
		goto f
	}
	j = t
g:
	u = h << 1
	if uint32(g) < uint32(u) {
		goto h
	}
	k = g
i:
	if uint32(k) < uint32(j) {
		goto j
	}
	l = k
k:
	F = m.G0
	c = F - 16
	m.G0 = c
	n = 1
	v = 4
	D = base.I64_extend_i32_u(l4) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(D)>>32)) == 0 {
		goto l
	}
	q = 0
	r = n
	s = v
c:
	*(*int32)(unsafe.Add(a, uint32(e+s))) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	m.G0 = c + 16
	L = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if L != 1 {
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if C == 0 {
		goto n
	}
	Fn8566(m, C, N)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 8
	goto g
h:
	k = u
	goto i
j:
	l = j
	goto k
l:
	b = base.I32_wrap_i64(D)
	if !(uint32(b) <= uint32(-2147483648-l3)) {
		q = 0
		r = n
		s = v
		goto c
	}
	if h == 0 {
		goto o
	}
	if 8 < uint32(l3) {
		goto p
	}
	if uint32(l3) <= uint32(b) {
		goto q
	}
p:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	w = 4
	if uint32(w) < uint32(l3) {
		goto r
	}
	x = w
s:
	G = Fn12729(m, c+12, x, b)
	a = m.M
	if G != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	y = l4 * h
	if y == 0 {
		goto t
	}
	base.MemoryCopy(m, o, i, y)
t:
	Fn12724(m, i)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	B = 0
u:
	q = b
	r = B
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	B = n
	goto u
b:
	if f != 0 {
		p = f
		goto d
	}
	goto a
o:
	if b != 0 {
		goto v
	}
	p = l3
	goto d
q:
	H = Fn12727(m, i, b)
	a = m.M
	f = H
	goto b
r:
	x = l3
	goto s
v:
	if 8 < uint32(l3) {
		goto w
	}
	if uint32(l3) <= uint32(b) {
		goto x
	}
w:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	z = 4
	if uint32(z) < uint32(l3) {
		goto y
	}
	A = z
z:
	I = Fn12729(m, c+8, A, b)
	a = m.M
	if I != 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = J
	goto b
x:
	K = Fn12721(m, b)
	a = m.M
	f = K
	goto b
y:
	A = l3
	goto z
m:
	O = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	m.G0 = d + 16
	return
n:
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11535(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, d, e, h, c, i int32
	var f int64
	g = m.G0
	b = g - 32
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
	f = 32
	e = 12
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4630))<<(uint(f)%64) | base.I64_extend_i32_u(b+e)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4956))<<(uint(f)%64) | base.I64_extend_i32_u(b+4)
	h = m.G0
	c = h - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16778523
	i = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(i)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19767568
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + e
	Fn11141(m, c+20)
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
func Fn11622(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, b, c, o int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12725(m, e)
		a = m.M
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if f == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Fn12725(m, g)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if h == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		Fn12725(m, i)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if j == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
		Fn12725(m, k)
		a = m.M
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		Fn12725(m, n)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		*(*int32)(unsafe.Add(a, uint32(b))) = c + -1
		if c != 1 {
		} else {
			o = *(*int32)(unsafe.Add(a, uint32(l0)+64))
			Fn11034(m, b, o)
			a = m.M
		}
	}
	return
}
func Fn11684(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var f, b, a, c, d, g int32
	f = m.G0
	b = 16
	a = f - b
	m.G0 = a
	*(*int32)(unsafe.Add(e, uint32(a)+12)) = l0 + 2388
	c = 12
	d = 6
	g = Fn9307(m, l1, 19778542, c, 19777024, 4, l0, 4962, 19778554, 8, l0+2368, 4963, 19778356, d, l0+2384, 4964, 19778384, d, l0+1712, 4965, 19778390, 3, a+c, 4966)
	e = m.M
	m.G0 = a + b
	return g
}
func Fn11843(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, d, b, a, e, f, h int32
	g = m.G0
	d = 16
	b = g - d
	m.G0 = b
	a = *(*int32)(unsafe.Add(c, uint32(l0)))
	*(*int32)(unsafe.Add(c, uint32(b)+12)) = a + 36
	e = 8
	f = 5
	h = Fn9307(m, l1, 19777124, e, 20091197, 4, a+40, 4927, 19777132, f, a+e, 4928, 19777137, f, a+20, 4995, 19776460, 11, a+32, 4637, 19777142, 19, b+12, 4710)
	c = m.M
	m.G0 = b + d
	return h
}
func Fn11914(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, g, h, i, j, k, l, n, o, p, b, c int32
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch d {
	default:
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto d
	}
e:
	return
a:
	*(*uint8)(unsafe.Add(a, uint32(l0+b))) = uint8(c)
	goto e
d:
	k = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+7)))
	l = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+7)) = uint16(l)
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(k)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+5)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+3)) = uint16(p)
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(o)
	b = 6
	c = n
	goto a
c:
	h = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+5)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(i)
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(h)
	b = 6
	c = j
	goto a
b:
	e = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+3)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+3)) = uint8(f)
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+1)) = uint16(e)
	b = 4
	c = g
	goto a
}
func Fn12146(m *base.Module, l0 int32) int32 {
	var b, a int32
	switch l0 + -35 {
	case 0, 1, 3, 5, 6, 7, 8, 10, 11, 28, 56, 57, 58, 59, 88, 89, 90, 91:
		a = 1
	default:
		b = 0
		if 128 <= uint32(l0) {
			a = b
		} else {
			if uint32(l0+-48) < 10 {
				a = b
			} else {
				if uint32(l0+-65) < 26 {
					a = b
				} else {
					if uint32(l0+-97) < 26 {
						a = b
					} else {
						a = base.B2i32(l0&125 != 60)
					}
				}
			}
		}
	}
	return a
}
func Fn12222(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, b, e, d, h, t, i, f, j, c, k, u, v, g, l, n int32
	var o, p, q, w, r, x, y int32
	s = m.G0
	b = s - 16
	m.G0 = b
	e = l2 + l1
	if uint32(l2) <= uint32(e) {
		d = b + 4
		h = *(*int32)(unsafe.Add(a, uint32(l0)))
		t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		i = h << 1
		if uint32(e) < uint32(i) {
			f = i
		} else {
			f = e
		}
		j = 8
		if uint32(j) < uint32(f) {
			c = f
		} else {
			c = j
		}
		k = 0
		if k <= c {
			if h == 0 {
				v = Fn12721(m, c)
				a = m.M
				g = v
			} else {
				u = Fn12727(m, t, c)
				a = m.M
				g = u
			}
			if g != 0 {
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = g
				n = 0
			} else {
				l = 1
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
				n = l
			}
			o = n
			p = 8
			q = c
		} else {
			o = 1
			p = 4
			q = k
		}
		*(*int32)(unsafe.Add(a, uint32(d+p))) = q
		*(*int32)(unsafe.Add(a, uint32(d))) = o
		w = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if w != 1 {
			y = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(l0))) = c
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
			m.G0 = b + 16
			return
		}
		r = *(*int32)(unsafe.Add(a, uint32(b)+8))
		x = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if r == 0 {
			Fn8628(m)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			Fn8566(m, r, x)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		}
	} else {
		Fn8628(m)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	}
}
func Fn12226(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var D, a, n, i, o, p, E, q, r, F, f, G, g, H, s, h int32
	var I, j, d, t, u, v, w, k, x, y, z, l, A, B, J, e int32
	var C, K, L, N, O, c, P int32
	D = m.G0
	a = D - 1040
	m.G0 = a
	n = 1024
	base.MemoryFill(m, a, int32(0), n)
	i = Fn12457(m, l0)
	b = m.M
	o = Fn12684(m, i)
	b = m.M
	if uint32(o) < uint32(n) {
		goto c
	}
	p = 1023
	base.MemoryCopy(m, a, i, p)
	E = 0
	*(*uint8)(unsafe.Add(b, uint32(a+p))) = uint8(E)
	r = 68
d:
	if r < 0 {
		goto e
	}
	if a&3 == 0 {
		d = a
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if F != 0 {
		goto f
	}
	C = a - a
g:
	*(*int32)(unsafe.Add(b, uint32(a)+1028)) = C + 1
	*(*int32)(unsafe.Add(b, uint32(a)+1024)) = a
	*(*int64)(unsafe.Add(b, uint32(a)+1032)) = base.I64_extend_i32_u(int32(5030))<<32 | base.I64_extend_i32_u(a+1024)
	K = *(*int32)(unsafe.Add(b, uint32(l1)))
	L = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	N = Fn8793(m, K, L, 16780778, a+1032)
	b = m.M
	m.G0 = a + 1040
	return N
e:
	O = m.G0
	c = O - 32
	m.G0 = c
	*(*int32)(unsafe.Add(b, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(b, uint32(c)+12)) = 20105941
	P = 1
	*(*uint16)(unsafe.Add(b, uint32(c)+28)) = uint16(P)
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = 20105960
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = c + 12
	Fn11141(m, c+20)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = 0
	goto d
c:
	q = o + 1
	if q == 0 {
		goto i
	}
	base.MemoryCopy(m, a, i, q)
i:
	goto h
b:
	C = e - a
	goto g
a:
	t = d + -5
	u = d + -4
j:
	v = 4
	w = t + v
	k = u + v
	x = *(*int32)(unsafe.Add(b, uint32(k)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = k
		goto j
	}
	z = w
	l = k
k:
	A = 1
	B = z + A
	J = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if J != 0 {
		z = B
		l = l + A
		goto k
	}
	e = B
	goto b
f:
	f = a + 1
	if f&3 == 0 {
		d = f
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if G == 0 {
		e = f
		goto b
	}
	g = a + 2
	if g&3 == 0 {
		d = g
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if H == 0 {
		e = g
		goto b
	}
	s = 3
	h = a + s
	if h&s == 0 {
		d = h
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(b, uint32(h))))
	if I == 0 {
		e = h
		goto b
	}
	j = a + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	d = j
	goto a
}
func Fn12272(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var A, d, g, t, e, h, i, j, u, k, l, B, c, n, v, b int32
	var C, o, w, D, E, F, G, f, p, x, q, r, s, H, y, I int32
	var J int32
	var z int64
	A = m.G0
	d = A - 16
	m.G0 = d
	g = l2 + l1
	if uint32(l2) <= uint32(g) {
		goto e
	}
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = 4
	e = d + t
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if l4 == 1 {
		goto f
	}
	j = t
g:
	u = h << 1
	if uint32(g) < uint32(u) {
		goto h
	}
	k = g
i:
	if uint32(k) < uint32(j) {
		goto j
	}
	l = k
k:
	B = m.G0
	c = B - 16
	m.G0 = c
	n = 1
	v = 4
	z = base.I64_extend_i32_u(l4) * base.I64_extend_i32_u(l)
	if base.I32_wrap_i64(int64(uint64(z)>>32)) == 0 {
		goto l
	}
	q = 0
	r = n
	s = v
c:
	*(*int32)(unsafe.Add(a, uint32(e+s))) = q
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	m.G0 = c + 16
	H = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if H != 1 {
		goto m
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	I = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == 0 {
		goto n
	}
	Fn8566(m, y, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	j = 8
	goto g
h:
	k = u
	goto i
j:
	l = j
	goto k
l:
	b = base.I32_wrap_i64(z)
	if !(uint32(b) <= uint32(-2147483648-l3)) {
		q = 0
		r = n
		s = v
		goto c
	}
	if h == 0 {
		goto o
	}
	if uint32(l3) <= uint32(b) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	C = Fn12729(m, c+12, 4, b)
	a = m.M
	if C != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if o == 0 {
		goto a
	}
	w = l4 * h
	if w == 0 {
		goto q
	}
	base.MemoryCopy(m, o, i, w)
q:
	Fn12724(m, i)
	a = m.M
	p = o
d:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = p
	x = 0
r:
	q = b
	r = x
	s = 8
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l3
	x = n
	goto r
b:
	if f != 0 {
		p = f
		goto d
	}
	goto a
o:
	if b != 0 {
		goto s
	}
	p = l3
	goto d
p:
	D = Fn12727(m, i, b)
	a = m.M
	f = D
	goto b
s:
	if uint32(l3) <= uint32(b) {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	E = Fn12729(m, c+8, 4, b)
	a = m.M
	if E != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f = F
	goto b
t:
	G = Fn12721(m, b)
	a = m.M
	f = G
	goto b
m:
	J = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	m.G0 = d + 16
	return
n:
	Fn8628(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12384(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, d, f, g, e int32
	b = Fn12722(m, 40)
	a = m.M
	if b == 0 {
		e = 0
		goto a
	}
	c = Fn12722(m, 4096)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	if c != 0 {
		goto b
	}
	Fn12725(m, b)
	a = m.M
	return 0
a:
	return e
b:
	d = Fn12355(m, l0, c, 4096, 0, b+28)
	a = m.M
	if d != 0 {
		f = *(*int32)(unsafe.Add(a, uint32(b)+16))
		Fn12725(m, f)
		a = m.M
		Fn12725(m, b)
		a = m.M
		g = 0
		*(*int32)(unsafe.Add(a, _consts[94])) = d
		return g
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 17592186044416
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	e = b
	goto a
}
func Fn12419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, g, R, S, T, d, r, s, U, t, u, h, V, v, i, e int32
	var W, w, x, j, X, k, Y, Z, y, z, l, aa, ab, n, A, ac int32
	var B, ad, o, ae, af, p, ag, C, D, ah, b, E, ai, aj, c, F int32
	var G, H, I, J, K, ak, f, L int32
	var q, N, O, P int64
	_, _, _, _, _, _ = R, S, V, Y, ab, ah
	Q = m.G0
	g = Q - 16
	m.G0 = g
	R = 20541020
	S = 20541024
	T = m.G0
	d = T - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch r + -46 {
	case 0:
		goto g
	case 1:
		n = l0
		goto a
	default:
	}
	if r != 0 {
		h = l0
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	if u != 0 {
		n = u
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	b = -1
b:
	m.G0 = d + 16
	E = -1
	if b != E {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	L = E
j:
	m.G0 = g + 16
	return L
k:
	ac = *(*int32)(unsafe.Add(a, _consts[183]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = Fn12684(m, B)
	a = m.M
	o = ad + 1
	if uint32(ac) < uint32(o) {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, _consts[184]))
	C = B
	D = ae
m:
	ah = Fn12680(m, D, C)
	a = m.M
	b = A
	goto b
a:
	A = Fn12442(m, n, g+12, d+12)
	a = m.M
	if A != -1 {
		goto k
	}
	b = -1
	goto b
d:
	V = 0
	v = *(*int32)(unsafe.Add(a, _consts[185]))
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	e = Fn12684(m, i)
	a = m.M
	W = Fn12684(m, h)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i+e+-1))))
	x = base.B2i32(w != 47)
	j = e + W + x + 1
	X = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(j) <= uint32(X) {
		y = v
		z = i
		goto n
	}
	k = Fn12727(m, v, j)
	a = m.M
	if k == 0 {
		goto h
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = j
	*(*int32)(unsafe.Add(a, _consts[185])) = k
	Z = *(*int32)(unsafe.Add(a, _consts[139]))
	y = k
	z = Z
n:
	l = Fn12680(m, y, z)
	a = m.M
	if w == 47 {
		goto o
	}
	aa = 47
	*(*uint16)(unsafe.Add(a, uint32(l+e))) = uint16(aa)
o:
	ab = Fn12680(m, l+e+x, h)
	a = m.M
	n = l
	goto a
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if s == 0 {
		goto e
	}
	if s == 47 {
		goto p
	}
	t = 0
q:
	h = l0 + t
	goto d
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if U == 0 {
		goto e
	}
	t = 2
	goto q
l:
	af = *(*int32)(unsafe.Add(a, _consts[184]))
	p = Fn12727(m, af, o)
	a = m.M
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		b = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = o
	*(*int32)(unsafe.Add(a, _consts[184])) = p
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = ag
	D = p
	goto m
i:
	ai = *(*int32)(unsafe.Add(a, _consts[184]))
	aj = m.G0
	c = aj - 32
	m.G0 = c
	F = int32(uint32(l1)>>25) & 15
	if 10 < uint32(F) {
		goto r
	}
	G = int32(1) << (uint(F) % 32)
	if G&1284 != 0 {
		goto s
	}
	if G&18 != 0 {
		O = -4211012
		goto f
	}
r:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
	f = -1
c:
	m.G0 = c + 32
	L = f
	goto j
f:
	H = Fn12345(m, b, c+8)
	a = m.M
	if H == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = H
	f = -1
	goto c
s:
	if l1&67108864 != 0 {
		goto u
	}
	q = -4211012
v:
	if l1&268435456 != 0 {
		goto w
	}
	N = q
x:
	O = N
	goto f
u:
	q = -4194626
	goto v
w:
	N = q | 4194625
	goto x
t:
	I = -1
	J = 4095
	P = *(*int64)(unsafe.Add(a, uint32(c)+24))
	K = Fn12364(m, b, int32(uint32(l1^I)>>24)&1, ai, int32(uint32(l1)>>12)&J, P&O, P, l1&J, c+4)
	a = m.M
	if K != 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = K
		f = I
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = ak
	goto c
}
func Fn12420(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, g, R, S, T, d, r, s, U, t, u, h, V, v, i, e int32
	var W, w, x, j, X, k, Y, Z, y, z, l, aa, ab, n, A, ac int32
	var B, ad, o, ae, af, p, ag, C, D, ah, b, E, ai, aj, c, F int32
	var G, H, I, J, K, ak, f, L int32
	var q, N, O, P int64
	_, _, _, _, _, _ = R, S, V, Y, ab, ah
	Q = m.G0
	g = Q - 16
	m.G0 = g
	R = 20541020
	S = 20541024
	T = m.G0
	d = T - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch r + -46 {
	case 0:
		goto g
	case 1:
		n = l0
		goto a
	default:
	}
	if r != 0 {
		h = l0
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	if u != 0 {
		n = u
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	b = -1
b:
	m.G0 = d + 16
	E = -1
	if b != E {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	L = E
j:
	m.G0 = g + 16
	return L
k:
	ac = *(*int32)(unsafe.Add(a, _consts[183]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = Fn12684(m, B)
	a = m.M
	o = ad + 1
	if uint32(ac) < uint32(o) {
		goto l
	}
	ae = *(*int32)(unsafe.Add(a, _consts[184]))
	C = B
	D = ae
m:
	ah = Fn12680(m, D, C)
	a = m.M
	b = A
	goto b
a:
	A = Fn12442(m, n, g+12, d+12)
	a = m.M
	if A != -1 {
		goto k
	}
	b = -1
	goto b
d:
	V = 0
	v = *(*int32)(unsafe.Add(a, _consts[185]))
	i = *(*int32)(unsafe.Add(a, _consts[139]))
	e = Fn12684(m, i)
	a = m.M
	W = Fn12684(m, h)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(i+e+-1))))
	x = base.B2i32(w != 47)
	j = e + W + x + 1
	X = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(j) <= uint32(X) {
		y = v
		z = i
		goto n
	}
	k = Fn12727(m, v, j)
	a = m.M
	if k == 0 {
		goto h
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = j
	*(*int32)(unsafe.Add(a, _consts[185])) = k
	Z = *(*int32)(unsafe.Add(a, _consts[139]))
	y = k
	z = Z
n:
	l = Fn12680(m, y, z)
	a = m.M
	if w == 47 {
		goto o
	}
	aa = 47
	*(*uint16)(unsafe.Add(a, uint32(l+e))) = uint16(aa)
o:
	ab = Fn12680(m, l+e+x, h)
	a = m.M
	n = l
	goto a
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if s == 0 {
		goto e
	}
	if s == 47 {
		goto p
	}
	t = 0
q:
	h = l0 + t
	goto d
p:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if U == 0 {
		goto e
	}
	t = 2
	goto q
l:
	af = *(*int32)(unsafe.Add(a, _consts[184]))
	p = Fn12727(m, af, o)
	a = m.M
	if p == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		b = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = o
	*(*int32)(unsafe.Add(a, _consts[184])) = p
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = ag
	D = p
	goto m
i:
	ai = *(*int32)(unsafe.Add(a, _consts[184]))
	aj = m.G0
	c = aj - 32
	m.G0 = c
	F = int32(uint32(l1)>>25) & 15
	if 10 < uint32(F) {
		goto r
	}
	G = int32(1) << (uint(F) % 32)
	if G&1284 != 0 {
		goto s
	}
	if G&18 != 0 {
		O = -4211012
		goto f
	}
r:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
	f = -1
c:
	m.G0 = c + 32
	L = f
	goto j
f:
	H = Fn12345(m, b, c+8)
	a = m.M
	if H == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = H
	f = -1
	goto c
s:
	if l1&67108864 != 0 {
		goto u
	}
	q = -4211012
v:
	if l1&268435456 != 0 {
		goto w
	}
	N = q
x:
	O = N
	goto f
u:
	q = -4194626
	goto v
w:
	N = q | 4194625
	goto x
t:
	I = -1
	J = 4095
	P = *(*int64)(unsafe.Add(a, uint32(c)+24))
	K = Fn12364(m, b, int32(uint32(l1^I)>>24)&1, ai, int32(uint32(l1)>>12)&J, P&O, P, l1&J, c+4)
	a = m.M
	if K != 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = K
		f = I
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = ak
	goto c
}
func Fn12421(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, f, N, O, P, d, r, s, Q, t, u, g, R, v, h, e int32
	var S, w, x, i, T, j, U, V, y, z, k, W, X, l, A, Y int32
	var B, Z, n, aa, ab, o, ac, C, D, ad, b, E, ae, af, c, F int32
	var p, G, ag, q, H int32
	var I, J, K, ah int64
	_, _, _, _, _, _ = N, O, R, U, X, ad
	L = m.G0
	f = L - 16
	m.G0 = f
	N = 20541020
	O = 20541024
	P = m.G0
	d = P - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch r + -46 {
	case 0:
		goto g
	case 1:
		l = l0
		goto a
	default:
	}
	if r != 0 {
		g = l0
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	if u != 0 {
		l = u
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	b = -1
b:
	m.G0 = d + 16
	E = -1
	if b != E {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	H = E
j:
	m.G0 = f + 16
	return H
k:
	Y = *(*int32)(unsafe.Add(a, _consts[183]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = Fn12684(m, B)
	a = m.M
	n = Z + 1
	if uint32(Y) < uint32(n) {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, _consts[184]))
	C = B
	D = aa
m:
	ad = Fn12680(m, D, C)
	a = m.M
	b = A
	goto b
a:
	A = Fn12442(m, l, f+12, d+12)
	a = m.M
	if A != -1 {
		goto k
	}
	b = -1
	goto b
d:
	R = 0
	v = *(*int32)(unsafe.Add(a, _consts[185]))
	h = *(*int32)(unsafe.Add(a, _consts[139]))
	e = Fn12684(m, h)
	a = m.M
	S = Fn12684(m, g)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+-1))))
	x = base.B2i32(w != 47)
	i = e + S + x + 1
	T = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(i) <= uint32(T) {
		y = v
		z = h
		goto n
	}
	j = Fn12727(m, v, i)
	a = m.M
	if j == 0 {
		goto h
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = i
	*(*int32)(unsafe.Add(a, _consts[185])) = j
	V = *(*int32)(unsafe.Add(a, _consts[139]))
	y = j
	z = V
n:
	k = Fn12680(m, y, z)
	a = m.M
	if w == 47 {
		goto o
	}
	W = 47
	*(*uint16)(unsafe.Add(a, uint32(k+e))) = uint16(W)
o:
	X = Fn12680(m, k+e+x, g)
	a = m.M
	l = k
	goto a
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if s == 0 {
		goto e
	}
	if s == 47 {
		goto p
	}
	t = 0
q:
	g = l0 + t
	goto d
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if Q == 0 {
		goto e
	}
	t = 2
	goto q
l:
	ab = *(*int32)(unsafe.Add(a, _consts[184]))
	o = Fn12727(m, ab, n)
	a = m.M
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		b = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = n
	*(*int32)(unsafe.Add(a, _consts[184])) = o
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = ac
	D = o
	goto m
i:
	ae = *(*int32)(unsafe.Add(a, _consts[184]))
	af = m.G0
	c = af - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto r
	}
	F = Fn12361(m, b, 1, ae, c+32)
	a = m.M
	if F == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = F
c:
	q = -1
f:
	m.G0 = c + 96
	H = q
	goto j
r:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
	goto c
s:
	p = 0
	if l1 == p {
		q = p
		goto f
	}
	G = Fn12345(m, b, c+8)
	a = m.M
	if G != 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = G
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ag == 3 {
		goto t
	}
	I = 2
u:
	if uint32(l1) < 4 {
		goto v
	}
	J = I
w:
	K = J | base.I64_extend_i32_u(l1<<5&64)
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if K&ah == K {
		q = p
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 2
	goto c
t:
	I = 16384
	goto u
v:
	J = 0
	goto w
}
func Fn12422(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var G, f, H, I, J, b, p, q, K, r, s, g, L, t, h, d int32
	var N, u, v, i, O, j, P, Q, w, x, k, R, S, l, y, T int32
	var z, U, n, V, W, o, X, A, B, Y, c, C, Z, aa, ab, e int32
	var D, ac, E, F int32
	_, _, _, _, _, _ = H, I, L, P, S, Y
	G = m.G0
	f = G - 16
	m.G0 = f
	H = 20541020
	I = 20541024
	J = m.G0
	b = J - 16
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch p + -46 {
	case 0:
		goto e
	case 1:
		l = l0
		goto a
	default:
	}
	if p != 0 {
		g = l0
		goto c
	}
d:
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	if s != 0 {
		l = s
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	c = -1
b:
	m.G0 = b + 16
	C = -1
	if c != C {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	F = C
h:
	m.G0 = f + 16
	return F
i:
	T = *(*int32)(unsafe.Add(a, _consts[183]))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = Fn12684(m, z)
	a = m.M
	n = U + 1
	if uint32(T) < uint32(n) {
		goto j
	}
	V = *(*int32)(unsafe.Add(a, _consts[184]))
	A = z
	B = V
k:
	Y = Fn12680(m, B, A)
	a = m.M
	c = y
	goto b
a:
	y = Fn12442(m, l, f+12, b+12)
	a = m.M
	if y != -1 {
		goto i
	}
	c = -1
	goto b
c:
	L = 0
	t = *(*int32)(unsafe.Add(a, _consts[185]))
	h = *(*int32)(unsafe.Add(a, _consts[139]))
	d = Fn12684(m, h)
	a = m.M
	N = Fn12684(m, g)
	a = m.M
	u = int32(*(*uint8)(unsafe.Add(a, uint32(h+d+-1))))
	v = base.B2i32(u != 47)
	i = d + N + v + 1
	O = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(i) <= uint32(O) {
		w = t
		x = h
		goto l
	}
	j = Fn12727(m, t, i)
	a = m.M
	if j == 0 {
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = i
	*(*int32)(unsafe.Add(a, _consts[185])) = j
	Q = *(*int32)(unsafe.Add(a, _consts[139]))
	w = j
	x = Q
l:
	k = Fn12680(m, w, x)
	a = m.M
	if u == 47 {
		goto m
	}
	R = 47
	*(*uint16)(unsafe.Add(a, uint32(k+d))) = uint16(R)
m:
	S = Fn12680(m, k+d+v, g)
	a = m.M
	l = k
	goto a
e:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if q == 0 {
		goto d
	}
	if q == 47 {
		goto n
	}
	r = 0
o:
	g = l0 + r
	goto c
n:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if K == 0 {
		goto d
	}
	r = 2
	goto o
j:
	W = *(*int32)(unsafe.Add(a, _consts[184]))
	o = Fn12727(m, W, n)
	a = m.M
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = n
	*(*int32)(unsafe.Add(a, _consts[184])) = o
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = X
	B = o
	goto k
g:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[184]))
	ab = m.G0
	e = ab - 16
	m.G0 = e
	D = Fn12365(m, c, aa, l1, l2, e+12)
	a = m.M
	if D == Z {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = D
	E = -1
q:
	m.G0 = e + 16
	F = E
	goto h
p:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = ac
	goto q
}
func Fn12423(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, i, S, T, U, e, t, u, V, v, w, j, W, x, k, h int32
	var X, y, z, l, Y, n, Z, aa, A, B, o, ab, ac, p, C, ad int32
	var D, ae, q, af, ag, r, ah, E, F, ai, f, G, aj, ak, al, b int32
	var H, g, am, I, an, s, J int32
	var c, ao, ap, aq, ar, K, d, L, N, O, P, Q, as, at, au int64
	_, _, _, _, _, _ = S, T, W, Z, ac, ai
	R = m.G0
	i = R - 16
	m.G0 = i
	S = 20541020
	T = 20541024
	U = m.G0
	e = U - 16
	m.G0 = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch t + -46 {
	case 0:
		goto f
	case 1:
		p = l0
		goto a
	default:
	}
	if t != 0 {
		j = l0
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	if w != 0 {
		p = w
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	f = -1
b:
	m.G0 = e + 16
	G = -1
	if f != G {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	J = G
i:
	m.G0 = i + 16
	return J
j:
	ad = *(*int32)(unsafe.Add(a, _consts[183]))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	ae = Fn12684(m, D)
	a = m.M
	q = ae + 1
	if uint32(ad) < uint32(q) {
		goto k
	}
	af = *(*int32)(unsafe.Add(a, _consts[184]))
	E = D
	F = af
l:
	ai = Fn12680(m, F, E)
	a = m.M
	f = C
	goto b
a:
	C = Fn12442(m, p, i+12, e+12)
	a = m.M
	if C != -1 {
		goto j
	}
	f = -1
	goto b
c:
	W = 0
	x = *(*int32)(unsafe.Add(a, _consts[185]))
	k = *(*int32)(unsafe.Add(a, _consts[139]))
	h = Fn12684(m, k)
	a = m.M
	X = Fn12684(m, j)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k+h+-1))))
	z = base.B2i32(y != 47)
	l = h + X + z + 1
	Y = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(l) <= uint32(Y) {
		A = x
		B = k
		goto m
	}
	n = Fn12727(m, x, l)
	a = m.M
	if n == 0 {
		goto g
	}
	Z = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = l
	*(*int32)(unsafe.Add(a, _consts[185])) = n
	aa = *(*int32)(unsafe.Add(a, _consts[139]))
	A = n
	B = aa
m:
	o = Fn12680(m, A, B)
	a = m.M
	if y == 47 {
		goto n
	}
	ab = 47
	*(*uint16)(unsafe.Add(a, uint32(o+h))) = uint16(ab)
n:
	ac = Fn12680(m, o+h+z, j)
	a = m.M
	p = o
	goto a
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if u == 0 {
		goto d
	}
	if u == 47 {
		goto o
	}
	v = 0
p:
	j = l0 + v
	goto c
o:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if V == 0 {
		goto d
	}
	v = 2
	goto p
k:
	ag = *(*int32)(unsafe.Add(a, _consts[184]))
	r = Fn12727(m, ag, q)
	a = m.M
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = q
	*(*int32)(unsafe.Add(a, _consts[184])) = r
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = ah
	F = r
	goto l
h:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[184]))
	al = m.G0
	b = al - 64
	m.G0 = b
	H = Fn12361(m, f, 1, ak, b)
	a = m.M
	if H == aj {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = H
	s = -1
e:
	m.G0 = b + 64
	J = s
	goto i
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aq
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
	ar = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = g
	K = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 1000000000
	L = base.I64_div_u_s(K, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+48))
	O = base.I64_div_u_s(N, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+40))
	Q = base.I64_div_u_s(P, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = Q
	as = P - Q*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(as)
	at = N - O*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(at)
	au = K - L*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(au)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	I = (am + -2) & 255
	if 5 < uint32(I) {
		s = g
		goto e
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(I<<1)+uint32(_consts[187]))))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = an
	s = g
	goto e
}
func Fn12424(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, i, T, U, V, e, t, u, W, v, w, j, X, x, k, h int32
	var Y, y, z, l, Z, n, aa, ab, A, B, o, ac, ad, p, C, ae int32
	var D, af, q, ag, ah, r, ai, E, F, aj, f, G, H, ak, al, b int32
	var I, g, am, J, an, s, K int32
	var c, ao, ap, aq, ar, L, d, N, O, P, Q, R, as, at, au int64
	_, _, _, _, _, _ = T, U, X, aa, ad, aj
	S = m.G0
	i = S - 16
	m.G0 = i
	T = 20541020
	U = 20541024
	V = m.G0
	e = V - 16
	m.G0 = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch t + -46 {
	case 0:
		goto f
	case 1:
		p = l0
		goto a
	default:
	}
	if t != 0 {
		j = l0
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	if w != 0 {
		p = w
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	f = -1
b:
	m.G0 = e + 16
	G = -1
	if f != G {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	K = G
i:
	m.G0 = i + 16
	return K
j:
	ae = *(*int32)(unsafe.Add(a, _consts[183]))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = Fn12684(m, D)
	a = m.M
	q = af + 1
	if uint32(ae) < uint32(q) {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[184]))
	E = D
	F = ag
l:
	aj = Fn12680(m, F, E)
	a = m.M
	f = C
	goto b
a:
	C = Fn12442(m, p, i+12, e+12)
	a = m.M
	if C != -1 {
		goto j
	}
	f = -1
	goto b
c:
	X = 0
	x = *(*int32)(unsafe.Add(a, _consts[185]))
	k = *(*int32)(unsafe.Add(a, _consts[139]))
	h = Fn12684(m, k)
	a = m.M
	Y = Fn12684(m, j)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k+h+-1))))
	z = base.B2i32(y != 47)
	l = h + Y + z + 1
	Z = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(l) <= uint32(Z) {
		A = x
		B = k
		goto m
	}
	n = Fn12727(m, x, l)
	a = m.M
	if n == 0 {
		goto g
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = l
	*(*int32)(unsafe.Add(a, _consts[185])) = n
	ab = *(*int32)(unsafe.Add(a, _consts[139]))
	A = n
	B = ab
m:
	o = Fn12680(m, A, B)
	a = m.M
	if y == 47 {
		goto n
	}
	ac = 47
	*(*uint16)(unsafe.Add(a, uint32(o+h))) = uint16(ac)
n:
	ad = Fn12680(m, o+h+z, j)
	a = m.M
	p = o
	goto a
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if u == 0 {
		goto d
	}
	if u == 47 {
		goto o
	}
	v = 0
p:
	j = l0 + v
	goto c
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if W == 0 {
		goto d
	}
	v = 2
	goto p
k:
	ah = *(*int32)(unsafe.Add(a, _consts[184]))
	r = Fn12727(m, ah, q)
	a = m.M
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = q
	*(*int32)(unsafe.Add(a, _consts[184])) = r
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = ai
	F = r
	goto l
h:
	H = 0
	ak = *(*int32)(unsafe.Add(a, _consts[184]))
	al = m.G0
	b = al - 64
	m.G0 = b
	I = Fn12361(m, f, H, ak, b)
	a = m.M
	if I == H {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = I
	s = -1
e:
	m.G0 = b + 64
	K = s
	goto i
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	ao = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = aq
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
	ar = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = g
	L = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 1000000000
	N = base.I64_div_u_s(L, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	P = base.I64_div_u_s(O, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	R = base.I64_div_u_s(Q, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = R
	as = Q - R*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(as)
	at = O - P*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(at)
	au = L - N*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(au)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	J = (am + -2) & 255
	if 5 < uint32(J) {
		s = g
		goto e
	}
	an = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[187]))))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = an
	s = g
	goto e
}
func Fn12425(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, e, G, H, I, b, o, p, J, q, r, f, K, s, g, d int32
	var L, t, u, h, N, i, O, P, v, w, j, Q, R, k, x, S int32
	var y, T, l, U, V, n, W, z, A, X, c, B, Y, C, D, E int32
	_, _, _, _, _, _ = G, H, K, O, R, X
	F = m.G0
	e = F - 16
	m.G0 = e
	G = 20541020
	H = 20541024
	I = m.G0
	b = I - 16
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch o + -46 {
	case 0:
		goto e
	case 1:
		k = l0
		goto a
	default:
	}
	if o != 0 {
		f = l0
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	if r != 0 {
		k = r
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	c = -1
b:
	m.G0 = b + 16
	B = -1
	if c != B {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	E = B
h:
	m.G0 = e + 16
	return E
i:
	S = *(*int32)(unsafe.Add(a, _consts[183]))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn12684(m, y)
	a = m.M
	l = T + 1
	if uint32(S) < uint32(l) {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[184]))
	z = y
	A = U
k:
	X = Fn12680(m, A, z)
	a = m.M
	c = x
	goto b
a:
	x = Fn12442(m, k, e+12, b+12)
	a = m.M
	if x != -1 {
		goto i
	}
	c = -1
	goto b
c:
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[185]))
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	d = Fn12684(m, g)
	a = m.M
	L = Fn12684(m, f)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+d+-1))))
	u = base.B2i32(t != 47)
	h = d + L + u + 1
	N = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(h) <= uint32(N) {
		v = s
		w = g
		goto l
	}
	i = Fn12727(m, s, h)
	a = m.M
	if i == 0 {
		goto f
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = h
	*(*int32)(unsafe.Add(a, _consts[185])) = i
	P = *(*int32)(unsafe.Add(a, _consts[139]))
	v = i
	w = P
l:
	j = Fn12680(m, v, w)
	a = m.M
	if t == 47 {
		goto m
	}
	Q = 47
	*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(Q)
m:
	R = Fn12680(m, j+d+u, f)
	a = m.M
	k = j
	goto a
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if p == 0 {
		goto d
	}
	if p == 47 {
		goto n
	}
	q = 0
o:
	f = l0 + q
	goto c
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if J == 0 {
		goto d
	}
	q = 2
	goto o
j:
	V = *(*int32)(unsafe.Add(a, _consts[184]))
	n = Fn12727(m, V, l)
	a = m.M
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = W
	A = n
	goto k
g:
	Y = *(*int32)(unsafe.Add(a, _consts[184]))
	C = Fn12369(m, c, Y)
	a = m.M
	if C != 0 {
		goto p
	}
	D = 0
q:
	E = D
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[94])) = C
	D = -1
	goto q
}
func Fn12426(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, e, G, H, I, b, o, p, J, q, r, f, K, s, g, d int32
	var L, t, u, h, N, i, O, P, v, w, j, Q, R, k, x, S int32
	var y, T, l, U, V, n, W, z, A, X, c, B, Y, C, D, E int32
	_, _, _, _, _, _ = G, H, K, O, R, X
	F = m.G0
	e = F - 16
	m.G0 = e
	G = 20541020
	H = 20541024
	I = m.G0
	b = I - 16
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch o + -46 {
	case 0:
		goto e
	case 1:
		k = l0
		goto a
	default:
	}
	if o != 0 {
		f = l0
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	if r != 0 {
		k = r
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	c = -1
b:
	m.G0 = b + 16
	B = -1
	if c != B {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	E = B
h:
	m.G0 = e + 16
	return E
i:
	S = *(*int32)(unsafe.Add(a, _consts[183]))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn12684(m, y)
	a = m.M
	l = T + 1
	if uint32(S) < uint32(l) {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[184]))
	z = y
	A = U
k:
	X = Fn12680(m, A, z)
	a = m.M
	c = x
	goto b
a:
	x = Fn12442(m, k, e+12, b+12)
	a = m.M
	if x != -1 {
		goto i
	}
	c = -1
	goto b
c:
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[185]))
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	d = Fn12684(m, g)
	a = m.M
	L = Fn12684(m, f)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+d+-1))))
	u = base.B2i32(t != 47)
	h = d + L + u + 1
	N = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(h) <= uint32(N) {
		v = s
		w = g
		goto l
	}
	i = Fn12727(m, s, h)
	a = m.M
	if i == 0 {
		goto f
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = h
	*(*int32)(unsafe.Add(a, _consts[185])) = i
	P = *(*int32)(unsafe.Add(a, _consts[139]))
	v = i
	w = P
l:
	j = Fn12680(m, v, w)
	a = m.M
	if t == 47 {
		goto m
	}
	Q = 47
	*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(Q)
m:
	R = Fn12680(m, j+d+u, f)
	a = m.M
	k = j
	goto a
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if p == 0 {
		goto d
	}
	if p == 47 {
		goto n
	}
	q = 0
o:
	f = l0 + q
	goto c
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if J == 0 {
		goto d
	}
	q = 2
	goto o
j:
	V = *(*int32)(unsafe.Add(a, _consts[184]))
	n = Fn12727(m, V, l)
	a = m.M
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = W
	A = n
	goto k
g:
	Y = *(*int32)(unsafe.Add(a, _consts[184]))
	C = Fn12366(m, c, Y)
	a = m.M
	if C != 0 {
		goto p
	}
	D = 0
q:
	E = D
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[94])) = C
	D = -1
	goto q
}
func Fn12427(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, e, G, H, I, b, o, p, J, q, r, f, K, s, g, d int32
	var L, t, u, h, N, i, O, P, v, w, j, Q, R, k, x, S int32
	var y, T, l, U, V, n, W, z, A, X, c, B, Y, C, D, E int32
	_, _, _, _, _, _ = G, H, K, O, R, X
	F = m.G0
	e = F - 16
	m.G0 = e
	G = 20541020
	H = 20541024
	I = m.G0
	b = I - 16
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch o + -46 {
	case 0:
		goto e
	case 1:
		k = l0
		goto a
	default:
	}
	if o != 0 {
		f = l0
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	if r != 0 {
		k = r
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	c = -1
b:
	m.G0 = b + 16
	B = -1
	if c != B {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	E = B
h:
	m.G0 = e + 16
	return E
i:
	S = *(*int32)(unsafe.Add(a, _consts[183]))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn12684(m, y)
	a = m.M
	l = T + 1
	if uint32(S) < uint32(l) {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[184]))
	z = y
	A = U
k:
	X = Fn12680(m, A, z)
	a = m.M
	c = x
	goto b
a:
	x = Fn12442(m, k, e+12, b+12)
	a = m.M
	if x != -1 {
		goto i
	}
	c = -1
	goto b
c:
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[185]))
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	d = Fn12684(m, g)
	a = m.M
	L = Fn12684(m, f)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+d+-1))))
	u = base.B2i32(t != 47)
	h = d + L + u + 1
	N = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(h) <= uint32(N) {
		v = s
		w = g
		goto l
	}
	i = Fn12727(m, s, h)
	a = m.M
	if i == 0 {
		goto f
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = h
	*(*int32)(unsafe.Add(a, _consts[185])) = i
	P = *(*int32)(unsafe.Add(a, _consts[139]))
	v = i
	w = P
l:
	j = Fn12680(m, v, w)
	a = m.M
	if t == 47 {
		goto m
	}
	Q = 47
	*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(Q)
m:
	R = Fn12680(m, j+d+u, f)
	a = m.M
	k = j
	goto a
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if p == 0 {
		goto d
	}
	if p == 47 {
		goto n
	}
	q = 0
o:
	f = l0 + q
	goto c
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if J == 0 {
		goto d
	}
	q = 2
	goto o
j:
	V = *(*int32)(unsafe.Add(a, _consts[184]))
	n = Fn12727(m, V, l)
	a = m.M
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = W
	A = n
	goto k
g:
	Y = *(*int32)(unsafe.Add(a, _consts[184]))
	C = Fn12360(m, c, Y)
	a = m.M
	if C != 0 {
		goto p
	}
	D = 0
q:
	E = D
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[94])) = C
	D = -1
	goto q
}
func Fn12428(m *base.Module, l0 int32) int32 {
	a := m.M
	var F, e, G, H, I, b, q, r, J, s, t, f, K, u, g, d int32
	var L, v, w, h, N, i, O, P, x, y, j, Q, R, k, z, S int32
	var A, T, l, U, V, n, W, B, C, X, c, Y, Z, aa, o, D int32
	var ab, p, E int32
	_, _, _, _, _, _, _ = G, H, K, O, R, X, ab
	F = m.G0
	e = F - 16
	m.G0 = e
	G = 20541020
	H = 20541024
	I = m.G0
	b = I - 16
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch q + -46 {
	case 0:
		goto f
	case 1:
		k = l0
		goto a
	default:
	}
	if q != 0 {
		f = l0
		goto c
	}
d:
	t = *(*int32)(unsafe.Add(a, _consts[139]))
	if t != 0 {
		k = t
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	c = -1
b:
	m.G0 = b + 16
	if c != -1 {
		goto h
	}
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	E = Y
i:
	m.G0 = e + 16
	return E
j:
	S = *(*int32)(unsafe.Add(a, _consts[183]))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn12684(m, A)
	a = m.M
	l = T + 1
	if uint32(S) < uint32(l) {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, _consts[184]))
	B = A
	C = U
l:
	X = Fn12680(m, C, B)
	a = m.M
	c = z
	goto b
a:
	z = Fn12442(m, k, e+12, b+12)
	a = m.M
	if z != -1 {
		goto j
	}
	c = -1
	goto b
c:
	K = 0
	u = *(*int32)(unsafe.Add(a, _consts[185]))
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	d = Fn12684(m, g)
	a = m.M
	L = Fn12684(m, f)
	a = m.M
	v = int32(*(*uint8)(unsafe.Add(a, uint32(g+d+-1))))
	w = base.B2i32(v != 47)
	h = d + L + w + 1
	N = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(h) <= uint32(N) {
		x = u
		y = g
		goto m
	}
	i = Fn12727(m, u, h)
	a = m.M
	if i == 0 {
		goto g
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = h
	*(*int32)(unsafe.Add(a, _consts[185])) = i
	P = *(*int32)(unsafe.Add(a, _consts[139]))
	x = i
	y = P
m:
	j = Fn12680(m, x, y)
	a = m.M
	if v == 47 {
		goto n
	}
	Q = 47
	*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(Q)
n:
	R = Fn12680(m, j+d+w, f)
	a = m.M
	k = j
	goto a
f:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if r == 0 {
		goto d
	}
	if r == 47 {
		goto o
	}
	s = 0
p:
	f = l0 + s
	goto c
o:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if J == 0 {
		goto d
	}
	s = 2
	goto p
k:
	V = *(*int32)(unsafe.Add(a, _consts[184]))
	n = Fn12727(m, V, l)
	a = m.M
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = W
	C = n
	goto l
h:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[184]))
	o = Fn12380(m, c, aa, 67117060)
	a = m.M
	if o == -1 {
		p = Z
		goto e
	}
	D = Fn12384(m, o)
	a = m.M
	if D != 0 {
		p = D
		goto e
	}
	ab = Fn12337(m, o)
	a = m.M
	p = 0
e:
	E = p
	goto i
}
func Fn12429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, e, G, H, I, b, o, p, J, q, r, f, K, s, g, d int32
	var L, t, u, h, N, i, O, P, v, w, j, Q, R, k, x, S int32
	var y, T, l, U, V, n, W, z, A, X, c, B, Y, C, D, E int32
	_, _, _, _, _, _ = G, H, K, O, R, X
	F = m.G0
	e = F - 16
	m.G0 = e
	G = 20541020
	H = 20541024
	I = m.G0
	b = I - 16
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch o + -46 {
	case 0:
		goto e
	case 1:
		k = l1
		goto a
	default:
	}
	if o != 0 {
		f = l1
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	if r != 0 {
		k = r
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	c = -1
b:
	m.G0 = b + 16
	B = -1
	if c != B {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	E = B
h:
	m.G0 = e + 16
	return E
i:
	S = *(*int32)(unsafe.Add(a, _consts[183]))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn12684(m, y)
	a = m.M
	l = T + 1
	if uint32(S) < uint32(l) {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[184]))
	z = y
	A = U
k:
	X = Fn12680(m, A, z)
	a = m.M
	c = x
	goto b
a:
	x = Fn12442(m, k, e+12, b+12)
	a = m.M
	if x != -1 {
		goto i
	}
	c = -1
	goto b
c:
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[185]))
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	d = Fn12684(m, g)
	a = m.M
	L = Fn12684(m, f)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+d+-1))))
	u = base.B2i32(t != 47)
	h = d + L + u + 1
	N = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(h) <= uint32(N) {
		v = s
		w = g
		goto l
	}
	i = Fn12727(m, s, h)
	a = m.M
	if i == 0 {
		goto f
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = h
	*(*int32)(unsafe.Add(a, _consts[185])) = i
	P = *(*int32)(unsafe.Add(a, _consts[139]))
	v = i
	w = P
l:
	j = Fn12680(m, v, w)
	a = m.M
	if t == 47 {
		goto m
	}
	Q = 47
	*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(Q)
m:
	R = Fn12680(m, j+d+u, f)
	a = m.M
	k = j
	goto a
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if p == 0 {
		goto d
	}
	if p == 47 {
		goto n
	}
	q = 0
o:
	f = l1 + q
	goto c
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+2)))
	if J == 0 {
		goto d
	}
	q = 2
	goto o
j:
	V = *(*int32)(unsafe.Add(a, _consts[184]))
	n = Fn12727(m, V, l)
	a = m.M
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = W
	A = n
	goto k
g:
	Y = *(*int32)(unsafe.Add(a, _consts[184]))
	C = Fn12368(m, l0, c, Y)
	a = m.M
	if C != 0 {
		goto p
	}
	D = 0
q:
	E = D
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[94])) = C
	D = -1
	goto q
}
func Fn12432(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, f, N, O, P, d, r, s, Q, t, u, g, R, v, h, e int32
	var S, w, x, i, T, j, U, V, y, z, k, W, X, l, A, Y int32
	var B, Z, n, aa, ab, o, ac, C, D, ad, b, E, ae, af, c, F int32
	var p, G, ag, q, H int32
	var I, J, K, ah int64
	_, _, _, _, _, _ = N, O, R, U, X, ad
	L = m.G0
	f = L - 16
	m.G0 = f
	N = 20541020
	O = 20541024
	P = m.G0
	d = P - 16
	m.G0 = d
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch r + -46 {
	case 0:
		goto g
	case 1:
		l = l0
		goto a
	default:
	}
	if r != 0 {
		g = l0
		goto d
	}
e:
	u = *(*int32)(unsafe.Add(a, _consts[139]))
	if u != 0 {
		l = u
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	b = -1
b:
	m.G0 = d + 16
	E = -1
	if b != E {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	H = E
j:
	m.G0 = f + 16
	return H
k:
	Y = *(*int32)(unsafe.Add(a, _consts[183]))
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Z = Fn12684(m, B)
	a = m.M
	n = Z + 1
	if uint32(Y) < uint32(n) {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, _consts[184]))
	C = B
	D = aa
m:
	ad = Fn12680(m, D, C)
	a = m.M
	b = A
	goto b
a:
	A = Fn12442(m, l, f+12, d+12)
	a = m.M
	if A != -1 {
		goto k
	}
	b = -1
	goto b
d:
	R = 0
	v = *(*int32)(unsafe.Add(a, _consts[185]))
	h = *(*int32)(unsafe.Add(a, _consts[139]))
	e = Fn12684(m, h)
	a = m.M
	S = Fn12684(m, g)
	a = m.M
	w = int32(*(*uint8)(unsafe.Add(a, uint32(h+e+-1))))
	x = base.B2i32(w != 47)
	i = e + S + x + 1
	T = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(i) <= uint32(T) {
		y = v
		z = h
		goto n
	}
	j = Fn12727(m, v, i)
	a = m.M
	if j == 0 {
		goto h
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = i
	*(*int32)(unsafe.Add(a, _consts[185])) = j
	V = *(*int32)(unsafe.Add(a, _consts[139]))
	y = j
	z = V
n:
	k = Fn12680(m, y, z)
	a = m.M
	if w == 47 {
		goto o
	}
	W = 47
	*(*uint16)(unsafe.Add(a, uint32(k+e))) = uint16(W)
o:
	X = Fn12680(m, k+e+x, g)
	a = m.M
	l = k
	goto a
g:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if s == 0 {
		goto e
	}
	if s == 47 {
		goto p
	}
	t = 0
q:
	g = l0 + t
	goto d
p:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if Q == 0 {
		goto e
	}
	t = 2
	goto q
l:
	ab = *(*int32)(unsafe.Add(a, _consts[184]))
	o = Fn12727(m, ab, n)
	a = m.M
	if o == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		b = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = n
	*(*int32)(unsafe.Add(a, _consts[184])) = o
	ac = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = ac
	D = o
	goto m
i:
	ae = *(*int32)(unsafe.Add(a, _consts[184]))
	af = m.G0
	c = af - 96
	m.G0 = c
	if 7 < uint32(l1) {
		goto r
	}
	if l2 == 0 {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, _consts[94])) = 28
c:
	q = -1
f:
	m.G0 = c + 96
	H = q
	goto j
s:
	F = Fn12361(m, b, 1, ae, c+32)
	a = m.M
	if F != 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = F
		goto c
	}
	p = 0
	if l1 == p {
		q = p
		goto f
	}
	G = Fn12345(m, b, c+8)
	a = m.M
	if G != 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = G
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if ag == 3 {
		goto t
	}
	I = 2
u:
	if uint32(l1) < 4 {
		goto v
	}
	J = I
w:
	K = J | base.I64_extend_i32_u(l1<<5&64)
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if K&ah == K {
		q = p
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 2
	goto c
t:
	I = 16384
	goto u
v:
	J = 0
	goto w
}
func Fn12433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var an, q, ao, ap, aq, f, E, F, ar, G, H, r, as, I, s, j int32
	var at, J, K, t, au, u, av, aw, L, N, v, ax, ay, w, O, az int32
	var P, aA, x, aB, aC, y, aD, Q, R, aE, g, S, aF, aG, b, z int32
	var d, T, aH, h, A, e, U, aI, k, V, c, W, X int32
	var Y, B, Z, l, aa, C, ab, ac, ad, ae, af, i, ag, n, ah, D int64
	var ai, aj, ak, al, am, o, p int64
	_, _, _, _, _, _ = ao, ap, as, av, ay, aE
	an = m.G0
	q = an - 16
	m.G0 = q
	ao = 20541020
	ap = 20541024
	aq = m.G0
	f = aq - 16
	m.G0 = f
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch E + -46 {
	case 0:
		goto h
	case 1:
		w = l0
		goto b
	default:
	}
	if E != 0 {
		r = l0
		goto e
	}
f:
	H = *(*int32)(unsafe.Add(a, _consts[139]))
	if H != 0 {
		w = H
		goto b
	}
i:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	g = -1
c:
	m.G0 = f + 16
	S = -1
	if g != S {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	X = S
k:
	m.G0 = q + 16
	return X
l:
	az = *(*int32)(unsafe.Add(a, _consts[183]))
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aA = Fn12684(m, P)
	a = m.M
	x = aA + 1
	if uint32(az) < uint32(x) {
		goto m
	}
	aB = *(*int32)(unsafe.Add(a, _consts[184]))
	Q = P
	R = aB
n:
	aE = Fn12680(m, R, Q)
	a = m.M
	g = O
	goto c
b:
	O = Fn12442(m, w, q+12, f+12)
	a = m.M
	if O != -1 {
		goto l
	}
	g = -1
	goto c
e:
	as = 0
	I = *(*int32)(unsafe.Add(a, _consts[185]))
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	j = Fn12684(m, s)
	a = m.M
	at = Fn12684(m, r)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(s+j+-1))))
	K = base.B2i32(J != 47)
	t = j + at + K + 1
	au = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(t) <= uint32(au) {
		L = I
		N = s
		goto o
	}
	u = Fn12727(m, I, t)
	a = m.M
	if u == 0 {
		goto i
	}
	av = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = t
	*(*int32)(unsafe.Add(a, _consts[185])) = u
	aw = *(*int32)(unsafe.Add(a, _consts[139]))
	L = u
	N = aw
o:
	v = Fn12680(m, L, N)
	a = m.M
	if J == 47 {
		goto p
	}
	ax = 47
	*(*uint16)(unsafe.Add(a, uint32(v+j))) = uint16(ax)
p:
	ay = Fn12680(m, v+j+K, r)
	a = m.M
	w = v
	goto b
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if F == 0 {
		goto f
	}
	if F == 47 {
		goto q
	}
	G = 0
r:
	r = l0 + G
	goto e
q:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ar == 0 {
		goto f
	}
	G = 2
	goto r
m:
	aC = *(*int32)(unsafe.Add(a, _consts[184]))
	y = Fn12727(m, aC, x)
	a = m.M
	if y == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		g = -1
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = x
	*(*int32)(unsafe.Add(a, _consts[184])) = y
	aD = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Q = aD
	R = y
	goto n
j:
	aF = *(*int32)(unsafe.Add(a, _consts[184]))
	aG = m.G0
	b = aG - 64
	m.G0 = b
	if l1 != 0 {
		goto s
	}
	Y = 0
	k = 10
	o = Y
	p = Y
d:
	V = Fn12362(m, g, (l2^-1)&1, aF, o, p, k)
	a = m.M
	if V != 0 {
		c = V
		goto a
	}
	W = 0
t:
	m.G0 = b + 64
	X = W
	goto k
a:
	*(*int32)(unsafe.Add(a, _consts[94])) = c
	W = -1
	goto t
s:
	B = 0
	z = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	switch z + 2 {
	case 0:
		h = 0
		i = B
		goto g
	case 1:
		goto u
	default:
	}
	d = 28
	if 999999999 < uint32(z) {
		c = d
		goto a
	}
	Z = *(*int64)(unsafe.Add(a, uint32(l1)))
	if Z < 0 {
		c = d
		goto a
	}
	T = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = T
	l = 0
	Fn12734(m, b+32, Z, l, 1000000000, l, b+60)
	a = m.M
	aa = *(*int64)(unsafe.Add(a, uint32(b)+40))
	C = l - aa&1
	aH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if base.B2i32(C^aa != l)|base.B2i32(aH != T) != 0 {
		c = d
		goto a
	}
	if C < 0 {
		c = d
		goto a
	}
	ab = 0
	ac = *(*int64)(unsafe.Add(a, uint32(b)+32))
	ad = ac + base.I64_extend_i32_u(z)
	ae = base.I64_extend_i32_u(base.B2i32(uint64(ad) < uint64(ac))) + C
	af = ab - ae&1
	if af^ae != ab {
		c = d
		goto a
	}
	if af < 0 {
		c = d
		goto a
	}
	h = 1
	i = ad
g:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	switch A + 2 {
	case 0:
		k = h
		o = i
		p = B
		goto d
	case 1:
		goto v
	default:
	}
	e = 28
	if 999999999 < uint32(A) {
		c = e
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if ag < 0 {
		c = e
		goto a
	}
	U = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = U
	n = 0
	Fn12734(m, b, ag, n, 1000000000, n, b+28)
	a = m.M
	ah = *(*int64)(unsafe.Add(a, uint32(b)+8))
	D = n - ah&1
	aI = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if base.B2i32(D^ah != n)|base.B2i32(aI != U) != 0 {
		c = e
		goto a
	}
	if D < 0 {
		c = e
		goto a
	}
	ai = 0
	aj = *(*int64)(unsafe.Add(a, uint32(b)))
	ak = aj + base.I64_extend_i32_u(A)
	al = base.I64_extend_i32_u(base.B2i32(uint64(ak) < uint64(aj))) + D
	am = ai - al&1
	if am^al != ai {
		c = e
		goto a
	}
	if am < 0 {
		c = e
		goto a
	}
	k = h | 4
	o = i
	p = ak
	goto d
u:
	h = 2
	i = 0
	goto g
v:
	k = h | 8
	o = i
	p = B
	goto d
}
func Fn12434(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var S, i, T, U, V, e, t, u, W, v, w, j, X, x, k, h int32
	var Y, y, z, l, Z, n, aa, ab, A, B, o, ac, ad, p, C, ae int32
	var D, af, q, ag, ah, r, ai, E, F, aj, f, G, ak, al, am, b int32
	var H, I, g, an, J, ao, s, K int32
	var c, ap, aq, ar, as, L, d, N, O, P, Q, R, at, au, av int64
	_, _, _, _, _, _ = T, U, X, aa, ad, aj
	S = m.G0
	i = S - 16
	m.G0 = i
	T = 20541020
	U = 20541024
	V = m.G0
	e = V - 16
	m.G0 = e
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch t + -46 {
	case 0:
		goto f
	case 1:
		p = l0
		goto a
	default:
	}
	if t != 0 {
		j = l0
		goto c
	}
d:
	w = *(*int32)(unsafe.Add(a, _consts[139]))
	if w != 0 {
		p = w
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	f = -1
b:
	m.G0 = e + 16
	G = -1
	if f != G {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	K = G
i:
	m.G0 = i + 16
	return K
j:
	ae = *(*int32)(unsafe.Add(a, _consts[183]))
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	af = Fn12684(m, D)
	a = m.M
	q = af + 1
	if uint32(ae) < uint32(q) {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[184]))
	E = D
	F = ag
l:
	aj = Fn12680(m, F, E)
	a = m.M
	f = C
	goto b
a:
	C = Fn12442(m, p, i+12, e+12)
	a = m.M
	if C != -1 {
		goto j
	}
	f = -1
	goto b
c:
	X = 0
	x = *(*int32)(unsafe.Add(a, _consts[185]))
	k = *(*int32)(unsafe.Add(a, _consts[139]))
	h = Fn12684(m, k)
	a = m.M
	Y = Fn12684(m, j)
	a = m.M
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k+h+-1))))
	z = base.B2i32(y != 47)
	l = h + Y + z + 1
	Z = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(l) <= uint32(Z) {
		A = x
		B = k
		goto m
	}
	n = Fn12727(m, x, l)
	a = m.M
	if n == 0 {
		goto g
	}
	aa = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = l
	*(*int32)(unsafe.Add(a, _consts[185])) = n
	ab = *(*int32)(unsafe.Add(a, _consts[139]))
	A = n
	B = ab
m:
	o = Fn12680(m, A, B)
	a = m.M
	if y == 47 {
		goto n
	}
	ac = 47
	*(*uint16)(unsafe.Add(a, uint32(o+h))) = uint16(ac)
n:
	ad = Fn12680(m, o+h+z, j)
	a = m.M
	p = o
	goto a
f:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if u == 0 {
		goto d
	}
	if u == 47 {
		goto o
	}
	v = 0
p:
	j = l0 + v
	goto c
o:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if W == 0 {
		goto d
	}
	v = 2
	goto p
k:
	ah = *(*int32)(unsafe.Add(a, _consts[184]))
	r = Fn12727(m, ah, q)
	a = m.M
	if r == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		f = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = q
	*(*int32)(unsafe.Add(a, _consts[184])) = r
	ai = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = ai
	F = r
	goto l
h:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[184]))
	am = m.G0
	b = am - 64
	m.G0 = b
	H = -1
	I = Fn12361(m, f, (l2^H)&1, al, b)
	a = m.M
	if I == ak {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = I
	s = H
e:
	m.G0 = b + 64
	K = s
	goto i
q:
	c = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = c
	ap = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = ar
	*(*int64)(unsafe.Add(a, uint32(l1)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+40)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+56)) = c
	as = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l1)+48)) = as
	*(*int64)(unsafe.Add(a, uint32(l1)+64)) = c
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+100)) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = g
	L = *(*int64)(unsafe.Add(a, uint32(b)+56))
	d = 1000000000
	N = base.I64_div_u_s(L, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+104)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	P = base.I64_div_u_s(O, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+88)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+40))
	R = base.I64_div_u_s(Q, d)
	*(*int64)(unsafe.Add(a, uint32(l1)+72)) = R
	at = Q - R*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+80)) = uint32(at)
	au = O - P*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+96)) = uint32(au)
	av = L - N*d
	*(*uint32)(unsafe.Add(a, uint32(l1)+112)) = uint32(av)
	*(*int32)(unsafe.Add(a, uint32(l1)+140)) = g
	*(*int64)(unsafe.Add(a, uint32(l1)+132)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+124)) = c
	*(*int64)(unsafe.Add(a, uint32(l1)+116)) = c
	an = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	J = (an + -2) & 255
	if 5 < uint32(J) {
		s = g
		goto e
	}
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(J<<1)+uint32(_consts[187]))))
	*(*int32)(unsafe.Add(a, uint32(l1+24))) = ao
	s = g
	goto e
}
func Fn12435(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, e, G, H, I, b, o, p, J, q, r, f, K, s, g, d int32
	var L, t, u, h, N, i, O, P, v, w, j, Q, R, k, x, S int32
	var y, T, l, U, V, n, W, z, A, X, c, B, Y, C, D, E int32
	_, _, _, _, _, _ = G, H, K, O, R, X
	F = m.G0
	e = F - 16
	m.G0 = e
	G = 20541020
	H = 20541024
	I = m.G0
	b = I - 16
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	switch o + -46 {
	case 0:
		goto e
	case 1:
		k = l2
		goto a
	default:
	}
	if o != 0 {
		f = l2
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	if r != 0 {
		k = r
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	c = -1
b:
	m.G0 = b + 16
	B = -1
	if c != B {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	E = B
h:
	m.G0 = e + 16
	return E
i:
	S = *(*int32)(unsafe.Add(a, _consts[183]))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn12684(m, y)
	a = m.M
	l = T + 1
	if uint32(S) < uint32(l) {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[184]))
	z = y
	A = U
k:
	X = Fn12680(m, A, z)
	a = m.M
	c = x
	goto b
a:
	x = Fn12442(m, k, e+12, b+12)
	a = m.M
	if x != -1 {
		goto i
	}
	c = -1
	goto b
c:
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[185]))
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	d = Fn12684(m, g)
	a = m.M
	L = Fn12684(m, f)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+d+-1))))
	u = base.B2i32(t != 47)
	h = d + L + u + 1
	N = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(h) <= uint32(N) {
		v = s
		w = g
		goto l
	}
	i = Fn12727(m, s, h)
	a = m.M
	if i == 0 {
		goto f
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = h
	*(*int32)(unsafe.Add(a, _consts[185])) = i
	P = *(*int32)(unsafe.Add(a, _consts[139]))
	v = i
	w = P
l:
	j = Fn12680(m, v, w)
	a = m.M
	if t == 47 {
		goto m
	}
	Q = 47
	*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(Q)
m:
	R = Fn12680(m, j+d+u, f)
	a = m.M
	k = j
	goto a
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	if p == 0 {
		goto d
	}
	if p == 47 {
		goto n
	}
	q = 0
o:
	f = l2 + q
	goto c
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	if J == 0 {
		goto d
	}
	q = 2
	goto o
j:
	V = *(*int32)(unsafe.Add(a, _consts[184]))
	n = Fn12727(m, V, l)
	a = m.M
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = W
	A = n
	goto k
g:
	Y = *(*int32)(unsafe.Add(a, _consts[184]))
	C = Fn12367(m, l0, l1, c, Y)
	a = m.M
	if C != 0 {
		goto p
	}
	D = 0
q:
	E = D
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[94])) = C
	D = -1
	goto q
}
func Fn12436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, e, G, H, I, b, o, p, J, q, r, f, K, s, g, d int32
	var L, t, u, h, N, i, O, P, v, w, j, Q, R, k, x, S int32
	var y, T, l, U, V, n, W, z, A, X, c, B, Y, C, D, E int32
	_, _, _, _, _, _ = G, H, K, O, R, X
	F = m.G0
	e = F - 16
	m.G0 = e
	G = 20541020
	H = 20541024
	I = m.G0
	b = I - 16
	m.G0 = b
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch o + -46 {
	case 0:
		goto e
	case 1:
		k = l0
		goto a
	default:
	}
	if o != 0 {
		f = l0
		goto c
	}
d:
	r = *(*int32)(unsafe.Add(a, _consts[139]))
	if r != 0 {
		k = r
		goto a
	}
f:
	*(*int32)(unsafe.Add(a, _consts[94])) = 48
	c = -1
b:
	m.G0 = b + 16
	B = -1
	if c != B {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = 44
	E = B
h:
	m.G0 = e + 16
	return E
i:
	S = *(*int32)(unsafe.Add(a, _consts[183]))
	y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	T = Fn12684(m, y)
	a = m.M
	l = T + 1
	if uint32(S) < uint32(l) {
		goto j
	}
	U = *(*int32)(unsafe.Add(a, _consts[184]))
	z = y
	A = U
k:
	X = Fn12680(m, A, z)
	a = m.M
	c = x
	goto b
a:
	x = Fn12442(m, k, e+12, b+12)
	a = m.M
	if x != -1 {
		goto i
	}
	c = -1
	goto b
c:
	K = 0
	s = *(*int32)(unsafe.Add(a, _consts[185]))
	g = *(*int32)(unsafe.Add(a, _consts[139]))
	d = Fn12684(m, g)
	a = m.M
	L = Fn12684(m, f)
	a = m.M
	t = int32(*(*uint8)(unsafe.Add(a, uint32(g+d+-1))))
	u = base.B2i32(t != 47)
	h = d + L + u + 1
	N = *(*int32)(unsafe.Add(a, _consts[186]))
	if uint32(h) <= uint32(N) {
		v = s
		w = g
		goto l
	}
	i = Fn12727(m, s, h)
	a = m.M
	if i == 0 {
		goto f
	}
	O = 0
	*(*int32)(unsafe.Add(a, _consts[186])) = h
	*(*int32)(unsafe.Add(a, _consts[185])) = i
	P = *(*int32)(unsafe.Add(a, _consts[139]))
	v = i
	w = P
l:
	j = Fn12680(m, v, w)
	a = m.M
	if t == 47 {
		goto m
	}
	Q = 47
	*(*uint16)(unsafe.Add(a, uint32(j+d))) = uint16(Q)
m:
	R = Fn12680(m, j+d+u, f)
	a = m.M
	k = j
	goto a
e:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if p == 0 {
		goto d
	}
	if p == 47 {
		goto n
	}
	q = 0
o:
	f = l0 + q
	goto c
n:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if J == 0 {
		goto d
	}
	q = 2
	goto o
j:
	V = *(*int32)(unsafe.Add(a, _consts[184]))
	n = Fn12727(m, V, l)
	a = m.M
	if n == 0 {
		*(*int32)(unsafe.Add(a, _consts[94])) = 48
		c = -1
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[183])) = l
	*(*int32)(unsafe.Add(a, _consts[184])) = n
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	z = W
	A = n
	goto k
g:
	Y = *(*int32)(unsafe.Add(a, _consts[184]))
	C = Fn12367(m, c, Y, l1, l2)
	a = m.M
	if C != 0 {
		goto p
	}
	D = 0
q:
	E = D
	goto h
p:
	*(*int32)(unsafe.Add(a, _consts[94])) = C
	D = -1
	goto q
}
func Fn12450(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var h, b, c, e, f, g, i, j, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	c = -1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	if l3&-24577 == 0 {
		e = 12
		f = Fn12374(m, l0, int32(uint32(l3)>>(uint(e)%32))&4, b+e)
		a = m.M
		if f == 0 {
			if l1 == 0 {
			} else {
				if l2 == 0 {
				} else {
					g = *(*int32)(unsafe.Add(a, uint32(l2)))
					if g == 0 {
					} else {
						base.MemoryFill(m, l1, int32(0), g)
					}
					*(*int32)(unsafe.Add(a, uint32(l2))) = 16
					i = 0
					*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(i)
				}
			}
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			d = j
		} else {
			*(*int32)(unsafe.Add(a, _consts[94])) = f
			d = c
		}
	} else {
		*(*int32)(unsafe.Add(a, _consts[94])) = 28
		d = c
	}
	m.G0 = b + 16
	return d
}
func Fn12462(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e, i, j int32
	f = 0
	g = int32(*(*uint8)(unsafe.Add(a, _consts[188])))
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
	h = *(*int32)(unsafe.Add(a, _consts[189]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	b = *(*int32)(unsafe.Add(a, _consts[190]))
	*(*int32)(unsafe.Add(a, uint32(l0)+65)) = b
	c = *(*int32)(unsafe.Add(a, _consts[191]))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c
	d = *(*int32)(unsafe.Add(a, _consts[192]))
	*(*int32)(unsafe.Add(a, uint32(l0)+130)) = d
	e = int32(*(*uint16)(unsafe.Add(a, _consts[193])))
	*(*uint16)(unsafe.Add(a, uint32(l0)+134)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(l0)+195)) = d
	*(*uint16)(unsafe.Add(a, uint32(l0)+199)) = uint16(e)
	i = *(*int32)(unsafe.Add(a, _consts[194]))
	*(*int32)(unsafe.Add(a, uint32(l0)+263)) = i
	j = *(*int32)(unsafe.Add(a, _consts[195]))
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+325)) = b
	return f
}
func Fn12474(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, e, c, f, g, h, i, j int32
	var b int64
	_, _, _ = f, g, j
	d = 0
	e = m.G0
	c = e - 48
	m.G0 = c
	b = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	f = Fn12508(m, 20542584)
	a = m.M
	g = 0
	h = *(*int32)(unsafe.Add(a, _consts[196]))
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	i = *(*int32)(unsafe.Add(a, _consts[197]))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	j = Fn12511(m, 20542584)
	a = m.M
	m.G0 = c + 48
	return 0
}
func Fn12491(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, g, h, i, j, d, k, l, e, n, o int32
	f = m.G0
	b = f - 16
	m.G0 = b
	c = -100
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != l1 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	d = c + 4
	if d != 0 {
		c = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k != l1 {
		goto a
	}
c:
	l = m.G0
	e = l - 16
	m.G0 = e
	if 0|l0&3 != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == l1 {
		goto e
	}
d:
	m.G0 = e + 16
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o == l1 {
		goto c
	}
a:
	m.G0 = b + 16
	return
e:
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, c, d int32
	var b int64
	e = m.G0
	c = e - 48
	b = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = b
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = b
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = b
	if l1 == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l1)))
		*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d & 2147483647
		if -1 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		}
	}
	return 0
}
func Fn12566(m *base.Module, l0 float64) float64 {
	c := m.M
	var a, x, k, l, y, b, o, z, e, A, B, C, h, D, E, p float64
	var F, G, H, q, d, I, J, W, X, Y, K, L, N, Z, aa, i float64
	var r, ab, ac, ad, ae, af, O, ag, P, f, ah, Q, R float64
	var s, t, u, v, ai, S int64
	var n, T, w, g, j, U, aj, V int32
	_ = aj
	a = base.F64_abs(l0)
	s = base.I64_reinterpret_f64(a)
	if 4604418530035630079 < uint64(s) {
		goto h
	}
	if uint64(s) < 4490088828488384512 {
		R = float64(1)
		goto e
	}
	t = base.I64_reinterpret_f64(a)
	n = base.I32_wrap_i64(int64(uint64(t)>>32)) & 2147483647
	if uint32(n) < 1078159482 {
		goto i
	}
	if base.F64_ne(a, a) != 0 {
		q = a
		goto c
	}
	if 0 <= t {
		goto j
	}
	d = float64(-1)
a:
	I = float64(1)
	J = base.F64_add(d, I)
	return base.F64_add(base.F64_div(base.F64_mul(d, d), base.F64_add(J, J)), I)
e:
	return R
h:
	if 4649454526309335039 < uint64(s) {
		goto k
	}
	u = base.I64_reinterpret_f64(a)
	j = base.I32_wrap_i64(int64(uint64(u)>>52)) & 2047
	if 63 <= uint32(j+-969) {
		goto l
	}
	U = j
m:
	aj = 0
	Y = *(*float64)(unsafe.Add(c, _consts[198]))
	K = *(*float64)(unsafe.Add(c, _consts[199]))
	L = base.F64_add(base.F64_mul(a, Y), K)
	N = base.F64_sub(L, K)
	Z = *(*float64)(unsafe.Add(c, _consts[200]))
	aa = *(*float64)(unsafe.Add(c, _consts[201]))
	i = base.F64_add(base.F64_mul(N, Z), base.F64_add(base.F64_mul(N, aa), a))
	r = base.F64_mul(i, i)
	ab = *(*float64)(unsafe.Add(c, _consts[202]))
	ac = *(*float64)(unsafe.Add(c, _consts[203]))
	ad = *(*float64)(unsafe.Add(c, _consts[204]))
	ae = *(*float64)(unsafe.Add(c, _consts[205]))
	v = base.I64_reinterpret_f64(L)
	V = base.I32_wrap_i64(v) << 4 & 2032
	af = *(*float64)(unsafe.Add(c, uint32(V)+uint32(_consts[206])))
	O = base.F64_add(base.F64_mul(base.F64_mul(r, r), base.F64_add(base.F64_mul(i, ab), ac)), base.F64_add(base.F64_mul(r, base.F64_add(base.F64_mul(i, ad), ae)), base.F64_add(af, i)))
	ai = *(*int64)(unsafe.Add(c, uint32(V)+uint32(_consts[207])))
	S = ai + v<<45
	if U != 0 {
		goto n
	}
	ag = Fn12574(m, O, S, v)
	c = m.M
	f = ag
b:
	return base.F64_mul(base.F64_add(f, base.F64_div(float64(1), f)), float64(0.5))
c:
	d = q
	goto a
f:
	z = base.F64_mul(b, float64(0.5))
	e = base.F64_mul(b, z)
	A = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	B = base.F64_sub(float64(3), base.F64_mul(A, z))
	C = base.F64_mul(e, base.F64_div(base.F64_sub(A, B), base.F64_sub(float64(6), base.F64_mul(b, B))))
	if g != 0 {
		goto o
	}
	d = base.F64_sub(b, base.F64_sub(base.F64_mul(b, C), e))
	goto a
p:
	if uint32(n) < 1016070144 {
		q = a
		goto c
	}
	b = a
	g = 0
	o = float64(0)
	goto f
d:
	y = base.F64_sub(k, l)
	b = y
	g = w
	o = base.F64_sub(base.F64_sub(k, y), l)
	goto f
g:
	T = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	x = base.F64_convert_i32_s(T)
	w = T
	k = base.F64_add(a, base.F64_mul(x, float64(-0.6931471803691238)))
	l = base.F64_mul(x, float64(1.9082149292705877e-10))
	goto d
i:
	if uint32(n) < 1071001155 {
		goto p
	}
	if 1072734897 < uint32(n) {
		goto g
	}
	if t < 0 {
		goto q
	}
	w = 1
	k = base.F64_add(a, float64(-0.6931471803691238))
	l = float64(1.9082149292705877e-10)
	goto d
j:
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto g
	}
	d = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
q:
	w = -1
	k = base.F64_add(a, float64(0.6931471803691238))
	l = float64(-1.9082149292705877e-10)
	goto d
o:
	h = base.F64_sub(base.F64_sub(base.F64_mul(b, base.F64_sub(C, o)), o), e)
	switch g + 1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	E = base.F64_reinterpret_i64(base.I64_extend_i32_u(g+1023) << 52)
	if uint32(g) < 57 {
		goto t
	}
	p = base.F64_add(base.F64_sub(b, h), float64(1))
	if g == 1024 {
		goto u
	}
	F = base.F64_mul(p, E)
v:
	d = base.F64_add(F, float64(-1))
	goto a
s:
	if base.F64_lt(b, float64(-0.25)) == 0 {
		goto w
	}
	d = base.F64_mul(base.F64_sub(h, base.F64_add(b, float64(0.5))), float64(-2))
	goto a
r:
	d = base.F64_add(base.F64_mul(base.F64_sub(b, h), float64(0.5)), float64(-0.5))
	goto a
w:
	D = base.F64_sub(b, h)
	d = base.F64_add(base.F64_add(D, D), float64(1))
	goto a
t:
	G = base.F64_reinterpret_i64(base.I64_extend_i32_u(g^1023) << 52)
	if 19 < uint32(g) {
		goto x
	}
	H = base.F64_add(base.F64_sub(float64(1), G), base.F64_sub(b, h))
y:
	q = base.F64_mul(H, E)
	goto c
u:
	F = base.F64_mul(base.F64_add(p, p), float64(8.98846567431158e+307))
	goto v
x:
	H = base.F64_add(base.F64_sub(b, base.F64_add(h, G)), float64(1))
	goto y
k:
	ah = Fn12573(m, base.F64_add(a, float64(-1416.0996898839683)))
	c = m.M
	Q = float64(2.247116418577895e+307)
	R = base.F64_mul(base.F64_mul(ah, Q), Q)
	goto e
l:
	if !(969 <= uint32(j)) {
		f = float64(1)
		goto b
	}
	if uint32(j) < 1033 {
		U = 0
		goto m
	}
	if u == -4503599627370496 {
		f = float64(0)
		goto b
	}
	if j == 2047 {
		f = base.F64_add(a, float64(1))
		goto b
	}
	if !(-1 < u) {
		W = Fn12571(m, 0)
		c = m.M
		f = W
		goto b
	}
	X = Fn12572(m, 0)
	c = m.M
	f = X
	goto b
n:
	P = base.F64_reinterpret_i64(S)
	f = base.F64_add(base.F64_mul(P, O), P)
	goto b
}
func Fn12574(m *base.Module, l0 float64, l1 int64, l2 int64) float64 {
	var c, b, d, a, e, f, g float64
	if l2&2147483648 != 0 {
		b = base.F64_reinterpret_i64(l1 + 4602678819172646912)
		d = base.F64_mul(b, l0)
		a = base.F64_add(d, b)
		if base.F64_lt(a, float64(1)) == 0 {
			g = a
		} else {
			e = float64(1)
			f = base.F64_add(a, e)
			g = base.F64_add(base.F64_add(f, base.F64_add(base.F64_add(d, base.F64_sub(b, a)), base.F64_add(a, base.F64_sub(e, f)))), float64(-1))
		}
		return base.F64_mul(g, float64(2.2250738585072014e-308))
	}
	c = base.F64_reinterpret_i64(l1 + -4544132024016830464)
	return base.F64_mul(base.F64_add(base.F64_mul(c, l0), c), float64(5.486124068793689e+303))
}
func Fn12597(m *base.Module, l0 float64) float64 {
	var g, a, r, h, i, s, c, k, t, d, u, v, w, f, x, y float64
	var l, z, A, B, n, b, F, C, D float64
	var o, p int64
	var j, E, q, e int32
	g = base.F64_copysign(float64(0.5), l0)
	a = base.F64_abs(l0)
	o = base.I64_reinterpret_f64(a)
	if 4649454526309335039 < uint64(o) {
		goto g
	}
	p = base.I64_reinterpret_f64(a)
	j = base.I32_wrap_i64(int64(uint64(p)>>32)) & 2147483647
	if uint32(j) < 1078159482 {
		goto h
	}
	if base.F64_ne(a, a) != 0 {
		n = a
		goto b
	}
	if 0 <= p {
		goto i
	}
	b = float64(-1)
a:
	if 4607182418800017407 < uint64(o) {
		goto j
	}
	if uint64(o) < 4490088828488384512 {
		D = l0
		goto d
	}
	return base.F64_mul(g, base.F64_sub(base.F64_add(b, b), base.F64_div(base.F64_mul(b, b), base.F64_add(b, float64(1)))))
d:
	return D
g:
	F = Fn12573(m, base.F64_add(a, float64(-1416.0996898839683)))
	C = float64(2.247116418577895e+307)
	D = base.F64_mul(base.F64_add(g, g), base.F64_mul(base.F64_mul(F, C), C))
	goto d
b:
	b = n
	goto a
e:
	t = base.F64_mul(c, float64(0.5))
	d = base.F64_mul(c, t)
	u = base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	v = base.F64_sub(float64(3), base.F64_mul(u, t))
	w = base.F64_mul(d, base.F64_div(base.F64_sub(u, v), base.F64_sub(float64(6), base.F64_mul(c, v))))
	if e != 0 {
		goto k
	}
	b = base.F64_sub(c, base.F64_sub(base.F64_mul(c, w), d))
	goto a
l:
	if uint32(j) < 1016070144 {
		n = a
		goto b
	}
	c = a
	e = 0
	k = float64(0)
	goto e
c:
	s = base.F64_sub(h, i)
	c = s
	e = q
	k = base.F64_sub(base.F64_sub(h, s), i)
	goto e
f:
	E = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(a, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), a)))
	r = base.F64_convert_i32_s(E)
	q = E
	h = base.F64_add(a, base.F64_mul(r, float64(-0.6931471803691238)))
	i = base.F64_mul(r, float64(1.9082149292705877e-10))
	goto c
h:
	if uint32(j) < 1071001155 {
		goto l
	}
	if 1072734897 < uint32(j) {
		goto f
	}
	if p < 0 {
		goto m
	}
	q = 1
	h = base.F64_add(a, float64(-0.6931471803691238))
	i = float64(1.9082149292705877e-10)
	goto c
i:
	if base.F64_gt(a, float64(709.782712893384)) == 0 {
		goto f
	}
	b = base.F64_mul(a, float64(8.98846567431158e+307))
	goto a
m:
	q = -1
	h = base.F64_add(a, float64(0.6931471803691238))
	i = float64(-1.9082149292705877e-10)
	goto c
k:
	f = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(w, k)), k), d)
	switch e + 1 {
	case 0:
		goto n
	default:
	case 2:
		goto o
	}
	y = base.F64_reinterpret_i64(base.I64_extend_i32_u(e+1023) << 52)
	if uint32(e) < 57 {
		goto p
	}
	l = base.F64_add(base.F64_sub(c, f), float64(1))
	if e == 1024 {
		goto q
	}
	z = base.F64_mul(l, y)
r:
	b = base.F64_add(z, float64(-1))
	goto a
o:
	if base.F64_lt(c, float64(-0.25)) == 0 {
		goto s
	}
	b = base.F64_mul(base.F64_sub(f, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
n:
	b = base.F64_add(base.F64_mul(base.F64_sub(c, f), float64(0.5)), float64(-0.5))
	goto a
s:
	x = base.F64_sub(c, f)
	b = base.F64_add(base.F64_add(x, x), float64(1))
	goto a
p:
	A = base.F64_reinterpret_i64(base.I64_extend_i32_u(e^1023) << 52)
	if 19 < uint32(e) {
		goto t
	}
	B = base.F64_add(base.F64_sub(float64(1), A), base.F64_sub(c, f))
u:
	n = base.F64_mul(B, y)
	goto b
q:
	z = base.F64_mul(base.F64_add(l, l), float64(8.98846567431158e+307))
	goto r
t:
	B = base.F64_add(base.F64_sub(c, base.F64_add(f, A)), float64(1))
	goto u
j:
	return base.F64_mul(g, base.F64_add(b, base.F64_div(b, base.F64_add(b, float64(1)))))
}
func Fn12599(m *base.Module, l0 float64) float64 {
	w := m.M
	var X, f, n, x, Y, Z, y, z, aa, A, B, ab, ac, C, o int32
	var p, D, d, q, g, E, a, F, i, G, H, I, J, K, r, s float64
	var L, c, t, h, N, b, u, e, O, P, Q, R, S, v, T, U float64
	var V, j float64
	var k, l, W int64
	X = m.G0
	f = X - 16
	m.G0 = f
	n = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243195 < uint32(n) {
		if uint32(n) < 2146435072 {
			aa = Fn12562(m, l0, f)
			w = m.M
			r = *(*float64)(unsafe.Add(w, uint32(f)))
			s = *(*float64)(unsafe.Add(w, uint32(f)+8))
			A = aa & 1
			B = 0
			l = base.I64_reinterpret_f64(r)
			ab = base.B2i32(uint64(l&9223372002495037440) < 4604249089280835585)
			if ab == B {
				ac = base.B2i32(-1 < l)
				if -1 < l {
					L = s
				} else {
					L = base.F64_neg(s)
				}
				c = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(r)), base.F64_sub(float64(3.061616997868383e-17), L))
				t = float64(0)
				C = ac
			} else {
				c = r
				t = s
				C = B
			}
			h = base.F64_mul(c, c)
			N = base.F64_mul(c, h)
			b = base.F64_mul(h, h)
			u = base.F64_add(base.F64_mul(N, float64(0.3333333333333341)), base.F64_add(base.F64_mul(h, base.F64_add(base.F64_mul(N, base.F64_add(base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(h, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), t)), t))
			e = base.F64_add(c, u)
			if uint64(l&9223372002495037440) < 4604249089280835585 {
				if A == 0 {
					U = e
				} else {
					S = base.F64_div(float64(-1), e)
					W = -4294967296
					v = base.F64_reinterpret_i64(base.I64_reinterpret_f64(S) & W)
					T = base.F64_reinterpret_i64(base.I64_reinterpret_f64(e) & W)
					U = base.F64_add(base.F64_mul(S, base.F64_add(base.F64_mul(v, base.F64_sub(u, base.F64_sub(T, c))), base.F64_add(base.F64_mul(v, T), float64(1)))), v)
				}
				V = U
			} else {
				o = 1
				O = base.F64_convert_i32_s(o - A<<(uint(o)%32))
				P = base.F64_add(c, base.F64_sub(u, base.F64_div(base.F64_mul(e, e), base.F64_add(e, O))))
				Q = base.F64_sub(O, base.F64_add(P, P))
				if C&o != 0 {
					R = Q
				} else {
					R = base.F64_neg(Q)
				}
				V = R
			}
			j = V
		} else {
			j = base.F64_sub(l0, l0)
		}
	} else {
		if uint32(n) < 1044381696 {
			j = l0
		} else {
			p = float64(0)
			x = 0
			k = base.I64_reinterpret_f64(l0)
			Y = base.B2i32(uint64(k&9223372002495037440) < 4604249089280835585)
			if Y == x {
				Z = base.B2i32(-1 < k)
				if -1 < k {
					D = p
				} else {
					D = base.F64_neg(p)
				}
				d = base.F64_add(base.F64_sub(float64(0.7853981633974483), base.F64_abs(l0)), base.F64_sub(float64(3.061616997868383e-17), D))
				q = float64(0)
				y = Z
			} else {
				d = l0
				q = p
				y = x
			}
			g = base.F64_mul(d, d)
			E = base.F64_mul(d, g)
			a = base.F64_mul(g, g)
			F = base.F64_add(base.F64_mul(E, float64(0.3333333333333341)), base.F64_add(base.F64_mul(g, base.F64_add(base.F64_mul(E, base.F64_add(base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(-1.8558637485527546e-05)), float64(7.817944429395571e-05))), float64(0.0005880412408202641))), float64(0.0035920791075913124))), float64(0.021869488294859542))), float64(0.13333333333320124)), base.F64_mul(g, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(2.590730518636337e-05)), float64(7.140724913826082e-05))), float64(0.0002464631348184699))), float64(0.0014562094543252903))), float64(0.0088632398235993))), float64(0.05396825397622605))))), q)), q))
			i = base.F64_add(d, F)
			if uint64(k&9223372002495037440) < 4604249089280835585 {
				K = i
			} else {
				z = 1
				G = base.F64_convert_i32_s(z)
				H = base.F64_add(d, base.F64_sub(F, base.F64_div(base.F64_mul(i, i), base.F64_add(i, G))))
				I = base.F64_sub(G, base.F64_add(H, H))
				if y&z != 0 {
					J = I
				} else {
					J = base.F64_neg(I)
				}
				K = J
			}
			j = K
		}
	}
	m.G0 = f + 16
	return j
}
func Fn12659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, I, J, K, L, N, k, b, l, t, u, f, v, w, c int32
	var x, n, y, z, g, A, h, o, B, O, C, p, P, q, d, D int32
	var E, F, Q, r, e, G, H, s int32
	_, _ = N, O
	i = l0
	j = -1
	if i == j {
		s = j
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if 0 <= I {
		goto d
	}
	o = 1
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if B != 0 {
		p = B
		goto f
	}
	O = Fn12621(m, l1)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if C == 0 {
		goto g
	}
	p = C
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(P+-8) < uint32(p) {
		goto h
	}
g:
	if o != 0 {
		s = j
		goto a
	}
	q = l1 + 68
i:
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == d {
		goto j
	}
	D = d
k:
	*(*int32)(unsafe.Add(a, uint32(q))) = D
	if d != d {
		goto i
	}
	if d&1073741824 == 0 {
		goto l
	}
	E = 1
	Fn12490(m, q, E, E)
	a = m.M
l:
	return -1
a:
	return s
d:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[208]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if K == 20542480 {
		goto m
	}
	N = Fn12479(m, 20542480)
	a = m.M
m:
	k = *(*int32)(unsafe.Add(a, _consts[209]))
	if L&-1073741825 == k {
		h = J
		goto b
	}
	b = l1 + 68
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l != 0 {
		goto n
	}
	t = k
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	u = 1
	if l == 0 {
		h = u
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	v = k | 1073741824
	if f != 0 {
		goto p
	}
	w = v
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if f == 0 {
		h = u
		goto b
	}
	c = f
r:
	if c&1073741824 != 0 {
		z = c
		goto s
	}
	x = c | 1073741824
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == c {
		goto t
	}
	y = n
u:
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if n != c {
		goto v
	}
	z = x
s:
	Fn12491(m, b, z, 1)
	a = m.M
v:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto w
	}
	A = v
x:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if g != 0 {
		c = g
		goto r
	}
	h = 1
b:
	o = base.B2i32(h == 0)
	goto e
n:
	t = l
	goto o
p:
	w = f
	goto q
t:
	y = x
	goto u
w:
	A = g
	goto x
h:
	F = p + -1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(i)
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = Q & -17
	if o != 0 {
		goto c
	}
	r = l1 + 68
y:
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	if e == e {
		goto z
	}
	G = e
A:
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	if e != e {
		goto y
	}
	if e&1073741824 == 0 {
		goto c
	}
	H = 1
	Fn12490(m, r, H, H)
	a = m.M
c:
	s = i & 255
	goto a
j:
	D = 0
	goto k
z:
	G = 0
	goto A
}
func Fn12710(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, b, d, n, o, p, e, q, f, g, h, r, s, c int32
	var i, j, k, t, u, v, w int64
	l = m.G0
	b = l - 16
	m.G0 = b
	d = -28
	if l4&-3|l0&3 != 0 {
		c = d
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == l1 {
		goto c
	}
	c = -6
a:
	m.G0 = b + 16
	return c
c:
	if l3 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if 999999999 < uint32(o) {
		c = d
		goto a
	}
	if l4 == 0 {
		goto d
	}
	p = m.G0
	e = p - 16
	m.G0 = e
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = Fn12341(m, q, 1, e+8)
	a = m.M
	if f == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = f
	h = -1
f:
	m.G0 = e + 16
	if h != 0 {
		c = d
		goto a
	}
	u = *(*int64)(unsafe.Add(a, uint32(l3)))
	v = *(*int64)(unsafe.Add(a, uint32(b)))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if !(-1 < u-v-base.I64_extend_i32_u(base.B2i32(r < s))) {
		c = -73
		goto a
	}
b:
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = *(*int64)(unsafe.Add(a, uint32(l3)))
	if w < 0 {
		c = d
		goto a
	}
	goto b
e:
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	i = *(*int64)(unsafe.Add(a, uint32(e)+8))
	j = 1000000000
	k = base.I64_div_u_s(i, j)
	*(*int64)(unsafe.Add(a, uint32(b))) = k
	t = i - k*j
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(t)
	h = g
	goto f
}
func Fn12719(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	d := m.M
	var i, b, a, c, j, e, g, k, l, f, h, n, o int32
	_, _, _ = j, l, o
	i = m.G0
	b = i - 256
	m.G0 = b
	if l2 <= l3 {
	} else {
		if l4&73728 != 0 {
		} else {
			a = l2 - l3
			c = 256
			j = base.B2i32(uint32(a) < uint32(c))
			if uint32(a) < uint32(c) {
				e = a
			} else {
				e = c
			}
			if e == 0 {
			} else {
				base.MemoryFill(m, b, l1, e)
			}
			if uint32(a) < uint32(c) {
				h = a
			} else {
				g = a
				for {
					k = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
					if k&32 != 0 {
					} else {
						l = Fn12644(m, b, 256, l0)
						d = m.M
					}
					f = g + -256
					if 255 < uint32(f) {
						g = f
						continue
					}
					break
					break
				}
				h = f
			}
			n = int32(*(*uint8)(unsafe.Add(d, uint32(l0))))
			if n&32 != 0 {
			} else {
				o = Fn12644(m, b, h, l0)
				d = m.M
			}
		}
	}
	m.G0 = b + 256
	return
}
func Fn12733(m *base.Module, l0 int32, l1 int64, l2 int64, l3 int64, l4 int64) {
	b := m.M
	var o, e, a int32
	var c, d, f, g, h, i, j, k, p, q, l, n int64
	o = m.G0
	e = 32
	a = o - e
	m.G0 = a
	c = 63
	d = l2 >> (uint(c) % 64)
	f = d ^ l1
	g = int64(uint64(l2) >> (uint(c) % 64))
	h = f + g
	i = l4 >> (uint(c) % 64)
	j = i ^ l3
	k = j + int64(uint64(l4)>>(uint(c)%64))
	Fn12737(m, a, h, d^l2+base.I64_extend_i32_u(base.B2i32(uint64(h) < uint64(f))), k, i^l4+base.I64_extend_i32_u(base.B2i32(uint64(k) < uint64(j))), a+16)
	b = m.M
	p = *(*int64)(unsafe.Add(b, uint32(a)+24))
	q = *(*int64)(unsafe.Add(b, uint32(a)+16))
	l = q ^ d
	n = l + g
	*(*int64)(unsafe.Add(b, uint32(l0))) = n
	*(*int64)(unsafe.Add(b, uint32(l0)+8)) = p ^ d + base.I64_extend_i32_u(base.B2i32(uint64(n) < uint64(l)))
	m.G0 = a + e
	return
}
