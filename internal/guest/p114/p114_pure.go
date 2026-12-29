//go:build !arm64 && !amd64

package p114

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p113"
	"math"
	"unsafe"
)

func Fn50(m *base.Module, l0 int32, l1 int32) int32 {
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
	Fn4147(m, 16960771, 1591)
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
	return 20198636
e:
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+84)))
	j = C & 16777216
	if j != 0 {
		c = l1
		goto d
	}
	k = Fn507(m, l1)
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
	Fn2144(m, c)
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
	E = Fn1664(m, c, g+n, n, i, i, i)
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
		Fn4107(m, J, I, H)
		a = m.M
		return 0
	}
	if -1 < b {
		goto m
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, L, 16907759)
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
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 16988434
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16899797
	*(*int32)(unsafe.Add(a, uint32(f))) = 17027887
	T = Fn12634(m, 20515272, 17058987, f)
	a = m.M
	Fn12380(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if b == 0 {
		e = 20268832
		goto b
	}
	if !(uint32(b) < 2147483631) {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, O, 16928966)
		a = m.M
		e = N
		goto b
	}
	d = Fn2372(m, b+17)
	a = m.M
	if d == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	u = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < u {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = u + 1
q:
	Fn2197(m, d)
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
	v = Fn4137(m)
	a = m.M
	if v != 0 {
		w = v
		goto r
	}
	x = 0
	goto s
}
func Fn125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, l, n, o, p, q, r, d, e, s, t, u, v int32
	var w, b, f, x, y, z, A, c, g int32
	h = 20
	i = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	j = *(*int32)(unsafe.Add(a, uint32(l2+44)))
	k = *(*int32)(unsafe.Add(a, uint32(l2+40)))
	l = *(*int32)(unsafe.Add(a, uint32(l2+36)))
	n = *(*int32)(unsafe.Add(a, uint32(l2+32)))
	o = *(*int32)(unsafe.Add(a, uint32(l2+28)))
	p = *(*int32)(unsafe.Add(a, uint32(l2+24)))
	q = *(*int32)(unsafe.Add(a, uint32(l2+h)))
	r = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	d = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s != 2 {
		if e != 0 {
			if d != 0 {
				c = Fn4698(m, i, 48)
				a = m.M
				if c != 0 {
					*(*int32)(unsafe.Add(a, uint32(c))) = 1
					*(*int32)(unsafe.Add(a, uint32(c+44))) = j
					*(*int32)(unsafe.Add(a, uint32(c+40))) = k
					*(*int32)(unsafe.Add(a, uint32(c+36))) = l
					*(*int32)(unsafe.Add(a, uint32(c+32))) = n
					*(*int32)(unsafe.Add(a, uint32(c+28))) = o
					*(*int32)(unsafe.Add(a, uint32(c+24))) = p
					*(*int32)(unsafe.Add(a, uint32(c+20))) = q
					*(*int32)(unsafe.Add(a, uint32(c+16))) = l1
					*(*int32)(unsafe.Add(a, uint32(c+12))) = r
					*(*int32)(unsafe.Add(a, uint32(c+8))) = d
					*(*int32)(unsafe.Add(a, uint32(c+4))) = e
					g = c
				} else {
					g = 0
				}
			} else {
				z = 0
				A = *(*int32)(unsafe.Add(a, _consts[5]))
				Fn4116(m, A, 16906435)
				a = m.M
				g = z
			}
		} else {
			x = 0
			y = *(*int32)(unsafe.Add(a, _consts[5]))
			Fn4116(m, y, 16906476)
			a = m.M
			g = x
		}
		return g
	}
	if e != 0 {
		if d != 0 {
			b = Fn4698(m, i, 48)
			a = m.M
			if b != 0 {
				*(*int32)(unsafe.Add(a, uint32(b))) = 2
				*(*int32)(unsafe.Add(a, uint32(b+44))) = j
				*(*int32)(unsafe.Add(a, uint32(b+40))) = k
				*(*int32)(unsafe.Add(a, uint32(b+36))) = l
				*(*int32)(unsafe.Add(a, uint32(b+32))) = n
				*(*int32)(unsafe.Add(a, uint32(b+28))) = o
				*(*int32)(unsafe.Add(a, uint32(b+24))) = p
				*(*int32)(unsafe.Add(a, uint32(b+20))) = q
				*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
				*(*int32)(unsafe.Add(a, uint32(b+12))) = r
				*(*int32)(unsafe.Add(a, uint32(b+8))) = d
				*(*int32)(unsafe.Add(a, uint32(b+4))) = e
				f = b
			} else {
				f = 0
			}
		} else {
			v = 0
			w = *(*int32)(unsafe.Add(a, _consts[5]))
			Fn4116(m, w, 16906239)
			a = m.M
			f = v
		}
	} else {
		t = 0
		u = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, u, 16906285)
		a = m.M
		f = t
	}
	return f
}
func Fn177(m *base.Module, l0 int32) int32 {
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
	Fn4734(m, 16797950, 17037819)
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
	D = Fn64(m, l0)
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
	if G != 665 {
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
	J = Fn64(m, l0)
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
	if N != 716 {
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
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, A, 16915269)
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
	Fn3722(m, b)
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
func Fn179(m *base.Module, l0 int32) int32 {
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
	Fn4734(m, 16797950, 17037819)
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
	D = Fn64(m, l0)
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
	if G != 712 {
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
	J = Fn64(m, l0)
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
	if N != 716 {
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
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, A, 16915269)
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
	Fn3722(m, b)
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
func Fn194(m *base.Module, l0 int32) int32 {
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
	Fn4734(m, 16797950, 17037819)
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
	D = Fn64(m, l0)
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
	if G != 695 {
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
	J = Fn64(m, l0)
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
	if N != 691 {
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
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, A, 16915269)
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
	Fn3722(m, b)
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
func Fn207(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, y, l, n, o, p, z, A, q, e, B int32
	var C, D, f, E, r, F, s, t, g, G, u, H, v, I, w, d int32
	var x, J int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if A != 0 {
		d = 0
		goto a
	}
	q = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != B {
		f = e
		goto f
	}
	C = Fn64(m, l0)
	a = m.M
	if C < 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = D
f:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(E+f<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if F != 51 {
		s = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	s = r
h:
	t = s
i:
	if t == 0 {
		goto d
	}
	g = Fn165(m, l0)
	a = m.M
	if g == 0 {
		goto d
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G == 0 {
		d = g
		goto a
	}
	u = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if v == u {
		w = u
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = I
j:
	if w == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	d = 0
a:
	x = l0 + 88
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, z, 16915269)
	a = m.M
	goto c
e:
	c = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(c) {
		p = 0
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if y != 0 {
		n = 1
		o = j
		goto m
	}
	Fn3722(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(c) <= uint32(l+k))
	o = l
m:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(c))
l:
	m.G0 = c
	if p == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto i
}
func Fn262(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, z, l, n, o, p, A, B, q, e, r int32
	var C, D, E, f, F, s, G, t, u, g, H, v, I, w, J, x int32
	var d, y, K int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		d = 0
		goto a
	}
	q = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	if e != C {
		f = e
		goto f
	}
	D = Fn64(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G != r {
		t = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	t = s
h:
	u = t
i:
	if u == 0 {
		goto d
	}
	g = Fn261(m, l0)
	a = m.M
	if g == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H == 0 {
		d = g
		goto a
	}
	v = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if w == v {
		x = v
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = J
j:
	if x == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	d = 0
a:
	y = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = K + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, A, 16915269)
	a = m.M
	goto c
e:
	c = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(c) {
		p = 0
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		n = 1
		o = j
		goto m
	}
	Fn3722(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(c) <= uint32(l+k))
	o = l
m:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(c))
l:
	m.G0 = c
	if p == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto i
}
func Fn270(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var K, e, d, f, L, c, l, n, o, g, p, h, q, N, r, s int32
	var t, i, u, j, v, O, w, x, y, P, Q, z, b, A, R, B int32
	var S, C, D, T, E, U, V, W, F, X, k, G, H, I, J, Y int32
	_ = Y
	K = m.G0
	e = K - 16
	m.G0 = e
	if l2 == 0 {
		goto a
	}
	d = l2
	f = l1
f:
	if f != 1 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	switch L + -23 {
	case 0, 1, 3:
		goto a
	default:
		b = d
	case 4:
		o = d
		goto c
	case 5:
		t = d
		goto d
	}
b:
	if b != 0 {
		goto h
	}
	A = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if B == A {
		C = A
		goto i
	}
	S = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = S
i:
	if C == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
e:
	m.G0 = e + 16
	return
h:
	D = *(*int32)(unsafe.Add(a, uint32(b+32)))
	T = *(*int32)(unsafe.Add(a, uint32(b+28)))
	E = *(*int32)(unsafe.Add(a, uint32(b+24)))
	U = *(*int32)(unsafe.Add(a, uint32(b+20)))
	V = *(*int32)(unsafe.Add(a, _consts[7]))
	W = Fn142(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = W
	if l1&1 != 0 {
		goto j
	}
	F = 16858568
k:
	X = m.G0
	k = X - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e
	G = -5
	if E == G {
		goto l
	}
	H = E + 1
m:
	I = -5
	if D == I {
		goto n
	}
	J = D + 1
o:
	Y = Fn89(m, l0, V, U, H, T, J, F, e)
	a = m.M
	m.G0 = k + 16
	goto e
a:
	b = 0
	goto b
p:
	if f != 2 {
		b = c
		goto b
	}
	y = 8
	P = *(*int32)(unsafe.Add(a, uint32(c+y)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+y)))
	if Q != 9 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if z != 0 {
		d = z
		f = 2
		goto f
	}
	goto a
d:
	i = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if i == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if u < 1 {
		goto a
	}
	j = i + 8
	v = u
q:
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	w = Fn145(m, O, f)
	a = m.M
	if w != 0 {
		b = w
		goto b
	}
	x = v + -1
	if x == 0 {
		goto a
	}
	j = j + 4
	v = x
	goto q
c:
	g = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if g == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p < 1 {
		goto a
	}
	h = g + 8
	q = p
r:
	N = *(*int32)(unsafe.Add(a, uint32(h)))
	r = Fn145(m, N, f)
	a = m.M
	if r != 0 {
		b = r
		goto b
	}
	s = q + -1
	if s == 0 {
		goto a
	}
	h = h + 4
	q = s
	goto r
g:
	c = d
s:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != 25 {
		goto t
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if n == 0 {
		goto a
	}
	c = n
	goto s
t:
	switch l + -16 {
	case 0:
		goto p
	default:
		b = c
		goto b
	case 7, 8, 10:
		goto a
	case 11:
		o = c
		goto c
	case 12:
		t = c
		goto d
	}
j:
	F = 16858948
	goto k
l:
	H = G
	goto m
n:
	J = I
	goto o
}
func Fn315(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, j, k, F, l, n, o, p, G, H, q, f, I int32
	var J, K, g, L, r, N, s, t, u, v, O, P, Q, w, x, y int32
	var R, z, c, A, S, T, B, U, C, V, D, e, E, W int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		e = 0
		goto a
	}
	q = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != I {
		g = f
		goto h
	}
	J = Fn64(m, l0)
	a = m.M
	if J < 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = K
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(L+g<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if N != 22 {
		s = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	s = r
j:
	t = s
k:
	if t == 0 {
		goto d
	}
	u = l0 + 88
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + 1
	if v == 4000 {
		goto l
	}
	O = Fn4805(m)
	a = m.M
	P = Fn3721(m, O, 1)
	a = m.M
	if P == 0 {
		goto m
	}
l:
	Fn95(m, l0)
	a = m.M
m:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		goto e
	}
	w = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	y = Fn297(m, l0)
	a = m.M
	if y != 0 {
		c = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto e
	}
	z = Fn192(m, l0)
	a = m.M
	if z != 0 {
		c = z
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = x
e:
	c = 0
f:
	A = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = S + -1
	if c == 0 {
		goto d
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T == 0 {
		e = c
		goto a
	}
	B = 0
	U = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if C == B {
		D = B
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = V
n:
	if D == 0 {
		e = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
o:
	e = 0
a:
	E = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = W + -1
	return e
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, G, 16915269)
	a = m.M
	goto c
g:
	d = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(d) {
		p = 0
		goto p
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if F != 0 {
		n = 1
		o = j
		goto q
	}
	Fn3722(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(d) <= uint32(l+k))
	o = l
q:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(d))
p:
	m.G0 = d
	if p == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = f
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto k
}
func Fn350(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, c, j, k, z, l, n, o, p, A, B, q, e, r int32
	var C, D, E, f, F, s, G, t, u, g, H, v, I, w, J, x int32
	var d, y, K int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if B != 0 {
		d = 0
		goto a
	}
	q = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = 12
	C = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	if e != C {
		f = e
		goto f
	}
	D = Fn64(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	if G != r {
		t = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	t = s
h:
	u = t
i:
	if u == 0 {
		goto d
	}
	g = Fn165(m, l0)
	a = m.M
	if g == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H == 0 {
		d = g
		goto a
	}
	v = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if w == v {
		x = v
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = J
j:
	if x == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	d = 0
a:
	y = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = K + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, A, 16915269)
	a = m.M
	goto c
e:
	c = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(c) {
		p = 0
		goto l
	}
	z = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if z != 0 {
		n = 1
		o = j
		goto m
	}
	Fn3722(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(c) <= uint32(l+k))
	o = l
m:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(c))
l:
	m.G0 = c
	if p == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto i
}
func Fn353(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, b, c, i, j, y, k, l, n, o, z, A, p, B, e int32
	var q, C, D, E, f, F, r, G, s, t, H, u, I, v, J, w int32
	var d, x, K int32
	g = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[0]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if A != 0 {
		d = 0
		goto a
	}
	p = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	e = Fn191(m, l0)
	a = m.M
	if e == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if q != C {
		f = q
		goto f
	}
	D = Fn64(m, l0)
	a = m.M
	if D < 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = E
f:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(F+f<<2)))
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if G != 22 {
		s = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	s = r
h:
	t = s
i:
	if t == 0 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H == 0 {
		d = e
		goto a
	}
	u = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	v = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if v == u {
		w = u
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = J
j:
	if w == 0 {
		d = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
k:
	d = 0
a:
	x = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = K + -1
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, z, 16915269)
	a = m.M
	goto c
e:
	c = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(b+788)))
	j = 8192
	if uint32(i+j) < uint32(c) {
		o = 0
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if y != 0 {
		l = 1
		n = i
		goto m
	}
	Fn3722(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b+788)))
	l = base.B2i32(uint32(c) <= uint32(k+j))
	n = k
m:
	o = l & base.B2i32(uint32(n+-16384) <= uint32(c))
l:
	m.G0 = c
	if o == 0 {
		goto c
	}
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(p))) = B
	goto k
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	t = 0
	goto i
}
func Fn427(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, c, d, l, n, G, o, p, q, r, H, I, s, f, J int32
	var K, L, g, N, t, O, u, v, w, x, P, Q, R, y, S, h int32
	var T, z, A, U, i, V, W, b, B, X, Y, C, Z, D, aa, E int32
	var e, F, ab int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	if c != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if I != 0 {
		e = 0
		goto b
	}
	s = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if f != J {
		g = f
		goto h
	}
	K = Fn64(m, l0)
	a = m.M
	if K < 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = L
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(N+g<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(t)))
	if O != 35 {
		u = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	u = t
j:
	v = u
k:
	if v == 0 {
		goto f
	}
	w = l0 + 88
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + 1
	if x == 4000 {
		goto l
	}
	P = Fn4805(m)
	a = m.M
	Q = Fn3721(m, P, 1)
	a = m.M
	if Q == 0 {
		goto m
	}
l:
	Fn95(m, l0)
	a = m.M
m:
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		b = 0
		goto a
	}
	y = l0 + 8
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	h = 0
	T = Fn69(m, h, 16, l0, 16967169)
	a = m.M
	if T == h {
		goto c
	}
	z = Fn74(m, l0)
	a = m.M
	if z == 0 {
		goto c
	}
	A = 0
	U = Fn66(m, A, 34, l0)
	a = m.M
	if U == A {
		goto c
	}
	i = Fn110(m, l0, z, 2)
	a = m.M
	if i == 0 {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if V == 0 {
		b = i
		goto a
	}
n:
	W = Fn4117(m)
	a = m.M
	if W == 0 {
		b = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
a:
	B = l0 + 88
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = X + -1
	if b == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y == 0 {
		e = b
		goto b
	}
	C = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	D = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if D == C {
		E = C
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = aa
o:
	if E == 0 {
		e = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	e = 0
b:
	F = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + -1
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4116(m, H, 16915269)
	a = m.M
	goto e
g:
	d = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(c+788)))
	n = 8192
	if uint32(l+n) < uint32(d) {
		r = 0
		goto q
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if G != 0 {
		p = 1
		q = l
		goto r
	}
	Fn3722(m, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = base.B2i32(uint32(d) <= uint32(o+n))
	q = o
r:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(d))
q:
	m.G0 = d
	if r == 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(s))) = f
	goto p
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	v = 0
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(y))) = S
	b = h
	goto a
}
func Fn509(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var L, e, p, k, N, b, l, O, P, Q, q, r, c, R, s, t int32
	var S, u, T, v, w, U, x, y, z, V, d, A, B, C, f, g int32
	var n, W, D, o, X, Y, E, Z, F, aa, G, ab, H, h, I, J int32
	var K, i, j int32
	_ = U
	L = m.G0
	e = L - 16
	m.G0 = e
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 20190240 {
		goto h
	}
	if p != 20193232 {
		goto i
	}
h:
	k = e + 12
	N = m.G0
	b = N - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if l == 20193232 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if O&536870912 != 0 {
		goto a
	}
	P = Fn2627(m, l, 20193232)
	a = m.M
	if P != 0 {
		goto a
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	n = -1
f:
	m.G0 = b + 16
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	i = W
	j = n
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	m.G0 = e + 16
	return i
i:
	D = Fn504(m, l0, l1)
	a = m.M
	if D == 0 {
		goto j
	}
	i = D
	j = 1
	goto b
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Q != 20225472 {
		goto k
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if q != -1 {
		z = q
		goto g
	}
k:
	r = Fn2165(m, l1)
	a = m.M
	if r != -1 {
		z = r
		goto g
	}
	c = Fn4125(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if R == s {
		goto l
	}
	Fn4105(m, c)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	n = -1
	goto f
g:
	V = Fn1781(m, l0, l1, z, b+12)
	a = m.M
	if V != -3 {
		goto m
	}
	f = 0
	g = -1
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	n = g
	goto f
l:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t != 20193232 {
		goto n
	}
	v = 17036955
	w = s
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	U = Fn4103(m, w, v, b)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
	goto c
n:
	S = Fn2627(m, t, 20193232)
	a = m.M
	if S != 0 {
		goto p
	}
	u = 17036996
q:
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	v = u
	w = T
	goto o
p:
	u = 17036955
	goto q
m:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		A = 0
		f = A
		g = A
		goto d
	}
	B = 1
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < C {
		f = d
		g = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = C + 1
	f = d
	g = B
	goto d
j:
	o = 0
	X = *(*int32)(unsafe.Add(a, _consts[9]))
	Y = *(*int32)(unsafe.Add(a, _consts[0]))
	E = *(*int32)(unsafe.Add(a, uint32(Y+88)))
	if E == o {
		F = o
		goto r
	}
	Z = *(*int32)(unsafe.Add(a, uint32(E+4)))
	F = Z
r:
	aa = Fn4118(m, F, X)
	a = m.M
	if aa == 0 {
		i = o
		j = -1
		goto b
	}
	G = 0
	ab = *(*int32)(unsafe.Add(a, _consts[0]))
	H = ab + 88
	h = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G
	if h == G {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	K = 0
	i = K
	j = K
	goto b
}
func Fn516(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, c, j, k, e, b, l, n, o, f, g, h, p, q, r, s int32
	var d int32
	_, _, _ = j, o, r
	i = m.G0
	c = i - 16
	m.G0 = c
	if l2 == 512 {
		goto b
	}
	if l2 != 256 {
		goto c
	}
b:
	j = 0
	k = m.G0
	e = 16
	b = k - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961075
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 443
	l = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = Fn4108(m, l, n, 16879944, b)
	a = m.M
	m.G0 = b + e
	d = -1
a:
	m.G0 = c + 16
	return d
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(f+80)))
	if g == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h != 0 {
		goto e
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = Fn4103(m, q, 17045461, c)
	a = m.M
	d = -1
	goto a
e:
	s = m.T0[h].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	d = s
	goto a
}
func Fn714(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, B, C, D, d, E, n, o, p, q, F, h, i, r, G, e int32
	var s, t, H, u, f, v, w, j, I, x, J, y, g, k, z, K int32
	var l, A, L, c int32
	b = Fn507(m, l1)
	a = m.M
	if b == 0 {
		goto f
	}
	if b != 0 {
		goto g
	}
	Fn4147(m, 16960771, 714)
	a = m.M
c:
	u = -1
h:
	f = u
d:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	if f != -1 {
		g = f
		goto i
	}
f:
	j = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if x == j {
		y = j
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = J
j:
	if y != 0 {
		c = j
		goto a
	}
	g = -1
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	z = 0
	K = Fn644(m, l0, g)
	a = m.M
	if K < z {
		c = z
		goto a
	}
	l = 20198636
	if g <= k {
		c = l
		goto a
	}
	A = g - k
	if A == 0 {
		c = l
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	base.MemoryFill(m, L+k, int32(0), A)
	c = l
a:
	return c
g:
	B = *(*int32)(unsafe.Add(a, uint32(b+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&1 == 0 {
		D = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, D, 16951298)
		a = m.M
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(d)) {
		E = *(*int32)(unsafe.Add(a, uint32(b+12)))
		f = E * (1 - d&3)
		goto d
	}
	n = 3
	o = int32(uint32(d) >> (uint(n) % 32))
	p = d & n
	q = o<<2 + b
	F = *(*int32)(unsafe.Add(a, uint32(q+8)))
	h = F
	i = q + 4
	r = o + -1
k:
	if 3 < uint32(h) {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	e = G | h<<30
	s = r + -1
	if 0 < s {
		h = e
		i = i + -4
		r = s
		goto k
	}
	if e < 0 {
		goto l
	}
	f = e * (1 - p)
	goto d
b:
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, H, 16803312)
	a = m.M
	goto c
l:
	if uint32(p) < 2 {
		goto b
	}
	t = -2147483648
	if e == t {
		u = t
		goto h
	}
	goto b
	goto b
}
func Fn902(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, A, B, n, i, o, p, C, q, D, E, r, j, d, s int32
	var F, t, u, G, k, H, e, I, f, g, v, b, J, w, K, l int32
	var x, y, L, N, h int32
	_ = I
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if z&2 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, uint32(c+180)))
	n = B + -1
	i = A + n*28
	o = i + 91548
	if 10 < uint32(n) {
		goto e
	}
	p = i + 97240
f:
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if C == c {
		goto g
	}
	q = p
h:
	D = *(*int32)(unsafe.Add(a, uint32(q+16)))
	r = D
i:
	if r != 0 {
		goto j
	}
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if d&4096 != 0 {
		k = j
		goto c
	}
	if d&512 != 0 {
		t = d
		goto k
	}
	s = c + 84
	*(*int32)(unsafe.Add(a, uint32(s))) = d | 256
	Fn2199(m, c)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	t = F
k:
	if t&4096 != 0 {
		k = j
		goto c
	}
	u = 1
	G = Fn2667(m, c, u, u)
	a = m.M
	k = G
c:
	if k < 0 {
		h = j
		goto a
	}
j:
	H = m.G0
	e = H - 16
	m.G0 = e
	I = Fn2629(m, c, l1, e+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 1 {
		b = 0
		goto b
	}
	if f&1 != 0 {
		goto l
	}
	b = f
b:
	m.G0 = e + 16
	if b == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = *(*int32)(unsafe.Add(a, uint32(J+136)))
	if w != 0 {
		goto n
	}
	return b
a:
	return h
d:
	E = *(*int32)(unsafe.Add(a, uint32(c+132)))
	r = E
	goto i
e:
	p = o
	goto f
g:
	q = o
	goto h
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = Fn2167(m, L, l1)
	a = m.M
	h = N
	goto a
l:
	g = f & -2
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	b = g
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, K)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		h = l
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		h = l
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return l
}
func Fn904(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, k, l, f, n, o, e, g, p, q, h, i, c, j, b int32
	d = 20199428
	if uint32(l2+-4) < 4294967294 {
		b = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k != 20156008 {
		b = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l != 20156008 {
		b = d
		goto a
	}
	f = 8
	n = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	o = *(*int32)(unsafe.Add(a, uint32(l1+f)))
	e = Fn2162(m, n, o, 2)
	a = m.M
	if e != 1 {
		goto b
	}
	g = 12
	p = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	i = base.B2i32(p == q)
c:
	if base.B2i32(l2 == 2)^base.B2i32(i == 0) != 0 {
		goto d
	}
	c = 20150632
e:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	b = c
a:
	return b
b:
	h = 0
	if e < h {
		b = h
		goto a
	}
	i = e
	goto c
d:
	c = 20150616
	goto e
}
func Fn910(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, z, A, B, n, i, o, p, C, q, D, E, r, j, d, s int32
	var F, t, u, G, k, H, e, I, f, g, v, b, J, w, K, l int32
	var x, y, L, N, h int32
	_ = I
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if z&2 == 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, _consts[10]))
	B = *(*int32)(unsafe.Add(a, uint32(c+180)))
	n = B + -1
	i = A + n*28
	o = i + 91548
	if 10 < uint32(n) {
		goto e
	}
	p = i + 97240
f:
	C = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if C == c {
		goto g
	}
	q = p
h:
	D = *(*int32)(unsafe.Add(a, uint32(q+16)))
	r = D
i:
	if r != 0 {
		goto j
	}
	j = 0
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if d&4096 != 0 {
		k = j
		goto c
	}
	if d&512 != 0 {
		t = d
		goto k
	}
	s = c + 84
	*(*int32)(unsafe.Add(a, uint32(s))) = d | 256
	Fn2199(m, c)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(s)))
	t = F
k:
	if t&4096 != 0 {
		k = j
		goto c
	}
	u = 1
	G = Fn2667(m, c, u, u)
	a = m.M
	k = G
c:
	if k < 0 {
		h = j
		goto a
	}
j:
	H = m.G0
	e = H - 16
	m.G0 = e
	I = Fn2629(m, c, l1, e+12)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 1 {
		b = 0
		goto b
	}
	if f&1 != 0 {
		goto l
	}
	b = f
b:
	m.G0 = e + 16
	if b == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = *(*int32)(unsafe.Add(a, uint32(J+136)))
	if w != 0 {
		goto n
	}
	return b
a:
	return h
d:
	E = *(*int32)(unsafe.Add(a, uint32(c+132)))
	r = E
	goto i
e:
	p = o
	goto f
g:
	q = o
	goto h
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	N = Fn2167(m, L, l1)
	a = m.M
	h = N
	goto a
l:
	g = f & -2
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		b = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = v + 1
	b = g
	goto b
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, b, l0, K)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		h = l
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		h = l
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return l
}
func Fn920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	h := m.M
	var i, j, l, k, a, b, c, d, n, e, f, g, o, p, q, r int32
	if 1 <= l0 {
		j = 0
		l = l0
		k = l1 + 16
		a = j
		b = j
		c = j
		for {
			d = int32(*(*uint8)(unsafe.Add(h, uint32(k))))
			if d&32 == 0 {
				if d&64 == 0 {
					e = a + int32(uint32(d)>>7)
					f = b
					g = c
				} else {
					e = a
					f = b + 1
					g = c
				}
			} else {
				n = 1
				e = a
				f = int32(uint32(d)>>6)&n + b
				g = c + n
			}
			o = l + -1
			if o != 0 {
				l = o
				k = k + 1
				a = e
				b = f
				c = g
				continue
			}
			break
			break
		}
		p = e
		q = f
		r = g
	} else {
		i = 0
		p = i
		q = i
		r = i
	}
	*(*int32)(unsafe.Add(h, uint32(l2))) = r
	if l3 == 0 {
	} else {
		*(*int32)(unsafe.Add(h, uint32(l3))) = q
	}
	if l4 == 0 {
	} else {
		*(*int32)(unsafe.Add(h, uint32(l4))) = p
	}
	return
}
func Fn953(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, G, d, e, H, I, o, p, g, c, q, r, s, t, u, h int32
	var v, J, w, K, b, x, y, z, A, i, j, k, f, L, N, O int32
	var l, B, P, C, n, D, E int32
	if l2 != 0 {
		goto e
	}
	b = 20309452
a:
	if b == 0 {
		goto c
	}
	x = l0 + 48
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 1 {
		goto c
	}
	z = 16
	A = 0
	i = z
	j = A
	k = y
	f = A
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0+76)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+j+16))))
	if N&l1 == 0 {
		n = k
		D = f
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	l = *(*int32)(unsafe.Add(a, uint32(O+i)))
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < B {
		C = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = B + 1
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	C = P
h:
	*(*int32)(unsafe.Add(a, uint32(b+z+f<<2))) = l
	n = C
	D = f + 1
g:
	E = j + 1
	if E < n {
		i = i + 4
		j = E
		k = n
		f = D
		goto f
	}
c:
	return b
e:
	if !(-1 < l2) {
		Fn4147(m, 16960884, 40)
		a = m.M
		b = 0
		goto a
	}
	if 20 < uint32(l2) {
		goto i
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[10]))
	d = G + l2<<3
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12])))
	if e == F {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[13]))) = I + -1
	Fn2197(m, e)
	a = m.M
	g = e
j:
	*(*int32)(unsafe.Add(a, uint32(g+12))) = -1
	c = g
k:
	q = l2 << 2
	if q == 0 {
		goto l
	}
	base.MemoryFill(m, c+16, int32(0), q)
l:
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = c + -4
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | J&3
	w = r + 3824
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = K + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	b = c
	goto a
d:
	b = 0
	goto a
m:
	p = Fn4137(m)
	a = m.M
	if p != 0 {
		c = p
		goto k
	}
	goto d
b:
	o = Fn4222(m, 20216096, l2)
	a = m.M
	if o != 0 {
		g = o
		goto j
	}
	goto d
i:
	if 536870907 < uint32(l2) {
		goto m
	}
	goto b
	goto b
}
func Fn975(m *base.Module, l0 int32) float64 {
	a := m.M
	var d, k, e, f, l, n, o, g, p, A, q, h, i, b, r, s int32
	var t, B, u, C, v, w, D, x, E, y int32
	var F, j, G, z, c float64
	_ = G
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20158236 {
		goto d
	}
	k = 20158236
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
	F = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	return F
h:
	b = Fn974(m, l0)
	a = m.M
	if b == 0 {
		goto i
	}
	j = *(*float64)(unsafe.Add(a, uint32(b+16)))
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
	Fn2144(m, b)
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
	A = *(*int32)(unsafe.Add(a, uint32(g)))
	if A == k {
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
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if u == t {
		v = t
		goto m
	}
	C = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = C
m:
	if v != 0 {
		c = float64(-1)
		goto a
	}
	G = Fn1341(m, l0)
	a = m.M
	w = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if x == w {
		y = w
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = E
n:
	if y != 0 {
		goto o
	}
	z = float64(0)
p:
	c = z
	goto a
o:
	z = float64(-1)
	goto p
}
func Fn995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, c, e, h, i, d, j, k, f, b int32
	var l, n float64
	g = 0
	l = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	n = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, _consts[10]))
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
	Fn2197(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = base.F64_neg(n)
	*(*float64)(unsafe.Add(a, uint32(b+8))) = l
	return b
b:
	d = Fn2372(m, 24)
	a = m.M
	if d == 0 {
		j = *(*int32)(unsafe.Add(a, _consts[0]))
		k = Fn1132(m, j)
		a = m.M
		return k
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20158236
	f = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < f {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = f + 1
	b = d
	goto a
}
func Fn1023(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, v, i, j, k, l, f, n, w, o, x, p, q, y int32
	var z, d, r, A, B, C, s, g, t, u, e int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn2624(m, 20158932, c)
	a = m.M
	if b == c {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	if v&64 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(i+3836)))
	k = j + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	n = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l | w&3
	o = i + 3824
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = f
b:
	if b == 0 {
		e = c
		goto a
	}
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	q = Fn12685(m, h)
	a = m.M
	if -1 < q {
		goto d
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, z, 16900328)
	a = m.M
	g = y
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	if g != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		e = c
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		e = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return e
d:
	d = 0
	r = Fn3050(m, h, q, 1, d, d)
	a = m.M
	if r == d {
		s = d
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn3053(m, B, r, A)
	a = m.M
	s = C
g:
	g = s
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	e = b
	goto a
}
func Fn1025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, h, b, v, i, j, k, l, f, n, w, o, x, p, q, y int32
	var z, d, r, A, B, C, s, g, t, u, e int32
	c = 0
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn2624(m, 20159484, c)
	a = m.M
	if b == c {
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	if v&64 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[10]))
	j = *(*int32)(unsafe.Add(a, uint32(i+3836)))
	k = j + 4
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = b + -8
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	n = b + -4
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l | w&3
	o = i + 3824
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = x + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(k))) = f
b:
	if b == 0 {
		e = c
		goto a
	}
	if l0 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
c:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	q = Fn12685(m, h)
	a = m.M
	if -1 < q {
		goto d
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, z, 16900328)
	a = m.M
	g = y
e:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = g
	if g != 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		e = c
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		e = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return e
d:
	d = 0
	r = Fn3050(m, h, q, 1, d, d)
	a = m.M
	if r == d {
		s = d
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[10]))
	C = Fn3053(m, B, r, A)
	a = m.M
	s = C
g:
	g = s
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
	e = b
	goto a
}
func Fn1079(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, c, e, f, g, j, h, k, l, d int32
	i = m.G0
	b = i - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c == 0 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < e {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = e + 1
	d = c
a:
	m.G0 = b + 16
	return d
c:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
b:
	k = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4116(m, k, 17049292)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = l
	goto a
d:
	g = 0
	j = Fn2158(m, f, 20280032, b+12)
	a = m.M
	if j < g {
		d = g
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if h != 0 {
		d = h
		goto a
	}
	goto b
	goto b
}
func Fn1094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, b, k, s, t, l, n, o, i, u, c, e, v, w, x, f int32
	var y, z, A, p, j, B, d, g, C, D, E, h, q int32
	r = m.G0
	b = r - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if k == 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
		*(*int32)(unsafe.Add(a, uint32(b))) = y
		p = 17030143
		j = 0
		B = m.G0
		d = B - 16
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = b
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
		g = Fn4648(m, p, j)
		a = m.M
		if g < j {
			h = j
		} else {
			if g != 0 {
				C = *(*int32)(unsafe.Add(a, uint32(d)+12))
				*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
				if g != 1 {
					E = Fn4650(m, d+8, d+4, 0, g)
					a = m.M
					h = E
				} else {
					D = Fn4649(m, d+8, d+4)
					a = m.M
					h = D
				}
			} else {
				h = 20198636
			}
		}
		m.G0 = d + 16
		q = h
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = k
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = s
		l = 17037642
		n = 16
		o = b + n
		i = 0
		u = m.G0
		c = u - n
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c))) = o
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
		e = Fn4648(m, l, i)
		a = m.M
		if e < i {
			f = i
		} else {
			if e != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)+12))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
				if e != 1 {
					x = Fn4650(m, c+8, c+4, 0, e)
					a = m.M
					f = x
				} else {
					w = Fn4649(m, c+8, c+4)
					a = m.M
					f = w
				}
			} else {
				f = 20198636
			}
		}
		m.G0 = c + 16
		q = f
	}
	m.G0 = b + 32
	return q
}
func Fn1145(m *base.Module, l0 int32, l1 int32) int32 {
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
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = Fn4103(m, C, 17046154, h)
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
	Fn4237(m, 16913587, 16792816, 16859831, l1)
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
	Fn2144(m, b)
	a = m.M
	g = n
	goto b
f:
	H = Fn2158(m, l0, 20280248, c+12)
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
	k = Fn1558(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	if k == e {
		b = e
		goto a
	}
	I = Fn2171(m, l0, 20280248, k)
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
	Fn2144(m, i)
	a = m.M
	b = e
	goto a
c:
	O = Fn1567(m, u, l1)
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
	Fn2144(m, d)
	a = m.M
d:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, N, 16788341)
	a = m.M
	b = L
	goto a
h:
	l = 20198636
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
	Fn2144(m, f)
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
	Fn2144(m, f)
	a = m.M
	b = 0
	goto a
}
func Fn1249(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, s, t, f, u, g, v, w, x, h, d, b, i, j, k, l int32
	var y, n, z, o, p, q, c, r int32
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[20]))
	t = *(*int32)(unsafe.Add(a, _consts[0]))
	f = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if f == e {
		g = e
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(f+4)))
	g = u
b:
	v = Fn4118(m, g, s)
	a = m.M
	if v == 0 {
		goto c
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	h = x + 88
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = w
	b = *(*int32)(unsafe.Add(a, uint32(d+36)))
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
d:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		c = b
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		c = b
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = b
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	r = 0
e:
	return r
c:
	l = 0
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if n == l {
		o = l
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = z
f:
	if o != 0 {
		r = -1
		goto e
	}
	p = 20198636
	q = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < q {
		c = p
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = q + 1
	c = p
	goto a
}
func Fn1261(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, x, g, h, i, j, y, z, k, A, B, l, b, n int32
	var o, C, p, q, d, r, D, s, E, t, F, G, u, H, I, v int32
	var w int32
	e = 0
	f = -4
	c = l0 + f
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	g = x & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = y&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	z = *(*int32)(unsafe.Add(a, _consts[10]))
	k = z + 3824
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A + -1
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = B & 1
	l = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(l)))
	if b == e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = o
			if o != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(C+84)))
	q = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
	} else {
		r = -4
		D = *(*int32)(unsafe.Add(a, uint32(l0+r)))
		s = D & r
		*(*int32)(unsafe.Add(a, uint32(s))) = d
		E = 0
		*(*int32)(unsafe.Add(a, uint32(q))) = E
		t = d + 4
		F = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = F&3 | s
		G = *(*int32)(unsafe.Add(a, _consts[10]))
		u = G + 3824
		H = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = H + -1
	}
	I = *(*int32)(unsafe.Add(a, _consts[10]))
	v = I + 3752
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	if w < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = w + -1
	}
	Fn2375(m, l0+(p<<17>>31-base.B2i32(p&24 != 0))<<3)
	a = m.M
	return
}
func Fn1304(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, u, i, b, e, v, j, k, c, l, n, d, o, p, q int32
	var w, f, x, y, z, g, h, A, r int32
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if uint32(l2+-1) < 3 {
		goto d
	}
	t = Fn4245(m, 16785927, l2, 1, 3)
	a = m.M
	if t == 0 {
		return 0
	}
d:
	if l2 < 2 {
		goto e
	}
	u = 0
	i = *(*int32)(unsafe.Add(a, _consts[22]))
	b = Fn3052(m, 17018265)
	a = m.M
	if b != 0 {
		goto f
	}
	q = -1
g:
	if q < 0 {
		r = u
		goto h
	}
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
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
	A = Fn1285(m, s, 1, w, g, h)
	a = m.M
	r = A
h:
	return r
f:
	e = 0
	v = *(*int32)(unsafe.Add(a, _consts[23]))
	if i != 0 {
		goto k
	}
	j = v
l:
	k = 0
	c = Fn3416(m, b, j, 1, k, k)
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
	Fn2144(m, b)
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
	Fn2144(m, c)
	a = m.M
	d = e
	goto a
k:
	j = i
	goto l
i:
	z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = z
	h = f
	goto b
j:
	x = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = y
	h = x
	goto b
}
func Fn1347(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, b, f, o, p, q, r, s, c, d, e, t, u int32
	var g, v, h, w, i int32
	_ = s
	if l0 == 20182860 {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	j = 148
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	l = *(*int32)(unsafe.Add(a, _consts[24]))
	if k == l {
		goto c
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(d) < 2 {
		g = d
		goto e
	}
	e = 0
	t = Fn4245(m, 16802750, d, e, 1)
	a = m.M
	if t == e {
		i = e
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = u
e:
	if 1 <= g {
		goto g
	}
	h = 0
h:
	w = Fn1348(m, l0, h)
	a = m.M
	i = w
f:
	return i
c:
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 1
	if l2 == 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if o == 20190240 {
		goto i
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	c = 0
b:
	m.G0 = b + 16
	if c != 0 {
		goto a
	}
	return 0
d:
	if l2 == 0 {
		goto a
	}
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if p == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16802750
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn4103(m, r, 16806929, b)
	a = m.M
	c = q
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = v
	goto h
}
func Fn1354(m *base.Module, l0 float64, l1 int32, l2 int32) int32 {
	a := m.M
	var b, f, e float32
	var l, g, h, i, c, d, j, n, k, o, p int32
	b = base.F32_demote_f64(l0)
	if base.F64_eq(base.F64_abs(l0), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto b
	}
	if base.F32_ne(base.F32_abs(b), math.Float32frombits(uint32(0x7f800000))) == 0 {
		l = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, l, 16802984)
		a = m.M
		return -1
	}
b:
	if base.F64_eq(l0, l0) != 0 {
		e = b
		goto a
	}
	if base.I64_reinterpret_f64(l0)&2251799813685248 != 0 {
		e = b
		goto a
	}
	g = base.I32_reinterpret_f32(b)
	if g&4194303 != 0 {
		goto c
	}
	f = b
d:
	e = f
a:
	if l2 != 0 {
		goto e
	}
	h = 3
f:
	i = l1 + h
	c = base.I32_reinterpret_f32(e)
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(c)
	if l2 != 0 {
		goto g
	}
	d = -1
h:
	j = i + d
	n = int32(uint32(c) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(n)
	k = j + d
	o = int32(uint32(c) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(o)
	p = int32(uint32(c) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(k+d))) = uint8(p)
	return 0
c:
	f = base.F32_reinterpret_i32(g & -4194305)
	goto d
e:
	h = 0
	goto f
g:
	d = 1
	goto h
}
func Fn1405(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, f, r, i, b, j, s, t, k, u, l, n, c, v, d, o int32
	var p, e, q, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h != 0 {
		e = h
		goto b
	}
	f = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = *(*int32)(unsafe.Add(a, uint32(r+4)))
	if i == f {
		g = f
		goto c
	}
	b = i
e:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < j {
		goto f
	}
	if j == 1 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+28)))
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	k = t & -2
	u = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if uint32(k+u<<1+128) <= uint32(s) {
		goto d
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l != 0 {
		b = l
		goto e
	}
	g = f
c:
	return g
b:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
g:
	g = e
	goto c
d:
	n = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if n != 0 {
		e = n
		goto b
	}
	c = Fn4125(m)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn1401(m, v&-2)
	a = m.M
	if d != 0 {
		goto h
	}
	if c == 0 {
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
	Fn2144(m, c)
	a = m.M
i:
	if d == 0 {
		g = f
		goto c
	}
	e = d
	goto b
a:
	goto i
h:
	Fn4105(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b
	goto a
}
func Fn1419(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, E, b, o, p, F, g, j, G, c, k, H, I, J, q, r int32
	var d, K, s, t, L, u, N, v, w, O, x, y, z, P, e, A int32
	var B, C, h, i, l, D, Q, R, S, f int32
	_, _ = O, S
	n = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	p = Fn1414(m, o, l1, 1, b+12)
	a = m.M
	if p == -2 {
		f = n
		goto a
	}
	if p < 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = F
a:
	m.G0 = b + 16
	return f
g:
	g = *(*int32)(unsafe.Add(a, uint32(o+28)))
	if g == 0 {
		goto h
	}
	j = b + 12
	G = m.G0
	c = G - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if k == 20193232 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if H&536870912 != 0 {
		goto b
	}
	I = Fn2627(m, k, 20193232)
	a = m.M
	if I != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
e:
	m.G0 = c + 16
	if l < 0 {
		f = 0
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if D != 0 {
		f = D
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[9]))
	S = Fn4103(m, R, 16952024, b)
	a = m.M
	f = Q
	goto a
b:
	J = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if J != 20225472 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if q != -1 {
		z = q
		goto f
	}
i:
	r = Fn2165(m, l1)
	a = m.M
	if r != -1 {
		z = r
		goto f
	}
	d = Fn4125(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if K == s {
		goto j
	}
	Fn4105(m, d)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
	goto e
f:
	P = Fn1781(m, g, l1, z, c+12)
	a = m.M
	if P != -3 {
		goto k
	}
	h = 0
	i = -1
d:
	*(*int32)(unsafe.Add(a, uint32(j))) = h
	l = i
	goto e
j:
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if t != 20193232 {
		goto l
	}
	v = 17036955
	w = s
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	O = Fn4103(m, w, v, c)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	if y != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
l:
	L = Fn2627(m, t, 20193232)
	a = m.M
	if L != 0 {
		goto n
	}
	u = 17036996
o:
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	v = u
	w = N
	goto m
n:
	u = 17036955
	goto o
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		A = 0
		h = A
		i = A
		goto d
	}
	B = 1
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		h = e
		i = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = C + 1
	h = e
	i = B
	goto d
}
func Fn1493(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, g, h, b, c, d, e int32
	if l1 == 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if g&16 != 0 {
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, h, 16800105)
	a = m.M
	return -1
c:
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = l1
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < d {
		goto a
	}
	e = d + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if e != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	return 0
}
func Fn1573(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, j, k, l, f, b, n, o, p, q, c, d, g, h, r, s int32
	var e int32
	_, _ = k, p
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&2 == 0 {
		k = 0
		l = m.G0
		f = 16
		b = l - f
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16960581
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1095
		n = *(*int32)(unsafe.Add(a, _consts[0]))
		o = *(*int32)(unsafe.Add(a, _consts[2]))
		p = Fn4108(m, n, o, 16879944, b)
		a = m.M
		m.G0 = b + f
		return -1
	}
	if l0 != l3 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn1569(m, l0, 0, q)
	a = m.M
	if c != 0 {
		goto c
	}
	return -1
a:
	return e
b:
	if l3 != 0 {
		goto d
	}
	r = Fn1574(m, l0, l1, l2, 0)
	a = m.M
	return r
c:
	d = Fn1574(m, l0, l1, l2, c)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		e = d
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		e = d
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return d
d:
	s = Fn1574(m, l0, l1, l2, l3)
	a = m.M
	e = s
	goto a
}
func Fn1720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, c, d, e, g, h, i, j, k, l, n, o, b int32
	f = m.G0
	c = f - 16
	m.G0 = c
	d = l2 & 2147483647
	if l3 == 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, _consts[0]))
	if e != 0 {
		goto c
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 16
	return b
b:
	switch d {
	case 0:
		b = 20252432
		goto a
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	n = *(*int32)(unsafe.Add(a, _consts[8]))
	o = Fn4103(m, n, 16937683, c)
	a = m.M
	b = o
	goto a
c:
	g = Fn850(m, e, l0, l1, d, l3)
	a = m.M
	b = g
	goto a
e:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	l = Fn1719(m, l0, j, k)
	a = m.M
	b = l
	goto a
d:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = Fn561(m, h)
	a = m.M
	b = i
	goto a
}
func Fn1807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, K, o, g, h, p, q, r, i, s, L, t, j, k, N, O int32
	var P, u, c, Q, R, S, v, w, T, d, U, x, y, b, V, z int32
	var A, W, B, X, C, D, Y, E, F, G, H, I, l, J, n, Z int32
	var aa, ab, e int32
	_, _, _ = O, S, Y
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if K&32 != 0 {
		goto g
	}
	if f == 20193232 {
		goto h
	}
	o = 20193232
	g = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if g != 0 {
		goto i
	}
	h = f
j:
	if h != o {
		goto k
	}
	k = 1
d:
	if k == 0 {
		goto l
	}
h:
	N = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, N, 16792923)
	a = m.M
	return -1
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = v + 1
m:
	w = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = w + 1
n:
	T = m.G0
	d = T - 16
	m.G0 = d
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if U != 20225472 {
		goto o
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if x != -1 {
		n = x
		goto e
	}
o:
	y = Fn2165(m, l1)
	a = m.M
	if y != -1 {
		n = y
		goto e
	}
	b = Fn4125(m)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(b+4)))
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	if V == z {
		goto p
	}
	Fn4105(m, b)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, l1)
	a = m.M
f:
	I = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < I {
		e = -1
		goto a
	}
	l = -1
	J = I + l
	*(*int32)(unsafe.Add(a, uint32(l2))) = J
	if J != 0 {
		e = l
		goto a
	}
	Fn2144(m, l2)
	a = m.M
	e = l
a:
	m.G0 = d + 16
	return e
l:
	O = 0
	P = m.G0
	u = 16
	c = P - u
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2799
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = Fn4108(m, Q, R, 16879944, c)
	a = m.M
	m.G0 = c + u
	return -1
c:
	k = j
	goto d
i:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if r < 1 {
		j = q
		goto c
	}
	i = g + 16
	s = r
q:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if L == o {
		goto r
	}
	t = s + -1
	if t == 0 {
		j = q
		goto c
	}
	i = i + 4
	s = t
	goto q
s:
	j = 0
	goto c
k:
	p = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if p != 0 {
		h = p
		goto j
	}
	goto s
r:
	k = 1
	goto d
e:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if Z != 20193444 {
		goto t
	}
	aa = Fn1805(m, l0, l1, n, l2)
	a = m.M
	e = aa
	goto a
p:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A != 20193232 {
		goto u
	}
	C = 17036955
	D = z
v:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	Y = Fn4103(m, D, C, d)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
	goto b
u:
	W = Fn2627(m, A, 20193232)
	a = m.M
	if W != 0 {
		goto w
	}
	B = 17036996
x:
	X = *(*int32)(unsafe.Add(a, _consts[8]))
	C = B
	D = X
	goto v
w:
	B = 17036955
	goto x
t:
	ab = Fn1806(m, l0, l1, n, l2)
	a = m.M
	e = ab
	goto a
}
func Fn1843(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, q, r, f, b, s, t, u, d, c, g, h, i, j, e int32
	var k, v, l, w, n int32
	_, _ = q, u
	if l0 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&32 != 0 {
		goto b
	}
a:
	q = 0
	r = m.G0
	f = 16
	b = r - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4552
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = Fn4108(m, s, t, 16879944, b)
	a = m.M
	m.G0 = b + f
	return 0
b:
	d = 0
	c = Fn1844(m, l0, d)
	a = m.M
	if c == d {
		n = d
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(g+3836)))
	i = h + 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = c + -8
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	k = c + -4
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j | v&3
	l = g + 3824
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	n = c
c:
	return n
}
func Fn1854(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, g, n, b, h, c, i, j, o, p, d, k, e int32
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20190240 {
		goto d
	}
	if f != 20193232 {
		goto e
	}
d:
	l = Fn1825(m, l0, l1, 1, 0)
	a = m.M
	d = l
b:
	if d != 0 {
		e = 0
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = k + 1
f:
	e = l0
c:
	return e
e:
	g = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	h = Fn2158(m, l1, 20292876, b+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if c == g {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	m.G0 = b + 16
	if h < 0 {
		e = g
		goto c
	}
	if h != 0 {
		o = Fn1825(m, l0, l1, 1, 0)
		a = m.M
		d = o
		goto b
	}
	p = Fn1838(m, l0, l1, 1)
	a = m.M
	d = p
	goto b
}
func Fn1882(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, I, h, i, r, J, K, L, N, s, e, o, O, b, p, P int32
	var Q, R, t, u, d, S, v, w, T, x, U, y, z, V, A, B int32
	var C, W, f, D, E, F, j, k, l, n, q, G, H, c int32
	_ = V
	g = 0
	I = m.G0
	h = I - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if i == g {
		c = g
		goto a
	}
	r = 4
	J = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&r == 0 {
		c = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if L != 2 {
		c = g
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	s = 16
	e = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	o = h + 12
	O = m.G0
	b = O - s
	m.G0 = b
	p = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if p == 20193232 {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if P&536870912 != 0 {
		goto b
	}
	Q = Fn2627(m, p, 20193232)
	a = m.M
	if Q != 0 {
		goto b
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	l = -1
e:
	m.G0 = b + 16
	if l != 1 {
		c = l
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(h)+12))
	q = Fn2162(m, n, N, 2)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		c = q
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		c = q
		goto a
	}
	Fn2144(m, n)
	a = m.M
	c = q
a:
	m.G0 = h + 16
	return c
b:
	R = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if R != 20225472 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if t != -1 {
		C = t
		goto f
	}
g:
	u = Fn2165(m, e)
	a = m.M
	if u != -1 {
		C = u
		goto f
	}
	d = Fn4125(m)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	if S == v {
		goto h
	}
	Fn4105(m, d)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	l = -1
	goto e
f:
	W = Fn1781(m, i, e, C, b+12)
	a = m.M
	if W != -3 {
		goto i
	}
	j = 0
	k = -1
d:
	*(*int32)(unsafe.Add(a, uint32(o))) = j
	l = k
	goto e
h:
	w = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if w != 20193232 {
		goto j
	}
	y = 17036955
	z = v
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	V = Fn4103(m, z, y, b)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
j:
	T = Fn2627(m, w, 20193232)
	a = m.M
	if T != 0 {
		goto l
	}
	x = 17036996
m:
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	y = x
	z = U
	goto k
l:
	x = 17036955
	goto m
i:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		D = 0
		j = D
		k = D
		goto d
	}
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < F {
		j = f
		k = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = F + 1
	j = f
	k = E
	goto d
}
func Fn1888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, e, c, d, f, g, h, i, j, r, k, s, l, n, o, p int32
	var q int32
	b = Fn571(m, l0)
	a = m.M
	if b == 0 {
		return -1
	}
	e = Fn572(m, b)
	a = m.M
	if e != 0 {
		goto c
	}
	i = 1
d:
	j = 0
	r = *(*int32)(unsafe.Add(a, _consts[0]))
	k = *(*int32)(unsafe.Add(a, uint32(r+88)))
	if k == j {
		l = j
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = s
e:
	if l != 0 {
		goto f
	}
	n = i
g:
	o = n
h:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	return o
c:
	c = e
i:
	d = Fn577(m, l1, c)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	if d <= 0 {
		o = d
		goto h
	}
	h = Fn572(m, b)
	a = m.M
	if h != 0 {
		c = h
		goto i
	}
	i = d
	goto d
f:
	n = -1
	goto g
}
func Fn1934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, r, f, b, s, t, u, d, c, g, h, i, j, e int32
	var k, v, l, w, n int32
	_, _ = q, u
	if l0 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&32 != 0 {
		goto b
	}
a:
	q = 0
	r = m.G0
	f = 16
	b = r - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16960634
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4552
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, _consts[2]))
	u = Fn4108(m, s, t, 16879944, b)
	a = m.M
	m.G0 = b + f
	return 0
b:
	d = 0
	c = Fn1844(m, l0, d)
	a = m.M
	if c == d {
		n = d
		goto c
	}
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(g+3836)))
	i = h + 4
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	e = c + -8
	*(*int32)(unsafe.Add(a, uint32(j))) = e
	k = c + -4
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j | v&3
	l = g + 3824
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	n = c
c:
	return n
}
func Fn1946(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, f, B, k, C, l, g, D, E, h, F, G, n, H, o, c int32
	var b, p, I, q, J, K, i, r, s, t, u, v, w, j, x, L int32
	var y, N, d, e, z int32
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if A != 20193232 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if B != 0 {
		goto e
	}
	if f != 20193232 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < k {
		z = l1
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = k + 1
	return l1
f:
	return z
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if g == 20193232 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if D&536870912 != 0 {
		goto c
	}
	E = Fn2627(m, g, 20193232)
	a = m.M
	if E != 0 {
		goto c
	}
	e = 20199428
d:
	z = e
	goto f
e:
	if f == 20190240 {
		goto i
	}
	if f != 20193232 {
		goto b
	}
i:
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if C != 0 {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(l <= 1073741823) {
		return l0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = l + 1
	return l0
c:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 20193232 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if F&536870912 != 0 {
		goto g
	}
	G = Fn2627(m, h, 20193232)
	a = m.M
	if G == 0 {
		e = 20199428
		goto d
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n != 20193232 {
		goto j
	}
	o = 1
k:
	c = 0
	b = Fn1844(m, l0, o)
	a = m.M
	if b == c {
		d = c
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p == 20190240 {
		goto l
	}
	if p != 20193232 {
		goto m
	}
l:
	I = Fn1825(m, b, l1, 1, 0)
	a = m.M
	i = I
h:
	if i == 0 {
		goto n
	}
o:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		d = c
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		d = c
		goto a
	}
	Fn2144(m, b)
	a = m.M
	e = 0
	goto d
j:
	H = Fn2627(m, n, 20193232)
	a = m.M
	o = base.B2i32(H != 0)
	goto k
a:
	e = d
	goto d
n:
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	x = b + -4
	L = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | L&3
	y = t + 3824
	N = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	d = b
	goto a
m:
	q = Fn2174(m, l1, 20292876)
	a = m.M
	if q < 0 {
		goto o
	}
	if q != 0 {
		J = Fn1825(m, b, l1, 1, 0)
		a = m.M
		i = J
		goto h
	}
	K = Fn1838(m, b, l1, 1)
	a = m.M
	i = K
	goto h
}
func Fn1974(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var j, c, k, d, a, f, e, g, l, n, h, o, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l3 == 0 {
		goto b
	}
	k = *(*int32)(unsafe.Add(b, uint32(l3+8)))
	d = k + l2
a:
	a = 0
	f = Fn4244(m, l1, l2, a, l3, 20195172, 1, 2, a, a, c+8)
	b = m.M
	if f == a {
		i = a
		goto c
	}
	e = f
	g = d
d:
	l = *(*int32)(unsafe.Add(b, uint32(e)))
	if g == 1 {
		h = 20198636
		goto e
	}
	n = *(*int32)(unsafe.Add(b, uint32(e+4)))
	h = n
e:
	o = Fn1824(m, l0, l, h)
	b = m.M
	i = o
c:
	m.G0 = c + 16
	return i
b:
	if l1 == 0 {
		d = l2
		goto a
	}
	if 2 <= uint32(l2+-1) {
		d = l2
		goto a
	}
	e = l1
	g = l2
	goto d
}
func Fn1992(m *base.Module, l0 int32) {
	a := m.M
	var b, c, f, d, w, g, h, i, j, x, k, y, z, l, A, B int32
	var C, n, D, E, o, p, e, q, F, r, G, s, H, I, t, J int32
	var K, u, v int32
	b = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c&1 != 0 {
		n = c
	} else {
		f = -4
		d = l0 + f
		w = *(*int32)(unsafe.Add(a, uint32(d)))
		g = w & f
		h = l0 + -8
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(g))) = i
		j = i + 4
		x = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = x&3 | g
		k = 1
		*(*int32)(unsafe.Add(a, uint32(b))) = c | k
		y = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = y
		z = *(*int32)(unsafe.Add(a, _consts[10]))
		l = z + 3824
		A = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = A + -1
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = B & k
		Fn515(m, l0+16)
		a = m.M
		C = *(*int32)(unsafe.Add(a, uint32(b)))
		n = C
	}
	if n&2 == 0 {
	} else {
		D = *(*int32)(unsafe.Add(a, uint32(l0+40)))
		Fn2365(m, D)
		a = m.M
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = *(*int32)(unsafe.Add(a, uint32(E+84)))
	p = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		q = -4
		F = *(*int32)(unsafe.Add(a, uint32(l0+q)))
		r = F & q
		*(*int32)(unsafe.Add(a, uint32(r))) = e
		G = 0
		*(*int32)(unsafe.Add(a, uint32(p))) = G
		s = e + 4
		H = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = H&3 | r
		I = *(*int32)(unsafe.Add(a, _consts[10]))
		t = I + 3824
		J = *(*int32)(unsafe.Add(a, uint32(t)))
		*(*int32)(unsafe.Add(a, uint32(t))) = J + -1
	}
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	u = K + 3752
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	if v < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	}
	Fn2375(m, l0+(o<<17>>31-base.B2i32(o&24 != 0))<<3)
	a = m.M
	return
}
func Fn2030(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, t, b, u, v, f, w, G, k, H, l, x, y, I, z, J int32
	var K, A, n, B, L, d, g, o, c, p, C, D, h, q, r, e int32
	var i, N, O, j, s, P, Q, R, S, T, U, E int32
	F = m.G0
	t = 16
	b = F - t
	m.G0 = b
	u = b + 12
	v = b + 8
	f = b + 4
	w = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	if w != 20198636 {
		goto g
	}
	l = 1
h:
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	x = l
i:
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if y != 20198636 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = x >> 31 & 2147483647
k:
	z = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if z != 20198636 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J>>31 ^ 2147483647
m:
	n = 0
b:
	if 0 <= n {
		goto n
	}
	E = -1
o:
	m.G0 = b + 16
	return E
n:
	B = l0 + 28
	L = *(*int32)(unsafe.Add(a, uint32(B)))
	d = *(*int32)(unsafe.Add(a, uint32(L)))
	g = b + 12
	o = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if -1 < p {
		goto p
	}
	C = p + d
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if -1 < C {
		goto c
	}
	D = c >> 31
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = D
c:
	h = *(*int32)(unsafe.Add(a, uint32(o)))
	if -1 < h {
		goto r
	}
	q = h + d
	*(*int32)(unsafe.Add(a, uint32(o))) = q
	if -1 < q {
		e = q
		goto d
	}
	r = c >> 31
s:
	*(*int32)(unsafe.Add(a, uint32(o))) = r
	e = r
d:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if -1 < c {
		goto t
	}
	if e < i {
		goto u
	}
	j = 0
a:
	s = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	P = *(*int32)(unsafe.Add(a, uint32(s)))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(R))) = j
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = S + Q*P
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = T * U
	E = 0
	goto o
e:
	n = A
	goto b
g:
	G = Fn3784(m, w, f)
	a = m.M
	if G == 0 {
		A = -1
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if k == -2147483648 {
		l = -2147483647
		goto h
	}
	if k != 0 {
		x = k
		goto i
	}
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, H, 16875844)
	a = m.M
	n = -1
	goto b
f:
	A = -1
	goto e
j:
	I = Fn3784(m, y, u)
	a = m.M
	if I == 0 {
		goto f
	}
	goto k
l:
	K = Fn3784(m, z, v)
	a = m.M
	if K != 0 {
		goto m
	}
	goto f
p:
	if p < d {
		goto c
	}
	D = c>>31 + d
	goto q
r:
	if h < d {
		e = h
		goto d
	}
	r = c>>31 + d
	goto s
t:
	if i < e {
		goto v
	}
	j = 0
	goto a
u:
	N = base.I32_div_s(i+(e^-1), 0-c)
	j = N + 1
	goto a
v:
	O = base.I32_div_s(e+(i^-1), c)
	j = O + 1
	goto a
}
func Fn2069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, c, g, h, q, b, r, d, s, t, u, v, w, i, x, j int32
	var y, z, k, A, l, n, o, B, C, p, D, f int32
	_, _ = w, A
	e = m.G0
	c = *(*int32)(unsafe.Add(a, _consts[0]))
	g = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(g) <= uint32(e) {
		goto a
	}
	if uint32(e) < uint32(g+-16384) {
		goto a
	}
	h = 16799795
	q = m.G0
	b = q - 112
	m.G0 = b
	r = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if uint32(b) < uint32(r) {
		goto c
	}
	d = c + 44
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if s != 0 {
		j = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	t = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = h
	u = base.I32_div_s(t-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	v = *(*int32)(unsafe.Add(a, _consts[25]))
	w = Fn4108(m, c, v, 16857192, b+16)
	a = m.M
	i = -1
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = x + i
	j = i
d:
	m.G0 = b + 112
	if j != 0 {
		f = 0
		goto b
	}
a:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == l {
		f = l
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(n+8))))
	if B&32 != 0 {
		p = 0
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = C
e:
	D = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, p, l1, l2&2147483647, l3)
	a = m.M
	f = D
b:
	m.G0 = e
	return f
c:
	y = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	z = base.I32_div_s(y-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	k = b + 32
	A = Fn12657(m, k, 80, 16857148, b)
	a = m.M
	Fn4734(m, 16893317, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn2081(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, c, p, h, q, i, j, r, s, t, k, u, K, v, l, n int32
	var L, w, x, N, O, y, P, z, A, Q, R, e, B, C, d, D int32
	var S, T, E, U, F, V, G, W, X, Y, Z, aa, ab, ac, H, o int32
	var ad, b, f, ae, af, ag, g, I int32
	J = m.G0
	c = J - 16
	m.G0 = c
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if h == 20198044 {
		goto c
	}
	q = 20198044
	i = *(*int32)(unsafe.Add(a, uint32(h+172)))
	if i != 0 {
		goto f
	}
	j = h
g:
	if j != q {
		goto h
	}
	n = 1
d:
	if n == 0 {
		goto i
	}
c:
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	w = *(*int32)(unsafe.Add(a, uint32(L)))
	x = Fn12685(m, w)
	a = m.M
	if -1 < x {
		goto j
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, O, 16900328)
	a = m.M
	z = N
k:
	I = z
l:
	m.G0 = c + 16
	return I
i:
	A = 20290836
	Q = 0
	R = m.G0
	e = R - 16
	m.G0 = e
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	C = *(*int32)(unsafe.Add(a, uint32(B+56)))
	if C == Q {
		goto m
	}
	d = C
n:
	D = int32(*(*int8)(unsafe.Add(a, uint32(d+38))))
	if 2 < D {
		goto o
	}
	if D == 1 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+28)))
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	E = T & -2
	U = *(*int32)(unsafe.Add(a, uint32(E+120)))
	if uint32(E+U<<1+128) <= uint32(S) {
		goto e
	}
o:
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if F != 0 {
		d = F
		goto n
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(B+8)))
	G = V + 3844
p:
	W = *(*int32)(unsafe.Add(a, uint32(G)))
	X = Fn508(m, W, A, e+12)
	a = m.M
	if X != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4111(m, Y, A)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(e)+12))
	m.G0 = e + 16
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(c))) = Z
	H = 17026868
	o = 0
	ad = m.G0
	b = ad - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	f = Fn4648(m, H, o)
	a = m.M
	if f < o {
		g = o
		goto a
	}
	if f != 0 {
		goto r
	}
	g = 20198636
a:
	m.G0 = b + 16
	I = g
	goto l
b:
	n = l
	goto d
f:
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if t < 1 {
		l = s
		goto b
	}
	k = i + 16
	u = t
s:
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if K == q {
		goto t
	}
	v = u + -1
	if v == 0 {
		l = s
		goto b
	}
	k = k + 4
	u = v
	goto s
u:
	l = 0
	goto b
h:
	r = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if r != 0 {
		j = r
		goto g
	}
	goto u
t:
	n = 1
	goto d
j:
	y = 0
	P = Fn3050(m, w, x, 1, y, y)
	a = m.M
	z = P
	goto k
e:
	G = d + 16
	goto p
r:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ae
	if f == 1 {
		af = Fn4649(m, b+8, b+4)
		a = m.M
		g = af
		goto a
	}
	ag = Fn4650(m, b+8, b+4, 0, f)
	a = m.M
	g = ag
	goto a
}
func Fn2125(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, n, s, t, u, v, V, W, w, x, X, Y, y, o, p, Z int32
	var c, aa, z, g, ab, ac, b, A, ad, h, i, ae, af, B, d, C int32
	var D, E, F, G, q, H, ag, I, ah, r, J, K, L, N, ai, j int32
	var aj, ak, al, am, an, ao, ap, O, k, aq, P, Q, R, S, T, ar int32
	var U, as, l int32
	var f, at int64
	_ = ap
	e = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	s = 1
	t = int32(uint32(n)>>14)&s + base.B2i32(n&24 != e)
	u = 3
	v = t << (uint(u) % 32)
	V = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	w = (V + W*s + u) & -4
	if n&4 == e {
		o = w
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	X = *(*int32)(unsafe.Add(a, uint32(x+16)))
	Y = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = X + Y
	o = w + y<<2 + (y+3)&-4 + 4
c:
	p = Fn2372(m, o+v)
	a = m.M
	if p != 0 {
		goto d
	}
	Z = Fn4137(m)
	a = m.M
	b = Z
e:
	if b == 0 {
		l = e
		goto a
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+17))) = f
	*(*int64)(unsafe.Add(a, uint32(b+12))) = f
	*(*int64)(unsafe.Add(a, uint32(b+28))) = f
	*(*int64)(unsafe.Add(a, uint32(b+36))) = f
	*(*int64)(unsafe.Add(a, uint32(b+44))) = f
	A = b + 8
	ad = 0
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26])))
	if i == ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[26]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[27]))) = af + -1
	Fn2197(m, i)
	a = m.M
	d = i
g:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[10]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	q = d + -8
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	H = d + -4
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ag&3
	*(*int32)(unsafe.Add(a, uint32(d+28))) = C
	*(*int32)(unsafe.Add(a, uint32(d+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(d+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(d+8))) = C
	I = D + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = q
	r = d
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = r
	if r != 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < J {
		l = e
		goto a
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = K
	if K != 0 {
		l = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
a:
	return l
d:
	if t == 0 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
j:
	c = p + v
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if aa&64 == 0 {
		goto k
	}
	Fn4218(m, c)
	a = m.M
k:
	z = o + -8
	if z == 0 {
		goto l
	}
	base.MemoryFill(m, c+8, int32(0), z)
l:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ab != 0 {
		goto m
	}
	if 1073741823 < g {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
n:
	Fn2197(m, c)
	a = m.M
o:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if ac&4 == 0 {
		goto p
	}
	Fn1893(m, c, l0)
	a = m.M
p:
	b = c
	goto e
m:
	if 1073741823 < g {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = g + 1
q:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	goto o
f:
	B = Fn4220(m, 20190240)
	a = m.M
	if B != 0 {
		d = B
		goto g
	}
	Fn1777(m, 20193444)
	a = m.M
	r = 0
	goto h
i:
	L = 2
	N = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = m.G0
	j = ai - 16
	m.G0 = j
	aj = *(*int32)(unsafe.Add(a, uint32(N+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(aj+87))))
	if ak&32 != 0 {
		goto r
	}
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, al, 16782744)
	a = m.M
b:
	m.G0 = j + 16
	k = b + -8
	aq = *(*int32)(unsafe.Add(a, uint32(k)))
	if aq == 0 {
		goto s
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	am = *(*int32)(unsafe.Add(a, _consts[10]))
	an = *(*int32)(unsafe.Add(a, uint32(am)+uint32(_consts[28])))
	if an == 0 {
		*(*int32)(unsafe.Add(a, uint32(j))) = L
		ao = *(*int32)(unsafe.Add(a, _consts[5]))
		ap = Fn4103(m, ao, 16958445, j)
		a = m.M
		goto b
	}
	O = N + 16
	at = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(O))) = at | int64(1)<<(uint(base.I64_extend_i32_u(L))%64)
	goto b
t:
	l = b
	goto a
s:
	P = *(*int32)(unsafe.Add(a, _consts[10]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = k
	T = b + -4
	ar = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ar&3
	U = P + 3824
	as = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = k
	goto t
}
func Fn2154(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, n, o, p, q, g, r, h, s, t, u, c, i, j, v int32
	var f, k, l, d int32
	_ = q
	e = 0
	b = Fn2153(m, l0)
	a = m.M
	if b == e {
		d = e
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+16))))
	if n&64 == 0 {
		goto d
	}
	return b
a:
	return d
d:
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if p&16 != 0 {
		goto e
	}
	q = Fn4136(m)
	a = m.M
	c = 0
b:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	if c == 0 {
		d = e
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	f = Fn3082(m, c+16, v, 0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		d = f
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = f
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = f
	goto a
e:
	g = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if g&64 == 0 {
		goto f
	}
	if g&32 == 0 {
		goto g
	}
	h = b + 20
h:
	s = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = Fn740(m, h, s)
	a = m.M
	c = t
	goto b
f:
	u = Fn3099(m, b, 16936819, 128)
	a = m.M
	c = u
	goto b
g:
	r = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = r
	goto h
}
func Fn2163(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, f, g, h, i, j, k, d, l, n, o, b int32
	if l0 == 20150616 {
		return 1
	}
	e = 0
	if l0 == 20150632 {
		b = e
		goto a
	}
	if l0 == 20198636 {
		b = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if f == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+36)))
	if g != 0 {
		d = g
		goto b
	}
c:
	h = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if h == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i != 0 {
		d = i
		goto b
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if j != 0 {
		goto e
	}
	return 1
a:
	return b
b:
	l = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	n = 1
	if l < n {
		goto f
	}
	o = n
g:
	b = o
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k == 0 {
		b = 1
		goto a
	}
	d = k
	goto b
f:
	o = l
	goto g
}
func Fn2165(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, c, b, h, u, v, w, x, i, e, j, k, y, l, z, A int32
	var n, o, d, p, B, q, r, C, f, s, D, E, F, G, H, g int32
	_ = H
	t = m.G0
	c = t - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if h == 0 {
		goto e
	}
	u = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	g = u
a:
	m.G0 = c + 16
	return g
e:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if v&2 == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	x = *(*int32)(unsafe.Add(a, uint32(b+180)))
	i = x + -1
	e = w + i*28
	j = e + 91548
	if 10 < uint32(i) {
		goto g
	}
	k = e + 97240
h:
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[11])))
	if y == b {
		goto i
	}
	l = k
j:
	z = *(*int32)(unsafe.Add(a, uint32(l+16)))
	n = z
k:
	if n != 0 {
		goto b
	}
	o = 0
	d = *(*int32)(unsafe.Add(a, uint32(b+84)))
	if d&4096 != 0 {
		f = o
		goto c
	}
	if d&512 != 0 {
		q = d
		goto l
	}
	p = b + 84
	*(*int32)(unsafe.Add(a, uint32(p))) = d | 256
	Fn2199(m, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(p)))
	q = B
l:
	if q&4096 != 0 {
		f = o
		goto c
	}
	r = 1
	C = Fn2667(m, b, r, r)
	a = m.M
	f = C
c:
	if f < 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if s == 0 {
		goto b
	}
	D = m.T0[s].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	g = D
	goto a
d:
	g = -1
	goto a
b:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	H = Fn4103(m, G, 17045220, c)
	a = m.M
	goto d
f:
	A = *(*int32)(unsafe.Add(a, uint32(b+132)))
	n = A
	goto k
g:
	k = j
	goto h
i:
	l = j
	goto j
}
func Fn2168(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, N, O, s, P, t, Q, u, R, v, b, o, d, S, w, p int32
	var q, T, h, U, x, V, e, y, z, f, i, A, B, C, r, D int32
	var W, X, E, F, Y, g, Z, aa, ab, ac, ad, c, j, ae, af, ag int32
	var ah, G, H, I, ai, aj, J, k, K, L, l int32
	n = 0
	N = *(*int32)(unsafe.Add(a, _consts[19]))
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if s == n {
		t = n
		goto h
	}
	P = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = P
h:
	Q = Fn4118(m, t, N)
	a = m.M
	if Q == 0 {
		l = n
		goto b
	}
	u = 0
	R = *(*int32)(unsafe.Add(a, _consts[0]))
	v = R + 88
	b = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[19]))
	if b == o {
		c = o
		goto a
	}
	if d == 0 {
		c = o
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+4)))
	w = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if w&67108864 == 0 {
		goto i
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[0]))
	T = Fn3721(m, q, 2)
	a = m.M
	if T == p {
		goto j
	}
	h = q + 88
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	V = *(*int32)(unsafe.Add(a, _consts[25]))
	e = Fn3052(m, 16924155)
	a = m.M
	if e == x {
		goto e
	}
	Fn4107(m, q, V, e)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	f = 0
	Fn4119(m, 16924106, f)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = U
	if i == f {
		c = f
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < A {
		c = f
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	if B != 0 {
		c = f
		goto a
	}
	Fn2144(m, i)
	a = m.M
	j = 0
f:
	if j == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if ae != 0 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if af != 0 {
		goto c
	}
	ag = Fn2171(m, b, 20294932, l1)
	a = m.M
	if ag != 0 {
		goto k
	}
	ah = Fn2171(m, b, 20295528, l0)
	a = m.M
	if ah == 0 {
		goto c
	}
k:
	G = 1
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		l = G
		goto b
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		l = G
		goto b
	}
	Fn2144(m, b)
	a = m.M
	return 1
b:
	return l
c:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[0]))
	J = aj + 88
	k = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = b
	if k == ai {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = L
	if L != 0 {
		goto g
	}
	Fn2144(m, k)
	a = m.M
g:
	l = u
	goto b
a:
	j = c
	goto f
i:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if Y&64 != 0 {
		goto l
	}
	g = b
m:
	Z = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z+84)))
	if -1 < aa {
		goto d
	}
	if -1 < w {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if ab&1073741824 == 0 {
		goto d
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if ac&64 == 0 {
		goto d
	}
	ad = Fn2627(m, g, d)
	a = m.M
	j = ad
	goto f
j:
	C = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if C < 1 {
		c = p
		goto a
	}
	r = d + 16
	D = C
n:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	X = Fn4118(m, b, W)
	a = m.M
	if X != 0 {
		goto o
	}
	E = D + -1
	if E == 0 {
		c = p
		goto a
	}
	r = r + 4
	D = E
	goto n
o:
	j = 1
	goto f
d:
	c = base.B2i32(g == d)
	goto a
l:
	g = F
	goto m
}
func Fn2169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, g, h, u, v, i, w, b, d, j, k, l, e, x, y, n int32
	var z, o, A, p, B, q, c, r, s, f int32
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(t+32)))
	if g != 0 {
		goto c
	}
	h = Fn12685(m, l1)
	a = m.M
	if -1 < h {
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, v, 16900328)
	a = m.M
	b = u
e:
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	return -1
a:
	return f
c:
	l = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2))) = l
	if l == 0 {
		goto g
	}
	return 1
f:
	d = Fn2158(m, l0, b, l2)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		f = d
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		f = d
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return d
d:
	i = 0
	w = Fn3050(m, l1, h, 1, i, i)
	a = m.M
	b = w
	goto e
g:
	e = 0
	x = *(*int32)(unsafe.Add(a, _consts[19]))
	y = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if n == e {
		o = e
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = z
h:
	A = Fn4118(m, o, x)
	a = m.M
	if A == 0 {
		return -1
	}
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	q = B + 88
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = p
	if c == p {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	f = e
	goto a
}
func Fn2183(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, c, g, h, i, j, k, l, n, d, e, o, p, b int32
	if l0 == 20150616 {
		return 0
	}
	f = 1
	if l0 == 20150632 {
		b = f
		goto a
	}
	if l0 == 20198636 {
		b = f
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(c+48)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+36)))
	if h != 0 {
		d = h
		goto b
	}
c:
	i = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if i == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j != 0 {
		d = j
		goto b
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(c+52)))
	if k != 0 {
		goto e
	}
	return 0
a:
	return b
b:
	e = m.T0[d].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	o = 0
	if e < o {
		goto f
	}
	p = base.B2i32(e == o)
g:
	b = p
	goto a
e:
	l = 0
	n = *(*int32)(unsafe.Add(a, uint32(k)))
	if n == l {
		b = l
		goto a
	}
	d = n
	goto b
f:
	p = e
	goto g
}
func Fn2246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var r, j, n, s, o, b, t, c, z, A, B, C, D, d, u, k int32
	var v, e, E, F, w, G, H, I, f, p, x, q, g, y, h, J int32
	var K, L, N, O, i, l int32
	r = 0
	j = *(*int32)(unsafe.Add(a, _consts[29]))
	if j == r {
		l = r
		goto a
	}
	if l3 != 0 {
		goto g
	}
	n = 0
h:
	s = 1
	o = n + s
	b = 0
	if o < s {
		goto i
	}
	t = n + b
j:
	c = *(*int32)(unsafe.Add(a, uint32(t<<2)+uint32(_consts[30])))
	if c == 0 {
		d = b
		goto b
	}
	if l2 != 0 {
		goto k
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(c+65))))
	if z != 0 {
		d = b
		goto b
	}
k:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A == b {
		goto l
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(c+64))))
	if 1&(B^1) == 0 {
		d = b
		goto b
	}
l:
	C = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if C < 1 {
		goto m
	}
	d = b
b:
	if d != 0 {
		l = d
		goto a
	}
	if j != o {
		n = o
		goto h
	}
	p = 0
n:
	x = 1
	q = p + x
	g = 0
	if q < x {
		goto o
	}
	y = p + g
p:
	h = *(*int32)(unsafe.Add(a, uint32(y<<2)+uint32(_consts[30])))
	if h == 0 {
		i = g
		goto c
	}
	if l2 != 0 {
		goto q
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(h+65))))
	if J != 0 {
		i = g
		goto c
	}
q:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if K == g {
		goto r
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h+64))))
	if 1&(L^1) == 0 {
		i = g
		goto c
	}
r:
	N = *(*int32)(unsafe.Add(a, uint32(h+60)))
	if N < 1 {
		i = g
		goto c
	}
	O = Fn2251(m, h, int32(uint32(l0+4194303)>>22), l1, l4)
	a = m.M
	i = O
c:
	if i != 0 {
		l = i
		goto a
	}
	if j != q {
		p = q
		goto n
	}
e:
	return 0
a:
	return l
g:
	if l3 < 1 {
		goto s
	}
	u = l3 + -1
t:
	if uint32(j) <= uint32(u) {
		goto e
	}
	k = 0
	if l3 < 1 {
		goto u
	}
	v = l3 + -1
v:
	e = *(*int32)(unsafe.Add(a, uint32(v<<2)+uint32(_consts[30])))
	if e == 0 {
		f = k
		goto d
	}
	if l2 != 0 {
		goto w
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+65))))
	if E != 0 {
		f = k
		goto d
	}
w:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if F == l3 {
		goto x
	}
	w = 0
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e+64))))
	if base.B2i32(l3 == w)&(G^1) == w {
		f = k
		goto d
	}
x:
	if l3 != 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+60)))
	if H < 1 {
		goto f
	}
	f = k
d:
	if f != 0 {
		l = f
		goto a
	}
	goto e
i:
	t = 132
	goto j
m:
	D = Fn2251(m, c, int32(uint32(l0+4194303)>>22), l1, l4)
	a = m.M
	d = D
	goto b
s:
	u = 132
	goto t
u:
	v = 132
	goto v
f:
	I = Fn2251(m, e, int32(uint32(l0+4194303)>>22), l1, l4)
	a = m.M
	f = I
	goto d
o:
	y = 132
	goto p
}
func Fn2329(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, Z, b, c, aa, ab, u, ac, v, ad, w, x, y, z, ae int32
	var A, af, ag, e, k, B, C, D, E, F, f, l, n, ah, ai, aj int32
	var G, ak, al, H, am, o, j, I, an, J, ao, K, ap, aq, p, ar int32
	var g, L, as, at, h, au, av, N, O, P, Q, aw, q, r, R, ax int32
	var S, ay, T, az, aA, i, aB, U, V, W, X, aC, s, Y int32
	_ = ar
	if l1 == 0 {
		goto a
	}
	d = (l1 + -1) & -4194304
	if d == 0 {
		goto a
	}
	t = d + int32(uint32(l1-d)>>15)*60
	Z = *(*int32)(unsafe.Add(a, uint32(t+128)))
	b = t - Z
	c = b + 124
	aa = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if aa != 20203648 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if ab != 0 {
		goto j
	}
	u = b + 144
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	v = b + 148
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = ad + -1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
	if w&65535 != 0 {
		goto a
	}
	x = b + 138
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = y & 253
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(z)
	ae = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if y&1 != 0 {
		f = 74
		goto b
	}
	A = 73
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if af&4 != 0 {
		f = A
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+156)))
	e = ag + 3
	k = int32(uint32(e) >> 2)
	if 19 < uint32(e) {
		goto k
	}
	B = 1
	if 7 < uint32(e) {
		goto l
	}
	C = B
m:
	f = C
b:
	l = ae + f*12
	n = l + 712
	ah = *(*int32)(unsafe.Add(a, uint32(l+720)))
	if 32768 < uint32(ah) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+716)))
	if ai != c {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj != c {
		goto c
	}
	G = b + 139
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(al) < 4097 {
		goto n
	}
	H = 8
o:
	am = ak&1 | H
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	Y = 168
	o = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	j = base.I32_div_s(n-o+-712, int32(12))
	I = o + Y
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(an) <= uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = j
p:
	J = o + 172
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(j) <= uint32(ao) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = j
d:
	return
a:
	return
i:
	aA = m.G0
	i = aA - 16
	m.G0 = i
	aB = *(*int32)(unsafe.Add(a, uint32(b+160)))
	U = l1 - aB
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if V == 0 {
		goto q
	}
	W = -1
	s = U & int32(int64(W<<(uint(V)%32))^int64(W))
f:
	Fn2222(m, c, d, l1-s, l1)
	a = m.M
	m.G0 = i + 16
	goto a
j:
	at = m.G0
	h = at - 16
	m.G0 = h
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if au&2 == 0 {
		r = l1
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+160)))
	N = l1 - av
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if O == 0 {
		goto s
	}
	P = -1
	q = N & int32(int64(P<<(uint(O)%32))^int64(P))
g:
	r = l1 - q
r:
	R = b + 144
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	S = b + 148
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = ay + -1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	if T&65535 != 0 {
		goto t
	}
	Fn2220(m, c)
	a = m.M
h:
	m.G0 = h + 16
	return
k:
	if 32771 < uint32(e) {
		f = A
		goto b
	}
	if uint32(e) < 68 {
		goto u
	}
	D = k
v:
	E = D + -1
	F = base.I32_clz(E)
	f = int32(uint32(E)>>(uint(29-F)%32))&3 - F<<2 + 121
	goto b
l:
	C = (k + B) & 14
	goto m
u:
	D = (k + 3) & 60
	goto v
e:
	goto d
c:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(z)
	K = b + 168
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn2273(m, n, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	p = aq + 20
	ar = Fn2274(m, c, p)
	a = m.M
	g = (b + 123) & -4194304
	L = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if L != 0 {
		goto w
	}
	Fn2275(m, g, p)
	a = m.M
	goto d
n:
	H = 32
	goto o
w:
	as = *(*int32)(unsafe.Add(a, uint32(g+80)))
	if L == as {
		Fn2276(m, g, p)
		a = m.M
		goto d
	}
	Fn2277(m, g, 0)
	a = m.M
	goto e
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if Q != 0 {
		aw = base.I32_rem_u_s(N, Q)
		q = aw
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	Fn2215(m, 21, 17058397, h)
	a = m.M
	q = 0
	goto g
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if az&1 == 0 {
		goto h
	}
	Fn2221(m, c)
	a = m.M
	goto h
q:
	X = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if X != 0 {
		aC = base.I32_rem_u_s(U, X)
		s = aC
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	Fn2215(m, 21, 17058397, i)
	a = m.M
	s = 0
	goto f
}
func Fn2333(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, Z, b, c, aa, ab, u, ac, v, ad, w, x, y, z, ae int32
	var A, af, ag, e, k, B, C, D, E, F, f, l, n, ah, ai, aj int32
	var G, ak, al, H, am, o, j, I, an, J, ao, K, ap, aq, p, ar int32
	var g, L, as, at, h, au, av, N, O, P, Q, aw, q, r, R, ax int32
	var S, ay, T, az, aA, i, aB, U, V, W, X, aC, s, Y int32
	_ = ar
	if l1 == 0 {
		goto a
	}
	d = (l1 + -1) & -4194304
	if d == 0 {
		goto a
	}
	t = d + int32(uint32(l1-d)>>15)*60
	Z = *(*int32)(unsafe.Add(a, uint32(t+128)))
	b = t - Z
	c = b + 124
	aa = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if aa != 20203648 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if ab != 0 {
		goto j
	}
	u = b + 144
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	v = b + 148
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = ad + -1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
	if w&65535 != 0 {
		goto a
	}
	x = b + 138
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = y & 253
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(z)
	ae = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if y&1 != 0 {
		f = 74
		goto b
	}
	A = 73
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if af&4 != 0 {
		f = A
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+156)))
	e = ag + 3
	k = int32(uint32(e) >> 2)
	if 19 < uint32(e) {
		goto k
	}
	B = 1
	if 7 < uint32(e) {
		goto l
	}
	C = B
m:
	f = C
b:
	l = ae + f*12
	n = l + 712
	ah = *(*int32)(unsafe.Add(a, uint32(l+720)))
	if 32768 < uint32(ah) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+716)))
	if ai != c {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj != c {
		goto c
	}
	G = b + 139
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(al) < 4097 {
		goto n
	}
	H = 8
o:
	am = ak&1 | H
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	Y = 168
	o = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	j = base.I32_div_s(n-o+-712, int32(12))
	I = o + Y
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(an) <= uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = j
p:
	J = o + 172
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(j) <= uint32(ao) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = j
d:
	return
a:
	return
i:
	aA = m.G0
	i = aA - 16
	m.G0 = i
	aB = *(*int32)(unsafe.Add(a, uint32(b+160)))
	U = l1 - aB
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if V == 0 {
		goto q
	}
	W = -1
	s = U & int32(int64(W<<(uint(V)%32))^int64(W))
f:
	Fn2222(m, c, d, l1-s, l1)
	a = m.M
	m.G0 = i + 16
	goto a
j:
	at = m.G0
	h = at - 16
	m.G0 = h
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if au&2 == 0 {
		r = l1
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+160)))
	N = l1 - av
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if O == 0 {
		goto s
	}
	P = -1
	q = N & int32(int64(P<<(uint(O)%32))^int64(P))
g:
	r = l1 - q
r:
	R = b + 144
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	S = b + 148
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = ay + -1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	if T&65535 != 0 {
		goto t
	}
	Fn2220(m, c)
	a = m.M
h:
	m.G0 = h + 16
	return
k:
	if 32771 < uint32(e) {
		f = A
		goto b
	}
	if uint32(e) < 68 {
		goto u
	}
	D = k
v:
	E = D + -1
	F = base.I32_clz(E)
	f = int32(uint32(E)>>(uint(29-F)%32))&3 - F<<2 + 121
	goto b
l:
	C = (k + B) & 14
	goto m
u:
	D = (k + 3) & 60
	goto v
e:
	goto d
c:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(z)
	K = b + 168
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn2273(m, n, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	p = aq + 20
	ar = Fn2274(m, c, p)
	a = m.M
	g = (b + 123) & -4194304
	L = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if L != 0 {
		goto w
	}
	Fn2275(m, g, p)
	a = m.M
	goto d
n:
	H = 32
	goto o
w:
	as = *(*int32)(unsafe.Add(a, uint32(g+80)))
	if L == as {
		Fn2276(m, g, p)
		a = m.M
		goto d
	}
	Fn2277(m, g, 0)
	a = m.M
	goto e
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if Q != 0 {
		aw = base.I32_rem_u_s(N, Q)
		q = aw
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	Fn2215(m, 21, 17058397, h)
	a = m.M
	q = 0
	goto g
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if az&1 == 0 {
		goto h
	}
	Fn2221(m, c)
	a = m.M
	goto h
q:
	X = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if X != 0 {
		aC = base.I32_rem_u_s(U, X)
		s = aC
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	Fn2215(m, 21, 17058397, i)
	a = m.M
	s = 0
	goto f
}
func Fn2337(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var d, t, Z, b, c, aa, ab, u, ac, v, ad, w, x, y, z, ae int32
	var A, af, ag, e, k, B, C, D, E, F, f, l, n, ah, ai, aj int32
	var G, ak, al, H, am, o, j, I, an, J, ao, K, ap, aq, p, ar int32
	var g, L, as, at, h, au, av, N, O, P, Q, aw, q, r, R, ax int32
	var S, ay, T, az, aA, i, aB, U, V, W, X, aC, s, Y int32
	_ = ar
	if l1 == 0 {
		goto a
	}
	d = (l1 + -1) & -4194304
	if d == 0 {
		goto a
	}
	t = d + int32(uint32(l1-d)>>15)*60
	Z = *(*int32)(unsafe.Add(a, uint32(t+128)))
	b = t - Z
	c = b + 124
	aa = *(*int32)(unsafe.Add(a, uint32(d+120)))
	if aa != 20203648 {
		goto i
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if ab != 0 {
		goto j
	}
	u = b + 144
	ac = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	*(*int32)(unsafe.Add(a, uint32(u))) = l1
	v = b + 148
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	w = ad + -1
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(w)
	if w&65535 != 0 {
		goto a
	}
	x = b + 138
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	z = y & 253
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(z)
	ae = *(*int32)(unsafe.Add(a, uint32(b+168)))
	if y&1 != 0 {
		f = 74
		goto b
	}
	A = 73
	af = int32(*(*uint8)(unsafe.Add(a, uint32(b+132))))
	if af&4 != 0 {
		f = A
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, uint32(b+156)))
	e = ag + 3
	k = int32(uint32(e) >> 2)
	if 19 < uint32(e) {
		goto k
	}
	B = 1
	if 7 < uint32(e) {
		goto l
	}
	C = B
m:
	f = C
b:
	l = ae + f*12
	n = l + 712
	ah = *(*int32)(unsafe.Add(a, uint32(l+720)))
	if 32768 < uint32(ah) {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l+716)))
	if ai != c {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)))
	if aj != c {
		goto c
	}
	G = b + 139
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	al = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if uint32(al) < 4097 {
		goto n
	}
	H = 8
o:
	am = ak&1 | H
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(am)
	Y = 168
	o = *(*int32)(unsafe.Add(a, uint32(b+Y)))
	j = base.I32_div_s(n-o+-712, int32(12))
	I = o + Y
	an = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(an) <= uint32(j) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = j
p:
	J = o + 172
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(j) <= uint32(ao) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = j
d:
	return
a:
	return
i:
	aA = m.G0
	i = aA - 16
	m.G0 = i
	aB = *(*int32)(unsafe.Add(a, uint32(b+160)))
	U = l1 - aB
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if V == 0 {
		goto q
	}
	W = -1
	s = U & int32(int64(W<<(uint(V)%32))^int64(W))
f:
	Fn2222(m, c, d, l1-s, l1)
	a = m.M
	m.G0 = i + 16
	goto a
j:
	at = m.G0
	h = at - 16
	m.G0 = h
	au = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if au&2 == 0 {
		r = l1
		goto r
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+160)))
	N = l1 - av
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+150))))
	if O == 0 {
		goto s
	}
	P = -1
	q = N & int32(int64(P<<(uint(O)%32))^int64(P))
g:
	r = l1 - q
r:
	R = b + 144
	ax = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ax
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	S = b + 148
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	T = ay + -1
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(T)
	if T&65535 != 0 {
		goto t
	}
	Fn2220(m, c)
	a = m.M
h:
	m.G0 = h + 16
	return
k:
	if 32771 < uint32(e) {
		f = A
		goto b
	}
	if uint32(e) < 68 {
		goto u
	}
	D = k
v:
	E = D + -1
	F = base.I32_clz(E)
	f = int32(uint32(E)>>(uint(29-F)%32))&3 - F<<2 + 121
	goto b
l:
	C = (k + B) & 14
	goto m
u:
	D = (k + 3) & 60
	goto v
e:
	goto d
c:
	*(*uint8)(unsafe.Add(a, uint32(b+138))) = uint8(z)
	K = b + 168
	ap = *(*int32)(unsafe.Add(a, uint32(K)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	Fn2273(m, n, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(K))) = 0
	p = aq + 20
	ar = Fn2274(m, c, p)
	a = m.M
	g = (b + 123) & -4194304
	L = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if L != 0 {
		goto w
	}
	Fn2275(m, g, p)
	a = m.M
	goto d
n:
	H = 32
	goto o
w:
	as = *(*int32)(unsafe.Add(a, uint32(g+80)))
	if L == as {
		Fn2276(m, g, p)
		a = m.M
		goto d
	}
	Fn2277(m, g, 0)
	a = m.M
	goto e
s:
	Q = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if Q != 0 {
		aw = base.I32_rem_u_s(N, Q)
		q = aw
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	Fn2215(m, 21, 17058397, h)
	a = m.M
	q = 0
	goto g
t:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(b+138))))
	if az&1 == 0 {
		goto h
	}
	Fn2221(m, c)
	a = m.M
	goto h
q:
	X = *(*int32)(unsafe.Add(a, uint32(b+156)))
	if X != 0 {
		aC = base.I32_rem_u_s(U, X)
		s = aC
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = l1
	Fn2215(m, 21, 17058397, i)
	a = m.M
	s = 0
	goto f
}
func Fn2344(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, ai, C, c, D, E, F, d, ab, e, f, G, g, H, I, J int32
	var h, ac, i, j, K, k, L, N, O, l, ad, n, o, P, p, Q int32
	var R, S, q, ae, r, s, T, t, U, V, W, u, af, v, w, X int32
	var x, Y, Z, aa, y, ag, z, A, b, ah int32
	B = 1
	if l0 == 0 {
		b = B
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ai == 0 {
		b = B
		goto a
	}
	C = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if c == 0 {
		e = C
		f = c
		goto b
	}
	if c != C&255 {
		e = C
		f = c
		goto b
	}
	D = l0 + 1
	E = 16795238
h:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if d == 0 {
		e = F
		f = d
		goto b
	}
	ab = 1
	if d == F&255 {
		D = D + ab
		E = E + ab
		goto h
	}
	e = F
	f = d
b:
	if f-e&255 == 0 {
		b = B
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if g == 0 {
		i = G
		j = g
		goto c
	}
	if g != G&255 {
		i = G
		j = g
		goto c
	}
	H = l0 + 1
	I = 16899889
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if h == 0 {
		i = J
		j = h
		goto c
	}
	ac = 1
	if h == J&255 {
		H = H + ac
		I = I + ac
		goto i
	}
	i = J
	j = h
c:
	if j-i&255 != 0 {
		goto j
	}
	b = 2
a:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	ah = 0
k:
	return ah
j:
	K = int32(*(*uint8)(unsafe.Add(a, _consts[33])))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if k == 0 {
		n = K
		o = k
		goto d
	}
	if k != K&255 {
		n = K
		o = k
		goto d
	}
	L = l0 + 1
	N = 16958744
l:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if l == 0 {
		n = O
		o = l
		goto d
	}
	ad = 1
	if l == O&255 {
		L = L + ad
		N = N + ad
		goto l
	}
	n = O
	o = l
d:
	if o-n&255 == 0 {
		b = 7
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if p == 0 {
		r = P
		s = p
		goto e
	}
	if p != P&255 {
		r = P
		s = p
		goto e
	}
	Q = l0 + 1
	R = 16899880
m:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if q == 0 {
		r = S
		s = q
		goto e
	}
	ae = 1
	if q == S&255 {
		Q = Q + ae
		R = R + ae
		goto m
	}
	r = S
	s = q
e:
	if s-r&255 == 0 {
		b = 8
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if t == 0 {
		v = T
		w = t
		goto f
	}
	if t != T&255 {
		v = T
		w = t
		goto f
	}
	U = l0 + 1
	V = 16958812
n:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if u == 0 {
		v = W
		w = u
		goto f
	}
	af = 1
	if u == W&255 {
		U = U + af
		V = V + af
		goto n
	}
	v = W
	w = u
f:
	if w-v&255 == 0 {
		b = 3
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if x == 0 {
		z = X
		A = x
		goto g
	}
	if x != X&255 {
		z = X
		A = x
		goto g
	}
	Y = l0 + 1
	Z = 16899882
o:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if y == 0 {
		z = aa
		A = y
		goto g
	}
	ag = 1
	if y == aa&255 {
		Y = Y + ag
		Z = Z + ag
		goto o
	}
	z = aa
	A = y
g:
	if A-z&255 != 0 {
		ah = -1
		goto k
	}
	b = 4
	goto a
}
func Fn2352(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, i, b, j, g, k, c, e, l, n, o, h, f, p, q int32
	d = 0
	i = *(*int32)(unsafe.Add(a, _consts[0]))
	if i == d {
		p = *(*int32)(unsafe.Add(a, _consts[37]))
		q = Fn12625(m, p)
		a = m.M
		Fn4723(m, q, 1, 16959028, 16986741, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		b = l2 * l1
		if 2147483635 < uint32(b) {
			f = d
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			g = 12
			k = *(*int32)(unsafe.Add(a, uint32(l0+g)))
			c = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, j, 1, b+g)
			a = m.M
			if c == 0 {
				f = d
			} else {
				e = 8
				*(*int32)(unsafe.Add(a, uint32(c))) = int32(uint32((b^base.I32_rotr(b, int32(16)))&-16711936)>>(uint(e)%32)) ^ base.I32_rotr(b, e)
				l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
				n = -515
				*(*uint16)(unsafe.Add(a, uint32(c+5))) = uint16(n)
				*(*uint8)(unsafe.Add(a, uint32(c+4))) = uint8(l)
				o = -3
				*(*uint8)(unsafe.Add(a, uint32(c+7))) = uint8(o)
				h = c + e
				*(*int32)(unsafe.Add(a, uint32(h+b))) = -33686019
				f = h
			}
		}
		return f
	}
}
func Fn2395(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ar, as, at, au, k, av, h, aw, E, l, ax, F, ay, n, o, p int32
	var G, H, az, I, J, aA, e, K, L, N, O, P, f, Q, R, aB int32
	var i, S, aC, aD, aE, q, r, T, U, s, V, W, aF, X, Y, Z int32
	var aG, aH, t, u, v, aa, ab, aI, ac, ad, j, aJ, w, g, ae, af int32
	var ag, x, y, z, ah, ai, aK, aj, ak, A, B, al, C, D, am, aL int32
	var an, ao, b, d, aM, aN, c, ap, aq int32
	ar = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ar == 0 {
		as = 0
		at = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, at, 16799535)
		a = m.M
		return as
	}
	au = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if au != 0 {
		goto d
	}
	k = 0
	av = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if av != 0 {
		b = k
		goto a
	}
	switch int32(0) {
	case 0:
		goto e
	default:
		b = k
	case 2:
		goto f
	case 5:
		goto g
	}
a:
	d = b
b:
	if d != 0 {
		goto h
	}
d:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, aN, 16871277)
	a = m.M
	return aM
h:
	c = Fn2001(m, l0, 284)
	a = m.M
	if c != 0 {
		goto i
	}
	return 0
e:
	j = 1
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aJ == 0 {
		b = j
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if w == 0 {
		b = j
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if g+-1 < 0 {
		b = j
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	af = g<<2 + -4
	ag = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	x = ag
	y = ae + af
	z = w + af
	ah = g
j:
	ai = *(*int32)(unsafe.Add(a, uint32(y)))
	if ai < 2 {
		goto k
	}
	aK = *(*int32)(unsafe.Add(a, uint32(z)))
	if aK != x {
		goto l
	}
k:
	aj = -4
	ak = ah + -1
	if 0 < ak {
		x = ai * x
		y = y + aj
		z = z + aj
		ah = ak
		goto j
	}
	b = j
	goto a
g:
	aA = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aA != 0 {
		goto m
	}
	d = 1
	goto b
f:
	h = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if aw == 0 {
		b = h
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if E == 0 {
		b = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l+-1 < 0 {
		b = h
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	F = l<<2 + -4
	ay = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = ay
	o = ax + F
	p = E + F
	G = l
n:
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	if H < 2 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(p)))
	if az != n {
		d = 0
		goto b
	}
o:
	I = -4
	J = G + -1
	if 0 < J {
		n = H * n
		o = o + I
		p = p + I
		G = J
		goto n
	}
	b = h
	goto a
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if K != 0 {
		goto p
	}
	if e < 2 {
		b = 1
		goto a
	}
	L = e & 3
	N = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	O = 0
	if uint32(e) < 4 {
		T = O
		U = O
		goto q
	}
	P = 0
	f = N
	Q = P
	R = P
r:
	aB = *(*int32)(unsafe.Add(a, uint32(f)))
	i = 1
	S = 4
	aC = *(*int32)(unsafe.Add(a, uint32(f+S)))
	aD = *(*int32)(unsafe.Add(a, uint32(f+8)))
	aE = *(*int32)(unsafe.Add(a, uint32(f+12)))
	q = Q + base.B2i32(i < aB) + base.B2i32(i < aC) + base.B2i32(i < aD) + base.B2i32(i < aE)
	r = R + S
	if e&2147483644 != r {
		f = f + 16
		Q = q
		R = r
		goto r
	}
	if L == 0 {
		Z = q
		goto s
	}
	T = q
	U = r
q:
	s = N + U<<2
	V = L
	W = T
t:
	aF = *(*int32)(unsafe.Add(a, uint32(s)))
	X = W + base.B2i32(1 < aF)
	Y = V + -1
	if Y != 0 {
		s = s + 4
		V = Y
		W = X
		goto t
	}
	Z = X
s:
	d = base.B2i32(Z < 2)
	goto b
p:
	if !(1 <= e) {
		d = 1
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = aH
	u = aG
	v = K
	aa = e
u:
	ab = *(*int32)(unsafe.Add(a, uint32(u)))
	if ab < 2 {
		goto v
	}
	aI = *(*int32)(unsafe.Add(a, uint32(v)))
	if aI != t {
		b = k
		goto a
	}
v:
	ac = 4
	ad = aa + -1
	if ad != 0 {
		t = ab * t
		u = u + ac
		v = v + ac
		aa = ad
		goto u
	}
	d = 1
	goto b
l:
	A = 1
	if g < A {
		b = A
		goto a
	}
	B = w
	al = g
	C = ae
	D = ag
w:
	am = *(*int32)(unsafe.Add(a, uint32(C)))
	if am < 2 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)))
	if aL == D {
		goto c
	}
	d = 0
	goto b
x:
	b = A
	goto a
c:
	an = 4
	ao = al + -1
	if ao != 0 {
		B = B + an
		al = ao
		C = C + an
		D = am * D
		goto w
	}
	goto x
i:
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(c+48))) = ap
	*(*int32)(unsafe.Add(a, uint32(c+52))) = 16993976
	aq = c + 40
	*(*int32)(unsafe.Add(a, uint32(c+60))) = aq
	*(*int32)(unsafe.Add(a, uint32(c+56))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(aq))) = ap
	*(*int32)(unsafe.Add(a, uint32(c+20))) = 6
	return c
}
func Fn2407(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, c, g, h, d, i, j int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
	} else {
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	Fn2375(m, l0)
	a = m.M
	return
}
func Fn2454(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, j, k, l, n, y, z, o, p, A, B, q, g, h, C int32
	var c, D, r, d, E, F, b, G, s, t, u, v, i, w, H, x int32
	var I int32
	e = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	j = 1
	k = int32(uint32(f)>>14)&j + base.B2i32(f&24 != e)
	l = 3
	n = k << (uint(l) % 32)
	y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = (y + z*j + l) & -4
	if f&4 == e {
		g = o
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0+444)))
		A = *(*int32)(unsafe.Add(a, uint32(p+16)))
		B = *(*int32)(unsafe.Add(a, uint32(p+12)))
		q = A + B
		g = o + q<<2 + (q+3)&-4 + 4
	}
	h = Fn2372(m, g+n)
	a = m.M
	if h != 0 {
		if k == 0 {
		} else {
			*(*int64)(unsafe.Add(a, uint32(h))) = 0
		}
		c = h + n
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
		if D&64 == 0 {
		} else {
			Fn4218(m, c)
			a = m.M
		}
		r = g + -8
		if r == 0 {
		} else {
			base.MemoryFill(m, c+8, int32(0), r)
		}
		*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
		d = *(*int32)(unsafe.Add(a, uint32(l0)))
		E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if E != 0 {
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
			}
			Fn2197(m, c)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(c+8))) = e
		} else {
			if 1073741823 < d {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = d + 1
			}
			Fn2197(m, c)
			a = m.M
		}
		F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
		if F&4 == 0 {
		} else {
			Fn1893(m, c, l0)
			a = m.M
		}
		b = c
	} else {
		C = Fn4137(m)
		a = m.M
		b = C
	}
	if b == 0 {
	} else {
		G = 0
		s = *(*int32)(unsafe.Add(a, _consts[10]))
		t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
		u = t + 4
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		i = b + -8
		*(*int32)(unsafe.Add(a, uint32(v))) = i
		w = b + -4
		H = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = v | H&3
		*(*int32)(unsafe.Add(a, uint32(b+96))) = G
		*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
		*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
		*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
		*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
		x = s + 3824
		I = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = I + 1
		*(*int32)(unsafe.Add(a, uint32(i))) = t
		*(*int32)(unsafe.Add(a, uint32(u))) = i
	}
	return b
}
func Fn2457(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, b, E, F, G, H, g, p, I, J, K, L, N, h, q, O int32
	var r, P, j, s, Q, R, S, T, e, U, i, t, u, c, d, V int32
	var W, v, X, Y, Z, aa, ab, ac, w, x, k, y, z, A, l, n int32
	var ad, ae, B, C, f, af, ag, o int32
	_ = N
	D = m.G0
	b = D - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if l0 == 20214160 {
		goto f
	}
	if l2 == 0 {
		goto b
	}
	E = 148
	F = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	G = *(*int32)(unsafe.Add(a, _consts[39]))
	if F == G {
		goto d
	}
b:
	q = 12
	O = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + q
	r = 0
	P = m.G0
	j = P - 16
	m.G0 = j
	s = 4
	Q = *(*int32)(unsafe.Add(a, uint32(l1+s)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&s != 0 {
		goto g
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, T, 16924280)
	a = m.M
	f = S
a:
	m.G0 = j + 16
	if f == 0 {
		o = r
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ag = Fn2458(m, l0, af)
	a = m.M
	o = ag
e:
	m.G0 = b + 16
	return o
d:
	H = m.G0
	g = H - 16
	m.G0 = g
	p = 1
	if l2 == 0 {
		h = p
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if I == 20190240 {
		goto h
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	h = 0
c:
	m.G0 = g + 16
	if h != 0 {
		goto b
	}
	o = 0
	goto e
f:
	if l2 == 0 {
		goto b
	}
	goto d
h:
	J = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if J == 0 {
		h = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16796765
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = Fn4103(m, L, 16806929, g)
	a = m.M
	h = K
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	U = Fn4245(m, O, e, r, 1)
	a = m.M
	if U == 0 {
		f = 0
		goto a
	}
	i = 1
	if e < i {
		f = i
		goto a
	}
	t = e & 3
	if uint32(e) < 4 {
		y = 0
		z = b
		goto i
	}
	u = 0
	c = l1 + 28
	d = b
j:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	v = 4
	X = *(*int32)(unsafe.Add(a, uint32(d+v)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ac = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	w = 16
	x = d + w
	k = u + v
	if e&2147483644 != k {
		u = k
		c = c + w
		d = x
		goto j
	}
	if t == 0 {
		f = i
		goto a
	}
	y = k
	z = x
i:
	A = t
	l = y<<2 + l1 + 16
	n = z
k:
	ad = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	B = 4
	C = A + -1
	if C != 0 {
		A = C
		l = l + B
		n = n + B
		goto k
	}
	f = i
	goto a
}
func Fn2493(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, o, d, e, p, q, r, f, s, E, t, g, h, u, v, i int32
	var j, w, x, y, k, z, F, A, l, n, c, B, C, D int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if b == 20213584 {
		goto a
	}
	if b == 20214160 {
		goto a
	}
	o = 20213584
	d = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if d != 0 {
		goto g
	}
	e = b
h:
	if e != o {
		goto i
	}
	h = 1
d:
	if h != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = 20214160
	i = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if i != 0 {
		goto j
	}
	j = u
k:
	if j != v {
		goto l
	}
	n = 1
e:
	if n == 0 {
		return 20199428
	}
a:
	c = Fn2494(m, l0, l1)
	a = m.M
	if c != 0 {
		goto m
	}
	return 0
b:
	h = g
	goto d
g:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if r < 1 {
		g = q
		goto b
	}
	f = d + 16
	s = r
n:
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if E == o {
		goto o
	}
	t = s + -1
	if t == 0 {
		g = q
		goto b
	}
	f = f + 4
	s = t
	goto n
p:
	g = 0
	goto b
i:
	p = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if p != 0 {
		e = p
		goto h
	}
	goto p
o:
	h = 1
	goto d
c:
	n = l
	goto e
j:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y < 1 {
		l = x
		goto c
	}
	k = i + 16
	z = y
q:
	F = *(*int32)(unsafe.Add(a, uint32(k)))
	if F == v {
		goto r
	}
	A = z + -1
	if A == 0 {
		l = x
		goto c
	}
	k = k + 4
	z = A
	goto q
s:
	l = 0
	goto c
l:
	w = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if w != 0 {
		j = w
		goto k
	}
	goto s
r:
	n = 1
	goto e
m:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = C
	if C != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < D {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = D + 1
t:
	return l0
}
func Fn2578(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, ae, b, z, q, r, s, A, B, C, af, D, ag, g, E, ah int32
	var ai, aj, h, F, G, H, ak, I, al, i, J, am, an, ao, K, j int32
	var L, ap, f, t, d, N, O, c, aq, ar, k, l, as, at, P, Q int32
	var u, e, R, S, n, T, U, o, au, av, v, V, W, X, Y, Z int32
	var aa, w, ab, aw, ac, ax, ad, x, p int32
	_ = ap
	y = 0
	ae = m.G0
	b = ae - 16
	m.G0 = b
	z = 8
	q = *(*int32)(unsafe.Add(a, uint32(l0+z)))
	r = b + 12
	s = b + z
	if q < y {
		K = y
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = 2147483647
	if l1 == 20198636 {
		goto p
	}
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if B != 20189268 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if 15 < uint32(C) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	h = af * (1 - C&3)
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = h
p:
	if l2 == 20198636 {
		goto q
	}
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if G != 20189268 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if 15 < uint32(H) {
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	j = ak * (1 - H&3)
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = j
q:
	L = 1
	ap = Fn2528(m, q, r, s, L)
	a = m.M
	f = L
a:
	if f != 0 {
		goto r
	}
	p = 0
d:
	m.G0 = b + 16
	return p
r:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != 0 {
		goto i
	}
	if t != q {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < N {
		p = l0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = N + 1
	p = l0
	goto d
f:
	f = K
	goto a
g:
	D = *(*int32)(unsafe.Add(a, uint32(B+48)))
	if D == 0 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(D+132)))
	if ag == 0 {
		goto j
	}
	g = Fn505(m, l1, 0)
	a = m.M
	if g != -1 {
		h = g
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if E == 0 {
		h = g
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if ah == 0 {
		h = g
		goto b
	}
	f = 0
	goto a
j:
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, A, aj, 16943332)
	a = m.M
	f = ai
	goto a
h:
	I = *(*int32)(unsafe.Add(a, uint32(G+48)))
	if I == 0 {
		goto k
	}
	al = *(*int32)(unsafe.Add(a, uint32(I+132)))
	if al == 0 {
		goto k
	}
	i = Fn505(m, l2, 0)
	a = m.M
	if i != -1 {
		j = i
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if J == 0 {
		j = i
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if am == 0 {
		j = i
		goto c
	}
	f = 0
	goto a
k:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4115(m, F, ao, 16943332)
	a = m.M
	K = an
	goto f
i:
	if d <= t {
		O = t
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	O = d
s:
	c = O - d
	if c != 0 {
		goto t
	}
	x = 20309452
l:
	p = x
	goto d
t:
	if -1 < c {
		goto u
	}
	Fn4147(m, 16960884, 40)
	a = m.M
m:
	ad = 0
v:
	x = ad
	goto l
n:
	R = 0
	S = c
	n = R
	T = R
w:
	U = 1
	o = *(*int32)(unsafe.Add(a, uint32(l0+d<<2+16+n)))
	if T&U != 0 {
		v = U
		goto x
	}
	au = *(*int32)(unsafe.Add(a, uint32(o+4)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au+85))))
	v = int32(uint32(av&64) >> 6)
x:
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = V + 1
y:
	*(*int32)(unsafe.Add(a, uint32(e+n+16))) = o
	W = S + -1
	if W != 0 {
		S = W
		n = n + 4
		T = v
		goto w
	}
	if v == 0 {
		ad = e
		goto v
	}
	X = *(*int32)(unsafe.Add(a, _consts[10]))
	Y = *(*int32)(unsafe.Add(a, uint32(X+3836)))
	Z = Y + 4
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = e + -8
	*(*int32)(unsafe.Add(a, uint32(aa))) = w
	ab = e + -4
	aw = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aa | aw&3
	ac = X + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(ac)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Y
	*(*int32)(unsafe.Add(a, uint32(Z))) = w
	x = e
	goto l
o:
	*(*int32)(unsafe.Add(a, uint32(u+12))) = -1
	e = u
	goto n
u:
	if 20 < uint32(c) {
		goto z
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[10]))
	k = ar + c<<3
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12])))
	if l == aq {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[12]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[13]))) = at + -1
	Fn2197(m, l)
	a = m.M
	u = l
	goto o
A:
	Q = Fn4137(m)
	a = m.M
	if Q != 0 {
		e = Q
		goto n
	}
	goto m
e:
	P = Fn4222(m, 20216096, c)
	a = m.M
	if P != 0 {
		u = P
		goto o
	}
	goto m
z:
	if 536870907 < uint32(c) {
		goto A
	}
	goto e
	goto e
}
func Fn2579(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var s, t, N, O, P, u, d, Q, R, S, k, l, f, T, e, n int32
	var v, b, U, V, g, h, W, X, w, x, o, c, y, z, i, A int32
	var B, j, Y, Z, p, C, D, E, F, G, H, q, I, aa, J, ab int32
	var K, r, L int32
	_, _, _ = O, S, T
	if l0 == 0 {
		goto h
	}
	s = 4
	t = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if N&s != 0 {
		goto i
	}
h:
	O = 0
	P = m.G0
	u = 16
	d = P - u
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16960884
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 557
	Q = *(*int32)(unsafe.Add(a, _consts[0]))
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	S = Fn4108(m, Q, R, 16879944, d)
	a = m.M
	m.G0 = d + u
	return 0
i:
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l2 < k {
		goto j
	}
	l = k
k:
	f = 0
	T = base.B2i32(f < l1)
	if f < l1 {
		goto l
	}
	e = f
m:
	if e < l {
		goto n
	}
	n = e
o:
	if t != 20216096 {
		goto a
	}
	if f < l1 {
		goto a
	}
	if n != k {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < v {
		L = l0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = v + 1
	return l0
j:
	l = l2
	goto k
l:
	e = l1
	goto m
n:
	n = l
	goto o
c:
	return L
a:
	b = n - e
	if b != 0 {
		goto p
	}
	r = 20309452
d:
	L = r
	goto c
p:
	if -1 < b {
		goto q
	}
	Fn4147(m, 16960884, 40)
	a = m.M
e:
	K = 0
r:
	r = K
	goto d
f:
	y = 0
	z = b
	i = y
	A = y
s:
	B = 1
	j = *(*int32)(unsafe.Add(a, uint32(l0+e<<2+16+i)))
	if A&B != 0 {
		p = B
		goto t
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y+85))))
	p = int32(uint32(Z&64) >> 6)
t:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < C {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = C + 1
u:
	*(*int32)(unsafe.Add(a, uint32(c+i+16))) = j
	D = z + -1
	if D != 0 {
		z = D
		i = i + 4
		A = p
		goto s
	}
	if p == 0 {
		K = c
		goto r
	}
	E = *(*int32)(unsafe.Add(a, _consts[10]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	q = c + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = q
	I = c + -4
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | aa&3
	J = E + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = q
	r = c
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = -1
	c = o
	goto f
q:
	if 20 < uint32(b) {
		goto v
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[10]))
	g = V + b<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12])))
	if h == U {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[12]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[13]))) = X + -1
	Fn2197(m, h)
	a = m.M
	o = h
	goto g
w:
	x = Fn4137(m)
	a = m.M
	if x != 0 {
		c = x
		goto f
	}
	goto e
b:
	w = Fn4222(m, 20216096, b)
	a = m.M
	if w != 0 {
		o = w
		goto g
	}
	goto e
v:
	if 536870907 < uint32(b) {
		goto w
	}
	goto b
	goto b
}
func Fn2587(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, k, l, n, b, f, o, p, q, r, s, c, d, e, t, u int32
	var g, v, h, w, i int32
	_ = s
	if l0 == 20216096 {
		goto d
	}
	if l2 == 0 {
		goto a
	}
	j = 148
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	l = *(*int32)(unsafe.Add(a, _consts[40]))
	if k == l {
		goto c
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if uint32(d) < 2 {
		g = d
		goto e
	}
	e = 0
	t = Fn4245(m, 16924954, d, e, 1)
	a = m.M
	if t == e {
		i = e
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = u
e:
	if 1 <= g {
		goto g
	}
	h = 0
h:
	w = Fn2588(m, l0, h)
	a = m.M
	i = w
f:
	return i
c:
	n = m.G0
	b = n - 16
	m.G0 = b
	f = 1
	if l2 == 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if o == 20190240 {
		goto i
	}
	Fn4147(m, 16961155, 2949)
	a = m.M
	c = 0
b:
	m.G0 = b + 16
	if c != 0 {
		goto a
	}
	return 0
d:
	if l2 == 0 {
		goto a
	}
	goto c
i:
	p = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if p == 0 {
		c = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 16924954
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	s = Fn4103(m, r, 16806929, b)
	a = m.M
	c = q
	goto b
g:
	v = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	h = v
	goto h
}
func Fn2595(m *base.Module, l0 int32) {
	a := m.M
	var E, c, l, g, o, F, h, G, H, I, p, J, K, q, r, s int32
	var L, N, t, O, b, u, v, P, n, Q, R, w, x, S, y, T int32
	var U, e, f, z, A, V, B, i, j, W, d, k, C, X, D int32
	_, _, _, _, _, _, _ = H, P, Q, R, S, T, X
	E = m.G0
	c = E - 144
	m.G0 = c
	l = 5820
	g = 1
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	o = 16
	F = m.G0
	h = F - o
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = c
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	H = Fn12661(m, c+o, 128, 16801904, G)
	a = m.M
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(c+143))) = uint8(I)
	m.G0 = h + 16
	p = 16
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(K+l)))
	r = *(*int32)(unsafe.Add(a, _consts[41]))
	s = 3
	L = *(*int32)(unsafe.Add(a, _consts[42]))
	N = *(*int32)(unsafe.Add(a, _consts[43]))
	t = (int32(uint32(r)>>14)&1+base.B2i32(r&24 != J))<<(uint(s)%32) + (L+N*g+s)&-4
	O = m.G0
	b = O - 400
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	u = b + 160
	v = 128
	P = Fn4663(m, u, v, 16899760, b+p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	n = b + 32
	Q = Fn4663(m, n, v, 17051910, b)
	a = m.M
	R = Fn12638(m, n, l0)
	a = m.M
	w = Fn12685(m, n)
	a = m.M
	if 34 < w {
		goto d
	}
	x = w + -35
e:
	S = Fn12637(m, 32, l0)
	a = m.M
	y = x + 1
	if y != 0 {
		x = y
		goto e
	}
d:
	T = Fn12637(m, 61, l0)
	a = m.M
	U = 10
	*(*uint16)(unsafe.Add(a, uint32(b)+309)) = uint16(U)
	e = 20
	f = t * q
	z = 3
f:
	A = base.I32_div_u_s(f, int32(10))
	V = A*246 + f + 48
	*(*uint8)(unsafe.Add(a, uint32(b+288+e))) = uint8(V)
	B = -1
	i = z + B
	j = e + B
	if e != 0 {
		goto g
	}
	d = j
	k = i
a:
	if uint32(f) < 10 {
		goto h
	}
	if -1 < d {
		e = d
		f = A
		z = k
		goto f
	}
h:
	if d < 0 {
		goto b
	}
	C = d + 1
	if C == 0 {
		goto b
	}
	base.MemoryFill(m, b+288, int32(32), C)
b:
	X = Fn12638(m, b+288, l0)
	a = m.M
	m.G0 = b + 400
	D = l + 8
	if D != 5980 {
		l = D
		g = g + 1
		goto c
	}
	m.G0 = c + 144
	return
g:
	if i != 0 {
		d = j
		k = i
		goto a
	}
	if !(10 <= uint32(f)) {
		d = j
		k = i
		goto a
	}
	W = 44
	*(*uint8)(unsafe.Add(a, uint32(b+288+j))) = uint8(W)
	d = e + -2
	k = 3
	goto a
}
func Fn2612(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ai, z, b, aj, j, ak, k, al, A, l, am, s, c, B, C, D int32
	var E, t, F, G, H, u, I, J, an, g, n, K, v, d, w, h int32
	var L, N, O, P, o, p, Q, R, ao, S, T, U, ap, e, V, W int32
	var X, Y, x, f, y, i, Z, aa, ab, ac, q, r, ad, ae, aq, af int32
	var ar, ag, as, ah int32
	if l1 == 0 {
		goto a
	}
	ai = Fn12685(m, l0)
	a = m.M
	z = Fn12676(m, l0, 46, ai+1)
	a = m.M
	if z != 0 {
		goto g
	}
	b = l0
h:
	if b&3 == 0 {
		c = b
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aj != 0 {
		goto i
	}
	n = b - b
j:
	if n != 0 {
		goto k
	}
	S = 0
l:
	if S != 0 {
		goto a
	}
	T = 40
	U = l1 + n
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if ap != T {
		goto a
	}
	e = U
	V = T
m:
	W = V & 255
	switch W {
	case 0:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto d
	case 10:
		goto n
	default:
	}
	if W != 41 {
		goto d
	}
	X = 17063343
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Y != 0 {
		goto o
	}
	ad = X
	ae = 0
p:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if ae-aq != 0 {
		goto d
	}
	af = e + 6
	if af != 0 {
		ah = af
		goto q
	}
a:
	ah = l1
q:
	return ah
g:
	b = z + 1
	goto h
c:
	n = g - b
	goto j
b:
	B = c + -5
	C = c + -4
r:
	D = 4
	E = B + D
	t = C + D
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	G = -2139062144
	if (16843008-F|F)&G == G {
		B = E
		C = t
		goto r
	}
	H = E
	u = t
s:
	I = 1
	J = H + I
	an = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if an != 0 {
		H = J
		u = u + I
		goto s
	}
	g = J
	goto c
i:
	j = b + 1
	if j&3 == 0 {
		c = j
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ak == 0 {
		g = j
		goto c
	}
	k = b + 2
	if k&3 == 0 {
		c = k
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if al == 0 {
		g = k
		goto c
	}
	A = 3
	l = b + A
	if l&A == 0 {
		c = l
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if am == 0 {
		g = l
		goto c
	}
	s = b + 4
	if s&3 != 0 {
		g = s
		goto c
	}
	c = s
	goto b
k:
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if K != 0 {
		goto t
	}
	Q = b
	R = 0
u:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	S = R - ao
	goto l
t:
	v = l1 + 1
	d = b
	w = n + -1
	h = K
v:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if h&255 != L {
		o = d
		p = h
		goto e
	}
	if L == 0 {
		o = d
		p = h
		goto e
	}
	if w == 0 {
		o = d
		p = h
		goto e
	}
	N = 1
	O = d + N
	P = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if P != 0 {
		v = v + N
		d = O
		w = w + -1
		h = P
		goto v
	}
	o = O
	p = 0
e:
	Q = o
	R = p & 255
	goto u
d:
	ag = e + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	e = ag
	V = as
	goto m
n:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(e+1))))
	if ar == 10 {
		goto a
	}
	goto d
o:
	x = e + 1
	f = X
	y = 5
	i = Y
w:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if i&255 != Z {
		q = f
		r = i
		goto f
	}
	if Z == 0 {
		q = f
		r = i
		goto f
	}
	if y == 0 {
		q = f
		r = i
		goto f
	}
	aa = 1
	ab = f + aa
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ac != 0 {
		x = x + aa
		f = ab
		y = y + -1
		i = ac
		goto w
	}
	q = ab
	r = 0
f:
	ad = q
	ae = r & 255
	goto p
}
func Fn2615(m *base.Module) int32 {
	a := m.M
	var j, e, d, b, k, c, f, g, h, i, l int32
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	d = j
	for {
		b = e + d
		k = 0
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[44]))) = k
		c = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45])))
		f = *(*int32)(unsafe.Add(a, _consts[21]))
		if 1073741823 < f {
		} else {
			*(*int32)(unsafe.Add(a, _consts[21])) = f + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[45]))) = 20198636
		if c == 0 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < g {
			} else {
				h = g + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = h
				if h != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[46]))) = 0
		i = d + 12
		if i != 49152 {
			d = i
			continue
		}
		break
		break
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[47])))
	return l + -1
}
func Fn2643(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, f, g, d, h, e, k, i, l, n, c int32
	_ = n
	j = m.G0
	b = j - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 < f {
		goto b
	}
	c = 0
a:
	m.G0 = b + 16
	return c
b:
	g = -1
	d = l2<<2 + l1 + 16
	h = f - l2
c:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		c = g
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if k&1 == 0 {
		goto d
	}
	i = h + -1
	if i != 0 {
		d = d + 4
		h = i
		goto c
	}
	c = 0
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	n = Fn4103(m, l, 16985824, b)
	a = m.M
	c = g
	goto a
}
func Fn2674(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, O, c, d, P, Q, R, s, i, t, u, S, v, w, j int32
	var k, T, U, e, l, V, x, y, W, n, z, A, b, B, X, C int32
	var o, D, Y, p, q, f, E, Z, F, r, G, aa, ab, H, ac, I int32
	var J, K, ad, L, N int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if g&256 != 0 {
		goto a
	}
	if g&l1 == l2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+84))) = g&(l1^-1) | l2
	h = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	d = Fn1558(m, h)
	a = m.M
	if d == h {
		b = h
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if P&2 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, _consts[10]))
	R = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	s = R + -1
	i = Q + s*28
	t = i + 91548
	if 10 < uint32(s) {
		goto g
	}
	u = i + 97240
h:
	S = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[11])))
	if S == l0 {
		goto i
	}
	v = u
j:
	w = v + 20
k:
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j != 0 {
		goto l
	}
	b = d
b:
	m.G0 = c + 16
	if b == 0 {
		goto a
	}
	B = b + 8
	X = *(*int32)(unsafe.Add(a, uint32(B)))
	if X < 1 {
		goto m
	}
	C = 0
	o = C
	D = C
n:
	Y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	p = *(*int32)(unsafe.Add(a, uint32(Y+o)))
	q = *(*int32)(unsafe.Add(a, uint32(p+84)))
	if q&256 != 0 {
		goto c
	}
	if q&l1 == l2 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(p+84))) = q&(l1^-1) | l2
	f = Fn2610(m, p)
	a = m.M
	if f == 0 {
		goto c
	}
	E = f + 8
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if Z < 1 {
		goto o
	}
	F = 0
	r = F
	G = F
p:
	aa = *(*int32)(unsafe.Add(a, uint32(f+12)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+r)))
	Fn2674(m, ab, l1, l2)
	a = m.M
	H = G + 1
	ac = *(*int32)(unsafe.Add(a, uint32(E)))
	if H < ac {
		r = r + 4
		G = H
		goto p
	}
o:
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	if J != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	K = D + 1
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if K < ad {
		o = o + 4
		D = K
		goto n
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	return
f:
	w = l0 + 180
	goto k
g:
	u = t
	goto h
i:
	v = t
	goto j
l:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	T = Fn1786(m, j, c+12, k, c+8)
	a = m.M
	if T == k {
		goto q
	}
r:
	U = *(*int32)(unsafe.Add(a, uint32(c)+8))
	e = *(*int32)(unsafe.Add(a, uint32(U+8)))
	if e == 20198636 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l < 1 {
		goto d
	}
	if 1073741823 < uint32(l) {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = l + 1
s:
	V = Fn1567(m, d, e)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto e
	}
	Fn2144(m, e)
	a = m.M
e:
	if V < 0 {
		goto t
	}
d:
	W = Fn1786(m, j, c+12, 0, c+8)
	a = m.M
	if W != 0 {
		goto r
	}
q:
	b = d
	goto b
t:
	n = 0
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		b = n
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		b = n
		goto b
	}
	Fn2144(m, d)
	a = m.M
	b = n
	goto b
}
func Fn2713(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, y, n, f, o, z, A, B, p, C, b, D, i, E, F, q int32
	var g, r, G, H, s, t, j, k, u, l, I, v, J, K, h, w int32
	var L, N, O, x, P, d int32
	var c int64
	_, _, _ = B, D, N
	e = 0
	y = m.G0
	n = 16
	f = y - n
	m.G0 = f
	o = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if o&n == e {
		d = e
		goto b
	}
	if o&512 != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	B = Fn4103(m, A, 16905450, f)
	a = m.M
	d = -1
b:
	m.G0 = f + 16
	return d
d:
	p = l0 + 444
	C = *(*int32)(unsafe.Add(a, uint32(p)))
	if C != 0 {
		goto e
	}
	b = Fn2362(m, 420)
	a = m.M
	if b != 0 {
		goto f
	}
	D = Fn4137(m)
	a = m.M
	Fn4127(m)
	a = m.M
g:
	q = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	if q == 0 {
		goto a
	}
	g = Fn1793(m, q, 20281588, 17039332)
	a = m.M
	if g == 0 {
		goto a
	}
	r = 4
	G = *(*int32)(unsafe.Add(a, uint32(g+r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&r == 0 {
		goto a
	}
	s = g + 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t < 1 {
		goto a
	}
	j = g + 16
	k = t
	u = 0
h:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	I = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if I != 20225472 {
		h = k
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l+12)))
	if v == -1 {
		h = k
		goto c
	}
	J = Fn1809(m, b, l, v)
	a = m.M
	if J == -1 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(s)))
	h = K
c:
	w = u + 1
	if w < h {
		j = j + 4
		k = h
		u = w
		goto h
	}
a:
	*(*int32)(unsafe.Add(a, uint32(p))) = b
	if b == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[0]))
		N = Fn1132(m, L)
		a = m.M
		d = -1
		goto b
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if O != 0 {
		d = e
		goto b
	}
	x = l0 + 84
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = P | 4
	d = e
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = 1
	i = 0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = i
	E = 1542
	*(*uint16)(unsafe.Add(a, uint32(b+4))) = uint16(E)
	c = -1
	*(*int64)(unsafe.Add(a, uint32(b+20))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = i
	*(*int64)(unsafe.Add(a, uint32(b+28))) = c
	*(*int64)(unsafe.Add(a, uint32(b+36))) = c
	*(*int64)(unsafe.Add(a, uint32(b+44))) = c
	*(*int64)(unsafe.Add(a, uint32(b+52))) = c
	*(*int64)(unsafe.Add(a, uint32(b+60))) = c
	*(*int64)(unsafe.Add(a, uint32(b+68))) = c
	*(*int64)(unsafe.Add(a, uint32(b+76))) = c
	base.MemoryFill(m, b+84, i, int32(336))
	F = 2
	*(*uint8)(unsafe.Add(a, uint32(b+6))) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 30
	goto g
}
func Fn2733(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, b, e, f, r, g, h, s, i, t, c, j, u, v, k, w int32
	var l, x, d, n, y, z, o, p int32
	q = m.G0
	b = q - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if f == 0 {
		if e != 0 {
			w = *(*int32)(unsafe.Add(a, uint32(e+12)))
			l = w
		} else {
			l = 16986575
		}
		*(*int32)(unsafe.Add(a, uint32(b))) = l
		x = m.G0
		d = x - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
		n = d + 12
		Fn2994(m, n)
		a = m.M
		y = Fn3065(m, n, 16998975, b)
		a = m.M
		if -1 < y {
			z = Fn3011(m, d+12)
			a = m.M
			o = z
		} else {
			Fn2998(m, d+12)
			a = m.M
			o = 0
		}
		m.G0 = d + 48
		p = o
	} else {
		if e != 0 {
			r = *(*int32)(unsafe.Add(a, uint32(e+12)))
			g = r
		} else {
			g = 16986575
		}
		h = 12
		s = *(*int32)(unsafe.Add(a, uint32(f+h)))
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
		i = b + 16
		t = m.G0
		c = t - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
		j = c + h
		Fn2994(m, j)
		a = m.M
		u = Fn3065(m, j, 16999019, i)
		a = m.M
		if -1 < u {
			v = Fn3011(m, c+12)
			a = m.M
			k = v
		} else {
			Fn2998(m, c+12)
			a = m.M
			k = 0
		}
		m.G0 = c + 48
		p = k
	}
	m.G0 = b + 32
	return p
}
func Fn2742(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, t, b, j, k, l, u, n, v, d, o, f, p, w, c, q int32
	var r, g, x, h, e, y, s int32
	_ = w
	i = 0
	t = m.G0
	b = t - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, _consts[0]))
	k = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	l = Fn2635(m, l0, 20277332, b+12, k)
	a = m.M
	if l < i {
		h = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = u & -2
	if l == 0 {
		goto e
	}
	v = m.G0
	d = v - 32
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	f = o + 1
	if f < 6 {
		c = d
		goto b
	}
	p = Fn2362(m, f<<2)
	a = m.M
	if p != 0 {
		c = p
		goto b
	}
	w = Fn4137(m)
	a = m.M
	g = 0
c:
	m.G0 = d + 32
	h = g
a:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e&1 != 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	s = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	m.G0 = b + 16
	return h
e:
	x = Fn860(m, j, n, l1, l2)
	a = m.M
	h = x
	goto a
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	q = o << 2
	if q == 0 {
		goto f
	}
	base.MemoryCopy(m, c+4, l1+16, q)
f:
	r = Fn851(m, j, n, c, f, l2)
	a = m.M
	if c == d {
		g = r
		goto c
	}
	Fn2365(m, c)
	a = m.M
	g = r
	goto c
}
func Fn2798(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20216096 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[8]))
			k = Fn4103(m, j, 16937850, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, h, 16924280)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2799(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, c, e, f, g, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		j = Fn2720(m, 20281356, b+4, 3)
		a = m.M
		c = j
	} else {
		i = Fn2720(m, 20277808, b+4, 2)
		a = m.M
		c = i
	}
	if c != 0 {
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
			d = e
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
				d = e
			} else {
				Fn2144(m, c)
				a = m.M
				d = e
			}
		}
	} else {
		d = -1
	}
	m.G0 = b + 16
	return d
}
func Fn2803(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20216096 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 0)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[8]))
			k = Fn4103(m, j, 16937850, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, h, 16924280)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20216096 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 1)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[8]))
			k = Fn4103(m, j, 16937850, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, h, 16924280)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2805(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20216096 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 2)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[8]))
			k = Fn4103(m, j, 16937850, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, h, 16924280)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20216096 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 3)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[8]))
			k = Fn4103(m, j, 16937850, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, h, 16924280)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2807(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20216096 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 4)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[8]))
			k = Fn4103(m, j, 16937850, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, h, 16924280)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20216096 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, 5)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[8]))
			k = Fn4103(m, j, 16937850, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, h, 16924280)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2813(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, c, e, f, g, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		j = Fn2720(m, 20281292, b+4, 3)
		a = m.M
		c = j
	} else {
		i = Fn2720(m, 20277840, b+4, 2)
		a = m.M
		c = i
	}
	if c != 0 {
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
			d = e
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
				d = e
			} else {
				Fn2144(m, c)
				a = m.M
				d = e
			}
		}
	} else {
		d = -1
	}
	m.G0 = b + 16
	return d
}
func Fn2819(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, d, e, j, k, c int32
	_ = k
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 20216096 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 0 {
			m.T0[l2].(func(*base.Module, int32))(m, l0)
			a = m.M
			c = 20198636
		} else {
			e = 0
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16859381
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			j = *(*int32)(unsafe.Add(a, _consts[8]))
			k = Fn4103(m, j, 16937850, b)
			a = m.M
			c = e
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, i, 16924280)
		a = m.M
		c = h
	}
	m.G0 = b + 16
	return c
}
func Fn2829(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20216096 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, l)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[8]))
			k = Fn4103(m, j, 16937850, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, h, 16924280)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, b, f, g, h, d, i, j, k, l, n, c int32
	_ = k
	e = m.G0
	b = e - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20216096 {
		d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if d == 1 {
			l = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			n = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l, l0)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 1
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
			i = 0
			j = *(*int32)(unsafe.Add(a, _consts[8]))
			k = Fn4103(m, j, 16937850, b)
			a = m.M
			c = i
		}
	} else {
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4116(m, h, 16924280)
		a = m.M
		c = g
	}
	m.G0 = b + 16
	return c
}
func Fn2871(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, b, i, j, c, e, f, g, d int32
	h = m.G0
	b = h - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	if l2 != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
		j = Fn2720(m, 20281388, b+4, 3)
		a = m.M
		c = j
	} else {
		i = Fn2720(m, 20277872, b+4, 2)
		a = m.M
		c = i
	}
	if c != 0 {
		e = 0
		f = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < f {
			d = e
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = g
			if g != 0 {
				d = e
			} else {
				Fn2144(m, c)
				a = m.M
				d = e
			}
		}
	} else {
		d = -1
	}
	m.G0 = b + 16
	return d
}
func Fn2897(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var N, O, g, s, P, Q, R, j, S, T, n, t, U, V, u, e int32
	var W, X, v, k, f, Y, w, x, y, z, A, o, B, C, l, b int32
	var Z, p, d, h, D, E, q, r, F, G, H, I, J, c, K, L int32
	var i int32
	N = 0
	O = m.G0
	g = O - 16
	m.G0 = g
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	P = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	if P != 0 {
		goto i
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, R, 16917690)
	a = m.M
	i = Q
b:
	m.G0 = g + 16
	return i
i:
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if j < 1 {
		goto f
	}
	S = *(*int32)(unsafe.Add(a, _consts[10]))
	T = *(*int32)(unsafe.Add(a, uint32(S)+uint32(_consts[49])))
	n = l1 + 16
	t = j
j:
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if V == T {
		goto k
	}
	u = t + -1
	if u == 0 {
		goto f
	}
	n = n + 4
	t = u
	goto j
c:
	if b == 0 {
		i = N
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = Z
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	p = 0
	d = Fn4395(m, 16903456)
	a = m.M
	if d == p {
		c = p
		goto a
	}
	h = Fn2166(m, d, 16847620)
	a = m.M
	if h != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		c = p
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	q = 0
	if E == q {
		J = q
		goto g
	}
	c = q
a:
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		i = c
		goto b
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		i = c
		goto b
	}
	Fn2144(m, b)
	a = m.M
	i = c
	goto b
d:
	b = l
	goto c
f:
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < C {
		l = l1
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = C + 1
	l = l1
	goto d
k:
	e = Fn2567(m, j)
	a = m.M
	if e == 0 {
		b = 0
		goto c
	}
	W = *(*int32)(unsafe.Add(a, _consts[10]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[49])))
	v = j
	k = 16
m:
	f = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	Y = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if Y != X {
		goto n
	}
	w = Fn2894(m, f)
	a = m.M
	if w != 0 {
		o = w
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		l = x
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		l = x
		goto d
	}
	Fn2144(m, e)
	a = m.M
	b = 0
	goto c
o:
	b = e
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(e+k))) = o
	B = v + -1
	if B != 0 {
		v = B
		k = k + 4
		goto m
	}
	goto o
n:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		o = f
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = A + 1
	o = f
	goto e
g:
	Fn2144(m, d)
	a = m.M
	c = J
	goto a
l:
	r = Fn859(m, h, g+8, 2, 0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = G
	if G != 0 {
		goto h
	}
	Fn2144(m, h)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		c = r
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		c = r
		goto a
	}
	J = r
	goto g
}
func Fn2899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, d, s, i, j, b, e, k, l, f, g, n, o, p, q, r int32
	var c int32
	h = 0
	d = Fn3052(m, 16903456)
	a = m.M
	if d != 0 {
		goto e
	}
	b = 0
f:
	if b == 0 {
		c = h
		goto a
	}
	e = Fn2166(m, b, l0)
	a = m.M
	if e != 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = h
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	f = 0
	if l == f {
		r = f
		goto b
	}
	c = f
a:
	return c
e:
	s = Fn4396(m, d)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	b = s
	goto f
b:
	Fn2144(m, b)
	a = m.M
	c = r
	goto a
g:
	g = Fn859(m, e, l1, l2, 0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		c = g
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		c = g
		goto a
	}
	r = g
	goto b
}
func Fn2915(m *base.Module, l0 int32) {
	a := m.M
	var n, d, c, o, e, f, g, h, i, p, q, j, r, s, b, t int32
	var k, l int32
	n = 0
	d = -4
	c = l0 + d
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	e = o & d
	f = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	h = 4
	i = g + h
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = p&3 | e
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	j = q + 3824
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r + -1
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	t = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[t].(func(*base.Module, int32))(m, l0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
	} else {
		l = k + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = l
		if l != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn2976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, c, e, h, l, n, o, p, q, r, f, s, i, j int32
	var t, u, g int32
	_ = u
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c <= b {
		goto a
	}
	if l1 != 0 {
		goto d
	}
	if c < 0 {
		goto a
	}
d:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = b + 1
	if c < 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	h = 4
	l = *(*int32)(unsafe.Add(a, uint32(e+h)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if n&h != 0 {
		goto f
	}
	Fn4147(m, 16960884, 107)
	a = m.M
	f = 0
b:
	g = f
c:
	m.G0 = d + 16
	return g
a:
	i = 0
	if c < i {
		goto g
	}
	j = c
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = Fn4103(m, t, 17033452, d)
	a = m.M
	g = i
	goto c
e:
	if l1 == 0 {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = s
	goto c
f:
	if b < 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b < o {
		goto j
	}
i:
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4116(m, q, 16929500)
	a = m.M
	f = p
	goto b
j:
	r = *(*int32)(unsafe.Add(a, uint32(e+b<<2+16)))
	f = r
	goto b
g:
	j = 1
	goto h
}
func Fn2978(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, f, i, j, b, d, k, l, e int32
	c = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(g) < uint32(c) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < h-f {
		b = f
		goto a
	}
c:
	i = Fn2996(m, l0, 1, c)
	a = m.M
	if 0 <= i {
		goto d
	}
	return -1
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch k + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = c
	e = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + 1
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = j
	goto a
f:
	*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(c)
	e = b
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(c)
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = l
	goto b
}
func Fn3001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, f, i, j, b, d, k, l, e int32
	c = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(g) < uint32(c) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < h-f {
		b = f
		goto a
	}
c:
	i = Fn2996(m, l0, 1, c)
	a = m.M
	if 0 <= i {
		goto d
	}
	return -1
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch k + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = c
	e = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + 1
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = j
	goto a
f:
	*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(c)
	e = b
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(c)
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = l
	goto b
}
func Fn3068(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var t, o, p, Q, u, j, R, e, v, S, b, c, T, w, x, y int32
	var z, A, B, f, q, r, C, U, V, D, E, W, g, k, X, h int32
	var F, Y, G, Z, s, aa, ab, ac, H, I, i, ad, ae, J, af, K int32
	var L, ag, ah, N, ai, d, l, O, P, n int32
	_, _ = X, ae
	if l3 == -1 {
		goto g
	}
	t = 0
	if l3 < 1 {
		e = t
		goto b
	}
	o = t
	p = l1
h:
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	if Q == 0 {
		e = o
		goto b
	}
	u = o + 1
	if l3 != u {
		o = u
		p = p + 4
		goto h
	}
	e = l3
b:
	v = -1
	if v < l2 {
		goto i
	}
	S = Fn3048(m, l0, l1, e)
	a = m.M
	return S
g:
	j = 0
j:
	R = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	if R != 0 {
		j = j + 4
		goto j
	}
	e = (j + 0) >> 2
	goto b
i:
	b = Fn3047(m, l1, e)
	a = m.M
	if b == 0 {
		n = v
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 0&base.B2i32(-1 < c) != 0 {
		goto e
	}
	if c < l2 {
		goto e
	}
	T = Fn3003(m, l0, b)
	a = m.M
	l = T
k:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		n = l
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		n = l
		goto c
	}
	Fn2144(m, b)
	a = m.M
	n = l
c:
	return n
e:
	w = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if w&64 != 0 {
		B = 127
		goto l
	}
	x = 2
	y = int32(uint32(w)>>(uint(x)%32)) & 7
	if y == x {
		goto m
	}
	z = 1114111
n:
	if y == 1 {
		goto o
	}
	A = z
p:
	B = A
l:
	if l2 < c {
		goto q
	}
	f = l2
r:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(q) < uint32(B) {
		goto s
	}
	C = q
t:
	if f == 0 {
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if U-V < f {
		D = C
		goto f
	}
d:
	g = l2 - c
	k = 0
	X = base.B2i32(k < g)
	if k < g {
		goto u
	}
	h = k
v:
	F = l4 & 1
	if F != 0 {
		goto w
	}
	if k < g {
		goto x
	}
w:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	I = Y
y:
	i = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = Fn3043(m, ad, I, b, i, c, i)
	a = m.M
	J = l0 + 20
	af = *(*int32)(unsafe.Add(a, uint32(J)))
	K = af + c
	*(*int32)(unsafe.Add(a, uint32(J))) = K
	if F == i {
		d = i
		goto a
	}
	if g < 1 {
		d = i
		goto a
	}
	L = -1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = Fn3069(m, ag, K, h, 32)
	a = m.M
	if ah == L {
		d = L
		goto a
	}
	N = l0 + 20
	ai = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = ai + h
	d = 0
a:
	l = d
	goto k
m:
	z = 65535
	goto n
o:
	A = 255
	goto p
q:
	f = c
	goto r
f:
	E = -1
	W = Fn2996(m, l0, f, D)
	a = m.M
	if W == E {
		d = E
		goto a
	}
	goto d
z:
	if f == 0 {
		goto d
	}
	D = r
	goto f
s:
	r = Fn3059(m, b, 0, c)
	a = m.M
	if uint32(q) < uint32(r) {
		goto z
	}
	C = r
	goto t
u:
	h = g
	goto v
x:
	G = -1
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	s = l0 + 20
	aa = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = Fn3069(m, Z, aa, h, 32)
	a = m.M
	if ab == G {
		d = G
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	H = ac + h
	*(*int32)(unsafe.Add(a, uint32(s))) = H
	I = H
	goto y
}
func Fn3121(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, f, i, j, b, d, k, l, e int32
	c = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(g) < uint32(c) {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if 0 < h-f {
		b = f
		goto a
	}
c:
	i = Fn2996(m, l0, 1, c)
	a = m.M
	if 0 <= i {
		goto d
	}
	return -1
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	switch k + -1 {
	case 0:
		goto e
	case 1:
		goto f
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d+b<<2))) = c
	e = b
b:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = e + 1
	return 0
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = j
	goto a
f:
	*(*uint16)(unsafe.Add(a, uint32(d+b<<1))) = uint16(c)
	e = b
	goto b
e:
	*(*uint8)(unsafe.Add(a, uint32(d+b))) = uint8(c)
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	e = l
	goto b
}
func Fn3156(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c int32
	_, _ = h, l
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&16 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
		if j&16 != 0 {
			n = Fn3157(m, l0, l1, l2, l3, l4)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
			k = *(*int32)(unsafe.Add(a, _consts[8]))
			l = Fn4103(m, k, 16974082, b+16)
			a = m.M
			c = -2
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = *(*int32)(unsafe.Add(a, _consts[8]))
		h = Fn4103(m, g, 16974082, b)
		a = m.M
		c = -2
	}
	m.G0 = b + 32
	return c
}
func Fn3160(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, c int32
	_, _ = h, l
	d = m.G0
	b = d - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&16 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
		if j&16 != 0 {
			n = Fn3161(m, l0, l1, l2, l3, l4)
			a = m.M
			c = n
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
			k = *(*int32)(unsafe.Add(a, _consts[8]))
			l = Fn4103(m, k, 16974082, b+16)
			a = m.M
			c = -1
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = *(*int32)(unsafe.Add(a, _consts[8]))
		h = Fn4103(m, g, 16974082, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 32
	return c
}
func Fn3166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, A, k, l, b, n, o, c, p, q, B, r, s, C, t int32
	var u, d, e, f, v, w, x, y, z, g, h int32
	if l0 == l1 {
		return 1
	}
	i = 0
	j = 8
	A = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	if A != k {
		h = i
		goto a
	}
	l = 16
	b = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = 2
	o = 7
	c = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	p = int32(uint32(c)>>(uint(n)%32)) & o
	if int32(uint32(b)>>(uint(n)%32))&o != p {
		h = i
		goto a
	}
	if c&32 == 0 {
		goto c
	}
	if c&64 != 0 {
		goto d
	}
	q = 28
e:
	r = l0 + q
f:
	if b&32 == 0 {
		goto g
	}
	if b&64 != 0 {
		goto h
	}
	s = 28
i:
	t = l1 + s
j:
	u = p * k
	d = 0
	if u == d {
		g = d
		goto b
	}
	e = r
	f = t
	v = u
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if w != x {
		goto l
	}
	y = 1
	z = v + -1
	if z != 0 {
		e = e + y
		f = f + y
		v = z
		goto k
	}
	g = d
b:
	h = base.B2i32(g == 0)
a:
	return h
c:
	B = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	r = B
	goto f
d:
	q = 20
	goto e
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	t = C
	goto j
h:
	s = 20
	goto i
l:
	g = w - x
	goto b
}
func Fn3167(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, d, b, e, f, g, j, k, l, h, n, o, p, q, c int32
	_ = q
	i = m.G0
	d = 16
	b = i - d
	m.G0 = b
	e = 4
	f = *(*int32)(unsafe.Add(a, uint32(l1+e)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+e)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if j&d == 0 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if k&16 == 0 {
		goto a
	}
	if l0 != l1 {
		goto c
	}
	c = 0
b:
	m.G0 = b + 16
	return c
a:
	h = 12
	n = *(*int32)(unsafe.Add(a, uint32(f+h)))
	o = *(*int32)(unsafe.Add(a, uint32(g+h)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	p = *(*int32)(unsafe.Add(a, _consts[8]))
	q = Fn4103(m, p, 16856136, b)
	a = m.M
	c = -1
	goto b
c:
	l = Fn3168(m, l0, l1)
	a = m.M
	c = l
	goto b
}
func Fn3332(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, f, b, g, c, d, h, k, l, n, i, o, p, q, r, e int32
	_ = p
	j = m.G0
	f = 16
	b = j - f
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	if g == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if c < 1 {
		goto c
	}
	d = 16
	h = c
d:
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = *(*int32)(unsafe.Add(a, uint32(k+d)))
	n = Fn2165(m, l)
	a = m.M
	if n == -1 {
		e = -1
		goto a
	}
	i = h + -1
	if i != 0 {
		d = d + 4
		h = i
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = Fn4103(m, o, 16807430, b)
	a = m.M
	e = -1
a:
	m.G0 = b + 16
	return e
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = Fn2165(m, q)
	a = m.M
	e = r
	goto a
}
func Fn3347(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, b, c, e, i, f, g, j, h, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d != -1 {
		h = d
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20198636 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c < 1 {
		goto a
	}
	if 1073741823 < uint32(c) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c + 1
d:
	e = l0 + 16
	i = Fn2165(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	h = j
c:
	return h
a:
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, k, 16784351)
	a = m.M
	return -1
}
func Fn3419(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, h, j, c, x, y, z, i, k, A, l, n, f, b, o, p int32
	var g, B, q, r, e, d, C, s, t, u int32
	var v, D, E, F int64
	_, _, _ = A, B, C
	w = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	if h == w {
		goto d
	}
	j = h + 8
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	if c != 0 {
		goto e
	}
d:
	x = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, x, 16865825)
	a = m.M
	return -1
e:
	y = *(*int32)(unsafe.Add(a, _consts[23]))
	v = Fn5114(m)
	a = m.M
	D = *(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52])))
	if v != D {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = z + 1
g:
	if l0 != 0 {
		goto h
	}
	l = y
i:
	n = 0
	f = Fn3420(m, h, l, l1, l2, l3, l4, l5, n, n)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(j)))
	o = b + 5576
	E = Fn5114(m)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52])))
	if E != F {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53])))
	if p == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[53]))) = p + -1
a:
	if f != 0 {
		goto k
	}
	return -1
f:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))))
	if i != 0 {
		goto l
	}
	k = 1
m:
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[54]))) = uint8(k)
	if i == 0 {
		goto n
	}
	A = Fn4595(m, c+5576, -1, 1)
	a = m.M
n:
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[52]))) = v
	goto g
l:
	k = i
	goto m
h:
	l = l0
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(b)+uint32(_consts[52]))) = 0
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))))
	B = base.B2i32(g == 1)
	if g == 1 {
		goto o
	}
	q = g
p:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uint8(q)
	if g == 1 {
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))))
	if r&1 == 0 {
		goto b
	}
	e = r
q:
	if e&2 == 0 {
		goto r
	}
	Fn4674(m, o, 1904, o)
	a = m.M
	goto a
o:
	q = 0
	goto p
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	goto b
r:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))))
	C = base.B2i32(d == e&255)
	if d == e&255 {
		goto t
	}
	s = d
u:
	*(*uint8)(unsafe.Add(a, uint32(b)+uint32(_consts[54]))) = uint8(s)
	if d == e&255 {
		goto a
	}
	if d&1 != 0 {
		e = d
		goto q
	}
	goto s
t:
	s = 0
	goto u
k:
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	return 0
}
func Fn3465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, t, 16888754)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, v, 16888795)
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
	y = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, t, 16864444)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, v, 16864479)
		a = m.M
		return u
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l9+h)))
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
	y = Fn4137(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 10
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l8
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l9+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2362(m, 8208)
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
func Fn3467(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32) int32 {
	a := m.M
	var s, t, u, v, g, h, d, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, t, 16864276)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, v, 16864316)
		a = m.M
		return u
	}
	g = 48
	h = 4
	d = *(*int32)(unsafe.Add(a, uint32(l9+h)))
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
	y = Fn4137(m)
	a = m.M
	b = y
e:
	if b == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 11
	*(*int32)(unsafe.Add(a, uint32(b+44))) = l8
	*(*int32)(unsafe.Add(a, uint32(b+40))) = l7
	*(*int32)(unsafe.Add(a, uint32(b+36))) = l6
	*(*int32)(unsafe.Add(a, uint32(b+32))) = l5
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l4
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	return b
c:
	z = *(*int32)(unsafe.Add(a, uint32(l9+4)))
	r = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if r == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l9+4))) = r
f:
	b = q
	goto e
a:
	c = Fn2362(m, 8208)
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
func Fn3503(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	a := m.M
	var s, t, u, v, g, d, h, i, j, w, x, c, k, e, f, l int32
	var n, o, p, q, y, z, r, b int32
	if l0 == 0 {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, t, 16886102)
		a = m.M
		return s
	}
	if l1 == 0 {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, v, 16886060)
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
	y = Fn4137(m)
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
	c = Fn2362(m, 8208)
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
func Fn3637(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, f, n, o, g, p, h, i, q, r, d, j, k, e, s, t int32
	var l, u, b int32
	c = 1
	if l2 != 0 {
		b = c
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if n != 22 {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if o != 6 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p != 28 {
		b = c
		goto a
	}
	h = 4
	i = *(*int32)(unsafe.Add(a, uint32(f+h)))
	q = *(*int32)(unsafe.Add(a, uint32(i+h)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&16 == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if j < 1 {
		goto b
	}
	k = j
	e = d + 8
c:
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t == 25 {
		goto d
	}
	l = k + -1
	if l == 0 {
		goto b
	}
	k = l
	e = e + 4
	goto c
a:
	return b
b:
	u = Fn3640(m, l0, i, d, l1)
	a = m.M
	b = u
	goto a
d:
	return 1
}
func Fn3691(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, c, i, e, f, j, k, d, g, l, b int32
	h = m.G0
	c = h - 16
	m.G0 = c
	if l2&-2 == 2 {
		goto b
	}
	i = Fn4245(m, 16859422, l2, 2, 3)
	a = m.M
	if i != 0 {
		goto b
	}
	b = 0
a:
	m.G0 = c + 16
	return b
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 3 {
		goto c
	}
	j = Fn2158(m, f, e, c+12)
	a = m.M
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b = k
	goto a
c:
	l = Fn2167(m, f, e)
	a = m.M
	b = l
	goto a
d:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		b = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = g + 1
	b = d
	goto a
}
func Fn3693(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, c, f, k, g, l, n, o, d, e, h, i, b int32
	j = m.G0
	c = j - 16
	m.G0 = c
	if l2 == 2 {
		goto b
	}
	f = 2
	k = Fn4245(m, 16859430, l2, f, f)
	a = m.M
	if k != 0 {
		goto b
	}
	b = 0
a:
	m.G0 = c + 16
	return b
b:
	g = 0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = Fn2158(m, l, n, c+12)
	a = m.M
	if o < g {
		b = g
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		b = 20150632
		goto a
	}
	e = 20150616
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		b = e
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		b = e
		goto a
	}
	Fn2144(m, d)
	a = m.M
	b = e
	goto a
}
func Fn3787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var h, b, d, i, j, k, c, l, n, o, e, g, p, q, r, f int32
	h = m.G0
	b = h - 32
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	d = 20198636
d:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = *(*int32)(unsafe.Add(a, uint32(i+3872)))
	if base.B2i32(l1 == j) == 0 {
		goto e
	}
	k = m.G0
	c = k - 16
	m.G0 = c
	l = Fn1653(m, l6, c+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n == 0 {
		e = l
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, o, 16791302)
	a = m.M
	e = -1
f:
	m.G0 = c + 16
	if e != -1 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if g == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		f = 0
		goto b
	}
a:
	q = Fn4398(m, l4, l2, d, l5, e)
	a = m.M
	f = q
b:
	m.G0 = b + 32
	return f
c:
	d = l3
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l4
	r = Fn859(m, l1, b, 5, 0)
	a = m.M
	f = r
	goto b
}
func Fn3875(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, c, y, d, z, A, B, n, o, i, C, j, e, D, p, b int32
	var q, k, E, F, r, G, s, t, f, l, u, g, v, w, h int32
	var H, I, J, K, L int64
	x = m.G0
	c = x - 16
	m.G0 = c
	if l2 != 0 {
		y = *(*int32)(unsafe.Add(a, uint32(l0+44)))
		d = Fn3916(m, y, l2, 1)
		a = m.M
		if d != 0 {
			z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			A = *(*int32)(unsafe.Add(a, uint32(z+728)))
			B = Fn3914(m, A, d)
			a = m.M
			n = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < n {
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = o
				if o != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
			i = B
		} else {
			i = -1
		}
		if 0 <= i {
			C = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			j = *(*int32)(unsafe.Add(a, uint32(C+28)))
			H = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(c)+8)) = H
			I = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(c))) = I
			e = -1
			D = m.G0
			p = 16
			b = D - p
			m.G0 = b
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = 429496729644
			q = j + 8
			J = *(*int64)(unsafe.Add(a, uint32(q)))
			*(*int64)(unsafe.Add(a, uint32(b))) = J
			k = j + p
			E = *(*int32)(unsafe.Add(a, uint32(k)))
			F = Fn3828(m, b, E+1)
			a = m.M
			if F == e {
				l = e
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(b)))
				*(*int32)(unsafe.Add(a, uint32(q))) = r
				G = *(*int32)(unsafe.Add(a, uint32(b)+4))
				*(*int32)(unsafe.Add(a, uint32(j+12))) = G
				s = *(*int32)(unsafe.Add(a, uint32(k)))
				t = s + 1
				*(*int32)(unsafe.Add(a, uint32(k))) = t
				if t == 0 {
					l = e
				} else {
					f = r + s*44
					*(*int32)(unsafe.Add(a, uint32(f))) = 81
					*(*int32)(unsafe.Add(a, uint32(f+4))) = i
					K = *(*int64)(unsafe.Add(a, uint32(c)))
					*(*int64)(unsafe.Add(a, uint32(f+8))) = K
					L = *(*int64)(unsafe.Add(a, uint32(c)+8))
					*(*int64)(unsafe.Add(a, uint32(f+16))) = L
					l = 0
				}
			}
			m.G0 = b + 16
			if l == -1 {
				u = e
			} else {
				u = 0
			}
			g = u
		} else {
			g = -1
		}
		v = *(*int32)(unsafe.Add(a, uint32(l2)))
		if 1073741823 < v {
			h = g
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(l2))) = w
			if w != 0 {
				h = g
			} else {
				Fn2144(m, l2)
				a = m.M
				h = g
			}
		}
	} else {
		h = -1
	}
	m.G0 = c + 16
	return h
}
func Fn3885(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	a := m.M
	var N, e, s, t, O, P, f, Q, c, u, R, v, w, j, x, S int32
	var k, y, l, z, T, g, n, A, B, C, D, b, E, F, U, o int32
	var h, V, G, d, H, p, W, X, I, Y, J, K, i, q, L, r int32
	var Z, aa, ab, ac, ad int64
	N = m.G0
	e = N - 16
	m.G0 = e
	s = -1
	t = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	O = *(*int32)(unsafe.Add(a, uint32(t+8)))
	P = *(*int32)(unsafe.Add(a, uint32(t)))
	f = Fn4997(m, O, P, l4)
	a = m.M
	if f == 0 {
		r = s
		goto b
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	u = -1
	R = Fn1799(m, l3, f, c+12)
	a = m.M
	if R < 0 {
		b = u
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v != 0 {
		goto g
	}
	w = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	j = Fn1670(m, w)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	if j == 0 {
		b = u
		goto a
	}
	x = -1
	S = Fn1807(m, l3, f, j)
	a = m.M
	if x < S {
		g = w
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < y {
		b = x
		goto a
	}
	l = -1
	z = y + l
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	if z == 0 {
		C = k
		D = l
		goto d
	}
	b = l
a:
	m.G0 = c + 16
	E = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < E {
		goto e
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	if F != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	if b < 0 {
		r = s
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	o = *(*int32)(unsafe.Add(a, uint32(U+28)))
	Z = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aa
	h = -1
	V = m.G0
	G = 16
	d = V - G
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
	H = o + 8
	ab = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(d))) = ab
	p = o + G
	W = *(*int32)(unsafe.Add(a, uint32(p)))
	X = Fn3828(m, d, W+1)
	a = m.M
	if X == h {
		q = h
		goto f
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	Y = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(o+12))) = Y
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	K = J + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = K
	if K == 0 {
		q = h
		goto f
	}
	i = I + J*44
	*(*int32)(unsafe.Add(a, uint32(i))) = l2
	*(*int32)(unsafe.Add(a, uint32(i+4))) = int32(int64(b<<(uint(l5)%32)) | int64(l6))
	ac = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(i+8))) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = ad
	q = 0
f:
	m.G0 = d + 16
	if q == -1 {
		goto h
	}
	L = 0
i:
	r = L
b:
	m.G0 = e + 16
	return r
d:
	Fn2144(m, C)
	a = m.M
	b = D
	goto a
c:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	if A <= 1073741823 {
		goto j
	}
	b = g
	goto a
g:
	T = Fn1654(m, v)
	a = m.M
	g = T
	goto c
j:
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = B
	if B != 0 {
		b = g
		goto a
	}
	C = n
	D = g
	goto d
h:
	L = h
	goto i
}
func Fn4013(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var B, h, C, d, j, D, E, c, k, e, l, n, F, o, f, p int32
	var q, r, G, s, t, b, H, i, u, g, v, w, x, y, z, A int32
	B = m.G0
	h = B - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l2
	C = m.G0
	d = C - 48
	m.G0 = d
	j = d + 12
	Fn2994(m, j)
	a = m.M
	D = Fn3065(m, j, l1, l2)
	a = m.M
	if -1 < D {
		goto e
	}
	Fn2998(m, d+12)
	a = m.M
	c = 0
f:
	m.G0 = d + 48
	if c == 0 {
		goto c
	}
	k = l0 + 88
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l != -5524 {
		goto g
	}
	n = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	o = F + 88
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if f == n {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	G = *(*int32)(unsafe.Add(a, _consts[8]))
	s = G
h:
	Fn4107(m, l0, s, c)
	a = m.M
	if e == 0 {
		goto a
	}
	t = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(t)))
	if b != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = e
d:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	m.G0 = h + 16
	return
e:
	E = Fn3011(m, d+12)
	a = m.M
	c = E
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[55])))
	if r != 0 {
		s = r
		goto h
	}
	goto b
a:
	goto d
i:
	H = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if H == 0 {
		goto j
	}
	i = l0 + 88
	u = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	Fn1104(m, b, e)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	if g == u {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = w
	if w != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto d
j:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = e
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn4014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, q, J, r, g, s, t, K, j, u, v, L, N, O, w, x int32
	var b, y, P, d, e, k, l, z, Q, R, S, A, T, U, f, B int32
	var C, n, c, D, E, F, h, G, i, H, I, o int32
	_ = T
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != -5524 {
		goto j
	}
	q = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	r = J + 88
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if g == q {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
a:
	j = 0
k:
	u = -1
	v = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if v != 0 {
		goto l
	}
	L = Fn4118(m, 0, j)
	a = m.M
	w = L
m:
	if w == 0 {
		o = u
		goto e
	}
	x = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	if l1 == 0 {
		goto n
	}
	y = -9
	P = m.G0
	d = P - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(l1)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	if b == 0 {
		goto f
	}
	e = Fn2152(m, b)
	a = m.M
	if e != 0 {
		goto o
	}
	n = -1
g:
	m.G0 = d + 16
	if n < 0 {
		o = u
		goto e
	}
n:
	c = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if c == 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
h:
	if c != 0 {
		goto p
	}
	h = b
b:
	G = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = h
	if i == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < H {
		goto c
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	if I != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
c:
	o = 0
e:
	return o
j:
	K = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[55])))
	j = K
	goto k
l:
	N = *(*int32)(unsafe.Add(a, uint32(v+4)))
	O = Fn4118(m, N, j)
	a = m.M
	w = O
	goto m
f:
	n = 0
	goto g
o:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	k = 0
	l = Fn3114(m, e, d+12)
	a = m.M
	if l == k {
		f = k
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Q = Fn12685(m, l)
	a = m.M
	if z == Q {
		goto q
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, S, 16867209)
	a = m.M
	f = R
d:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto i
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto i
	}
	Fn2144(m, e)
	a = m.M
i:
	if f != 0 {
		goto r
	}
	n = -1
	goto g
q:
	A = Fn2358(m, z+1)
	a = m.M
	if A == 0 {
		T = Fn4137(m)
		a = m.M
		f = k
		goto d
	}
	U = Fn12681(m, A, l)
	a = m.M
	f = U
	goto d
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	goto f
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		h = c
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		h = c
		goto b
	}
	Fn2144(m, b)
	a = m.M
	h = c
	goto b
}
func Fn4069(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, d, n, b, o, D, f, E, g, F, p, h, G, i, c, q int32
	var r, s, t, j, u, v, w, k, x, y, H, e, z, I, l, J int32
	var K, L, A, B int32
	_, _ = K, L
	C = m.G0
	d = C - 16
	m.G0 = d
	n = -1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	b = Fn3114(m, l1, d+12)
	a = m.M
	if b == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b&3 == 0 {
		c = b
		goto a
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if D != 0 {
		goto d
	}
	z = b - b
e:
	if o == z {
		goto f
	}
	I = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, I, 16867209)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	B = n
g:
	m.G0 = d + 16
	return B
h:
	L = Fn12680(m, l, b)
	a = m.M
	A = 0
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = A
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
	B = A
	goto g
f:
	l = Fn2358(m, o+1)
	a = m.M
	if l != 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	K = Fn1132(m, J)
	a = m.M
	goto c
b:
	z = e - b
	goto e
a:
	q = c + -5
	r = c + -4
i:
	s = 4
	t = q + s
	j = r + s
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	v = -2139062144
	if (16843008-u|u)&v == v {
		q = t
		r = j
		goto i
	}
	w = t
	k = j
j:
	x = 1
	y = w + x
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if H != 0 {
		w = y
		k = k + x
		goto j
	}
	e = y
	goto b
d:
	f = b + 1
	if f&3 == 0 {
		c = f
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if E == 0 {
		e = f
		goto b
	}
	g = b + 2
	if g&3 == 0 {
		c = g
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if F == 0 {
		e = g
		goto b
	}
	p = 3
	h = b + p
	if h&p == 0 {
		c = h
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if G == 0 {
		e = h
		goto b
	}
	i = b + 4
	if i&3 != 0 {
		e = i
		goto b
	}
	c = i
	goto a
}
func Fn4071(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, v, h, w, x, i, j, k, c, l, n, o, y, p int32
	var d, q, r, z, A, s, e, t, u int32
	f = l0 + 4
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = g
		v = *(*int32)(unsafe.Add(a, _consts[0]))
		h = v + 88
		w = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = g
		x = Fn4035(m, b, 1)
		a = m.M
		if -1 < x {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)))
			if i == 0 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(b+20)))
				if j == 0 {
				} else {
					m.T0[j].(func(*base.Module, int32))(m, i)
					a = m.M
				}
				*(*int32)(unsafe.Add(a, uint32(b))) = 0
			}
			k = b + 4
			c = *(*int32)(unsafe.Add(a, uint32(k)))
			if c == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(k))) = 0
				l = *(*int32)(unsafe.Add(a, uint32(c)))
				if 1073741823 < l {
				} else {
					n = l + -1
					*(*int32)(unsafe.Add(a, uint32(c))) = n
					if n != 0 {
					} else {
						Fn2144(m, c)
						a = m.M
					}
				}
			}
			o = 0
			y = *(*int32)(unsafe.Add(a, _consts[0]))
			p = y + 88
			d = *(*int32)(unsafe.Add(a, uint32(p)))
			*(*int32)(unsafe.Add(a, uint32(p))) = o
			if d == o {
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < q {
				} else {
					r = q + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = r
					if r != 0 {
					} else {
						Fn2144(m, d)
						a = m.M
					}
				}
			}
		}
		z = 0
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		s = A + 88
		e = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = w
		if e == z {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < t {
			} else {
				u = t + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = u
				if u != 0 {
				} else {
					Fn2144(m, e)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn4081(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, E, F, b, G, h, i, j, k, H, e, f, l, I, c, n int32
	var o, J, p, d, q, K, r, L, s, t, N, O, u, P, v, Q int32
	var R, w, g, x, S, y int32
	var z, A, T, B, C int64
	if l1 != 0 {
		goto f
	}
	Fn4147(m, 16960771, 714)
	a = m.M
b:
	p = -1
g:
	d = p
c:
	if d != -1 {
		goto d
	}
	q = 0
	K = *(*int32)(unsafe.Add(a, _consts[0]))
	r = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if r == q {
		s = q
		goto h
	}
	L = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = L
h:
	if s == 0 {
		goto d
	}
	t = 0
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	O = *(*int32)(unsafe.Add(a, _consts[0]))
	u = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if u == t {
		v = t
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = P
i:
	Q = Fn4118(m, v, N)
	a = m.M
	if Q == 0 {
		y = -1
		goto e
	}
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, R, 16841034)
	a = m.M
	return -1
e:
	return y
d:
	w = 8
	g = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	z = 0
	*(*int64)(unsafe.Add(a, uint32(l2))) = z
	A = -1
	x = l2 + w
	*(*int64)(unsafe.Add(a, uint32(x))) = A
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	if g == 0 {
		C = A
		goto j
	}
	if g != 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, S, 16954805)
	a = m.M
	B = -1
l:
	C = B
j:
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1770
	*(*int64)(unsafe.Add(a, uint32(x))) = C
	y = 0
	goto e
f:
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if E&1 == 0 {
		F = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, F, 16951298)
		a = m.M
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(15 < uint32(b)) {
		G = *(*int32)(unsafe.Add(a, uint32(l1+12)))
		d = G * (1 - b&3)
		goto c
	}
	h = 3
	i = int32(uint32(b) >> (uint(h) % 32))
	j = b & h
	k = i<<2 + l1
	H = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = H
	f = k + 4
	l = i + -1
m:
	if 3 < uint32(e) {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(f)))
	c = I | e<<30
	n = l + -1
	if 0 < n {
		e = c
		f = f + -4
		l = n
		goto m
	}
	if c < 0 {
		goto n
	}
	d = c * (1 - j)
	goto c
a:
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, J, 16803312)
	a = m.M
	goto b
n:
	if uint32(j) < 2 {
		goto a
	}
	o = -2147483648
	if c == o {
		p = o
		goto g
	}
	goto a
k:
	T = *(*int64)(unsafe.Add(a, uint32(g+3648)))
	B = T
	goto l
}
func Fn4108(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, n, e, g, d, h, i, o, c, j, p, q, b, k, l int32
	f = 0
	n = m.G0
	e = n - 16
	m.G0 = e
	g = l0 + 88
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	if d == f {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < h {
		} else {
			i = h + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = i
			if i != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	o = m.G0
	c = o - 48
	m.G0 = c
	j = c + 12
	Fn2994(m, j)
	a = m.M
	p = Fn3065(m, j, l2, l3)
	a = m.M
	if -1 < p {
		q = Fn3011(m, c+12)
		a = m.M
		b = q
	} else {
		Fn2998(m, c+12)
		a = m.M
		b = 0
	}
	m.G0 = c + 48
	if b == 0 {
	} else {
		Fn4107(m, l0, l1, b)
		a = m.M
		k = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < k {
		} else {
			l = k + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = l
			if l != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	m.G0 = e + 16
	return 0
}
func Fn4130(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, p, e, g, h, c, i, j, d, k, l, n, o int32
	if l1 == 0 {
		goto a
	}
	f = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	return
a:
	return
c:
	p = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if p == 0 {
		goto d
	}
	e = l0 + 88
	g = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	h = b + 24
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	if c == g {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	d = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = b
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
	Fn2144(m, d)
	a = m.M
	return
d:
	*(*int32)(unsafe.Add(a, uint32(l0+88))) = l1
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn4186(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c == 0 {
		goto d
	}
	d = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, c, l2)
	a = m.M
	if d != 0 {
		b = d
		goto a
	}
d:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
		goto e
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
e:
	g = l0 + 8
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 1 {
		goto b
	}
	i = 3
	if h&i == i {
		goto b
	}
	j = Fn4194(m, g, l1, l2)
	a = m.M
	if j != 0 {
		b = j
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 1 {
		goto c
	}
	l = 3
	if k&l == l {
		goto c
	}
	n = Fn4194(m, l0, l1, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
c:
	o = Fn4196(m, l0, l1, l2)
	a = m.M
	b = o
a:
	return b
}
func Fn4210(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, e, p, b, f, c, g, h, i, q, j, k, r, l, n int32
	var s int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if o&64 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d+164)))
	if e == 0 {
		goto b
	}
	p = m.T0[e].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if p == 0 {
		goto a
	}
b:
	b = l0 + -4
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f&2 == 0 {
		goto a
	}
	c = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	h = 4
	i = g + h
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	j = 3
	k = f & -4
	*(*int32)(unsafe.Add(a, uint32(i))) = q&j | k
	*(*int32)(unsafe.Add(a, uint32(k))) = g
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	l = l1 + h
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(b))) = r&j | n
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	*(*int32)(unsafe.Add(a, uint32(l))) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = s & -3
a:
	return 0
}
func Fn4224(m *base.Module, l0 int32) {
	a := m.M
	var k, c, d, b, e, l, f, n, g, o, p, h, q, r, i, j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(k+84)))
	d = l0 + -8
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	if b == 0 {
	} else {
		e = -4
		l = *(*int32)(unsafe.Add(a, uint32(l0+e)))
		f = l & e
		*(*int32)(unsafe.Add(a, uint32(f))) = b
		n = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = n
		g = b + 4
		o = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = o&3 | f
		p = *(*int32)(unsafe.Add(a, _consts[10]))
		h = p + 3824
		q = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(h))) = q + -1
	}
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	i = r + 3752
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	}
	Fn2375(m, l0+(c<<17>>31-base.B2i32(c&24 != 0))<<3)
	a = m.M
	return
}
func Fn4238(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, c, d, h, i, j, k, l, n, e, b, o, p, q, r, s int32
	var f int32
	_, _ = l, q
	g = m.G0
	c = g - 16
	m.G0 = c
	if l0 == 0 {
		goto a
	}
	d = 4
	h = *(*int32)(unsafe.Add(a, uint32(l0+d)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&d == 0 {
		goto a
	}
	if l1 == 0 {
		goto b
	}
	if l3 == 0 {
		goto a
	}
	if l2 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if k&536870912 == 0 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = Fn4235(m, l0+16, r, l1, 0, l2, l3, c+12)
	a = m.M
	f = s
d:
	m.G0 = c + 16
	return f
a:
	l = 0
	n = m.G0
	e = 16
	b = n - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961155
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1435
	o = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = Fn4108(m, o, p, 16879944, b)
	a = m.M
	m.G0 = b + e
	f = 0
	goto d
b:
	if l2 == 0 {
		goto a
	}
	if l3 != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn4302(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 20234700
	e = *(*int32)(unsafe.Add(a, _consts[56]))
	h = *(*int32)(unsafe.Add(a, _consts[57]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4221(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = l + 1
d:
	Fn2197(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if x&4 == 0 {
		goto a
	}
	Fn1893(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1785
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		goto f
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4304(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 20234912
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[62]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4221(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = l + 1
d:
	Fn2197(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if x&4 == 0 {
		goto a
	}
	Fn1893(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1786
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		goto f
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4306(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 20235124
	e = *(*int32)(unsafe.Add(a, _consts[64]))
	h = *(*int32)(unsafe.Add(a, _consts[65]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[66]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4221(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = l + 1
d:
	Fn2197(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if x&4 == 0 {
		goto a
	}
	Fn1893(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1787
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		goto f
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4312(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 20234912
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[62]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4221(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = l + 1
d:
	Fn2197(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if x&4 == 0 {
		goto a
	}
	Fn1893(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1786
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		goto f
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4327(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 20234700
	e = *(*int32)(unsafe.Add(a, _consts[56]))
	h = *(*int32)(unsafe.Add(a, _consts[57]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[58]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4221(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[59]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[59])) = l + 1
d:
	Fn2197(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if x&4 == 0 {
		goto a
	}
	Fn1893(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1785
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		goto f
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4328(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 20234912
	e = *(*int32)(unsafe.Add(a, _consts[60]))
	h = *(*int32)(unsafe.Add(a, _consts[61]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[62]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4221(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[63]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[63])) = l + 1
d:
	Fn2197(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[60])))
	if x&4 == 0 {
		goto a
	}
	Fn1893(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1786
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		goto f
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4329(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, e, h, i, v, w, j, k, b, l, x, n, o, y, d int32
	var z, p, q, r, s, t, A, u, B int32
	var c int64
	f = 0
	g = 20235124
	e = *(*int32)(unsafe.Add(a, _consts[64]))
	h = *(*int32)(unsafe.Add(a, _consts[65]))
	if e&4 == f {
		k = h
		goto c
	}
	i = *(*int32)(unsafe.Add(a, _consts[66]))
	v = *(*int32)(unsafe.Add(a, uint32(i+16)))
	w = *(*int32)(unsafe.Add(a, uint32(i+12)))
	j = v + w
	k = h + j<<2 + (j+3)&-4 + 4
c:
	b = Fn4221(m, k, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	l = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < l {
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = l + 1
d:
	Fn2197(m, b)
	a = m.M
	x = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if x&4 == 0 {
		goto a
	}
	Fn1893(m, b, g)
	a = m.M
a:
	if b == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
e:
	*(*int32)(unsafe.Add(a, uint32(b+80))) = 1787
	o = 8
	*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
	y = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	*(*int32)(unsafe.Add(a, uint32(b+12))) = y
	c = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = c
	*(*int64)(unsafe.Add(a, uint32(b+24))) = c
	*(*int64)(unsafe.Add(a, uint32(b+32))) = c
	*(*int64)(unsafe.Add(a, uint32(b+40))) = c
	*(*int64)(unsafe.Add(a, uint32(b+48))) = c
	*(*int64)(unsafe.Add(a, uint32(b+56))) = c
	*(*int64)(unsafe.Add(a, uint32(b+64))) = c
	*(*int64)(unsafe.Add(a, uint32(b+69))) = c
	d = b + -8
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == 0 {
		goto f
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	return b
f:
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(s))) = d
	t = b + -4
	A = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | A&3
	u = p + 3824
	B = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = B + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = d
	goto b
}
func Fn4356(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, d, q, b, e, r, c, f, g, h, i, j, s, k, t, u int32
	var l, n, v, o int32
	_ = s
	p = m.G0
	d = p - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = *(*int32)(unsafe.Add(a, uint32(q+3848)))
	if b != 0 {
		goto d
	}
	e = 0
	r = *(*int32)(unsafe.Add(a, _consts[51]))
	c = Fn3052(m, 16844668)
	a = m.M
	if c == e {
		goto a
	}
	Fn4107(m, l0, r, c)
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
	Fn2144(m, c)
	a = m.M
a:
	o = e
e:
	m.G0 = d + 16
	return o
d:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
f:
	i = d + 12
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j == 20190240 {
		goto g
	}
	if j != 20193232 {
		goto h
	}
g:
	s = Fn1799(m, b, l1, i)
	a = m.M
b:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	o = v
	goto e
h:
	k = Fn504(m, b, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	if k != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[9]))
	u = Fn4122(m, t)
	a = m.M
	if u == 0 {
		goto b
	}
	Fn4127(m)
	a = m.M
	goto b
}
func Fn4408(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, c, b, k, e, f, d, l int32
	var g int64
	h = *(*int32)(unsafe.Add(a, _consts[68]))
	if h == 0 {
		i = 0
		j = *(*int32)(unsafe.Add(a, _consts[69]))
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
		d = Fn12722(m, f)
		a = m.M
		if d != 0 {
			if b == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, _consts[69]))
				base.MemoryCopy(m, d, l, b)
			}
			g = 0
			*(*int64)(unsafe.Add(a, uint32(l0))) = g
			*(*int32)(unsafe.Add(a, _consts[68])) = d
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
			return
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
		*(*int64)(unsafe.Add(a, uint32(l0))) = 1
		return
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16947070
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795567
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
}
func Fn4444(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, o, g, c, p, q, r, b, s, t, u, h, v, i, w, d int32
	var j, x, y, k, e, z, A, l, n int32
	_ = v
	if l2 == 2 {
		goto b
	}
	f = 2
	o = Fn4245(m, 16841838, l2, f, f)
	a = m.M
	if o == 0 {
		return 0
	}
b:
	g = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+g)))
	p = *(*int32)(unsafe.Add(a, uint32(c+g)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&16 != 0 {
		goto c
	}
	r = m.G0
	b = r - 16
	m.G0 = b
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	if c != 20198636 {
		goto d
	}
	h = 16920033
e:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17001895
	*(*int32)(unsafe.Add(a, uint32(b))) = 16841838
	v = Fn4103(m, s, 16847981, b)
	a = m.M
	m.G0 = b + 16
	return 0
c:
	i = 0
	w = *(*int32)(unsafe.Add(a, _consts[10]))
	d = *(*int32)(unsafe.Add(a, uint32(w+3888)))
	if d == i {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if j == 20213584 {
		goto a
	}
	x = Fn2627(m, j, 20213584)
	a = m.M
	if x != 0 {
		goto a
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	k = -1
g:
	if k < 0 {
		n = i
		goto h
	}
f:
	e = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	A = Fn4400(m, z, c, e)
	a = m.M
	if A < e {
		goto i
	}
	l = 20198636
j:
	n = l
h:
	return n
d:
	t = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = *(*int32)(unsafe.Add(a, uint32(t+12)))
	h = u
	goto e
a:
	y = Fn2468(m, d, c)
	a = m.M
	k = y
	goto g
i:
	l = e
	goto j
}
func Fn4466(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, j, e, f, D, E, k, b, l, n, o, F, p, q, r, s int32
	var t, h, u, G, v, H, c, I, w, g, x, J, K, y, z, A int32
	var B, L, C, N, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	if -1 < d {
		goto f
	}
	Fn4147(m, 16960581, 265)
	a = m.M
	c = 0
c:
	if c == 0 {
		return 0
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I < 1 {
		goto a
	}
	w = 0
	g = w
	x = w
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+g)))
	y = Fn3047(m, K, -1)
	a = m.M
	if y != 0 {
		goto h
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		i = z
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		i = z
		goto b
	}
	Fn2144(m, c)
	a = m.M
	return 0
f:
	j = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70])))
	if f == j {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[70]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[71]))) = E + -1
	Fn2197(m, f)
	a = m.M
	b = f
j:
	if d != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
l:
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	u = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | G&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	v = q + 3824
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	c = b
	goto c
d:
	c = p
	goto c
i:
	k = Fn4220(m, 20187664)
	a = m.M
	if k == 0 {
		p = j
		goto d
	}
	b = k
	goto j
k:
	l = Fn2363(m, d, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l
	if l != 0 {
		goto l
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	F = Fn4137(m)
	a = m.M
	p = F
	goto d
b:
	return i
a:
	i = c
	goto b
h:
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(L+g))) = y
	C = x + 1
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C < N {
		g = g + 4
		x = C
		goto g
	}
	goto a
	goto a
}
func Fn4470(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, j, c, k, b, l, n, o, p, q, r, s, t, u, e, f int32
	var v int32
	var g, w, x, h, y, z, i int64
	d = 0
	j = m.G0
	c = j - 16
	m.G0 = c
	k = m.G0
	b = k - 80
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if l == d {
		goto d
	}
	g = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = g
e:
	q = *(*int32)(unsafe.Add(a, _consts[73]))
	if q == 0 {
		goto f
	}
	h = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(c))) = h
a:
	m.G0 = b + 80
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if u == 0 {
		goto g
	}
	y = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = y
	z = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
b:
	m.G0 = c + 16
	return
d:
	n = 0
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[72])) = uint8(o)
	Fn4754(m, b+64, 20243040)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if p == n {
		goto e
	}
	w = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(c))) = x
	goto a
f:
	Fn4690(m, b+24, l1)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if r == 0 {
		Fn4717(m, c, b+24, 0)
		a = m.M
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	s = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = t
	Fn4717(m, c, b+24, b+8)
	a = m.M
	goto a
g:
	if l3 == 0 {
		f = d
		goto c
	}
	e = Fn2366(m, l3)
	a = m.M
	if e != 0 {
		f = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16902907
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
c:
	v = *(*int32)(unsafe.Add(a, uint32(l2)))
	Fn2361(m, v)
	a = m.M
	i = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l2))) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = i
	goto b
}
func Fn4622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, E, b, p, g, h, F, G, q, c, r, s, t, u, j, v int32
	var H, w, I, k, x, J, f, K, L, N, O, l, y, z, P, Q int32
	var R, i, S, A, T, U, V, d, n, B, C, D, o int32
	_ = O
	e = 0
	E = m.G0
	b = E - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + l1
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70])))
	if h == p {
		goto f
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[70]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[71]))) = G + -1
	Fn2197(m, h)
	a = m.M
	c = h
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	r = *(*int32)(unsafe.Add(a, _consts[10]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	j = c + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	v = c + -4
	H = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | H&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = e
	*(*int32)(unsafe.Add(a, uint32(c+8))) = e
	w = r + 3824
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	k = c
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = k
	if k == 0 {
		o = e
		goto c
	}
	x = b + 12
	J = m.G0
	f = J - 16
	m.G0 = f
	K = Fn4117(m)
	a = m.M
	if K == 0 {
		goto i
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[37]))
	O = Fn12646(m, 17053893, 41, 1, N)
	a = m.M
	d = L
a:
	m.G0 = f + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+40))
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < B {
		goto d
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = C
	if C != 0 {
		goto d
	}
	Fn2144(m, n)
	a = m.M
d:
	D = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if D == 0 {
		o = d
		goto c
	}
	Fn2365(m, D)
	a = m.M
	o = d
c:
	m.G0 = b + 48
	return o
j:
	k = p
	goto h
f:
	q = Fn4220(m, 20187664)
	a = m.M
	if q == 0 {
		goto j
	}
	c = q
	goto g
i:
	l = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if l == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = y - l
	z = 0
	P = Fn5019(m, 16846559, 17051485, f)
	a = m.M
	if !(z <= P) {
		d = z
		goto a
	}
b:
	A = Fn4623(m, x)
	a = m.M
	if A != 0 {
		d = A
		goto a
	}
	T = Fn4117(m)
	a = m.M
	if T != 0 {
		d = 0
		goto a
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, V, 16799496)
	a = m.M
	d = U
	goto a
e:
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if Q != 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if R == 0 {
		goto b
	}
k:
	i = 0
	S = Fn5019(m, 16955022, i, i)
	a = m.M
	if S < i {
		d = i
		goto a
	}
	goto b
	goto b
}
func Fn4646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, e, i, j, w, x, k, y, f, b, l, z, h, n, o, A int32
	var B, C, D, p, E, F, G, c, q, r, d, s, H, t, I, u int32
	var J, K, L, N, g int32
	_, _ = G, N
	v = m.G0
	e = v - 16
	m.G0 = e
	if l0 == 20198636 {
		g = 1
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if j == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(j+132)))
	if w == 0 {
		goto d
	}
	x = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	y = m.G0
	f = y - 16
	m.G0 = f
	b = Fn507(m, l0)
	a = m.M
	if b != 0 {
		goto f
	}
	d = -1
c:
	m.G0 = f + 16
	if d != -1 {
		goto g
	}
	s = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if t == s {
		u = s
		goto h
	}
	I = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = I
h:
	if u != 0 {
		g = x
		goto b
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	g = 1
b:
	m.G0 = e + 16
	return g
d:
	J = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = Fn4103(m, L, 17044222, e)
	a = m.M
	g = K
	goto b
f:
	l = Fn1656(m, b)
	a = m.M
	if l != -1 {
		c = l
		goto e
	}
	z = 0
	h = *(*int32)(unsafe.Add(a, _consts[0]))
	n = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if n == z {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if o == 0 {
		goto a
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = Fn4118(m, o, B)
	a = m.M
	if C == A {
		goto a
	}
	Fn4109(m, h)
	a = m.M
	if k != 0 {
		goto i
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if D&3 == 2 {
		goto j
	}
	p = 2147483647
k:
	c = p
e:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		d = c
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		d = c
		goto c
	}
	Fn2144(m, b)
	a = m.M
	d = c
	goto c
a:
	c = -1
	goto e
i:
	E = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = F
	G = Fn4108(m, h, k, 16871016, f)
	a = m.M
	goto a
j:
	p = -2147483648
	goto k
}
func Fn4681(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, h, i, e, j, k, l, f, c, g int32
	b = Fn2367(m, l0)
	a = m.M
	if b == 0 {
		g = -1
		goto a
	}
	d = Fn2367(m, l1)
	a = m.M
	if d != 0 {
		goto d
	}
	Fn2361(m, b)
	a = m.M
	return -1
a:
	return g
d:
	h = *(*int32)(unsafe.Add(a, _consts[74]))
	if h != 0 {
		goto b
	}
	i = 0
	e = *(*int32)(unsafe.Add(a, _consts[75]))
	if e == i {
		goto b
	}
	Fn2361(m, e)
	a = m.M
	j = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = j
b:
	k = *(*int32)(unsafe.Add(a, _consts[76]))
	if k != 0 {
		goto c
	}
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[77]))
	if f == l {
		goto c
	}
	Fn2361(m, f)
	a = m.M
c:
	c = 0
	*(*int32)(unsafe.Add(a, _consts[75])) = b
	*(*int32)(unsafe.Add(a, _consts[77])) = d
	*(*int32)(unsafe.Add(a, _consts[74])) = c
	*(*int32)(unsafe.Add(a, _consts[76])) = c
	g = c
	goto a
}
func Fn4738(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var F, r, G, H, I, b, J, K, L, s, f, d, N, O, P, Q int32
	var g, R, h, S, t, i, T, j, c, u, v, w, x, k, y, z int32
	var A, l, B, C, U, e, n, D, E, V, W, X, Y, Z, aa, ab int32
	var o, ac, p, ad, ae, af, q int32
	_, _, _, _ = H, ab, ae, af
	F = m.G0
	r = F - 16
	m.G0 = r
	G = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if G != 0 {
		goto i
	}
	H = 0
	I = 1
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(I)
	b = *(*int32)(unsafe.Add(a, _consts[37]))
	J = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if -1 < J {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+56))
	f = K
c:
	if -1 < f {
		d = f
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 8
	d = -1
d:
	N = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = N
	O = Fn12336(m, d, 17052848, 20)
	a = m.M
	if -1 < O {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, _consts[79]))
	if P == 27 {
		goto d
	}
k:
	if l0 == 0 {
		goto e
	}
	if l0&3 == 0 {
		c = l0
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 0 {
		goto l
	}
	n = l0 - l0
m:
	D = 2147483647
	if uint32(n) < uint32(D) {
		goto n
	}
	E = D
f:
	V = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = V
	W = Fn12336(m, d, l0, E)
	a = m.M
	if -1 < W {
		goto g
	}
	X = *(*int32)(unsafe.Add(a, _consts[79]))
	if X == 27 {
		goto f
	}
g:
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = Y
	Z = Fn12336(m, d, 17053073, 2)
	a = m.M
	if -1 < Z {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, _consts[79]))
	if aa == 27 {
		goto g
	}
e:
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l2
	ab = Fn12717(m, b, l1, l2)
	a = m.M
	o = 10
	ac = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if o == ac {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if p == ad {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p + 1
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(o)
o:
	af = Fn12620(m, b)
	a = m.M
	q = 0
	Fn4723(m, d, q, q, q, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	base.Wasm_trap_unreachable()
	for {
	}
j:
	L = Fn12614(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if L == 0 {
		f = s
		goto c
	}
	Fn12615(m, b)
	a = m.M
	f = s
	goto c
b:
	n = e - l0
	goto m
a:
	u = c + -5
	v = c + -4
p:
	w = 4
	x = u + w
	k = v + w
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = k
		goto p
	}
	A = x
	l = k
q:
	B = 1
	C = A + B
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if U != 0 {
		A = C
		l = l + B
		goto q
	}
	e = C
	goto b
l:
	g = l0 + 1
	if g&3 == 0 {
		c = g
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if R == 0 {
		e = g
		goto b
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto a
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S == 0 {
		e = h
		goto b
	}
	t = 3
	i = l0 + t
	if i&t == 0 {
		c = i
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if T == 0 {
		e = i
		goto b
	}
	j = l0 + 4
	if j&3 != 0 {
		e = j
		goto b
	}
	c = j
	goto a
n:
	E = n
	goto f
h:
	ae = Fn12636(m, b, o)
	a = m.M
	goto o
}
func Fn4773(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, c, e, f, g, h, b, i, j, k, l, w, n, x, y, o int32
	var p, q, r, z, s, A, t, B, u, d int32
	_ = w
	v = m.G0
	c = v - 16
	m.G0 = c
	e = 20198636
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = f + 3904
	Fn4606(m, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(f+3848)))
	if h != 0 {
		goto d
	}
	b = e
e:
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
f:
	Fn4608(m, g)
	a = m.M
	if b == 20198636 {
		d = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	j = 20279776
	k = c + 12
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l == 20190240 {
		goto g
	}
	if l != 20193232 {
		goto h
	}
g:
	w = Fn1799(m, b, j, k)
	a = m.M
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
	Fn2144(m, b)
	a = m.M
c:
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if q != 0 {
		d = q
		goto b
	}
	r = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if s == r {
		t = r
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = A
i:
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t != 0 {
		goto j
	}
	u = 20198636
k:
	d = u
b:
	m.G0 = c + 16
	return d
d:
	b = h
	goto e
h:
	n = Fn504(m, b, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	if n != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[9]))
	y = Fn4122(m, x)
	a = m.M
	if y == 0 {
		goto a
	}
	Fn4127(m)
	a = m.M
	goto a
j:
	u = B
	goto k
}
func Fn4774(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, E, l, F, n, o, G, g, p, d, q, r, e, s, t, u int32
	var v, H, h, w, x, I, J, y, K, b, i, z, L, c, N, A int32
	var B, C, j, D, f int32
	if l0 == 0 {
		goto e
	}
	if l0 != 20198636 {
		goto f
	}
e:
	k = 0
	E = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if l == k {
		n = k
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = F
g:
	if n != 0 {
		f = -1
		goto a
	}
	o = 20279776
	G = m.G0
	g = G - 16
	m.G0 = g
	p = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	d = Fn3070(m, 16943803, g)
	a = m.M
	if d == 0 {
		goto b
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[80]))
	e = Fn4143(m, p, r, d, o, q, q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	if e == 0 {
		goto b
	}
	Fn4107(m, p, r, e)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	m.G0 = g + 16
	return -1
a:
	return f
f:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H == 20198044 {
		return 0
	}
	h = -1
	w = 16923571
	x = Fn12685(m, w)
	a = m.M
	if h < x {
		goto h
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, J, 16900328)
	a = m.M
	b = I
i:
	if b == 0 {
		f = h
		goto a
	}
	i = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	L = *(*int32)(unsafe.Add(a, _consts[81]))
	c = Fn4143(m, z, L, b, 20279776, i, i)
	a = m.M
	if c == i {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Fn4107(m, z, N, c)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		f = h
		goto a
	}
	j = -1
	D = C + j
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		f = j
		goto a
	}
	Fn2144(m, b)
	a = m.M
	f = j
	goto a
h:
	y = 0
	K = Fn3050(m, w, x, 1, y, y)
	a = m.M
	b = K
	goto i
}
func Fn4782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, d, h, i, j, e, k, l, f, c, n, o, p int32
	_ = k
	b = Fn4780(m, l0, l1)
	a = m.M
	if b == 0 {
	} else {
		g = m.G0
		d = g - 16
		m.G0 = d
		h = *(*int32)(unsafe.Add(a, _consts[82]))
		if h != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[82])) = 1
			i = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
			if i != 0 {
			} else {
				j = 1
				*(*uint8)(unsafe.Add(a, _consts[83])) = uint8(j)
			}
			e = 20244208
			k = Fn12477(m, e)
			a = m.M
			l = Fn12478(m, e, 20130272)
			a = m.M
			if l != 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[84])) = e
			}
		}
		f = Fn12488(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
		m.G0 = d + 16
		c = b + 16
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = n | 2
		*(*int32)(unsafe.Add(a, uint32(b+108))) = f
		o = *(*int32)(unsafe.Add(a, _consts[85]))
		if o != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[85])) = b
			p = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = p | 8
		}
	}
	return b
}
func Fn4791(m *base.Module, l0 int32) {
	a := m.M
	var j, b, k, f, g, l, n, h, o, i, p, q, r, c, d, s int32
	var t, u, v, w, x, y, e int32
	_, _, _, _, _, _, _ = q, s, u, v, w, x, y
	j = m.G0
	b = j - 16
	m.G0 = b
	if l0 == 0 {
		l = *(*int32)(unsafe.Add(a, _consts[37]))
		n = Fn12625(m, l)
		a = m.M
		Fn4723(m, n, 1, 16913949, 17037819, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[0]))
		if l0 == k {
			*(*int32)(unsafe.Add(a, uint32(b))) = l0
			h = 16913949
			o = m.G0
			i = o - 16
			m.G0 = i
			p = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
			if p != 0 {
				Fn12380(m)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				q = 0
				r = 1
				*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(r)
				c = *(*int32)(unsafe.Add(a, _consts[37]))
				d = Fn12625(m, c)
				a = m.M
				s = Fn5242(m, d, 17052848, 20)
				a = m.M
				t = Fn12685(m, h)
				a = m.M
				u = Fn5242(m, d, h, t)
				a = m.M
				v = Fn5242(m, d, 17053073, 2)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
				w = Fn12717(m, c, 16791537, b)
				a = m.M
				x = Fn12637(m, 10, c)
				a = m.M
				y = Fn12620(m, c)
				a = m.M
				e = 0
				Fn4723(m, d, e, e, e, -1)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			f = 0
			Fn4763(m, l0, f, f)
			a = m.M
			g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			if l0 != g+114856 {
				Fn2361(m, l0)
				a = m.M
			} else {
				base.MemoryCopy(m, l0, int32(17484064), int32(840))
				*(*int32)(unsafe.Add(a, uint32(g+3700))) = l0
			}
			m.G0 = b + 16
			return
		}
	}
}
func Fn4798(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, j, v, w, k, x, l, n, c, y, d, o, p, e int32
	var q, r, z, s, f, t, u, g int32
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if i == h {
		g = h
		goto b
	}
	b = i
e:
	j = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < j {
		goto f
	}
	if j == 1 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+28)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	k = w & -2
	x = *(*int32)(unsafe.Add(a, uint32(k+120)))
	if uint32(k+x<<1+128) <= uint32(v) {
		goto d
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l != 0 {
		b = l
		goto e
	}
	g = h
b:
	return g
d:
	n = *(*int32)(unsafe.Add(a, uint32(b+24)))
	if n != 0 {
		e = n
		goto g
	}
	c = Fn4125(m)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn1401(m, y&-2)
	a = m.M
	if d != 0 {
		goto h
	}
	if c == 0 {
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
	Fn2144(m, c)
	a = m.M
i:
	if d == 0 {
		goto j
	}
	e = d
g:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		g = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
	return e
j:
	r = 0
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	s = z + 88
	f = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r
	if f == r {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	g = 0
	goto b
a:
	goto i
h:
	Fn4105(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b
	goto a
}
func Fn4838(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, H, t, g, h, u, v, w, i, x, I, y, j, k, J, K int32
	var c, l, L, N, O, z, A, B, n, P, o, Q, b, C, R, p int32
	var S, T, U, q, D, E, V, d, r, F, G, f, W, s int32
	if l2 == 0 {
		goto i
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if e == 20193232 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if H&536870912 != 0 {
		goto a
	}
	t = 20193232
	g = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if g != 0 {
		goto j
	}
	h = e
k:
	if h != t {
		goto l
	}
	k = 1
e:
	if k != 0 {
		goto a
	}
i:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, K, 16798207)
	a = m.M
	return J
a:
	c = Fn3052(m, 16964884)
	a = m.M
	if c != 0 {
		goto m
	}
	n = -1
n:
	if n < 0 {
		s = 0
		goto f
	}
	if n != 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = *(*int32)(unsafe.Add(a, uint32(P+3844)))
	Q = m.G0
	b = Q - 16
	m.G0 = b
	C = Fn3052(m, 16964884)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = C
	if C != 0 {
		goto p
	}
	f = -1
b:
	m.G0 = b + 16
	if f < 0 {
		s = 0
		goto f
	}
o:
	W = Fn3726(m, l1, l2, l3)
	a = m.M
	s = W
f:
	return s
c:
	k = j
	goto e
j:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if w < 1 {
		j = v
		goto c
	}
	i = g + 16
	x = w
q:
	I = *(*int32)(unsafe.Add(a, uint32(i)))
	if I == t {
		goto r
	}
	y = x + -1
	if y == 0 {
		j = v
		goto c
	}
	i = i + 4
	x = y
	goto q
s:
	j = 0
	goto c
l:
	u = *(*int32)(unsafe.Add(a, uint32(h+128)))
	if u != 0 {
		h = u
		goto k
	}
	goto s
r:
	k = 1
	goto e
m:
	l = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if l == 20193232 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if L&536870912 != 0 {
		goto d
	}
	N = Fn2627(m, l, 20193232)
	a = m.M
	if N != 0 {
		goto d
	}
	Fn4147(m, 16960634, 5251)
	a = m.M
	z = -1
t:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto g
	}
	Fn2144(m, c)
	a = m.M
g:
	n = z
	goto n
d:
	O = Fn1831(m, l2, c)
	a = m.M
	z = O
	goto t
p:
	R = *(*int32)(unsafe.Add(a, _consts[10]))
	Fn3054(m, R, b+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if S&32 != 0 {
		goto u
	}
	if p == 20193232 {
		goto v
	}
	T = Fn2627(m, p, 20193232)
	a = m.M
	if T == 0 {
		goto w
	}
v:
	U = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, U, 16792923)
	a = m.M
	d = -1
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < F {
		f = d
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = G
	if G != 0 {
		f = d
		goto b
	}
	Fn2144(m, r)
	a = m.M
	f = d
	goto b
u:
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	D = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < D {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = D + 1
x:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = E + 1
y:
	V = Fn1792(m, l2, q, o)
	a = m.M
	d = V
	goto h
w:
	Fn4147(m, 16960634, 2799)
	a = m.M
	d = -1
	goto h
}
func Fn4962(m *base.Module, l0 int32) {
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		g = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < g {
		} else {
			h = g + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = h
			if h != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	Fn2365(m, l0)
	a = m.M
	return
}
func Fn4993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, p, d, q, i, j, N, b, k, O, P, Q, r, s, c, R int32
	var t, u, S, v, T, w, x, U, y, z, A, V, e, B, C, D int32
	var f, g, l, E, W, h, F, X, Y, n, G, H, I, Z, J, aa int32
	var K, ab, o int32
	_ = U
	L = m.G0
	p = 16
	d = L - p
	m.G0 = d
	q = 12
	i = *(*int32)(unsafe.Add(a, uint32(l0+q)))
	j = d + q
	N = m.G0
	b = N - p
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if k == 20193232 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(k+84)))
	if O&536870912 != 0 {
		goto a
	}
	P = Fn2627(m, k, 20193232)
	a = m.M
	if P != 0 {
		goto a
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
d:
	m.G0 = b + 16
	if l < 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == 0 {
		o = 0
		goto f
	}
	W = m.G0
	h = W - 16
	m.G0 = h
	F = Fn1653(m, E, h+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if X == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, Y, 16900847)
	a = m.M
i:
	m.G0 = h + 16
	n = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		goto g
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		goto g
	}
	Fn2144(m, n)
	a = m.M
g:
	if -1 < F {
		o = F
		goto f
	}
	I = 0
	Z = *(*int32)(unsafe.Add(a, _consts[0]))
	J = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if J == I {
		K = I
		goto j
	}
	aa = *(*int32)(unsafe.Add(a, uint32(J+4)))
	K = aa
j:
	if K != 0 {
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, ab, 16892806)
	a = m.M
e:
	o = -1
f:
	m.G0 = d + 16
	return o
a:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if Q != 20225472 {
		goto k
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if r != -1 {
		A = r
		goto h
	}
k:
	s = Fn2165(m, l1)
	a = m.M
	if s != -1 {
		A = s
		goto h
	}
	c = Fn4125(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if R == t {
		goto l
	}
	Fn4105(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	l = -1
	goto d
h:
	V = Fn1781(m, i, l1, A, b+12)
	a = m.M
	if V != -3 {
		goto m
	}
	f = 0
	g = -1
c:
	*(*int32)(unsafe.Add(a, uint32(j))) = f
	l = g
	goto d
l:
	u = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if u != 20193232 {
		goto n
	}
	w = 17036955
	x = t
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	U = Fn4103(m, x, w, b)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
	goto b
n:
	S = Fn2627(m, u, 20193232)
	a = m.M
	if S != 0 {
		goto p
	}
	v = 17036996
q:
	T = *(*int32)(unsafe.Add(a, _consts[8]))
	w = v
	x = T
	goto o
p:
	v = 17036955
	goto q
m:
	e = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e == 0 {
		B = 0
		f = B
		g = B
		goto c
	}
	C = 1
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		f = e
		g = C
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = D + 1
	f = e
	g = C
	goto c
}
func Fn5002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, n, o, c, g, p, q, h, r, s, d, i, t, u, j, v int32
	var w, e, k, l, x, y, b int32
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20213584 {
		goto b
	}
	n = Fn2627(m, f, 20213584)
	a = m.M
	if n != 0 {
		goto b
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	c = -1
e:
	if c < 0 {
		b = 0
		goto a
	}
	if c == 0 {
		goto f
	}
	g = l0 + 60
	p = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	q = p | 8
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(q)
f:
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if h == 20213584 {
		goto c
	}
	r = Fn2627(m, h, 20213584)
	a = m.M
	if r != 0 {
		goto c
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	d = -1
g:
	if d < 0 {
		b = 0
		goto a
	}
	if d == 0 {
		goto h
	}
	i = l0 + 60
	t = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	u = t | 16
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(u)
h:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20213584 {
		goto d
	}
	v = Fn2627(m, j, 20213584)
	a = m.M
	if v != 0 {
		goto d
	}
	Fn4147(m, 16960608, 3086)
	a = m.M
	e = -1
i:
	if e < 0 {
		b = 0
		goto a
	}
	k = 1
	if e == 0 {
		b = k
		goto a
	}
	l = l0 + 60
	x = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	y = x | 1024
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(y)
	b = k
a:
	return b
b:
	o = Fn2468(m, l1, 20277432)
	a = m.M
	c = o
	goto e
c:
	s = Fn2468(m, l1, 20277540)
	a = m.M
	d = s
	goto g
d:
	w = Fn2468(m, l1, 20277648)
	a = m.M
	e = w
	goto i
}
func Fn5006(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, g, h, i, q, c, r, s, t, u, d, j, e, k, v, l int32
	var w, n, x, f, y, z, A, o, p int32
	if l1 == 0 {
		return 1
	}
	b = 8
	g = -1
b:
	h = 1
	i = g + h
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if q <= i {
		p = h
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l2+b)))
	r = *(*int32)(unsafe.Add(a, uint32(c+32)))
	s = *(*int32)(unsafe.Add(a, uint32(c+24)))
	t = *(*int32)(unsafe.Add(a, uint32(c+28)))
	u = *(*int32)(unsafe.Add(a, uint32(c+20)))
	d = *(*int32)(unsafe.Add(a, uint32(l1+b)))
	j = 16966298
	e = 0
	k = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if k&64 == e {
		f = e
		goto a
	}
	v = Fn12685(m, j)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if v != l {
		f = e
		goto a
	}
	if k&32 == 0 {
		goto d
	}
	n = d + 20
e:
	x = Fn12675(m, n, j, l)
	a = m.M
	f = base.B2i32(x == 0)
a:
	if f == 0 {
		b = b + 4
		g = i
		goto b
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, z, 16966257)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = 1
	Fn4157(m, A, u, s+o, t, r+o)
	a = m.M
	p = y
c:
	return p
d:
	w = *(*int32)(unsafe.Add(a, uint32(d+28)))
	n = w
	goto e
}
func Fn5056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, b, n, h, i, e, j, k, l, f, o, c, d, p, q int32
	var r, s, v, w, x, g int32
	t = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	h = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[86])))
	i = *(*int32)(unsafe.Add(a, _consts[87]))
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		c = i
		d = e
		goto a
	}
	if e != i {
		c = i
		d = e
		goto a
	}
	j = h + 4
	k = 17501100
c:
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == 0 {
		c = l
		d = f
		goto a
	}
	o = 4
	if f == l {
		j = j + o
		k = k + o
		goto c
	}
	c = l
	d = f
a:
	if base.B2i32(c < d)-base.B2i32(d < c) != 0 {
		goto d
	}
	p = 20275740
	q = *(*int32)(unsafe.Add(a, _consts[88]))
	if 1073741823 < q {
		g = p
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = q + 1
	g = p
b:
	m.G0 = b + 16
	return g
d:
	r = Fn3047(m, h, -1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	if r == 0 {
		g = t
		goto b
	}
	s = b + 12
	v = *(*int32)(unsafe.Add(a, uint32(s)))
	w = Fn3053(m, n, v, 1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = w
	x = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = x
	goto b
}
func Fn5215(m *base.Module, l0 int32, l1 int32) int32 {
	q := m.M
	var j, k, r, d, s, e, a, t, f, b, u, g, c, v, h, i int32
	var l, n, o, p int32
	_, _, _, _ = s, t, u, v
	j = 16
	k = l0 + j
	r = *(*int32)(unsafe.Add(q, uint32(k)))
	d = *(*int32)(unsafe.Add(q, uint32(k+r<<2)))
	s = base.B2i32(uint32(d) < 65536)
	if uint32(d) < 65536 {
		e = j
	} else {
		e = 0
	}
	if uint32(d) < 65536 {
		a = d << 16
	} else {
		a = d
	}
	t = base.B2i32(uint32(a) < 16777216)
	if uint32(a) < 16777216 {
		f = e | 8
	} else {
		f = e
	}
	if uint32(a) < 16777216 {
		b = a << 8
	} else {
		b = a
	}
	u = base.B2i32(uint32(b) < 268435456)
	if uint32(b) < 268435456 {
		g = f | 4
	} else {
		g = f
	}
	if uint32(b) < 268435456 {
		c = b << 4
	} else {
		c = b
	}
	v = base.B2i32(uint32(c) < 1073741824)
	if uint32(c) < 1073741824 {
		h = g | 2
	} else {
		h = g
	}
	if uint32(c) < 1073741824 {
		i = c << 2
	} else {
		i = c
	}
	if uint32(i) < 1073741824 {
		l = 1073741824
	} else {
		l = h + 1
	}
	if i < 0 {
		n = h
	} else {
		n = l
	}
	o = 0
	if o < l1 {
		p = l1
	} else {
		p = o
	}
	return (n - p + 28) & 31
}
func Fn5286(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, n, o, G, k, p, H, I, q, J, K, r, L, N, O, P int32
	var d, s, Q, l, t, R, S, u, T, U, v, V, W, X, Y, e int32
	var f, Z, w, x, g, aa, y, z, h, ab, A, B, i, ac, C, D int32
	var j, ad, E, F, b int32
	_, _ = O, X
	c = -1
	n = *(*int32)(unsafe.Add(a, _consts[10]))
	o = *(*int32)(unsafe.Add(a, uint32(n+3816)))
	G = m.G0
	k = G - 16
	m.G0 = k
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 20198044 {
		goto i
	}
	H = Fn2627(m, p, 20198044)
	a = m.M
	if H != 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16923486)
	a = m.M
	d = -1
b:
	m.G0 = k + 16
	if d < 0 {
		b = c
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(n+3820)))
	Q = m.G0
	l = Q - 16
	m.G0 = l
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 20198044 {
		goto j
	}
	R = Fn2627(m, t, 20198044)
	a = m.M
	if R != 0 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, S, 16923486)
	a = m.M
	e = -1
c:
	m.G0 = l + 16
	if e < 0 {
		b = c
		goto a
	}
	f = Fn1648(m, 1)
	a = m.M
	Z = Fn4654(m, l0, 16977750, f)
	a = m.M
	if f == 0 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto d
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto d
	}
	Fn2144(m, f)
	a = m.M
d:
	if Z < 0 {
		b = c
		goto a
	}
	g = Fn1648(m, 2)
	a = m.M
	aa = Fn4654(m, l0, 16991108, g)
	a = m.M
	if g == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	if aa < 0 {
		b = c
		goto a
	}
	h = Fn1648(m, 4)
	a = m.M
	ab = Fn4654(m, l0, 16991126, h)
	a = m.M
	if h == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto f
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto f
	}
	Fn2144(m, h)
	a = m.M
f:
	if ab < 0 {
		b = c
		goto a
	}
	i = Fn1648(m, 32)
	a = m.M
	ac = Fn4654(m, l0, 16986663, i)
	a = m.M
	if i == 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto g
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto g
	}
	Fn2144(m, i)
	a = m.M
g:
	if ac < 0 {
		b = c
		goto a
	}
	j = Fn1648(m, 38)
	a = m.M
	ad = Fn4654(m, l0, 16987475, j)
	a = m.M
	if j == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < E {
		goto h
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = F
	if F != 0 {
		goto h
	}
	Fn2144(m, j)
	a = m.M
h:
	b = ad >> 31
a:
	return b
i:
	if o != 0 {
		goto k
	}
	q = -1
	J = Fn4117(m)
	a = m.M
	if J != 0 {
		d = q
		goto b
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, K, 16986391)
	a = m.M
	d = q
	goto b
k:
	r = Fn2105(m, l0)
	a = m.M
	if r == 0 {
		L = *(*int32)(unsafe.Add(a, _consts[2]))
		N = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = N
		O = Fn4103(m, L, 16964383, k)
		a = m.M
		d = -1
		goto b
	}
	P = Fn1870(m, r, 16930509, o)
	a = m.M
	d = P
	goto b
j:
	if s != 0 {
		goto l
	}
	u = -1
	T = Fn4117(m)
	a = m.M
	if T != 0 {
		e = u
		goto c
	}
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, U, 16986391)
	a = m.M
	e = u
	goto c
l:
	v = Fn2105(m, l0)
	a = m.M
	if v == 0 {
		V = *(*int32)(unsafe.Add(a, _consts[2]))
		W = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = W
		X = Fn4103(m, V, 16964383, l)
		a = m.M
		e = -1
		goto c
	}
	Y = Fn1870(m, v, 16838173, s)
	a = m.M
	e = Y
	goto c
}
func Fn5376(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, i, j, k, u, v, l, w, x, n, y, o, c int32
	var p, q, z, A, r, d, s, t, B int32
	var e int64
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
	} else {
		b = f
		for {
			g = b + 16
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			i = 0
			*(*int32)(unsafe.Add(a, uint32(g))) = i
			j = b + 8
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			if k == i {
			} else {
				u = 0
				v = *(*int32)(unsafe.Add(a, _consts[0]))
				l = v + 88
				w = *(*int32)(unsafe.Add(a, uint32(l)))
				*(*int32)(unsafe.Add(a, uint32(l))) = u
				x = Fn4035(m, k, 1)
				a = m.M
				if -1 < x {
				} else {
					n = 0
					y = *(*int32)(unsafe.Add(a, _consts[0]))
					o = y + 88
					c = *(*int32)(unsafe.Add(a, uint32(o)))
					*(*int32)(unsafe.Add(a, uint32(o))) = n
					if c == n {
					} else {
						p = *(*int32)(unsafe.Add(a, uint32(c)))
						if 1073741823 < p {
						} else {
							q = p + -1
							*(*int32)(unsafe.Add(a, uint32(c))) = q
							if q != 0 {
							} else {
								Fn2144(m, c)
								a = m.M
							}
						}
					}
				}
				z = 0
				A = *(*int32)(unsafe.Add(a, _consts[0]))
				r = A + 88
				d = *(*int32)(unsafe.Add(a, uint32(r)))
				*(*int32)(unsafe.Add(a, uint32(r))) = w
				if d == z {
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(d)))
					if 1073741823 < s {
					} else {
						t = s + -1
						*(*int32)(unsafe.Add(a, uint32(d))) = t
						if t != 0 {
						} else {
							Fn2144(m, d)
							a = m.M
						}
					}
				}
				*(*int32)(unsafe.Add(a, uint32(j))) = 0
			}
			Fn2361(m, b)
			a = m.M
			if h != 0 {
				b = h
				continue
			}
			break
			break
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Fn2361(m, B)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = e
	*(*int64)(unsafe.Add(a, uint32(l0))) = e
	Fn2361(m, l0)
	a = m.M
	return
}
func Fn5387(m *base.Module, l0 int32) int32 {
	e := m.M
	var f, a, b, c, d int32
	f = int32(*(*uint8)(unsafe.Add(e, uint32(l0))))
	switch f + -66 {
	case 0:
		goto b
	default:
	case 6:
		goto c
	case 7, 10:
		goto d
	case 15:
		goto e
	case 24:
		goto f
	case 32:
		d = 1
		goto a
	case 34:
		goto g
	case 35:
		goto h
	case 36:
		goto i
	case 38:
		goto j
	case 39, 42:
		goto k
	case 47:
		goto l
	case 51, 53:
		goto m
	}
	return -1
a:
	return d
l:
	d = 12
	goto a
k:
	return 8
j:
	return 4
e:
	return 10
d:
	return 6
c:
	return 2
f:
	a = int32(*(*uint8)(unsafe.Add(e, uint32(l0+1))))
	if a == 100 {
		goto n
	}
	b = -1
o:
	if a == 102 {
		goto p
	}
	c = b
q:
	return c
g:
	return 16
i:
	return 14
h:
	return 26
m:
	return 20
b:
	return 0
n:
	b = 24
	goto o
p:
	c = 22
	goto q
}
func Fn5433(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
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
	l = Fn4230(m, l2, f, f, 16785180, c+12, 1)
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
	o = *(*int32)(unsafe.Add(a, _consts[50]))
	Fn4116(m, o, 16929287)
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
	i = h + l1<<3
	q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	*(*float32)(unsafe.Add(a, uint32(i)+4)) = base.F32_demote_f64(q)
	*(*float32)(unsafe.Add(a, uint32(i))) = base.F32_demote_f64(p)
	goto b
}
func Fn5459(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, k, d, A, B, C, b, f, D, E, F, l, c, G, H int32
	var I, J, K, L, N, n, O, o, p, q, P, r, g, s, Q, t int32
	var R, e, h, u, i, v, w, S, T, U, x, j int32
	_, _, _ = y, C, R
	if l1 == 0 {
		y = 0
		z = m.G0
		k = 16
		d = z - k
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d))) = 16961284
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = 867
		A = *(*int32)(unsafe.Add(a, _consts[0]))
		B = *(*int32)(unsafe.Add(a, _consts[2]))
		C = Fn4108(m, A, B, 16879944, d)
		a = m.M
		m.G0 = d + k
		return 0
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = 0
	D = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	F = m.T0[E].(func(*base.Module, int32, int32, int32) int32)(m, l0, -1, l1)
	a = m.M
	if F < f {
		j = f
		goto b
	}
	l = 1
	c = b + l
	G = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if G < l {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == H {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, I, 16811542)
	a = m.M
	e = -1
a:
	if e == -1 {
		j = f
		goto b
	}
	h = 0
	u = b << 1
	if h < u {
		goto f
	}
	i = h
g:
	if i < b {
		goto h
	}
	v = b
i:
	if b < 0 {
		goto j
	}
	w = b
k:
	S = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, w, l1)
	a = m.M
	if U != 0 {
		goto l
	}
	x = 20198636
m:
	j = x
b:
	return j
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if J < c {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b+17 <= K {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if L != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
		e = 0
		goto a
	}
d:
	if c == 0 {
		N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		Fn2365(m, N)
		a = m.M
		n = 0
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = n
		*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
		e = n
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = 4
	p = *(*int32)(unsafe.Add(a, uint32(O+o)))
	q = 7
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if q < P {
		goto n
	}
	r = 3
o:
	g = c>>(uint(o)%32) + c + r
	if base.I32_wrap_i64(int64(uint64(base.I64_extend_i32_u(p)*base.I64_extend_i32_u(g))>>32)) != 0 {
		goto e
	}
	s = g * p
	if s < 0 {
		goto e
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = Fn2364(m, Q, s)
	a = m.M
	if t != 0 {
		goto p
	}
e:
	R = Fn4137(m)
	a = m.M
	e = -1
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = t
	e = 0
	goto a
n:
	r = q
	goto o
f:
	i = u
	goto g
h:
	v = i
	goto i
j:
	w = v
	goto k
l:
	x = h
	goto m
}
func Fn5475(m *base.Module, l0 int32, l1 int32) int32 {
	e := m.M
	var k, b, g, f, l, a, h, c, d, n, i, j int32
	_ = n
	k = m.G0
	b = k - 256
	m.G0 = b
	g = *(*int32)(unsafe.Add(e, uint32(l0+8)))
	if g < 2 {
	} else {
		f = *(*int32)(unsafe.Add(e, uint32(l0+12)))
		l = *(*int32)(unsafe.Add(e, uint32(l0+20)))
		a = *(*int32)(unsafe.Add(e, uint32(l+4)))
		h = f + (g+-1)*a
		if uint32(h) <= uint32(f) {
		} else {
			c = h
			d = f
			for {
				n = base.B2i32(a == 0)
				if a == 0 {
				} else {
					base.MemoryCopy(m, b, d, a)
				}
				if a == 0 {
				} else {
					base.MemoryCopy(m, d, c, a)
				}
				if a == 0 {
				} else {
					base.MemoryCopy(m, c, b, a)
				}
				i = d + a
				j = c + (0 - a)
				if uint32(i) < uint32(j) {
					c = j
					d = i
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = b + 256
	return 20198636
}
func Fn5479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, h, i, j, k, l, n, d, f, o, p, q, r, s int32
	var e int32
	g = m.G0
	b = g - 16
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch h + -117 {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
a:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, s, 17040224)
	a = m.M
	e = r
b:
	m.G0 = b + 16
	return e
e:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	f = 12
	o = *(*int32)(unsafe.Add(a, uint32(l0+f)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = Fn3081(m, o, p<<2, d, b+f, d)
	a = m.M
	e = q
	goto b
c:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = Fn3047(m, k, l)
	a = m.M
	e = n
	goto b
d:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if i == 0 {
		goto e
	}
	goto a
	goto a
}
func Fn5534(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, i, d, l, n, o, e, p, D, E, F, j, q, g, G, f int32
	var k, H, I, J, K, L, r, s, b, N, t, u, O, v, P, w int32
	var x, Q, y, z, A, R, c, B, S, T, h int32
	_, _, _ = E, Q, T
	C = m.G0
	i = C - 16
	m.G0 = i
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		o = l1
		goto g
	}
d:
	d = 0
	l = 1
	n = Fn4244(m, l1, l2, d, l3, 20437732, l, l, d, d, i+12)
	a = m.M
	if n == d {
		h = d
		goto b
	}
	o = n
g:
	e = *(*int32)(unsafe.Add(a, uint32(o)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 20198044 {
		goto e
	}
	D = Fn2627(m, p, 20198044)
	a = m.M
	if D != 0 {
		goto e
	}
	E = Fn4136(m)
	a = m.M
	j = 0
h:
	q = 4
	g = *(*int32)(unsafe.Add(a, uint32(j+q)))
	G = m.G0
	f = G - 16
	m.G0 = f
	k = *(*int32)(unsafe.Add(a, uint32(g+q)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if H&32 != 0 {
		goto i
	}
	if k == 20193232 {
		goto j
	}
	I = Fn2627(m, k, 20193232)
	a = m.M
	if I == 0 {
		goto k
	}
j:
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, J, 16879578)
	a = m.M
	c = -1
a:
	m.G0 = f + 16
	if c < 0 {
		h = 0
		goto b
	}
	if c != 0 {
		h = 20198636
		goto b
	}
	B = 0
	S = *(*int32)(unsafe.Add(a, uint32(j)))
	T = Fn4103(m, S, 16798815, B)
	a = m.M
	h = B
b:
	m.G0 = i + 16
	return h
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = F
	goto h
i:
	K = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if K != 0 {
		goto l
	}
	c = 0
	goto a
k:
	Fn4147(m, 16960634, 3288)
	a = m.M
	c = -1
	goto a
l:
	L = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if L != 20225472 {
		goto m
	}
	r = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if r != -1 {
		A = r
		goto f
	}
m:
	s = Fn2165(m, e)
	a = m.M
	if s != -1 {
		A = s
		goto f
	}
	b = Fn4125(m)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	if N == t {
		goto n
	}
	Fn4105(m, b)
	a = m.M
c:
	c = -1
	goto a
f:
	R = Fn1821(m, g, e, A, 0)
	a = m.M
	c = R
	goto a
n:
	u = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if u != 20193232 {
		goto o
	}
	w = 17036955
	x = t
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = e
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = b
	Q = Fn4103(m, x, w, f)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
	goto c
o:
	O = Fn2627(m, u, 20193232)
	a = m.M
	if O != 0 {
		goto q
	}
	v = 17036996
r:
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	w = v
	x = P
	goto p
q:
	v = 17036955
	goto r
}
func Fn5606(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, l, g, n, b, o, c, h, d, p, i, e, f, q int32
	_ = o
	j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if j == 0 {
		g = l0 + 8
		n = *(*int32)(unsafe.Add(a, uint32(g)))
		b = 0
		o = Fn5618(m, n, 2367, b)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(g))) = b
		c = l0 + 12
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if h == b {
		} else {
			d = h
			for {
				p = *(*int32)(unsafe.Add(a, uint32(d+16)))
				*(*int32)(unsafe.Add(a, uint32(c))) = p
				Fn2365(m, d)
				a = m.M
				i = *(*int32)(unsafe.Add(a, uint32(c)))
				if i != 0 {
					d = i
					continue
				}
				break
				break
			}
		}
		e = l0 + 16
		for {
			f = *(*int32)(unsafe.Add(a, uint32(e)))
			if f == 0 {
				break
			}
			q = *(*int32)(unsafe.Add(a, uint32(f+16)))
			*(*int32)(unsafe.Add(a, uint32(e))) = q
			Fn2365(m, f)
			a = m.M
			continue
			break
		}
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		return 20198636
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, l, 16867941)
	a = m.M
	return k
}
func Fn5743(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, d, e, f, g, h, b, c, i, j, k, q, l int32
	var n int64
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = n
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	d = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = n
	f = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	if g < 1 {
	} else {
		h = g + 1
		b = o
		for {
			c = *(*int32)(unsafe.Add(a, uint32(e+b<<2)))
			i = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = j
				if j != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
			k = 1
			q = base.I32_rem_s(b+k, p)
			l = h + -1
			if k < l {
				h = l
				b = q
				continue
			}
			break
			break
		}
	}
	Fn2365(m, e)
	a = m.M
	return 0
}
func Fn5773(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, C, d, r, D, E, e, b, o, F, s, G, t, H, j, k int32
	var I, J, f, K, u, l, v, w, c, L, x, y, p, q, z, g int32
	var h, A, B, n int32
	_, _ = K, L
	i = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	r = 12
	D = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	E = Fn5774(m, D, l1, d+r)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if E == i {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if b != -1 {
		goto e
	}
	o = 0
	F = *(*int32)(unsafe.Add(a, _consts[0]))
	s = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if s == o {
		t = o
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = G
f:
	if t != 0 {
		h = o
		goto c
	}
e:
	if 1029 < uint32(b+5) {
		goto g
	}
	g = b<<4 + 20252432
a:
	h = g
c:
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		n = h
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = B
	if B != 0 {
		n = h
		goto b
	}
	Fn2144(m, e)
	a = m.M
	n = h
b:
	m.G0 = d + 16
	return n
d:
	if e == 0 {
		n = i
		goto b
	}
	h = i
	goto c
g:
	if 2147483646 < uint32(b+1073741823) {
		goto h
	}
	H = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12])))
	if k == H {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[12]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[13]))) = J + -1
	Fn2197(m, k)
	a = m.M
	l = k
j:
	v = b >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = b ^ v - v
	w = 8
	*(*int32)(unsafe.Add(a, uint32(l+w))) = int32(uint32(b)>>30)&2 | w
	g = l
	goto a
h:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto k
	}
	L = Fn4137(m)
	a = m.M
	g = 0
	goto a
i:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		K = Fn4137(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	u = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = u + 1
l:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	l = f
	goto j
k:
	x = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	y = *(*int32)(unsafe.Add(a, _consts[89]))
	if 1073741823 < y {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = y + 1
m:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	p = c + 12
	q = b ^ x - x
n:
	*(*int32)(unsafe.Add(a, uint32(p))) = q & 1073741823
	z = int32(uint32(q) >> 30)
	if z != 0 {
		p = p + 4
		q = z
		goto n
	}
	g = c
	goto a
}
func Fn5788(m *base.Module, l0 int32) {
	a := m.M
	var b, f, d, g, e, q, h, i, r, s, t, j, u, v, w, k int32
	var c, l, n, x, o, p int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(f)))
	if d == 0 {
	} else {
		g = -4
		e = l0 + g
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		h = q & g
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		i = d + 4
		r = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = r&3 | h
		s = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = s
		t = *(*int32)(unsafe.Add(a, _consts[10]))
		j = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		*(*int32)(unsafe.Add(a, uint32(e))) = v & 1
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if w == 0 {
	} else {
		Fn3367(m, l0)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k == 0 {
	} else {
		Fn2365(m, k)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = n
			if n != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[x].(func(*base.Module, int32))(m, l0)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
	} else {
		p = o + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		if p != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn5854(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, e, t, u, v, w, f, g, c, h, i, j, k, x, l int32
	var n, o, y, z, p, A, q, B, C, D, E, r, F, G, d int32
	_ = F
	s = m.G0
	b = s - 16
	m.G0 = b
	e = -1
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 != 0 {
		goto d
	}
	v = Fn559(m, l2)
	a = m.M
	if v != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, w, 16870139)
	a = m.M
f:
	l = -1
g:
	n = l
h:
	if -1 < n {
		goto i
	}
	o = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if p == o {
		q = o
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = A
j:
	B = Fn4118(m, q, y)
	a = m.M
	if B == 0 {
		d = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	r = 32 - D<<3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(base.Ui32(int32(2147483647)) >> (uint(r) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(-2147483648) >> (uint(r) % 32)
	F = Fn4103(m, C, 16942763, b)
	a = m.M
	d = e
b:
	m.G0 = b + 16
	return d
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	d = 0
	goto b
a:
	h = Fn1654(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	k = -1
	if h != k {
		goto k
	}
	x = Fn4117(m)
	a = m.M
	if x != 0 {
		l = k
		goto g
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	n = 0
	goto h
e:
	g = Fn507(m, l2)
	a = m.M
	if g != 0 {
		c = g
		goto a
	}
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		c = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	c = l2
	goto a
}
func Fn5858(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, b, e, t, u, v, w, f, g, c, h, i, j, k, x, l int32
	var n, o, y, z, p, A, q, B, C, D, E, r, F, G, d int32
	_ = F
	s = m.G0
	b = s - 16
	m.G0 = b
	e = -1
	t = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 != 0 {
		goto d
	}
	v = Fn559(m, l2)
	a = m.M
	if v != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4116(m, w, 16870139)
	a = m.M
f:
	l = -1
g:
	n = l
h:
	if -1 < n {
		goto i
	}
	o = 0
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	p = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if p == o {
		q = o
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = A
j:
	B = Fn4118(m, q, y)
	a = m.M
	if B == 0 {
		d = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	D = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	E = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	r = 32 - D<<3
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = int32(base.Ui32(int32(2147483647)) >> (uint(r) % 32))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(-2147483648) >> (uint(r) % 32)
	F = Fn4103(m, C, 16942763, b)
	a = m.M
	d = e
b:
	m.G0 = b + 16
	return d
i:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	d = 0
	goto b
a:
	h = Fn1654(m, c)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto c
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	k = -1
	if h != k {
		goto k
	}
	x = Fn4117(m)
	a = m.M
	if x != 0 {
		l = k
		goto g
	}
k:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = h
	n = 0
	goto h
e:
	g = Fn507(m, l2)
	a = m.M
	if g != 0 {
		c = g
		goto a
	}
	goto f
d:
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < f {
		c = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = f + 1
	c = l2
	goto a
}
func Fn5907(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, e, b, f, g, h, l, n, o, i, c, j, d int32
	k = m.G0
	e = k - 16
	m.G0 = e
	if l2 == 0 {
		goto b
	}
	if l3 != 1 {
		goto b
	}
	if l4 == 0 {
		h = l2
		goto c
	}
b:
	b = 0
	f = 1
	g = Fn4244(m, l2, l3, b, l4, 20445108, f, f, b, b, e+12)
	a = m.M
	if g == b {
		d = b
		goto a
	}
	h = g
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	i = Fn5908(m, n, l0, o)
	a = m.M
	if i != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = e + 16
	return d
d:
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	d = c
	goto a
}
func Fn5909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, e, b, f, g, h, l, n, o, i, c, j, d int32
	k = m.G0
	e = k - 16
	m.G0 = e
	if l2 == 0 {
		goto b
	}
	if l3 != 1 {
		goto b
	}
	if l4 == 0 {
		h = l2
		goto c
	}
b:
	b = 0
	f = 1
	g = Fn4244(m, l2, l3, b, l4, 20445152, f, f, b, b, e+12)
	a = m.M
	if g == b {
		d = b
		goto a
	}
	h = g
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	i = Fn5908(m, n, l0, o)
	a = m.M
	if i != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = e + 16
	return d
d:
	c = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	d = c
	goto a
}
func Fn5910(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var k, e, b, f, g, h, l, n, o, i, c, j, d int32
	k = m.G0
	e = k - 16
	m.G0 = e
	if l2 == 0 {
		goto b
	}
	if l3 != 1 {
		goto b
	}
	if l4 == 0 {
		h = l2
		goto c
	}
b:
	b = 0
	f = 1
	g = Fn4244(m, l2, l3, b, l4, 20445196, f, f, b, b, e+12)
	a = m.M
	if g == b {
		d = b
		goto a
	}
	h = g
c:
	l = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	n = *(*int32)(unsafe.Add(a, uint32(l+12)))
	o = *(*int32)(unsafe.Add(a, uint32(h)))
	i = Fn5908(m, n, l0, o)
	a = m.M
	if i != 0 {
		goto d
	}
	d = 0
a:
	m.G0 = e + 16
	return d
d:
	c = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
	d = c
	goto a
}
func Fn5945(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, B, C, D, o, p, q, E, F, d, i, G, H, I, J, K float64
	var r, L, s, b float64
	var j, N, t, O, u, P, e, v, Q, w, R, S, T, g, k, U int32
	var V, h, W, x, f, y, X, Y, z int32
	var l, n, Z, A int64
	_ = Q
	c = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(c, float64(-1)) != 0 {
		goto e
	}
	j = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if t == j {
		u = j
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = O
f:
	if u != 0 {
		z = j
		goto b
	}
e:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = P
	l = base.I64_reinterpret_f64(c)
	e = base.I32_wrap_i64(int64(uint64(l)>>52)) & 2047
	if 63 <= uint32(e+-969) {
		goto g
	}
	v = e
h:
	Q = 0
	D = *(*float64)(unsafe.Add(a, _consts[90]))
	o = *(*float64)(unsafe.Add(a, _consts[91]))
	p = base.F64_add(base.F64_mul(c, D), o)
	q = base.F64_sub(p, o)
	E = *(*float64)(unsafe.Add(a, _consts[92]))
	F = *(*float64)(unsafe.Add(a, _consts[93]))
	d = base.F64_add(base.F64_mul(q, E), base.F64_add(base.F64_mul(q, F), c))
	i = base.F64_mul(d, d)
	G = *(*float64)(unsafe.Add(a, _consts[94]))
	H = *(*float64)(unsafe.Add(a, _consts[95]))
	I = *(*float64)(unsafe.Add(a, _consts[96]))
	J = *(*float64)(unsafe.Add(a, _consts[97]))
	n = base.I64_reinterpret_f64(p)
	w = base.I32_wrap_i64(n) << 4 & 2032
	K = *(*float64)(unsafe.Add(a, uint32(w)+uint32(_consts[98])))
	r = base.F64_add(base.F64_mul(base.F64_mul(i, i), base.F64_add(base.F64_mul(d, G), H)), base.F64_add(base.F64_mul(i, base.F64_add(base.F64_mul(d, I), J)), base.F64_add(K, d)))
	Z = *(*int64)(unsafe.Add(a, uint32(w)+uint32(_consts[99])))
	A = Z + n<<45
	if v != 0 {
		goto i
	}
	L = Fn12575(m, r, A, n)
	a = m.M
	b = L
a:
	if base.F64_ne(c, c) != 0 {
		goto j
	}
	if base.F64_ne(b, b) != 0 {
		goto k
	}
j:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(c)<<1) {
		goto c
	}
	if base.F64_ne(base.F64_abs(b), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto c
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, S, 16862776)
	a = m.M
	return R
b:
	return z
g:
	if !(969 <= uint32(e)) {
		b = float64(1)
		goto a
	}
	if uint32(e) < 1033 {
		v = 0
		goto h
	}
	if l == -4503599627370496 {
		b = float64(0)
		goto a
	}
	if e == 2047 {
		b = base.F64_add(c, float64(1))
		goto a
	}
	if !(-1 < l) {
		B = Fn12572(m, 0)
		a = m.M
		b = B
		goto a
	}
	C = Fn12573(m, 0)
	a = m.M
	b = C
	goto a
i:
	s = base.F64_reinterpret_i64(A)
	b = base.F64_add(base.F64_mul(s, r), s)
	goto a
k:
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, Y, 16862517)
	a = m.M
	z = X
	goto b
c:
	T = 0
	g = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100])))
	if k == T {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[100]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[101]))) = V + -1
	f = k
d:
	Fn2197(m, f)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(f+8))) = b
	y = f
m:
	return y
l:
	h = Fn2372(m, 16)
	a = m.M
	if h == 0 {
		W = Fn4137(m)
		a = m.M
		y = W
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20182860
	x = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < x {
		f = h
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = x + 1
	f = h
	goto d
}
func Fn5947(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, v, i, j, w, c, o, x, e, y, z, A, g, B, C, p float64
	var D, E, F, q, d float64
	var r, N, G, O, H, P, k, I, s, f, Q, R, S, l, t, T int32
	var U, n, V, J, h, K, W, X, L int32
	var u int64
	b = Fn1341(m, l1)
	a = m.M
	if base.F64_ne(b, float64(-1)) != 0 {
		goto i
	}
	r = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	G = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if G == r {
		H = r
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = O
j:
	if H != 0 {
		L = r
		goto d
	}
i:
	P = 0
	*(*int32)(unsafe.Add(a, _consts[79])) = P
	u = base.I64_reinterpret_f64(b)
	k = base.I32_wrap_i64(int64(uint64(u)>>32)) & 2147483647
	if uint32(k) < 1078159482 {
		goto k
	}
	if base.F64_ne(b, b) != 0 {
		q = b
		goto b
	}
	if 0 <= u {
		goto l
	}
	d = float64(-1)
a:
	if base.F64_ne(b, b) != 0 {
		goto m
	}
	if base.F64_ne(d, d) != 0 {
		goto n
	}
m:
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(b)<<1) {
		goto e
	}
	if base.F64_ne(base.F64_abs(d), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto e
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, R, 16862776)
	a = m.M
	return Q
d:
	return L
b:
	d = q
	goto a
f:
	x = base.F64_mul(c, float64(0.5))
	e = base.F64_mul(c, x)
	y = base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(-2.0109921818362437e-07)), float64(4.008217827329362e-06))), float64(-7.93650757867488e-05))), float64(0.0015873015872548146))), float64(-0.03333333333333313))), float64(1))
	z = base.F64_sub(float64(3), base.F64_mul(y, x))
	A = base.F64_mul(e, base.F64_div(base.F64_sub(y, z), base.F64_sub(float64(6), base.F64_mul(c, z))))
	if f != 0 {
		goto o
	}
	d = base.F64_sub(c, base.F64_sub(base.F64_mul(c, A), e))
	goto a
p:
	if uint32(k) < 1016070144 {
		q = b
		goto b
	}
	c = b
	f = 0
	o = float64(0)
	goto f
c:
	w = base.F64_sub(i, j)
	c = w
	f = s
	o = base.F64_sub(base.F64_sub(i, w), j)
	goto f
g:
	I = base.I32_trunc_sat_f64_s(base.F64_add(base.F64_mul(b, float64(1.4426950408889634)), base.F64_copysign(float64(0.5), b)))
	v = base.F64_convert_i32_s(I)
	s = I
	i = base.F64_add(b, base.F64_mul(v, float64(-0.6931471803691238)))
	j = base.F64_mul(v, float64(1.9082149292705877e-10))
	goto c
k:
	if uint32(k) < 1071001155 {
		goto p
	}
	if 1072734897 < uint32(k) {
		goto g
	}
	if u < 0 {
		goto q
	}
	s = 1
	i = base.F64_add(b, float64(-0.6931471803691238))
	j = float64(1.9082149292705877e-10)
	goto c
l:
	if base.F64_gt(b, float64(709.782712893384)) == 0 {
		goto g
	}
	d = base.F64_mul(b, float64(8.98846567431158e+307))
	goto a
q:
	s = -1
	i = base.F64_add(b, float64(0.6931471803691238))
	j = float64(-1.9082149292705877e-10)
	goto c
o:
	g = base.F64_sub(base.F64_sub(base.F64_mul(c, base.F64_sub(A, o)), o), e)
	switch f + 1 {
	case 0:
		goto r
	default:
	case 2:
		goto s
	}
	C = base.F64_reinterpret_i64(base.I64_extend_i32_u(f+1023) << 52)
	if uint32(f) < 57 {
		goto t
	}
	p = base.F64_add(base.F64_sub(c, g), float64(1))
	if f == 1024 {
		goto u
	}
	D = base.F64_mul(p, C)
v:
	d = base.F64_add(D, float64(-1))
	goto a
s:
	if base.F64_lt(c, float64(-0.25)) == 0 {
		goto w
	}
	d = base.F64_mul(base.F64_sub(g, base.F64_add(c, float64(0.5))), float64(-2))
	goto a
r:
	d = base.F64_add(base.F64_mul(base.F64_sub(c, g), float64(0.5)), float64(-0.5))
	goto a
w:
	B = base.F64_sub(c, g)
	d = base.F64_add(base.F64_add(B, B), float64(1))
	goto a
t:
	E = base.F64_reinterpret_i64(base.I64_extend_i32_u(f^1023) << 52)
	if 19 < uint32(f) {
		goto x
	}
	F = base.F64_add(base.F64_sub(float64(1), E), base.F64_sub(c, g))
y:
	q = base.F64_mul(F, C)
	goto b
u:
	D = base.F64_mul(base.F64_add(p, p), float64(8.98846567431158e+307))
	goto v
x:
	F = base.F64_add(base.F64_sub(c, base.F64_add(g, E)), float64(1))
	goto y
n:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, X, 16862517)
	a = m.M
	L = W
	goto d
e:
	S = 0
	l = *(*int32)(unsafe.Add(a, _consts[10]))
	t = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100])))
	if t == S {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[100]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[101]))) = U + -1
	h = t
h:
	Fn2197(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = d
	K = h
A:
	return K
z:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		V = Fn4137(m)
		a = m.M
		K = V
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20182860
	J = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < J {
		h = n
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = J + 1
	h = n
	goto h
}
func Fn5971(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, u, v, f, g, w, x, h, y, i, z, A, j, B, k, l int32
	var C, n, d, o, p, q, b, e, r, s, c int32
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 != 0 {
		v = Fn5996(m, l0, l1)
		a = m.M
		return v
	}
	f = Fn5927(m, l0, l1, 0, 16858132)
	a = m.M
	if f != 0 {
		c = f
		goto a
	}
	g = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	h = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if h == g {
		i = g
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = y
c:
	z = Fn4118(m, i, w)
	a = m.M
	if z != 0 {
		goto d
	}
	return 0
a:
	return c
d:
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(A+48)))
	if j != 0 {
		goto e
	}
	k = 0
f:
	if k == 0 {
		return 0
	}
	l = 0
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	n = C + 88
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	if d == l {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	if p != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	q = 0
	b = Fn507(m, l0)
	a = m.M
	if b == q {
		c = q
		goto a
	}
	e = Fn5996(m, b, l1)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		c = e
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		c = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = e
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(j+132)))
	k = base.B2i32(B != 0)
	goto f
}
func Fn6144(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, h, e, t, z, X, d, Y, Z, c, A, aa, ab, ac, u, B int32
	var C, j, v, D, E, F, G, ad, ae, b, H, af, ag, i, I, J int32
	var l, w, K, L, N, O, ah, f, s, ai, P, Q, p, n, aj, R int32
	var ak, al, am, an, ao, k, S, ap, T, q, x, o int32
	var r, U, aq, ar, as, at, au, av, aw, ax, g, y, ay, az, aA, aB int64
	var aC, aD, aE, aF, V, aG, aH, aI, aJ int64
	_, _, _ = X, ai, aj
	W = m.G0
	h = W - 64
	m.G0 = h
	e = l0 + 8
	t = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if t != 0 {
		goto e
	}
	z = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(z)
	if t != 0 {
		X = Fn4595(m, e, -1, 1)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if Y != 1 {
		goto g
	}
	Z = m.G0
	c = Z - 384
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ab = *(*int32)(unsafe.Add(a, uint32(d)+12))
	r = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ac = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = 128
	base.MemoryCopy(m, c, ac, u)
	base.MemoryFill(m, c+256, int32(0), u)
	U = r & 127
	B = base.I32_wrap_i64(U)
	if U == 0 {
		goto h
	}
	C = B
i:
	if r != 0 {
		goto j
	}
	j = B
k:
	if j == 0 {
		goto l
	}
	v = j & 127
	if v != 0 {
		goto m
	}
	D = 128
n:
	if j != 0 {
		goto o
	}
	E = v
p:
	base.MemoryCopy(m, c+256, ab+j-E, j)
l:
	F = 1
	G = c + 256
	Fn8203(m, c+128, c, F, aa&F, r, int64(uint64((r-base.I64_extend_i32_u(j))&(r^-1))>>63), G)
	a = m.M
	Fn8214(m, G, 128)
	a = m.M
	aq = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = at
	au = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = au
	av = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = ax
	if A == 0 {
		goto q
	}
	base.MemoryCopy(m, h, c+256, A)
q:
	Fn8214(m, c+256, 64)
	a = m.M
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	m.G0 = c + 384
	f = ad
r:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ai = base.B2i32(s == 1)
	if s == 1 {
		goto s
	}
	P = s
t:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(P)
	if s == 1 {
		goto c
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if Q&1 == 0 {
		goto d
	}
	p = Q
u:
	if p&2 == 0 {
		goto v
	}
	Fn4674(m, e, 1904, e)
	a = m.M
c:
	if -1 < f {
		goto w
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, al, 16907759)
	a = m.M
	o = ak
a:
	m.G0 = h + 64
	return o
e:
	z = t
	goto f
g:
	g = 0
	ae = m.G0
	b = ae - 192
	m.G0 = b
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ag = *(*int32)(unsafe.Add(a, uint32(d)+12))
	y = *(*int64)(unsafe.Add(a, uint32(d)+16))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = *(*int64)(unsafe.Add(a, uint32(i)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(i)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(i)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aB
	aC = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(b))) = aF
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = g
	V = y & 63
	I = base.I32_wrap_i64(V)
	if V == g {
		goto x
	}
	J = I
y:
	if y != 0 {
		goto z
	}
	l = I
A:
	if l == 0 {
		goto B
	}
	w = l & 63
	if w != 0 {
		goto C
	}
	K = 64
D:
	if l != 0 {
		goto E
	}
	L = w
F:
	base.MemoryCopy(m, b+128, ag+l-L, l)
B:
	N = 1
	O = b + 128
	Fn8190(m, b+64, b, N, af&N, y, O)
	a = m.M
	Fn8214(m, O, 64)
	a = m.M
	aG = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = aI
	aJ = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = aJ
	if H == 0 {
		goto G
	}
	base.MemoryCopy(m, h, b+128, H)
G:
	Fn8214(m, b+128, 32)
	a = m.M
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	m.G0 = b + 192
	f = ah
	goto r
h:
	C = u
	goto i
j:
	j = C
	goto k
m:
	D = v
	goto n
o:
	E = D
	goto p
x:
	J = 64
	goto y
z:
	l = J
	goto A
C:
	K = w
	goto D
E:
	L = K
	goto F
s:
	P = 0
	goto t
d:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto d
v:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aj = base.B2i32(n == p&255)
	if n == p&255 {
		goto I
	}
	R = n
J:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(R)
	if n == p&255 {
		goto c
	}
	if n&1 != 0 {
		p = n
		goto u
	}
	goto H
I:
	R = 0
	goto J
w:
	if h == 0 {
		goto K
	}
	if f == 1 {
		am = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
		o = am*24 + 20268852
		goto a
	}
K:
	if f == 0 {
		o = 20268832
		goto a
	}
	if !(uint32(f) < 2147483631) {
		an = 0
		ao = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4116(m, ao, 16928966)
		a = m.M
		o = an
		goto a
	}
	k = Fn2372(m, f+17)
	a = m.M
	if k == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20154224
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < S {
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = S + 1
M:
	Fn2197(m, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = f
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(k+f+16))) = uint8(ap)
	q = k
N:
	if h == 0 {
		x = q
		goto b
	}
	if f == 0 {
		x = q
		goto b
	}
	base.MemoryCopy(m, q+16, h, f)
	o = q
	goto a
b:
	o = x
	goto a
L:
	T = Fn4137(m)
	a = m.M
	if T != 0 {
		q = T
		goto N
	}
	x = 0
	goto b
}
func Fn6145(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aj, j, e, s, D, ak, d, al, am, c, E, an, ao, ap, t, F int32
	var G, h, u, H, I, J, K, aq, ar, b, L, as, at, g, N, O int32
	var k, v, P, Q, R, S, au, i, r, av, T, U, o, l, aw, V int32
	var ax, p, W, X, ay, w, x, n, az, aA, Y, Z, y, aB, aa, aC int32
	var ab, aD, ac, aE, ad, aF, aG, aH, ae, z, af, A, aI, aJ, ag, aK int32
	var aL, aM, B int32
	var q, ah, aN, aO, aP, aQ, aR, aS, aT, aU, f, C, aV, aW, aX, aY int64
	var aZ, a0, a1, a2, ai, a3, a4, a5, a6 int64
	_, _, _, _, _ = ak, av, aw, az, aI
	aj = m.G0
	j = aj - 64
	m.G0 = j
	e = l0 + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if s != 0 {
		goto e
	}
	D = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(D)
	if s != 0 {
		ak = Fn4595(m, e, -1, 1)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if al != 1 {
		goto g
	}
	am = m.G0
	c = am - 384
	m.G0 = c
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	ao = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	t = 128
	base.MemoryCopy(m, c, ap, t)
	base.MemoryFill(m, c+256, int32(0), t)
	ah = q & 127
	F = base.I32_wrap_i64(ah)
	if ah == 0 {
		goto h
	}
	G = F
i:
	if q != 0 {
		goto j
	}
	h = F
k:
	if h == 0 {
		goto l
	}
	u = h & 127
	if u != 0 {
		goto m
	}
	H = 128
n:
	if h != 0 {
		goto o
	}
	I = u
p:
	base.MemoryCopy(m, c+256, ao+h-I, h)
l:
	J = 1
	K = c + 256
	Fn8203(m, c+128, c, J, an&J, q, int64(uint64((q-base.I64_extend_i32_u(h))&(q^-1))>>63), K)
	a = m.M
	Fn8214(m, K, 128)
	a = m.M
	aN = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(c)+256)) = aN
	aO = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = aO
	aP = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+280)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = aR
	aS = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = aS
	aT = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+304)) = aT
	aU = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+312)) = aU
	if E == 0 {
		goto q
	}
	base.MemoryCopy(m, j, c+256, E)
q:
	Fn8214(m, c+256, 64)
	a = m.M
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	m.G0 = c + 384
	i = aq
r:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	av = base.B2i32(r == 1)
	if r == 1 {
		goto s
	}
	T = r
t:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(T)
	if r == 1 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if U&1 == 0 {
		goto b
	}
	o = U
u:
	if o&2 == 0 {
		goto v
	}
	Fn4674(m, e, 1904, e)
	a = m.M
a:
	if i < 1073741823 {
		goto w
	}
	ax = Fn4137(m)
	a = m.M
	B = ax
c:
	m.G0 = j + 64
	return B
e:
	D = s
	goto f
g:
	f = 0
	ar = m.G0
	b = ar - 192
	m.G0 = b
	L = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	at = *(*int32)(unsafe.Add(a, uint32(d)+12))
	C = *(*int64)(unsafe.Add(a, uint32(d)+16))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aV = *(*int64)(unsafe.Add(a, uint32(g)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = aV
	aW = *(*int64)(unsafe.Add(a, uint32(g)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aW
	aX = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(g)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aY
	aZ = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = a0
	a1 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = a1
	a2 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b))) = a2
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+176)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = f
	ai = C & 63
	N = base.I32_wrap_i64(ai)
	if ai == f {
		goto x
	}
	O = N
y:
	if C != 0 {
		goto z
	}
	k = N
A:
	if k == 0 {
		goto B
	}
	v = k & 63
	if v != 0 {
		goto C
	}
	P = 64
D:
	if k != 0 {
		goto E
	}
	Q = v
F:
	base.MemoryCopy(m, b+128, at+k-Q, k)
B:
	R = 1
	S = b + 128
	Fn8190(m, b+64, b, R, as&R, C, S)
	a = m.M
	Fn8214(m, S, 64)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = a3
	a4 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = a4
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = a5
	a6 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = a6
	if L == 0 {
		goto G
	}
	base.MemoryCopy(m, j, b+128, L)
G:
	Fn8214(m, b+128, 32)
	a = m.M
	au = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	m.G0 = b + 192
	i = au
	goto r
h:
	G = t
	goto i
j:
	h = G
	goto k
m:
	H = u
	goto n
o:
	I = H
	goto p
x:
	O = 64
	goto y
z:
	k = O
	goto A
C:
	P = v
	goto D
E:
	Q = P
	goto F
s:
	T = 0
	goto t
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
H:
	goto b
v:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	aw = base.B2i32(l == o&255)
	if l == o&255 {
		goto I
	}
	V = l
J:
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(V)
	if l == o&255 {
		goto a
	}
	if l&1 != 0 {
		o = l
		goto u
	}
	goto H
I:
	V = 0
	goto J
w:
	p = Fn3042(m, i<<1, 127)
	a = m.M
	if p == 0 {
		B = 0
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(p+16)))
	if W&32 == 0 {
		goto K
	}
	if W&64 != 0 {
		goto L
	}
	X = 28
M:
	w = p + X
N:
	if i < 1 {
		goto d
	}
	if i != 1 {
		goto O
	}
	af = 0
	A = w
P:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[103]))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(j+af))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+int32(uint32(ag)>>4)))))
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(aK)
	aL = *(*int32)(unsafe.Add(a, _consts[103]))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+ag&15))))
	*(*uint8)(unsafe.Add(a, uint32(A+1))) = uint8(aM)
d:
	B = p
	goto c
K:
	ay = *(*int32)(unsafe.Add(a, uint32(p+28)))
	w = ay
	goto N
L:
	X = 20
	goto M
O:
	x = 0
	n = w
Q:
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[103]))
	Y = j + x
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	y = 4
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+int32(uint32(Z)>>(uint(y)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(aB)
	aa = 1
	aC = *(*int32)(unsafe.Add(a, _consts[103]))
	ab = 15
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC+Z&ab))))
	*(*uint8)(unsafe.Add(a, uint32(n+aa))) = uint8(aD)
	ac = 2
	aE = *(*int32)(unsafe.Add(a, _consts[103]))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(Y+aa))))
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(aE+int32(uint32(ad)>>(uint(y)%32))))))
	*(*uint8)(unsafe.Add(a, uint32(n+ac))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, _consts[103]))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG+ad&ab))))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(aH)
	ae = n + y
	z = x + ac
	if i&2147483646 != z {
		x = z
		n = ae
		goto Q
	}
	if i&1 == 0 {
		goto d
	}
	af = z
	A = ae
	goto P
}
func Fn6157(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, j, f, l, n, h, o, B, i, C, p, D, E, F, g, G int32
	var q, d, H, I, r, J, s, t, K, e, b, u, v, w, L, x int32
	var y, z, N, O, c, P, Q, k int32
	_, _ = E, O
	A = m.G0
	j = A - 16
	m.G0 = j
	if l1 == 0 {
		goto c
	}
	if l2 != 3 {
		goto c
	}
	if l3 == 0 {
		h = l1
		goto h
	}
c:
	f = 0
	l = 3
	n = Fn4244(m, l1, l2, f, l3, 20453292, l, l, f, f, j+4)
	a = m.M
	if n == f {
		k = f
		goto d
	}
	h = n
h:
	o = 4
	B = *(*int32)(unsafe.Add(a, uint32(h+o)))
	i = *(*int32)(unsafe.Add(a, uint32(h+8)))
	C = *(*int32)(unsafe.Add(a, uint32(h)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	if p == 20198044 {
		goto e
	}
	D = Fn2627(m, p, 20198044)
	a = m.M
	if D != 0 {
		goto e
	}
	E = Fn4136(m)
	a = m.M
	g = 0
i:
	G = m.G0
	q = 16
	d = G - q
	m.G0 = d
	H = *(*int32)(unsafe.Add(a, uint32(i+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(H+87))))
	if I&q == 0 {
		goto b
	}
	r = Fn3115(m, i)
	a = m.M
	if r == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	s = Fn4337(m, J, r)
	a = m.M
	if s != 0 {
		c = s
		goto a
	}
	t = 12
	K = *(*int32)(unsafe.Add(a, uint32(g+t)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	e = 0
	b = Fn873(m, K, d+t, -2147483647, e)
	a = m.M
	if b == e {
		c = e
		goto a
	}
	u = Fn3115(m, b)
	a = m.M
	if u != 0 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		c = e
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		c = e
		goto a
	}
	Fn2144(m, b)
	a = m.M
	c = e
a:
	m.G0 = d + 16
	if c != 0 {
		goto k
	}
	k = 0
d:
	m.G0 = j + 16
	return k
k:
	P = *(*int32)(unsafe.Add(a, uint32(c+20)))
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, C, B)
	a = m.M
	k = Q
	goto d
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	g = F
	goto i
f:
	c = 0
	goto a
b:
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	O = Fn4103(m, N, 16978854, d)
	a = m.M
	goto f
j:
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	x = Fn4337(m, L, u)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	if x != 0 {
		c = x
		goto a
	}
	goto b
	goto b
}
func Fn6158(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 112
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 17000322, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 112
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 68
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 24
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8215(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+24)
	a = m.M
	Fn515(m, b+68)
	a = m.M
	r = 16
	if b != 0 {
	}
	c = Fn2372(m, 33)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 112
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 17002057, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 112
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 68
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 24
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+68))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+76))
	R = *(*int32)(unsafe.Add(a, uint32(b)+24))
	S = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Fn8216(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+24)
	a = m.M
	Fn515(m, b+68)
	a = m.M
	r = 20
	if b != 0 {
	}
	c = Fn2372(m, 37)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+36))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 128
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 17000919, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 128
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 84
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 40
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8217(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	r = 28
	if b != 0 {
	}
	c = Fn2372(m, 45)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6162(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 128
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 16999965, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 128
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 84
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 40
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8218(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	r = 32
	if b != 0 {
	}
	c = Fn2372(m, 49)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 144
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 17000716, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 144
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 100
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 56
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8219(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+56)
	a = m.M
	Fn515(m, b+100)
	a = m.M
	r = 48
	if b != 0 {
	}
	c = Fn2372(m, 65)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+64))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6164(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 160
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 17001744, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 160
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 116
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 72
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8220(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+72)
	a = m.M
	Fn515(m, b+116)
	a = m.M
	r = 64
	if b != 0 {
	}
	c = Fn2372(m, 81)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 128
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 17000934, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 128
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 84
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 40
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8221(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	r = 28
	if b != 0 {
	}
	c = Fn2372(m, 45)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+44))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6166(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 128
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 16999996, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 128
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 84
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 40
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8222(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	r = 32
	if b != 0 {
	}
	c = Fn2372(m, 49)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6167(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 144
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 17000731, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 144
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 100
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 56
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+108))
	R = *(*int32)(unsafe.Add(a, uint32(b)+56))
	S = *(*int32)(unsafe.Add(a, uint32(b)+64))
	Fn8223(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+56)
	a = m.M
	Fn515(m, b+100)
	a = m.M
	r = 48
	if b != 0 {
	}
	c = Fn2372(m, 65)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+64))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+120)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+76)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6168(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 160
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 17001759, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 160
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 116
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 72
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8224(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+72)
	a = m.M
	Fn515(m, b+116)
	a = m.M
	r = 64
	if b != 0 {
	}
	c = Fn2372(m, 81)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6169(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 128
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 17001614, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 128
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 84
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 40
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+84))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+92))
	R = *(*int32)(unsafe.Add(a, uint32(b)+40))
	S = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn8225(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+40)
	a = m.M
	Fn515(m, b+84)
	a = m.M
	r = 32
	if b != 0 {
	}
	c = Fn2372(m, 49)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+48))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+104)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+60)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, b, j, x, k, e, f, l, g, n, y, z, A, B, C, o int32
	var D, E, F, G, H, I, J, K, p, L, N, O, h, q, P, Q int32
	var R, S, r, c, s, T, t, d, u, v, i int32
	w = m.G0
	b = w - 160
	m.G0 = b
	if l2 == 2 {
		goto b
	}
	j = 2
	x = Fn4245(m, 17001633, l2, j, j)
	a = m.M
	if x != 0 {
		goto b
	}
	i = 0
c:
	m.G0 = b + 160
	return i
b:
	k = 0
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = b + 116
	l = 4
	g = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = b + 72
	y = *(*int32)(unsafe.Add(a, uint32(e+l)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y+87))))
	if z&16 == k {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, A, 16904423)
	a = m.M
d:
	h = -1
e:
	q = h
h:
	if q < 0 {
		i = k
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+116))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+124))
	R = *(*int32)(unsafe.Add(a, uint32(b)+72))
	S = *(*int32)(unsafe.Add(a, uint32(b)+80))
	Fn8226(m, b, P, Q, R, S)
	a = m.M
	Fn515(m, b+72)
	a = m.M
	Fn515(m, b+116)
	a = m.M
	r = 64
	if b != 0 {
	}
	c = Fn2372(m, 81)
	a = m.M
	if c == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20154224
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	if 1073741823 < s {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = s + 1
j:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(c+8))) = r
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c+80))) = uint8(T)
	d = c
k:
	if b == 0 {
		u = d
		goto f
	}
	base.MemoryCopy(m, d+16, b, r)
	v = d
l:
	i = v
	goto c
g:
	B = Fn514(m, e)
	a = m.M
	if B == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951514)
		a = m.M
		goto d
	}
	o = -1
	D = Fn516(m, e, f, 0)
	a = m.M
	if D == o {
		h = o
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if !(E < 2) {
		F = *(*int32)(unsafe.Add(a, _consts[38]))
		Fn4116(m, F, 16887575)
		a = m.M
		Fn515(m, f)
		a = m.M
		q = -1
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&16 == 0 {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, I, 16904423)
	a = m.M
a:
	Fn515(m, f)
	a = m.M
	goto d
m:
	J = Fn514(m, g)
	a = m.M
	if J == 0 {
		K = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, K, 16951514)
		a = m.M
		goto a
	}
	p = 0
	L = Fn516(m, g, n, p)
	a = m.M
	if L == -1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if N < 2 {
		h = p
		goto e
	}
	O = *(*int32)(unsafe.Add(a, _consts[38]))
	Fn4116(m, O, 16887575)
	a = m.M
	Fn515(m, n)
	a = m.M
	goto a
f:
	v = u
	goto l
i:
	t = Fn4137(m)
	a = m.M
	if t != 0 {
		d = t
		goto k
	}
	u = 0
	goto f
}
func Fn6188(m *base.Module, l0 int32) {
	a := m.M
	var d, h, e, i, j, k, c, o, b, f, p, q, g, r, s, t int32
	var u, v, w, x, y, l, n int32
	_, _ = v, x
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	k = l0 + 36
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 0 {
		goto c
	}
	o = m.G0
	b = o - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if 14 <= uint32(p) {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Fn12725(m, r)
	a = m.M
	Fn12725(m, f)
	a = m.M
	s = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if 14 <= uint32(s) {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Fn12725(m, t)
	a = m.M
	Fn12725(m, g)
	a = m.M
	Fn12725(m, q)
	a = m.M
	Fn12725(m, c)
	a = m.M
	m.G0 = b + 32
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(d+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	return
e:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1152
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961410
	w = *(*int32)(unsafe.Add(a, _consts[37]))
	x = Fn12634(m, w, 17054609, b)
	a = m.M
	Fn12462(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 17038886
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 175
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16961410
	u = *(*int32)(unsafe.Add(a, _consts[37]))
	v = Fn12634(m, u, 17054609, b+16)
	a = m.M
	Fn12462(m, 255)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn6265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, l, c, d, n, f, g, o, h, i, j, k, b int32
	e = 0
	l = *(*int32)(unsafe.Add(a, _consts[104]))
	if l == e {
		goto b
	}
	c = e
	d = 20453936
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	f = *(*int32)(unsafe.Add(a, uint32(n+c)))
	if f == 0 {
		goto d
	}
	g = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, f, l2)
	a = m.M
	if g != 0 {
		b = g
		goto a
	}
d:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	if o != 0 {
		c = c + 4
		d = d + 32
		goto c
	}
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if h == 0 {
		goto e
	}
	i = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, h, l2)
	a = m.M
	if i != 0 {
		b = i
		goto a
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
	b = 0
a:
	return b
}
func Fn6395(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, x, b, k, l, n, o, y, e, z, f, A, p, q, g, r int32
	var s, B, h, C, t, D, E, F, G, c, u, H, i, v, I, J int32
	var K, w int32
	var d int64
	_, _ = G, J
	j = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, j)
	a = m.M
	if b == j {
		goto e
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b+56))) = k
	d = 0
	*(*int64)(unsafe.Add(a, uint32(b+48))) = d
	*(*int64)(unsafe.Add(a, uint32(b+40))) = d
	*(*int64)(unsafe.Add(a, uint32(b+32))) = d
	*(*int64)(unsafe.Add(a, uint32(b+24))) = d
	l = 16
	*(*int64)(unsafe.Add(a, uint32(b+l))) = d
	*(*int64)(unsafe.Add(a, uint32(b+8))) = d
	n = b + 64
	o = 20456968
	y = m.G0
	e = y - l
	m.G0 = e
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if z&2 == k {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if f == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if A == o {
		c = f
		goto b
	}
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	q = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if q < 2 {
		goto a
	}
	g = p + 20
	r = q + -1
g:
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s+85))))
	if B&2 == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(s+448)))
	if h == 0 {
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if C == o {
		c = h
		goto b
	}
c:
	t = r + -1
	if t != 0 {
		g = g + 4
		r = t
		goto g
	}
a:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	G = Fn4103(m, F, 16923199, e)
	a = m.M
	c = E
b:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(n))) = c
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		i = c
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = u + 1
	H = *(*int32)(unsafe.Add(a, uint32(n)))
	i = H
h:
	v = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if v == 20198044 {
		goto d
	}
	I = Fn2627(m, v, 20198044)
	a = m.M
	if I != 0 {
		goto d
	}
	J = Fn4136(m)
	a = m.M
	w = 0
i:
	*(*int32)(unsafe.Add(a, uint32(b+60))) = w
e:
	return b
d:
	K = *(*int32)(unsafe.Add(a, uint32(i+12)))
	w = K
	goto i
}
func Fn6488(m *base.Module, l0 int32, l1 int32) int32 {
	i := m.M
	var j, f, a, g, b, k, c, d, l, e, n, o, p, h int32
	j = 65533
	if 65535 < uint32(l1) {
		h = j
		goto b
	}
	f = l0<<16 | l1
	a = 23
	g = 0
	b = 46
d:
	k = *(*int32)(unsafe.Add(i, uint32(a<<3)+uint32(_consts[105])))
	if uint32(k) <= uint32(f) {
		goto e
	}
	if base.B2i32(b == a) == 0 {
		c = a
		d = g
		goto c
	}
	e = b
a:
	n = e << 3
	o = *(*int32)(unsafe.Add(i, uint32(n)+uint32(_consts[105])))
	if f != o {
		h = j
		goto b
	}
	p = int32(*(*uint16)(unsafe.Add(i, uint32(n)+uint32(_consts[106]))))
	h = p
b:
	return h & 65535
f:
	e = l
	goto a
c:
	l = (c + d) >> 1
	if d != c {
		a = l
		g = d
		b = c
		goto d
	}
	goto f
e:
	if uint32(f) <= uint32(k) {
		e = a
		goto a
	}
	if g == a {
		e = a
		goto a
	}
	c = b
	d = a
	goto c
}
func Fn6532(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, b, f, g, h, n, d, i, e, j, k, c int32
	l = m.G0
	b = l - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = *(*int32)(unsafe.Add(a, uint32(f+20)))
	if g == 0 {
		goto b
	}
	h = 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + h
	n = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0+h, f, b+8, 4)
	a = m.M
	if n != 0 {
		c = 0
		goto a
	}
b:
	d = 20198636
	i = l0 + 24
	e = *(*int32)(unsafe.Add(a, uint32(i)))
	if e == 0 {
		c = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		c = d
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = k
	if k != 0 {
		c = d
		goto a
	}
	Fn2144(m, e)
	a = m.M
	c = d
a:
	m.G0 = b + 16
	return c
}
func Fn6547(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, v, b, w, x, y, z, A, B, C, c, D, k, l, n, o int32
	var E, g, h, p, F, d, q, r, G, s, e, H, i, I, t, J int32
	var u, K, j int32
	if uint32(l2) < 2 {
		goto f
	}
	f = 0
	v = Fn4245(m, 16956163, l2, f, 1)
	a = m.M
	if v == f {
		j = f
		goto b
	}
f:
	if l2 < 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 20198636 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&1 != 0 {
		goto g
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, z, 16870413)
	a = m.M
	return y
b:
	return j
c:
	i = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if t == i {
		u = i
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = J
h:
	if u != 0 {
		j = i
		goto b
	}
	K = Fn6548(m, l0, 16956163, -1)
	a = m.M
	j = K
	goto b
g:
	if b != 0 {
		goto i
	}
	Fn4147(m, 16960771, 714)
	a = m.M
d:
	s = -1
j:
	e = s
e:
	if e == -1 {
		goto c
	}
	H = Fn6548(m, l0, 16956163, e)
	a = m.M
	return H
i:
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&1 == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951298)
		a = m.M
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(c)) {
		D = *(*int32)(unsafe.Add(a, uint32(b+12)))
		e = D * (1 - c&3)
		goto e
	}
	k = 3
	l = int32(uint32(c) >> (uint(k) % 32))
	n = c & k
	o = l<<2 + b
	E = *(*int32)(unsafe.Add(a, uint32(o+8)))
	g = E
	h = o + 4
	p = l + -1
k:
	if 3 < uint32(g) {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	d = F | g<<30
	q = p + -1
	if 0 < q {
		g = d
		h = h + -4
		p = q
		goto k
	}
	if d < 0 {
		goto l
	}
	e = d * (1 - n)
	goto e
a:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, G, 16803312)
	a = m.M
	goto d
l:
	if uint32(n) < 2 {
		goto a
	}
	r = -2147483648
	if d == r {
		s = r
		goto j
	}
	goto a
	goto a
}
func Fn6549(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, v, b, w, x, y, z, A, B, C, c, D, k, l, n, o int32
	var E, g, h, p, F, d, q, r, G, s, e, H, i, I, t, J int32
	var u, K, j int32
	if uint32(l2) < 2 {
		goto f
	}
	f = 0
	v = Fn4245(m, 16920495, l2, f, 1)
	a = m.M
	if v == f {
		j = f
		goto b
	}
f:
	if l2 < 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if b == 20198636 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&1 != 0 {
		goto g
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, z, 16870413)
	a = m.M
	return y
b:
	return j
c:
	i = 0
	I = *(*int32)(unsafe.Add(a, _consts[0]))
	t = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if t == i {
		u = i
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = J
h:
	if u != 0 {
		j = i
		goto b
	}
	K = Fn6548(m, l0, 16920495, -1)
	a = m.M
	j = K
	goto b
g:
	if b != 0 {
		goto i
	}
	Fn4147(m, 16960771, 714)
	a = m.M
d:
	s = -1
j:
	e = s
e:
	if e == -1 {
		goto c
	}
	H = Fn6548(m, l0, 16920495, e)
	a = m.M
	return H
i:
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&1 == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, C, 16951298)
		a = m.M
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(c)) {
		D = *(*int32)(unsafe.Add(a, uint32(b+12)))
		e = D * (1 - c&3)
		goto e
	}
	k = 3
	l = int32(uint32(c) >> (uint(k) % 32))
	n = c & k
	o = l<<2 + b
	E = *(*int32)(unsafe.Add(a, uint32(o+8)))
	g = E
	h = o + 4
	p = l + -1
k:
	if 3 < uint32(g) {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	d = F | g<<30
	q = p + -1
	if 0 < q {
		g = d
		h = h + -4
		p = q
		goto k
	}
	if d < 0 {
		goto l
	}
	e = d * (1 - n)
	goto e
a:
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, G, 16803312)
	a = m.M
	goto d
l:
	if uint32(n) < 2 {
		goto a
	}
	r = -2147483648
	if d == r {
		s = r
		goto j
	}
	goto a
	goto a
}
func Fn6636(m *base.Module, l0 int32) {
	a := m.M
	var j, e, r, f, g, s, c, t, u, b, d, k, l, h, n, o int32
	var i, p, q int32
	j = 16987733
	e = 16800297
	if l0 == 0 {
		c = e
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 20155396 {
		c = e
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if f == 0 {
		c = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g == 0 {
		goto g
	}
	s = Fn12679(m, j, g)
	a = m.M
	if s != 0 {
		goto b
	}
	b = f
d:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		goto e
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = o
	if o != 0 {
		goto e
	}
	Fn2144(m, h)
	a = m.M
e:
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto f
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	if q != 0 {
		goto f
	}
	Fn2144(m, i)
	a = m.M
f:
	Fn2365(m, b)
	a = m.M
	return
a:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, u, c)
	a = m.M
	b = t
	goto d
b:
	c = 16921896
	goto a
g:
	if j == g {
		b = f
		goto d
	}
	goto b
	goto b
}
func Fn6644(m *base.Module, l0 int32) {
	a := m.M
	var E, F, b, G, l, H, I, n, o, J, h, p, d, K, q, e int32
	var i, r, s, c, t, u, f, v, L, N, w, O, x, P, Q, y int32
	var j, z, R, k, A, S, T, B, g, C, D int32
	E = 0
	F = m.G0
	b = F - 32
	m.G0 = b
	G = *(*int32)(unsafe.Add(a, _consts[0]))
	l = G + 88
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = E
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I == -1 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	n = 16
	o = b + n
	J = m.G0
	h = J - n
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = o
	p = *(*int32)(unsafe.Add(a, _consts[107]))
	d = Fn3064(m, 16983095, o)
	a = m.M
	if d != 0 {
		goto e
	}
	f = -1
a:
	m.G0 = h + 16
	if f == 0 {
		goto f
	}
	v = 0
	L = *(*int32)(unsafe.Add(a, _consts[108]))
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	w = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if w == v {
		x = v
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = O
g:
	P = Fn4118(m, x, L)
	a = m.M
	if P != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		Q = m.G0
		y = 16
		j = Q - y
		m.G0 = j
		*(*int32)(unsafe.Add(a, uint32(j)+12)) = b
		Fn4120(m, 16981419, b, 0)
		a = m.M
		m.G0 = j + y
	}
f:
	z = l0 + 8
	R = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = -1
	k = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, k)
	a = m.M
	Fn12440(m)
	a = m.M
	A = Fn12344(m, R)
	a = m.M
	if A != 0 {
		goto h
	}
i:
	if k != 0 {
		goto j
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[0]))
	B = T + 88
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = H
	if g == S {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	m.G0 = b + 32
	return
e:
	K = *(*int32)(unsafe.Add(a, _consts[23]))
	if p != 0 {
		goto k
	}
	q = K
l:
	e = Fn3416(m, d, q, 1, l0, 0)
	a = m.M
	if e != 0 {
		goto m
	}
	c = -1
c:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		f = c
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		f = c
		goto a
	}
	Fn2144(m, d)
	a = m.M
	f = c
	goto a
m:
	i = 0
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		c = i
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		c = i
		goto c
	}
	Fn2144(m, e)
	a = m.M
	c = i
	goto c
k:
	q = p
	goto l
h:
	*(*int32)(unsafe.Add(a, _consts[79])) = A
	goto i
j:
	Fn4781(m, k)
	a = m.M
	goto d
}
func Fn6646(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, b, c, u, h, v, w, d, i, j, k, l, x, y, f, z int32
	var A, B, C, D, E, n, F, o, G, e, p, q, r, H, I, g int32
	var s int32
	_ = A
	t = 0
	b = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int32)(unsafe.Add(a, _consts[109]))
	if u == t {
	} else {
		h = 8
		v = *(*int32)(unsafe.Add(a, uint32(l0+h)))
		w = m.G0
		d = w - 16
		m.G0 = d
		i = -1
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
		j = 0
		k = Fn12375(m, v, j, d+12)
		a = m.M
		if k == j {
			if b == 0 {
			} else {
				if c == 0 {
				} else {
					l = *(*int32)(unsafe.Add(a, uint32(c)))
					if l == 0 {
					} else {
						base.MemoryFill(m, b, int32(0), l)
					}
					*(*int32)(unsafe.Add(a, uint32(c))) = 16
					x = 0
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(x)
				}
			}
			y = *(*int32)(unsafe.Add(a, uint32(d)+12))
			f = y
		} else {
			*(*int32)(unsafe.Add(a, _consts[79])) = k
			f = i
		}
		m.G0 = d + 16
		*(*int32)(unsafe.Add(a, uint32(l1+h))) = f
		if f != -1 {
		} else {
			z = *(*int32)(unsafe.Add(a, _consts[109]))
			if z != -1 {
			} else {
				A = 0
				B = *(*int32)(unsafe.Add(a, _consts[79]))
				*(*int32)(unsafe.Add(a, _consts[109])) = base.B2i32(B != 52)
			}
		}
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[109]))
	if D == C {
		n = 8
		F = *(*int32)(unsafe.Add(a, uint32(l0+n)))
		o = 0
		G = m.G0
		e = G - 16
		m.G0 = e
		p = -1
		*(*int32)(unsafe.Add(a, uint32(e)+12)) = p
		q = Fn12375(m, F, o, e+12)
		a = m.M
		if q == o {
			if b == 0 {
			} else {
				if c == 0 {
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if r == 0 {
					} else {
						base.MemoryFill(m, b, int32(0), r)
					}
					*(*int32)(unsafe.Add(a, uint32(c))) = 16
					H = 0
					*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(H)
				}
			}
			I = *(*int32)(unsafe.Add(a, uint32(e)+12))
			g = I
		} else {
			*(*int32)(unsafe.Add(a, _consts[79])) = q
			g = p
		}
		m.G0 = e + 16
		*(*int32)(unsafe.Add(a, uint32(l1+n))) = g
		s = g
	} else {
		E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		s = E
	}
	return int32(uint32(s^-1) >> 31)
}
func Fn6659(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, g, j, z, e, k, h, A, l, b, n, o, p, B, f int32
	var q, i, C, r, d, s, D, E, t int32
	var u, v, w, x int64
	_ = E
	y = m.G0
	c = y - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4764(m, g)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	z = m.G0
	e = z - 32
	m.G0 = e
	switch int32(2) {
	case 0:
		b = 3
		goto a
	case 1:
		goto g
	case 2:
		goto h
	case 3:
		goto i
	default:
	case 6, 7, 8:
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 28
c:
	b = -1
a:
	m.G0 = e + 32
	if b == -1 {
		goto e
	}
	if l1 != 0 {
		goto k
	}
	n = 4
l:
	o = b&-5 | n
	if o == b {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	B = m.G0
	f = B - 32
	m.G0 = f
	switch int32(3) {
	case 0:
		d = 4
		goto b
	case 1:
		goto n
	case 2:
		goto o
	case 3:
		goto p
	default:
	case 6, 7, 8:
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = 28
d:
	d = -1
b:
	m.G0 = f + 32
	if d == -1 {
		goto e
	}
m:
	if g != 0 {
		goto r
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	m.G0 = c + 32
	return t
e:
	if g != 0 {
		goto s
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, _consts[79])) = 58
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c + 20
	A = *(*int32)(unsafe.Add(a, uint32(c+16)))
	l = Fn12347(m, j, A&4095)
	a = m.M
	if l != 0 {
		goto t
	}
	b = 0
	goto a
h:
	k = Fn12346(m, j, e+8)
	a = m.M
	if k == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = k
	goto c
g:
	b = 0
	goto a
u:
	u = *(*int64)(unsafe.Add(a, uint32(e)+16))
	v = u & 64
	h = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if u&16386 == 0 {
		goto v
	}
	if v == 0 {
		goto w
	}
	b = h | 335544320
	goto a
v:
	if v == 0 {
		goto x
	}
	b = h | 268435456
	goto a
w:
	b = h | 67108864
	goto a
x:
	b = h | 134217728
	goto a
t:
	*(*int32)(unsafe.Add(a, _consts[79])) = l
	goto c
k:
	n = 0
	goto l
q:
	*(*int32)(unsafe.Add(a, _consts[79])) = 58
	goto d
p:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c + 4
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	r = Fn12347(m, p, C&4095)
	a = m.M
	if r != 0 {
		goto y
	}
	d = 0
	goto b
o:
	q = Fn12346(m, p, f+8)
	a = m.M
	if q == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = q
	goto d
n:
	d = 0
	goto b
z:
	w = *(*int64)(unsafe.Add(a, uint32(f)+16))
	x = w & 64
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if w&16386 == 0 {
		goto A
	}
	if x == 0 {
		goto B
	}
	d = i | 335544320
	goto b
A:
	if x == 0 {
		goto C
	}
	d = i | 268435456
	goto b
B:
	d = i | 67108864
	goto b
C:
	d = i | 134217728
	goto b
y:
	*(*int32)(unsafe.Add(a, _consts[79])) = r
	goto d
D:
	t = 0
	goto f
r:
	Fn4781(m, g)
	a = m.M
	goto D
E:
	s = 0
	D = *(*int32)(unsafe.Add(a, _consts[110]))
	E = Fn4139(m, D, s, s)
	a = m.M
	t = -1
	goto f
s:
	Fn4781(m, g)
	a = m.M
	goto E
}
func Fn6661(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, t, u, g, h, v, b, i, w, j, d, k, l, x int32
	var y, z, A, n, o, e int32
	var p, q, f int64
	_ = A
	r = m.G0
	c = r - 16
	m.G0 = c
	if l1 != 20198636 {
		goto c
	}
	p = base.I64_extend_i32_s(int32(-1)) * 1000000000
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = p
	f = p
d:
	g = 32
	*(*int64)(unsafe.Add(a, uint32(l0+g))) = f
	h = 0
	v = m.G0
	b = v - g
	m.G0 = b
	i = Fn4272(m)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	j = -1
	d = Fn12311(m, w, 3, b+16)
	a = m.M
	if d == j {
		goto a
	}
	if base.I32_wrap_i64(int64(uint64(f)>>63)) != 0 {
		goto e
	}
	k = 4
f:
	l = d&-5 | k
	if l == d {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	y = Fn12311(m, x, 4, b)
	a = m.M
	if y == -1 {
		goto a
	}
g:
	Fn4273(m, i)
	a = m.M
	n = 0
h:
	m.G0 = b + 32
	if n == -1 {
		goto i
	}
	o = 20198636
j:
	e = o
b:
	m.G0 = c + 16
	return e
c:
	s = Fn4873(m, c+8, l1, 3, 1000000000)
	a = m.M
	if s < 0 {
		e = 0
		goto b
	}
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if -1 < q {
		f = q
		goto d
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, u, 16929858)
	a = m.M
	e = t
	goto b
a:
	Fn4273(m, i)
	a = m.M
	z = *(*int32)(unsafe.Add(a, _consts[110]))
	A = Fn4141(m, z)
	a = m.M
	n = j
	goto h
e:
	k = 0
	goto f
i:
	o = h
	goto j
}
func Fn6716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var o, e, f, p, c, d, g, h, a, i, j, k, q, l, r, n int32
	o = m.G0
	e = o - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(b, uint32(l1+8)))
	if l2 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(b, uint32(l2+8)))
	g = l1 + 16
	h = p
a:
	a = 0
	i = Fn4244(m, g, f, l2, a, 20466204, a, a, a, a, e+12)
	b = m.M
	if i != 0 {
		j = i
		k = h
		goto b
	}
	n = -1
d:
	m.G0 = e + 16
	return n
b:
	if f == 0-k {
		l = 20198636
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(j)))
	l = q
e:
	r = Fn6717(m, l0, l)
	b = m.M
	n = r
	goto d
c:
	c = 0
	d = l1 + 16
	if d == c {
		g = d
		h = c
		goto a
	}
	if f == 0 {
		j = d
		k = c
		goto b
	}
	g = d
	h = c
	goto a
}
func Fn6732(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, b, h, i, j, k, l, n, d, e, f, o, p, c int32
	_ = k
	g = m.G0
	b = g - 16
	m.G0 = b
	if l1 != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if l != 0 {
			d = 0
			e = Fn2163(m, l1)
			a = m.M
			if d <= e {
				f = l0 + 58
				o = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				p = o&253 | e<<1&2
				*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
				c = d
			} else {
				c = -1
			}
		} else {
			n = *(*int32)(unsafe.Add(a, _consts[51]))
			Fn4116(m, n, 17016601)
			a = m.M
			c = -1
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		i = *(*int32)(unsafe.Add(a, uint32(h+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		j = *(*int32)(unsafe.Add(a, _consts[19]))
		k = Fn4103(m, j, 16949366, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn6743(m *base.Module, l0 int32) {
	a := m.M
	var H, j, g, k, h, I, l, n, J, K, L, o, N, O, p, i int32
	var q, r, s, b, P, t, c, u, v, w, d, x, y, z, e, A int32
	var B, C, f, D, E, Q, F, G int32
	_ = P
	H = Fn2150(m, l0)
	a = m.M
	if H < 0 {
	} else {
		j = l0 + -8
		g = *(*int32)(unsafe.Add(a, uint32(j)))
		if g == 0 {
		} else {
			k = -4
			h = l0 + k
			I = *(*int32)(unsafe.Add(a, uint32(h)))
			l = I & k
			*(*int32)(unsafe.Add(a, uint32(l))) = g
			n = g + 4
			J = *(*int32)(unsafe.Add(a, uint32(n)))
			*(*int32)(unsafe.Add(a, uint32(n))) = J&3 | l
			K = 0
			*(*int32)(unsafe.Add(a, uint32(j))) = K
			L = *(*int32)(unsafe.Add(a, _consts[10]))
			o = L + 3824
			N = *(*int32)(unsafe.Add(a, uint32(o)))
			*(*int32)(unsafe.Add(a, uint32(o))) = N + -1
			O = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = O & 1
		}
		p = l0 + 80
		i = *(*int32)(unsafe.Add(a, uint32(p)))
		if i == 0 {
		} else {
			q = l0 + 84
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			*(*int32)(unsafe.Add(a, uint32(r))) = i
			*(*int32)(unsafe.Add(a, uint32(i+4))) = r
			s = 0
			*(*int32)(unsafe.Add(a, uint32(p))) = s
			*(*int32)(unsafe.Add(a, uint32(q))) = s
		}
		b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		Fn3367(m, l0)
		a = m.M
		P = Fn6712(m, l0)
		a = m.M
		t = l0 + 68
		c = *(*int32)(unsafe.Add(a, uint32(t)))
		if c == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(t))) = 0
			u = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < u {
			} else {
				v = u + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = v
				if v != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
		}
		w = l0 + 76
		d = *(*int32)(unsafe.Add(a, uint32(w)))
		if d == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(w))) = 0
			x = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < x {
			} else {
				y = x + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = y
				if y != 0 {
				} else {
					Fn2144(m, d)
					a = m.M
				}
			}
		}
		z = l0 + 72
		e = *(*int32)(unsafe.Add(a, uint32(z)))
		if e == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(z))) = 0
			A = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < A {
			} else {
				B = A + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = B
				if B != 0 {
				} else {
					Fn2144(m, e)
					a = m.M
				}
			}
		}
		C = l0 + 64
		f = *(*int32)(unsafe.Add(a, uint32(C)))
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(C))) = 0
			D = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < D {
			} else {
				E = D + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = E
				if E != 0 {
				} else {
					Fn2144(m, f)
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
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	return
}
func Fn6781(m *base.Module) {
	a := m.M
	var b, c, l, g, n, o, f, d, p, h, q, r, e, i, j, k int32
	_, _, _, _ = l, o, p, r
	b = *(*int32)(unsafe.Add(a, _consts[111]))
	if b == 0 {
	} else {
		c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		l = base.B2i32(c == 1)
		if c == 1 {
			g = 0
		} else {
			g = c
		}
		*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
		if c == 1 {
		} else {
			Fn4611(m, b)
			a = m.M
		}
		n = *(*int32)(unsafe.Add(a, _consts[112]))
		o = Fn4595(m, n, -1, 0)
		a = m.M
		f = *(*int32)(unsafe.Add(a, _consts[112]))
		d = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		p = base.B2i32(d == 1)
		if d == 1 {
			h = 0
		} else {
			h = d
		}
		*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(h)
		if d == 1 {
		} else {
			Fn4611(m, f)
			a = m.M
		}
		q = *(*int32)(unsafe.Add(a, _consts[111]))
		r = Fn4595(m, q, -1, 0)
		a = m.M
		e = *(*int32)(unsafe.Add(a, _consts[113]))
		if e == 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[113])) = 0
			i = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = j
				if j != 0 {
				} else {
					Fn2144(m, e)
					a = m.M
				}
			}
		}
		k = *(*int32)(unsafe.Add(a, _consts[114]))
		if k == 0 {
		} else {
			Fn2365(m, k)
			a = m.M
			*(*int32)(unsafe.Add(a, _consts[114])) = 0
		}
	}
	return
}
func Fn6992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, b, c, i, j, h, w, d, k, x, l, n, o, y, p, z int32
	var A, B, C, D, f, q, r, s, t, u, v, e int32
	_ = D
	g = 0
	b = Fn6983(m, l0)
	a = m.M
	if b == g {
		e = g
		goto a
	}
	c = Fn6983(m, l1)
	a = m.M
	if c != 0 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		e = g
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	h = 0
	if j == h {
		u = b
		v = h
		goto b
	}
	e = h
a:
	return e
b:
	Fn2144(m, u)
	a = m.M
	e = v
	goto a
e:
	w = m.G0
	d = w - 16
	m.G0 = d
	k = Fn524(m, b, c, 116)
	a = m.M
	if k != 20199428 {
		f = k
		goto f
	}
	x = 0
	l = *(*int32)(unsafe.Add(a, _consts[115]))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, _consts[115])) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, 20199428)
	a = m.M
c:
	o = 4
	y = *(*int32)(unsafe.Add(a, uint32(c+o)))
	p = 12
	z = *(*int32)(unsafe.Add(a, uint32(y+p)))
	A = *(*int32)(unsafe.Add(a, uint32(b+o)))
	B = *(*int32)(unsafe.Add(a, uint32(A+p)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17003599
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = z
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = Fn4103(m, C, 17045799, d)
	a = m.M
	f = x
f:
	m.G0 = d + 16
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		e = f
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		e = f
		goto a
	}
	u = c
	v = f
	goto b
}
func Fn7080(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var s, g, t, h, f, k, i, l, u, v, c, w, b, n, x, y int32
	var z, A, B, C, D, E, o, F, d, j, p, q, e, r int32
	var G int64
	_ = C
	s = m.G0
	g = s - 16
	m.G0 = g
	if l3 == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	h = t + l2
c:
	f = 0
	k = Fn4244(m, l1, l2, f, l3, 20478232, 1, 2, f, f, g+8)
	a = m.M
	if k == f {
		r = f
		goto e
	}
	i = k
	l = h
f:
	u = *(*int32)(unsafe.Add(a, uint32(i)))
	if l == 1 {
		c = 20198636
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(i+4)))
	c = v
g:
	w = m.G0
	b = w - 16
	m.G0 = b
	if c == 20198636 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if n == 20474464 {
		goto b
	}
	x = Fn2627(m, n, 20474464)
	a = m.M
	if x != 0 {
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[8]))
	C = Fn4103(m, B, 17046881, b)
	a = m.M
	e = A
a:
	m.G0 = b + 16
	r = e
e:
	m.G0 = g + 16
	return r
d:
	if l1 == 0 {
		h = l2
		goto c
	}
	if 2 <= uint32(l2+-1) {
		h = l2
		goto c
	}
	i = l1
	l = l2
	goto f
b:
	D = Fn4868(m, u, b+8, b+4, 2)
	a = m.M
	if D == -1 {
		e = 0
		goto a
	}
	E = base.B2i32(c == 20198636)
	if c == 20198636 {
		goto h
	}
	o = 3518
i:
	G = *(*int64)(unsafe.Add(a, uint32(b)+8))
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	d = Fn7078(m, l0, o, G, F, c)
	a = m.M
	if E == 0 {
		goto j
	}
	e = d
	goto a
h:
	o = 3517
	goto i
j:
	if d == 0 {
		e = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	j = Fn873(m, 20290480, b+8, -2147483646, 0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		e = j
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		e = j
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = j
	goto a
}
func Fn7112(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, j, f, k, q, l, i, r, b, g, s, t, u, c, h int32
	var n, o, e int32
	var v int64
	p = m.G0
	d = p - 16
	m.G0 = d
	j = 8
	f = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	k = *(*int32)(unsafe.Add(a, uint32(f+j)))
	if k != -1 {
		e = k
	} else {
		v = *(*int64)(unsafe.Add(a, uint32(f+12)))
		q = *(*int32)(unsafe.Add(a, uint32(f+20)))
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = q
		*(*int64)(unsafe.Add(a, uint32(d))) = v
		l = 16897951
		i = 0
		r = m.G0
		b = r - 16
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = d
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
		g = Fn4648(m, l, i)
		a = m.M
		if g < i {
			c = i
		} else {
			if g != 0 {
				s = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(b)+4)) = s
				if g != 1 {
					u = Fn4650(m, b+8, b+4, 0, g)
					a = m.M
					c = u
				} else {
					t = Fn4649(m, b+8, b+4)
					a = m.M
					c = t
				}
			} else {
				c = 20198636
			}
		}
		m.G0 = b + 16
		if c == 0 {
			e = -1
		} else {
			h = Fn2165(m, c)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(f+8))) = h
			n = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < n {
				e = h
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = o
				if o != 0 {
					e = h
				} else {
					Fn2144(m, c)
					a = m.M
					e = h
				}
			}
		}
	}
	m.G0 = d + 16
	return e
}
func Fn7117(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, b, d, k, e, f, l, n, o, g, p, t, q, h, i, u int32
	var v, w, x, y, c, r, j int32
	_ = y
	s = m.G0
	b = s - 16
	m.G0 = b
	if l1 == 20198636 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if d == 20477916 {
		goto a
	}
	k = 20477916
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
	if i != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 16796775
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[8]))
	y = Fn4103(m, x, 16850671, b)
	a = m.M
	j = w
d:
	m.G0 = b + 16
	return j
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		j = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
	j = c
	goto d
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
h:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if t == k {
		goto i
	}
	q = p + -1
	if q == 0 {
		h = n
		goto b
	}
	g = g + 4
	p = q
	goto h
j:
	h = 0
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if l != 0 {
		f = l
		goto f
	}
	goto j
i:
	i = 1
	goto c
}
func Fn7141(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, o, f, C, D, E, c, F, G, H, p, I, b, J, g, K int32
	var h, L, q, i, N, k, d, r, s, t, u, l, v, w, x, n int32
	var y, z, O, e, A, P, Q, R, S, j int32
	_ = I
	B = m.G0
	o = 16
	f = B - o
	m.G0 = f
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&o != 0 {
		goto d
	}
	E = m.G0
	c = E - 16
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 != 20198636 {
		goto e
	}
	p = 16920033
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(c))) = 16873710
	I = Fn4103(m, F, 16847981, c)
	a = m.M
	m.G0 = c + 16
	j = 0
c:
	m.G0 = f + 16
	return j
d:
	b = Fn3114(m, l1, f+12)
	a = m.M
	if b != 0 {
		goto g
	}
	j = 0
	goto c
e:
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+12)))
	p = H
	goto f
g:
	if b&3 == 0 {
		d = b
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if J != 0 {
		goto h
	}
	A = b - b
i:
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if A != P {
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, R, 16867040)
		a = m.M
		j = Q
		goto c
	}
	S = Fn3792(m, b)
	a = m.M
	j = S
	goto c
b:
	A = e - b
	goto i
a:
	r = d + -5
	s = d + -4
j:
	t = 4
	u = r + t
	l = s + t
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = l
		goto j
	}
	x = u
	n = l
k:
	y = 1
	z = x + y
	O = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if O != 0 {
		x = z
		n = n + y
		goto k
	}
	e = z
	goto b
h:
	g = b + 1
	if g&3 == 0 {
		d = g
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if K == 0 {
		e = g
		goto b
	}
	h = b + 2
	if h&3 == 0 {
		d = h
		goto a
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if L == 0 {
		e = h
		goto b
	}
	q = 3
	i = b + q
	if i&q == 0 {
		d = i
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N == 0 {
		e = i
		goto b
	}
	k = b + 4
	if k&3 != 0 {
		e = k
		goto b
	}
	d = k
	goto a
}
func Fn7178(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, r, g, G, H, I, c, J, K, L, s, N, b, O, h, P int32
	var i, Q, t, j, R, l, d, u, v, w, x, n, y, z, A, o int32
	var B, C, S, f, D, T, U, V, W, X, e, Y, Z, p, aa, E int32
	var ab, ac, ad, q, k int32
	_, _ = N, ad
	F = m.G0
	r = 16
	g = F - r
	m.G0 = g
	G = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&r != 0 {
		goto e
	}
	I = m.G0
	c = I - 16
	m.G0 = c
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	if l1 != 20198636 {
		goto f
	}
	s = 16920033
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16859831
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(c))) = 16862376
	N = Fn4103(m, J, 16847981, c)
	a = m.M
	m.G0 = c + 16
	k = 0
c:
	m.G0 = g + 16
	return k
e:
	b = Fn3114(m, l1, g+12)
	a = m.M
	if b != 0 {
		goto h
	}
	k = 0
	goto c
f:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	L = *(*int32)(unsafe.Add(a, uint32(K+12)))
	s = L
	goto g
h:
	if b&3 == 0 {
		d = b
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if O != 0 {
		goto i
	}
	D = b - b
j:
	T = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D != T {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, V, 16867040)
		a = m.M
		k = U
		goto c
	}
	W = 0
	X = m.G0
	e = X - 16
	m.G0 = e
	Y = *(*int32)(unsafe.Add(a, _consts[10]))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[116])))
	if b != 0 {
		goto k
	}
	p = 16798100
l:
	aa = Fn1869(m, Z, p, e+12)
	a = m.M
	if aa < 0 {
		q = W
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if E != 0 {
		q = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[117]))
	ad = Fn4103(m, ac, 17043047, e)
	a = m.M
	q = ab
d:
	m.G0 = e + 16
	k = q
	goto c
b:
	D = f - b
	goto j
a:
	u = d + -5
	v = d + -4
m:
	w = 4
	x = u + w
	n = v + w
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = n
		goto m
	}
	A = x
	o = n
n:
	B = 1
	C = A + B
	S = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if S != 0 {
		A = C
		o = o + B
		goto n
	}
	f = C
	goto b
i:
	h = b + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if P == 0 {
		f = h
		goto b
	}
	i = b + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 0 {
		f = i
		goto b
	}
	t = 3
	j = b + t
	if j&t == 0 {
		d = j
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if R == 0 {
		f = j
		goto b
	}
	l = b + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
	goto a
k:
	p = b
	goto l
}
func Fn7229(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, A, l, B, b, C, D, E, c, F, n, o, p, q, G, g int32
	var h, r, H, d, s, t, I, u, e, v, w, i, J, x, K, y int32
	var j, L, z, k int32
	if uint32(l2) < 2 {
		goto g
	}
	f = 0
	A = Fn4245(m, 16914576, l2, f, 1)
	a = m.M
	if A == f {
		k = f
		goto b
	}
g:
	l = 1
	if l2 < l {
		j = l
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn507(m, B)
	a = m.M
	if b == 0 {
		goto h
	}
	if b != 0 {
		goto i
	}
	Fn4147(m, 16960771, 714)
	a = m.M
d:
	u = -1
j:
	e = u
e:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if e != -1 {
		j = e
		goto c
	}
h:
	i = 0
	J = *(*int32)(unsafe.Add(a, _consts[0]))
	x = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if x == i {
		y = i
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = K
k:
	if y != 0 {
		k = i
		goto b
	}
	j = -1
c:
	L = Fn7221(m, l0, j)
	a = m.M
	if L != 0 {
		goto l
	}
	z = 20198636
m:
	k = z
b:
	return k
i:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&1 == 0 {
		E = *(*int32)(unsafe.Add(a, _consts[8]))
		Fn4116(m, E, 16951298)
		a = m.M
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(c)) {
		F = *(*int32)(unsafe.Add(a, uint32(b+12)))
		e = F * (1 - c&3)
		goto e
	}
	n = 3
	o = int32(uint32(c) >> (uint(n) % 32))
	p = c & n
	q = o<<2 + b
	G = *(*int32)(unsafe.Add(a, uint32(q+8)))
	g = G
	h = q + 4
	r = o + -1
n:
	if 3 < uint32(g) {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	d = H | g<<30
	s = r + -1
	if 0 < s {
		g = d
		h = h + -4
		r = s
		goto n
	}
	if d < 0 {
		goto o
	}
	e = d * (1 - p)
	goto e
a:
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, I, 16803312)
	a = m.M
	goto d
o:
	if uint32(p) < 2 {
		goto a
	}
	t = -2147483648
	if d == t {
		u = t
		goto j
	}
	goto a
l:
	z = 0
	goto m
}
func Fn7269(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, l, e, c, f, g, n, o, h, i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = Fn2158(m, l0, 20286236, b+12)
	a = m.M
	if d < 1 {
		h = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn2163(m, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	if e < 1 {
		h = e
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, o, 17015398)
	a = m.M
	j = n
c:
	m.G0 = b + 16
	return j
a:
	if h != 0 {
		goto d
	}
	i = 20198636
e:
	j = i
	goto c
d:
	i = 0
	goto e
}
func Fn7293(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, l, e, c, f, g, n, o, h, i, j int32
	k = m.G0
	b = k - 16
	m.G0 = b
	d = Fn2158(m, l0, 20286236, b+12)
	a = m.M
	if d < 1 {
		h = d
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = Fn2163(m, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	if g != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	if e < 1 {
		h = e
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, o, 17015398)
	a = m.M
	j = n
c:
	m.G0 = b + 16
	return j
a:
	if h != 0 {
		goto d
	}
	i = 20150632
e:
	j = i
	goto c
d:
	i = 0
	goto e
}
func Fn7502(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, c, h, d, i, e, f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		d = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < d {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
		}
		i = Fn2167(m, b, 20294932)
		a = m.M
		e = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < e {
		} else {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			if f != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		return i
	}
	g = 0
	c = *(*int32)(unsafe.Add(a, _consts[5]))
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g < h {
		Fn4116(m, c, 16954031)
		a = m.M
		return 0
	}
	Fn4116(m, c, 16801249)
	a = m.M
	return 0
}
func Fn7504(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, g, b, h, i, j, k, l, e, n, o, f, c int32
	d = 0
	g = m.G0
	b = g - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if d < h {
		j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if j == 0 {
			e = *(*int32)(unsafe.Add(a, uint32(l0+32)))
			if e != 0 {
				n = Fn2158(m, e, 20295244, b+12)
				a = m.M
				o = *(*int32)(unsafe.Add(a, uint32(b)+12))
				if n != 0 {
					f = o
				} else {
					f = 20198636
				}
				c = f
			} else {
				c = 20198636
			}
		} else {
			k = 0
			l = *(*int32)(unsafe.Add(a, _consts[5]))
			Fn4116(m, l, 16954031)
			a = m.M
			c = k
		}
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4116(m, i, 16801249)
		a = m.M
		c = d
	}
	m.G0 = b + 16
	return c
}
func Fn7520(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, g, b, h, y, z, i, A, j, n, B, C, p, D, c, E int32
	var d, q, r, s, F, G, f, H, t, u, k, v, w, x, e int32
	var l int64
	o = l0 + 28
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	b = Fn3011(m, g)
	a = m.M
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118])))
	if y != 0 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[118]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119]))) = g
e:
	*(*int64)(unsafe.Add(a, uint32(l0+24))) = 1
	i = 0
	if b == i {
		e = i
		goto a
	}
	A = 0
	j = *(*int32)(unsafe.Add(a, _consts[10]))
	n = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119])))
	if n == A {
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[119]))) = B
	C = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[118]))) = C + -1
	c = n
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(E)
	d = c
h:
	*(*int32)(unsafe.Add(a, uint32(o))) = d
	if d != 0 {
		goto i
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		e = i
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		e = i
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
d:
	Fn2365(m, g)
	a = m.M
	goto e
a:
	return e
f:
	p = Fn2362(m, 36)
	a = m.M
	if p != 0 {
		c = p
		goto g
	}
	D = Fn4137(m)
	a = m.M
	d = D
	goto h
i:
	s = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if s != 20225472 {
		goto j
	}
	F = Fn3003(m, d, b)
	a = m.M
	k = F
b:
	if k == 0 {
		goto k
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		e = v
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		e = v
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 2
	e = b
	goto a
j:
	if s == 20189268 {
		G = Fn1684(m, d, b, 10, 0)
		a = m.M
		k = G
		goto b
	}
	f = Fn2152(m, b)
	a = m.M
	if f == 0 {
		k = -1
		goto b
	}
	H = Fn3003(m, d, f)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = u
	if u != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	k = H
	goto b
}
func Fn7591(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, i, d, B, j, k, C, D, E, l, F, G, e, n int32
	var o, f, p, q, H, r, s, g, t, I, u, J, v, K, L, w int32
	var N, O, x, y, z, A int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		i = -4
		d = l0 + i
		B = *(*int32)(unsafe.Add(a, uint32(d)))
		j = B & i
		*(*int32)(unsafe.Add(a, uint32(j))) = c
		k = c + 4
		C = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = C&3 | j
		D = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = D
		E = *(*int32)(unsafe.Add(a, _consts[10]))
		l = E + 3824
		F = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = F + -1
		G = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = G & 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
	} else {
		o = n + -1
		*(*int32)(unsafe.Add(a, uint32(e))) = o
		if o != 0 {
		} else {
			Fn2144(m, e)
			a = m.M
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
	} else {
		q = p + -1
		*(*int32)(unsafe.Add(a, uint32(f))) = q
		if q != 0 {
		} else {
			Fn2144(m, f)
			a = m.M
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = *(*int32)(unsafe.Add(a, uint32(H+84)))
	s = l0 + -8
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	if g == 0 {
	} else {
		t = -4
		I = *(*int32)(unsafe.Add(a, uint32(l0+t)))
		u = I & t
		*(*int32)(unsafe.Add(a, uint32(u))) = g
		J = 0
		*(*int32)(unsafe.Add(a, uint32(s))) = J
		v = g + 4
		K = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = K&3 | u
		L = *(*int32)(unsafe.Add(a, _consts[10]))
		w = L + 3824
		N = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = N + -1
	}
	O = *(*int32)(unsafe.Add(a, _consts[10]))
	x = O + 3752
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
	}
	Fn2375(m, l0+(r<<17>>31-base.B2i32(r&24 != 0))<<3)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
	} else {
		A = z + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = A
		if A != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7720(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, b, f, g, h, c, i, d, j, k, l int32
	e = l0 + 16
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(e))) = 0
		f = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < f {
		} else {
			g = f + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = g
			if g != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h < 1 {
	} else {
		c = l0 + 24
		i = h
		for {
			d = *(*int32)(unsafe.Add(a, uint32(c)))
			if d == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = 0
				j = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < j {
				} else {
					k = j + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = k
					if k != 0 {
					} else {
						Fn2144(m, d)
						a = m.M
					}
				}
			}
			l = i + -1
			if l != 0 {
				c = c + 8
				i = l
				continue
			}
			break
			break
		}
	}
	return 0
}
func Fn7748(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, j, f, k, l, c, n, o, b, p, q, x, g, r, y int32
	var h, s, t, u, v, z, d, A, w, B, C, D, E, F, G int32
	_, _, _, _, _ = x, y, z, A, G
	if l1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto c
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = l
	if l != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	p = b + 40
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = q + -1
	if 1 < q {
		goto f
	}
	x = 920
	g = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	if g != 0 {
		goto g
	}
	r = 1
h:
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(r)
	if g == 0 {
		goto i
	}
	y = Fn4595(m, 20243960, -1, 0)
	a = m.M
i:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		goto j
	}
	s = 4
	t = b + s
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	*(*int32)(unsafe.Add(a, uint32(h+s))) = u
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	*(*int32)(unsafe.Add(a, uint32(t))) = v
j:
	z = 920
	d = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	A = base.B2i32(d == 1)
	if d == 1 {
		goto k
	}
	w = d
l:
	*(*uint8)(unsafe.Add(a, _consts[120])) = uint8(w)
	if d == 1 {
		goto m
	}
	Fn4611(m, 20243960)
	a = m.M
m:
	B = *(*int32)(unsafe.Add(a, uint32(b+32)))
	if B != 3 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+28)))
	if C == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+24)))
	E = Fn5113(m, D)
	a = m.M
	if E == 0 {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, _consts[37]))
	G = Fn12646(m, 17055761, 39, 1, F)
	a = m.M
d:
	Fn2361(m, b)
	a = m.M
f:
	Fn2361(m, l0)
	a = m.M
	return
g:
	r = g
	goto h
k:
	w = 0
	goto l
e:
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 4
	goto d
}
func Fn7753(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, c, i, b, h, j, s, g, t, k, l, f, d, u, n, v int32
	var o, w, x, e, p, y, z, q int32
	var A int64
	_, _, _ = s, t, u
	r = m.G0
	c = r - 16
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = i + 36
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h != 0 {
		goto c
	}
	j = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	if h != 0 {
		s = Fn4595(m, b, -1, 1)
		a = m.M
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t = base.B2i32(g == 1)
	if g == 1 {
		goto e
	}
	k = g
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	A = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if g == 1 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l&1 == 0 {
		goto b
	}
	f = l
g:
	if f&2 == 0 {
		goto h
	}
	Fn4674(m, b, 1904, b)
	a = m.M
a:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	o = 12
	w = *(*int32)(unsafe.Add(a, uint32(v+o)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	x = m.G0
	e = x - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c
	p = e + o
	Fn2994(m, p)
	a = m.M
	y = Fn3065(m, p, 16997065, c)
	a = m.M
	if -1 < y {
		goto i
	}
	Fn2998(m, e+12)
	a = m.M
	q = 0
j:
	m.G0 = e + 48
	m.G0 = c + 16
	return q
c:
	j = h
	goto d
e:
	k = 0
	goto f
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto b
h:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	u = base.B2i32(d == f&255)
	if d == f&255 {
		goto l
	}
	n = d
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	if d == f&255 {
		goto a
	}
	if d&1 != 0 {
		f = d
		goto g
	}
	goto k
l:
	n = 0
	goto m
i:
	z = Fn3011(m, e+12)
	a = m.M
	q = z
	goto j
}
func Fn7756(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, H, b, I, g, t, J, K, L, N, O, P, u, k, Q, e int32
	var c, l, v, h, R, w, S, T, i, U, n, x, y, j, V, z int32
	var W, X, Y, Z, A, aa, ab, ac, ad, B, ae, C, af, D, o, d int32
	var E, p int32
	var q, ag, f, ah, ai, r, F, aj, G int64
	_, _ = R, V
	s = 0
	H = m.G0
	b = H - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = s
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	I = m.G0
	g = I - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = b
	t = 4
	J = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if K&t != 0 {
		goto h
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, N, 16924329)
	a = m.M
	u = L
i:
	m.G0 = g + 16
	if u == 0 {
		p = s
		goto e
	}
	q = -1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = q
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if k == 0 {
		f = q
		goto f
	}
	if k == 20198636 {
		f = q
		goto f
	}
	Q = Fn4873(m, b+16, k, 3, 1000000000)
	a = m.M
	if Q < 0 {
		p = 0
		goto e
	}
	ag = *(*int64)(unsafe.Add(a, uint32(b)+16))
	f = ag
f:
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = e + 36
	l = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if l != 0 {
		goto j
	}
	v = 1
k:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(v)
	if l == 0 {
		goto l
	}
	Fn4610(m, c)
	a = m.M
l:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	R = base.B2i32(h == 1)
	if h == 1 {
		goto m
	}
	w = h
n:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(w)
	S = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if h == 1 {
		goto o
	}
	Fn4611(m, c)
	a = m.M
o:
	if 2 < uint32(S) {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, T, 16948596)
	a = m.M
	d = -1
a:
	if d < 0 {
		goto q
	}
	E = 20198636
r:
	p = E
e:
	m.G0 = b + 32
	return p
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	P = Fn4230(m, l1, l1+16, O, 16888501, g+12, 0)
	a = m.M
	u = P
	goto i
j:
	v = l
	goto k
m:
	w = 0
	goto n
p:
	i = e + 37
	U = Fn4600(m, i)
	a = m.M
	if U != 0 {
		goto g
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if n != 0 {
		goto s
	}
	x = 1
t:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
	if n == 0 {
		goto u
	}
	Fn4610(m, c)
	a = m.M
u:
	y = e + 36
	j = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	V = base.B2i32(j == 1)
	if j == 1 {
		goto v
	}
	z = j
w:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(z)
	ah = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if j == 1 {
		goto x
	}
	Fn4611(m, c)
	a = m.M
x:
	ai = Fn5114(m)
	a = m.M
	if ah != ai {
		goto y
	}
	W = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, W, 16955777)
	a = m.M
	d = -1
	goto a
g:
	if f == -1 {
		goto b
	}
	r = Fn4896(m, f)
	a = m.M
	if r == 0 {
		goto z
	}
	F = f
A:
	Z = Fn4603(m, i, F, 1)
	a = m.M
	if Z != 0 {
		goto c
	}
	A = 0
	aj = Fn4897(m, r)
	a = m.M
	if aj < 1 {
		o = A
		goto d
	}
	G = Fn4897(m, r)
	a = m.M
	if G == 0 {
		o = A
		goto d
	}
	aa = Fn4279(m)
	a = m.M
	if 0 <= aa {
		F = G
		goto A
	}
	d = -1
	goto a
s:
	x = n
	goto t
v:
	z = 0
	goto w
y:
	X = Fn4710(m)
	a = m.M
	if X == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, _consts[121]))
	Fn4116(m, Y, 16876697)
	a = m.M
	d = -1
	goto a
d:
	d = o
	goto a
c:
	B = e + 38
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ae != 4 {
		goto B
	}
	d = 0
	goto a
b:
	ac = Fn4603(m, i, f, 1)
	a = m.M
	if ac != 0 {
		goto c
	}
	ad = Fn4279(m)
	a = m.M
	if 0 <= ad {
		goto b
	}
	d = -1
	goto a
z:
	if base.B2i32(f == 0) == 0 {
		goto b
	}
	ab = Fn4603(m, i, 0, 1)
	a = m.M
	if ab != 0 {
		goto c
	}
	d = 0
	goto a
B:
	C = -1
	af = Fn4604(m, B, 4154, e)
	a = m.M
	if af == C {
		goto C
	}
	D = 0
D:
	o = D
	goto d
C:
	D = C
	goto D
q:
	E = 0
	goto r
}
func Fn7757(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, g, i, p, f, q, j, r, k, d, c, s, l, t, n int32
	var o, u, v, h int32
	_, _, _ = p, q, s
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = e + 36
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 0 {
		goto e
	}
	i = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if g != 0 {
		p = Fn4595(m, b, -1, 1)
		a = m.M
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	q = base.B2i32(f == 1)
	if f == 1 {
		goto g
	}
	j = f
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	r = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if f == 1 {
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k&1 == 0 {
		goto b
	}
	d = k
i:
	if d&2 == 0 {
		goto j
	}
	Fn4674(m, b, 1904, b)
	a = m.M
a:
	if 2 < uint32(r) {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, _consts[51]))
	Fn4116(m, t, 16948596)
	a = m.M
c:
	h = 0
d:
	return h
e:
	i = g
	goto f
g:
	j = 0
	goto h
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
j:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = base.B2i32(c == d&255)
	if c == d&255 {
		goto m
	}
	l = c
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto i
	}
	goto l
m:
	l = 0
	goto n
k:
	n = 20198636
	o = e + 38
	u = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if u == 4 {
		h = n
		goto d
	}
	v = Fn4604(m, o, 4155, e)
	a = m.M
	if v != -1 {
		h = n
		goto d
	}
	goto c
	goto c
}
func Fn7758(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, p, q, r, s, f, t, u, b, g, h, v, e, w int32
	var i, j, d, c, x, k int32
	_, _, _, _, _ = p, r, v, w, x
	l = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l == 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	o = Fn12714(m, n)
	a = m.M
	if o != 0 {
		p = 0
		q = *(*int32)(unsafe.Add(a, _consts[37]))
		r = Fn12646(m, 17055761, 39, 1, q)
		a = m.M
		s = *(*int32)(unsafe.Add(a, _consts[51]))
		Fn4116(m, s, 16926016)
		a = m.M
		return -1
	}
c:
	f = l0 + 37
	t = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	u = 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(u)
	if uint32(t) < 2 {
		goto d
	}
	Fn4675(m, f)
	a = m.M
d:
	b = l0 + 36
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 0 {
		goto e
	}
	h = 1
f:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(h)
	if g != 0 {
		v = Fn4595(m, b, -1, 1)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 4
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	w = base.B2i32(e == 1)
	if e == 1 {
		goto g
	}
	i = e
h:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if e == 1 {
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if j&1 == 0 {
		goto b
	}
	d = j
i:
	if d&2 == 0 {
		goto j
	}
	Fn4674(m, b, 1904, b)
	a = m.M
a:
	return 0
e:
	h = g
	goto f
g:
	i = 0
	goto h
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto b
j:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = base.B2i32(c == d&255)
	if c == d&255 {
		goto l
	}
	k = c
m:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto i
	}
	goto k
l:
	k = 0
	goto m
}
func Fn7773(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, b, j, k, d, e, l, f, n, o, c, g, p, q, h int32
	var r int64
	i = m.G0
	b = i - 32
	m.G0 = b
	r = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if j&1 != 0 {
		k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		d = k + 1
		e = 16953930
	} else {
		d = 0
		e = 16953865
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = 12
	n = *(*int32)(unsafe.Add(a, uint32(l+f)))
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+16))) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	o = m.G0
	c = o - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	g = c + f
	Fn2994(m, g)
	a = m.M
	p = Fn3065(m, g, 16997531, b)
	a = m.M
	if -1 < p {
		q = Fn3011(m, c+12)
		a = m.M
		h = q
	} else {
		Fn2998(m, c+12)
		a = m.M
		h = 0
	}
	m.G0 = c + 48
	m.G0 = b + 32
	return h
}
func Fn7800(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, d, E, F, G, h, n, H, o, I, p, J, K, L int32
	var q, r, s, N, t, i, O, e, P, u, v, w, j, Q, R, S int32
	var T, f, k, U, V, g, W, x, c, y, l int32
	var z, A, B, X, Y int64
	_, _ = N, R
	C = m.G0
	b = C - 32
	m.G0 = b
	D = m.G0
	d = D - 16
	m.G0 = d
	E = Fn1653(m, l1, d+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if F == 0 {
		h = E
		goto d
	}
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, G, 16791302)
	a = m.M
	h = -1
d:
	m.G0 = d + 16
	if h != -1 {
		goto a
	}
	n = 0
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	o = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if o == n {
		p = n
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = I
e:
	if p == 0 {
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	q = *(*int32)(unsafe.Add(a, uint32(L+12)))
	r = Fn12692(m, q, 46)
	a = m.M
	if r != 0 {
		goto f
	}
	s = q
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	N = Fn4103(m, K, 16857646, b)
	a = m.M
	l = J
b:
	m.G0 = b + 32
	return l
a:
	t = 16
	i = b + t
	O = m.G0
	e = O - t
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, uint32(h)))
	u = Fn12342(m, P, 1, e+8)
	a = m.M
	if u == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[79])) = u
	w = -1
i:
	m.G0 = e + 16
	if w == 0 {
		goto j
	}
	j = 0
	Q = *(*int32)(unsafe.Add(a, _consts[110]))
	R = Fn4139(m, Q, j, j)
	a = m.M
	l = j
	goto b
f:
	s = r + 1
	goto g
j:
	S = *(*int32)(unsafe.Add(a, uint32(b)+24))
	Y = *(*int64)(unsafe.Add(a, uint32(b)+16))
	T = 0
	f = *(*int32)(unsafe.Add(a, _consts[10]))
	k = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100])))
	if k == T {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[100]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[101]))) = V + -1
	c = k
c:
	Fn2197(m, c)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c+8))) = base.F64_add(base.F64_mul(base.F64_convert_i32_s(S), float64(1e-09)), base.F64_convert_i64_s(Y))
	y = c
l:
	l = y
	goto b
h:
	v = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = v
	z = *(*int64)(unsafe.Add(a, uint32(e)+8))
	A = 1000000000
	B = base.I64_div_u_s(z, A)
	*(*int64)(unsafe.Add(a, uint32(i))) = B
	X = z - B*A
	*(*uint32)(unsafe.Add(a, uint32(i)+8)) = uint32(X)
	w = v
	goto i
k:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		W = Fn4137(m)
		a = m.M
		y = W
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20182860
	x = *(*int32)(unsafe.Add(a, _consts[102]))
	if 1073741823 < x {
		c = g
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[102])) = x + 1
	c = g
	goto c
}
func Fn7915(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, f, b, i, j, k, q, r, c, s, t, u, d, v, e, w int32
	var l, x, n, g, o, h int32
	p = m.G0
	f = p - 16
	m.G0 = f
	if l1 == 0 {
		goto a
	}
	if l2 != 1 {
		goto a
	}
	if l3 == 0 {
		k = l1
		goto d
	}
a:
	b = 0
	i = 1
	j = Fn4244(m, l1, l2, b, l3, 20500860, i, i, b, b, f+12)
	a = m.M
	if j == b {
		h = b
		goto b
	}
	k = j
d:
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	r = m.G0
	c = r - 16
	m.G0 = c
	s = Fn1653(m, q, c+12)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if t == 0 {
		d = s
		goto e
	}
	u = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, u, 16791302)
	a = m.M
	d = -1
e:
	m.G0 = c + 16
	if d == -1 {
		goto f
	}
	if 266 < uint32(d) {
		g = 0
		goto c
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d<<3)+uint32(_consts[122]))))
	g = base.B2i32(v != 0)
c:
	if g != 0 {
		goto g
	}
	o = 20150632
h:
	h = o
b:
	m.G0 = f + 16
	return h
f:
	e = 0
	w = *(*int32)(unsafe.Add(a, _consts[0]))
	l = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if l == e {
		n = e
		goto i
	}
	x = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = x
i:
	if n != 0 {
		h = e
		goto b
	}
	g = e
	goto c
g:
	o = 20150616
	goto h
}
func Fn8008(m *base.Module, l0 int32) int32 {
	a := m.M
	var H, b, i, s, j, I, t, k, J, g, l, K, n, u, L, v int32
	var N, e, o, w, O, x, P, y, Q, c, z, R, S, A, T, U int32
	var B, V, W, C, X, d, D, Y, Z, E, aa, F, f, ab, ac, p int32
	var ad, q, h, ae, G, af, r int32
	_ = af
	H = m.G0
	b = H - 32
	m.G0 = b
	i = Fn4796(m)
	a = m.M
	if i != 0 {
		goto d
	}
	o = 0
e:
	if o == 0 {
		goto f
	}
	w = 0
	if o < w {
		r = w
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = 12
	P = *(*int32)(unsafe.Add(a, uint32(O+x)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = P
	y = b + 16
	Q = m.G0
	c = Q - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y
	z = c + x
	Fn2994(m, z)
	a = m.M
	R = Fn3065(m, z, 17038878, y)
	a = m.M
	if -1 < R {
		goto g
	}
	Fn2998(m, c+12)
	a = m.M
	A = 0
h:
	m.G0 = c + 48
	r = A
c:
	m.G0 = b + 32
	return r
f:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = 12
	V = *(*int32)(unsafe.Add(a, uint32(U+B)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+B)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if T == 1 {
		goto i
	}
	C = 16979925
j:
	X = m.G0
	d = X - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	D = d + 12
	Fn2994(m, D)
	a = m.M
	Y = Fn3065(m, D, C, b)
	a = m.M
	if -1 < Y {
		goto k
	}
	Fn2998(m, d+12)
	a = m.M
	E = 0
l:
	m.G0 = d + 48
	aa = Fn4125(m)
	a = m.M
	F = Fn4796(m)
	a = m.M
	if F == 0 {
		goto a
	}
	f = Fn1801(m, F, 20276392)
	a = m.M
	if f == 0 {
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab+87))))
	if ac&2 == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if p+-1 < 0 {
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(f+12)))
	q = p<<2 + ad + -4
	h = p
m:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if ae == l0 {
		goto n
	}
	G = h + -1
	if G < 1 {
		goto a
	}
	q = q + -4
	h = G
	goto m
d:
	s = Fn1801(m, i, 20276392)
	a = m.M
	if s != 0 {
		g = s
		goto o
	}
	j = -1
	I = Fn4117(m)
	a = m.M
	if I != 0 {
		e = j
		goto b
	}
	t = 0
	k = Fn1558(m, t)
	a = m.M
	if k == t {
		e = j
		goto b
	}
	J = Fn1804(m, i, 20276392, k)
	a = m.M
	if J < 0 {
		e = j
		goto b
	}
	g = k
o:
	l = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if l+-1 < 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(g+12)))
	n = l<<2 + K + -4
	u = l
q:
	L = *(*int32)(unsafe.Add(a, uint32(n)))
	if L == l0 {
		e = 1
		goto b
	}
	v = u + -1
	if 1 <= v {
		n = n + -4
		u = v
		goto q
	}
p:
	N = Fn1567(m, g, l0)
	a = m.M
	e = N >> 31
b:
	o = e
	goto e
g:
	S = Fn3011(m, c+12)
	a = m.M
	A = S
	goto h
i:
	C = 17037326
	goto j
k:
	Z = Fn3011(m, d+12)
	a = m.M
	E = Z
	goto l
r:
	r = E
	goto c
a:
	Fn4105(m, aa)
	a = m.M
	goto r
n:
	af = Fn1573(m, f, h+-1, h, 0)
	a = m.M
	goto a
}
func Fn8098(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, h, d, i, e, j, f, k, l, n, o, b int32
	c = -2
	if l0 == 0 {
		b = c
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if g == 0 {
		b = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if h == 0 {
		b = c
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		b = c
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if i != l0 {
		b = c
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if 31 < uint32(e+-16180) {
		b = c
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if j == 0 {
		goto d
	}
	if e == 16190 {
		goto b
	}
	b = c
a:
	return b
c:
	o = Fn8096(m, l0, l1+l2, l2)
	a = m.M
	if o == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16210
	return -4
b:
	f = 0
	k = Fn8072(m, f, f, f)
	a = m.M
	l = Fn8072(m, k, l1, l2)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if l != n {
		b = -3
		goto a
	}
	goto c
d:
	if e != 16190 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 1
	b = 0
	goto a
}
func Fn8103(m *base.Module, l0 int32) {
	a := m.M
	var b, c, d, i, j, e, k, l, f, g, n, o, p, q, h int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	if b != 16 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + d
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))))
	*(*uint8)(unsafe.Add(a, uint32(c+i))) = uint8(j)
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))))
	*(*uint8)(unsafe.Add(a, uint32(e+k))) = uint8(l)
	f = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(f)
	h = f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123]))) = h
c:
	return
a:
	if b < 8 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 1
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))))
	*(*uint8)(unsafe.Add(a, uint32(g+n))) = uint8(o)
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))))
	*(*uint16)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = uint16(p)
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	h = q + -8
	goto b
}
func Fn8115(m *base.Module, l0 int32, l1 int64, l2 int32, l3 int32) {
	a := m.M
	var da, ar, cK, f, db, g, dc, j, dd, de, b, cL, bs, as, l, cI int32
	var df, bN, o, bt, bO, dg, bu, p, bP, dh, bQ, q, bR, di, bS, r int32
	var bv, bT, dj, s, bw, bU, dk, t, bV, dl, u, bW, dm, v, bX, dn int32
	var w, bY, do, x, bZ, dp, y, b0, dq, at, b1, dr, au, b2, ds, z int32
	var b3, dt, d, cM, A, b4, du, cN, av, dv, b5, B, dw, b6, C, dx int32
	var b7, D, dy, E, dz, F, dA, G, dB, H, dC, I, dD, J, dE, K int32
	var dF, L, dG, N, dH, O, dI, P, dJ, bx, dK, by, dL, cO, bz, dM int32
	var b8, bA, dN, cP, aw, dO, b9, ax, dP, ay, dQ, az, dR, aA, dS, aB int32
	var dT, aC, dU, aD, dV, aE, dW, aF, dX, aG, dY, aH, dZ, aI, d0, aJ int32
	var d1, ca, aK, d2, cb, aL, d3, cc, aM, d4, cd, aN, d5, aO, d6, aP int32
	var d7, aQ, d8, aR, d9, aS, ea, aT, eb, aU, ec, aV, ed, aW, ee, bB int32
	var ef, ce, eg, cQ, cR, cS, cT, cU, cV, cf, cW, eh, cX, bC, cY, h int32
	var ei, i, ej, k, ek, el, c, cZ, bD, aX, n, cJ, em, cg, Q, bE int32
	var ch, en, bF, R, ci, eo, cj, S, ck, ep, cl, T, bG, cm, eq, U int32
	var bH, cn, er, V, co, es, W, cp, et, X, cq, eu, Y, cr, ev, Z int32
	var cs, ew, aa, ct, ex, aY, cu, ey, aZ, cv, ez, ab, cw, eA, e, c0 int32
	var ac, cx, eB, c1, a0, eC, cy, ad, eD, cz, ae, eE, cA, af, eF, ag int32
	var eG, ah, eH, ai, eI, aj, eJ, ak, eK, al, eL, am, eM, an, eN, ao int32
	var eO, ap, eP, aq, eQ, bI, eR, bJ, eS, c2, bK, eT, cB, bL, eU, c3 int32
	var a1, eV, cC, a2, eW, a3, eX, a4, eY, a5, eZ, a6, e0, a7, e1, a8 int32
	var e2, a9, e3, ba, e4, bb, e5, bc, e6, bd, e7, be, e8, cD, bf, e9 int32
	var cE, bg, fa, cF, bh, fb, cG, bi, fc, bj, fd, bk, fe, bl, ff, bm int32
	var fg, bn, fh, bo, fi, bp, fj, bq, fk, br, fl, bM, fm, cH, fn, c4 int32
	var c5, c6, c7, c8 int32
	var c9 int64
	da = m.G0
	ar = da - 128
	m.G0 = ar
	cK = int32(uint32(l3) >> 6)
	if cK == 0 {
	} else {
		f = l0 + 12
		db = *(*int32)(unsafe.Add(a, uint32(f)))
		g = l0 + 8
		dc = *(*int32)(unsafe.Add(a, uint32(g)))
		j = l0 + 4
		dd = *(*int32)(unsafe.Add(a, uint32(j)))
		de = *(*int32)(unsafe.Add(a, uint32(l0)))
		b = l2
		cL = cK
		bs = db
		as = dc
		l = dd
		cI = de
		for {
			df = *(*int32)(unsafe.Add(a, uint32(b)))
			bN = 7
			o = base.I32_rotl(cI+df+((as^bs)&l^bs)+-680876936, bN) + l
			*(*int32)(unsafe.Add(a, uint32(l0))) = o
			bt = 4
			bO = b + bt
			dg = *(*int32)(unsafe.Add(a, uint32(bO)))
			bu = 12
			p = base.I32_rotl(bs+dg+((l^as)&o^as)+-389564586, bu) + o
			*(*int32)(unsafe.Add(a, uint32(f))) = p
			bP = b + 8
			dh = *(*int32)(unsafe.Add(a, uint32(bP)))
			bQ = 17
			q = base.I32_rotl(as+dh+((o^l)&p^l)+606105819, bQ) + p
			*(*int32)(unsafe.Add(a, uint32(g))) = q
			bR = b + bu
			di = *(*int32)(unsafe.Add(a, uint32(bR)))
			bS = 22
			r = base.I32_rotl(l+di+((p^o)&q^o)+-1044525330, bS) + q
			*(*int32)(unsafe.Add(a, uint32(j))) = r
			bv = 16
			bT = b + bv
			dj = *(*int32)(unsafe.Add(a, uint32(bT)))
			s = base.I32_rotl(o+dj+((q^p)&r^p)+-176418897, bN) + r
			*(*int32)(unsafe.Add(a, uint32(l0))) = s
			bw = 20
			bU = b + bw
			dk = *(*int32)(unsafe.Add(a, uint32(bU)))
			t = base.I32_rotl(p+dk+((r^q)&s^q)+1200080426, bu) + s
			*(*int32)(unsafe.Add(a, uint32(f))) = t
			bV = b + 24
			dl = *(*int32)(unsafe.Add(a, uint32(bV)))
			u = base.I32_rotl(dl+q+((s^r)&t^r)+-1473231341, bQ) + t
			*(*int32)(unsafe.Add(a, uint32(g))) = u
			bW = b + 28
			dm = *(*int32)(unsafe.Add(a, uint32(bW)))
			v = base.I32_rotl(dm+r+((t^s)&u^s)+-45705983, bS) + u
			*(*int32)(unsafe.Add(a, uint32(j))) = v
			bX = b + 32
			dn = *(*int32)(unsafe.Add(a, uint32(bX)))
			w = base.I32_rotl(dn+s+((u^t)&v^t)+1770035416, bN) + v
			*(*int32)(unsafe.Add(a, uint32(l0))) = w
			bY = b + 36
			do = *(*int32)(unsafe.Add(a, uint32(bY)))
			x = base.I32_rotl(do+t+((v^u)&w^u)+-1958414417, bu) + w
			*(*int32)(unsafe.Add(a, uint32(f))) = x
			bZ = b + 40
			dp = *(*int32)(unsafe.Add(a, uint32(bZ)))
			y = base.I32_rotl(dp+u+((w^v)&x^v)+-42063, bQ) + x
			*(*int32)(unsafe.Add(a, uint32(g))) = y
			b0 = b + 44
			dq = *(*int32)(unsafe.Add(a, uint32(b0)))
			at = base.I32_rotl(dq+v+((x^w)&y^w)+-1990404162, bS) + y
			*(*int32)(unsafe.Add(a, uint32(j))) = at
			b1 = b + 48
			dr = *(*int32)(unsafe.Add(a, uint32(b1)))
			au = base.I32_rotl(dr+w+((y^x)&at^x)+1804603682, bN) + at
			*(*int32)(unsafe.Add(a, uint32(l0))) = au
			b2 = b + 52
			ds = *(*int32)(unsafe.Add(a, uint32(b2)))
			z = base.I32_rotl(ds+x+((at^y)&au^y)+-40341101, bu) + au
			*(*int32)(unsafe.Add(a, uint32(f))) = z
			b3 = b + 56
			dt = *(*int32)(unsafe.Add(a, uint32(b3)))
			d = -1
			cM = z ^ d
			A = base.I32_rotl(dt+y+(z&au|at&cM)+-1502002290, bQ) + z
			*(*int32)(unsafe.Add(a, uint32(g))) = A
			b4 = b + 60
			du = *(*int32)(unsafe.Add(a, uint32(b4)))
			cN = A ^ d
			av = base.I32_rotl(du+at+(A&z|au&cN)+1236535329, bS) + A
			*(*int32)(unsafe.Add(a, uint32(j))) = av
			dv = *(*int32)(unsafe.Add(a, uint32(bO)))
			b5 = 5
			B = base.I32_rotl(dv+au+(av&z|A&cM)+-165796510, b5) + av
			*(*int32)(unsafe.Add(a, uint32(l0))) = B
			dw = *(*int32)(unsafe.Add(a, uint32(bV)))
			b6 = 9
			C = base.I32_rotl(dw+z+(B&A|av&cN)+-1069501632, b6) + B
			*(*int32)(unsafe.Add(a, uint32(f))) = C
			dx = *(*int32)(unsafe.Add(a, uint32(b0)))
			b7 = 14
			D = base.I32_rotl(dx+A+((C^B)&av^B)+643717713, b7) + C
			*(*int32)(unsafe.Add(a, uint32(g))) = D
			dy = *(*int32)(unsafe.Add(a, uint32(b)))
			E = base.I32_rotl(dy+av+((D^C)&B^C)+-373897302, bw) + D
			*(*int32)(unsafe.Add(a, uint32(j))) = E
			dz = *(*int32)(unsafe.Add(a, uint32(bU)))
			F = base.I32_rotl(dz+B+((E^D)&C^D)+-701558691, b5) + E
			*(*int32)(unsafe.Add(a, uint32(l0))) = F
			dA = *(*int32)(unsafe.Add(a, uint32(bZ)))
			G = base.I32_rotl(dA+C+((F^E)&D^E)+38016083, b6) + F
			*(*int32)(unsafe.Add(a, uint32(f))) = G
			dB = *(*int32)(unsafe.Add(a, uint32(b4)))
			H = base.I32_rotl(dB+D+((G^F)&E^F)+-660478335, b7) + G
			*(*int32)(unsafe.Add(a, uint32(g))) = H
			dC = *(*int32)(unsafe.Add(a, uint32(bT)))
			I = base.I32_rotl(dC+E+((H^G)&F^G)+-405537848, bw) + H
			*(*int32)(unsafe.Add(a, uint32(j))) = I
			dD = *(*int32)(unsafe.Add(a, uint32(bY)))
			J = base.I32_rotl(dD+F+((I^H)&G^H)+568446438, b5) + I
			*(*int32)(unsafe.Add(a, uint32(l0))) = J
			dE = *(*int32)(unsafe.Add(a, uint32(b3)))
			K = base.I32_rotl(dE+G+((J^I)&H^I)+-1019803690, b6) + J
			*(*int32)(unsafe.Add(a, uint32(f))) = K
			dF = *(*int32)(unsafe.Add(a, uint32(bR)))
			L = base.I32_rotl(dF+H+((K^J)&I^J)+-187363961, b7) + K
			*(*int32)(unsafe.Add(a, uint32(g))) = L
			dG = *(*int32)(unsafe.Add(a, uint32(bX)))
			N = base.I32_rotl(dG+I+((L^K)&J^K)+1163531501, bw) + L
			*(*int32)(unsafe.Add(a, uint32(j))) = N
			dH = *(*int32)(unsafe.Add(a, uint32(b2)))
			O = base.I32_rotl(dH+J+((N^L)&K^L)+-1444681467, b5) + N
			*(*int32)(unsafe.Add(a, uint32(l0))) = O
			dI = *(*int32)(unsafe.Add(a, uint32(bP)))
			P = base.I32_rotl(dI+K+((O^N)&L^N)+-51403784, b6) + O
			*(*int32)(unsafe.Add(a, uint32(f))) = P
			dJ = *(*int32)(unsafe.Add(a, uint32(bW)))
			bx = base.I32_rotl(dJ+L+((P^O)&N^O)+1735328473, b7) + P
			*(*int32)(unsafe.Add(a, uint32(g))) = bx
			dK = *(*int32)(unsafe.Add(a, uint32(b1)))
			by = base.I32_rotl(dK+N+((bx^P)&O^P)+-1926607734, bw) + bx
			*(*int32)(unsafe.Add(a, uint32(j))) = by
			dL = *(*int32)(unsafe.Add(a, uint32(bU)))
			cO = by ^ bx
			bz = base.I32_rotl(dL+O+(cO^P)+-378558, bt) + by
			*(*int32)(unsafe.Add(a, uint32(l0))) = bz
			dM = *(*int32)(unsafe.Add(a, uint32(bX)))
			b8 = 11
			bA = base.I32_rotl(dM+P+(bz^cO)+-2022574463, b8) + bz
			*(*int32)(unsafe.Add(a, uint32(f))) = bA
			dN = *(*int32)(unsafe.Add(a, uint32(b0)))
			cP = bA ^ bz
			aw = base.I32_rotl(dN+bx+(cP^by)+1839030562, bv) + bA
			*(*int32)(unsafe.Add(a, uint32(g))) = aw
			dO = *(*int32)(unsafe.Add(a, uint32(b3)))
			b9 = 23
			ax = base.I32_rotl(dO+by+(cP^aw)+-35309556, b9) + aw
			*(*int32)(unsafe.Add(a, uint32(j))) = ax
			dP = *(*int32)(unsafe.Add(a, uint32(bO)))
			ay = base.I32_rotl(dP+bz+(aw^bA^ax)+-1530992060, bt) + ax
			*(*int32)(unsafe.Add(a, uint32(l0))) = ay
			dQ = *(*int32)(unsafe.Add(a, uint32(bT)))
			az = base.I32_rotl(dQ+bA+(ax^aw^ay)+1272893353, b8) + ay
			*(*int32)(unsafe.Add(a, uint32(f))) = az
			dR = *(*int32)(unsafe.Add(a, uint32(bW)))
			aA = base.I32_rotl(dR+aw+(ay^ax^az)+-155497632, bv) + az
			*(*int32)(unsafe.Add(a, uint32(g))) = aA
			dS = *(*int32)(unsafe.Add(a, uint32(bZ)))
			aB = base.I32_rotl(dS+ax+(az^ay^aA)+-1094730640, b9) + aA
			*(*int32)(unsafe.Add(a, uint32(j))) = aB
			dT = *(*int32)(unsafe.Add(a, uint32(b2)))
			aC = base.I32_rotl(dT+ay+(aA^az^aB)+681279174, bt) + aB
			*(*int32)(unsafe.Add(a, uint32(l0))) = aC
			dU = *(*int32)(unsafe.Add(a, uint32(b)))
			aD = base.I32_rotl(dU+az+(aB^aA^aC)+-358537222, b8) + aC
			*(*int32)(unsafe.Add(a, uint32(f))) = aD
			dV = *(*int32)(unsafe.Add(a, uint32(bR)))
			aE = base.I32_rotl(dV+aA+(aC^aB^aD)+-722521979, bv) + aD
			*(*int32)(unsafe.Add(a, uint32(g))) = aE
			dW = *(*int32)(unsafe.Add(a, uint32(bV)))
			aF = base.I32_rotl(dW+aB+(aD^aC^aE)+76029189, b9) + aE
			*(*int32)(unsafe.Add(a, uint32(j))) = aF
			dX = *(*int32)(unsafe.Add(a, uint32(bY)))
			aG = base.I32_rotl(dX+aC+(aE^aD^aF)+-640364487, bt) + aF
			*(*int32)(unsafe.Add(a, uint32(l0))) = aG
			dY = *(*int32)(unsafe.Add(a, uint32(b1)))
			aH = base.I32_rotl(dY+aD+(aF^aE^aG)+-421815835, b8) + aG
			*(*int32)(unsafe.Add(a, uint32(f))) = aH
			dZ = *(*int32)(unsafe.Add(a, uint32(b4)))
			aI = base.I32_rotl(dZ+aE+(aG^aF^aH)+530742520, bv) + aH
			*(*int32)(unsafe.Add(a, uint32(g))) = aI
			d0 = *(*int32)(unsafe.Add(a, uint32(bP)))
			aJ = base.I32_rotl(d0+aF+(aH^aG^aI)+-995338651, b9) + aI
			*(*int32)(unsafe.Add(a, uint32(j))) = aJ
			d1 = *(*int32)(unsafe.Add(a, uint32(b)))
			ca = 6
			aK = base.I32_rotl(d1+aG+(aJ|(aH^d)^aI)+-198630844, ca) + aJ
			*(*int32)(unsafe.Add(a, uint32(l0))) = aK
			d2 = *(*int32)(unsafe.Add(a, uint32(bW)))
			cb = 10
			aL = base.I32_rotl(d2+aH+(aK|(aI^d)^aJ)+1126891415, cb) + aK
			*(*int32)(unsafe.Add(a, uint32(f))) = aL
			d3 = *(*int32)(unsafe.Add(a, uint32(b3)))
			cc = 15
			aM = base.I32_rotl(d3+aI+(aL|(aJ^d)^aK)+-1416354905, cc) + aL
			*(*int32)(unsafe.Add(a, uint32(g))) = aM
			d4 = *(*int32)(unsafe.Add(a, uint32(bU)))
			cd = 21
			aN = base.I32_rotl(d4+aJ+(aM|(aK^d)^aL)+-57434055, cd) + aM
			*(*int32)(unsafe.Add(a, uint32(j))) = aN
			d5 = *(*int32)(unsafe.Add(a, uint32(b1)))
			aO = base.I32_rotl(d5+aK+(aN|(aL^d)^aM)+1700485571, ca) + aN
			*(*int32)(unsafe.Add(a, uint32(l0))) = aO
			d6 = *(*int32)(unsafe.Add(a, uint32(bR)))
			aP = base.I32_rotl(d6+aL+(aO|(aM^d)^aN)+-1894986606, cb) + aO
			*(*int32)(unsafe.Add(a, uint32(f))) = aP
			d7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
			aQ = base.I32_rotl(d7+aM+(aP|(aN^d)^aO)+-1051523, cc) + aP
			*(*int32)(unsafe.Add(a, uint32(g))) = aQ
			d8 = *(*int32)(unsafe.Add(a, uint32(bO)))
			aR = base.I32_rotl(d8+aN+(aQ|(aO^d)^aP)+-2054922799, cd) + aQ
			*(*int32)(unsafe.Add(a, uint32(j))) = aR
			d9 = *(*int32)(unsafe.Add(a, uint32(bX)))
			aS = base.I32_rotl(d9+aO+(aR|(aP^d)^aQ)+1873313359, ca) + aR
			*(*int32)(unsafe.Add(a, uint32(l0))) = aS
			ea = *(*int32)(unsafe.Add(a, uint32(b4)))
			aT = base.I32_rotl(ea+aP+(aS|(aQ^d)^aR)+-30611744, cb) + aS
			*(*int32)(unsafe.Add(a, uint32(f))) = aT
			eb = *(*int32)(unsafe.Add(a, uint32(bV)))
			aU = base.I32_rotl(eb+aQ+(aT|(aR^d)^aS)+-1560198380, cc) + aT
			*(*int32)(unsafe.Add(a, uint32(g))) = aU
			ec = *(*int32)(unsafe.Add(a, uint32(b2)))
			aV = base.I32_rotl(ec+aR+(aU|(aS^d)^aT)+1309151649, cd) + aU
			*(*int32)(unsafe.Add(a, uint32(j))) = aV
			ed = *(*int32)(unsafe.Add(a, uint32(bT)))
			aW = base.I32_rotl(ed+aS+(aV|(aT^d)^aU)+-145523070, ca) + aV
			*(*int32)(unsafe.Add(a, uint32(l0))) = aW
			ee = *(*int32)(unsafe.Add(a, uint32(b0)))
			bB = base.I32_rotl(ee+aT+(aW|(aU^d)^aV)+-1120210379, cb) + aW
			*(*int32)(unsafe.Add(a, uint32(f))) = bB
			ef = *(*int32)(unsafe.Add(a, uint32(bP)))
			ce = base.I32_rotl(ef+aU+(bB|(aV^d)^aW)+718787259, cc) + bB
			*(*int32)(unsafe.Add(a, uint32(g))) = ce
			eg = *(*int32)(unsafe.Add(a, uint32(bY)))
			cQ = bB + bs
			*(*int32)(unsafe.Add(a, uint32(f))) = cQ
			cR = ce + as
			*(*int32)(unsafe.Add(a, uint32(g))) = cR
			cS = aW + cI
			*(*int32)(unsafe.Add(a, uint32(l0))) = cS
			cT = ce + l + base.I32_rotl(eg+aV+(ce|(aW^d)^bB)+-343485551, cd)
			*(*int32)(unsafe.Add(a, uint32(j))) = cT
			cU = cL + d
			if cU != 0 {
				b = b + 64
				cL = cU
				bs = cQ
				as = cR
				l = cT
				cI = cS
				continue
			}
			break
			break
		}
	}
	cV = 0
	base.MemoryFill(m, ar, cV, int32(128))
	cf = l3 & 63
	if cf == cV {
	} else {
		base.MemoryCopy(m, ar, l2+l3&-64, cf)
	}
	cW = ar + cf
	eh = 128
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(eh)
	cX = cW + 1
	c9 = l1 + base.I64_extend_i32_u(l3)
	bC = (55 - base.I32_wrap_i64(c9)) & 63
	if bC == 0 {
	} else {
		if bC == 0 {
		} else {
			base.MemoryFill(m, cX, int32(0), bC)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(cX+bC))) = c9 << 3
	cY = int32(uint32(cf+bC+9) >> 6)
	if cY == 0 {
	} else {
		h = l0 + 12
		ei = *(*int32)(unsafe.Add(a, uint32(h)))
		i = l0 + 8
		ej = *(*int32)(unsafe.Add(a, uint32(i)))
		k = l0 + 4
		ek = *(*int32)(unsafe.Add(a, uint32(k)))
		el = *(*int32)(unsafe.Add(a, uint32(l0)))
		c = ar
		cZ = cY
		bD = ei
		aX = ej
		n = ek
		cJ = el
		for {
			em = *(*int32)(unsafe.Add(a, uint32(c)))
			cg = 7
			Q = base.I32_rotl(cJ+em+((aX^bD)&n^bD)+-680876936, cg) + n
			*(*int32)(unsafe.Add(a, uint32(l0))) = Q
			bE = 4
			ch = c + bE
			en = *(*int32)(unsafe.Add(a, uint32(ch)))
			bF = 12
			R = base.I32_rotl(bD+en+((n^aX)&Q^aX)+-389564586, bF) + Q
			*(*int32)(unsafe.Add(a, uint32(h))) = R
			ci = c + 8
			eo = *(*int32)(unsafe.Add(a, uint32(ci)))
			cj = 17
			S = base.I32_rotl(aX+eo+((Q^n)&R^n)+606105819, cj) + R
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			ck = c + bF
			ep = *(*int32)(unsafe.Add(a, uint32(ck)))
			cl = 22
			T = base.I32_rotl(n+ep+((R^Q)&S^Q)+-1044525330, cl) + S
			*(*int32)(unsafe.Add(a, uint32(k))) = T
			bG = 16
			cm = c + bG
			eq = *(*int32)(unsafe.Add(a, uint32(cm)))
			U = base.I32_rotl(Q+eq+((S^R)&T^R)+-176418897, cg) + T
			*(*int32)(unsafe.Add(a, uint32(l0))) = U
			bH = 20
			cn = c + bH
			er = *(*int32)(unsafe.Add(a, uint32(cn)))
			V = base.I32_rotl(R+er+((T^S)&U^S)+1200080426, bF) + U
			*(*int32)(unsafe.Add(a, uint32(h))) = V
			co = c + 24
			es = *(*int32)(unsafe.Add(a, uint32(co)))
			W = base.I32_rotl(es+S+((U^T)&V^T)+-1473231341, cj) + V
			*(*int32)(unsafe.Add(a, uint32(i))) = W
			cp = c + 28
			et = *(*int32)(unsafe.Add(a, uint32(cp)))
			X = base.I32_rotl(et+T+((V^U)&W^U)+-45705983, cl) + W
			*(*int32)(unsafe.Add(a, uint32(k))) = X
			cq = c + 32
			eu = *(*int32)(unsafe.Add(a, uint32(cq)))
			Y = base.I32_rotl(eu+U+((W^V)&X^V)+1770035416, cg) + X
			*(*int32)(unsafe.Add(a, uint32(l0))) = Y
			cr = c + 36
			ev = *(*int32)(unsafe.Add(a, uint32(cr)))
			Z = base.I32_rotl(ev+V+((X^W)&Y^W)+-1958414417, bF) + Y
			*(*int32)(unsafe.Add(a, uint32(h))) = Z
			cs = c + 40
			ew = *(*int32)(unsafe.Add(a, uint32(cs)))
			aa = base.I32_rotl(ew+W+((Y^X)&Z^X)+-42063, cj) + Z
			*(*int32)(unsafe.Add(a, uint32(i))) = aa
			ct = c + 44
			ex = *(*int32)(unsafe.Add(a, uint32(ct)))
			aY = base.I32_rotl(ex+X+((Z^Y)&aa^Y)+-1990404162, cl) + aa
			*(*int32)(unsafe.Add(a, uint32(k))) = aY
			cu = c + 48
			ey = *(*int32)(unsafe.Add(a, uint32(cu)))
			aZ = base.I32_rotl(ey+Y+((aa^Z)&aY^Z)+1804603682, cg) + aY
			*(*int32)(unsafe.Add(a, uint32(l0))) = aZ
			cv = c + 52
			ez = *(*int32)(unsafe.Add(a, uint32(cv)))
			ab = base.I32_rotl(ez+Z+((aY^aa)&aZ^aa)+-40341101, bF) + aZ
			*(*int32)(unsafe.Add(a, uint32(h))) = ab
			cw = c + 56
			eA = *(*int32)(unsafe.Add(a, uint32(cw)))
			e = -1
			c0 = ab ^ e
			ac = base.I32_rotl(eA+aa+(ab&aZ|aY&c0)+-1502002290, cj) + ab
			*(*int32)(unsafe.Add(a, uint32(i))) = ac
			cx = c + 60
			eB = *(*int32)(unsafe.Add(a, uint32(cx)))
			c1 = ac ^ e
			a0 = base.I32_rotl(eB+aY+(ac&ab|aZ&c1)+1236535329, cl) + ac
			*(*int32)(unsafe.Add(a, uint32(k))) = a0
			eC = *(*int32)(unsafe.Add(a, uint32(ch)))
			cy = 5
			ad = base.I32_rotl(eC+aZ+(a0&ab|ac&c0)+-165796510, cy) + a0
			*(*int32)(unsafe.Add(a, uint32(l0))) = ad
			eD = *(*int32)(unsafe.Add(a, uint32(co)))
			cz = 9
			ae = base.I32_rotl(eD+ab+(ad&ac|a0&c1)+-1069501632, cz) + ad
			*(*int32)(unsafe.Add(a, uint32(h))) = ae
			eE = *(*int32)(unsafe.Add(a, uint32(ct)))
			cA = 14
			af = base.I32_rotl(eE+ac+((ae^ad)&a0^ad)+643717713, cA) + ae
			*(*int32)(unsafe.Add(a, uint32(i))) = af
			eF = *(*int32)(unsafe.Add(a, uint32(c)))
			ag = base.I32_rotl(eF+a0+((af^ae)&ad^ae)+-373897302, bH) + af
			*(*int32)(unsafe.Add(a, uint32(k))) = ag
			eG = *(*int32)(unsafe.Add(a, uint32(cn)))
			ah = base.I32_rotl(eG+ad+((ag^af)&ae^af)+-701558691, cy) + ag
			*(*int32)(unsafe.Add(a, uint32(l0))) = ah
			eH = *(*int32)(unsafe.Add(a, uint32(cs)))
			ai = base.I32_rotl(eH+ae+((ah^ag)&af^ag)+38016083, cz) + ah
			*(*int32)(unsafe.Add(a, uint32(h))) = ai
			eI = *(*int32)(unsafe.Add(a, uint32(cx)))
			aj = base.I32_rotl(eI+af+((ai^ah)&ag^ah)+-660478335, cA) + ai
			*(*int32)(unsafe.Add(a, uint32(i))) = aj
			eJ = *(*int32)(unsafe.Add(a, uint32(cm)))
			ak = base.I32_rotl(eJ+ag+((aj^ai)&ah^ai)+-405537848, bH) + aj
			*(*int32)(unsafe.Add(a, uint32(k))) = ak
			eK = *(*int32)(unsafe.Add(a, uint32(cr)))
			al = base.I32_rotl(eK+ah+((ak^aj)&ai^aj)+568446438, cy) + ak
			*(*int32)(unsafe.Add(a, uint32(l0))) = al
			eL = *(*int32)(unsafe.Add(a, uint32(cw)))
			am = base.I32_rotl(eL+ai+((al^ak)&aj^ak)+-1019803690, cz) + al
			*(*int32)(unsafe.Add(a, uint32(h))) = am
			eM = *(*int32)(unsafe.Add(a, uint32(ck)))
			an = base.I32_rotl(eM+aj+((am^al)&ak^al)+-187363961, cA) + am
			*(*int32)(unsafe.Add(a, uint32(i))) = an
			eN = *(*int32)(unsafe.Add(a, uint32(cq)))
			ao = base.I32_rotl(eN+ak+((an^am)&al^am)+1163531501, bH) + an
			*(*int32)(unsafe.Add(a, uint32(k))) = ao
			eO = *(*int32)(unsafe.Add(a, uint32(cv)))
			ap = base.I32_rotl(eO+al+((ao^an)&am^an)+-1444681467, cy) + ao
			*(*int32)(unsafe.Add(a, uint32(l0))) = ap
			eP = *(*int32)(unsafe.Add(a, uint32(ci)))
			aq = base.I32_rotl(eP+am+((ap^ao)&an^ao)+-51403784, cz) + ap
			*(*int32)(unsafe.Add(a, uint32(h))) = aq
			eQ = *(*int32)(unsafe.Add(a, uint32(cp)))
			bI = base.I32_rotl(eQ+an+((aq^ap)&ao^ap)+1735328473, cA) + aq
			*(*int32)(unsafe.Add(a, uint32(i))) = bI
			eR = *(*int32)(unsafe.Add(a, uint32(cu)))
			bJ = base.I32_rotl(eR+ao+((bI^aq)&ap^aq)+-1926607734, bH) + bI
			*(*int32)(unsafe.Add(a, uint32(k))) = bJ
			eS = *(*int32)(unsafe.Add(a, uint32(cn)))
			c2 = bJ ^ bI
			bK = base.I32_rotl(eS+ap+(c2^aq)+-378558, bE) + bJ
			*(*int32)(unsafe.Add(a, uint32(l0))) = bK
			eT = *(*int32)(unsafe.Add(a, uint32(cq)))
			cB = 11
			bL = base.I32_rotl(eT+aq+(bK^c2)+-2022574463, cB) + bK
			*(*int32)(unsafe.Add(a, uint32(h))) = bL
			eU = *(*int32)(unsafe.Add(a, uint32(ct)))
			c3 = bL ^ bK
			a1 = base.I32_rotl(eU+bI+(c3^bJ)+1839030562, bG) + bL
			*(*int32)(unsafe.Add(a, uint32(i))) = a1
			eV = *(*int32)(unsafe.Add(a, uint32(cw)))
			cC = 23
			a2 = base.I32_rotl(eV+bJ+(c3^a1)+-35309556, cC) + a1
			*(*int32)(unsafe.Add(a, uint32(k))) = a2
			eW = *(*int32)(unsafe.Add(a, uint32(ch)))
			a3 = base.I32_rotl(eW+bK+(a1^bL^a2)+-1530992060, bE) + a2
			*(*int32)(unsafe.Add(a, uint32(l0))) = a3
			eX = *(*int32)(unsafe.Add(a, uint32(cm)))
			a4 = base.I32_rotl(eX+bL+(a2^a1^a3)+1272893353, cB) + a3
			*(*int32)(unsafe.Add(a, uint32(h))) = a4
			eY = *(*int32)(unsafe.Add(a, uint32(cp)))
			a5 = base.I32_rotl(eY+a1+(a3^a2^a4)+-155497632, bG) + a4
			*(*int32)(unsafe.Add(a, uint32(i))) = a5
			eZ = *(*int32)(unsafe.Add(a, uint32(cs)))
			a6 = base.I32_rotl(eZ+a2+(a4^a3^a5)+-1094730640, cC) + a5
			*(*int32)(unsafe.Add(a, uint32(k))) = a6
			e0 = *(*int32)(unsafe.Add(a, uint32(cv)))
			a7 = base.I32_rotl(e0+a3+(a5^a4^a6)+681279174, bE) + a6
			*(*int32)(unsafe.Add(a, uint32(l0))) = a7
			e1 = *(*int32)(unsafe.Add(a, uint32(c)))
			a8 = base.I32_rotl(e1+a4+(a6^a5^a7)+-358537222, cB) + a7
			*(*int32)(unsafe.Add(a, uint32(h))) = a8
			e2 = *(*int32)(unsafe.Add(a, uint32(ck)))
			a9 = base.I32_rotl(e2+a5+(a7^a6^a8)+-722521979, bG) + a8
			*(*int32)(unsafe.Add(a, uint32(i))) = a9
			e3 = *(*int32)(unsafe.Add(a, uint32(co)))
			ba = base.I32_rotl(e3+a6+(a8^a7^a9)+76029189, cC) + a9
			*(*int32)(unsafe.Add(a, uint32(k))) = ba
			e4 = *(*int32)(unsafe.Add(a, uint32(cr)))
			bb = base.I32_rotl(e4+a7+(a9^a8^ba)+-640364487, bE) + ba
			*(*int32)(unsafe.Add(a, uint32(l0))) = bb
			e5 = *(*int32)(unsafe.Add(a, uint32(cu)))
			bc = base.I32_rotl(e5+a8+(ba^a9^bb)+-421815835, cB) + bb
			*(*int32)(unsafe.Add(a, uint32(h))) = bc
			e6 = *(*int32)(unsafe.Add(a, uint32(cx)))
			bd = base.I32_rotl(e6+a9+(bb^ba^bc)+530742520, bG) + bc
			*(*int32)(unsafe.Add(a, uint32(i))) = bd
			e7 = *(*int32)(unsafe.Add(a, uint32(ci)))
			be = base.I32_rotl(e7+ba+(bc^bb^bd)+-995338651, cC) + bd
			*(*int32)(unsafe.Add(a, uint32(k))) = be
			e8 = *(*int32)(unsafe.Add(a, uint32(c)))
			cD = 6
			bf = base.I32_rotl(e8+bb+(be|(bc^e)^bd)+-198630844, cD) + be
			*(*int32)(unsafe.Add(a, uint32(l0))) = bf
			e9 = *(*int32)(unsafe.Add(a, uint32(cp)))
			cE = 10
			bg = base.I32_rotl(e9+bc+(bf|(bd^e)^be)+1126891415, cE) + bf
			*(*int32)(unsafe.Add(a, uint32(h))) = bg
			fa = *(*int32)(unsafe.Add(a, uint32(cw)))
			cF = 15
			bh = base.I32_rotl(fa+bd+(bg|(be^e)^bf)+-1416354905, cF) + bg
			*(*int32)(unsafe.Add(a, uint32(i))) = bh
			fb = *(*int32)(unsafe.Add(a, uint32(cn)))
			cG = 21
			bi = base.I32_rotl(fb+be+(bh|(bf^e)^bg)+-57434055, cG) + bh
			*(*int32)(unsafe.Add(a, uint32(k))) = bi
			fc = *(*int32)(unsafe.Add(a, uint32(cu)))
			bj = base.I32_rotl(fc+bf+(bi|(bg^e)^bh)+1700485571, cD) + bi
			*(*int32)(unsafe.Add(a, uint32(l0))) = bj
			fd = *(*int32)(unsafe.Add(a, uint32(ck)))
			bk = base.I32_rotl(fd+bg+(bj|(bh^e)^bi)+-1894986606, cE) + bj
			*(*int32)(unsafe.Add(a, uint32(h))) = bk
			fe = *(*int32)(unsafe.Add(a, uint32(cs)))
			bl = base.I32_rotl(fe+bh+(bk|(bi^e)^bj)+-1051523, cF) + bk
			*(*int32)(unsafe.Add(a, uint32(i))) = bl
			ff = *(*int32)(unsafe.Add(a, uint32(ch)))
			bm = base.I32_rotl(ff+bi+(bl|(bj^e)^bk)+-2054922799, cG) + bl
			*(*int32)(unsafe.Add(a, uint32(k))) = bm
			fg = *(*int32)(unsafe.Add(a, uint32(cq)))
			bn = base.I32_rotl(fg+bj+(bm|(bk^e)^bl)+1873313359, cD) + bm
			*(*int32)(unsafe.Add(a, uint32(l0))) = bn
			fh = *(*int32)(unsafe.Add(a, uint32(cx)))
			bo = base.I32_rotl(fh+bk+(bn|(bl^e)^bm)+-30611744, cE) + bn
			*(*int32)(unsafe.Add(a, uint32(h))) = bo
			fi = *(*int32)(unsafe.Add(a, uint32(co)))
			bp = base.I32_rotl(fi+bl+(bo|(bm^e)^bn)+-1560198380, cF) + bo
			*(*int32)(unsafe.Add(a, uint32(i))) = bp
			fj = *(*int32)(unsafe.Add(a, uint32(cv)))
			bq = base.I32_rotl(fj+bm+(bp|(bn^e)^bo)+1309151649, cG) + bp
			*(*int32)(unsafe.Add(a, uint32(k))) = bq
			fk = *(*int32)(unsafe.Add(a, uint32(cm)))
			br = base.I32_rotl(fk+bn+(bq|(bo^e)^bp)+-145523070, cD) + bq
			*(*int32)(unsafe.Add(a, uint32(l0))) = br
			fl = *(*int32)(unsafe.Add(a, uint32(ct)))
			bM = base.I32_rotl(fl+bo+(br|(bp^e)^bq)+-1120210379, cE) + br
			*(*int32)(unsafe.Add(a, uint32(h))) = bM
			fm = *(*int32)(unsafe.Add(a, uint32(ci)))
			cH = base.I32_rotl(fm+bp+(bM|(bq^e)^br)+718787259, cF) + bM
			*(*int32)(unsafe.Add(a, uint32(i))) = cH
			fn = *(*int32)(unsafe.Add(a, uint32(cr)))
			c4 = bM + bD
			*(*int32)(unsafe.Add(a, uint32(h))) = c4
			c5 = cH + aX
			*(*int32)(unsafe.Add(a, uint32(i))) = c5
			c6 = br + cJ
			*(*int32)(unsafe.Add(a, uint32(l0))) = c6
			c7 = cH + n + base.I32_rotl(fn+bq+(cH|(br^e)^bM)+-343485551, cG)
			*(*int32)(unsafe.Add(a, uint32(k))) = c7
			c8 = cZ + e
			if c8 != 0 {
				c = c + 64
				cZ = c8
				bD = c4
				aX = c5
				n = c7
				cJ = c6
				continue
			}
			break
			break
		}
	}
	m.G0 = ar + 128
	return
}
func Fn8188(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d int64
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1541459225
	b = 2270897968188319884
	*(*int64)(unsafe.Add(a, uint32(l0+52))) = b
	c = 5840696474933916986
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = c
	d = 4354685563809803909
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = d
	*(*int64)(unsafe.Add(a, uint32(l0+28))) = 7640891574408236313
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = c
	*(*int64)(unsafe.Add(a, uint32(l0+4))) = d
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1<<8&65280 | l2&255 ^ 1795745383
	return
}
func Fn8214(m *base.Module, l0 int32, l1 int64) {
	a := m.M
	var l, b, d, h, c, n, e, o, p, q, f, i, g, j, r, s int32
	var k int32
	l = m.G0
	b = l - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	d = base.I32_wrap_i64(l1)
	if d == 0 {
		goto a
	}
	h = d & 3
	if uint32(d) < 4 {
		i = 0
		goto b
	}
	c = 0
c:
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(n+c))) = uint8(e)
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(o+c+1))) = uint8(e)
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(p+c+2))) = uint8(e)
	q = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*uint8)(unsafe.Add(a, uint32(q+c+3))) = uint8(e)
	f = c + 4
	if d&-4 != f {
		c = f
		goto c
	}
	if h == 0 {
		goto a
	}
	i = f
b:
	g = i
	j = h
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(r+g))) = uint8(s)
	k = j + -1
	if k != 0 {
		g = g + 1
		j = k
		goto d
	}
a:
	return
}
func Fn8256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, f, g, c, h, i, d, j, k, l, n, o, e int32
	b = l0 + 248
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if g != 0 {
		goto b
	}
	c = 4455
c:
	h = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0+168, l0+164, f)
	a = m.M
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	d = Fn8260(m, l0, i)
	a = m.M
	if d != 0 {
		e = d
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(j+131))) = uint8(k)
	l = *(*int32)(unsafe.Add(a, uint32(l0+296)))
	if l == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4460
	n = Fn8262(m, l0, l1, l2, l3)
	a = m.M
	return n
a:
	return e
b:
	c = 4454
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4461
	o = Fn8263(m, l0, l1, l2, l3)
	a = m.M
	e = o
	goto a
}
func Fn8267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, c, k, d, l, e, n, f, g, h, i int32
	if l0 == 0 {
		goto a
	}
	if l1 != 0 {
		goto b
	}
	i = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0+388))) = i
	return 1
a:
	return 0
b:
	b = *(*int32)(unsafe.Add(a, uint32(l0+384)))
	j = Fn12685(m, l1)
	a = m.M
	c = j + 1
d:
	k = *(*int32)(unsafe.Add(a, uint32(b+88)))
	d = *(*int32)(unsafe.Add(a, uint32(b+92)))
	if uint32(c) <= uint32(k-d) {
		goto e
	}
	l = Fn8251(m, b+80)
	a = m.M
	if l != 0 {
		goto d
	}
	goto a
e:
	if c == 0 {
		goto f
	}
	base.MemoryCopy(m, d, l1, c)
f:
	e = b + 92
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	f = n + c
	*(*int32)(unsafe.Add(a, uint32(e))) = f
	g = b + 96
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	if h != 0 {
		i = h
		goto c
	}
	goto a
	goto a
}
func Fn8305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, d, e, f, b int32
	c = 0
	if l0 == c {
		b = c
		goto a
	}
	d = 1
	e = *(*int32)(unsafe.Add(a, uint32(l0+520)))
	switch e {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	default:
		b = d
	}
a:
	return b
c:
	if l1 == 0 {
		goto f
	}
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0+528))))
	if f == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 37
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 36
	return 0
e:
	if l1 == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 33
	return 0
b:
	*(*int32)(unsafe.Add(a, uint32(l0+304))) = 44
	return 0
h:
	*(*int32)(unsafe.Add(a, uint32(l0+520))) = 2
	return 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0+520))) = 2
	b = d
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0+520))) = 3
	return 1
}
func Fn8360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var C, aj, f, ak, al, D, E, j, am, F, an, ao, G, H, b, k int32
	var I, l, n, J, o, K, L, N, p, q, O, ap, d, P, aq, Q int32
	var R, S, ar, as, r, s, T, U, g, t, at, au, av, V, W, c int32
	var u, X, v, w, Y, x, Z, aa, ab, y, z, ac, aw, e, ad, ax int32
	var ae, af, ag, ay, az, A, B, ah, ai, h, i int32
	C = 0
	aj = m.G0
	f = aj - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l1
	ak = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	D = Fn8359(m, l0, ak, f+12, l2, l3, base.B2i32(al == C), C)
	a = m.M
	if D != 0 {
		i = D
		goto a
	}
	E = 0
	j = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if j == E {
		i = E
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	if am == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4475
	F = 1
	an = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	G = Fn8349(m, l0, F, an, j, l2, l3, base.B2i32(ao == 0), F)
	a = m.M
	if G != 0 {
		g = G
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	if H == 0 {
		goto d
	}
	b = H
g:
	k = b + 4
	I = *(*int32)(unsafe.Add(a, uint32(k)))
	l = b + 36
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(b+24)))
	o = J + 1
	K = n + o
	if I == K {
		goto d
	}
	L = 1
	N = b + 8
	p = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(-2-J) < uint32(p) {
		g = L
		goto b
	}
	q = p + o
	O = b + 40
	ap = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(q) <= uint32(ap-n) {
		r = K
		s = p
		T = I
		goto h
	}
	d = Fn8338(m, l0, n, q, 3418)
	a = m.M
	if d == 0 {
		g = L
		goto b
	}
	P = b + 12
	aq = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	if aq != Q {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = d
i:
	R = b + 16
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(R))) = d + (S - Q)
j:
	*(*int32)(unsafe.Add(a, uint32(O))) = d + q
	*(*int32)(unsafe.Add(a, uint32(l))) = d
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	as = *(*int32)(unsafe.Add(a, uint32(k)))
	r = d + o
	s = ar
	T = as
h:
	if s == 0 {
		goto k
	}
	base.MemoryCopy(m, r, T, s)
k:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if U != 0 {
		b = U
		goto g
	}
d:
	g = 0
b:
	i = g
a:
	m.G0 = f + 16
	return i
f:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4468
	t = 0
	at = *(*int32)(unsafe.Add(a, uint32(l0+516)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	V = Fn8349(m, l0, base.B2i32(at != t), au, j, l2, l3, base.B2i32(av == t), t)
	a = m.M
	if V != 0 {
		h = V
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+392)))
	if W == 0 {
		goto e
	}
	c = W
l:
	u = c + 4
	X = *(*int32)(unsafe.Add(a, uint32(u)))
	v = c + 36
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	Y = *(*int32)(unsafe.Add(a, uint32(c+24)))
	x = Y + 1
	Z = w + x
	if X == Z {
		goto e
	}
	aa = 1
	ab = c + 8
	y = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(-2-Y) < uint32(y) {
		h = aa
		goto c
	}
	z = y + x
	ac = c + 40
	aw = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(z) <= uint32(aw-w) {
		A = Z
		B = y
		ah = X
		goto m
	}
	e = Fn8338(m, l0, w, z, 3418)
	a = m.M
	if e == 0 {
		h = aa
		goto c
	}
	ad = c + 12
	ax = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = *(*int32)(unsafe.Add(a, uint32(v)))
	if ax != ae {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(ad))) = e
n:
	af = c + 16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(af))) = e + (ag - ae)
o:
	*(*int32)(unsafe.Add(a, uint32(ac))) = e + z
	*(*int32)(unsafe.Add(a, uint32(v))) = e
	ay = *(*int32)(unsafe.Add(a, uint32(ab)))
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	A = e + x
	B = ay
	ah = az
m:
	if B == 0 {
		goto p
	}
	base.MemoryCopy(m, A, ah, B)
p:
	*(*int32)(unsafe.Add(a, uint32(u))) = A
	ai = *(*int32)(unsafe.Add(a, uint32(c)))
	if ai != 0 {
		c = ai
		goto l
	}
e:
	h = 0
c:
	i = h
	goto a
}
func Fn8366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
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
	e = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2+c<<1, l3, 19568956)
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
func Fn8411(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, e, c int32
	switch l1 + -15 {
	case 0:
		c = 39
		goto a
	default:
	case 3, 26:
		goto c
	case 8:
		goto d
	case 15:
		goto e
	case 16:
		goto f
	case 17:
		goto g
	}
	if l1 != 28 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e != 0 {
		goto b
	}
	return 59
a:
	return c
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4521
	return 54
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4521
	return 52
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4521
	return 53
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4521
	return 51
d:
	b = l0 + 4
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	return 44
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	c = -1
	goto a
}
func Fn8465(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	e := m.M
	var c, f, g, a, h, b, o, d, i, j, k, l, n int32
	c = 1
	f = l1 + c
	g = f ^ -1 + l2
	if g < c {
		n = c
		goto c
	}
	a = f
	h = g
d:
	b = int32(*(*uint8)(unsafe.Add(e, uint32(a))))
	o = int32(*(*uint8)(unsafe.Add(e, uint32(l0+72+b))))
	d = o + -9
	if 26 < uint32(d) {
		goto b
	}
	i = int32(1) << (uint(d) % 32)
	if i&132499443 != 0 {
		goto a
	}
	j = base.I32_extend8_s(b)
	if i&139264 != 0 {
		goto e
	}
	if d != 12 {
		goto b
	}
	if j != 9 {
		goto a
	}
f:
	*(*int32)(unsafe.Add(e, uint32(l3))) = a
	return 0
c:
	return n
g:
	n = k
	goto c
a:
	k = 1
	l = h + -1
	if 0 < l {
		a = a + k
		h = l
		goto d
	}
	goto g
b:
	if b == 64 {
		goto a
	}
	if b != 36 {
		goto f
	}
	goto a
e:
	if -1 < j {
		goto a
	}
	goto b
	goto b
}
func Fn8477(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.M
	var g, b, d, e, h, i, j, f, k, l, a int32
	g = 1
	b = int32(*(*int8)(unsafe.Add(c, uint32(l1+2))))
	if -1 < b {
		a = g
		goto a
	}
	d = int32(*(*uint8)(unsafe.Add(c, uint32(l1))))
	if d != 239 {
		goto d
	}
	e = 1
	h = 191
	i = int32(*(*uint8)(unsafe.Add(c, uint32(l1+e))))
	if i != h {
		goto e
	}
	if uint32(b) <= 4294967229 {
		k = h
		goto b
	}
	a = e
a:
	return a
b:
	if d == 237 {
		goto f
	}
	l = 191
g:
	a = base.B2i32(uint32(l) < uint32(k&255))
	goto a
c:
	if -1 < base.I32_extend8_s(f) {
		a = 1
		goto a
	}
	k = f
	goto b
e:
	if 4294967231 < uint32(b) {
		a = e
		goto a
	}
	f = i
	goto c
d:
	if 4294967231 < uint32(b) {
		a = g
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(c, uint32(l1+1))))
	if d != 224 {
		f = j
		goto c
	}
	return base.B2i32(uint32((j+64)&255) < 224)
f:
	l = 159
	goto g
}
func Fn8494(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, f, g, h, e, i, j, c int32
	a = l1
c:
	d = 2
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	switch f + -216 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		c = d
		goto b
	case 39:
		goto e
	default:
	}
	if f != 0 {
		c = d
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+g))))
	e = (h + -5) & 255
	if 25 <= uint32(e) {
		goto a
	}
	if int32(base.Ui32(int32(25034759))>>(uint(e)%32))&1 == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[126]))))
	a = a + i
	goto c
b:
	a = a + c
	goto c
a:
	return a - l1
e:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if uint32(j) <= 253 {
		c = d
		goto b
	}
	goto a
d:
	c = 4
	goto b
}
func Fn8522(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var a, d, f, g, h, e, i, j, c int32
	a = l1
c:
	d = 2
	f = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	switch f + -216 {
	case 0, 1, 2, 3:
		goto d
	case 4, 5, 6, 7:
		goto a
	case 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38:
		c = d
		goto b
	case 39:
		goto e
	default:
	}
	if f != 0 {
		c = d
		goto b
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	h = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+g))))
	e = (h + -5) & 255
	if 25 <= uint32(e) {
		goto a
	}
	if int32(base.Ui32(int32(25034759))>>(uint(e)%32))&1 == 0 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(e)+uint32(_consts[126]))))
	a = a + i
	goto c
b:
	a = a + c
	goto c
a:
	return a - l1
e:
	j = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if uint32(j) <= 253 {
		c = d
		goto b
	}
	goto a
d:
	c = 4
	goto b
}
func Fn8532(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, j, c, e, f, k, g, h, l, i, a int32
	*(*int32)(unsafe.Add(b, uint32(l2))) = 11
	d = 1
	if l1-l0 != 6 {
		a = d
		goto a
	}
	j = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if j != 0 {
		a = d
		goto a
	}
	c = 1
	e = int32(*(*uint8)(unsafe.Add(b, uint32(l0+c))))
	if e != 120 {
		goto b
	}
	f = 0
c:
	k = int32(*(*uint8)(unsafe.Add(b, uint32(l0+2))))
	if k != 0 {
		a = c
		goto a
	}
	g = int32(*(*uint8)(unsafe.Add(b, uint32(l0+3))))
	if g == 109 {
		h = f
		goto d
	}
	if g != 77 {
		a = c
		goto a
	}
	h = 1
d:
	l = int32(*(*uint8)(unsafe.Add(b, uint32(l0+4))))
	if l != 0 {
		a = c
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(b, uint32(l0+5))))
	if i == 108 {
		goto e
	}
	if i != 76 {
		a = 1
		goto a
	}
	return 0
a:
	return a
b:
	if e != 88 {
		a = c
		goto a
	}
	f = 1
	goto c
e:
	if h != 0 {
		a = 0
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = 12
	a = 1
	goto a
}
func Fn8622(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, d, e, z, A, B, C, c, f, k, D, l, n, o, p, q int32
	var r, E, g, h, s, t, u, F, G, H, I, b, v, w, J, K int32
	var L, i, x, N, O, P, j int32
	_, _ = D, N
	y = m.G0
	d = y - 16
	m.G0 = d
	e = *(*int32)(unsafe.Add(a, _consts[127]))
	if e <= -1 {
		goto d
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = e + 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if A == z {
		goto e
	}
	B = 0
	C = m.G0
	c = C - 16
	m.G0 = c
	f = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if f == 1 {
		goto f
	}
	k = f
g:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(k)
	if f != 1 {
		goto a
	}
	D = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(l)
	if l == n {
		goto h
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[132]))
	if p == o {
		goto i
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[133]))
	E = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[132])) = q
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(q)
	g = o
j:
	h = *(*int32)(unsafe.Add(a, uint32(r+g)))
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto b
	}
	Fn2144(m, h)
	a = m.M
b:
	u = g + 4
	if p<<2 != u {
		g = u
		goto j
	}
	if E == 0 {
		goto a
	}
	Fn12725(m, r)
	a = m.M
a:
	m.G0 = c + 16
e:
	G = *(*int32)(unsafe.Add(a, _consts[129]))
	if G == 2 {
		goto k
	}
	H = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = H
	w = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d + 15
	J = *(*int32)(unsafe.Add(a, _consts[129]))
	if J != 2 {
		goto l
	}
	Fn4273(m, w)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = v
	L = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if L == K {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = b + 16
k:
	i = *(*int32)(unsafe.Add(a, _consts[130]))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < x {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = x + 1
m:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = O + -1
	m.G0 = d + 16
	return i
d:
	P = m.G0
	j = P - 16
	m.G0 = j
	if e != -1 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, j+8, 19764788)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = B
	goto g
i:
	F = 0
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(F)
	goto a
h:
	Fn10203(m, c+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8595(m, b+4)
	a = m.M
	goto c
n:
	Fn8594(m, 19764804, 125, 19764868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8670(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D, E int64
	_ = A
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	Fn8596(m, l0, b+32, 19577156)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto d
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[132]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	B = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[132])) = n
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(n)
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
	Fn2144(m, f)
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
	Fn12725(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4781(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(C)
	goto b
h:
	Fn10203(m, c+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8709(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn8694(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn8695(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	Fn8696(m, l0, g, l1, l2)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn8724(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, j, b, c, d, k, l, n, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if !(h < 1) {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		Fn12726(m, i)
		a = m.M
		return
	}
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto a
	}
	Fn12726(m, c)
	a = m.M
	return
c:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[127]))
	if !(l < n) {
		Fn8601(m, b)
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
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn8875(m *base.Module, l0 int32) {
	a := m.M
	var I, k, c, J, d, K, l, n, o, p, e, q, L, f, N, O int32
	var r, s, t, P, u, v, b, w, Q, g, R, x, y, z, A, h int32
	var B, S, i, T, U, C, D, E, V, F, j, W, X, G, H int32
	I = *(*int32)(unsafe.Add(a, uint32(l0)))
	if I == 2 {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if 1 < uint32(k) {
		goto g
	}
	if k == 0 {
		goto a
	}
	c = l0 + 4
	J = 0
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	K = *(*int32)(unsafe.Add(a, _consts[127]))
	if J < K {
		goto h
	}
	Fn8601(m, d)
	a = m.M
d:
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	p = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if p == 0 {
		goto i
	}
	e = o
	q = p
j:
	L = *(*int32)(unsafe.Add(a, uint32(e)))
	if L != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(e+4)))
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[127]))
	if N < O {
		goto k
	}
	Fn8601(m, f)
	a = m.M
b:
	t = q + -1
	if t != 0 {
		e = e + 16
		q = t
		goto j
	}
i:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if P == 0 {
		goto l
	}
	Fn12725(m, o)
	a = m.M
l:
	return
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[127]))
	if W < X {
		goto m
	}
	Fn8601(m, j)
	a = m.M
	return
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if v == 0 {
		goto n
	}
	b = u
	w = v
o:
	Q = 0
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	R = *(*int32)(unsafe.Add(a, _consts[127]))
	if Q < R {
		goto p
	}
	Fn8601(m, g)
	a = m.M
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A == 0 {
		goto q
	}
	h = z
	B = A
r:
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	if S != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+4)))
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[127]))
	if T < U {
		goto s
	}
	Fn8601(m, i)
	a = m.M
c:
	E = B + -1
	if E != 0 {
		h = h + 16
		B = E
		goto r
	}
q:
	V = *(*int32)(unsafe.Add(a, uint32(b)))
	if V == 0 {
		goto t
	}
	Fn12725(m, z)
	a = m.M
t:
	F = w + -1
	if F != 0 {
		b = b + 24
		w = F
		goto o
	}
n:
	Fn12726(m, u)
	a = m.M
	return
h:
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
	goto d
k:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
	goto b
p:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto e
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
	goto e
s:
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto c
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto c
	}
	Fn2144(m, i)
	a = m.M
	goto c
m:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = H
	if H != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
}
func Fn8941(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn8694(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn8695(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	Fn8696(m, l0, g, l1, l2)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn9000(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn8694(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn8695(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	Fn9011(m, l0, g, l1, l2, l3)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn9008(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, d, o, p, D, b, e, q, r, E, s, t, f, g, F, G int32
	var H, I, J, h, K, u, L, N, O, P, i, v, w, Q, c, j int32
	var x, y, R, z, A, k, l, S, T, U, V, W, n, X, B int32
	_ = L
	if l2 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 4 < uint32(C-d) {
		h = d
		goto a
	}
	o = 5
	p = 1
	D = m.G0
	b = D - 16
	m.G0 = b
	e = o + d
	if uint32(o) <= uint32(e) {
		goto e
	}
	q = 0
	Fn8633(m, q, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	return
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(P-i) {
		n = i
		goto c
	}
	v = 4
	w = 1
	Q = m.G0
	c = Q - 16
	m.G0 = c
	j = v + i
	if uint32(v) <= uint32(j) {
		goto f
	}
	x = 0
	Fn8633(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = K + h
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(O)
	B = h + 5
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = J
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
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
	Fn8635(m, b+4, r, E, g, p, p)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 1 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, G, H)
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
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	m.G0 = b + 16
	goto g
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(X+n))) = 1702195828
	B = n + 4
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = W
	goto c
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 8
	A = y << 1
	if uint32(j) < uint32(A) {
		goto n
	}
	k = j
o:
	if uint32(k) < uint32(z) {
		goto p
	}
	l = k
q:
	Fn8635(m, c+4, y, R, l, w, w)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 1 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = A
	goto o
p:
	l = z
	goto q
r:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = V
	m.G0 = c + 16
	goto m
}
func Fn9015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var C, g, d, D, b, h, s, t, E, u, v, i, j, F, G, H int32
	var I, J, e, f, k, w, K, L, l, N, c, n, x, y, O, z int32
	var A, o, p, P, Q, R, S, T, U, q, B, V, r, W int32
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != g {
		e = g
		goto b
	}
	d = 1
	D = m.G0
	b = D - 16
	m.G0 = b
	h = d + g
	if uint32(d) <= uint32(h) {
		goto d
	}
	s = 0
	Fn8633(m, s, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	f = 1
	k = e + f
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = k
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = 91
	*(*uint8)(unsafe.Add(a, uint32(w+e))) = uint8(K)
	if l2 != f {
		r = f
		goto a
	}
	if l3 != 0 {
		r = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L != k {
		q = k
		B = w
		goto c
	}
	l = 1
	N = m.G0
	c = N - 16
	m.G0 = c
	n = e + 2
	if uint32(l) <= uint32(n) {
		goto e
	}
	x = 0
	Fn8633(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = J
	goto b
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = 8
	v = t << 1
	if uint32(h) < uint32(v) {
		goto g
	}
	i = h
h:
	if uint32(i) < uint32(u) {
		goto i
	}
	j = i
j:
	Fn8635(m, b+4, t, E, j, d, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 1 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, G, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = v
	goto h
i:
	j = u
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	m.G0 = b + 16
	goto f
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(r)
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = q + 1
	V = 93
	*(*uint8)(unsafe.Add(a, uint32(B+q))) = uint8(V)
	r = 0
	goto a
l:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = U
	B = T
	goto c
e:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 8
	A = y << 1
	if uint32(n) < uint32(A) {
		goto m
	}
	o = n
n:
	if uint32(o) < uint32(z) {
		goto o
	}
	p = o
p:
	Fn8635(m, c+4, y, O, p, l, l)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 1 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, Q, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	o = A
	goto n
o:
	p = z
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = S
	m.G0 = c + 16
	goto l
}
func Fn9017(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, f, d, D, b, g, q, r, E, s, t, h, i, F, G, H int32
	var I, J, e, u, j, v, K, L, k, N, c, l, w, x, O, y int32
	var z, n, o, P, Q, R, S, T, U, p, A, V, B, W int32
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if C != f {
		e = f
		goto a
	}
	d = 1
	D = m.G0
	b = D - 16
	m.G0 = b
	g = d + f
	if uint32(d) <= uint32(g) {
		goto d
	}
	q = 0
	Fn8633(m, q, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	u = 1
	j = e + u
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	K = 123
	*(*uint8)(unsafe.Add(a, uint32(v+e))) = uint8(K)
	if l2 != 0 {
		B = u
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if L != j {
		p = j
		A = v
		goto c
	}
	k = 1
	N = m.G0
	c = N - 16
	m.G0 = c
	l = e + 2
	if uint32(k) <= uint32(l) {
		goto e
	}
	w = 0
	Fn8633(m, w, w)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = J
	goto a
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	s = 8
	t = r << 1
	if uint32(g) < uint32(t) {
		goto g
	}
	h = g
h:
	if uint32(h) < uint32(s) {
		goto i
	}
	i = h
j:
	Fn8635(m, b+4, r, E, i, d, d)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 1 {
		goto k
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, G, H)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	h = t
	goto h
i:
	i = s
	goto j
k:
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	m.G0 = b + 16
	goto f
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1
	*(*uint8)(unsafe.Add(a, uint32(l0)+5)) = uint8(B)
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = p + 1
	V = 125
	*(*uint8)(unsafe.Add(a, uint32(A+p))) = uint8(V)
	B = 0
	goto b
l:
	T = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = U
	A = T
	goto c
e:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	y = 8
	z = x << 1
	if uint32(l) < uint32(z) {
		goto m
	}
	n = l
n:
	if uint32(n) < uint32(y) {
		goto o
	}
	o = n
p:
	Fn8635(m, c+4, x, O, o, k, k)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if P != 1 {
		goto q
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, Q, R)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	n = z
	goto n
o:
	o = y
	goto p
q:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = o
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = S
	m.G0 = c + 16
	goto l
}
func Fn9042(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn8694(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn8695(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	Fn9047(m, l0, g, l1, l2, l3)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn9053(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, q, f, d, r, c, g, k, l, s, n, o, h, i, t int32
	var u, v, w, x, j, y, z, A, B, C, D, E, F, e int32
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if p == 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q != f {
		j = f
		goto a
	}
	d = 1
	r = m.G0
	c = r - 16
	m.G0 = c
	g = d + f
	if uint32(d) <= uint32(g) {
		goto c
	}
	k = 0
	Fn8633(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	F = m.G0
	e = F - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(e+15)
	Fn8594(m, 16780778, e, 19580588)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8594(m, 19779544, 81, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	z = 58
	*(*uint8)(unsafe.Add(a, uint32(y+j))) = uint8(z)
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if A != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = -1
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	D = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn8996(m, l0, B, C, b, D)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(l2)+8)) = E + 1
	return
e:
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = x
	goto a
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
	Fn8635(m, c+4, l, s, i, d, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != 1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, u, v)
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
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	m.G0 = c + 16
	goto e
}
func Fn9066(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn8694(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn8695(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	Fn9074(m, l0, g, l1, l2, l3)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn9072(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, d, o, p, D, b, e, q, r, E, s, t, f, g, F, G int32
	var H, I, J, h, K, u, L, N, O, P, i, v, w, Q, c, j int32
	var x, y, R, z, A, k, l, S, T, U, V, W, n, X, B int32
	_ = L
	if l2 != 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 4 < uint32(C-d) {
		h = d
		goto a
	}
	o = 5
	p = 1
	D = m.G0
	b = D - 16
	m.G0 = b
	e = o + d
	if uint32(o) <= uint32(e) {
		goto e
	}
	q = 0
	Fn8633(m, q, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B
	return
d:
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if 3 < uint32(P-i) {
		n = i
		goto c
	}
	v = 4
	w = 1
	Q = m.G0
	c = Q - 16
	m.G0 = c
	j = v + i
	if uint32(v) <= uint32(j) {
		goto f
	}
	x = 0
	Fn8633(m, x, x)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = K + h
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[135]))
	*(*int32)(unsafe.Add(a, uint32(u))) = N
	O = int32(*(*uint8)(unsafe.Add(a, _consts[136])))
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(O)
	B = h + 5
	goto b
g:
	J = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = J
	goto a
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	E = *(*int32)(unsafe.Add(a, uint32(l1)+4))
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
	Fn8635(m, b+4, r, E, g, p, p)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if F != 1 {
		goto l
	}
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, G, H)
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
	I = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = I
	m.G0 = b + 16
	goto g
c:
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(X+n))) = 1702195828
	B = n + 4
	goto b
m:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	n = W
	goto c
f:
	y = *(*int32)(unsafe.Add(a, uint32(l1)))
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	z = 8
	A = y << 1
	if uint32(j) < uint32(A) {
		goto n
	}
	k = j
o:
	if uint32(k) < uint32(z) {
		goto p
	}
	l = k
q:
	Fn8635(m, c+4, y, R, l, w, w)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if S != 1 {
		goto r
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+8))
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, T, U)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	k = A
	goto o
p:
	l = z
	goto q
r:
	V = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = V
	m.G0 = c + 16
	goto m
}
func Fn9097(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn8694(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn8695(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	Fn9102(m, l0, g, l1, l2, l3)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn9128(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var w, c, x, y, b, z, i, A, B, C, j, k, D, E, f, F int32
	var g, l, d, n, o, G, H, I, J, K, L, N, O, P, p, Q int32
	var q, r, R, s, e, t, u int32
	var h, v, S, T, U, V, W int64
	w = m.G0
	c = w - 32
	m.G0 = c
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if x == 3 {
		goto f
	}
	y = m.G0
	b = y - 16
	m.G0 = b
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	i = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	if z != i {
		goto b
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = A
	C = Fn4272(m)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	k = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(j)
	if j == k {
		goto g
	}
	Fn4273(m, C)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = B
	E = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if E == D {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	h = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = h
	f = *(*int32)(unsafe.Add(a, _consts[137]))
	if 2 < uint32(f) {
		goto i
	}
	F = Fn11390(m, f)
	a = m.M
	d = F
j:
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = n + -1
	v = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if n != 1 {
		goto k
	}
	Fn11391(m, d)
	a = m.M
k:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = v
	if h == v {
		goto l
	}
h:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	G = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = o
	H = Fn4272(m)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if I == 3 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	Fn11404(m, l0+28, b+8)
	a = m.M
m:
	Fn4273(m, H)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = G
	K = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if K == J {
		goto n
	}
	Fn8563(m)
	a = m.M
n:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if L != 1 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if N != 0 {
		goto c
	}
	m.G0 = b + 16
	p = l0 + 24
o:
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	if S != 1 {
		q = 0
		goto p
	}
	T = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = W
	Q = Fn10264(m, c)
	a = m.M
	q = Q
p:
	r = *(*int32)(unsafe.Add(a, uint32(p)))
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(r+32))) = uint8(R)
	s = r + 28
	e = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = q
	if e == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
a:
	m.G0 = c + 32
	return
d:
	Fn8594(m, 19779544, 81, 19764356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 1 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if P != 0 {
		goto d
	}
	p = l0 + 24
	goto o
c:
	Fn8672(m, 19779544, 40, 19764436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn11405(m, b, b+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn10203(m, b+8, 17063712, 20103702, 20103736)
	a = m.M
	goto e
i:
	g = f + -8
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
	if l <= -1 {
		goto e
	}
	d = g
	goto j
}
func Fn9155(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn9178(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, j, b, c, d, k, l, n, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if !(h < 1) {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn12726(m, i)
		a = m.M
		return
	}
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto a
	}
	Fn12726(m, c)
	a = m.M
	return
c:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[127]))
	if !(l < n) {
		Fn8601(m, b)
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
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn9179(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, c, d, k, b, e, l, f, n, g, h, i int32
	j = m.G0
	c = j - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l2)+180))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = *(*int32)(unsafe.Add(a, uint32(k)+4))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	l = Fn8694(m, d, l1, c+12)
	a = m.M
	f = l & 255
	if f != 39 {
		g = f
	} else {
		n = Fn8695(m, d, l1)
		a = m.M
		g = n & 255
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		i = h + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = i
		if i != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	Fn9149(m, l0, g, l1, l2)
	a = m.M
	m.G0 = c + 16
	return
}
func Fn9347(m *base.Module, l0 int32) {
	a := m.M
	var g, h, b, c, d, i, j, k, e, f int32
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch g + -254 {
	case 0:
		goto b
	case 1:
		goto a
	default:
	}
	Fn8868(m, l0)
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
	Fn12726(m, c)
	a = m.M
	return
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[127]))
	if !(j < k) {
		Fn8601(m, b)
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
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn9356(m *base.Module, l0 int32) {
	a := m.M
	var f, g, h, b, s, i, j, k, c, t, u, v, d, w, x, l int32
	var n, o, y, e, z, A, p, q, r, B int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
	} else {
		h = g
		b = f + 44
		for {
			Fn9357(m, b+-44)
			a = m.M
			s = *(*int32)(unsafe.Add(a, uint32(b)))
			if s == -1 {
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(b)+4))
				j = *(*int32)(unsafe.Add(a, uint32(b)+8))
				if j == 0 {
				} else {
					k = j
					c = i
					for {
						t = *(*int32)(unsafe.Add(a, uint32(c)))
						switch t {
						case 0:
							u = *(*int32)(unsafe.Add(a, uint32(c+4)))
							if u == 0 {
							} else {
								v = *(*int32)(unsafe.Add(a, uint32(c+8)))
								Fn12725(m, v)
								a = m.M
							}
						case 1:
							d = *(*int32)(unsafe.Add(a, uint32(c+4)))
							w = 0
							x = *(*int32)(unsafe.Add(a, _consts[127]))
							if w < x {
								l = *(*int32)(unsafe.Add(a, uint32(d)))
								if 1073741823 < l {
								} else {
									n = l + -1
									*(*int32)(unsafe.Add(a, uint32(d))) = n
									if n != 0 {
									} else {
										Fn2144(m, d)
										a = m.M
									}
								}
							} else {
								Fn8601(m, d)
								a = m.M
							}
						default:
						}
						o = k + -1
						if o != 0 {
							k = o
							c = c + 16
							continue
						}
						break
						break
					}
				}
				y = *(*int32)(unsafe.Add(a, uint32(b)))
				if y == 0 {
				} else {
					Fn12725(m, i)
					a = m.M
				}
			}
			e = *(*int32)(unsafe.Add(a, uint32(b+-4)))
			z = 0
			A = *(*int32)(unsafe.Add(a, _consts[127]))
			if z < A {
				p = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < p {
				} else {
					q = p + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = q
					if q != 0 {
					} else {
						Fn2144(m, e)
						a = m.M
					}
				}
			} else {
				Fn8601(m, e)
				a = m.M
			}
			r = h + -1
			if r != 0 {
				h = r
				b = b + 56
				continue
			}
			break
			break
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B == 0 {
	} else {
		Fn12726(m, f)
		a = m.M
	}
	return
}
func Fn9358(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, j, k, l, c, n, o, g, h, i, p int32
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
					Fn12726(m, l)
					a = m.M
				}
			case 1:
				c = *(*int32)(unsafe.Add(a, uint32(b+4)))
				n = 0
				o = *(*int32)(unsafe.Add(a, _consts[127]))
				if n < o {
					g = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < g {
					} else {
						h = g + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = h
						if h != 0 {
						} else {
							Fn2144(m, c)
							a = m.M
						}
					}
				} else {
					Fn8601(m, c)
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
		Fn12726(m, d)
		a = m.M
	}
	return
}
func Fn9397(m *base.Module, l0 int32) {
	a := m.M
	var g, h, i, j, b, c, d, k, l, n, e, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g != 0 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		Fn12726(m, i)
		a = m.M
		return
	}
a:
	return
b:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == 0 {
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
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if k == 0 {
		goto a
	}
	Fn12726(m, c)
	a = m.M
	return
c:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[127]))
	if !(l < n) {
		Fn8601(m, b)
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
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn9440(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, d, c, q, b, r, s, t, g, u, v, w, x, e, h, y int32
	var z, A, i, j, B, k, l, C, D, n, E, F, f, G, o int32
	var H, I, J, K, L, N, O, P, Q, R, S, T int64
	_ = r
	p = m.G0
	d = p - 48
	m.G0 = d
	c = d + 8
	q = m.G0
	b = q - 64
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	r = 0
	H = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if s == 2 {
		g = 20514676
		goto d
	}
	t = Fn8648(m, 20514672, b+4)
	a = m.M
	g = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn9339(m, b+16, u, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
a:
	m.G0 = b + 64
	n = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E != n {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	o = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = d + 48
	return
c:
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	h = Fn3114(m, e, b+4)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8616(m, b+24)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = P
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto b
	}
	goto a
h:
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(C)
	goto a
b:
	Fn2144(m, e)
	a = m.M
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8700(m, c, h, B)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	goto b
j:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	f = Fn12723(m, 112)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(F)
	G = 14
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	o = 0
	goto g
}
func Fn9441(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, d, c, q, b, r, s, t, g, u, v, w, x, e, h, y int32
	var z, A, i, j, B, k, l, C, D, n, E, F, f, G, o int32
	var H, I, J, K, L, N, O, P, Q, R, S, T int64
	_ = r
	p = m.G0
	d = p - 48
	m.G0 = d
	c = d + 8
	q = m.G0
	b = q - 64
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	r = 0
	H = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if s == 2 {
		g = 20514676
		goto d
	}
	t = Fn8648(m, 20514672, b+4)
	a = m.M
	g = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn9339(m, b+16, u, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
a:
	m.G0 = b + 64
	n = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E != n {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	o = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = d + 48
	return
c:
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	h = Fn3114(m, e, b+4)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8616(m, b+24)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = P
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto b
	}
	goto a
h:
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(C)
	goto a
b:
	Fn2144(m, e)
	a = m.M
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8700(m, c, h, B)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	goto b
j:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	f = Fn12723(m, 112)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(F)
	G = 16
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	o = 0
	goto g
}
func Fn9442(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, d, c, q, b, r, s, t, g, u, v, w, x, e, h, y int32
	var z, A, i, j, B, k, l, C, D, n, E, F, f, G, o int32
	var H, I, J, K, L, N, O, P, Q, R, S, T int64
	_ = r
	p = m.G0
	d = p - 48
	m.G0 = d
	c = d + 8
	q = m.G0
	b = q - 64
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	r = 0
	H = *(*int64)(unsafe.Add(a, _consts[138]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = H
	s = *(*int32)(unsafe.Add(a, _consts[139]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 63
	if s == 2 {
		g = 20514676
		goto d
	}
	t = Fn8648(m, 20514672, b+4)
	a = m.M
	g = t
d:
	u = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	Fn9339(m, b+16, u, v)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if w == 0 {
		goto e
	}
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(x)
a:
	m.G0 = b + 64
	n = 1
	E = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if E != n {
		goto f
	}
	Q = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	o = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = d + 48
	return
c:
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(D)
	goto a
e:
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 0
	h = Fn3114(m, e, b+4)
	a = m.M
	if h != 0 {
		goto i
	}
	Fn8616(m, b+24)
	a = m.M
	N = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+44))
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = P
	y = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = y
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	if j == 0 {
		goto b
	}
	goto a
h:
	C = 0
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(C)
	goto a
b:
	Fn2144(m, e)
	a = m.M
	goto a
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn8700(m, c, h, B)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if l != 0 {
		goto a
	}
	goto b
j:
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	f = Fn12723(m, 112)
	a = m.M
	if f == 0 {
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(f)+9)) = uint8(F)
	G = 17
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(G)
	*(*int64)(unsafe.Add(a, uint32(f))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	o = 0
	goto g
}
func Fn9454(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, d, g, h, c, i, e int32
	var j, k, l, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn9428(m, b+8, l1, 3)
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
	Fn11121(m, 112, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	c = Fn12723(m, 112)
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
func Fn9589(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, b, k, l, f, c, n, o, g, e, h, i, p, d int32
	j = m.G0
	b = j - 48
	m.G0 = b
	k = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
	if k == 3 {
		g = 20513072
		goto a
	}
	l = m.G0
	f = 16
	c = l - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19602444
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20513032, 4616, 19579989, 12, c+4)
	a = m.M
	m.G0 = c + f
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = o
a:
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h + 1
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20309452
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 48
	return
b:
	i = 16
	p = m.G0
	d = p - i
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579989
	Fn11408(m, b+i)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16963262, d+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9637(m *base.Module, l0 int32) {
	a := m.M
	var r, e, g, h, i, b, j, s, t, d, u, v, k, l, n, w int32
	var x, c, f, o, y, z, A, p, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch r {
	case 0:
		goto c
	case 1:
		goto d
	default:
	}
a:
	return
d:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if x == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	f = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if f == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto f
	}
	m.T0[o].(func(*base.Module, int32))(m, f)
	a = m.M
f:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == 0 {
		goto a
	}
	Fn12726(m, f)
	a = m.M
	goto a
c:
	e = l0 + 4
	g = *(*int32)(unsafe.Add(a, uint32(e)+4))
	h = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if h == 0 {
		goto g
	}
	i = h
	b = g
h:
	Fn9357(m, b+16)
	a = m.M
	j = b + 56
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if s == -1 {
		goto i
	}
	Fn9358(m, j)
	a = m.M
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != -1 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[127]))
	if u < v {
		goto k
	}
	Fn8601(m, d)
	a = m.M
b:
	n = i + -1
	if n != 0 {
		i = n
		b = b + 72
		goto h
	}
g:
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if w == 0 {
		goto l
	}
	Fn12725(m, g)
	a = m.M
l:
	return
j:
	Fn9645(m, b)
	a = m.M
	goto b
k:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
e:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[127]))
	if !(z < A) {
		Fn8601(m, c)
		a = m.M
		return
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
	Fn2144(m, c)
	a = m.M
	return
}
func Fn9682(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var p, q, b, r, d, i, j, s, c, e, k, l, t, n, o, f int32
	var g, u, v, w, x, y, h, z, A, B, C int32
	Fn9084(m, l0, l1, 19580710, 3)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != -1 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if q == 1 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if 1 < uint32(r-d) {
		h = d
		goto b
	}
	i = 2
	j = 1
	s = m.G0
	c = s - 16
	m.G0 = c
	e = i + d
	if uint32(i) <= uint32(e) {
		goto d
	}
	k = 0
	Fn8633(m, k, k)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8594(m, 19779544, 81, 19580748)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + 2
	z = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = 8250
	*(*uint16)(unsafe.Add(a, uint32(z+h))) = uint16(A)
	Fn9094(m, l0, b, l2, l3)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != -1 {
		goto a
	}
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(C)
	goto a
e:
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = y
	goto b
d:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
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
	Fn8635(m, c+4, l, t, g, j, j)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if u != 1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, v, w)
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
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = x
	m.G0 = c + 16
	goto e
}
func Fn9686(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, f, g, h, i, j, k, l, n, c int32
	var d int64
	e = m.G0
	b = e - 32
	m.G0 = b
	f = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if f != 1 {
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(l0)
		k = *(*int32)(unsafe.Add(a, uint32(l1)))
		l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		n = Fn8682(m, k, l, 16777560, b+16)
		a = m.M
		c = n
	} else {
		g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
		*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(g)
		d = 32
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4630))<<(uint(d)%64) | base.I64_extend_i32_u(l0)
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4662))<<(uint(d)%64) | base.I64_extend_i32_u(b+15)
		h = *(*int32)(unsafe.Add(a, uint32(l1)))
		i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		j = Fn8682(m, h, i, 16777511, b+16)
		a = m.M
		c = j
	}
	m.G0 = b + 32
	return c
}
func Fn9739(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+36))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+40))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+44))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if k != 0 {
		goto f
	}
	return 0
a:
	return b
f:
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	b = l
	goto a
}
func Fn9740(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0)+4))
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
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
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
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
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
	k = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if k != 0 {
		goto f
	}
	return 0
a:
	return b
f:
	l = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, k, l2)
	a = m.M
	b = l
	goto a
}
func Fn9997(m *base.Module, l0 int32) {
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
	Fn9752(m, l0)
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
	Fn12726(m, c)
	a = m.M
	return
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[127]))
	if !(j < k) {
		Fn8601(m, b)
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
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn10079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, x, e, d, y, b, n, f, z, g, A, B, C, D, h, E int32
	var F, o, p, q, G, H, r, I, J, s, K, c, t, i, L, j int32
	var N, O, P, Q, k, R, S, u, v, w, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an int64
	l = 0
	x = m.G0
	e = x - 48
	m.G0 = e
	d = e + 8
	y = m.G0
	b = y - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	n = Fn1799(m, l1, l3, b+44)
	a = m.M
	if n < l {
		goto d
	}
	if n == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8690(m, b, f)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	o = 1
g:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	m.G0 = b + 96
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G != 1 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
c:
	m.G0 = e + 48
	return
i:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(F)
	o = 0
	goto g
e:
	E = 512
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(E)
	goto a
d:
	g = Fn4125(m)
	a = m.M
	if g == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	if B == 2 {
		goto k
	}
	Fn8564(m, b+95)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, _consts[142]))
	if A == C {
		goto i
	}
	Fn8565(m, b+56, g)
	a = m.M
l:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	h = b + 56
	Y = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	goto a
j:
	Fn8566(m, b+56)
	a = m.M
	goto l
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if r != 2 {
		I = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(r)
		goto c
	}
	if l2 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = 0
	K = m.G0
	c = K - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	t = Fn1799(m, J, l4, c+44)
	a = m.M
	if t < s {
		goto n
	}
	if t == 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, i)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == 0 {
		goto p
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	u = 1
q:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
b:
	m.G0 = c + 96
	goto c
m:
	T = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(T)
	goto c
r:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(S)
	u = 0
	goto q
o:
	R = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(R)
	goto b
n:
	j = Fn4125(m)
	a = m.M
	if j == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, _consts[141]))
	if O == 2 {
		goto t
	}
	Fn8564(m, c+95)
	a = m.M
t:
	P = *(*int32)(unsafe.Add(a, _consts[142]))
	if N == P {
		goto r
	}
	Fn8565(m, c+56, j)
	a = m.M
u:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	k = c + 56
	ak = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	goto b
s:
	Fn8566(m, c+56)
	a = m.M
	goto u
}
func Fn10125(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, x, e, d, y, b, n, f, z, g, A, B, C, D, h, E int32
	var F, o, p, q, G, H, r, I, J, s, K, c, t, i, L, j int32
	var N, O, P, Q, k, R, S, u, v, w, T int32
	var U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag, ah, ai, aj int64
	var ak, al, am, an int64
	l = 0
	x = m.G0
	e = x - 48
	m.G0 = e
	d = e + 8
	y = m.G0
	b = y - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l
	n = Fn1799(m, l1, l3, b+44)
	a = m.M
	if n < l {
		goto d
	}
	if n == 0 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+44))
	Fn8690(m, b, f)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z == 0 {
		goto f
	}
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = X
	o = 1
g:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
a:
	m.G0 = b + 96
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if G != 1 {
		goto h
	}
	ac = *(*int64)(unsafe.Add(a, uint32(e)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(e)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(H)
c:
	m.G0 = e + 48
	return
i:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(F)
	o = 0
	goto g
e:
	E = 512
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(E)
	goto a
d:
	g = Fn4125(m)
	a = m.M
	if g == 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(g)+4))
	B = *(*int32)(unsafe.Add(a, _consts[141]))
	if B == 2 {
		goto k
	}
	Fn8564(m, b+95)
	a = m.M
k:
	C = *(*int32)(unsafe.Add(a, _consts[142]))
	if A == C {
		goto i
	}
	Fn8565(m, b+56, g)
	a = m.M
l:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(D)
	h = b + 56
	Y = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ab
	goto a
j:
	Fn8566(m, b+56)
	a = m.M
	goto l
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if r != 2 {
		I = 0
		*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(I)
		*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(r)
		goto c
	}
	if l2 == 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = 0
	K = m.G0
	c = K - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	t = Fn1799(m, J, l3, c+44)
	a = m.M
	if t < s {
		goto n
	}
	if t == 0 {
		goto o
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Fn8690(m, c, i)
	a = m.M
	L = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if L == 0 {
		goto p
	}
	ag = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	u = 1
q:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(u)
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = w
	if w != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
b:
	m.G0 = c + 96
	goto c
m:
	T = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(T)
	goto c
r:
	Fn8570(m, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(S)
	u = 0
	goto q
o:
	R = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(R)
	goto b
n:
	j = Fn4125(m)
	a = m.M
	if j == 0 {
		goto s
	}
	N = *(*int32)(unsafe.Add(a, uint32(j)+4))
	O = *(*int32)(unsafe.Add(a, _consts[141]))
	if O == 2 {
		goto t
	}
	Fn8564(m, c+95)
	a = m.M
t:
	P = *(*int32)(unsafe.Add(a, _consts[142]))
	if N == P {
		goto r
	}
	Fn8565(m, c+56, j)
	a = m.M
u:
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(Q)
	k = c + 56
	ak = *(*int64)(unsafe.Add(a, uint32(k)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(k)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = al
	am = *(*int64)(unsafe.Add(a, uint32(k)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = am
	an = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = an
	goto b
s:
	Fn8566(m, c+56)
	a = m.M
	goto u
}
func Fn10302(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var b, c, d, e int32
	if l1 == 20214836 {
		e = *(*int32)(unsafe.Add(a, _consts[143]))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, _consts[143])) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = -1
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20214836
		return
	}
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		Fn11121(m, 72, 8)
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
func Fn10415(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, c, d, h, i, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	if f != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	if g == -2 {
		goto a
	}
	if g != -1 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k == 0 {
		Fn2144(m, c)
		a = m.M
		return
	}
a:
	return
d:
	Fn9637(m, l0)
	a = m.M
	goto a
}
func Fn10556(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, l, c, d, e, n, o, p, q, r, f, g, h, i, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	c = l
e:
	if c == 0 {
		goto a
	}
	if c <= -1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == c {
		goto g
	}
	e = d
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d != c {
		c = d
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if n != 3 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10249(m, l0, o+8, q, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
	if f != 1 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if uint32(g) < 2 {
		goto b
	}
	switch g + -2 {
	default:
	case 1:
		goto i
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8672(m, 19631636, 43, 19581624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = c + 1
	goto h
c:
	return
b:
	if b == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + -1
	if k != 1 {
		goto d
	}
	Fn12725(m, b)
	a = m.M
d:
	goto c
i:
	h = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	if j != 1 {
		goto b
	}
	Fn9750(m, h)
	a = m.M
	goto b
}
func Fn10580(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var w, c, h, b, p, q, x, y, e, z, f, g, i, r, d, s int32
	var A, j, k, l, n, t, o, u, v int32
	var B, C, D, E, F, G int64
	var H float64
	w = m.G0
	c = w - 96
	m.G0 = c
	h = Fn12723(m, 72)
	a = m.M
	if h != 0 {
		goto e
	}
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	b = c + 80
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p < 0 {
		goto f
	}
	q = 3
g:
	switch q {
	default:
	case 1:
		goto h
	case 2:
		goto i
	case 3:
		goto j
	case 4:
		goto k
	case 5:
		goto l
	case 6:
		goto m
	case 7:
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	v = c + 8
	Fn10560(m, v, c+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	C = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = E
	F = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = F
	G = *(*int64)(unsafe.Add(a, uint32(l1)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = G
	base.MemoryCopy(m, h, v, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	m.G0 = c + 96
	return
o:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = n
	goto a
b:
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn8633(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Fn8633(m, 4, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	u = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = u + 1
	if u < 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = o
	goto a
m:
	n = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = t + 1
	if 0 <= t {
		goto o
	}
	goto b
l:
	r = -1
	d = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if A != r {
		goto r
	}
	k = s
	l = r
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	H = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = H
	goto a
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	e = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if e != 0 {
		goto s
	}
	i = 4
d:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(y)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	B = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = B
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(x)
	goto a
f:
	q = p ^ -2147483648
	goto g
s:
	z = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	f = e << 2
	g = Fn12722(m, f)
	a = m.M
	if g == 0 {
		goto q
	}
	if f == 0 {
		i = g
		goto d
	}
	base.MemoryCopy(m, g, z, f)
	i = g
	goto d
r:
	if d == 0 {
		k = 1
		l = 0
		goto c
	}
	j = Fn12722(m, d)
	a = m.M
	if j == 0 {
		goto p
	}
	if d == 0 {
		goto t
	}
	base.MemoryCopy(m, j, s, d)
t:
	k = j
	l = d
	goto c
}
func Fn10629(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, l, c, d, e, n, o, p, q, r, f, g, h, i, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	c = l
e:
	if c == 0 {
		goto a
	}
	if c <= -1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == c {
		goto g
	}
	e = d
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d != c {
		c = d
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if n != 3 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10341(m, l0, o+8, p, q, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
	if f != 1 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if uint32(g) < 2 {
		goto b
	}
	switch g + -2 {
	default:
	case 1:
		goto i
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8672(m, 19631636, 43, 19581608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = c + 1
	goto h
c:
	return
b:
	if b == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + -1
	if k != 1 {
		goto d
	}
	Fn12725(m, b)
	a = m.M
d:
	goto c
i:
	h = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	if j != 1 {
		goto b
	}
	Fn9750(m, h)
	a = m.M
	goto b
}
func Fn10713(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, n, c, d, e, o, p, f, q, r, s, g, h, i, j, k int32
	var l int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	c = n
e:
	if c == 0 {
		goto a
	}
	if c <= -1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == c {
		goto g
	}
	e = d
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d != c {
		c = d
		goto e
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if o != 3 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	r = *(*int32)(unsafe.Add(a, uint32(f)+4))
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	Fn10592(m, l0, p+8, q, r, s)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + -1
	if g != 1 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if uint32(h) < 2 {
		goto b
	}
	switch h + -2 {
	default:
	case 1:
		goto i
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8672(m, 19631636, 43, 19581624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = c + 1
	goto h
c:
	return
b:
	if b == -1 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l + -1
	if l != 1 {
		goto d
	}
	Fn12725(m, b)
	a = m.M
d:
	goto c
i:
	i = b + 8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + -1
	if k != 1 {
		goto b
	}
	Fn9750(m, i)
	a = m.M
	goto b
}
func Fn10748(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, l, c, d, e, n, o, p, q, r, f, g, h, i, j, k int32
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	c = l
e:
	if c == 0 {
		goto a
	}
	if c <= -1 {
		goto f
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d == c {
		goto g
	}
	e = d
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	if d != c {
		c = d
		goto e
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if n != 3 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn10591(m, l0, o+8, p, q, r)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = f + -1
	if f != 1 {
		goto c
	}
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if uint32(g) < 2 {
		goto b
	}
	switch g + -2 {
	default:
	case 1:
		goto i
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8672(m, 19631636, 43, 19581608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	e = c + 1
	goto h
c:
	return
b:
	if b == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = k + -1
	if k != 1 {
		goto d
	}
	Fn12725(m, b)
	a = m.M
d:
	goto c
i:
	h = b + 8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + -1
	if j != 1 {
		goto b
	}
	Fn9750(m, h)
	a = m.M
	goto b
}
func Fn10752(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, r, d, e, g, s, f, h, t, c, i, j, k, l, n, o int32
	var p, q int32
	var u, v int64
	b = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if b == -1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	d = r
f:
	if d == 0 {
		goto b
	}
	if d <= -1 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	if e == d {
		goto h
	}
	g = e
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if e != d {
		d = e
		goto f
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if s != 3 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	t = m.G0
	c = t - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if 2 < i {
		goto j
	}
	j = 44
k:
	switch j {
	default:
	case 2, 12:
		goto l
	case 52:
		goto m
	case 58, 59:
		goto n
	case 61:
		goto o
	}
	Fn10753(m, l0, l2)
	a = m.M
a:
	m.G0 = c + 32
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k + -1
	if k != 1 {
		goto d
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if uint32(l) < 2 {
		goto c
	}
	switch l + -2 {
	default:
	case 1:
		goto p
	}
	Fn8594(m, 20103324, 121, 20103384)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8672(m, 19631636, 43, 19581608)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8594(m, 19623988, 41, 19600292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	g = d + 1
	goto i
o:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	u = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = u
	v = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = v
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c + 31
	Fn10752(m, l0, f+12, c)
	a = m.M
	goto a
n:
	Fn10750(m, l0, l2)
	a = m.M
	goto a
m:
	Fn10751(m, l0, f+12, l2, h)
	a = m.M
	goto a
l:
	Fn10750(m, l0, l2)
	a = m.M
	goto a
j:
	j = i + -3
	goto k
d:
	return
c:
	if b == -1 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + -1
	if q != 1 {
		goto e
	}
	Fn12725(m, b)
	a = m.M
e:
	goto d
p:
	n = b + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + -1
	if p != 1 {
		goto c
	}
	Fn9750(m, n)
	a = m.M
	goto c
}
func Fn10781(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10782(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10787(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = 19593572
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10788(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(b))) = 19611240
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10789(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = 19761052
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10790(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(b))) = 19612501
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10791(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 19764077
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10792(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 19760852
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10793(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(b))) = 19612567
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10794(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 19760452
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10795(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, c, h, e, f int32
	var i int64
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 19593564
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+d)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = i
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		f = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10798(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 19760756
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10802(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, c, h, e, f int32
	var i int64
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 19593714
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+d)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = i
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		f = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10803(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(b))) = 19830868
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10804(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 5
	*(*int32)(unsafe.Add(a, uint32(b))) = 20088957
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10805(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17
	*(*int32)(unsafe.Add(a, uint32(b))) = 19611039
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10806(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 19593592
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10807(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 19590884
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10808(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, c, h, e, f int32
	var i int64
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 19593575
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+d)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = i
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		f = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10809(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(b))) = 19593583
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10810(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, c, h, e, f int32
	var i int64
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 19593796
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+d)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = i
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		f = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10811(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 9
	*(*int32)(unsafe.Add(a, uint32(b))) = 19764892
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10812(m *base.Module, l0 int32) {
	a := m.M
	var g, b, d, c, h, e, f int32
	var i int64
	g = m.G0
	b = g - 32
	m.G0 = b
	d = 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(b))) = 19597471
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, d)
	a = m.M
	if c != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		i = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = i
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		f = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10813(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 4
	*(*int32)(unsafe.Add(a, uint32(b))) = 19581915
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10815(m *base.Module, l0 int32) {
	a := m.M
	var f, b, c, g, d, e int32
	var h int64
	f = m.G0
	b = f - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 7
	*(*int32)(unsafe.Add(a, uint32(b))) = 19593727
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		g = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		d = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		e = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(d)
		*(*int32)(unsafe.Add(a, uint32(l0))) = e
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10829(m *base.Module, l0 int32) {
	a := m.M
	var Q, j, R, o, S, p, q, T, U, k, r, s, V, W, t, u int32
	var b, X, Y, v, w, c, Z, aa, x, y, d, ab, ac, z, A, e int32
	var ad, ae, B, C, af, l, D, ag, ah, ai, E, F, f, aj, ak, G int32
	var H, g, al, am, I, J, h, an, ao, K, L, i, ap, aq, N, O int32
	var ar, n, P, as int32
	Q = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0)+200))
	R = *(*int32)(unsafe.Add(a, _consts[127]))
	if Q < R {
		goto n
	}
	Fn8601(m, j)
	a = m.M
k:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[127]))
	if T < U {
		k = q
		goto l
	}
	Fn8601(m, q)
	a = m.M
m:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if ah == 0 {
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn12725(m, ai)
	a = m.M
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + -1
	if F != 1 {
		goto p
	}
	Fn9750(m, l0+164)
	a = m.M
p:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if f == 0 {
		goto a
	}
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[127]))
	if aj < ak {
		goto q
	}
	Fn8601(m, f)
	a = m.M
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if g == 0 {
		goto b
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[127]))
	if al < am {
		goto r
	}
	Fn8601(m, g)
	a = m.M
b:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if h == 0 {
		goto c
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[127]))
	if an < ao {
		goto s
	}
	Fn8601(m, h)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if i == 0 {
		goto d
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[127]))
	if ap < aq {
		goto t
	}
	Fn8601(m, i)
	a = m.M
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ar == 0 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
		goto i
	}
	P = n << 3
	if P+n == -17 {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12725(m, as-P+-8)
	a = m.M
i:
	return
l:
	r = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < r {
		goto m
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = s
	if s != 0 {
		goto m
	}
	Fn2144(m, k)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(l0)+152))
	if V == 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0)+156))
	Fn12725(m, W)
	a = m.M
u:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+164))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + -1
	if u != 1 {
		goto v
	}
	Fn9750(m, l0+164)
	a = m.M
v:
	b = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if b == 0 {
		goto e
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[127]))
	if X < Y {
		goto w
	}
	Fn8601(m, b)
	a = m.M
e:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if c == 0 {
		goto f
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[127]))
	if Z < aa {
		goto x
	}
	Fn8601(m, c)
	a = m.M
f:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if d == 0 {
		goto g
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[127]))
	if ab < ac {
		goto y
	}
	Fn8601(m, d)
	a = m.M
g:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if e == 0 {
		goto h
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[127]))
	if ad < ae {
		goto z
	}
	Fn8601(m, e)
	a = m.M
h:
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	if af == 0 {
		goto j
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l == 0 {
		goto j
	}
	D = l << 3
	if D+l == -17 {
		goto j
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Fn12725(m, ag-D+-8)
	a = m.M
j:
	return
n:
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	if !(o < 1073741824) {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		k = S
		goto l
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		goto k
	}
	Fn2144(m, j)
	a = m.M
	goto k
w:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto e
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
	goto e
x:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < x {
		goto f
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	if y != 0 {
		goto f
	}
	Fn2144(m, c)
	a = m.M
	goto f
y:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		goto g
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		goto g
	}
	Fn2144(m, d)
	a = m.M
	goto g
z:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto h
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto h
	}
	Fn2144(m, e)
	a = m.M
	goto h
q:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < G {
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = H
	if H != 0 {
		goto a
	}
	Fn2144(m, f)
	a = m.M
	goto a
r:
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto b
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
	goto b
s:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto c
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto c
	}
	Fn2144(m, h)
	a = m.M
	goto c
t:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto d
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto d
	}
	Fn2144(m, i)
	a = m.M
	goto d
}
func Fn10879(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, b, d, e int32
	var h int64
	_ = f
	c = Fn12723(m, 10)
	a = m.M
	if c == 0 {
		Fn8571(m, 1, 10)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = 0
		g = int32(*(*uint16)(unsafe.Add(a, _consts[144])))
		*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(g)
		h = *(*int64)(unsafe.Add(a, _consts[145]))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		b = Fn12723(m, 72)
		a = m.M
		if b == 0 {
			Fn11121(m, 72, 8)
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
			*(*int64)(unsafe.Add(a, uint32(b)+28)) = 10
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45097156611
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
			*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
			return
		}
	}
}
func Fn10880(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, f, g, b, d, e int32
	var h int64
	_ = f
	c = Fn12723(m, 10)
	a = m.M
	if c == 0 {
		Fn8571(m, 1, 10)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		f = 0
		g = int32(*(*uint16)(unsafe.Add(a, _consts[146])))
		*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(g)
		h = *(*int64)(unsafe.Add(a, _consts[147]))
		*(*int64)(unsafe.Add(a, uint32(c))) = h
		b = Fn12723(m, 72)
		a = m.M
		if b == 0 {
			Fn11121(m, 72, 8)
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
			*(*int64)(unsafe.Add(a, uint32(b)+28)) = 10
			*(*int32)(unsafe.Add(a, uint32(b)+24)) = c
			*(*int64)(unsafe.Add(a, uint32(b)+16)) = 45097156611
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
			*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
			return
		}
	}
}
func Fn10925(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, d, j, e, f, g, c, h int32
	var k, l, n, o int64
	i = m.G0
	b = i - 48
	m.G0 = b
	Fn9409(m, b+8, l1+40)
	a = m.M
	d = 1
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != d {
		e = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if e != 0 {
			c = e
		} else {
			f = 20198636
			g = *(*int32)(unsafe.Add(a, _consts[21]))
			if 1073741823 < g {
				c = f
			} else {
				*(*int32)(unsafe.Add(a, _consts[21])) = g + 1
				c = f
			}
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
		h = 0
	} else {
		k = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		h = d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 48
	return
}
func Fn10952(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, e, u, v, l, n, h, b, c, i, w, x, y, z, A, o int32
	var B, j, C, D, E, d, f, g, F, G, p, q, r, s, k int32
	t = m.G0
	e = t - 16
	m.G0 = e
	u = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+36)))
	if u != 1 {
		goto f
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+38)))
	p = v
g:
	q = Fn1648(m, p&65535)
	a = m.M
	if q != 0 {
		k = q
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	m.G0 = e + 16
	return
h:
	r = 20198636
	s = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < s {
		k = r
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = s + 1
	k = r
	goto c
f:
	l = 8
	n = e + l
	h = l1 + l
	b = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if b == 0 {
		d = b
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(h)+20))
	i = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(b) < uint32(i) {
		goto i
	}
	if b == i {
		goto d
	}
j:
	Fn8634(m, c, i, 0, b, 20105192)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if F&1 == 0 {
		goto h
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	p = G
	goto g
b:
	*(*uint16)(unsafe.Add(a, uint32(n)+2)) = uint16(g)
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(f)
	goto k
e:
	f = 1
	g = 80
	goto b
a:
	f = 0
	g = d
	goto b
d:
	switch b + -2 {
	case 0:
		goto l
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	default:
		d = b
		goto a
	}
i:
	w = int32(*(*int8)(unsafe.Add(a, uint32(c+b))))
	if w < -64 {
		goto j
	}
	goto d
m:
	o = 1
	B = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	j = c + 2
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if (B^29559|(C^115))&65535 != 0 {
		goto p
	}
	f = o
	g = 443
	goto b
o:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	if z^1886680168|(A^115) != 0 {
		d = b
		goto a
	}
	f = 1
	g = 443
	goto b
l:
	y = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if y == 29559 {
		goto e
	}
	d = b
	goto a
n:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != 1886680168 {
		d = b
		goto a
	}
	goto e
p:
	D = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if (D^29798|(E^112))&65535 != 0 {
		d = j
		goto a
	}
	f = o
	g = 21
	goto b
}
func Fn10954(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, f, p, q, b, y, z, g, l, c, A, r, i, j, e, d int32
	var B, C, s, t, n, k, D, E, F, G, u, H, I, J, h, v int32
	var w, o int32
	x = m.G0
	f = x - 16
	m.G0 = f
	p = 8
	q = f + p
	b = l1 + p
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if y != 1 {
		goto h
	}
	r = l1 + 12
i:
	i = *(*int32)(unsafe.Add(a, uint32(b)+24))
	j = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	d = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if uint32(e) < uint32(d) {
		goto a
	}
	if uint32(i) < uint32(e) {
		goto a
	}
	if d == i {
		goto e
	}
	if d == 0 {
		goto j
	}
	B = int32(*(*int8)(unsafe.Add(a, uint32(j+d))))
	if B <= -65 {
		goto a
	}
j:
	if e == i {
		goto e
	}
	C = int32(*(*int8)(unsafe.Add(a, uint32(j+e))))
	if C <= -65 {
		goto a
	}
e:
	s = e - d
	t = j + d
k:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = s
	*(*int32)(unsafe.Add(a, uint32(q))) = t
	n = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k = *(*int32)(unsafe.Add(a, uint32(f)+12))
	switch k {
	case 0:
		goto f
	case 1:
		goto l
	default:
	}
g:
	if -1 < k {
		goto m
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, G, 16907809)
	a = m.M
	h = F
b:
	if h != 0 {
		o = h
		goto c
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8634(m, j, i, d, e, 20106344)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z != 0 {
		r = l1 + 20
		goto i
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	l = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if c == 0 {
		goto d
	}
	if uint32(c) < uint32(g) {
		goto n
	}
	if g == c {
		goto d
	}
o:
	Fn8634(m, l, g, c, g, 20105264)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = g - c
	t = l + c
	goto k
n:
	A = int32(*(*int8)(unsafe.Add(a, uint32(l+c))))
	if A < -64 {
		goto o
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	m.G0 = f + 16
	return
f:
	v = 20198636
	w = *(*int32)(unsafe.Add(a, _consts[21]))
	if 1073741823 < w {
		o = v
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = w + 1
	o = v
	goto c
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if D != 47 {
		goto g
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+96)))
	if E != 0 {
		goto f
	}
	goto g
m:
	if n != 0 {
		u = 0
		H = Fn3050(m, n, k, 1, u, u)
		a = m.M
		h = H
		goto b
	}
	if k == 0 {
		h = 20275416
		goto b
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, J, 16907861)
	a = m.M
	h = I
	goto b
}
func Fn10979(m *base.Module, l0 int32) {
	a := m.M
	var v, w, b, x, y, z, A, c, j, k, B, C, D, E, l, h int32
	var n, F, e, f, G, H, o, d, p, q, r, s, i, t, I, u int32
	var J, g int32
	var K, L int64
	_ = v
	v = 0
	w = m.G0
	b = w - 16
	m.G0 = b
	K = *(*int64)(unsafe.Add(a, _consts[148]))
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = K
	x = *(*int32)(unsafe.Add(a, _consts[149]))
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 15
	if x == 2 {
		l = 20506068
		goto c
	}
	y = 20506064
	z = 0
	A = m.G0
	c = A - 32
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[127]))
	*(*int32)(unsafe.Add(a, _consts[127])) = z
	k = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = j
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = B
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = L
	C = *(*int32)(unsafe.Add(a, _consts[149]))
	if C != 2 {
		goto d
	}
	Fn4273(m, k)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = j
	E = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if E == D {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = c + 32
	l = 20506068
c:
	h = *(*int32)(unsafe.Add(a, uint32(l)))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = n + 1
e:
	F = 0
	e = *(*int32)(unsafe.Add(a, _consts[10]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124])))
	if f == F {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[124]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[123]))) = H + -1
	Fn2197(m, f)
	a = m.M
	d = f
g:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	base.MemoryFill(m, d+16, int32(0), int32(4))
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	i = d + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	t = d + -4
	I = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | I&3
	u = p + 3824
	J = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	g = d
h:
	if g != 0 {
		goto i
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8670(m, y, c+8)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	m.G0 = b + 16
	return
b:
	g = 0
	goto h
f:
	o = Fn4222(m, 20216096, 1)
	a = m.M
	if o != 0 {
		d = o
		goto g
	}
	goto b
	goto b
}
func Fn11111(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var V, c, f, b, g, E, W, j, X, Y, F, G, d, l, n, o int32
	var h, p, q, r, Z, H, s, I, t, J, K, aa, L, u, ab, N int32
	var ac, k, ad, ae, O, P, e, v, w, x, i, y, z, A, af, Q int32
	var B, R, C, S, T, ag, U, D, ah int32
	var ai, aj, ak, al, am, an int64
	V = m.G0
	c = V - 32
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1)+784))
	b = l1 + 436
	g = *(*int32)(unsafe.Add(a, uint32(l1)+780))
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(E) <= uint32(g) {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	j = W + g*20
	X = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if X != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(j)))
	if Y != 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+20))
	G = 0
	l = F
	o = F * 9
	p = G
	r = G
	d = l
	n = o
	h = p
	q = r
e:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d != Z {
		goto f
	}
	Fn11102(m, l1+448)
	a = m.M
f:
	H = 1
	s = d + H
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = s
	I = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t = I + n
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(q)
	J = 0
	*(*int32)(unsafe.Add(a, uint32(t+5))) = J
	*(*int32)(unsafe.Add(a, uint32(t+H))) = 1
	if h == J {
		goto g
	}
	if uint32(d) < uint32(h) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(I+h*9)+5)) = d
i:
	L = 255
	u = q&L + 1
	if u&L == u {
		l = s
		o = n + 9
		p = d
		r = u
		d = l
		n = o
		h = p
		q = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ab == -1 {
		goto j
	}
	ai = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ak
a:
	m.G0 = c + 32
	return
b:
	Fn8611(m, g, E, 19622940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11007(m, j+4, 19622956, 55, 19622984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn11007(m, j, 19623000, 65, 19623032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(aa+g*20))) = d
	goto i
h:
	Fn8611(m, h, s, 19623048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(g) < uint32(K) {
		goto k
	}
	Fn8611(m, g, K, 19623064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(N) <= uint32(f) {
		goto l
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b)+4))
	k = ac + f*20
	ad = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ad != 0 {
		goto m
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	if ae != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	P = 0
	v = O
	x = O * 9
	y = P
	A = P
	e = v
	w = x
	i = y
	z = A
o:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if e != af {
		goto p
	}
	Fn11102(m, l1+448)
	a = m.M
p:
	Q = 1
	B = e + Q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = B
	R = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C = R + w
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(z)
	S = 0
	*(*int32)(unsafe.Add(a, uint32(C+5))) = S
	*(*int32)(unsafe.Add(a, uint32(C+Q))) = 1
	if i == S {
		goto q
	}
	if uint32(e) < uint32(i) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(R+i*9)+5)) = e
s:
	U = 255
	D = z&U + 1
	if D&U == D {
		v = B
		x = w + 9
		y = e
		A = D
		e = v
		w = x
		i = y
		z = A
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ah == -1 {
		goto t
	}
	al = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = al
	am = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = am
	an = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = an
	goto a
l:
	Fn8611(m, f, N, 19622940)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn11007(m, k+4, 19622956, 55, 19622984)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn11007(m, k, 19623000, 65, 19623032)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(ag+f*20))) = e
	goto s
r:
	Fn8611(m, i, B, 19623048)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(f) < uint32(T) {
		goto u
	}
	Fn8611(m, f, T, 19623064)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn11118(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, d, o, e, p, q, c, g, i, r, j, h, s, t, u, v int32
	var w, f, k, x, b int32
	var l int64
	n = m.G0
	d = n - 16
	m.G0 = d
	if 2147483646 < uint32(l2) {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l1)+344))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e != p {
		goto a
	}
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 4
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	j = i << 1
	if uint32(g) < uint32(j) {
		goto c
	}
	h = g
d:
	Fn11030(m, c+g, i, r, h, 4, 20)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(l2)
	k = 8
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 52
	*(*int32)(unsafe.Add(a, uint32(b))) = 19622664
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19622648
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d + k
	l = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(l)%64) | base.I64_extend_i32_u(b+k)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(l)%64) | base.I64_extend_i32_u(b)
	Fn8594(m, 16780435, b+16, 19622716)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e + 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f = w + e*20
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(f))) = 0
	m.G0 = d + 16
	return
c:
	h = j
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l1))) = h
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = v
	m.G0 = c + 16
	goto a
}
func Fn11196(m *base.Module, l0 int32) {
	f := m.M
	var as, g int32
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
	p = base.I64_extend_i32_u(base.I32_wrap_i64(o) ^ 4894)
	q = int64(uint64(o) >> (uint(b) % 64))
	r = p*c ^ q*a ^ base.I64_rotl(p*a^q*c, b)
	s = base.I64_extend_i32_u(base.I32_wrap_i64(r) ^ 20539552)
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
func Fn11266(m *base.Module, l0 int32, l1 int64, l2 int64) {
	a := m.M
	var L, b, h, l, n, N, c int32
	var i, o, d, p, q, f, r, s, t, u, v, w, j, x, k, y int64
	var e, z, A, g, B, C, D, E, F, G, H, I, J, K int64
	L = m.G0
	b = L - 32
	m.G0 = b
	h = base.I32_wrap_i64(l1) + 342
	if 650 < uint32(h) {
		N = m.G0
		c = N - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 651
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
		K = base.I64_extend_i32_u(int32(4630)) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = K | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = K | base.I64_extend_i32_u(c+12)
		Fn8594(m, 16778292, c+16, 20102344)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = b + 16
		n = h << 4
		i = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[150])))
		o = 0
		d = 32
		p = int64(uint64(l2) >> (uint(d) % 64))
		q = int64(uint64(i) >> (uint(d) % 64))
		f = 4294967295
		r = l2 & f
		s = i & f
		t = r * s
		u = int64(uint64(t)>>(uint(d)%64)) + r*q
		v = u&f + p*s
		*(*int64)(unsafe.Add(a, uint32(l)+8)) = o*i + o*l2 + p*q + int64(uint64(u)>>(uint(d)%64)) + int64(uint64(v)>>(uint(d)%64))
		*(*int64)(unsafe.Add(a, uint32(l))) = v<<(uint(d)%64) | t&f
		w = *(*int64)(unsafe.Add(a, uint32(b)+16))
		j = *(*int64)(unsafe.Add(a, uint32(b)+24))
		x = 511
		if j&x != x {
			I = w
			J = j
		} else {
			k = *(*int64)(unsafe.Add(a, uint32(n)+uint32(_consts[151])))
			y = 0
			e = 32
			z = int64(uint64(l2) >> (uint(e) % 64))
			A = int64(uint64(k) >> (uint(e) % 64))
			g = 4294967295
			B = l2 & g
			C = k & g
			D = B * C
			E = int64(uint64(D)>>(uint(e)%64)) + B*A
			F = E&g + z*C
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = y*k + y*l2 + z*A + int64(uint64(E)>>(uint(e)%64)) + int64(uint64(F)>>(uint(e)%64))
			*(*int64)(unsafe.Add(a, uint32(b))) = F<<(uint(e)%64) | D&g
			G = *(*int64)(unsafe.Add(a, uint32(b)+8))
			H = G + w
			I = H
			J = base.I64_extend_i32_u(base.B2i32(uint64(H) < uint64(G))) + j
		}
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = I
		m.G0 = b + 32
		return
	}
}
func Fn11303(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, c, e, p, q, r, f, g, s, d, h, i, j, k, l, t int32
	var b, n int32
	o = m.G0
	c = o - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if p&32 != 0 {
		goto d
	}
	if e == 20193232 {
		goto e
	}
	q = Fn2627(m, e, 20193232)
	a = m.M
	if q == 0 {
		goto f
	}
e:
	r = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn4116(m, r, 16792923)
	a = m.M
	d = -1
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	if d == -1 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = i
	if i != 0 {
		goto b
	}
	Fn2144(m, l2)
	a = m.M
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	if k != 0 {
		goto c
	}
	Fn2144(m, l1)
	a = m.M
c:
	m.G0 = c + 16
	return
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
h:
	g = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < g {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = g + 1
i:
	s = Fn1792(m, l0, l1, l2)
	a = m.M
	d = s
	goto a
f:
	Fn4147(m, 16960634, 2799)
	a = m.M
	d = -1
	goto a
g:
	l = 12
	t = m.G0
	b = t - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20087304
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + l
	n = 20102864
	Fn9160(m, 1, b+8, n, b+l, n, 19759592, 43, 19759616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11419(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D, E int64
	_ = A
	s = m.G0
	b = s - 48
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 47
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 8
	Fn8596(m, l0, b+32, 19763224)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if g != 0 {
		goto d
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[127])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[128])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[128])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[132]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[133]))
	B = *(*int32)(unsafe.Add(a, _consts[134]))
	*(*int64)(unsafe.Add(a, _consts[134])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[132])) = n
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(n)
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
	Fn2144(m, f)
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
	Fn12725(m, o)
	a = m.M
b:
	m.G0 = c + 16
	goto a
d:
	Fn4781(m, g)
	a = m.M
	goto e
f:
	h = y
	goto g
i:
	C = 0
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(C)
	goto b
h:
	Fn10203(m, c+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11446(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var e, i, c, f, d, g, h, j, b, k, l int32
	var n, o int64
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if uint32(e) < 2 {
		goto b
	}
	switch e + -2 {
	default:
	case 1:
		goto a
	}
	j = m.G0
	b = j - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19763090
	k = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19764604
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	n = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = n
	o = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = o
	l = 3
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	goto a
b:
	i = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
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
	Fn8672(m, 19631636, 43, 19763552)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8672(m, 19631636, 43, 19763432)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11540(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var l, b, e, n, d, f, o, g, h, p, q, i, j, r, c int32
	var k int64
	l = m.G0
	b = l - 16
	m.G0 = b
	e = l4 & 255
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1+e)+352)))
	d = l3&134217727 + n
	f = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(f) <= uint32(d) {
		r = m.G0
		c = r - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		k = base.I64_extend_i32_u(int32(4630)) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = k | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = k | base.I64_extend_i32_u(c+12)
		Fn8594(m, 16778292, c+16, 19768960)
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
			h = 8
			Fn11538(m, b, b+h, l3, e<<(uint(h)%32))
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
func Fn11544(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var k, b, l, e, d, f, n, g, o, p, q, c, h, i int32
	var j int64
	k = m.G0
	b = k - 16
	m.G0 = b
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+607)))
	e = l + 1
	d = e + l3&134217727
	f = *(*int32)(unsafe.Add(a, uint32(l2)+124))
	if uint32(f) <= uint32(d) {
		q = m.G0
		c = q - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
		j = base.I64_extend_i32_u(int32(4630)) << 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = j | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = j | base.I64_extend_i32_u(c+12)
		Fn8594(m, 16778292, c+16, 19768992)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l2)+120))
		g = *(*int32)(unsafe.Add(a, uint32(n+d<<2)))
		if g <= -1 {
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
			Fn11538(m, b, b+8, l3, e<<16|1)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(b)+4))
			p = *(*int32)(unsafe.Add(a, uint32(b)))
			h = p
			i = o
		} else {
			h = 0
			i = g
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
		m.G0 = b + 16
		return
	}
}
func Fn11604(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, b, k, l, n, z, o, p, q, d, A, r, B, C int32
	var D, E, F, f, G, s, H, g, I, t, u, v, e, J, w, K int32
	var c, L, N, O, x, P, y, Q int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if i == 0 {
		goto g
	}
	j = i
	b = h
h:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	l = k + -7
	if uint32(k) < uint32(l) {
		goto i
	}
	n = l
j:
	switch n {
	case 0:
		goto k
	case 1:
		goto l
	case 2:
		goto m
	case 3:
		goto n
	default:
	}
c:
	y = j + -1
	if y != 0 {
		j = y
		b = b + 28
		goto h
	}
g:
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if Q != 0 {
		Fn12726(m, h)
		a = m.M
	}
	return
e:
	P = *(*int32)(unsafe.Add(a, uint32(b+x)))
	Fn12726(m, P)
	a = m.M
	goto c
d:
	x = 8
	goto e
n:
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if O == 0 {
		goto c
	}
	goto d
m:
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if N != 0 {
		goto d
	}
	goto c
l:
	L = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if L != 0 {
		goto d
	}
	goto c
k:
	Fn11599(m, b)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	switch z {
	default:
	case 1:
		goto o
	case 2:
		goto p
	case 4:
		goto q
	case 5:
		goto r
	case 6:
		goto s
	case 7:
		goto t
	}
b:
	x = 24
	goto e
i:
	n = 0
	goto j
a:
	Fn12725(m, c)
	a = m.M
	goto b
s:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u == 0 {
		goto u
	}
	v = u
	e = t
v:
	Fn11599(m, e)
	a = m.M
	Fn11600(m, e)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(e+24)))
	Fn12725(m, J)
	a = m.M
	w = v + -1
	if w != 0 {
		v = w
		e = e + 28
		goto v
	}
u:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K == 0 {
		goto b
	}
	c = t
	goto a
r:
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if s == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if H == 0 {
		goto f
	}
	Fn12725(m, s)
	a = m.M
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn11599(m, g)
	a = m.M
	Fn11600(m, g)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(g)+24))
	Fn12725(m, I)
	a = m.M
	c = g
	goto a
q:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn11599(m, f)
	a = m.M
	Fn11600(m, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(f)+24))
	Fn12725(m, G)
	a = m.M
	c = f
	goto a
p:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == 0 {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b)+12))
	c = F
	goto a
o:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = D
	goto a
t:
	o = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p == 0 {
		goto w
	}
	q = p
	d = o
x:
	Fn11599(m, d)
	a = m.M
	Fn11600(m, d)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d+24)))
	Fn12725(m, A)
	a = m.M
	r = q + -1
	if r != 0 {
		q = r
		d = d + 28
		goto x
	}
w:
	B = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if B == 0 {
		goto b
	}
	c = o
	goto a
}
func Fn11611(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var g, h, b, i, j, d, e, k, c int32
	var l, n, f int64
	g = l1
	h = m.G0
	b = h - 32
	m.G0 = b
	Fn11651(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if i != -1 {
		l = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = n
		e = 16
		k = m.G0
		c = k - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19767564
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + e
		f = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f)%64) | base.I64_extend_i32_u(c)
		Fn8594(m, 16780435, c+e, 19767580)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = Fn12723(m, 16)
		a = m.M
		if d == 0 {
			Fn11121(m, 16, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19767656
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn11612(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, h, i, b, j, k, d, e, l, c int32
	var n, o, f int64
	g = l1
	h = l2
	i = m.G0
	b = i - 32
	m.G0 = b
	Fn11651(m, b)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != -1 {
		n = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = o
		e = 16
		l = m.G0
		c = l - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
		*(*int32)(unsafe.Add(a, uint32(c))) = 20105300
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19767564
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + e
		f = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f)%64) | base.I64_extend_i32_u(c)
		Fn8594(m, 16780435, c+e, 19767580)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(b)+4))
		d = Fn12723(m, 16)
		a = m.M
		if d == 0 {
			Fn11121(m, 16, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(h)
			*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(g)
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
			*(*int64)(unsafe.Add(a, uint32(d))) = 4294967297
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 19767716
			*(*int32)(unsafe.Add(a, uint32(l0))) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn11622(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, k, c, d, e, f, b, l, n, g, o, p int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+368))
	if h == 0 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+372))
		Fn12726(m, i)
		a = m.M
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+304))
	if j < 1 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+308))
		Fn12726(m, k)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if c == -1 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+328))
		e = *(*int32)(unsafe.Add(a, uint32(l0)+332))
		if e == 0 {
		} else {
			f = e
			b = d
			for {
				l = *(*int32)(unsafe.Add(a, uint32(b)))
				if l == 0 {
				} else {
					n = *(*int32)(unsafe.Add(a, uint32(b+4)))
					Fn12726(m, n)
					a = m.M
				}
				g = f + -1
				if g != 0 {
					f = g
					b = b + 12
					continue
				}
				break
				break
			}
		}
		if c == 0 {
		} else {
			Fn12726(m, d)
			a = m.M
		}
		o = *(*int32)(unsafe.Add(a, uint32(l0)+336))
		if o == 0 {
		} else {
			p = *(*int32)(unsafe.Add(a, uint32(l0)+340))
			Fn12726(m, p)
			a = m.M
		}
	}
	return
}
func Fn11678(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, e, A, j, k, l, n, g, B, b, o, p, f, c, q, h int32
	var C, D, r, s, i, t, u, d, v, w, E, x, y int32
	z = m.G0
	e = z - 16
	m.G0 = e
	if l2 == 0 {
		k = 24
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	j = 24
	k = A*j + j
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	n = e + 8
	g = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967296
	o = 9
	p = 1
	Fn11525(m, b+4, g, o, p, p)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = f + c
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(g)
	h = c + o
	C = *(*int32)(unsafe.Add(a, uint32(b)+4))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if D&2 == g {
		goto c
	}
	r = c & 3
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	if r != 0 {
		goto d
	}
	if uint32(c) <= 3 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+9)) = int32(uint32(c+-4) >> 2)
c:
	if 2147483628 <= uint32(c) {
		goto f
	}
	s = c&2147483644 + 20
	i = Fn12722(m, s)
	a = m.M
	if i == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 4294967297
	if h == 0 {
		goto h
	}
	base.MemoryCopy(m, i+8, f, h)
h:
	if C == 0 {
		goto i
	}
	Fn12725(m, f)
	a = m.M
i:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(n))) = i
	m.G0 = b + 16
	u = *(*int32)(unsafe.Add(a, uint32(e)+12))
	d = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = v + -1
	if v != 1 {
		goto a
	}
	if d == -1 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = w + -1
	if w != 1 {
		goto a
	}
	if uint32(u+11) < 4 {
		goto a
	}
	Fn12725(m, d)
	a = m.M
a:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	m.G0 = e + 16
	x = 1
	y = l*5 + E<<2 + 9
	return int32(int64(int32(20)<<(uint(32-base.I32_clz(l1&255+x))%32))+int64(l*12)) + k + u*3 + y + y<<(uint(x)%32) + 100
g:
	Fn8571(m, 4, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19759052, 35, 19624008)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8618(m, 9, 13, h, 19772908)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 0
	Fn10743(m, t, b+4, 19781384, t, b, 19772924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11699(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, f, d, g, h, i, j, b, k, l, c, n, o, p, q, r int32
	e = Fn11700(m, l0)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(l0)+2368))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+2372))
	g = *(*int32)(unsafe.Add(a, uint32(d)+8))
	h = *(*int32)(unsafe.Add(a, uint32(d)+28))
	i = m.T0[h].(func(*base.Module, int32) int32)(m, f+(g+-1)&-8+8)
	a = m.M
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2388)))
	if j != 1 {
		b = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
		k = *(*int32)(unsafe.Add(a, uint32(b)+336))
		l = *(*int32)(unsafe.Add(a, uint32(b)+348))
		c = *(*int32)(unsafe.Add(a, uint32(b)+324))
		n = *(*int32)(unsafe.Add(a, uint32(c)+16))
		o = *(*int32)(unsafe.Add(a, uint32(c)+28))
		p = *(*int32)(unsafe.Add(a, uint32(c)+40))
		q = *(*int32)(unsafe.Add(a, uint32(c)+44))
		r = *(*int32)(unsafe.Add(a, uint32(b)+320))
		return e + i + k*20 + l<<2 + n<<3 + o<<5 + p*12 + q + r + 392
	}
	Fn8594(m, 19779544, 81, 19773912)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11776(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, b, c, f, g, o, p, h, i, j, d, q, k, l, e int32
	n = m.G0
	b = n - 16
	m.G0 = b
	c = 1
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(g)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, f, 20102510, c)
	a = m.M
	if p != 0 {
		e = c
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	i = base.I32_ctz(h)
	if 31 < uint32(i) {
		goto b
	}
	j = h
	d = i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4637))<<32 | base.I64_extend_i32_u(b+4)
	q = Fn8682(m, f, g, 16777403, b+8)
	a = m.M
	if q != 0 {
		e = c
		goto a
	}
	k = j & base.I32_rotl(int32(-2), d)
	l = base.I32_ctz(k)
	if uint32(l) < 32 {
		j = k
		d = l
		goto c
	}
b:
	e = 0
a:
	m.G0 = b + 16
	return e
}
func Fn11842(m *base.Module, l0 int32) {
	a := m.M
	var i, j, d, e, f, b, k, l, g, n, o, p, c, h, q int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12726(m, j)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if e == 0 {
	} else {
		f = e
		b = d
		for {
			k = *(*int32)(unsafe.Add(a, uint32(b)))
			if k == 0 {
			} else {
				l = *(*int32)(unsafe.Add(a, uint32(b+4)))
				Fn12726(m, l)
				a = m.M
			}
			g = f + -1
			if g != 0 {
				f = g
				b = b + 12
				continue
			}
			break
			break
		}
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if n == 0 {
	} else {
		Fn12726(m, d)
		a = m.M
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		Fn12726(m, p)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if c == 0 {
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = h + -1
		if h != 1 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			Fn11041(m, c, q)
			a = m.M
		}
	}
	return
}
func Fn11900(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, p, d, q, b, f, h, r, i, g, s, t, u, v, j int32
	var k, w, l, x, y, n, z, A, e int32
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
	Fn11529(m, b+f, h, r, g, 4, 16)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(e+15)
	Fn8594(m, 16780778, e, 19770384)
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
func Fn11901(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, c, p, d, q, b, f, h, r, i, g, s, t, u, v, j int32
	var k, w, l, x, y, n, z, A, e int32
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
	Fn11529(m, b+f, h, r, g, 4, 16)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if s != 1 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = m.G0
	e = A - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(e+15)
	Fn8594(m, 16780778, e, 19770544)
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
func Fn11902(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, o, d, p, b, f, h, q, i, g, r, s, t, u, j int32
	var k, v, w, x, l, y, z, e int32
	n = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if n != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = -1
	c = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	if c != o {
		goto a
	}
	d = l1 + 52
	p = m.G0
	b = p - 16
	m.G0 = b
	f = 4
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = h << 1
	if uint32(f) < uint32(i) {
		goto c
	}
	g = f
d:
	Fn11529(m, b+f, h, q, g, 4, 16)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r != 1 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8633(m, s, t)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	z = m.G0
	e = z - 16
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(int32(4667))<<32 | base.I64_extend_i32_u(e+15)
	Fn8594(m, 16780778, e, 19770496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	j = 1
	k = c + j
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = k
	v = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int64)(unsafe.Add(a, uint32(v+c<<4))) = 0
	w = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if w != j {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if uint32(l) < uint32(x+k<<4) {
		goto g
	}
f:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
h:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = y + 1
	return
c:
	g = i
	goto d
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = u
	m.G0 = b + 16
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(l0))) = 38
	goto h
}
func Fn11915(m *base.Module, l0 int32) {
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
func Fn11920(m *base.Module, l0 int32, l1 int32) {
	var h, b, f, g, c, a, d, e int32
	h = m.G0
	b = h - 4096
	m.G0 = b
	f = l1 - int32(uint32(l1)>>1)
	g = 4000000
	if uint32(l1) < uint32(g) {
		goto a
	}
	c = g
b:
	if uint32(c) < uint32(f) {
		goto c
	}
	a = c
d:
	if uint32(a) < 2049 {
		goto e
	}
	d = a << 1
	if d|a <= -1 {
		goto f
	}
	e = Fn12723(m, d)
	if e == 0 {
		goto g
	}
	Fn12054(m, l0, l1, e, a, base.B2i32(uint32(l1) < 65))
	Fn12726(m, e)
h:
	m.G0 = b + 4096
	return
g:
	Fn8571(m, 1, d)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19759052, 35, 19624024)
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn12054(m, l0, l1, b, 2048, base.B2i32(uint32(l1) < 65))
	goto h
a:
	c = l1
	goto b
c:
	a = f
	goto d
}
func Fn12044(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, V, g, b, c, W, X, Y, Z, aa, B, t, C, D, f, j int32
	var h, n, E, o, ab, F, ac, u, G, H, I, p, ad, J, K, v int32
	var w, x, i, ae, L, N, af, O, P, y, Q, q, ag, R, k, r int32
	var ah, S, s, T, U, d, z, ai, aj, l, ak, e, al int32
	A = 0
	V = m.G0
	g = V - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(c) < uint32(b) {
		l = A
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	if W == 0 {
		goto f
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(X) <= uint32(b) {
		l = A
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+b))))
	l = base.B2i32(Y == aa)
b:
	m.G0 = g + 16
	return l
g:
	ak = m.G0
	e = ak - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	al = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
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
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if j == ab {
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
	ai = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(aj) < uint32(ai) {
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
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if j == ah {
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
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j == ag {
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
	Fn8618(m, b, c, D, 19776772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	u = j * 16843009
	G = ac ^ u
	H = -2139062144
	if (16843008-G|G)&H == H {
		goto m
	}
	I = n
	p = h
n:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if j == ad {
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
	ae = *(*int32)(unsafe.Add(a, uint32(i)))
	L = ae ^ u
	N = -2139062144
	if (16843008-L|L)&N != N {
		k = i
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(i+4)))
	O = af ^ u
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
func Fn12050(m *base.Module, l0 int32, l1 int32) {
	var h, b, c, f, d, a, g, e int32
	h = m.G0
	b = h - 4096
	m.G0 = b
	c = l1 - int32(uint32(l1)>>1)
	f = 333333
	if uint32(l1) < uint32(f) {
		goto a
	}
	d = f
b:
	if uint32(d) < uint32(c) {
		goto c
	}
	a = d
d:
	if uint32(a) < 171 {
		goto e
	}
	if 89478486 <= uint32(c) {
		goto f
	}
	g = a * 24
	e = Fn12723(m, g)
	if e == 0 {
		goto g
	}
	Fn12051(m, l0, l1, e, a, base.B2i32(uint32(l1) < 65))
	Fn12726(m, e)
h:
	m.G0 = b + 4096
	return
g:
	Fn8571(m, 4, g)
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8594(m, 19759052, 35, 19624024)
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn12051(m, l0, l1, b, 170, base.B2i32(uint32(l1) < 65))
	goto h
a:
	d = l1
	goto b
c:
	a = c
	goto d
}
func Fn12283(m *base.Module, l0 int32, l1 int32) int32 {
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
func Fn12331(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var g, a, c, h, i, f, d, j, e int32
	g = m.G0
	a = g - 48
	m.G0 = a
	if -1 < l3 {
		*(*int32)(unsafe.Add(b, uint32(a)+44)) = l2
		*(*int32)(unsafe.Add(b, uint32(a)+40)) = l1
		c = Fn12351(m, l0, a+40, 1, l3, a+36)
		b = m.M
		if c == 0 {
			j = *(*int32)(unsafe.Add(b, uint32(a)+36))
			e = j
		} else {
			if c != 76 {
				d = c
			} else {
				h = Fn12346(m, l0, a+8)
				b = m.M
				if h != 0 {
					d = 76
				} else {
					i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+16)))
					if i&2 != 0 {
						f = 70
					} else {
						f = 8
					}
					d = f
				}
			}
			*(*int32)(unsafe.Add(b, _consts[79])) = d
			e = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[79])) = 28
		e = -1
	}
	m.G0 = a + 48
	return e
}
func Fn12332(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int32 {
	b := m.M
	var g, a, c, h, i, f, d, j, e int32
	g = m.G0
	a = g - 48
	m.G0 = a
	if -1 < l3 {
		*(*int32)(unsafe.Add(b, uint32(a)+44)) = l2
		*(*int32)(unsafe.Add(b, uint32(a)+40)) = l1
		c = Fn12354(m, l0, a+40, 1, l3, a+36)
		b = m.M
		if c == 0 {
			j = *(*int32)(unsafe.Add(b, uint32(a)+36))
			e = j
		} else {
			if c != 76 {
				d = c
			} else {
				h = Fn12346(m, l0, a+8)
				b = m.M
				if h != 0 {
					d = 76
				} else {
					i = int32(*(*uint8)(unsafe.Add(b, uint32(a)+16)))
					if i&64 != 0 {
						f = 70
					} else {
						f = 8
					}
					d = f
				}
			}
			*(*int32)(unsafe.Add(b, _consts[79])) = d
			e = -1
		}
	} else {
		*(*int32)(unsafe.Add(b, _consts[79])) = 28
		e = -1
	}
	m.G0 = a + 48
	return e
}
func Fn12456(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, g, R, h, S, T, i, U, d, v, V, w, W, X, Y, x int32
	var y, Z, z, aa, o, ab, c, p, e, aF, ac, q, A, aG, aH, B int32
	var ad, C, D, aI, ae, aJ, af, j, ag, aK, r, aL, s, aM, ah, t int32
	var aN, E, f, ai, aj, ak, al, F, am, an, ao, G, ap, aq, aO, k int32
	var H, b, ar, aP, as, at, l, au, av, I, aw, J, aQ, ax, ay, az int32
	var n, K, aA, L, aB, N, u, O, aC, aD, aE, P int32
	if l0 == 0 {
		goto g
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Q != 0 {
		goto n
	}
	p = l0
h:
	if p == l0 {
		goto g
	}
	e = p - l0
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0+e))))
	if aF == 0 {
		goto o
	}
g:
	*(*int32)(unsafe.Add(a, _consts[79])) = 28
	return -1
o:
	if l2 != 0 {
		goto i
	}
	Fn12408(m)
	a = m.M
	ac = Fn12678(m, l0, 61)
	a = m.M
	if ac != l0 {
		goto p
	}
	ag = 0
q:
	if ag == 0 {
		goto i
	}
	return 0
a:
	p = c
	goto h
b:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	V = -2139062144
	if (16843008-v|v)&V != V {
		z = d
		goto j
	}
	w = d
	W = v
r:
	X = W ^ 1027423549
	Y = -2139062144
	if (16843008-X|X)&Y != Y {
		z = w
		goto j
	}
	x = w + 4
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	Z = -2139062144
	if (16843008-y|y)&Z == Z {
		w = x
		W = y
		goto r
	}
	z = x
j:
	aa = z + -1
s:
	o = aa + 1
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		c = o
		goto a
	}
	if ab != 61 {
		aa = o
		goto s
	}
	c = o
	goto a
t:
	g = l0 + 1
	if g&3 != 0 {
		goto u
	}
	d = g
	goto b
n:
	if Q != 61 {
		goto t
	}
	p = l0
	goto h
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if R == 0 {
		c = g
		goto a
	}
	if R == 61 {
		c = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		d = h
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if S == 0 {
		c = h
		goto a
	}
	if S == 61 {
		c = h
		goto a
	}
	T = 3
	i = l0 + T
	if i&T == 0 {
		d = i
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if U == 0 {
		c = i
		goto a
	}
	if U == 61 {
		c = i
		goto a
	}
	d = l0 + 4
	goto b
i:
	if l1&3 == 0 {
		f = l1
		goto c
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if aK != 0 {
		goto v
	}
	H = l1 - l1
w:
	b = Fn12723(m, e+H+2)
	a = m.M
	if b != 0 {
		goto x
	}
	return -1
p:
	q = 0
	A = ac - l0
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0+A))))
	if aG != 0 {
		j = q
		goto e
	}
	aH = 0
	B = *(*int32)(unsafe.Add(a, _consts[152]))
	if B == aH {
		j = q
		goto e
	}
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad == 0 {
		j = q
		goto e
	}
	C = ad
	D = B + 4
y:
	aI = Fn12687(m, l0, C, A)
	a = m.M
	if aI != 0 {
		goto z
	}
	ae = C + A
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if aJ == 61 {
		goto A
	}
z:
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	if af != 0 {
		C = af
		D = D + 4
		goto y
	}
	j = q
e:
	ag = j
	goto q
A:
	j = ae + 1
	goto e
x:
	if e == 0 {
		goto B
	}
	base.MemoryCopy(m, b, l0, e)
B:
	ar = b + e
	aP = 61
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(aP)
	as = H + 1
	if as == 0 {
		goto C
	}
	base.MemoryCopy(m, ar+1, l1, as)
C:
	at = 0
	Fn12408(m)
	a = m.M
	l = *(*int32)(unsafe.Add(a, _consts[152]))
	if l == at {
		n = at
		goto f
	}
	au = 0
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if av == au {
		n = au
		goto f
	}
	I = l
	aw = 0
	J = av
D:
	aQ = Fn12687(m, b, J, e+1)
	a = m.M
	if aQ != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(I))) = b
	Fn12455(m, J, b)
	a = m.M
	P = 0
k:
	return P
d:
	H = k - l1
	goto w
c:
	ai = f + -5
	aj = f + -4
F:
	ak = 4
	al = ai + ak
	F = aj + ak
	am = *(*int32)(unsafe.Add(a, uint32(F)))
	an = -2139062144
	if (16843008-am|am)&an == an {
		ai = al
		aj = F
		goto F
	}
	ao = al
	G = F
G:
	ap = 1
	aq = ao + ap
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	if aO != 0 {
		ao = aq
		G = G + ap
		goto G
	}
	k = aq
	goto d
v:
	r = l1 + 1
	if r&3 == 0 {
		f = r
		goto c
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aL == 0 {
		k = r
		goto d
	}
	s = l1 + 2
	if s&3 == 0 {
		f = s
		goto c
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aM == 0 {
		k = s
		goto d
	}
	ah = 3
	t = l1 + ah
	if t&ah == 0 {
		f = t
		goto c
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aN == 0 {
		k = t
		goto d
	}
	E = l1 + 4
	if E&3 != 0 {
		k = E
		goto d
	}
	f = E
	goto c
f:
	K = n << 2
	aA = K + 8
	L = *(*int32)(unsafe.Add(a, _consts[153]))
	if l != L {
		goto H
	}
	aB = Fn12728(m, L, aA)
	a = m.M
	if aB != 0 {
		u = aB
		goto l
	}
I:
	Fn12725(m, b)
	a = m.M
	P = -1
	goto k
J:
	n = ax
	goto f
E:
	ax = aw + 1
	ay = I + 4
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	if az != 0 {
		I = ay
		aw = ax
		J = az
		goto D
	}
	goto J
l:
	O = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = u
	*(*int32)(unsafe.Add(a, _consts[152])) = u
	aC = u + n<<2
	*(*int32)(unsafe.Add(a, uint32(aC))) = b
	*(*int32)(unsafe.Add(a, uint32(aC+4))) = O
	if b == O {
		aE = O
		goto K
	}
	aD = 0
	Fn12455(m, aD, b)
	a = m.M
	aE = aD
K:
	P = aE
	goto k
H:
	N = Fn12722(m, aA)
	a = m.M
	if N == 0 {
		goto I
	}
	if n == 0 {
		goto m
	}
	if K == 0 {
		goto m
	}
	base.MemoryCopy(m, N, l, K)
m:
	Fn12725(m, L)
	a = m.M
	u = N
	goto l
}
func Fn12480(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c int32
	*(*int32)(unsafe.Add(a, uint32(l0))) = l0
	b = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = 16777216
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 16777216
	c = *(*int32)(unsafe.Add(a, _consts[154]))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, _consts[155])) = 8388608
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l0
	return 0
}
func Fn12493(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, b, c, i, g, d, j, r, k, e, s, f, l, t, u int32
	var n, v, h, w, x, o int32
	_, _ = r, w
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if q == 0 {
		goto a
	}
	b = l0 + 12
c:
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == c {
		goto d
	}
	i = c
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if c != c {
		goto c
	}
	g = l0 + 8
f:
	d = *(*int32)(unsafe.Add(a, uint32(g)))
	if d == d {
		goto g
	}
	j = d
h:
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	if d != d {
		goto f
	}
	r = Fn12712(m, g, 2147483647, 0)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k&2147483647 == 0 {
		goto a
	}
	e = k
i:
	s = m.G0
	f = s - 16
	m.G0 = f
	l = -100
j:
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if t != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u != e {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	n = l + 2
	if n != 0 {
		l = n
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if v != e {
		goto b
	}
k:
	h = 0
	w = Fn12711(m, b, e, h, h, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if x == e {
		goto k
	}
b:
	m.G0 = f + 16
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o&2147483647 != 0 {
		e = o
		goto i
	}
a:
	return 0
d:
	i = c | -2147483648
	goto e
g:
	j = d + 1
	goto h
}
func Fn12534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, r, e, b, s, t, g, h, i, j, u, v, k, c, d, l int32
	var n, o, p, f int32
	_ = q
	q = 0
	r = m.G0
	e = r - 400
	m.G0 = e
	b = e + 10
	s = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(s)
	t = *(*int32)(unsafe.Add(a, _consts[157]))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	g = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int32)(unsafe.Add(a, uint32(b)+65)) = g
	h = *(*int32)(unsafe.Add(a, _consts[159]))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = h
	i = *(*int32)(unsafe.Add(a, _consts[160]))
	*(*int32)(unsafe.Add(a, uint32(b)+130)) = i
	j = int32(*(*uint16)(unsafe.Add(a, _consts[161])))
	*(*uint16)(unsafe.Add(a, uint32(b)+134)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(b)+195)) = i
	*(*uint16)(unsafe.Add(a, uint32(b)+199)) = uint16(j)
	u = *(*int32)(unsafe.Add(a, _consts[162]))
	*(*int32)(unsafe.Add(a, uint32(b)+263)) = u
	v = *(*int32)(unsafe.Add(a, _consts[163]))
	*(*int32)(unsafe.Add(a, uint32(b)+260)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+325)) = g
	if l1 != 0 {
		goto b
	}
	f = 0
a:
	m.G0 = e + 400
	return f
b:
	k = 65
	if uint32(l1) < uint32(k) {
		goto c
	}
	c = k
d:
	d = 0
e:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(e+75+d))))
	*(*uint8)(unsafe.Add(a, uint32(l0+d))) = uint8(l)
	if l == 0 {
		o = d
		goto f
	}
	n = d + 1
	if c != n {
		d = n
		goto e
	}
	o = c
f:
	if o == c {
		goto g
	}
	f = 0
	goto a
c:
	c = l1
	goto d
g:
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+c+-1))) = uint8(p)
	f = p
	goto a
}
func Fn12556(m *base.Module, l0 float64) float64 {
	var b, A, n, B, o, p, a, g, q, r, s, c, t, u, j, v float64
	var k, d, w, h, e, x float64
	var y, f, z int64
	var l, i int32
	b = base.F64_abs(l0)
	y = base.I64_reinterpret_f64(l0)
	l = base.I32_wrap_i64(int64(uint64(y)>>52)) & 2047
	if uint32(l) < 1049 {
		goto f
	}
	A = Fn12586(m, b)
	e = base.F64_add(A, float64(0.6931471805599453))
a:
	if y < 0 {
		goto g
	}
	x = e
h:
	return x
f:
	if !(uint32(l) < 1024) {
		n = float64(1)
		B = Fn12586(m, base.F64_add(base.F64_add(b, b), base.F64_div(n, base.F64_add(b, base.F64_sqrt(base.F64_add(base.F64_mul(l0, l0), n))))))
		e = B
		goto a
	}
	if uint32(l) < 997 {
		e = b
		goto a
	}
	o = base.F64_mul(l0, l0)
	p = float64(1)
	a = base.F64_add(b, base.F64_div(o, base.F64_add(base.F64_sqrt(base.F64_add(o, p)), p)))
	f = base.I64_reinterpret_f64(a)
	if 4601133429810003967 < f {
		goto i
	}
	if uint64(f) < 13830554455654793216 {
		goto j
	}
	if base.F64_eq(a, float64(-1)) != 0 {
		w = math.Float64frombits(uint64(0xfff0000000000000))
		goto c
	}
	h = base.F64_div(base.F64_sub(a, a), float64(0))
b:
	e = h
	goto a
c:
	h = w
	goto b
d:
	j = base.F64_div(c, base.F64_add(c, float64(2)))
	v = base.F64_mul(c, base.F64_mul(c, float64(0.5)))
	k = base.F64_mul(j, j)
	d = base.F64_mul(k, k)
	w = base.F64_add(base.F64_mul(t, float64(0.6931471803691238)), base.F64_add(c, base.F64_sub(base.F64_add(base.F64_mul(j, base.F64_add(v, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.15313837699209373)), float64(0.22222198432149784))), float64(0.3999999999940942))), base.F64_mul(k, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(0.14798198605116586)), float64(0.1818357216161805))), float64(0.2857142874366239))), float64(0.6666666666666735)))))), u), v)))
	goto c
e:
	g = base.F64_add(a, float64(1))
	z = base.I64_reinterpret_f64(g)
	i = base.I32_wrap_i64(int64(uint64(z)>>32)) + 614242
	if 1129316351 < uint32(i) {
		r = float64(0)
		goto k
	}
	if 1074790399 < uint32(i) {
		goto l
	}
	q = base.F64_sub(a, base.F64_add(g, float64(-1)))
m:
	r = base.F64_div(q, g)
k:
	s = base.F64_convert_i32_s(int32(uint32(i)>>20) + -1023)
	c = base.F64_add(base.F64_reinterpret_i64(base.I64_extend_i32_u(i&1048575+1072079006)<<32|z&4294967295), float64(-1))
	t = s
	u = base.F64_add(base.F64_mul(s, float64(1.9082149292705877e-10)), r)
	goto d
i:
	if uint64(f) <= 9218868437227405311 {
		goto e
	}
	h = a
	goto b
j:
	if !(2034237440 <= uint32(base.I32_wrap_i64(int64(uint64(f)>>31)))) {
		h = a
		goto b
	}
	if 13822319959671308288 <= uint64(f) {
		goto e
	}
	c = a
	t = float64(0)
	u = float64(0)
	goto d
l:
	q = base.F64_add(base.F64_sub(a, g), float64(1))
	goto m
g:
	x = base.F64_neg(e)
	goto h
}
func Fn12595(m *base.Module, l0 float64) float64 {
	var d int64
	var e int32
	var a, b, f, c, g, h float64
	d = base.I64_reinterpret_f64(l0)
	e = base.I32_wrap_i64(int64(uint64(d)>>52)) & 2047
	if 1074 < uint32(e) {
		h = l0
		goto a
	}
	if 1021 < uint32(e) {
		goto c
	}
	return base.F64_mul(l0, float64(0))
a:
	return h
c:
	a = base.F64_abs(l0)
	b = base.F64_sub(base.F64_add(base.F64_add(a, float64(4.503599627370496e+15)), float64(-4.503599627370496e+15)), a)
	if base.F64_gt(b, float64(0.5)) == 0 {
		goto d
	}
	c = base.F64_add(base.F64_add(a, b), float64(-1))
b:
	if d < 0 {
		goto e
	}
	g = c
f:
	h = g
	goto a
d:
	f = base.F64_add(a, b)
	if base.F64_le(b, float64(-0.5)) == 0 {
		c = f
		goto b
	}
	c = base.F64_add(f, float64(1))
	goto b
e:
	g = base.F64_neg(c)
	goto f
}
func Fn12596(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if l1 < 1024 {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if uint32(l1) <= 4294965304 {
				g = -2960
				if uint32(g) < uint32(l1) {
					h = l1
				} else {
					h = g
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			} else {
				a = d
				b = l1 + 969
			}
		}
	} else {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if 2047 <= uint32(l1) {
			e = 3069
			if uint32(l1) < uint32(e) {
				f = l1
			} else {
				f = e
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f + -2046
		} else {
			a = c
			b = l1 + -1023
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn12636(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, o, b, g, h, i, e, p, j, q, k, f, r, l, n, s int32
	var t, u, c int32
	d = l1
	o = m.G0
	b = o - 16
	m.G0 = b
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(d)
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if g != 0 {
		k = g
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = h + -1 | h
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i&8 == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i | 32
	j = -1
e:
	if j == 0 {
		goto f
	}
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if f == k {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	l = d & 255
	if r == l {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f + 1
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(d)
	c = l
	goto a
f:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = q
	goto b
d:
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = e + p
	j = 0
	goto e
c:
	n = 1
	s = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+15, n)
	a = m.M
	if t != n {
		c = -1
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b)+15)))
	c = u
	goto a
}
func Fn12654(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var c, f, g, h, d, i, j, k, l, n int32
	var b, e, o int64
	_ = j
	if !(uint32(l2) < 3) {
		*(*int32)(unsafe.Add(a, _consts[79])) = 28
		return -1
	}
	if l2 != 1 {
		b = l1
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if c == 0 {
		b = l1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = l1 - base.I64_extend_i32_s(c-f)
a:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g == h {
		goto b
	}
	d = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	j = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, l0, d, d)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if k == 0 {
		return -1
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	o = m.T0[l].(func(*base.Module, int32, int64, int32) int64)(m, l0, b, l2)
	a = m.M
	if !(e <= o) {
		return -1
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = n & -17
	return 0
}
func Fn12660(m *base.Module, l0 int32, l1 int32) int32 {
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
	O = Fn12622(m, l1)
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
	Fn12491(m, q, E, E)
	a = m.M
l:
	return -1
a:
	return s
d:
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[164]))
	L = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if K == 20541328 {
		goto m
	}
	N = Fn12480(m, 20541328)
	a = m.M
m:
	k = *(*int32)(unsafe.Add(a, _consts[165]))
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
	Fn12492(m, b, z, 1)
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
	Fn12491(m, r, H, H)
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
func Fn12664(m *base.Module, l0 int32) int32 {
	f := m.M
	var a, b, c, g, h, t, i, j, k, l, d, n, o, p, q, u int32
	var r, e, s int32
	a = l0
a:
	b = a + 1
	c = int32(*(*int8)(unsafe.Add(f, uint32(a))))
	g = c & 255
	if g == 32 {
		a = b
		goto a
	}
	if 4294967290 < uint32(c+-14) {
		a = b
		goto a
	}
	switch g + -43 {
	case 0:
		h = 1
		goto b
	default:
	case 2:
		goto c
	}
	i = a + 0
	j = c
	k = 1
d:
	l = j + -48
	if 9 < uint32(l) {
		e = 0
		goto e
	}
	d = i + 1
	n = l
	o = 0
f:
	p = 10
	q = o*p - n
	u = int32(*(*int8)(unsafe.Add(f, uint32(d))))
	r = u + -48
	if uint32(r) < uint32(p) {
		d = d + 1
		n = r
		o = q
		goto f
	}
	e = q
e:
	if k != 0 {
		goto g
	}
	s = e
h:
	return s
b:
	t = int32(*(*int8)(unsafe.Add(f, uint32(b))))
	i = b
	j = t
	k = h
	goto d
c:
	h = 0
	goto b
g:
	s = 0 - e
	goto h
}
func Fn12671(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, o, f, c, p, d, g, h, q, l, i, r, b, e, n, s int32
	var j int32
	k = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	o = *(*int32)(unsafe.Add(a, uint32(k)))
	if o != 0 {
		goto c
	}
	f = 20149544
d:
	c = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if p == c {
		b = c
		goto a
	}
	d = 0
	g = f
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		b = d
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if h < 128 {
		goto f
	}
	l = 64
g:
	*(*uint8)(unsafe.Add(a, uint32(q+d))) = uint8(l)
	i = d + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if uint32(i) < uint32(r) {
		d = i
		g = g + 4
		goto e
	}
	b = i
a:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = f + b<<2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + b
	if l2 == 0 {
		j = c
		goto b
	}
	if b == 0 {
		j = c
		goto b
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e + n
	s = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(s)
	j = n
b:
	return j
c:
	f = k
	goto d
f:
	l = h
	goto g
}
func Fn12710(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var d, c, e, f, g, h, i, a, j, k int32
	if l2 == 0 {
	} else {
		d = l2 & 7
		if d == 0 {
			h = l0
			i = l2
		} else {
			c = l0
			e = d
			for {
				*(*int32)(unsafe.Add(b, uint32(c))) = l1
				f = c + 4
				g = e + -1
				if g != 0 {
					c = f
					e = g
					continue
				}
				break
				break
			}
			h = f
			i = l2 & -8
		}
		if uint32(l2) < 8 {
		} else {
			a = h
			j = i
			for {
				*(*int32)(unsafe.Add(b, uint32(a))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+28))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+24))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+20))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+16))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+12))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+8))) = l1
				*(*int32)(unsafe.Add(b, uint32(a+4))) = l1
				k = j + -8
				if k != 0 {
					a = a + 32
					j = k
					continue
				}
				break
				break
			}
		}
	}
	return l0
}
