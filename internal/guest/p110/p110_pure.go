//go:build !arm64 && !amd64

package p110

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p109"
	"math"
	"unsafe"
)

func Fn61(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, h, i, d, j, k, x, y, b, l, f, g, n, o, p, q int32
	var r, z, A, s, c, t, B, u, C, v, D, w, E, F int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	h = 16
	i = 4
	d = *(*int32)(unsafe.Add(a, uint32(e+i)))
	j = *(*int32)(unsafe.Add(a, uint32(d+i)))
	k = j + h
	x = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(x) < uint32(k) {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(d+12)))
	n = d
	o = j
	p = k
	q = y
b:
	*(*int32)(unsafe.Add(a, uint32(n+4))) = p
	r = q + o
	if r != 0 {
		goto c
	}
d:
	z = Fn4136(m)
	a = m.M
	c = z
e:
	if c == 0 {
		return -1
	}
	t = 4
	*(*int32)(unsafe.Add(a, uint32(c+t))) = l3
	B = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	u = B + l1<<2
	C = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 28
	D = *(*int32)(unsafe.Add(a, uint32(C+v)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	w = 8
	E = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	*(*int32)(unsafe.Add(a, uint32(c+w))) = E
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(F+v))) = c
	return 0
c:
	A = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if s == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = s
f:
	c = r
	goto e
a:
	b = Fn2361(m, 8208)
	a = m.M
	if b == 0 {
		goto d
	}
	l = 8
	*(*int32)(unsafe.Add(a, uint32(b+l))) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 8192
	f = b + 16
	*(*int32)(unsafe.Add(a, uint32(b+12))) = f
	*(*int32)(unsafe.Add(a, uint32(d+l))) = b
	g = (b+23)&-8 - f
	*(*int32)(unsafe.Add(a, uint32(b+4))) = g
	n = b
	o = g
	p = g + h
	q = f
	goto b
}
func Fn70(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, c, r, g, s, h, t, u, e, v, b, w, i, x, j, k int32
	var y, z, A, B, f, l, n, o, p, C, d int32
	_ = C
	q = m.G0
	c = q - 16
	m.G0 = c
	r = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if r == 1 {
		d = 0
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != s {
		e = g
		goto b
	}
	h = 0
	t = Fn63(m, l0)
	a = m.M
	if t < h {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = u
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(v+e<<2)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if w == l1 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+24)))
	x = *(*int32)(unsafe.Add(a, uint32(b+20)))
	j = 16
	k = *(*int32)(unsafe.Add(a, uint32(b+j)))
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[0]))
	B = m.G0
	f = B - j
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	l = -5
	if k == l {
		goto e
	}
	n = k + 1
f:
	o = -5
	if i == o {
		goto g
	}
	p = i + 1
h:
	C = Fn88(m, l0, A, y, n, x, p, 17048518, c)
	a = m.M
	m.G0 = f + 16
	d = z
a:
	m.G0 = c + 16
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = h
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e + 1
	d = b
	goto a
e:
	n = l
	goto f
g:
	p = o
	goto h
}
func Fn81(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, q, h, c, i, j, r, s, k, t, l, u, n int32
	var v, d, o, w, x, p, y, z int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+48)))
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
	g = l0 + 16
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if q < 1 {
	} else {
		h = 0
		c = h
		i = h
		for {
			j = 4
			r = *(*int32)(unsafe.Add(a, uint32(l0+j)))
			s = *(*int32)(unsafe.Add(a, uint32(r+c)))
			Fn2364(m, s)
			a = m.M
			k = i + 1
			t = *(*int32)(unsafe.Add(a, uint32(g)))
			if k < t {
				c = c + j
				i = k
				continue
			}
			break
			break
		}
	}
	l = 4
	u = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	Fn2364(m, u)
	a = m.M
	n = l0 + 80
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	if v == 0 {
	} else {
		d = l
		o = 0
		for {
			w = *(*int32)(unsafe.Add(a, uint32(l0+72)))
			x = *(*int32)(unsafe.Add(a, uint32(w+d)))
			Fn2364(m, x)
			a = m.M
			p = o + 1
			y = *(*int32)(unsafe.Add(a, uint32(n)))
			if uint32(p) < uint32(y) {
				d = d + 8
				o = p
				continue
			}
			break
			break
		}
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	Fn2364(m, z)
	a = m.M
	Fn2364(m, l0)
	a = m.M
	return
}
func Fn102(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, b, k, v, w, x, d, l, y, z, i, e, A, n, B, C int32
	var o, D, h, E, p, q, r, f, s, t, F, G, H, I, J, K int32
	var L, c, j, g int32
	u = m.G0
	b = u - 16
	m.G0 = b
	k = 4
	v = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	w = *(*int32)(unsafe.Add(a, uint32(l2+k)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	x = m.G0
	d = x - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
	l = d + 12
	Fn2993(m, l)
	a = m.M
	y = Fn3064(m, l, 16971413, b)
	a = m.M
	if -1 < y {
		z = Fn3010(m, d+12)
		a = m.M
		i = z
	} else {
		Fn2997(m, d+12)
		a = m.M
		i = 0
	}
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
	e = 0
	if i == e {
		g = e
	} else {
		A = *(*int32)(unsafe.Add(a, _consts[1]))
		n = b + 12
		B = *(*int32)(unsafe.Add(a, uint32(n)))
		C = Fn3052(m, A, B, 1)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(n))) = C
		o = l0 + 20
		D = *(*int32)(unsafe.Add(a, uint32(o)))
		h = *(*int32)(unsafe.Add(a, uint32(b)+12))
		E = *(*int32)(unsafe.Add(a, uint32(D+8)))
		p = Fn1566(m, E, h)
		a = m.M
		if p < 0 {
		} else {
			q = *(*int32)(unsafe.Add(a, uint32(h)))
			if 1073741823 < q {
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(h))) = r
				if r != 0 {
				} else {
					Fn2143(m, h)
					a = m.M
				}
			}
		}
		f = *(*int32)(unsafe.Add(a, uint32(b)+12))
		if -1 < p {
			F = *(*int32)(unsafe.Add(a, uint32(l1+20)))
			G = *(*int32)(unsafe.Add(a, uint32(l1+24)))
			H = *(*int32)(unsafe.Add(a, uint32(l2+28)))
			I = *(*int32)(unsafe.Add(a, uint32(l2+32)))
			J = *(*int32)(unsafe.Add(a, uint32(o)))
			if f != 0 {
				c = Fn4697(m, J, 36)
				a = m.M
				if c != 0 {
					*(*int32)(unsafe.Add(a, uint32(c))) = 26
					*(*int32)(unsafe.Add(a, uint32(c+32))) = I
					*(*int32)(unsafe.Add(a, uint32(c+28))) = H
					*(*int32)(unsafe.Add(a, uint32(c+24))) = G
					*(*int32)(unsafe.Add(a, uint32(c+20))) = F
					*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
					*(*int32)(unsafe.Add(a, uint32(c+4))) = f
					j = c
				} else {
					j = 0
				}
			} else {
				K = 0
				L = *(*int32)(unsafe.Add(a, _consts[2]))
				Fn4115(m, L, 16923758)
				a = m.M
				j = K
			}
			g = j
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < s {
				g = e
			} else {
				t = s + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = t
				if t != 0 {
					g = e
				} else {
					Fn2143(m, f)
					a = m.M
					g = e
				}
			}
		}
	}
	m.G0 = b + 16
	return g
}
func Fn103(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, c, i, j, k, l, n, b, o, p, B, C, q, D, E, r int32
	var F, G, s, H, I, t, f, g, u, v, h, w, x, J, K, y int32
	var z, A, d int32
	e = 0
	if l0 == e {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	if c < 1 {
		d = e
		goto a
	}
	i = c & 3
	j = 4
	k = *(*int32)(unsafe.Add(a, uint32(l0+j)))
	l = 0
	if uint32(c) < uint32(j) {
		u = l
		v = l
		goto b
	}
	n = 0
	b = k
	o = n
	p = n
c:
	B = *(*int32)(unsafe.Add(a, uint32(b+12)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	if C == 52 {
		goto d
	}
	q = 1
e:
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	if E == 52 {
		goto f
	}
	r = 1
g:
	F = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G == 52 {
		goto h
	}
	s = 1
i:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	if I == 52 {
		goto j
	}
	t = 1
k:
	f = q + (r + (s + (t + o)))
	g = p + 4
	if c&2147483644 != g {
		b = b + 16
		o = f
		p = g
		goto c
	}
	if i == 0 {
		d = f
		goto a
	}
	u = f
	v = g
b:
	h = k + v<<2
	w = u
	x = i
l:
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 52 {
		goto m
	}
	y = 1
n:
	z = y + w
	A = x + -1
	if A != 0 {
		h = h + 4
		w = z
		x = A
		goto l
	}
	d = z
a:
	return d
d:
	q = 3
	goto e
f:
	r = 3
	goto g
h:
	s = 3
	goto i
j:
	t = 3
	goto k
m:
	y = 3
	goto n
}
func Fn214(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, j, t, u, f, k, v, w, X, x, y, z, A, Y, B, Z int32
	var C, l, aa, ab, ac, n, ad, d, ae, af, D, E, ag, ah, F, ai int32
	var aj, ak, al, G, g, H, am, an, ao, o, ap, I, aq, J, p, ar int32
	var as, e, K, at, L, au, av, q, aw, c, ax, N, ay, az, h, O int32
	var P, aA, Q, r, s, aB, aC, aD, R, S, aE, aF, T, aG, aH, aI int32
	var aJ, U, b, i, V, aK int32
	_ = az
	W = m.G0
	j = W - 16
	m.G0 = j
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	if f != 0 {
		goto i
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Z != 0 {
		i = B
		goto b
	}
	C = l0 + 8
	l = *(*int32)(unsafe.Add(a, uint32(C)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if l != aa {
		n = l
		goto j
	}
	ab = Fn63(m, l0)
	a = m.M
	if ab < 0 {
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = ac
j:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(ad+n<<2)))
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if ae != 1 {
		G = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	D = Fn758(m, af)
	a = m.M
	if D != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
c:
	if g == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	am = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if H != am {
		o = H
		goto m
	}
	an = Fn63(m, l0)
	a = m.M
	if an < 0 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = ao
m:
	ap = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	I = *(*int32)(unsafe.Add(a, uint32(ap+o<<2)))
	aq = *(*int32)(unsafe.Add(a, uint32(I)))
	if aq != 3 {
		J = 0
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o + 1
	J = I
o:
	p = J
p:
	if p == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	i = 20245936
b:
	V = l0 + 88
	aK = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aK + -1
	m.G0 = j + 16
	return i
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	Y = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, Y, 16916446)
	a = m.M
	goto e
i:
	k = m.G0
	v = *(*int32)(unsafe.Add(a, uint32(f+788)))
	w = 8192
	if uint32(v+w) < uint32(k) {
		A = 0
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+792)))
	if X != 0 {
		y = 1
		z = v
		goto r
	}
	Fn3721(m, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(f+788)))
	y = base.B2i32(uint32(k) <= uint32(x+w))
	z = x
r:
	A = y & base.B2i32(uint32(z+-16384) <= uint32(k))
q:
	m.G0 = k
	if A == 0 {
		goto e
	}
	goto d
g:
	*(*int32)(unsafe.Add(a, uint32(C))) = l
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar != 0 {
		i = B
		goto b
	}
	as = m.G0
	e = as - 16
	m.G0 = e
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	at = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if K != at {
		q = K
		goto s
	}
	L = 0
	au = Fn63(m, l0)
	a = m.M
	if au < L {
		goto t
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = av
s:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(aw+q<<2)))
	ax = *(*int32)(unsafe.Add(a, uint32(c)))
	if ax != 1 {
		b = 0
		goto a
	}
	N = 8
	*(*int32)(unsafe.Add(a, uint32(l0+N))) = q + 1
	ay = *(*int32)(unsafe.Add(a, uint32(c+4)))
	az = Fn759(m, ay, e+12, e+N)
	a = m.M
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	if P == h {
		b = h
		goto a
	}
	aA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(e)+8))
	r = P
	s = O + 4
u:
	aB = Fn12684(m, r)
	a = m.M
	if aB != Q {
		goto h
	}
	aC = Fn12686(m, r, aA, Q)
	a = m.M
	if aC != 0 {
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	R = Fn758(m, aD)
	a = m.M
	if R != 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = h
a:
	m.G0 = e + 16
	if b != 0 {
		i = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l
	i = 0
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto c
f:
	g = G
	goto c
l:
	E = Fn74(m, l0, D)
	a = m.M
	if E == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		g = 0
		goto c
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d+12)))
	ah = *(*int32)(unsafe.Add(a, uint32(d+16)))
	F = 20
	ai = *(*int32)(unsafe.Add(a, uint32(d+F)))
	aj = *(*int32)(unsafe.Add(a, uint32(d+24)))
	ak = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	al = Fn3509(m, E, 1, ag, ah, ai, aj, ak)
	a = m.M
	G = al
	goto f
n:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	p = 0
	goto p
t:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = L
	goto a
h:
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if U != 0 {
		r = U
		s = s + 4
		goto u
	}
	b = h
	goto a
v:
	S = Fn74(m, l0, R)
	a = m.M
	if S == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		b = h
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c+12)))
	aF = *(*int32)(unsafe.Add(a, uint32(c+16)))
	T = 20
	aG = *(*int32)(unsafe.Add(a, uint32(c+T)))
	aH = *(*int32)(unsafe.Add(a, uint32(c+24)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+T)))
	aJ = Fn3509(m, S, 1, aE, aF, aG, aH, aI)
	a = m.M
	b = aJ
	goto a
}
func Fn297(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, c, e, q, r, J, s, t, u, v, K, L, w, b, N int32
	var O, P, f, Q, x, R, y, g, S, z, T, U, V, h, W, A int32
	var X, B, i, Y, C, Z, aa, ab, j, ac, D, ad, E, k, ae, F int32
	var af, ag, ah, l, ai, G, aj, H, n, d, I, ak int32
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 0 {
		goto e
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	L = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if L != 0 {
		goto a
	}
	w = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(w)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b != N {
		f = b
		goto f
	}
	O = Fn63(m, l0)
	a = m.M
	if O < 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = P
f:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(Q+f<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R != 22 {
		y = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	y = x
h:
	g = y
i:
	if g != 0 {
		d = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = b
	S = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if S != 0 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != T {
		h = z
		goto j
	}
	U = Fn63(m, l0)
	a = m.M
	if U < 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = V
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(W+h<<2)))
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	if X != 54 {
		B = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	B = A
l:
	i = B
m:
	if i != 0 {
		d = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	Y = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Y != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != Z {
		j = C
		goto n
	}
	aa = Fn63(m, l0)
	a = m.M
	if aa < 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = ab
n:
	ac = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(ac+j<<2)))
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	if ad != 11 {
		E = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	E = D
p:
	k = E
q:
	if k != 0 {
		d = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ae != 0 {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	af = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if F != af {
		l = F
		goto r
	}
	ag = Fn63(m, l0)
	a = m.M
	if ag < 0 {
		goto s
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = ah
r:
	ai = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	G = *(*int32)(unsafe.Add(a, uint32(ai+l<<2)))
	aj = *(*int32)(unsafe.Add(a, uint32(G)))
	if aj != 26 {
		H = 0
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = l + 1
	H = G
t:
	n = H
u:
	if n != 0 {
		d = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = b
a:
	d = 0
b:
	I = l0 + 88
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = ak + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, K, 16916446)
	a = m.M
	goto d
e:
	e = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = 8192
	if uint32(q+r) < uint32(e) {
		v = 0
		goto v
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if J != 0 {
		t = 1
		u = q
		goto w
	}
	Fn3721(m, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c+788)))
	t = base.B2i32(uint32(e) <= uint32(s+r))
	u = s
w:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(e))
v:
	m.G0 = e
	if v == 0 {
		goto d
	}
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto m
o:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	k = 0
	goto q
s:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	n = 0
	goto u
}
func Fn310(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, d, f, l, n, J, o, p, q, r, K, s, L, t, g int32
	var N, O, P, h, Q, u, R, v, w, x, y, S, b, T, z, U int32
	var A, V, B, W, C, D, X, Y, Z, E, aa, F, ab, G, i, ac int32
	var ad, e, H, ae, c, I, af int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	if d != 0 {
		goto g
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	s = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if L != 0 {
		c = s
		goto a
	}
	t = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != N {
		h = g
		goto h
	}
	O = Fn63(m, l0)
	a = m.M
	if O < 0 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = P
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(Q+h<<2)))
	R = *(*int32)(unsafe.Add(a, uint32(u)))
	if R != 35 {
		v = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	v = u
j:
	w = v
k:
	if w == 0 {
		goto f
	}
	x = Fn209(m, l0)
	a = m.M
	if x == 0 {
		goto f
	}
	y = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = Fn4697(m, S, 8)
	a = m.M
	if b == y {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	*(*int32)(unsafe.Add(a, uint32(b+4))) = x
l:
	if b == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T == 0 {
		c = b
		goto a
	}
m:
	z = 0
	U = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if A == z {
		B = z
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = V
n:
	if B == 0 {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
o:
	c = 0
a:
	I = l0 + 88
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	K = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, K, 16916446)
	a = m.M
	goto e
g:
	f = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(d+788)))
	n = 8192
	if uint32(l+n) < uint32(f) {
		r = 0
		goto p
	}
	J = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if J != 0 {
		p = 1
		q = l
		goto q
	}
	Fn3721(m, d)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(d+788)))
	p = base.B2i32(uint32(f) <= uint32(o+n))
	q = o
q:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(f))
p:
	m.G0 = f
	if r == 0 {
		goto e
	}
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = g
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W != 0 {
		c = s
		goto a
	}
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 4000 {
		goto r
	}
	X = Fn4804(m)
	a = m.M
	Y = Fn3720(m, X, 1)
	a = m.M
	if Y == 0 {
		goto s
	}
r:
	Fn94(m, l0)
	a = m.M
s:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Z != 0 {
		e = 0
		goto b
	}
	E = l0 + 8
	aa = *(*int32)(unsafe.Add(a, uint32(E)))
	F = Fn164(m, l0)
	a = m.M
	if F == 0 {
		goto c
	}
	ab = Fn69(m, l0, 11)
	a = m.M
	if ab == 0 {
		goto c
	}
	G = Fn164(m, l0)
	a = m.M
	if G == 0 {
		goto c
	}
	i = Fn110(m, l0, F, G)
	a = m.M
	if i == 0 {
		goto t
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ac == 0 {
		e = i
		goto b
	}
t:
	ad = Fn4116(m)
	a = m.M
	if ad == 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
u:
	e = 0
b:
	H = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ae + -1
	if e != 0 {
		c = e
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g
	goto o
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
	goto k
c:
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	goto u
}
func Fn411(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, k, c, f, l, n, D, o, p, q, r, E, F, s, G, g int32
	var H, t, I, J, K, h, L, b, N, O, u, v, P, Q, w, R int32
	var S, T, U, x, d, y, V, i, W, z, X, A, Y, B, e, C int32
	var Z int32
	j = l0 + 88
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + 1
	if k == 4000 {
		goto d
	}
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	if c != 0 {
		goto g
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	F = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if F != 0 {
		e = 0
		goto a
	}
	s = l0 + 8
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	g = 0
	H = Fn68(m, g, 16, l0, 16968346)
	a = m.M
	if H == g {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if t != I {
		h = t
		goto h
	}
	J = Fn63(m, l0)
	a = m.M
	if J < 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = K
h:
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(L+h<<2)))
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N != 1 {
		x = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = Fn758(m, O)
	a = m.M
	if u != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
c:
	if d == 0 {
		goto b
	}
	y = 0
	V = Fn65(m, y, 34, l0)
	a = m.M
	if V == y {
		goto b
	}
	i = Fn109(m, l0, d, 2)
	a = m.M
	if i == 0 {
		goto k
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if W == 0 {
		e = i
		goto a
	}
k:
	z = 0
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if A == z {
		B = z
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = Y
l:
	if B == 0 {
		e = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
a:
	C = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = Z + -1
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4115(m, E, 16916446)
	a = m.M
	goto e
g:
	f = m.G0
	l = *(*int32)(unsafe.Add(a, uint32(c+788)))
	n = 8192
	if uint32(l+n) < uint32(f) {
		r = 0
		goto m
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if D != 0 {
		p = 1
		q = l
		goto n
	}
	Fn3721(m, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = base.B2i32(uint32(f) <= uint32(o+n))
	q = o
n:
	r = p & base.B2i32(uint32(q+-16384) <= uint32(f))
m:
	m.G0 = f
	if r == 0 {
		goto e
	}
	goto d
b:
	*(*int32)(unsafe.Add(a, uint32(s))) = G
	e = g
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto c
f:
	d = x
	goto c
j:
	v = Fn74(m, l0, u)
	a = m.M
	if v == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	w = 20
	R = *(*int32)(unsafe.Add(a, uint32(b+w)))
	S = *(*int32)(unsafe.Add(a, uint32(b+24)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	U = Fn3509(m, v, 1, P, Q, R, S, T)
	a = m.M
	x = U
	goto f
}
func Fn530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, d, e, f, g, h, i, l, n, j, o, p, q, r, s int32
	var c int32
	_ = s
	k = m.G0
	b = k - 16
	m.G0 = b
	d = Fn523(m, l0, l1, 0)
	a = m.M
	if d != 20200580 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	if 1073741823 < e {
		goto b
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, _consts[5])) = f
	if f != 0 {
		goto b
	}
	Fn2143(m, 20200580)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(g+52)))
	if h == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if i == 0 {
		goto c
	}
	l = m.T0[i].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	c = l
a:
	m.G0 = b + 16
	return c
c:
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = 12
	o = *(*int32)(unsafe.Add(a, uint32(n+j)))
	p = *(*int32)(unsafe.Add(a, uint32(g+j)))
	*(*int32)(unsafe.Add(a, uint32(b))) = 17023755
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = Fn4102(m, r, 17046922, b)
	a = m.M
	c = q
	goto a
}
func Fn589(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var s, e, t, b, g, u, v, h, i, j, k, l, w, n, x, c int32
	var o, p, q, f, r, d int32
	_ = t
	s = m.G0
	e = s - 16
	m.G0 = e
	t = Fn2157(m, l0, 20278284, e+12)
	a = m.M
	b = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if b == 0 {
		goto b
	}
	g = 4
	u = *(*int32)(unsafe.Add(a, uint32(b+g)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&g != 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	if i != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if l == j {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if w != 0 {
		d = j
		goto a
	}
e:
	n = 0
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	c = Fn3051(m, l1)
	a = m.M
	if c == n {
		goto c
	}
	Fn4106(m, k, x, c)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		goto c
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = p
	if p != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	d = n
a:
	m.G0 = e + 16
	return d
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		d = -1
		goto a
	}
	f = -1
	r = q + f
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		d = f
		goto a
	}
	Fn2143(m, b)
	a = m.M
	d = f
	goto a
}
func Fn615(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, c, d, q, r, j, s, t, k, u, v, l, w, x, e int32
	var f, g, n, h, y, z, o, p int32
	if l2 < 1 {
		goto a
	}
	i = l2 & 3
	if uint32(l2) < 4 {
		f = 0
		goto b
	}
	b = 0
c:
	c = l0 + b
	d = l1 + b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	j = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	k = 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(v)
	l = 3
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(x)
	e = b + 4
	if l2&2147483644 != e {
		b = e
		goto c
	}
	if i == 0 {
		goto a
	}
	f = e
b:
	g = l1 + f
	n = i
	h = l0 + f
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	o = 1
	p = n + -1
	if p != 0 {
		g = g + o
		n = p
		h = h + o
		goto d
	}
a:
	return
}
func Fn616(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, c, d, q, r, j, s, t, k, u, v, l, w, x, e int32
	var f, g, n, h, y, z, o, p int32
	if l2 < 1 {
		goto a
	}
	i = l2 & 3
	if uint32(l2) < 4 {
		f = 0
		goto b
	}
	b = 0
c:
	c = l0 + b
	d = l1 + b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(r)
	j = 1
	s = int32(*(*uint8)(unsafe.Add(a, uint32(d+j))))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(c+j))) = uint8(t)
	k = 2
	u = int32(*(*uint8)(unsafe.Add(a, uint32(d+k))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(c+k))) = uint8(v)
	l = 3
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(x)
	e = b + 4
	if l2&2147483644 != e {
		b = e
		goto c
	}
	if i == 0 {
		goto a
	}
	f = e
b:
	g = l1 + f
	n = i
	h = l0 + f
d:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(z)
	o = 1
	p = n + -1
	if p != 0 {
		g = g + o
		n = p
		h = h + o
		goto d
	}
a:
	return
}
func Fn660(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, i, l, G, H, n, o, b, e, I, p, q, r, s, t, J int32
	var j, k, u, K, f, v, w, g, x, y, c, z, L, A, N, B int32
	var O, C, D, E, d, P, Q, R, h int32
	F = m.G0
	i = F - 16
	m.G0 = i
	if l2 != 0 {
		goto h
	}
	C = 255
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if -1 < l1 {
		d = l1
		goto j
	}
	E = D + l1
	if E < 0 {
		goto k
	}
	d = E
j:
	if d < D {
		goto l
	}
k:
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, P, 16930435)
	a = m.M
	h = -1
a:
	m.G0 = i + 16
	return h
h:
	l = i + 12
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if l2 != 0 {
		goto m
	}
	Fn4146(m, 16961948, 604)
	a = m.M
	c = -1
e:
	if c != -1 {
		goto n
	}
	z = 0
	L = *(*int32)(unsafe.Add(a, _consts[3]))
	A = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if A == z {
		B = z
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(A+4)))
	B = N
o:
	if B == 0 {
		goto f
	}
p:
	h = -1
	goto a
f:
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, O, 17039459)
	a = m.M
	goto p
n:
	if uint32(c) < 256 {
		C = c
		goto i
	}
	goto f
m:
	G = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+84)))
	n = H & 16777216
	if n != 0 {
		b = l2
		goto g
	}
	o = Fn506(m, l2)
	a = m.M
	if o != 0 {
		b = o
		goto g
	}
	c = -1
	goto e
g:
	e = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(e) {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+12)))
	g = I * (1 - e&3)
b:
	if n != 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto c
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	c = g
	goto e
q:
	p = 3
	q = int32(uint32(e) >> (uint(p) % 32))
	r = e & p
	s = 1 - r
	t = q<<2 + b
	J = *(*int32)(unsafe.Add(a, uint32(t+8)))
	j = J
	k = t + 4
	u = q + -1
r:
	if 4 <= uint32(j) {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	f = K | j<<30
	v = u + -1
	if 0 < v {
		j = f
		k = k + -4
		u = v
		goto r
	}
	if f < 0 {
		goto s
	}
	g = f * s
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l))) = s
	g = -1
	goto b
s:
	if uint32(r) < 2 {
		goto d
	}
	w = -2147483648
	if f == w {
		g = w
		goto b
	}
	goto d
l:
	if l2 == 0 {
		Q = Fn661(m, l0, d, d+1, 0)
		a = m.M
		h = Q
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*uint8)(unsafe.Add(a, uint32(R+d))) = uint8(C)
	h = 0
	goto a
}
func Fn676(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, N, O, b, j, P, Q, R, S, d, u, T, v, w, x, e int32
	var y, z, A, B, f, k, U, l, n, V, W, o, C, D, g, h int32
	var E, i, X, Y, F, Z, aa, G, ab, ac, p, ad, ae, q, H, I int32
	var r, J, s, af, ag, K, L, t int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(-1 < c) {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, O, 16908882)
		a = m.M
		return N
	}
	b = Fn2146(m, 20153280)
	a = m.M
	if b == 0 {
		return 0
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	if -1 < c {
		goto d
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, Q, 16908936)
	a = m.M
	e = P
a:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	if e != 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		t = j
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		t = j
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return 0
d:
	if c == 0 {
		e = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, S, 16930143)
		a = m.M
		e = R
		goto a
	}
	d = Fn2371(m, c+17)
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20155376
	u = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < u {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = u + 1
g:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(T)
	w = d
h:
	x = w
i:
	e = x
	goto a
f:
	v = Fn4136(m)
	a = m.M
	if v != 0 {
		w = v
		goto h
	}
	x = 0
	goto i
b:
	return t
e:
	A = 20
	B = 16
	f = e + B
	*(*int32)(unsafe.Add(a, uint32(b+A))) = f
	k = 8
	U = *(*int32)(unsafe.Add(a, uint32(e+k)))
	*(*int32)(unsafe.Add(a, uint32(b+k))) = c
	*(*int32)(unsafe.Add(a, uint32(b+B))) = f
	*(*int32)(unsafe.Add(a, uint32(b+12))) = U
	l = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	if n < 1 {
		goto c
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(W)
	o = n + -1
	if o == 0 {
		goto c
	}
	C = 3
	D = o & C
	if uint32(n+-2) < uint32(C) {
		H = 0
		goto j
	}
	g = 0
k:
	h = f + g
	E = 1
	i = l + g
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i+E))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(h+E))) = uint8(Y)
	F = 2
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(i+F))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(h+F))) = uint8(aa)
	G = 3
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(i+G))))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(h+G))) = uint8(ac)
	p = 4
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(i+p))))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(h+p))) = uint8(ae)
	q = g + p
	if o&-4 != q {
		g = q
		goto k
	}
	if D == 0 {
		goto c
	}
	H = q
j:
	I = H + 1
	r = f + I
	J = D
	s = l + I
l:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(r))) = uint8(ag)
	K = 1
	L = J + -1
	if L != 0 {
		r = r + K
		J = L
		s = s + K
		goto l
	}
c:
	t = b
	goto b
}
func Fn680(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, r, g, c, s, t, u, v, d, h, w, i, j, k, e int32
	var l, n, o, f, p, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(-1 < b) {
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, r, 16908882)
		a = m.M
		return q
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	c = Fn2146(m, 20153280)
	a = m.M
	if c == 0 {
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 0
	if -1 < b {
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, t, 16908936)
	a = m.M
	e = s
a:
	*(*int32)(unsafe.Add(a, uint32(c+28))) = e
	if e != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l <= 1073741823 {
		goto e
	}
	return 0
c:
	if b == 0 {
		e = 20269984
		goto a
	}
	if !(uint32(b) < 2147483631) {
		u = 0
		v = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, v, 16930143)
		a = m.M
		e = u
		goto a
	}
	d = Fn2371(m, b+17)
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20155376
	h = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < h {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = h + 1
g:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(d+b+16))) = uint8(w)
	j = d
h:
	k = j
i:
	e = k
	goto a
f:
	i = Fn4136(m)
	a = m.M
	if i != 0 {
		j = i
		goto h
	}
	k = 0
	goto i
d:
	o = 16
	f = e + o
	*(*int32)(unsafe.Add(a, uint32(c+20))) = f
	*(*int32)(unsafe.Add(a, uint32(c+o))) = f
	p = 8
	x = *(*int32)(unsafe.Add(a, uint32(e+p)))
	*(*int32)(unsafe.Add(a, uint32(c+12))) = x
	*(*int32)(unsafe.Add(a, uint32(c+p))) = b
	if b == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	if b == 0 {
		goto b
	}
	base.MemoryCopy(m, f, g, b)
b:
	return c
e:
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if n != 0 {
		return 0
	}
	Fn2143(m, c)
	a = m.M
	return 0
}
func Fn681(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, al, c, p, am, f, g, D, E, F, G, an, H, I, ao, J int32
	var K, ap, q, aq, ar, r, L, h, N, O, P, Q, as, R, S, at int32
	var T, U, au, s, av, aw, t, ax, d, j, ay, az, k, u, aA, b int32
	var aB, V, W, aC, aD, aE, aF, aG, X, v, aH, aI, aJ, Y, Z, aa int32
	var aK, aL, aM, l, w, x, ab, ac, ad, y, z, ae, af, A, n, ag int32
	var ah, B, ai, aj, C, ak, e, aN, o int32
	_ = aG
	i = 0
	al = m.G0
	c = al - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	p = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if uint32(l2+-1) < 3 {
		goto r
	}
	am = Fn4244(m, 16790951, l2, 1, 3)
	a = m.M
	if am == 0 {
		o = i
		goto b
	}
r:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		d = p
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = c + 12
	if g == 20199788 {
		q = 1
		goto c
	}
	E = *(*int32)(unsafe.Add(a, _consts[3]))
	F = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if F != 20190420 {
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(G) {
		goto g
	}
	an = *(*int32)(unsafe.Add(a, uint32(g+12)))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = an * (H - G&3)
	r = H
h:
	if r == 0 {
		o = i
		goto b
	}
	if l2 == 2 {
		d = p
		goto f
	}
	L = 8
	h = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	N = c + L
	if h == 20199788 {
		s = 1
		goto d
	}
	O = *(*int32)(unsafe.Add(a, _consts[3]))
	P = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if P != 20190420 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(Q) {
		goto i
	}
	as = *(*int32)(unsafe.Add(a, uint32(h+12)))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(N))) = as * (R - Q&3)
	t = R
j:
	if t == 0 {
		o = i
		goto b
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = ax
f:
	j = l0 + 24
	ay = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ay + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aA = m.G0
	b = aA - 64
	m.G0 = b
	aB = Fn513(m, f)
	a = m.M
	if aB != 0 {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+4)))
	W = *(*int32)(unsafe.Add(a, uint32(V+48)))
	if W == 0 {
		goto t
	}
	aC = *(*int32)(unsafe.Add(a, uint32(W+132)))
	if aC != 0 {
		goto u
	}
t:
	aD = *(*int32)(unsafe.Add(a, uint32(V+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aD
	aE = 0
	aF = *(*int32)(unsafe.Add(a, _consts[6]))
	aG = Fn4102(m, aF, 17044827, b)
	a = m.M
	e = aE
a:
	m.G0 = b + 64
	aN = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = aN + -1
	o = e
b:
	m.G0 = c + 16
	return o
k:
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, E, ar, 16944509)
	a = m.M
	r = aq
	goto h
c:
	r = q
	goto h
g:
	I = *(*int32)(unsafe.Add(a, uint32(F+48)))
	if I == 0 {
		goto k
	}
	ao = *(*int32)(unsafe.Add(a, uint32(I+132)))
	if ao == 0 {
		goto k
	}
	J = Fn504(m, g, 0)
	a = m.M
	if J != -1 {
		goto l
	}
	K = *(*int32)(unsafe.Add(a, uint32(E+88)))
	if K == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(K+4)))
	if ap != 0 {
		q = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(D))) = J
	q = 1
	goto c
m:
	av = 0
	aw = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, O, aw, 16944509)
	a = m.M
	t = av
	goto j
d:
	t = s
	goto j
i:
	S = *(*int32)(unsafe.Add(a, uint32(P+48)))
	if S == 0 {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(S+132)))
	if at == 0 {
		goto m
	}
	T = Fn504(m, h, 0)
	a = m.M
	if T != -1 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if U == 0 {
		goto n
	}
	au = *(*int32)(unsafe.Add(a, uint32(U+4)))
	if au != 0 {
		s = 0
		goto d
	}
n:
	*(*int32)(unsafe.Add(a, uint32(N))) = T
	s = 1
	goto d
e:
	if k < d {
		y = k
		goto o
	}
	if d <= -1 {
		goto v
	}
	y = d
o:
	z = 0
	ae = u + k
	if z < ae {
		goto w
	}
	af = z
x:
	if u < 0 {
		goto y
	}
	A = u
z:
	n = y - A
	if n < 0 {
		C = z
		goto p
	}
	if l != 0 {
		goto A
	}
	ag = n + 1
	if ag < n {
		goto B
	}
	ah = ag
C:
	C = ah
p:
	ak = Fn1669(m, C)
	a = m.M
	if w != 0 {
		e = ak
		goto a
	}
	Fn514(m, b+16)
	a = m.M
	e = ak
	goto a
s:
	if f != 0 {
		goto D
	}
	Z = 1
	l = Z
	w = Z
	x = b + 63
	goto e
u:
	X = 0
	v = Fn504(m, f, X)
	a = m.M
	if v != -1 {
		goto E
	}
	aH = Fn4116(m)
	a = m.M
	if aH == 0 {
		goto q
	}
	e = X
	goto a
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(v)
	Y = 1
	l = Y
	w = Y
	x = b + 63
	goto e
q:
	aI = 0
	aJ = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, aJ, 17039459)
	a = m.M
	e = aI
	goto a
E:
	if uint32(v) < 256 {
		goto F
	}
	goto q
D:
	aa = 0
	aK = Fn515(m, f, b+16, aa)
	a = m.M
	if aK != 0 {
		e = aa
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	l = aL
	w = 0
	x = aM
	goto e
v:
	ab = d + k
	ac = 0
	if ac < ab {
		goto G
	}
	ad = ac
H:
	y = ad
	goto o
G:
	ad = ab
	goto H
w:
	af = ae
	goto x
y:
	A = af
	goto z
A:
	B = 0
	ai = Fn623(m, az+A, n, x, l, 2147483647, B)
	a = m.M
	if B < ai {
		goto I
	}
	aj = B
J:
	C = aj
	goto p
B:
	ah = 2147483647
	goto C
I:
	aj = ai
	goto J
}
func Fn683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, G, b, h, H, I, c, o, p, q, r, J, s, t, K, u int32
	var v, L, i, N, O, j, w, d, x, y, z, A, P, B, C, Q int32
	var D, E, R, k, S, T, l, U, n, f, V, F, W, X, Y, Z int32
	var aa, g int32
	e = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if uint32(l2+-1) < 3 {
		goto m
	}
	H = Fn4244(m, 16899903, l2, 1, 3)
	a = m.M
	if H == 0 {
		g = e
		goto a
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		n = h
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = b + 12
	if c == 20199788 {
		i = 1
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 20190420 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(r) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+12)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = J * (s - r&3)
	j = s
f:
	if j == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		n = h
		goto d
	}
	w = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	x = b + w
	if d == 20199788 {
		k = 1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if z != 20190420 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(A) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = P * (B - A&3)
	l = B
h:
	if l == 0 {
		g = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = U
d:
	f = l0 + 24
	V = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = V + F
	W = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Z = Fn630(m, W, X, 16899903, I, Y, n, F)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = aa + -1
	g = Z
a:
	m.G0 = b + 16
	return g
i:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, p, O, 16944509)
	a = m.M
	j = N
	goto f
b:
	j = i
	goto f
e:
	t = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if t == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if K == 0 {
		goto i
	}
	u = Fn504(m, c, 0)
	a = m.M
	if u != -1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if v == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if L != 0 {
		i = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	i = 1
	goto b
k:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, y, T, 16944509)
	a = m.M
	l = S
	goto h
c:
	l = k
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if C == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(C+132)))
	if Q == 0 {
		goto k
	}
	D = Fn504(m, d, 0)
	a = m.M
	if D != -1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if E == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if R != 0 {
		k = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	k = 1
	goto c
}
func Fn686(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, I, b, h, J, K, c, o, p, q, r, L, s, t, N, u int32
	var v, O, i, P, Q, j, w, d, x, y, z, A, R, B, C, S int32
	var D, E, T, k, U, V, l, W, n, f, X, F, Y, Z, aa, G int32
	var ab, H, ac, g int32
	e = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if uint32(l2+-1) < 3 {
		goto m
	}
	J = Fn4244(m, 16945976, l2, 1, 3)
	a = m.M
	if J == 0 {
		g = e
		goto a
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		n = h
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = b + 12
	if c == 20199788 {
		i = 1
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 20190420 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(r) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = L * (s - r&3)
	j = s
f:
	if j == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		n = h
		goto d
	}
	w = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	x = b + w
	if d == 20199788 {
		k = 1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if z != 20190420 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(A) {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = R * (B - A&3)
	l = B
h:
	if l == 0 {
		g = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = W
d:
	f = l0 + 24
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = X + F
	Y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = Fn622(m, Y, Z, K, aa, n, F)
	a = m.M
	if G == -2 {
		H = 0
		goto n
	}
	ab = Fn1669(m, G)
	a = m.M
	H = ab
n:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac + -1
	g = H
a:
	m.G0 = b + 16
	return g
i:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, p, Q, 16944509)
	a = m.M
	j = P
	goto f
b:
	j = i
	goto f
e:
	t = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if t == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if N == 0 {
		goto i
	}
	u = Fn504(m, c, 0)
	a = m.M
	if u != -1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if v == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if O != 0 {
		i = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	i = 1
	goto b
k:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, y, V, 16944509)
	a = m.M
	l = U
	goto h
c:
	l = k
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if C == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(C+132)))
	if S == 0 {
		goto k
	}
	D = Fn504(m, d, 0)
	a = m.M
	if D != -1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if E == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if T != 0 {
		k = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	k = 1
	goto c
}
func Fn689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, J, b, h, K, L, c, o, p, q, r, N, s, t, O, u int32
	var v, P, i, Q, R, j, w, d, x, y, z, A, S, B, C, T int32
	var D, E, U, k, V, W, l, X, n, f, Y, F, Z, aa, ab, G int32
	var ac, ad, ae, H, I, af, g int32
	e = 0
	J = m.G0
	b = J - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if uint32(l2+-1) < 3 {
		goto m
	}
	K = Fn4244(m, 16785308, l2, 1, 3)
	a = m.M
	if K == 0 {
		g = e
		goto a
	}
m:
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		n = h
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = b + 12
	if c == 20199788 {
		i = 1
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 20190420 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(r) {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = N * (s - r&3)
	j = s
f:
	if j == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		n = h
		goto d
	}
	w = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	x = b + w
	if d == 20199788 {
		k = 1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if z != 20190420 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(A) {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = S * (B - A&3)
	l = B
h:
	if l == 0 {
		g = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = X
d:
	f = l0 + 24
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(f))) = Y + F
	Z = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+12))
	G = Fn622(m, Z, aa, L, ab, n, F)
	a = m.M
	switch G + 2 {
	case 0:
		H = 0
		goto n
	case 1:
		goto o
	default:
	}
	ae = Fn1669(m, G)
	a = m.M
	H = ae
n:
	I = H
p:
	af = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = af + -1
	g = I
a:
	m.G0 = b + 16
	return g
i:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, p, R, 16944509)
	a = m.M
	j = Q
	goto f
b:
	j = i
	goto f
e:
	t = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if t == 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if O == 0 {
		goto i
	}
	u = Fn504(m, c, 0)
	a = m.M
	if u != -1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if v == 0 {
		goto j
	}
	P = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if P != 0 {
		i = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	i = 1
	goto b
k:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, y, W, 16944509)
	a = m.M
	l = V
	goto h
c:
	l = k
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if C == 0 {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(C+132)))
	if T == 0 {
		goto k
	}
	D = Fn504(m, d, 0)
	a = m.M
	if D != -1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if E == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if U != 0 {
		k = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	k = 1
	goto c
o:
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ad, 16944905)
	a = m.M
	I = ac
	goto p
}
func Fn701(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, I, J, b, k, K, L, N, O, d, s, P, t, u, v, e int32
	var w, x, y, z, f, l, Q, A, g, B, h, i, j, R, S, C int32
	var T, U, D, V, W, E, X, Y, n, o, p, F, q, Z, aa, G int32
	var H, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(-1 < c) {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, J, 16908882)
		a = m.M
		return I
	}
	b = Fn2146(m, 20153280)
	a = m.M
	if b == 0 {
		return 0
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	if -1 < c {
		goto d
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, L, 16908936)
	a = m.M
	e = K
a:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	if e != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		r = k
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		r = k
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return 0
d:
	if c == 0 {
		e = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, O, 16930143)
		a = m.M
		e = N
		goto a
	}
	d = Fn2371(m, c+17)
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20155376
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = s + 1
g:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(P)
	u = d
h:
	v = u
i:
	e = v
	goto a
f:
	t = Fn4136(m)
	a = m.M
	if t != 0 {
		u = t
		goto h
	}
	v = 0
	goto i
b:
	return r
e:
	y = 20
	z = 16
	f = e + z
	*(*int32)(unsafe.Add(a, uint32(b+y))) = f
	l = 8
	Q = *(*int32)(unsafe.Add(a, uint32(e+l)))
	*(*int32)(unsafe.Add(a, uint32(b+l))) = c
	*(*int32)(unsafe.Add(a, uint32(b+z))) = f
	*(*int32)(unsafe.Add(a, uint32(b+12))) = Q
	A = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	if g < 1 {
		goto c
	}
	B = g & 3
	if uint32(g) < 4 {
		o = 0
		goto j
	}
	h = 0
k:
	i = f + h
	j = A + h
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	C = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j+C))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(i+C))) = uint8(U)
	D = 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(i+D))) = uint8(W)
	E = 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+E))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(Y)
	n = h + 4
	if g&2147483644 != n {
		h = n
		goto k
	}
	if B == 0 {
		goto c
	}
	o = n
j:
	p = A + o
	F = B
	q = f + o
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aa)
	G = 1
	H = F + -1
	if H != 0 {
		p = p + G
		F = H
		q = q + G
		goto l
	}
c:
	r = b
	goto b
}
func Fn715(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, H, b, h, I, J, c, o, p, q, r, K, s, t, L, u int32
	var v, N, i, O, P, j, w, d, x, y, z, A, Q, B, C, R int32
	var D, E, S, k, T, U, l, V, n, f, W, X, Y, Z, F, aa int32
	var G, ab, g int32
	e = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if uint32(l2+-1) < 3 {
		goto m
	}
	I = Fn4244(m, 16945975, l2, 1, 3)
	a = m.M
	if I == 0 {
		g = e
		goto a
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		n = h
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = b + 12
	if c == 20199788 {
		i = 1
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 20190420 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(r) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = K * (s - r&3)
	j = s
f:
	if j == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		n = h
		goto d
	}
	w = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	x = b + w
	if d == 20199788 {
		k = 1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if z != 20190420 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(A) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = Q * (B - A&3)
	l = B
h:
	if l == 0 {
		g = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = V
d:
	f = l0 + 24
	W = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = W + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = Fn622(m, X, Y, J, Z, n, -1)
	a = m.M
	if F == -2 {
		G = 0
		goto n
	}
	aa = Fn1669(m, F)
	a = m.M
	G = aa
n:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ab + -1
	g = G
a:
	m.G0 = b + 16
	return g
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, p, P, 16944509)
	a = m.M
	j = O
	goto f
b:
	j = i
	goto f
e:
	t = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if t == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if L == 0 {
		goto i
	}
	u = Fn504(m, c, 0)
	a = m.M
	if u != -1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if v == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if N != 0 {
		i = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	i = 1
	goto b
k:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, y, U, 16944509)
	a = m.M
	l = T
	goto h
c:
	l = k
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if C == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(C+132)))
	if R == 0 {
		goto k
	}
	D = Fn504(m, d, 0)
	a = m.M
	if D != -1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if E == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if S != 0 {
		k = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	k = 1
	goto c
}
func Fn716(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, I, b, h, J, K, c, o, p, q, r, L, s, t, N, u int32
	var v, O, i, P, Q, j, w, d, x, y, z, A, R, B, C, S int32
	var D, E, T, k, U, V, l, W, n, f, X, Y, Z, aa, F, ab int32
	var ac, ad, G, H, ae, g int32
	e = 0
	I = m.G0
	b = I - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if uint32(l2+-1) < 3 {
		goto m
	}
	J = Fn4244(m, 16785284, l2, 1, 3)
	a = m.M
	if J == 0 {
		g = e
		goto a
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		n = h
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = b + 12
	if c == 20199788 {
		i = 1
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 20190420 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(r) {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(c+12)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = L * (s - r&3)
	j = s
f:
	if j == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		n = h
		goto d
	}
	w = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	x = b + w
	if d == 20199788 {
		k = 1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if z != 20190420 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(A) {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = R * (B - A&3)
	l = B
h:
	if l == 0 {
		g = e
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = W
d:
	f = l0 + 24
	X = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = X + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	F = Fn622(m, Y, Z, K, aa, n, -1)
	a = m.M
	switch F + 2 {
	case 0:
		G = 0
		goto n
	case 1:
		goto o
	default:
	}
	ad = Fn1669(m, F)
	a = m.M
	G = ad
n:
	H = G
p:
	ae = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = ae + -1
	g = H
a:
	m.G0 = b + 16
	return g
i:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, p, Q, 16944509)
	a = m.M
	j = P
	goto f
b:
	j = i
	goto f
e:
	t = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if t == 0 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if N == 0 {
		goto i
	}
	u = Fn504(m, c, 0)
	a = m.M
	if u != -1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if v == 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if O != 0 {
		i = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	i = 1
	goto b
k:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, y, V, 16944509)
	a = m.M
	l = U
	goto h
c:
	l = k
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if C == 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(C+132)))
	if S == 0 {
		goto k
	}
	D = Fn504(m, d, 0)
	a = m.M
	if D != -1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if E == 0 {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if T != 0 {
		k = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	k = 1
	goto c
o:
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ac, 16944905)
	a = m.M
	H = ab
	goto p
}
func Fn723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, F, b, h, G, H, c, o, p, q, r, I, s, t, J, u int32
	var v, K, i, L, N, j, w, d, x, y, z, A, O, B, C, P int32
	var D, E, Q, k, R, S, l, T, n, f, U, V, W, X, Y, Z int32
	var g int32
	e = 0
	F = m.G0
	b = F - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	h = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	if uint32(l2+-1) < 3 {
		goto m
	}
	G = Fn4244(m, 16899892, l2, 1, 3)
	a = m.M
	if G == 0 {
		g = e
		goto a
	}
m:
	H = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		n = h
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	o = b + 12
	if c == 20199788 {
		i = 1
		goto b
	}
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if q != 20190420 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(r) {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(c+12)))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(o))) = I * (s - r&3)
	j = s
f:
	if j == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		n = h
		goto d
	}
	w = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	x = b + w
	if d == 20199788 {
		k = 1
		goto c
	}
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if z != 20190420 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(A) {
		goto g
	}
	O = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = 1
	*(*int32)(unsafe.Add(a, uint32(x))) = O * (B - A&3)
	l = B
h:
	if l == 0 {
		g = e
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n = T
d:
	f = l0 + 24
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U + 1
	V = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Y = Fn630(m, V, W, 16899892, H, X, n, -1)
	a = m.M
	Z = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Z + -1
	g = Y
a:
	m.G0 = b + 16
	return g
i:
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, p, N, 16944509)
	a = m.M
	j = L
	goto f
b:
	j = i
	goto f
e:
	t = *(*int32)(unsafe.Add(a, uint32(q+48)))
	if t == 0 {
		goto i
	}
	J = *(*int32)(unsafe.Add(a, uint32(t+132)))
	if J == 0 {
		goto i
	}
	u = Fn504(m, c, 0)
	a = m.M
	if u != -1 {
		goto j
	}
	v = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if v == 0 {
		goto j
	}
	K = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if K != 0 {
		i = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(o))) = u
	i = 1
	goto b
k:
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, y, S, 16944509)
	a = m.M
	l = R
	goto h
c:
	l = k
	goto h
g:
	C = *(*int32)(unsafe.Add(a, uint32(z+48)))
	if C == 0 {
		goto k
	}
	P = *(*int32)(unsafe.Add(a, uint32(C+132)))
	if P == 0 {
		goto k
	}
	D = Fn504(m, d, 0)
	a = m.M
	if D != -1 {
		goto l
	}
	E = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if E == 0 {
		goto l
	}
	Q = *(*int32)(unsafe.Add(a, uint32(E+4)))
	if Q != 0 {
		k = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(x))) = D
	k = 1
	goto c
}
func Fn725(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, Q, R, b, j, S, T, U, V, d, q, W, r, s, t, e int32
	var u, v, w, x, g, k, X, y, h, i, f, z, l, A, B, Y int32
	var C, D, n, E, F, Z, G, H, I, J, K, L, o, N, O, aa int32
	var P, p int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(-1 < c) {
		Q = 0
		R = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, R, 16908882)
		a = m.M
		return Q
	}
	b = Fn2146(m, 20153280)
	a = m.M
	if b == 0 {
		return 0
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = j
	if -1 < c {
		goto d
	}
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, T, 16908936)
	a = m.M
	e = S
a:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	if e != 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		p = j
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		p = j
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return 0
d:
	if c == 0 {
		e = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		U = 0
		V = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, V, 16930143)
		a = m.M
		e = U
		goto a
	}
	d = Fn2371(m, c+17)
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20155376
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < q {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = q + 1
g:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(W)
	s = d
h:
	t = s
i:
	e = t
	goto a
f:
	r = Fn4136(m)
	a = m.M
	if r != 0 {
		s = r
		goto h
	}
	t = 0
	goto i
b:
	return p
e:
	w = 20
	x = 16
	g = e + x
	*(*int32)(unsafe.Add(a, uint32(b+w))) = g
	k = 8
	X = *(*int32)(unsafe.Add(a, uint32(e+k)))
	*(*int32)(unsafe.Add(a, uint32(b+k))) = c
	*(*int32)(unsafe.Add(a, uint32(b+x))) = g
	*(*int32)(unsafe.Add(a, uint32(b+12))) = X
	y = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	if h < 1 {
		goto c
	}
	if h == 1 {
		K = g
		L = y
		goto j
	}
	i = g
	f = y
	z = h & 2147483646
k:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	A = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[13])))
	if A&1 == 0 {
		goto l
	}
	B = 17303312
m:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(B+l))))
	C = Y
n:
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(C)
	D = 1
	n = int32(*(*uint8)(unsafe.Add(a, uint32(f+D))))
	E = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[13])))
	if E&D == 0 {
		goto o
	}
	F = 17303312
p:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(F+n))))
	G = Z
q:
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(G)
	H = 2
	I = i + H
	J = z + -2
	if J != 0 {
		i = I
		f = f + H
		z = J
		goto k
	}
	if h&1 == 0 {
		goto c
	}
	K = I
	L = f + 2
j:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	N = *(*int32)(unsafe.Add(a, uint32(o<<2)+uint32(_consts[13])))
	if N&1 == 0 {
		goto r
	}
	O = 17303312
s:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(O+o))))
	P = aa
t:
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(P)
c:
	p = b
	goto b
l:
	if A&2 == 0 {
		C = l
		goto n
	}
	B = 17303056
	goto m
o:
	if E&2 == 0 {
		G = n
		goto q
	}
	F = 17303056
	goto p
r:
	if N&2 == 0 {
		P = o
		goto t
	}
	O = 17303056
	goto s
}
func Fn727(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, F, G, b, g, H, I, J, K, d, p, L, q, r, s, e int32
	var t, u, v, w, h, i, N, O, x, j, k, y, l, f, z, A int32
	var P, n, B, C, D, E, o int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(-1 < c) {
		F = 0
		G = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, G, 16908882)
		a = m.M
		return F
	}
	b = Fn2146(m, 20153280)
	a = m.M
	if b == 0 {
		return 0
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = g
	if -1 < c {
		goto d
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, I, 16908936)
	a = m.M
	e = H
a:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	if e != 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
		o = g
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if u != 0 {
		o = g
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return 0
d:
	if c == 0 {
		e = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		J = 0
		K = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, K, 16930143)
		a = m.M
		e = J
		goto a
	}
	d = Fn2371(m, c+17)
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20155376
	p = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < p {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = p + 1
g:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	L = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(L)
	r = d
h:
	s = r
i:
	e = s
	goto a
f:
	q = Fn4136(m)
	a = m.M
	if q != 0 {
		r = q
		goto h
	}
	s = 0
	goto i
b:
	return o
e:
	v = 20
	w = 16
	h = e + w
	*(*int32)(unsafe.Add(a, uint32(b+v))) = h
	i = 8
	N = *(*int32)(unsafe.Add(a, uint32(e+i)))
	*(*int32)(unsafe.Add(a, uint32(b+i))) = c
	*(*int32)(unsafe.Add(a, uint32(b+w))) = h
	*(*int32)(unsafe.Add(a, uint32(b+12))) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	x = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	if x < 1 {
		goto j
	}
	j = h
	k = O
	y = x
	l = 0
k:
	f = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	z = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[13])))
	if z&1 == 0 {
		goto l
	}
	if l != 0 {
		n = f
		goto c
	}
	A = 17303312
m:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(A+f))))
	n = P
c:
	B = 1
	C = n
n:
	D = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(C)
	E = y + -1
	if E != 0 {
		j = j + D
		k = k + D
		y = E
		l = B
		goto k
	}
j:
	o = b
	goto b
l:
	if z&2 == 0 {
		B = 0
		C = f
		goto n
	}
	if l == 0 {
		n = f
		goto c
	}
	A = 17303056
	goto m
}
func Fn729(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, I, J, b, k, K, L, N, O, d, s, P, t, u, v, e int32
	var w, x, y, z, f, l, Q, A, g, B, h, i, j, R, S, C int32
	var T, U, D, V, W, E, X, Y, n, o, p, F, q, Z, aa, G int32
	var H, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(-1 < c) {
		I = 0
		J = *(*int32)(unsafe.Add(a, _consts[11]))
		Fn4115(m, J, 16908882)
		a = m.M
		return I
	}
	b = Fn2146(m, 20153280)
	a = m.M
	if b == 0 {
		return 0
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	if -1 < c {
		goto d
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, L, 16908936)
	a = m.M
	e = K
a:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = e
	if e != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		r = k
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		r = k
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return 0
d:
	if c == 0 {
		e = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, O, 16930143)
		a = m.M
		e = N
		goto a
	}
	d = Fn2371(m, c+17)
	a = m.M
	if d == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20155376
	s = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < s {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = s + 1
g:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	P = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(P)
	u = d
h:
	v = u
i:
	e = v
	goto a
f:
	t = Fn4136(m)
	a = m.M
	if t != 0 {
		u = t
		goto h
	}
	v = 0
	goto i
b:
	return r
e:
	y = 20
	z = 16
	f = e + z
	*(*int32)(unsafe.Add(a, uint32(b+y))) = f
	l = 8
	Q = *(*int32)(unsafe.Add(a, uint32(e+l)))
	*(*int32)(unsafe.Add(a, uint32(b+l))) = c
	*(*int32)(unsafe.Add(a, uint32(b+z))) = f
	*(*int32)(unsafe.Add(a, uint32(b+12))) = Q
	A = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	g = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	if g < 1 {
		goto c
	}
	B = g & 3
	if uint32(g) < 4 {
		o = 0
		goto j
	}
	h = 0
k:
	i = f + h
	j = A + h
	R = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(S)
	C = 1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(j+C))))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(i+C))) = uint8(U)
	D = 2
	V = int32(*(*uint8)(unsafe.Add(a, uint32(j+D))))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(V)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(i+D))) = uint8(W)
	E = 3
	X = int32(*(*uint8)(unsafe.Add(a, uint32(j+E))))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(i+E))) = uint8(Y)
	n = h + 4
	if g&2147483644 != n {
		h = n
		goto k
	}
	if B == 0 {
		goto c
	}
	o = n
j:
	p = A + o
	F = B
	q = f + o
l:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aa)
	G = 1
	H = F + -1
	if H != 0 {
		p = p + G
		F = H
		q = q + G
		goto l
	}
c:
	r = b
	goto b
}
func Fn935(m *base.Module, l0 int32) int32 {
	a := m.M
	var aW, b, R, S, aX, aY, aZ, f, g, h, d, e, T, i, U, V int32
	var W, o, j, p, X, Y, Z, q, r, s, aa, ab, t, u, v, w int32
	var x, ac, ad, ae, a0, y, af, ag, z, ah, A, B, ai, aj, ak, C int32
	var D, al, am, E, F, an, G, ao, ap, H, aq, ar, as, at, au, av int32
	var I, J, aw, ax, ay, az, aA, aB, aC, K, L, aD, aE, aF, aG, N int32
	var aH, aI, aJ, aK, a1, O, aL, aM, a2, P, aN, a3, a4, aO, aP, aQ int32
	var a5, aR, k, aS, aT, aU, Q, a6, c, l, a7, a8, a9, n, aV int32
	aW = m.G0
	b = aW - 32
	m.G0 = b
	R = l0 + 36
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	aX = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if S < aX {
		aR = S
		goto c
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if uint32(aZ) <= uint32(aY) {
		aV = 0
		goto d
	}
	f = l0 + 40
	g = l0 + 44
	h = l0 + 48
	d = l0 + 28
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	T = 1
	i = e + T
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	U = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	V = l0 + 16
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = W
	*(*int32)(unsafe.Add(a, uint32(V))) = W + U<<(uint(T)%32)&14 + 2
	o = int32(uint32(U)>>3) & 15
	switch o + -10 {
	case 0, 1, 2:
		goto e
	case 3:
		goto f
	case 4:
		goto g
	case 5:
		goto h
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 2
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = aP
	*(*int32)(unsafe.Add(a, uint32(f))) = aP
	aQ = int32(uint32(aO)>>4) | o<<3
	*(*int32)(unsafe.Add(a, uint32(g))) = aQ
	*(*int32)(unsafe.Add(a, uint32(h))) = aQ + aO&15
a:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	aR = a5
c:
	*(*int32)(unsafe.Add(a, uint32(R))) = aR + 2
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l0 + 48
	k = 245
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	aS = 20
	*(*int32)(unsafe.Add(a, uint32(b+aS))) = l0 + 44
	aT = 16
	*(*int32)(unsafe.Add(a, uint32(b+aT))) = k
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0 + 40
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + aS
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	aU = 17041733
	Q = 0
	a6 = m.G0
	c = a6 - aT
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aU
	l = Fn4647(m, aU, Q)
	a = m.M
	if l < Q {
		n = Q
		goto b
	}
	if l != 0 {
		goto i
	}
	n = 20199788
b:
	m.G0 = c + 16
	aV = n
d:
	m.G0 = b + 32
	return aV
e:
	aM = l0 + 24
	a2 = *(*int32)(unsafe.Add(a, uint32(aM)))
	P = o + a2 + -10
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = P
	*(*int32)(unsafe.Add(a, uint32(aM))) = P
	aN = e + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aN
	*(*int32)(unsafe.Add(a, uint32(f))) = P
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(d))) = e + 3
	*(*int32)(unsafe.Add(a, uint32(g))) = a3
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	*(*int32)(unsafe.Add(a, uint32(h))) = a4
	goto a
f:
	aA = e + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = aA
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	aC = aB & 63
	if aB&64 == 0 {
		N = aC
		goto j
	}
	K = 6
	L = aA
	aD = aC
k:
	aE = L + 1
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = aE
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	aG = int32(int64(aF&63<<(uint(K)%32)) | int64(aD))
	if aF&64 != 0 {
		K = K + 6
		L = aE
		aD = aG
		goto k
	}
	N = aG
j:
	aH = 1
	aI = int32(uint32(N) >> (uint(aH) % 32))
	if N&aH != 0 {
		goto l
	}
	aJ = aI
m:
	aK = l0 + 24
	a1 = *(*int32)(unsafe.Add(a, uint32(aK)))
	O = aJ + a1
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = O
	*(*int32)(unsafe.Add(a, uint32(aK))) = O
	*(*int32)(unsafe.Add(a, uint32(f))) = O
	aL = -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aL
	*(*int32)(unsafe.Add(a, uint32(g))) = aL
	goto a
g:
	p = e + 2
	*(*int32)(unsafe.Add(a, uint32(d))) = p
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	Y = X & 63
	if X&64 == 0 {
		t = Y
		u = p
		goto n
	}
	Z = Y
	q = 6
	r = p
o:
	s = r + 1
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = s
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	ab = int32(int64(aa&63<<(uint(q)%32)) | int64(Z))
	if aa&64 != 0 {
		Z = ab
		q = q + 6
		r = s
		goto o
	}
	t = ab
	u = s
n:
	v = l0 + 28
	w = 1
	x = u + w
	*(*int32)(unsafe.Add(a, uint32(v))) = x
	ac = int32(uint32(t) >> (uint(w) % 32))
	if t&w != 0 {
		goto p
	}
	ad = ac
q:
	ae = l0 + 24
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)))
	y = ad + a0
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = y
	*(*int32)(unsafe.Add(a, uint32(ae))) = y
	af = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	ag = af & 63
	if af&64 == 0 {
		ak = ag
		C = x
		goto r
	}
	z = 6
	ah = ag
	A = x
s:
	B = A + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = B
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	aj = int32(int64(ai&63<<(uint(z)%32)) | int64(ah))
	if ai&64 != 0 {
		z = z + 6
		ah = aj
		A = B
		goto s
	}
	ak = aj
	C = B
r:
	D = C + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = D
	*(*int32)(unsafe.Add(a, uint32(f))) = ak + y
	al = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	am = al & 63
	if al&64 == 0 {
		H = D
		aq = am
		goto t
	}
	E = D
	F = 6
	an = am
u:
	G = E + 1
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = G
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	ap = int32(int64(ao&63<<(uint(F)%32)) | int64(an))
	if ao&64 != 0 {
		E = G
		F = F + 6
		an = ap
		goto u
	}
	H = G
	aq = ap
t:
	ar = l0 + 28
	as = H + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	*(*int32)(unsafe.Add(a, uint32(g))) = aq + -1
	at = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	au = at & 63
	if at&64 == 0 {
		az = au
		goto v
	}
	av = au
	I = 6
	J = as
w:
	aw = J + 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = aw
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	ay = int32(int64(ax&63<<(uint(I)%32)) | int64(av))
	if ax&64 != 0 {
		av = ay
		I = I + 6
		J = aw
		goto w
	}
	az = ay
v:
	*(*int32)(unsafe.Add(a, uint32(h))) = az + -1
	goto a
h:
	j = -1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = j
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	goto a
p:
	ad = 0 - ac
	goto q
l:
	aJ = 0 - aI
	goto m
i:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a7
	if l == 1 {
		a8 = Fn4648(m, c+8, c+4)
		a = m.M
		n = a8
		goto b
	}
	a9 = Fn4649(m, c+8, c+4, 0, l)
	a = m.M
	n = a9
	goto b
}
func Fn958(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, i, d, l, n, o, x, y, g, z, A, B, e, j, p, C int32
	var D, E, F, G, H, c, q, h, I, r, J, s, K, t, L, N int32
	var O, P, f, u, v, k, b int32
	w = m.G0
	i = w - 16
	m.G0 = i
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		o = l1
		goto e
	}
b:
	d = 0
	l = 1
	n = Fn4243(m, l1, l2, d, l3, 20159044, l, l, d, d, i+12)
	a = m.M
	if n == d {
		b = d
		goto a
	}
	o = n
e:
	x = *(*int32)(unsafe.Add(a, uint32(o)))
	y = m.G0
	g = y - 16
	m.G0 = g
	z = Fn1652(m, x, g+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if A == 0 {
		e = z
		goto f
	}
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, B, 16791302)
	a = m.M
	e = -1
f:
	m.G0 = g + 16
	if e == -1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	p = 4
	C = *(*int32)(unsafe.Add(a, uint32(j+p)))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if D&p != 0 {
		goto h
	}
	Fn4146(m, 16962061, 107)
	a = m.M
	c = 0
c:
	if c != 0 {
		goto i
	}
	b = 0
a:
	m.G0 = i + 16
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
	b = k
	goto a
g:
	h = 0
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(I+88)))
	if r == h {
		s = h
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = J
j:
	if s != 0 {
		b = h
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	t = 4
	L = *(*int32)(unsafe.Add(a, uint32(K+t)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&t != 0 {
		goto k
	}
	Fn4146(m, 16962061, 107)
	a = m.M
	f = 0
l:
	if f == 0 {
		b = h
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		b = f
		goto a
	}
	v = u
	k = f
	goto d
i:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q < 1073741824 {
		v = q
		k = c
		goto d
	}
	b = c
	goto a
h:
	if e < 0 {
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if e < E {
		goto n
	}
m:
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, G, 16930677)
	a = m.M
	c = F
	goto c
n:
	H = *(*int32)(unsafe.Add(a, uint32(j+e<<2+16)))
	c = H
	goto c
k:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, P, 16930677)
	a = m.M
	f = O
	goto l
}
func Fn989(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, f, j, c, e, k, l, d, n, o, g, b, h int32
	var p, q float64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i != 20159388 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return h
c:
	p = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	q = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if e == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = l + -1
	b = e
b:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = p
	*(*float64)(unsafe.Add(a, uint32(b+8))) = q
	h = b
	goto a
d:
	d = Fn2371(m, 24)
	a = m.M
	if d == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = Fn1131(m, n)
		a = m.M
		return o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20159388
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < g {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = g + 1
	b = d
	goto b
}
func Fn995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, f, j, c, e, k, l, d, n, o, g, b, h int32
	var p, q float64
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i != 20159388 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < f {
		h = l0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = f + 1
	return l0
a:
	return h
c:
	p = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	q = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	j = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14])))
	if e == j {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[14]))) = k
	l = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[16]))) = l + -1
	b = e
b:
	Fn2196(m, b)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(b+16))) = p
	*(*float64)(unsafe.Add(a, uint32(b+8))) = q
	h = b
	goto a
d:
	d = Fn2371(m, 24)
	a = m.M
	if d == 0 {
		n = *(*int32)(unsafe.Add(a, _consts[3]))
		o = Fn1131(m, n)
		a = m.M
		return o
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20159388
	g = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < g {
		b = d
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = g + 1
	b = d
	goto b
}
func Fn1133(m *base.Module, l0 int32) {
	a := m.M
	var k, l, i, L, n, o, p, q, N, O, r, P, Q, s, b, t int32
	var u, v, c, w, x, y, d, z, A, B, e, C, D, E, f, F int32
	var G, H, g, I, J, j, R, S, h, K, T, U int32
	k = 0
	l = -4
	i = l0 + l
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	n = L & l
	o = l0 + -8
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n))) = p
	q = p + 4
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = N&3 | n
	*(*int32)(unsafe.Add(a, uint32(o))) = k
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	r = O + 3824
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = P + -1
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = Q & 1
	s = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(s)))
	if b == k {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = u
			if u != 0 {
			} else {
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	v = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(v)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = x
			if x != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	y = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(y)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = A
			if A != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	B = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(B)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
		C = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < C {
		} else {
			D = C + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = D
			if D != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	E = l0 + 28
	f = *(*int32)(unsafe.Add(a, uint32(E)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		F = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = G
			if G != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	H = l0 + 24
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = J
			if J != 0 {
			} else {
				Fn2143(m, g)
				a = m.M
			}
		}
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = *(*int32)(unsafe.Add(a, _consts[4]))
	if j == R {
		h = *(*int32)(unsafe.Add(a, _consts[1]))
		K = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17])))
		if 15 < K {
			U = *(*int32)(unsafe.Add(a, uint32(j+160)))
			m.T0[U].(func(*base.Module, int32))(m, l0)
			a = m.M
			return
		}
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[17]))) = K + 1
		T = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18])))
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = T
		*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[18]))) = l0
		return
	}
	S = *(*int32)(unsafe.Add(a, uint32(j+160)))
	m.T0[S].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ay, az, A, b, B, aA, C, aB, D, aC, c, E, d, F, aD, G int32
	var aE, H, aF, e, I, f, J, aG, K, aH, L, aI, g, N, h, O int32
	var aJ, P, aK, Q, aL, i, R, j, S, aM, T, aN, U, aO, k, V int32
	var l, W, aP, X, aQ, Y, aR, n, Z, o, aa, aS, ab, aT, ac, aU int32
	var p, ad, q, ae, aV, af, aW, ag, aX, r, ah, s, ai, aY, aj, aZ int32
	var ak, a0, t, al, u, am, a1, an, a2, ao, a3, v, ap, w, aq, a4 int32
	var ar, a5, as, a6, x, at, y, au, a7, av, a8, aw, a9, z, ba, bb int32
	var ax, bc int32
	ay = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay+87))))
	if az&16 == 0 {
		goto a
	}
	A = 16966251
	b = 0
	B = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if B&64 == b {
		c = b
		goto b
	}
	aA = Fn12684(m, A)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aA != C {
		c = b
		goto b
	}
	if B&32 == 0 {
		goto n
	}
	D = l1 + 20
o:
	aC = Fn12674(m, D, A, C)
	a = m.M
	c = base.B2i32(aC == 0)
b:
	if c != 0 {
		goto a
	}
	E = 16964734
	d = 0
	F = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if F&64 == d {
		e = d
		goto c
	}
	aD = Fn12684(m, E)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aD != G {
		e = d
		goto c
	}
	if F&32 == 0 {
		goto p
	}
	H = l1 + 20
q:
	aF = Fn12674(m, H, E, G)
	a = m.M
	e = base.B2i32(aF == 0)
c:
	if e != 0 {
		goto a
	}
	I = 16964721
	f = 0
	J = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if J&64 == f {
		g = f
		goto d
	}
	aG = Fn12684(m, I)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aG != K {
		g = f
		goto d
	}
	if J&32 == 0 {
		goto r
	}
	L = l1 + 20
s:
	aI = Fn12674(m, L, I, K)
	a = m.M
	g = base.B2i32(aI == 0)
d:
	if g != 0 {
		goto a
	}
	N = 16965866
	h = 0
	O = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if O&64 == h {
		i = h
		goto e
	}
	aJ = Fn12684(m, N)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aJ != P {
		i = h
		goto e
	}
	if O&32 == 0 {
		goto t
	}
	Q = l1 + 20
u:
	aL = Fn12674(m, Q, N, P)
	a = m.M
	i = base.B2i32(aL == 0)
e:
	if i != 0 {
		goto a
	}
	R = 16966780
	j = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if S&64 == j {
		k = j
		goto f
	}
	aM = Fn12684(m, R)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aM != T {
		k = j
		goto f
	}
	if S&32 == 0 {
		goto v
	}
	U = l1 + 20
w:
	aO = Fn12674(m, U, R, T)
	a = m.M
	k = base.B2i32(aO == 0)
f:
	if k != 0 {
		goto a
	}
	V = 16966192
	l = 0
	W = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if W&64 == l {
		n = l
		goto g
	}
	aP = Fn12684(m, V)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aP != X {
		n = l
		goto g
	}
	if W&32 == 0 {
		goto x
	}
	Y = l1 + 20
y:
	aR = Fn12674(m, Y, V, X)
	a = m.M
	n = base.B2i32(aR == 0)
g:
	if n != 0 {
		goto a
	}
	Z = 16968041
	o = 0
	aa = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aa&64 == o {
		p = o
		goto h
	}
	aS = Fn12684(m, Z)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aS != ab {
		p = o
		goto h
	}
	if aa&32 == 0 {
		goto z
	}
	ac = l1 + 20
A:
	aU = Fn12674(m, ac, Z, ab)
	a = m.M
	p = base.B2i32(aU == 0)
h:
	if p != 0 {
		goto a
	}
	ad = 16965927
	q = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ae&64 == q {
		r = q
		goto i
	}
	aV = Fn12684(m, ad)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aV != af {
		r = q
		goto i
	}
	if ae&32 == 0 {
		goto B
	}
	ag = l1 + 20
C:
	aX = Fn12674(m, ag, ad, af)
	a = m.M
	r = base.B2i32(aX == 0)
i:
	if r != 0 {
		goto a
	}
	ah = 16966161
	s = 0
	ai = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ai&64 == s {
		t = s
		goto j
	}
	aY = Fn12684(m, ah)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if aY != aj {
		t = s
		goto j
	}
	if ai&32 == 0 {
		goto D
	}
	ak = l1 + 20
E:
	a0 = Fn12674(m, ak, ah, aj)
	a = m.M
	t = base.B2i32(a0 == 0)
j:
	if t != 0 {
		goto a
	}
	al = 16966261
	u = 0
	am = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if am&64 == u {
		v = u
		goto k
	}
	a1 = Fn12684(m, al)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a1 != an {
		v = u
		goto k
	}
	if am&32 == 0 {
		goto F
	}
	ao = l1 + 20
G:
	a3 = Fn12674(m, ao, al, an)
	a = m.M
	v = base.B2i32(a3 == 0)
k:
	if v != 0 {
		goto a
	}
	ap = 16964780
	w = 0
	aq = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aq&64 == w {
		x = w
		goto l
	}
	a4 = Fn12684(m, ap)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a4 != ar {
		x = w
		goto l
	}
	if aq&32 == 0 {
		goto H
	}
	as = l1 + 20
I:
	a6 = Fn12674(m, as, ap, ar)
	a = m.M
	x = base.B2i32(a6 == 0)
l:
	if x != 0 {
		goto a
	}
	at = 16967858
	y = 0
	au = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if au&64 == y {
		z = y
		goto m
	}
	a7 = Fn12684(m, at)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if a7 != av {
		z = y
		goto m
	}
	if au&32 == 0 {
		goto J
	}
	aw = l1 + 20
K:
	a9 = Fn12674(m, aw, at, av)
	a = m.M
	z = base.B2i32(a9 == 0)
m:
	if z == 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		bb = Fn2166(m, ba, l1)
		a = m.M
		return bb
	}
a:
	ax = 0
	bc = Fn2160(m, l0, l1, ax, ax)
	a = m.M
	return bc
n:
	aB = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	D = aB
	goto o
p:
	aE = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	H = aE
	goto q
r:
	aH = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	L = aH
	goto s
t:
	aK = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Q = aK
	goto u
v:
	aN = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	U = aN
	goto w
x:
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	Y = aQ
	goto y
z:
	aT = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ac = aT
	goto A
B:
	aW = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ag = aW
	goto C
D:
	aZ = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ak = aZ
	goto E
F:
	a2 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ao = a2
	goto G
H:
	a5 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	as = a5
	goto I
J:
	a8 = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	aw = a8
	goto K
}
func Fn1242(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, d, S, i, j, f, T, k, e, v, U, V, w, x, y, z int32
	var s, A, W, B, g, C, D, E, F, X, Y, l, G, H, h, I int32
	var Z, aa, J, ab, K, ac, L, ad, ae, af, ag, N, t, ah, b, n int32
	var ai, aj, ak, o, al, O, P, Q, u, am, c, p, an, ao, ap, q int32
	var r int32
	var aq int64
	R = m.G0
	d = R - 32
	m.G0 = d
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+24))))
	if S != 1 {
		goto h
	}
	i = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	T = m.G0
	k = T - 16
	m.G0 = k
	e = Fn2624(m, 20180252, i)
	a = m.M
	if e == i {
		goto a
	}
	v = 4
	U = *(*int32)(unsafe.Add(a, uint32(f+v)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(U+87))))
	if V&v != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	w = Fn2571(m, 1, k)
	a = m.M
	if w != 0 {
		s = w
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
a:
	g = 0
j:
	m.G0 = k + 16
	if g == 0 {
		r = i
		goto c
	}
	C = Fn570(m, g)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E != 0 {
		goto f
	}
	Fn2143(m, g)
	a = m.M
f:
	if C == 0 {
		r = i
		goto c
	}
	F = 20296428
	X = 0
	Y = m.G0
	l = Y - 16
	m.G0 = l
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	H = *(*int32)(unsafe.Add(a, uint32(G+56)))
	if H == X {
		goto k
	}
	h = H
l:
	I = int32(*(*int8)(unsafe.Add(a, uint32(h+38))))
	if 2 < I {
		goto m
	}
	if I == 1 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h+28)))
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	J = aa & -2
	ab = *(*int32)(unsafe.Add(a, uint32(J+120)))
	if uint32(J+ab<<1+128) <= uint32(Z) {
		goto g
	}
m:
	K = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if K != 0 {
		h = K
		goto l
	}
k:
	ac = *(*int32)(unsafe.Add(a, uint32(G+8)))
	L = ac + 3844
n:
	ad = *(*int32)(unsafe.Add(a, uint32(L)))
	ae = Fn507(m, ad, F, l+12)
	a = m.M
	if ae != 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4110(m, af, F)
	a = m.M
o:
	ag = *(*int32)(unsafe.Add(a, uint32(l)+12))
	m.G0 = l + 16
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	N = 17038945
	t = 0
	ah = m.G0
	b = ah - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = N
	n = Fn4647(m, N, t)
	a = m.M
	if n < t {
		o = t
		goto d
	}
	if n != 0 {
		goto p
	}
	o = 20199788
d:
	m.G0 = b + 16
	r = o
c:
	m.G0 = d + 32
	return r
h:
	aq = *(*int64)(unsafe.Add(a, uint32(l0+4)))
	al = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = al
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aq
	O = 17038819
	P = 16
	Q = d + P
	u = 0
	am = m.G0
	c = am - P
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = O
	p = Fn4647(m, O, u)
	a = m.M
	if p < u {
		q = u
		goto e
	}
	if p != 0 {
		goto q
	}
	q = 20199788
e:
	m.G0 = c + 16
	r = q
	goto c
b:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
r:
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+12))) = s
	*(*int32)(unsafe.Add(a, uint32(e+8))) = j
	W = Fn852(m, j)
	a = m.M
	if W != 0 {
		goto s
	}
	B = 0
t:
	*(*int32)(unsafe.Add(a, uint32(e+28))) = B
	g = e
	goto j
i:
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		s = f
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = z + 1
	s = f
	goto b
s:
	B = 460
	goto t
g:
	L = h + 16
	goto n
p:
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ai
	if n == 1 {
		aj = Fn4648(m, b+8, b+4)
		a = m.M
		o = aj
		goto d
	}
	ak = Fn4649(m, b+8, b+4, 0, n)
	a = m.M
	o = ak
	goto d
q:
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = an
	if p == 1 {
		ao = Fn4648(m, c+8, c+4)
		a = m.M
		q = ao
		goto e
	}
	ap = Fn4649(m, c+8, c+4, 0, p)
	a = m.M
	q = ap
	goto e
}
func Fn1264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, h, i, c, q, j, k, l, n, o, p, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	f = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	c = l0 + 36
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if q == 5 {
		goto f
	}
	j = Fn4185(m, c, l1, l2)
	a = m.M
	if j == 0 {
		goto b
	}
	b = j
a:
	return b
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	b = 0
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k == 1 {
		goto b
	}
	l = 3
	if k&l == l {
		goto b
	}
	n = Fn4193(m, c, l1, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
	goto b
	goto b
}
func Fn1273(m *base.Module, l0 int32) {
	a := m.M
	var f, g, d, z, h, i, j, k, A, B, l, C, D, n, b, o int32
	var p, c, q, E, F, r, s, e, t, G, u, H, v, I, J, w int32
	var K, L, x, y int32
	f = 0
	g = -4
	d = l0 + g
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	h = z & g
	i = l0 + -8
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = j + 4
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A&3 | h
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	l = B + 3824
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D & 1
	n = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	if b == f {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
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
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20])))
	if 79 < uint32(q) {
		F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		r = *(*int32)(unsafe.Add(a, uint32(F+84)))
		s = l0 + -8
		e = *(*int32)(unsafe.Add(a, uint32(s)))
		if e == 0 {
		} else {
			t = -4
			G = *(*int32)(unsafe.Add(a, uint32(l0+t)))
			u = G & t
			*(*int32)(unsafe.Add(a, uint32(u))) = e
			H = 0
			*(*int32)(unsafe.Add(a, uint32(s))) = H
			v = e + 4
			I = *(*int32)(unsafe.Add(a, uint32(v)))
			*(*int32)(unsafe.Add(a, uint32(v))) = I&3 | u
			J = *(*int32)(unsafe.Add(a, _consts[1]))
			w = J + 3824
			K = *(*int32)(unsafe.Add(a, uint32(w)))
			*(*int32)(unsafe.Add(a, uint32(w))) = K + -1
		}
		L = *(*int32)(unsafe.Add(a, _consts[1]))
		x = L + 3752
		y = *(*int32)(unsafe.Add(a, uint32(x)))
		if y < 1 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(x))) = y + -1
		}
		Fn2374(m, l0+(r<<17>>31-base.B2i32(r&24 != 0))<<3)
		a = m.M
		return
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = q + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = l0
	return
}
func Fn1306(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, n, o, p, f, c, g, b, h, d, i, j, k, l int32
	e = l0 + 32
	n = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if n != 0 {
		return 0
	}
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(o)
	p = 0
	f = *(*int32)(unsafe.Add(a, _consts[3]))
	c = *(*int32)(unsafe.Add(a, uint32(f+132)))
	if c == p {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = g + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = c
c:
	b = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if b == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
e:
	d = Fn861(m, b, l0)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		goto b
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	if d != 0 {
		goto f
	}
	return 1
a:
	return 0
f:
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	if l != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
	goto a
}
func Fn1382(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Y, E, g, Z, aa, ab, c, ac, ad, ae, F, af, b, ag, h, ah int32
	var i, ai, G, j, aj, t, d, H, I, J, K, u, L, N, O, v int32
	var P, Q, ak, e, R, al, am, an, w, k, x, y, z, l, S, n int32
	var o, A, p, B, C, D, q, T, r, s, ao, ap, U, V, aq, ar int32
	var W, as, X, f int32
	_ = af
	Y = m.G0
	E = 16
	g = Y - E
	m.G0 = g
	Z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if aa&E != 0 {
		goto g
	}
	ab = m.G0
	c = ab - 16
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, _consts[6]))
	if l1 != 20199788 {
		goto h
	}
	F = 16921210
i:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
	*(*int32)(unsafe.Add(a, uint32(c))) = 16965621
	af = Fn4102(m, ac, 16849158, c)
	a = m.M
	m.G0 = c + 16
	f = 0
c:
	m.G0 = g + 16
	return f
g:
	b = Fn3113(m, l1, g+12)
	a = m.M
	if b != 0 {
		goto j
	}
	f = 0
	goto c
h:
	ad = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+12)))
	F = ae
	goto i
j:
	if b&3 == 0 {
		d = b
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if ag != 0 {
		goto k
	}
	R = b - b
l:
	al = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if R != al {
		am = 0
		an = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, an, 16868217)
		a = m.M
		f = am
		goto c
	}
	w = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k == 0 {
		n = w
		o = k
		goto d
	}
	if k != w&255 {
		n = w
		o = k
		goto d
	}
	x = b + 1
	y = 16927374
m:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if l == 0 {
		n = z
		o = l
		goto d
	}
	S = 1
	if l == z&255 {
		x = x + S
		y = y + S
		goto m
	}
	n = z
	o = l
d:
	if o-n&255 == 0 {
		goto f
	}
	A = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if p == 0 {
		r = A
		s = p
		goto e
	}
	if p != A&255 {
		r = A
		s = p
		goto e
	}
	B = b + 1
	C = 16802751
n:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if q == 0 {
		r = D
		s = q
		goto e
	}
	T = 1
	if q == D&255 {
		B = B + T
		C = C + T
		goto n
	}
	r = D
	s = q
e:
	if s-r&255 == 0 {
		goto f
	}
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, ap, 17043752)
	a = m.M
	f = ao
	goto c
b:
	R = e - b
	goto l
a:
	H = d + -5
	I = d + -4
o:
	J = 4
	K = H + J
	u = I + J
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = u
		goto o
	}
	O = K
	v = u
p:
	P = 1
	Q = O + P
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if ak != 0 {
		O = Q
		v = v + P
		goto p
	}
	e = Q
	goto b
k:
	h = b + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ah == 0 {
		e = h
		goto b
	}
	i = b + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ai == 0 {
		e = i
		goto b
	}
	G = 3
	j = b + G
	if j&G == 0 {
		d = j
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if aj == 0 {
		e = j
		goto b
	}
	t = b + 4
	if t&3 != 0 {
		e = t
		goto b
	}
	d = t
	goto a
f:
	U = 16891641
	V = Fn12684(m, U)
	a = m.M
	if -1 < V {
		goto q
	}
	aq = 0
	ar = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, ar, 16901505)
	a = m.M
	X = aq
r:
	f = X
	goto c
q:
	W = 0
	as = Fn3049(m, U, V, 1, W, W)
	a = m.M
	X = as
	goto r
}
func Fn1390(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, p, q, r, F, e, f, g, G, H, s, c, t, u int32
	var v, w, x, h, y, I, z, J, b, i, K, L, N, O, j, A int32
	var B, k, C, D, E, d int32
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l != 20184736 {
		goto e
	}
	n = 8
	o = *(*int32)(unsafe.Add(a, uint32(l1+n)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+n)))
	switch l2 + -2 {
	case 0:
		goto f
	case 1:
		goto g
	default:
		d = 20200580
	}
a:
	return d
e:
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if F&32 != 0 {
		goto h
	}
	return 20200580
g:
	if p != o {
		goto i
	}
	r = 20151784
j:
	return r
f:
	if p == o {
		goto k
	}
	q = 20151784
l:
	return q
k:
	q = 20151768
	goto l
i:
	r = 20151768
	goto j
h:
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24])))
	if g == e {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[24]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[25]))) = H + -1
	Fn2196(m, g)
	a = m.M
	c = g
n:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	h = c + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = h
	y = c + -4
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | I&3
	*(*int32)(unsafe.Add(a, uint32(c+28))) = t
	*(*int32)(unsafe.Add(a, uint32(c+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(c+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(c+8))) = t
	z = u + 3824
	J = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = h
	b = c
o:
	if b == 0 {
		d = e
		goto a
	}
	if b == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l0 == 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if K&536870912 != 0 {
		goto q
	}
p:
	if i == 20194384 {
		goto r
	}
	L = Fn2626(m, i, 20194384)
	a = m.M
	if L == 0 {
		goto b
	}
r:
	N = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, N, 16792923)
	a = m.M
	j = -1
c:
	if -1 < j {
		goto s
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		d = e
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B == 0 {
		E = e
		goto d
	}
	d = e
	goto a
m:
	s = Fn4219(m, 20191392)
	a = m.M
	if s != 0 {
		c = s
		goto n
	}
	Fn1776(m, 20194596)
	a = m.M
	b = 0
	goto o
d:
	Fn2143(m, b)
	a = m.M
	d = E
	goto a
s:
	k = Fn2158(m, b, l1, l2)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		d = k
		goto a
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		d = k
		goto a
	}
	E = k
	goto d
q:
	O = Fn1824(m, b, l0, 1, 0)
	a = m.M
	j = O
	goto c
b:
	Fn4146(m, 16961811, 4369)
	a = m.M
	j = -1
	goto c
}
func Fn1457(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, q, g, h, i, j, r, s, k, t, u, b, l, n int32
	var c, o, p, v, w int32
	e = 0
	f = -4
	d = l0 + f
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	g = q & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	k = s + 3824
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t + -1
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u & 1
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
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1462(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, c, aq, i, H, ar, as, at, au, av, j, I, aw, u, J, ax int32
	var ay, az, aA, f, aB, k, K, L, d, e, aC, aD, N, aE, aF, aG int32
	var aH, aI, aJ, O, P, v, Q, R, S, w, x, aK, aL, T, U, g int32
	var h, l, V, W, X, Y, n, aM, b, Z, aN, aa, y, z, ab, ac int32
	var o, A, ad, aO, ae, B, C, af, ag, p, ah, aP, ai, D, E, aj int32
	var ak, q, al, aQ, am, F, G, an, ao, r, s, t int32
	_ = av
	ap = m.G0
	c = ap - 16
	m.G0 = c
	if l2 == 0 {
		goto j
	}
	aq = m.G0
	i = aq - 16
	m.G0 = i
	H = 1
	if l2 == 0 {
		j = H
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ar == 20191392 {
		goto k
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	j = 0
b:
	m.G0 = i + 16
	if j != 0 {
		goto j
	}
	t = -1
c:
	m.G0 = c + 16
	return t
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	I = 1
	aw = m.G0
	u = aw - 16
	m.G0 = u
	J = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if ay&J != 0 {
		goto l
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, aA, 16925457)
	a = m.M
	g = az
a:
	m.G0 = u + 16
	if g != 0 {
		goto m
	}
	t = -1
	goto c
k:
	as = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if as == 0 {
		j = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 16944318
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = Fn4102(m, au, 16806929, i)
	a = m.M
	j = at
	goto b
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != l {
		goto n
	}
	t = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aB = Fn4244(m, 16944318, f, I, I)
	a = m.M
	if aB == 0 {
		g = 0
		goto a
	}
	k = 1
	if f < k {
		g = k
		goto a
	}
	K = f & 3
	if uint32(f) < 4 {
		Q = 0
		R = c
		goto o
	}
	L = 0
	d = l1 + 28
	e = c
p:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	N = 4
	aE = *(*int32)(unsafe.Add(a, uint32(e+N)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	O = 16
	P = e + O
	v = L + N
	if f&2147483644 != v {
		L = v
		d = d + O
		e = P
		goto p
	}
	if K == 0 {
		g = k
		goto a
	}
	Q = v
	R = P
o:
	S = K
	w = Q<<2 + l1 + 16
	x = R
q:
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	T = 4
	U = S + -1
	if U != 0 {
		S = U
		w = w + T
		x = x + T
		goto q
	}
	g = k
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
r:
	W = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(W))) = l
	if h == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = m.G0
	b = aM - 16
	m.G0 = b
	Z = 20281088
	aN = Fn2157(m, n, Z, b+12)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa == 0 {
		o = aN
		goto e
	}
	y = Fn2170(m, l0, Z, aa)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		o = y
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	if ac != 0 {
		o = y
		goto e
	}
	Fn2143(m, z)
	a = m.M
	o = y
e:
	A = -1
	if o < 0 {
		s = A
		goto f
	}
	ad = 20281184
	aO = Fn2157(m, n, ad, b+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae == 0 {
		p = aO
		goto g
	}
	B = Fn2170(m, l0, ad, ae)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		p = B
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	if ag != 0 {
		p = B
		goto g
	}
	Fn2143(m, C)
	a = m.M
	p = B
g:
	if p < 0 {
		s = A
		goto f
	}
	ah = 20281716
	aP = Fn2157(m, n, ah, b+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ai == 0 {
		q = aP
		goto h
	}
	D = Fn2170(m, l0, ah, ai)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		q = D
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	if ak != 0 {
		q = D
		goto h
	}
	Fn2143(m, E)
	a = m.M
	q = D
h:
	if q < 0 {
		s = A
		goto f
	}
	al = 20279184
	aQ = Fn2157(m, n, al, b+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am == 0 {
		r = aQ
		goto i
	}
	F = Fn2170(m, l0, al, am)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < an {
		r = F
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	if ao != 0 {
		r = F
		goto i
	}
	Fn2143(m, G)
	a = m.M
	r = F
i:
	s = r >> 31
f:
	m.G0 = b + 16
	t = s
	goto c
}
func Fn1466(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, q, g, h, i, j, r, s, k, t, u, b, l, n int32
	var c, o, p, v, w int32
	e = 0
	f = -4
	d = l0 + f
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	g = q & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	k = s + 3824
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t + -1
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u & 1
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
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1472(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ap, c, aq, i, H, ar, as, at, au, av, j, I, aw, u, J, ax int32
	var ay, az, aA, f, aB, k, K, L, d, e, aC, aD, N, aE, aF, aG int32
	var aH, aI, aJ, O, P, v, Q, R, S, w, x, aK, aL, T, U, g int32
	var h, l, V, W, X, Y, n, aM, b, Z, aN, aa, y, z, ab, ac int32
	var o, A, ad, aO, ae, B, C, af, ag, p, ah, aP, ai, D, E, aj int32
	var ak, q, al, aQ, am, F, G, an, ao, r, s, t int32
	_ = av
	ap = m.G0
	c = ap - 16
	m.G0 = c
	if l2 == 0 {
		goto j
	}
	aq = m.G0
	i = aq - 16
	m.G0 = i
	H = 1
	if l2 == 0 {
		j = H
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ar == 20191392 {
		goto k
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	j = 0
b:
	m.G0 = i + 16
	if j != 0 {
		goto j
	}
	t = -1
c:
	m.G0 = c + 16
	return t
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 12
	I = 1
	aw = m.G0
	u = aw - 16
	m.G0 = u
	J = 4
	ax = *(*int32)(unsafe.Add(a, uint32(l1+J)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(ax+87))))
	if ay&J != 0 {
		goto l
	}
	az = 0
	aA = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, aA, 16925457)
	a = m.M
	g = az
a:
	m.G0 = u + 16
	if g != 0 {
		goto m
	}
	t = -1
	goto c
k:
	as = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if as == 0 {
		j = H
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 16944345
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[6]))
	av = Fn4102(m, au, 16806929, i)
	a = m.M
	j = at
	goto b
m:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if h != l {
		goto n
	}
	t = 0
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = c
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	aB = Fn4244(m, 16944345, f, I, I)
	a = m.M
	if aB == 0 {
		g = 0
		goto a
	}
	k = 1
	if f < k {
		g = k
		goto a
	}
	K = f & 3
	if uint32(f) < 4 {
		Q = 0
		R = c
		goto o
	}
	L = 0
	d = l1 + 28
	e = c
p:
	aC = *(*int32)(unsafe.Add(a, uint32(e)))
	aD = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	N = 4
	aE = *(*int32)(unsafe.Add(a, uint32(e+N)))
	aF = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aH = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aJ = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(aI))) = aJ
	O = 16
	P = e + O
	v = L + N
	if f&2147483644 != v {
		L = v
		d = d + O
		e = P
		goto p
	}
	if K == 0 {
		g = k
		goto a
	}
	Q = v
	R = P
o:
	S = K
	w = Q<<2 + l1 + 16
	x = R
q:
	aK = *(*int32)(unsafe.Add(a, uint32(x)))
	aL = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	T = 4
	U = S + -1
	if U != 0 {
		S = U
		w = w + T
		x = x + T
		goto q
	}
	g = k
	goto a
n:
	V = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < V {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = V + 1
r:
	W = l0 + 8
	*(*int32)(unsafe.Add(a, uint32(W))) = l
	if h == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < X {
		goto d
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = Y
	if Y != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	aM = m.G0
	b = aM - 16
	m.G0 = b
	Z = 20281088
	aN = Fn2157(m, n, Z, b+12)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if aa == 0 {
		o = aN
		goto e
	}
	y = Fn2170(m, l0, Z, aa)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		o = y
		goto e
	}
	ac = ab + -1
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	if ac != 0 {
		o = y
		goto e
	}
	Fn2143(m, z)
	a = m.M
	o = y
e:
	A = -1
	if o < 0 {
		s = A
		goto f
	}
	ad = 20281184
	aO = Fn2157(m, n, ad, b+12)
	a = m.M
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ae == 0 {
		p = aO
		goto g
	}
	B = Fn2170(m, l0, ad, ae)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < af {
		p = B
		goto g
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ag
	if ag != 0 {
		p = B
		goto g
	}
	Fn2143(m, C)
	a = m.M
	p = B
g:
	if p < 0 {
		s = A
		goto f
	}
	ah = 20281716
	aP = Fn2157(m, n, ah, b+12)
	a = m.M
	ai = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if ai == 0 {
		q = aP
		goto h
	}
	D = Fn2170(m, l0, ah, ai)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < aj {
		q = D
		goto h
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = ak
	if ak != 0 {
		q = D
		goto h
	}
	Fn2143(m, E)
	a = m.M
	q = D
h:
	if q < 0 {
		s = A
		goto f
	}
	al = 20279184
	aQ = Fn2157(m, n, al, b+12)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if am == 0 {
		r = aQ
		goto i
	}
	F = Fn2170(m, l0, al, am)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	an = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < an {
		r = F
		goto i
	}
	ao = an + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	if ao != 0 {
		r = F
		goto i
	}
	Fn2143(m, G)
	a = m.M
	r = F
i:
	s = r >> 31
f:
	m.G0 = b + 16
	t = s
	goto c
}
func Fn1589(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, c, j, b, d, e, k, l, n, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(h+100)))
	c = *(*int32)(unsafe.Add(a, uint32(l2+1568)))
	if i == c {
		b = m.T0[c].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, 0)
		a = m.M
		if b != 20200580 {
			if b != 0 {
				l = *(*int32)(unsafe.Add(a, uint32(b+4)))
				if l != 20151944 {
					n = Fn2162(m, b)
					a = m.M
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
					return n
				}
				return base.B2i32(b == 20151768)
			}
			return -1
		}
		d = *(*int32)(unsafe.Add(a, _consts[5]))
		if 1073741823 < d {
		} else {
			e = d + -1
			*(*int32)(unsafe.Add(a, _consts[5])) = e
			if e != 0 {
			} else {
				Fn2143(m, 20200580)
				a = m.M
			}
		}
		k = Fn2161(m, l0, l1, 0)
		a = m.M
		return k
	}
	j = Fn2161(m, l0, l1, 0)
	a = m.M
	return j
}
func Fn1645(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, j, k, c, d, l, n, f, b, o, p, g, e int32
	_, _ = j, p
	if !(l0 < 536870909) {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, i, 16871289)
		a = m.M
		return h
	}
	j = base.B2i32(1 < uint32(l0))
	if 1 < uint32(l0) {
		goto a
	}
	k = 0
	c = *(*int32)(unsafe.Add(a, _consts[1]))
	d = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27])))
	if d == k {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[27]))) = l
	n = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[28]))) = n + -1
	Fn2196(m, d)
	a = m.M
	e = d
b:
	*(*int32)(unsafe.Add(a, uint32(e+8))) = l0<<3 | base.B2i32(l0 == 0)
	return e
a:
	if 1 < uint32(l0) {
		goto c
	}
	f = 1
d:
	b = Fn2371(m, f<<2+12)
	a = m.M
	if b == 0 {
		o = *(*int32)(unsafe.Add(a, _consts[3]))
		p = Fn1131(m, o)
		a = m.M
		return 0
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20190420
	g = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < g {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = g + 1
e:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 1
	e = b
	goto b
c:
	f = l0
	goto d
}
func Fn1670(m *base.Module, l0 int32) int64 {
	a := m.M
	var q, c, r, s, g, d, t, u, v, w, x, h, i, b, j, y int32
	var k, e, z, l, n, o int32
	var A, p, f int64
	_, _ = r, v
	q = m.G0
	c = q - 16
	m.G0 = c
	if l0 != 0 {
		goto d
	}
	r = 0
	s = m.G0
	g = 16
	d = s - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16961948
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1591
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, _consts[11]))
	v = Fn4107(m, t, u, 16881121, d)
	a = m.M
	m.G0 = d + g
	f = -1
b:
	m.G0 = c + 16
	return f
d:
	w = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(w+84)))
	h = x & 16777216
	if h != 0 {
		b = l0
		goto c
	}
	i = Fn506(m, l0)
	a = m.M
	if i != 0 {
		b = i
		goto c
	}
	f = -1
	goto b
c:
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(j) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_s(y * (1 - j&3))
	l = 0
f:
	if h != 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
a:
	A = *(*int64)(unsafe.Add(a, uint32(c)+8))
	if l != 0 {
		goto g
	}
	p = A
h:
	f = p
	goto b
e:
	k = 8
	e = 1
	z = Fn1663(m, b, c+k, k, e, e, e)
	a = m.M
	l = int32(uint32(z) >> 31)
	goto f
g:
	p = -1
	goto h
}
func Fn1692(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, u, d, f, l, n, o, p, b, v, w, x, y, z, e, q int32
	var A, r, h, i, c, j, B, C, s, t, g int32
	_ = C
	k = 0
	u = m.G0
	d = u - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	f = Fn1685(m, l0, d+12, l2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if l == k {
		g = f
		goto a
	}
	if f == 0 {
		goto c
	}
	if l == l0+l1 {
		g = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	p = 200
	if l1 < p {
		goto e
	}
	b = p
f:
	if -1 < b {
		goto g
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, w, 16908936)
	a = m.M
	c = v
b:
	if c != 0 {
		goto h
	}
	g = 0
a:
	m.G0 = d + 16
	return g
h:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c
	j = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = Fn4102(m, B, 16981052, d)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		g = j
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		g = j
		goto a
	}
	Fn2143(m, c)
	a = m.M
	g = j
	goto a
e:
	b = l1
	goto f
g:
	if l0 == 0 {
		goto i
	}
	if b == 1 {
		x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
		c = x*24 + 20270004
		goto b
	}
i:
	if b == 0 {
		c = 20269984
		goto b
	}
	if !(uint32(b) < 2147483631) {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, z, 16930143)
		a = m.M
		c = y
		goto b
	}
	e = Fn2371(m, b+17)
	a = m.M
	if e == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20155376
	q = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < q {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = q + 1
k:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = b
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(e+b+16))) = uint8(A)
	h = e
l:
	if l0 == 0 {
		i = h
		goto d
	}
	if b == 0 {
		i = h
		goto d
	}
	base.MemoryCopy(m, h+16, l0, b)
	c = h
	goto b
d:
	c = i
	goto b
j:
	r = Fn4136(m)
	a = m.M
	if r != 0 {
		h = r
		goto l
	}
	i = 0
	goto d
}
func Fn1738(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, C, D, E, F, G, Z, H, I, aa, ab, i, j, ac, ad, e int32
	var ae, J, k, r, K, L, s, l, t, f, b, af, ag, N, u, ah int32
	var ai, aj, n, o, ak, al, g, am, O, p, v, P, Q, w, q, x int32
	var h, R, S, y int32
	var c, T, U, z, V, d, W, X, A, Y int64
	_, _ = ae, am
	B = 8
	C = l1 + B
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	E = l0 + B
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if 15 < uint32(D|F) {
		goto e
	}
	G = 12
	Z = *(*int32)(unsafe.Add(a, uint32(l1+G)))
	H = 1
	I = 3
	aa = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	c = base.I64_extend_i32_s(Z*(H-D&I)) * base.I64_extend_i32_s(aa*(H-F&I))
	if 1029 < uint64(c+5) {
		goto f
	}
	f = base.I32_wrap_i64(c)<<4 + 20253584
a:
	return f
e:
	b = Fn1757(m, l0, l1)
	a = m.M
	af = *(*int32)(unsafe.Add(a, uint32(C)))
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	if (af^ag)&3 == 0 {
		y = b
		goto c
	}
	if b == 0 {
		y = b
		goto c
	}
	N = b + 8
	u = *(*int32)(unsafe.Add(a, uint32(N)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	if ah != 1 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 2 - u&3 | u&-8
	return b
f:
	if uint64(c+-1073741824) < 18446744071562067969 {
		goto h
	}
	ab = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == ab {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = ad + -1
	Fn2196(m, j)
	a = m.M
	k = j
j:
	r = base.I32_wrap_i64(c)
	K = r >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = r ^ K - K
	L = 8
	*(*int32)(unsafe.Add(a, uint32(k+L))) = int32(uint32(r)>>30)&2 | L
	f = k
	goto a
h:
	T = c >> 63
	U = c ^ T - T
	if uint64(U) < 1152921504606846976 {
		goto k
	}
	s = 3
l:
	l = Fn1645(m, s)
	a = m.M
	if l != 0 {
		goto m
	}
	f = 0
	goto a
i:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		ae = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = J + 1
n:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	k = e
	goto j
m:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = s<<3 | base.I32_wrap_i64(int64(uint64(c)>>62))&2
	t = l + 12
	z = U
o:
	*(*int32)(unsafe.Add(a, uint32(t))) = base.I32_wrap_i64(z) & 1073741823
	V = int64(uint64(z) >> 30)
	if V != 0 {
		t = t + 4
		z = V
		goto o
	}
	f = l
	goto a
k:
	s = 2
	goto l
c:
	return y
g:
	ai = *(*int32)(unsafe.Add(a, uint32(b+12)))
	d = 0 - base.I64_extend_i32_s(ai*(1-u&3))
	if 1029 < uint64(d+5) {
		goto p
	}
	h = base.I32_wrap_i64(d)<<4 + 20253584
b:
	R = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < R {
		goto d
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	if S != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	y = h
	goto c
p:
	if uint64(d+-1073741824) < 18446744071562067969 {
		goto q
	}
	aj = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	if o == aj {
		goto r
	}
	ak = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = ak
	al = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))) = al + -1
	Fn2196(m, o)
	a = m.M
	p = o
s:
	v = base.I32_wrap_i64(d)
	P = v >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = v ^ P - P
	Q = 8
	*(*int32)(unsafe.Add(a, uint32(p+Q))) = int32(uint32(v)>>30)&2 | Q
	h = p
	goto b
q:
	W = d >> 63
	X = d ^ W - W
	if uint64(X) < 1152921504606846976 {
		goto t
	}
	w = 3
u:
	q = Fn1645(m, w)
	a = m.M
	if q != 0 {
		goto v
	}
	h = 0
	goto b
r:
	g = Fn2371(m, 16)
	a = m.M
	if g == 0 {
		am = Fn4136(m)
		a = m.M
		h = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20190420
	O = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = O + 1
w:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	p = g
	goto s
v:
	*(*int32)(unsafe.Add(a, uint32(q+8))) = w<<3 | base.I32_wrap_i64(int64(uint64(d)>>62))&2
	x = q + 12
	A = X
x:
	*(*int32)(unsafe.Add(a, uint32(x))) = base.I32_wrap_i64(A) & 1073741823
	Y = int64(uint64(A) >> 30)
	if Y != 0 {
		x = x + 4
		A = Y
		goto x
	}
	h = q
	goto b
t:
	w = 2
	goto u
}
func Fn1775(m *base.Module) int32 {
	a := m.M
	var V, d, e, W, X, r, s, o, t, u, Y, Z, v, w, c, x int32
	var aa, y, p, ab, z, f, ac, g, A, h, B, C, i, D, E, F int32
	var j, G, k, H, I, l, J, K, L, ad, ae, n, N, af, b, O int32
	var P, Q, R, S, q, T, ag, U, ah int32
	V = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24])))
	if e == V {
		goto i
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[24]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[25]))) = X + -1
	Fn2196(m, e)
	a = m.M
	b = e
j:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Q = *(*int32)(unsafe.Add(a, uint32(P+3836)))
	R = Q + 4
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	q = b + -8
	*(*int32)(unsafe.Add(a, uint32(S))) = q
	T = b + -4
	ag = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S | ag&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = O
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = O
	U = P + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = Q
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	return b
i:
	r = 20191392
	s = 0
	o = *(*int32)(unsafe.Add(a, _consts[29]))
	t = *(*int32)(unsafe.Add(a, _consts[30]))
	if o&4 == s {
		w = t
		goto k
	}
	u = *(*int32)(unsafe.Add(a, _consts[31]))
	Y = *(*int32)(unsafe.Add(a, uint32(u+16)))
	Z = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = Y + Z
	w = t + v<<2 + (v+3)&-4 + 4
k:
	c = Fn4220(m, w, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != s))<<3)
	a = m.M
	if c == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = r
	x = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < x {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = x + 1
l:
	Fn2196(m, c)
	a = m.M
	aa = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if aa&4 == 0 {
		goto h
	}
	Fn1892(m, c, r)
	a = m.M
h:
	if c != 0 {
		b = c
		goto j
	}
	y = 20194596
	p = *(*int32)(unsafe.Add(a, _consts[33]))
	if p < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[33])) = p + -1
	if p != 1 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, _consts[34])))
	z = int32(1) << (uint(ab) % 32)
	f = *(*int32)(unsafe.Add(a, _consts[35]))
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if ac == 0 {
		goto m
	}
	if f < 1 {
		goto b
	}
	g = int32(int64(z) + int64(int32(20194620)))
	A = f
n:
	h = *(*int32)(unsafe.Add(a, uint32(g+-4)))
	if h == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = C
	if C != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		goto d
	}
	Fn2143(m, i)
	a = m.M
d:
	F = A + -1
	if F != 0 {
		g = g + 8
		A = F
		goto n
	}
b:
	ad = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if ad != 3 {
		goto e
	}
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if ae != 1 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38])))
	if 79 < uint32(N) {
		goto e
	}
	af = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39])))
	*(*int32)(unsafe.Add(a, _consts[33])) = af
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[38]))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[39]))) = y
o:
	return 0
a:
	goto o
m:
	if f < 1 {
		goto b
	}
	j = int32(int64(z) + int64(int32(20194624)))
	G = f
p:
	k = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	if k == 0 {
		goto f
	}
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < H {
		goto f
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = I
	if I != 0 {
		goto f
	}
	Fn2143(m, k)
	a = m.M
f:
	l = *(*int32)(unsafe.Add(a, uint32(j)))
	if l == 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < J {
		goto g
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = K
	if K != 0 {
		goto g
	}
	Fn2143(m, l)
	a = m.M
g:
	L = G + -1
	if L != 0 {
		j = j + 12
		G = L
		goto p
	}
	goto b
e:
	Fn2364(m, y)
	a = m.M
	goto a
}
func Fn1831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, f, i, c, j, k, d, h, l, n, o, z, p, A, q, r int32
	var s, t, g, u, v, B, C, b, D, w, x, e int32
	y = m.G0
	f = y - 16
	m.G0 = f
	i = Fn1780(m, l0, l1, l2, f+12)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if c == 0 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
f:
	if i == -3 {
		goto c
	}
	if i == -1 {
		goto g
	}
	if c != 0 {
		e = c
		goto a
	}
g:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if k == 20191392 {
		goto b
	}
	if k == 20194384 {
		goto b
	}
	d = Fn2627(m, l0, 20281028)
	a = m.M
	if d == 0 {
		goto h
	}
	h = Fn861(m, d, l1)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		e = h
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		e = h
		goto a
	}
	Fn2143(m, d)
	a = m.M
	e = h
a:
	m.G0 = f + 16
	return e
c:
	e = 0
	goto a
b:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[3]))
	t = s + 88
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = r
	if g == r {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
d:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[40]))
	b = Fn861(m, C, l1)
	a = m.M
	if b == B {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn4106(m, s, D, b)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	goto c
h:
	o = 0
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(z+88)))
	if p == o {
		q = o
		goto i
	}
	A = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = A
i:
	if q != 0 {
		goto c
	}
	goto b
	goto b
}
func Fn1913(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, k, q, r, s, t, K, L, u, v, N, O, w, l, n, P int32
	var c, Q, x, i, R, S, b, y, o, T, d, U, e, z, V, A int32
	var W, X, f, Y, Z, g, B, C, D, E, F, G, H, p, I, aa int32
	var J, ab, j int32
	h = 0
	k = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	q = 1
	r = int32(uint32(k)>>14)&q + base.B2i32(k&24 != h)
	s = 3
	t = r << (uint(s) % 32)
	K = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = (K + L*q + s) & -4
	if k&4 == h {
		l = u
		goto e
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	N = *(*int32)(unsafe.Add(a, uint32(v+16)))
	O = *(*int32)(unsafe.Add(a, uint32(v+12)))
	w = N + O
	l = u + w<<2 + (w+3)&-4 + 4
e:
	n = Fn2371(m, l+t)
	a = m.M
	if n != 0 {
		goto f
	}
	P = Fn4136(m)
	a = m.M
	b = P
g:
	if b == 0 {
		j = h
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(b+28))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = y
	if l1 == y {
		goto d
	}
	o = 0
	T = m.G0
	d = T - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = d + 12
	U = Fn4245(m, l1, 16798312, o, 1, d)
	a = m.M
	if U != 0 {
		goto h
	}
	g = -1
a:
	m.G0 = d + 16
	if -1 < g {
		goto d
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		j = B
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		j = B
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return 0
b:
	return j
f:
	if r == 0 {
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(n))) = 0
i:
	c = n + t
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if Q&64 == 0 {
		goto j
	}
	Fn4217(m, c)
	a = m.M
j:
	x = l + -8
	if x == 0 {
		goto k
	}
	base.MemoryFill(m, c+8, int32(0), x)
k:
	*(*int32)(unsafe.Add(a, uint32(c+4))) = l0
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if R != 0 {
		goto l
	}
	if 1073741823 < i {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
m:
	Fn2196(m, c)
	a = m.M
n:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if S&4 == 0 {
		goto o
	}
	Fn1892(m, c, l0)
	a = m.M
o:
	b = c
	goto g
l:
	if 1073741823 < i {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
p:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = h
	goto n
d:
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	I = b + -4
	aa = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | aa&3
	J = E + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = p
	j = b
	goto b
h:
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e == 0 {
		f = o
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if z == 20191392 {
		goto q
	}
	if z != 20194384 {
		goto r
	}
q:
	V = Fn1824(m, b, e, 1, 0)
	a = m.M
	f = V
c:
	if l2 == 0 {
		g = f
		goto a
	}
	if f != 0 {
		g = f
		goto a
	}
	Y = Fn4242(m, l2)
	a = m.M
	if Y == 0 {
		g = -1
		goto a
	}
	Z = Fn1824(m, b, l2, 1, 0)
	a = m.M
	g = Z
	goto a
r:
	A = Fn2173(m, e, 20294028)
	a = m.M
	if !(0 <= A) {
		g = -1
		goto a
	}
	if A != 0 {
		W = Fn1824(m, b, e, 1, 0)
		a = m.M
		f = W
		goto c
	}
	X = Fn1837(m, b, e, 1)
	a = m.M
	f = X
	goto c
}
func Fn1934(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, c, h, i, w, x, j, k, b, l, y, n, o, d, z int32
	var A, B, p, C, q, r, s, t, e, u, D, v, E int32
	f = 0
	g = 20192300
	c = *(*int32)(unsafe.Add(a, _consts[41]))
	h = *(*int32)(unsafe.Add(a, _consts[42]))
	if c&4 == f {
		k = h
	} else {
		i = *(*int32)(unsafe.Add(a, _consts[43]))
		w = *(*int32)(unsafe.Add(a, uint32(i+16)))
		x = *(*int32)(unsafe.Add(a, uint32(i+12)))
		j = w + x
		k = h + j<<2 + (j+3)&-4 + 4
	}
	b = Fn4220(m, k, (int32(uint32(c)>>14)&1+base.B2i32(c&24 != f))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = g
		l = *(*int32)(unsafe.Add(a, _consts[44]))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, _consts[44])) = l + 1
		}
		Fn2196(m, b)
		a = m.M
		y = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
		if y&4 == 0 {
		} else {
			Fn1892(m, b, g)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		n = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < n {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = n + 1
		}
		o = 8
		*(*int32)(unsafe.Add(a, uint32(b+o))) = l0
		d = *(*int32)(unsafe.Add(a, uint32(l0+o)))
		*(*int32)(unsafe.Add(a, uint32(b+24))) = d
		*(*int32)(unsafe.Add(a, uint32(b+12))) = d
		z = *(*int32)(unsafe.Add(a, uint32(l0+28)))
		if z != 0 {
			p = d
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0+24)))
			B = *(*int32)(unsafe.Add(a, uint32(A+16)))
			p = B
		}
		C = 0
		q = *(*int32)(unsafe.Add(a, _consts[1]))
		r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
		s = r + 4
		t = *(*int32)(unsafe.Add(a, uint32(s)))
		e = b + -8
		*(*int32)(unsafe.Add(a, uint32(t))) = e
		u = b + -4
		D = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = t | D&3
		*(*int32)(unsafe.Add(a, uint32(b+20))) = C
		*(*int32)(unsafe.Add(a, uint32(b+16))) = p + -1
		v = q + 3824
		E = *(*int32)(unsafe.Add(a, uint32(v)))
		*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
		*(*int32)(unsafe.Add(a, uint32(e))) = r
		*(*int32)(unsafe.Add(a, uint32(s))) = e
	}
	return b
}
func Fn1936(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, N, o, q, r, s, t, u, O, P, Q, f, d, h, v int32
	var w, x, y, g, i, j, z, A, B, R, S, k, C, D, e, E int32
	var T, U, F, V, G, W, H, X, Y, Z, aa, I, p, ab, c, l int32
	var ac, ad, ae, n, J int32
	var af, K, ag int64
	L = m.G0
	b = L - 48
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = N
	af = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = af
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = K
	ag = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ag
	o = base.I32_wrap_i64(K)
	if o == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = q + 1
d:
	r = b + 16
	if r != 0 {
		goto h
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if u == s {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if O != 0 {
		g = s
		goto a
	}
i:
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4114(m, t, Q, 16921545)
	a = m.M
	i = P
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if j == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		goto b
	}
	Fn2143(m, j)
	a = m.M
b:
	if i != 0 {
		goto j
	}
	J = 0
k:
	m.G0 = b + 48
	return J
a:
	i = g
	goto e
h:
	f = 0
	d = Fn1557(m, f)
	a = m.M
	if d == f {
		g = f
		goto a
	}
	h = Fn1574(m, d, r)
	a = m.M
	if h != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		g = f
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		g = f
		goto a
	}
	Fn2143(m, d)
	a = m.M
	i = 0
	goto e
l:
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
	g = d
	goto a
j:
	B = 20293796
	R = 0
	S = m.G0
	k = S - 16
	m.G0 = k
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if D == R {
		goto m
	}
	e = D
n:
	E = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < E {
		goto o
	}
	if E == 1 {
		goto g
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+28)))
	U = *(*int32)(unsafe.Add(a, uint32(e)))
	F = U & -2
	V = *(*int32)(unsafe.Add(a, uint32(F+120)))
	if uint32(F+V<<1+128) <= uint32(T) {
		goto g
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if G != 0 {
		e = G
		goto n
	}
m:
	W = *(*int32)(unsafe.Add(a, uint32(C+8)))
	H = W + 3844
p:
	X = *(*int32)(unsafe.Add(a, uint32(H)))
	Y = Fn507(m, X, B, k+12)
	a = m.M
	if Y != 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4110(m, Z, B)
	a = m.M
q:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = aa
	I = 17038945
	p = 0
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	l = Fn4647(m, I, p)
	a = m.M
	if l < p {
		n = p
		goto c
	}
	if l != 0 {
		goto r
	}
	n = 20199788
c:
	m.G0 = c + 16
	J = n
	goto k
g:
	H = e + 16
	goto p
r:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ac
	if l == 1 {
		ad = Fn4648(m, c+8, c+4)
		a = m.M
		n = ad
		goto c
	}
	ae = Fn4649(m, c+8, c+4, 0, l)
	a = m.M
	n = ae
	goto c
}
func Fn1950(m *base.Module, l0 int32) int32 {
	a := m.M
	var ac, b, ad, ae, y, z, A, af, c, B, ag, ah, C, o, D, p int32
	var ai, E, q, aj, h, r, ak, s, F, al, G, am, f, t, H, I int32
	var an, ao, J, ap, K, aq, ar, u, i, L, N, O, P, v, Q, as int32
	var R, at, S, d, au, T, U, V, W, av, e, X, aw, ax, j, Y int32
	var Z, k, ay, aa, g, az, aA, w, aB, x, l, aC, ab, aD, n int32
	_ = aD
	ac = m.G0
	b = ac - 32
	m.G0 = b
	ad = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ad != 0 {
		goto e
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(ae+12)))
	z = Fn12691(m, y, 46)
	a = m.M
	if z != 0 {
		goto f
	}
	A = y
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	af = m.G0
	c = af - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	B = c + 12
	Fn2993(m, B)
	a = m.M
	ag = Fn3064(m, B, 17040504, b)
	a = m.M
	if -1 < ag {
		goto h
	}
	Fn2997(m, c+12)
	a = m.M
	C = 0
i:
	m.G0 = c + 48
	n = C
c:
	m.G0 = b + 32
	return n
e:
	o = Fn4795(m)
	a = m.M
	if o != 0 {
		goto j
	}
	t = 0
k:
	if t == 0 {
		goto l
	}
	if 1 <= t {
		goto m
	}
	n = 0
	goto c
f:
	A = z + 1
	goto g
h:
	ah = Fn3010(m, c+12)
	a = m.M
	C = ah
	goto i
l:
	if l0 == 0 {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq+87))))
	if ar&32 != 0 {
		goto o
	}
n:
	Fn4146(m, 16961811, 4552)
	a = m.M
	d = 0
p:
	if d != 0 {
		goto q
	}
	k = 0
d:
	ay = Fn4124(m)
	a = m.M
	aa = Fn4795(m)
	a = m.M
	if aa == 0 {
		goto a
	}
	g = Fn1800(m, aa, 20277544)
	a = m.M
	if g == 0 {
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(g+4)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(az+87))))
	if aA&2 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if w+-1 < 0 {
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(g+12)))
	x = w<<2 + aB + -4
	l = w
r:
	aC = *(*int32)(unsafe.Add(a, uint32(x)))
	if aC == l0 {
		goto s
	}
	ab = l + -1
	if ab < 1 {
		goto a
	}
	x = x + -4
	l = ab
	goto r
j:
	D = Fn1800(m, o, 20277544)
	a = m.M
	if D != 0 {
		h = D
		goto t
	}
	p = -1
	ai = Fn4116(m)
	a = m.M
	if ai != 0 {
		f = p
		goto b
	}
	E = 0
	q = Fn1557(m, E)
	a = m.M
	if q == E {
		f = p
		goto b
	}
	aj = Fn1803(m, o, 20277544, q)
	a = m.M
	if aj < 0 {
		f = p
		goto b
	}
	h = q
t:
	r = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if r+-1 < 0 {
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+12)))
	s = r<<2 + ak + -4
	F = r
v:
	al = *(*int32)(unsafe.Add(a, uint32(s)))
	if al == l0 {
		f = 1
		goto b
	}
	G = F + -1
	if 1 <= G {
		s = s + -4
		F = G
		goto v
	}
u:
	am = Fn1566(m, h, l0)
	a = m.M
	f = am >> 31
b:
	t = f
	goto k
m:
	H = 17020534
	I = Fn12684(m, H)
	a = m.M
	if -1 < I {
		goto w
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, ao, 16901505)
	a = m.M
	K = an
x:
	n = K
	goto c
w:
	J = 0
	ap = Fn3049(m, H, I, 1, J, J)
	a = m.M
	K = ap
	goto x
q:
	au = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(au+12)))
	U = Fn12691(m, T, 46)
	a = m.M
	if U != 0 {
		goto y
	}
	V = T
z:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	W = b + 16
	av = m.G0
	e = av - 48
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W
	X = e + 12
	Fn2993(m, X)
	a = m.M
	aw = Fn3064(m, X, 17038503, W)
	a = m.M
	if -1 < aw {
		goto A
	}
	Fn2997(m, e+12)
	a = m.M
	j = 0
B:
	m.G0 = e + 48
	Y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < Y {
		k = j
		goto d
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = Z
	if Z != 0 {
		k = j
		goto d
	}
	Fn2143(m, d)
	a = m.M
	k = j
	goto d
o:
	u = 0
	i = Fn1843(m, l0, u)
	a = m.M
	if i == u {
		S = u
		goto C
	}
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	v = i + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = v
	Q = i + -4
	as = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | as&3
	R = L + 3824
	at = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = at + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = v
	S = i
C:
	d = S
	goto p
y:
	V = U + 1
	goto z
A:
	ax = Fn3010(m, e+12)
	a = m.M
	j = ax
	goto B
D:
	n = k
	goto c
a:
	Fn4104(m, ay)
	a = m.M
	goto D
s:
	aD = Fn1572(m, g, l+-1, l, 0)
	a = m.M
	goto a
}
func Fn2061(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, R, S, T, U, u, b, V, W, i, j, X, Y, v, w, p int32
	var g, x, y, z, A, B, q, C, Z, D, aa, c, k, E, d, ab int32
	var l, n, ac, ad, h, ae, F, o, G, H, e, af, I, J, r, s int32
	var K, f, L, N, O, P, t int32
	_, _ = ae, af
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if Q&1 != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if S&1 == 0 {
		goto h
	}
g:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, U, 16798968)
	a = m.M
	return T
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if u == 0 {
		return 20310604
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if b != 0 {
		goto i
	}
	c = 20310604
b:
	if c == 0 {
		return 0
	}
	if b < 1 {
		goto d
	}
	k = 0
	E = b
j:
	d = *(*int32)(unsafe.Add(a, uint32(u+k)))
	if 1029 < uint32(d+5) {
		goto k
	}
	f = d<<4 + 20253584
a:
	if f != 0 {
		goto l
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		t = L
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		t = L
		goto c
	}
	Fn2143(m, c)
	a = m.M
	return 0
i:
	if !(-1 < b) {
		Fn4146(m, 16962061, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(b) {
		goto m
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	i = W + b<<3
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == V {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = Y + -1
	Fn2196(m, j)
	a = m.M
	p = j
n:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	g = p
o:
	x = b << 2
	if x == 0 {
		goto p
	}
	base.MemoryFill(m, g+16, int32(0), x)
p:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	q = g + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	C = g + -4
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | Z&3
	D = y + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	c = g
	goto b
f:
	c = 0
	goto b
q:
	w = Fn4136(m)
	a = m.M
	if w != 0 {
		g = w
		goto o
	}
	goto f
e:
	v = Fn4221(m, 20217248, b)
	a = m.M
	if v != 0 {
		p = v
		goto n
	}
	goto f
m:
	if 536870907 < uint32(b) {
		goto q
	}
	goto e
c:
	return t
d:
	t = c
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c+k+16))) = f
	P = E + -1
	if P != 0 {
		k = k + 4
		E = P
		goto j
	}
	goto d
k:
	if 2147483646 < uint32(d+1073741823) {
		goto r
	}
	ab = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	if n == ab {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))) = ad + -1
	Fn2196(m, n)
	a = m.M
	o = n
t:
	G = d >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = d ^ G - G
	H = 8
	*(*int32)(unsafe.Add(a, uint32(o+H))) = int32(uint32(d)>>30)&2 | H
	f = o
	goto a
r:
	e = Fn2371(m, 20)
	a = m.M
	if e != 0 {
		goto u
	}
	af = Fn4136(m)
	a = m.M
	f = 0
	goto a
s:
	h = Fn2371(m, 16)
	a = m.M
	if h == 0 {
		ae = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20190420
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = F + 1
v:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	o = h
	goto t
u:
	I = d >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = J + 1
w:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(d)>>30)&2 | 16
	r = e + 12
	s = d ^ I - I
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	K = int32(uint32(s) >> 30)
	if K != 0 {
		r = r + 4
		s = K
		goto x
	}
	f = e
	goto a
}
func Fn2062(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, R, S, T, U, u, b, V, W, i, j, X, Y, v, w, p int32
	var g, x, y, z, A, B, q, C, Z, D, aa, c, k, E, d, ab int32
	var l, n, ac, ad, h, ae, F, o, G, H, e, af, I, J, r, s int32
	var K, f, L, N, O, P, t int32
	_, _ = ae, af
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if Q&1 != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if S&1 == 0 {
		goto h
	}
g:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, U, 16798968)
	a = m.M
	return T
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if u == 0 {
		return 20310604
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if b != 0 {
		goto i
	}
	c = 20310604
b:
	if c == 0 {
		return 0
	}
	if b < 1 {
		goto d
	}
	k = 0
	E = b
j:
	d = *(*int32)(unsafe.Add(a, uint32(u+k)))
	if 1029 < uint32(d+5) {
		goto k
	}
	f = d<<4 + 20253584
a:
	if f != 0 {
		goto l
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		t = L
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		t = L
		goto c
	}
	Fn2143(m, c)
	a = m.M
	return 0
i:
	if !(-1 < b) {
		Fn4146(m, 16962061, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(b) {
		goto m
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	i = W + b<<3
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == V {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = Y + -1
	Fn2196(m, j)
	a = m.M
	p = j
n:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	g = p
o:
	x = b << 2
	if x == 0 {
		goto p
	}
	base.MemoryFill(m, g+16, int32(0), x)
p:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	q = g + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	C = g + -4
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | Z&3
	D = y + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	c = g
	goto b
f:
	c = 0
	goto b
q:
	w = Fn4136(m)
	a = m.M
	if w != 0 {
		g = w
		goto o
	}
	goto f
e:
	v = Fn4221(m, 20217248, b)
	a = m.M
	if v != 0 {
		p = v
		goto n
	}
	goto f
m:
	if 536870907 < uint32(b) {
		goto q
	}
	goto e
c:
	return t
d:
	t = c
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c+k+16))) = f
	P = E + -1
	if P != 0 {
		k = k + 4
		E = P
		goto j
	}
	goto d
k:
	if 2147483646 < uint32(d+1073741823) {
		goto r
	}
	ab = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	if n == ab {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))) = ad + -1
	Fn2196(m, n)
	a = m.M
	o = n
t:
	G = d >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = d ^ G - G
	H = 8
	*(*int32)(unsafe.Add(a, uint32(o+H))) = int32(uint32(d)>>30)&2 | H
	f = o
	goto a
r:
	e = Fn2371(m, 20)
	a = m.M
	if e != 0 {
		goto u
	}
	af = Fn4136(m)
	a = m.M
	f = 0
	goto a
s:
	h = Fn2371(m, 16)
	a = m.M
	if h == 0 {
		ae = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20190420
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = F + 1
v:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	o = h
	goto t
u:
	I = d >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = J + 1
w:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(d)>>30)&2 | 16
	r = e + 12
	s = d ^ I - I
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	K = int32(uint32(s) >> 30)
	if K != 0 {
		r = r + 4
		s = K
		goto x
	}
	f = e
	goto a
}
func Fn2063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, R, S, T, U, u, b, V, W, i, j, X, Y, v, w, p int32
	var g, x, y, z, A, B, q, C, Z, D, aa, c, k, E, d, ab int32
	var l, n, ac, ad, h, ae, F, o, G, H, e, af, I, J, r, s int32
	var K, f, L, N, O, P, t int32
	_, _ = ae, af
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if Q&1 != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(R+8))))
	if S&1 == 0 {
		goto h
	}
g:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, U, 16798968)
	a = m.M
	return T
h:
	u = *(*int32)(unsafe.Add(a, uint32(l0+64)))
	if u == 0 {
		return 20310604
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if b != 0 {
		goto i
	}
	c = 20310604
b:
	if c == 0 {
		return 0
	}
	if b < 1 {
		goto d
	}
	k = 0
	E = b
j:
	d = *(*int32)(unsafe.Add(a, uint32(u+k)))
	if 1029 < uint32(d+5) {
		goto k
	}
	f = d<<4 + 20253584
a:
	if f != 0 {
		goto l
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		t = L
		goto c
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		t = L
		goto c
	}
	Fn2143(m, c)
	a = m.M
	return 0
i:
	if !(-1 < b) {
		Fn4146(m, 16962061, 40)
		a = m.M
		c = 0
		goto b
	}
	if 20 < uint32(b) {
		goto m
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	i = W + b<<3
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	if j == V {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28]))) = Y + -1
	Fn2196(m, j)
	a = m.M
	p = j
n:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = -1
	g = p
o:
	x = b << 2
	if x == 0 {
		goto p
	}
	base.MemoryFill(m, g+16, int32(0), x)
p:
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	q = g + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = q
	C = g + -4
	Z = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | Z&3
	D = y + 3824
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = q
	c = g
	goto b
f:
	c = 0
	goto b
q:
	w = Fn4136(m)
	a = m.M
	if w != 0 {
		g = w
		goto o
	}
	goto f
e:
	v = Fn4221(m, 20217248, b)
	a = m.M
	if v != 0 {
		p = v
		goto n
	}
	goto f
m:
	if 536870907 < uint32(b) {
		goto q
	}
	goto e
c:
	return t
d:
	t = c
	goto c
l:
	*(*int32)(unsafe.Add(a, uint32(c+k+16))) = f
	P = E + -1
	if P != 0 {
		k = k + 4
		E = P
		goto j
	}
	goto d
k:
	if 2147483646 < uint32(d+1073741823) {
		goto r
	}
	ab = 0
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	n = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27])))
	if n == ab {
		goto s
	}
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[27]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[28]))) = ad + -1
	Fn2196(m, n)
	a = m.M
	o = n
t:
	G = d >> 31
	*(*int32)(unsafe.Add(a, uint32(o+12))) = d ^ G - G
	H = 8
	*(*int32)(unsafe.Add(a, uint32(o+H))) = int32(uint32(d)>>30)&2 | H
	f = o
	goto a
r:
	e = Fn2371(m, 20)
	a = m.M
	if e != 0 {
		goto u
	}
	af = Fn4136(m)
	a = m.M
	f = 0
	goto a
s:
	h = Fn2371(m, 16)
	a = m.M
	if h == 0 {
		ae = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20190420
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < F {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = F + 1
v:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	o = h
	goto t
u:
	I = d >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	J = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < J {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = J + 1
w:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(d)>>30)&2 | 16
	r = e + 12
	s = d ^ I - I
x:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	K = int32(uint32(s) >> 30)
	if K != 0 {
		r = r + 4
		s = K
		goto x
	}
	f = e
	goto a
}
func Fn2106(m *base.Module, l0 int32) int32 {
	a := m.M
	var U, g, n, w, o, p, x, y, z, q, A, V, B, r, s, W int32
	var X, Y, e, C, D, h, t, u, Z, b, v, aa, ab, ac, E, F int32
	var c, ad, G, H, ae, I, af, J, K, ag, L, N, O, ah, f, P int32
	var Q, R, i, j, k, d, ai, aj, S, T, ak, al, l int32
	_ = ag
	U = m.G0
	g = U - 16
	m.G0 = g
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if n == 20199196 {
		goto h
	}
	w = 20199196
	o = *(*int32)(unsafe.Add(a, uint32(n+172)))
	if o != 0 {
		goto l
	}
	p = n
m:
	if p != w {
		goto n
	}
	s = 1
i:
	if s != 0 {
		goto h
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[6]))
	Y = *(*int32)(unsafe.Add(a, _consts[3]))
	e = Fn3051(m, 16886895)
	a = m.M
	if e == W {
		goto b
	}
	Fn4106(m, Y, X, e)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = D
	if D != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
b:
	l = 0
c:
	m.G0 = g + 16
	return l
h:
	h = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if h == 0 {
		goto a
	}
	t = 20279304
	u = g + 12
	Z = m.G0
	b = Z - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if v == 20194384 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if aa&536870912 != 0 {
		goto d
	}
	ab = Fn2626(m, v, 20194384)
	a = m.M
	if ab != 0 {
		goto d
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	k = -1
j:
	m.G0 = b + 16
	if k < 0 {
		l = 0
		goto c
	}
	if k == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ai = *(*int32)(unsafe.Add(a, uint32(d+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&16 != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < S {
		goto a
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = T
	if T != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
a:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, al, 16902453)
	a = m.M
	l = ak
	goto c
e:
	s = r
	goto i
l:
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if z < 1 {
		r = y
		goto e
	}
	q = o + 16
	A = z
p:
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if V == w {
		goto q
	}
	B = A + -1
	if B == 0 {
		r = y
		goto e
	}
	q = q + 4
	A = B
	goto p
r:
	r = 0
	goto e
n:
	x = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if x != 0 {
		p = x
		goto m
	}
	goto r
q:
	s = 1
	goto i
d:
	ac = *(*int32)(unsafe.Add(a, _consts[45]))
	if ac != 20226624 {
		goto s
	}
	E = *(*int32)(unsafe.Add(a, _consts[46]))
	if E != -1 {
		O = E
		goto k
	}
s:
	F = Fn2164(m, t)
	a = m.M
	if F != -1 {
		O = F
		goto k
	}
	c = Fn4124(m)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(c+4)))
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if ad == G {
		goto t
	}
	Fn4104(m, c)
	a = m.M
f:
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	k = -1
	goto j
k:
	ah = Fn1780(m, h, t, O, b+12)
	a = m.M
	if ah != -3 {
		goto u
	}
	i = 0
	j = -1
g:
	*(*int32)(unsafe.Add(a, uint32(u))) = i
	k = j
	goto j
t:
	H = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if H != 20194384 {
		goto v
	}
	J = 17038132
	K = G
w:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	ag = Fn4102(m, K, J, b)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		goto f
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
	goto f
v:
	ae = Fn2626(m, H, 20194384)
	a = m.M
	if ae != 0 {
		goto x
	}
	I = 17038173
y:
	af = *(*int32)(unsafe.Add(a, _consts[6]))
	J = I
	K = af
	goto w
x:
	I = 17038132
	goto y
u:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		P = 0
		i = P
		j = P
		goto g
	}
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < R {
		i = f
		j = Q
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = R + 1
	i = f
	j = Q
	goto g
o:
	if d != 20199788 {
		l = d
		goto c
	}
	goto a
	goto a
}
func Fn2122(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, b, g, u, v, h, i, w, j, x, k, l, n, o, y, p int32
	var f, q, d, e, r, s, c int32
	t = m.G0
	b = t - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if g == 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if u < 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if v == 0 {
		goto b
	}
c:
	h = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	i = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if j == i {
		k = i
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = x
d:
	if k == 0 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = 17064835
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	if l != 0 {
		goto f
	}
	o = n
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	y = m.G0
	p = 16
	f = y - p
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = b
	Fn4119(m, 16971252, b, 0)
	a = m.M
	m.G0 = f + p
e:
	if h != 0 {
		c = h
		goto a
	}
b:
	q = l0 + 8
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d != 0 {
		goto h
	}
	c = 0
a:
	m.G0 = b + 16
	return c
f:
	o = 17054551
	goto g
h:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		c = e
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		c = e
		goto a
	}
	Fn2143(m, d)
	a = m.M
	c = e
	goto a
}
func Fn2217(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var ad, b, ae, af, t, u, v, w, ag, i, j, x, ah, y, ai, z int32
	var A, B, C, aj, D, ak, al, c, k, E, F, G, H, I, d, l int32
	var n, am, an, ao, J, ap, K, aq, L, ar, o, g, N, as, O, at int32
	var P, au, av, p, aw, e, Q, ax, ay, q, az, R, r, S, aA, T int32
	var aB, U, aC, aD, V, aE, f, s, W, X, Y, Z, aa, h, aF, ab int32
	var aG, ac, aH, aI int32
	_ = aw
	ad = m.G0
	b = ad - 16
	m.G0 = b
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	if ae&2 == 0 {
		j = l1
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	t = l1 - af
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+26))))
	if u == 0 {
		goto h
	}
	v = -1
	i = t & int32(int64(v<<(uint(u)%32))^int64(v))
e:
	j = l1 - i
g:
	x = l0 + 20
	ah = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(j))) = ah
	*(*int32)(unsafe.Add(a, uint32(x))) = j
	y = l0 + 24
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	z = ai + -1
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(z)
	if z&65535 != 0 {
		goto i
	}
	A = l0 + 14
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	C = B & 253
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(C)
	aj = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if B&1 != 0 {
		d = 74
		goto b
	}
	D = 73
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if ak&4 != 0 {
		d = D
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	c = al + 3
	k = int32(uint32(c) >> 2)
	if 19 < uint32(c) {
		goto j
	}
	E = 1
	if 7 < uint32(c) {
		goto k
	}
	F = E
l:
	d = F
b:
	l = aj + d*12
	n = l + 712
	am = *(*int32)(unsafe.Add(a, uint32(l+720)))
	if 32768 < uint32(am) {
		goto c
	}
	an = *(*int32)(unsafe.Add(a, uint32(l+716)))
	if an != l0 {
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if ao != l0 {
		goto c
	}
	J = l0 + 15
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	K = 32
	aq = *(*int32)(unsafe.Add(a, uint32(l0+K)))
	if uint32(aq) < 4097 {
		goto m
	}
	L = 8
n:
	ar = ap&1 | L
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(ar)
	o = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	g = base.I32_div_s(n-o+-712, int32(12))
	N = o + 168
	as = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(as) <= uint32(g) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = g
o:
	O = o + 172
	at = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(g) <= uint32(at) {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = g
a:
	m.G0 = b + 16
	return
h:
	w = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if w != 0 {
		ag = base.I32_rem_u_s(t, w)
		i = ag
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	Fn2214(m, 21, 17059520, b)
	a = m.M
	i = 0
	goto e
i:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	if ay&1 == 0 {
		goto a
	}
	q = l0 + 14
	az = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if az&1 == 0 {
		goto p
	}
	R = l0 + 44
	r = *(*int32)(unsafe.Add(a, uint32(R)))
	S = r + 176
	aA = *(*int32)(unsafe.Add(a, uint32(S)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(l0+12))))
	U = T * aB
	*(*int32)(unsafe.Add(a, uint32(S))) = aA - U
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	aD = aC & 254
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(aD)
	V = 73
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if aE&4 != 0 {
		h = V
		goto d
	}
	f = T + 3
	s = int32(uint32(f) >> 2)
	if 19 < uint32(f) {
		goto q
	}
	W = 1
	if 7 < uint32(f) {
		goto r
	}
	X = W
s:
	h = X
d:
	aF = *(*int32)(unsafe.Add(a, uint32(R)))
	ab = aF + 176
	aG = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = aG + U
	ac = l0 + 14
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	aI = aH | 1
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(aI)
	Fn2231(m, r+h*12+712, r+1600, l0)
	a = m.M
p:
	goto a
j:
	if 32771 < uint32(c) {
		d = D
		goto b
	}
	if uint32(c) < 68 {
		goto t
	}
	G = k
u:
	H = G + -1
	I = base.I32_clz(H)
	d = int32(uint32(H)>>(uint(29-I)%32))&3 - I<<2 + 121
	goto b
k:
	F = (k + E) & 14
	goto l
t:
	G = (k + 3) & 60
	goto u
f:
	goto a
c:
	*(*uint8)(unsafe.Add(a, uint32(l0+14))) = uint8(C)
	P = l0 + 44
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	Fn2272(m, n, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(P))) = 0
	p = av + 20
	aw = Fn2273(m, l0, p)
	a = m.M
	e = (l0 + -1) & -4194304
	Q = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if Q != 0 {
		goto v
	}
	Fn2274(m, e, p)
	a = m.M
	goto a
m:
	L = K
	goto n
v:
	ax = *(*int32)(unsafe.Add(a, uint32(e+80)))
	if Q == ax {
		Fn2275(m, e, p)
		a = m.M
		goto a
	}
	Fn2276(m, e, 0)
	a = m.M
	goto f
q:
	if 32771 < uint32(f) {
		h = V
		goto d
	}
	if uint32(f) < 68 {
		goto w
	}
	Y = s
x:
	Z = Y + -1
	aa = base.I32_clz(Z)
	h = int32(uint32(Z)>>(uint(29-aa)%32))&3 - aa<<2 + 121
	goto d
r:
	X = (s + W) & 14
	goto s
w:
	Y = (s + 3) & 60
	goto x
}
func Fn2234(m *base.Module, l0 int32) {
	a := m.M
	var b, h, i, d, e, j, k, l, f, t, n, c, u, o, p, g int32
	var q, v, r, s, w int32
	_ = u
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	h = b + 8
	i = 10000
	d = 0
b:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e != 0 {
		goto c
	}
	j = 1
d:
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	if e == 0 {
		goto e
	}
	k = d + -1
	if uint32(d) < 2 {
		goto f
	}
	l = Fn12372(m)
	a = m.M
	if l != 0 {
		goto g
	}
a:
	if uint32(k) < 100 {
		goto h
	}
	o = 100
i:
	p = i + -1
	if p != 0 {
		i = p
		d = o
		goto b
	}
	Fn2214(m, 21, 17059238, 0)
	a = m.M
e:
	g = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g+96))) = l0
k:
	*(*int32)(unsafe.Add(a, uint32(l0+100))) = g
	q = 0
	*(*int32)(unsafe.Add(a, uint32(l0+96))) = q
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b))) = v + r
	s = b + 4
	w = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = w + r
	return
c:
	j = e
	goto d
f:
	f = 0
	t = m.G0
	n = 16
	c = t - n
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(f)
	u = Fn12324(m, 20131428, f, c, f)
	a = m.M
	m.G0 = c + n
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[47])) = l
	goto a
h:
	o = k
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	goto k
}
func Fn2383(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var c, t, b, l, d, u, n, e, v, o, p, j, w, f, g, q int32
	var k, x, h, i, r, s int32
	_ = u
	c = l0 + 40
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	b = t
b:
	l = b & 3
	if l != 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	u = base.B2i32(d == b)
	if d == b {
		goto d
	}
	n = d
e:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	if d == b {
		goto f
	}
	s = d
g:
	b = s
	goto b
a:
	return
f:
	p = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	if p == 0 {
		goto h
	}
	j = p + 4
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	f = w
i:
	*(*int32)(unsafe.Add(a, uint32(l1))) = f
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	if g == f {
		goto j
	}
	q = g
k:
	*(*int32)(unsafe.Add(a, uint32(j))) = q
	if g != f {
		f = g
		goto i
	}
h:
	k = l0 + 40
	x = *(*int32)(unsafe.Add(a, uint32(k)))
	h = x
l:
	i = *(*int32)(unsafe.Add(a, uint32(k)))
	if i == h {
		goto m
	}
	r = i
n:
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	if i != h {
		h = i
		goto l
	}
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l1))) = b & -4
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	v = base.B2i32(e == b)
	if e == b {
		goto o
	}
	o = e
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if v == 0 {
		s = e
		goto g
	}
	goto a
d:
	n = b | 1
	goto e
o:
	o = l | l1
	goto p
j:
	q = l1
	goto k
m:
	r = h&-4 | 2
	goto n
}
func Fn2399(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, u, g, h, i, v, w, j, x, k, l, y, z, n, A, o int32
	var p, B, C, D, b, d, q, r, E, F, G, c, s, t, e int32
	f = 20200580
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if u != 20212576 {
		e = f
		goto b
	}
	if 5 < uint32(l2) {
		goto e
	}
	g = 1
	if g<<(uint(l2)%32)&51 != 0 {
		e = f
		goto b
	}
	if l0 == l1 {
		d = g
		goto f
	}
	h = 20
	i = l0 + h
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	w = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	j = Fn2161(m, v, w, 2)
	a = m.M
	if j != 1 {
		b = j
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	k = Fn2182(m, x)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	l = 8
	y = *(*int32)(unsafe.Add(a, uint32(l0+l)))
	z = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	n = Fn2161(m, y, z, 2)
	a = m.M
	if n != 1 {
		b = n
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	o = Fn2161(m, A, 20253600, 2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
	p = 16
	B = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	C = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	D = Fn2161(m, B, C, 2)
	a = m.M
	b = D
a:
	if b == -1 {
		goto d
	}
	d = b
f:
	if l2 == 3 {
		goto g
	}
	q = d
h:
	if q != 0 {
		goto i
	}
	r = 20151784
j:
	return r
b:
	return e
d:
	e = 0
	goto b
e:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[6]))
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	c = Fn3051(m, 16886895)
	a = m.M
	if c == E {
		goto c
	}
	Fn4106(m, G, F, c)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	goto d
g:
	q = base.B2i32(d == 0)
	goto h
i:
	r = 20151768
	goto j
}
func Fn2455(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, i, j, c, k, l, n, o, d, p, e, q, r, s, f int32
	var t, g, u int32
	h = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if h != -1 {
		u = h
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		j = b + i<<3
		if uint32(j) < uint32(b) {
			d = 0
		} else {
			c = b
			k = 0
			for {
				l = *(*int32)(unsafe.Add(a, uint32(c+4)))
				n = (l^l<<16^89869747)*-650169129 ^ k
				o = c + 8
				if uint32(o) <= uint32(j) {
					c = o
					k = n
					continue
				}
				break
				break
			}
			d = n
		}
		p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if (p+i)&1 != 0 {
			e = d
		} else {
			e = d ^ -444359339
		}
		q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if (p-q)&1 != 0 {
			r = e ^ 1827548628
		} else {
			r = e
		}
		s = 1927868237
		f = r ^ (q*s + s)
		t = (int32(uint32(f)>>11)^int32(uint32(f)>>25)^f)*69069 + 907133923
		if t == -1 {
			g = 590923713
		} else {
			g = t
		}
		*(*int32)(unsafe.Add(a, uint32(l0+24))) = g
		u = g
	}
	return u
}
func Fn2479(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, o, q, r, s, t, u, N, O, P, f, d, h, v, w int32
	var x, y, g, i, j, z, A, B, Q, R, k, C, D, e, E, S int32
	var T, F, U, G, V, H, W, X, Y, Z, I, p, aa, c, l, ab int32
	var ac, ad, n, J int32
	var ae, K, af int64
	L = m.G0
	b = L - 32
	m.G0 = b
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ae
	K = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = K
	af = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = af
	o = base.I32_wrap_i64(K)
	if o == 0 {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < q {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = q + 1
d:
	r = b + 8
	if r != 0 {
		goto h
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(t+88)))
	if u == s {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if N != 0 {
		g = s
		goto a
	}
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4114(m, t, P, 16921545)
	a = m.M
	i = O
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j == 0 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < z {
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		goto b
	}
	Fn2143(m, j)
	a = m.M
b:
	if i != 0 {
		goto j
	}
	J = 0
k:
	m.G0 = b + 32
	return J
a:
	i = g
	goto e
h:
	f = 0
	d = Fn1557(m, f)
	a = m.M
	if d == f {
		g = f
		goto a
	}
	h = Fn1574(m, d, r)
	a = m.M
	if h != 0 {
		goto l
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		g = f
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		g = f
		goto a
	}
	Fn2143(m, d)
	a = m.M
	i = 0
	goto e
l:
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
	g = d
	goto a
j:
	B = 20293796
	Q = 0
	R = m.G0
	k = R - 16
	m.G0 = k
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(C+56)))
	if D == Q {
		goto m
	}
	e = D
n:
	E = int32(*(*int8)(unsafe.Add(a, uint32(e+38))))
	if 2 < E {
		goto o
	}
	if E == 1 {
		goto g
	}
	S = *(*int32)(unsafe.Add(a, uint32(e+28)))
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	F = T & -2
	U = *(*int32)(unsafe.Add(a, uint32(F+120)))
	if uint32(F+U<<1+128) <= uint32(S) {
		goto g
	}
o:
	G = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if G != 0 {
		e = G
		goto n
	}
m:
	V = *(*int32)(unsafe.Add(a, uint32(C+8)))
	H = V + 3844
p:
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	X = Fn507(m, W, B, k+12)
	a = m.M
	if X != 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, _consts[19]))
	Fn4110(m, Y, B)
	a = m.M
q:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+12))
	m.G0 = k + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	I = 17038945
	p = 0
	aa = m.G0
	c = aa - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	l = Fn4647(m, I, p)
	a = m.M
	if l < p {
		n = p
		goto c
	}
	if l != 0 {
		goto r
	}
	n = 20199788
c:
	m.G0 = c + 16
	J = n
	goto k
g:
	H = e + 16
	goto p
r:
	ab = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ab
	if l == 1 {
		ac = Fn4648(m, c+8, c+4)
		a = m.M
		n = ac
		goto c
	}
	ad = Fn4649(m, c+8, c+4, 0, l)
	a = m.M
	n = ad
	goto c
}
func Fn2486(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, I, i, j, J, K, L, k, N, ax, O, l, n, P, Q, o int32
	var p, R, S, T, q, U, ay, V, r, s, f, W, t, u, X, Y int32
	var Z, v, aa, az, ab, w, x, ac, ad, y, z, ae, af, ag, A, ah int32
	var aA, ai, B, C, d, aj, aB, ak, D, E, b, F, aC, al, am, an int32
	var ao, ap, aq, G, ar, aD, as, aE, g, c, H, aF, at, aG, aH, aI int32
	var au, aJ, aK, aL, h, av, aw int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20214736 {
		goto d
	}
	if e == 20215312 {
		goto d
	}
	I = 20214736
	i = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if i != 0 {
		goto p
	}
	j = e
q:
	if j != I {
		goto r
	}
	n = 1
k:
	if n != 0 {
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = 20215312
	o = *(*int32)(unsafe.Add(a, uint32(P+172)))
	if o != 0 {
		goto s
	}
	p = P
t:
	if p != Q {
		goto u
	}
	s = 1
l:
	if s == 0 {
		return 20200580
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if f == 20214736 {
		goto a
	}
	if f == 20215312 {
		goto a
	}
	W = 20214736
	t = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if t != 0 {
		goto v
	}
	u = f
w:
	if u != W {
		goto x
	}
	x = 1
m:
	if x != 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	ad = 20215312
	y = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	if y != 0 {
		goto y
	}
	z = ac
z:
	if z != ad {
		goto A
	}
	C = 1
n:
	if C != 0 {
		goto a
	}
	return 20200580
e:
	n = l
	goto k
p:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if L < 1 {
		l = K
		goto e
	}
	k = i + 16
	N = L
B:
	ax = *(*int32)(unsafe.Add(a, uint32(k)))
	if ax == I {
		goto C
	}
	O = N + -1
	if O == 0 {
		l = K
		goto e
	}
	k = k + 4
	N = O
	goto B
D:
	l = 0
	goto e
r:
	J = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if J != 0 {
		j = J
		goto q
	}
	goto D
C:
	n = 1
	goto k
f:
	s = r
	goto l
s:
	S = 0
	T = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if T < 1 {
		r = S
		goto f
	}
	q = o + 16
	U = T
E:
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if ay == Q {
		goto F
	}
	V = U + -1
	if V == 0 {
		r = S
		goto f
	}
	q = q + 4
	U = V
	goto E
G:
	r = 0
	goto f
u:
	R = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if R != 0 {
		p = R
		goto t
	}
	goto G
F:
	s = 1
	goto l
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20214736 {
		D = d
		goto o
	}
	if d == 20215312 {
		D = d
		goto o
	}
	aj = 20214736
	aB = Fn2626(m, d, aj)
	a = m.M
	if aB != 0 {
		goto H
	}
	ak = 20215312
I:
	D = ak
o:
	E = 0
	b = Fn2623(m, D, E)
	a = m.M
	if b == E {
		g = E
		goto b
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = F
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	aC = Fn2475(m, b, l0)
	a = m.M
	if -1 < aC {
		goto J
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < al {
		g = F
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = am
	if am != 0 {
		g = F
		goto b
	}
	Fn2143(m, b)
	a = m.M
	c = 0
K:
	if c == 0 {
		goto c
	}
	if l0 != l1 {
		goto L
	}
	return c
g:
	x = w
	goto m
v:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if Z < 1 {
		w = Y
		goto g
	}
	v = t + 16
	aa = Z
M:
	az = *(*int32)(unsafe.Add(a, uint32(v)))
	if az == W {
		goto N
	}
	ab = aa + -1
	if ab == 0 {
		w = Y
		goto g
	}
	v = v + 4
	aa = ab
	goto M
O:
	w = 0
	goto g
x:
	X = *(*int32)(unsafe.Add(a, uint32(u+128)))
	if X != 0 {
		u = X
		goto w
	}
	goto O
N:
	x = 1
	goto m
h:
	C = B
	goto n
y:
	af = 0
	ag = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if ag < 1 {
		B = af
		goto h
	}
	A = y + 16
	ah = ag
P:
	aA = *(*int32)(unsafe.Add(a, uint32(A)))
	if aA == ad {
		goto Q
	}
	ai = ah + -1
	if ai == 0 {
		B = af
		goto h
	}
	A = A + 4
	ah = ai
	goto P
R:
	B = 0
	goto h
A:
	ae = *(*int32)(unsafe.Add(a, uint32(z+128)))
	if ae != 0 {
		z = ae
		goto z
	}
	goto R
Q:
	C = 1
	goto n
c:
	return 0
H:
	ak = aj
	goto I
b:
	c = g
	goto K
J:
	an = *(*int32)(unsafe.Add(a, _consts[1]))
	ao = *(*int32)(unsafe.Add(a, uint32(an+3836)))
	ap = ao + 4
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	G = b + -8
	*(*int32)(unsafe.Add(a, uint32(aq))) = G
	ar = b + -4
	aD = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq | aD&3
	as = an + 3824
	aE = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = aE + 1
	*(*int32)(unsafe.Add(a, uint32(G))) = ao
	*(*int32)(unsafe.Add(a, uint32(ap))) = G
	g = b
	goto b
L:
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if H == 20214736 {
		goto i
	}
	if H == 20215312 {
		goto i
	}
	aF = Fn2626(m, H, 20214736)
	a = m.M
	if aF != 0 {
		goto i
	}
	at = l1 + 4
	aG = *(*int32)(unsafe.Add(a, uint32(at)))
	aH = Fn2626(m, aG, 20215312)
	a = m.M
	if aH == 0 {
		goto S
	}
i:
	aI = Fn2475(m, c, l1)
	a = m.M
	h = aI
j:
	if h == 0 {
		return c
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < av {
		goto c
	}
	aw = av + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = aw
	if aw != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
	goto c
S:
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	if au == 20191392 {
		aJ = Fn2476(m, c, l1)
		a = m.M
		h = aJ
		goto j
	}
	if au == 20194384 {
		aK = Fn2476(m, c, l1)
		a = m.M
		h = aK
		goto j
	}
	aL = Fn2477(m, c, l1)
	a = m.M
	h = aL
	goto j
}
func Fn2490(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, o, d, e, p, q, r, f, s, G, t, g, h, u, v, i int32
	var j, w, x, y, k, z, H, A, l, n, b, B, C, D, E, F int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20214736 {
		goto a
	}
	if c == 20215312 {
		goto a
	}
	o = 20214736
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto h
	}
	e = c
i:
	if e != o {
		goto j
	}
	h = 1
d:
	if h != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	v = 20215312
	i = *(*int32)(unsafe.Add(a, uint32(u+172)))
	if i != 0 {
		goto k
	}
	j = u
l:
	if j != v {
		goto m
	}
	n = 1
e:
	if n == 0 {
		return 20200580
	}
a:
	b = Fn2483(m, l0, l1)
	a = m.M
	if b != 0 {
		goto n
	}
	return 0
b:
	h = g
	goto d
h:
	q = 0
	r = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if r < 1 {
		g = q
		goto b
	}
	f = d + 16
	s = r
o:
	G = *(*int32)(unsafe.Add(a, uint32(f)))
	if G == o {
		goto p
	}
	t = s + -1
	if t == 0 {
		g = q
		goto b
	}
	f = f + 4
	s = t
	goto o
q:
	g = 0
	goto b
j:
	p = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if p != 0 {
		e = p
		goto i
	}
	goto q
p:
	h = 1
	goto d
c:
	n = l
	goto e
k:
	x = 0
	y = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if y < 1 {
		l = x
		goto c
	}
	k = i + 16
	z = y
r:
	H = *(*int32)(unsafe.Add(a, uint32(k)))
	if H == v {
		goto s
	}
	A = z + -1
	if A == 0 {
		l = x
		goto c
	}
	k = k + 4
	z = A
	goto r
t:
	l = 0
	goto c
m:
	w = *(*int32)(unsafe.Add(a, uint32(j+128)))
	if w != 0 {
		j = w
		goto l
	}
	goto t
s:
	n = 1
	goto e
n:
	Fn2491(m, l0, b)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto f
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	D = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < D {
		goto g
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, _consts[48])) = E
	if E != 0 {
		goto g
	}
	Fn2143(m, 20199788)
	a = m.M
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < F {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = F + 1
u:
	return l0
}
func Fn2525(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, ai, j, k, aj, ak, h, al, B, l, C, D, e, am, E, F int32
	var u, v, G, b, an, n, o, ao, ap, i, aq, H, p, I, J, f int32
	var ar, K, L, w, x, N, c, q, O, y, P, as, at, r, s, au int32
	var av, Q, d, R, S, T, U, V, z, W, aw, X, ax, Y, Z, aa int32
	var ab, t, ac, ad, ae, af, ag, ah, g int32
	_, _, _, _ = al, am, aq, ar
	A = 0
	if 1029 < uint32(l0+5) {
		goto h
	}
	b = l0<<4 + 20253584
b:
	if b == 0 {
		g = A
		goto a
	}
	if 1029 < uint32(l1+5) {
		goto i
	}
	c = l1<<4 + 20253584
c:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if c != 0 {
		goto j
	}
	if 1073741823 < q {
		g = A
		goto a
	}
	O = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = O
	y = 0
	if O == y {
		ag = b
		ah = y
		goto d
	}
	g = y
a:
	return g
h:
	if 2147483646 < uint32(l0+1073741823) {
		goto k
	}
	ai = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27])))
	if k == ai {
		goto l
	}
	aj = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[27]))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[28]))) = ak + -1
	Fn2196(m, k)
	a = m.M
	l = k
m:
	C = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = l0 ^ C - C
	D = 8
	*(*int32)(unsafe.Add(a, uint32(l+D))) = int32(uint32(l0)>>30)&2 | D
	b = l
	goto b
k:
	e = Fn2371(m, 20)
	a = m.M
	if e != 0 {
		goto n
	}
	am = Fn4136(m)
	a = m.M
	b = 0
	goto b
l:
	h = Fn2371(m, 16)
	a = m.M
	if h == 0 {
		al = Fn4136(m)
		a = m.M
		b = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20190420
	B = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < B {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = B + 1
o:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = 1
	l = h
	goto m
n:
	E = l0 >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < F {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = F + 1
p:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(l0)>>30)&2 | 16
	u = e + 12
	v = l0 ^ E - E
q:
	*(*int32)(unsafe.Add(a, uint32(u))) = v & 1073741823
	G = int32(uint32(v) >> 30)
	if G != 0 {
		u = u + 4
		v = G
		goto q
	}
	b = e
	goto b
i:
	if 2147483646 < uint32(l1+1073741823) {
		goto r
	}
	an = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	if o == an {
		goto s
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))) = ap + -1
	Fn2196(m, o)
	a = m.M
	p = o
t:
	I = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = l1 ^ I - I
	J = 8
	*(*int32)(unsafe.Add(a, uint32(p+J))) = int32(uint32(l1)>>30)&2 | J
	c = p
	goto c
r:
	f = Fn2371(m, 20)
	a = m.M
	if f != 0 {
		goto u
	}
	ar = Fn4136(m)
	a = m.M
	c = 0
	goto c
s:
	i = Fn2371(m, 16)
	a = m.M
	if i == 0 {
		aq = Fn4136(m)
		a = m.M
		c = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20190420
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < H {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = H + 1
v:
	Fn2196(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	p = i
	goto t
u:
	K = l1 >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	L = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = L + 1
w:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(l1)>>30)&2 | 16
	w = f + 12
	x = l1 ^ K - K
x:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	N = int32(uint32(x) >> 30)
	if N != 0 {
		w = w + 4
		x = N
		goto x
	}
	c = f
	goto c
d:
	Fn2143(m, ag)
	a = m.M
	g = ah
	goto a
j:
	if 1073741823 < q {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
y:
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 1
z:
	as = 20199788
	at = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49])))
	if s == at {
		goto A
	}
	au = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[49]))) = au
	av = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[50]))) = av + -1
	Fn2196(m, s)
	a = m.M
	d = s
B:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = c
	*(*int32)(unsafe.Add(a, uint32(d+8))) = b
	R = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < R {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = R + 1
C:
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = z
	W = d + -4
	aw = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | aw&3
	*(*int32)(unsafe.Add(a, uint32(d+16))) = as
	X = S + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = z
	t = d
D:
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < ac {
		goto e
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = ad
	if ad != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ae {
		g = t
		goto a
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = af
	if af != 0 {
		g = t
		goto a
	}
	ag = c
	ah = t
	goto d
E:
	Y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Y {
		goto f
	}
	Z = Y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Z
	if Z != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto g
	}
	ab = aa + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ab
	if ab != 0 {
		goto g
	}
	Fn2143(m, c)
	a = m.M
g:
	t = 0
	goto D
A:
	Q = Fn4219(m, 20216144)
	a = m.M
	if Q == 0 {
		goto E
	}
	d = Q
	goto B
}
func Fn2526(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var b, n, o, p, K, q, r, L, s, t, N, e, O, P, f, g int32
	var Q, h, u, c, v, w, x, R, y, z, S, A, B, T, i, U int32
	var V, j, d, W, C, D, E, X, F, G, Y, H, I, Z, k, aa int32
	var ab, l, J int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if b != 20199788 {
		goto r
	}
	h = 1
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = h
	u = h
t:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c != 20199788 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = u >> 31 & 2147483647
v:
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d != 20199788 {
		goto w
	}
	W = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = W>>31 ^ 2147483647
x:
	return 0
d:
	return J
r:
	if b == 20199788 {
		e = 1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if o != 20190420 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 15 < uint32(p) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = K * (q - p&3)
	f = q
f:
	if f == 0 {
		J = -1
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g != -2147483648 {
		goto y
	}
	h = -2147483647
	goto s
g:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, n, P, 16944509)
	a = m.M
	f = O
	goto f
a:
	f = e
	goto f
e:
	r = *(*int32)(unsafe.Add(a, uint32(o+48)))
	if r == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(r+132)))
	if L == 0 {
		goto g
	}
	s = Fn504(m, b, 0)
	a = m.M
	if s != -1 {
		goto h
	}
	t = *(*int32)(unsafe.Add(a, uint32(n+88)))
	if t == 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(t+4)))
	if N != 0 {
		e = 0
		goto a
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = s
	e = 1
	goto a
y:
	if g != 0 {
		u = g
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, Q, 16877021)
	a = m.M
	return -1
i:
	J = -1
	goto d
u:
	if c == 20199788 {
		i = 1
		goto b
	}
	v = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if w != 20190420 {
		goto j
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(x) {
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(c+12)))
	y = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = R * (y - x&3)
	j = y
k:
	if j == 0 {
		goto i
	}
	goto v
l:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, v, V, 16944509)
	a = m.M
	j = U
	goto k
b:
	j = i
	goto k
j:
	z = *(*int32)(unsafe.Add(a, uint32(w+48)))
	if z == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(z+132)))
	if S == 0 {
		goto l
	}
	A = Fn504(m, c, 0)
	a = m.M
	if A != -1 {
		goto m
	}
	B = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if B == 0 {
		goto m
	}
	T = *(*int32)(unsafe.Add(a, uint32(B+4)))
	if T != 0 {
		i = 0
		goto b
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	i = 1
	goto b
w:
	if d == 20199788 {
		k = 1
		goto c
	}
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	D = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if D != 20190420 {
		goto n
	}
	E = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(E) {
		goto n
	}
	X = *(*int32)(unsafe.Add(a, uint32(d+12)))
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = X * (F - E&3)
	l = F
o:
	if l != 0 {
		goto x
	}
	goto i
p:
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4114(m, C, ab, 16944509)
	a = m.M
	l = aa
	goto o
c:
	l = k
	goto o
n:
	G = *(*int32)(unsafe.Add(a, uint32(D+48)))
	if G == 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, uint32(G+132)))
	if Y == 0 {
		goto p
	}
	H = Fn504(m, d, 0)
	a = m.M
	if H != -1 {
		goto q
	}
	I = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if I == 0 {
		goto q
	}
	Z = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if Z != 0 {
		k = 0
		goto c
	}
q:
	*(*int32)(unsafe.Add(a, uint32(l2))) = H
	k = 1
	goto c
}
func Fn2561(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, h, g, i, j, C, D, k, l, b, n, E, o, F, e, p int32
	var q, G, r, s, t, u, v, f, H, w, x, y, z, A, I, B int32
	var J, d int32
	c = 0
	h = 20216492
	g = *(*int32)(unsafe.Add(a, _consts[51]))
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	if g&4 == c {
		l = i
		goto d
	}
	j = *(*int32)(unsafe.Add(a, _consts[53]))
	C = *(*int32)(unsafe.Add(a, uint32(j+16)))
	D = *(*int32)(unsafe.Add(a, uint32(j+12)))
	k = C + D
	l = i + k<<2 + (k+3)&-4 + 4
d:
	b = Fn4220(m, l, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != c))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
	n = *(*int32)(unsafe.Add(a, _consts[54]))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = n + 1
e:
	Fn2196(m, b)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, _consts[51])))
	if E&4 == 0 {
		goto b
	}
	Fn1892(m, b, h)
	a = m.M
b:
	if b == 0 {
		d = c
		goto a
	}
	o = 8
	*(*int64)(unsafe.Add(a, uint32(b+o))) = 0
	F = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	e = Fn570(m, F)
	a = m.M
	if e != 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		d = c
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		d = c
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return d
f:
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = Fn570(m, G)
	a = m.M
	if r != 0 {
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < u {
		d = c
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if v != 0 {
		d = c
		goto a
	}
	Fn2143(m, e)
	a = m.M
	return 0
g:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 1
	*(*int32)(unsafe.Add(a, uint32(b+12))) = r
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	f = b + -8
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H == 0 {
		goto h
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	d = b
	goto a
h:
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(z))) = f
	A = b + -4
	I = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | I&3
	B = w + 3824
	J = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = f
	goto i
}
func Fn2582(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, j, g, c, k, l, x, b, y, d, z, A, B, C, D, n int32
	var E, o, F, G, p, H, q, h, r, I, s, t, u, v, w, i int32
	var e int32
	_, _ = D, H
	f = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if j != -1 {
		e = j
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = *(*int32)(unsafe.Add(a, _consts[3]))
	k = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(k) <= uint32(f) {
		goto b
	}
	if uint32(f) < uint32(k+-16384) {
		goto b
	}
	l = 16925746
	x = m.G0
	b = x - 112
	m.G0 = b
	y = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if uint32(b) < uint32(y) {
		goto c
	}
	d = c + 44
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z != 0 {
		o = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	A = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l
	B = base.I32_div_s(A-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	C = *(*int32)(unsafe.Add(a, _consts[55]))
	D = Fn4107(m, c, C, 16858369, b+16)
	a = m.M
	n = -1
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = E + n
	o = n
d:
	m.G0 = b + 112
	if o != 0 {
		e = -1
		goto a
	}
b:
	if 1 <= g {
		goto e
	}
	v = 374761393
f:
	w = v + (g ^ 375633090)
	if w == -1 {
		goto g
	}
	i = w
h:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = i
	e = i
a:
	m.G0 = f
	return e
c:
	F = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	G = base.I32_div_s(F-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	p = b + 32
	H = Fn12656(m, p, 80, 16858325, b)
	a = m.M
	Fn4733(m, 16894494, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = 374761393
	h = l0 + 16
	r = g
i:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	s = Fn2164(m, I)
	a = m.M
	if s == -1 {
		e = -1
		goto a
	}
	t = base.I32_rotl(s*-2048144777+q, int32(13)) * -1640531535
	u = r + -1
	if u != 0 {
		q = t
		h = h + 4
		r = u
		goto i
	}
	v = t
	goto f
g:
	i = 1546275796
	goto h
}
func Fn2722(m *base.Module, l0 int32) {
	a := m.M
	var e, f, d, q, g, h, i, j, r, s, k, t, u, b, l, n int32
	var c, o, p, v, w int32
	e = 0
	f = -4
	d = l0 + f
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	g = q & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = i + 4
	r = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = r&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	k = s + 3824
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t + -1
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = u & 1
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
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(v+160)))
	m.T0[w].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2808(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, i, f, w, j, x, k, y, l, z, d, A, n, B, C int32
	var D, E, F, G, c, o, p, q, r, s, g, t, H, u, I, h int32
	var e int32
	_, _ = z, F
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	i = Fn2633(m, l0, 20280536, b+8)
	a = m.M
	if i != 0 {
		e = i
		goto a
	}
	f = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	j = *(*int32)(unsafe.Add(a, uint32(w+88)))
	if j == f {
		k = f
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+4)))
	k = x
d:
	if k != 0 {
		e = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y != 0 {
		goto e
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l
	z = Fn2634(m, l0, 20279700, b+12, 0)
	a = m.M
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d&l != 0 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	n = A + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	if d != 1 {
		goto f
	}
e:
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[6]))
	F = Fn4102(m, E, 16928461, b)
	a = m.M
	e = D
a:
	m.G0 = b + 16
	return e
f:
	G = Fn563(m, l0)
	a = m.M
	if G != 0 {
		goto g
	}
	Fn4146(m, 16961894, 23)
	a = m.M
	h = 0
c:
	e = h
	goto a
g:
	c = Fn4219(m, 20187472)
	a = m.M
	if c == 0 {
		h = 0
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < o {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
h:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	t = c + -4
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | H&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = l0
	u = p + 3824
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	h = c
	goto c
}
func Fn2810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, b, e, k, p, i, q, c, d, C, D, g, r, l, E, F int32
	var G, H, I, f, J, K, L, N, n, s, t, u, v, w, O, x int32
	var y, z, o, j, P, A, h int32
	_ = H
	B = m.G0
	b = B - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 1
	k = 20279564
	p = 12
	i = b + p
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(e+192)))
	d = q + (c^2534945)&4095*p
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56])))
	if C != c {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	if D != k {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59])))
	if g != 0 {
		goto g
	}
	l = 1
e:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v != 1 {
		goto h
	}
	w = e + 136
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O != 1181 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		h = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = x + 1
	h = l0
b:
	m.G0 = b + 16
	return h
d:
	if c != 0 {
		f = c
		goto c
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(e+206))))
	if 999 < uint32(E) {
		f = c
		goto c
	}
	F = *(*int32)(unsafe.Add(a, _consts[57]))
	if F != 20226624 {
		f = c
		goto c
	}
	G = *(*int32)(unsafe.Add(a, _consts[58]))
	if 100 < G {
		f = c
		goto c
	}
	H = Fn2616(m, q, e)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(e+192)))
	f = I
c:
	J = Fn2631(m, e, k, i)
	a = m.M
	if -1 < J {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 1
	goto f
g:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if !(r < 1073741824) {
		l = g | 1
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = r + 1
	l = g
	goto e
j:
	if f == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, _consts[57]))
	if K != 20226624 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, _consts[58]))
	if 100 < L {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[59]))) = N & -2
	n = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60])))
	s = *(*int32)(unsafe.Add(a, _consts[61]))
	if 1073741823 < s {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[61])) = s + 1
k:
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[56]))) = f
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[60]))) = k
	t = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = u
	if u != 0 {
		goto a
	}
	Fn2143(m, n)
	a = m.M
a:
	goto f
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	if l2 != 0 {
		goto l
	}
	y = 20199788
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
	if l1 != 0 {
		goto n
	}
	z = 20199788
o:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = z
	o = Fn858(m, v&-2, b, 3, 0)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if j&1 != 0 {
		h = o
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	A = P + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	if A != 0 {
		h = o
		goto b
	}
	Fn2143(m, j)
	a = m.M
	h = o
	goto b
l:
	y = l2
	goto m
n:
	z = l1
	goto o
}
func Fn2931(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, e, f, x, c, g, k, l, y, z, n, o, b, p, A int32
	var q, r, s, t, u, h, v, B, w, C, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		i = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	return d
a:
	return i
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e == 0 {
		return 20199788
	}
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	g = *(*int32)(unsafe.Add(a, uint32(c+84)))
	k = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if g&4 == f {
		o = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+444)))
	y = *(*int32)(unsafe.Add(a, uint32(l+16)))
	z = *(*int32)(unsafe.Add(a, uint32(l+12)))
	n = y + z
	o = k + n<<2 + (n+3)&-4 + 4
d:
	b = Fn4220(m, o, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
e:
	Fn2196(m, b)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if A&4 == 0 {
		goto b
	}
	Fn1892(m, b, c)
	a = m.M
b:
	if b == 0 {
		i = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
f:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = b + -4
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | B&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	w = r + 3824
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	i = b
	goto a
}
func Fn2932(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, e, f, x, c, g, k, l, y, z, n, o, b, p, A int32
	var q, r, s, t, u, h, v, B, w, C, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		i = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	return d
a:
	return i
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if e == 0 {
		return 20199788
	}
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	g = *(*int32)(unsafe.Add(a, uint32(c+84)))
	k = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if g&4 == f {
		o = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+444)))
	y = *(*int32)(unsafe.Add(a, uint32(l+16)))
	z = *(*int32)(unsafe.Add(a, uint32(l+12)))
	n = y + z
	o = k + n<<2 + (n+3)&-4 + 4
d:
	b = Fn4220(m, o, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
e:
	Fn2196(m, b)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if A&4 == 0 {
		goto b
	}
	Fn1892(m, b, c)
	a = m.M
b:
	if b == 0 {
		i = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
f:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = b + -4
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | B&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	w = r + 3824
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	i = b
	goto a
}
func Fn2933(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, e, f, x, c, g, k, l, y, z, n, o, b, p, A int32
	var q, r, s, t, u, h, v, B, w, C, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		i = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	return d
a:
	return i
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if e == 0 {
		return 20199788
	}
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	g = *(*int32)(unsafe.Add(a, uint32(c+84)))
	k = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if g&4 == f {
		o = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+444)))
	y = *(*int32)(unsafe.Add(a, uint32(l+16)))
	z = *(*int32)(unsafe.Add(a, uint32(l+12)))
	n = y + z
	o = k + n<<2 + (n+3)&-4 + 4
d:
	b = Fn4220(m, o, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
e:
	Fn2196(m, b)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if A&4 == 0 {
		goto b
	}
	Fn1892(m, b, c)
	a = m.M
b:
	if b == 0 {
		i = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
f:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = b + -4
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | B&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	w = r + 3824
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	i = b
	goto a
}
func Fn2944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, e, f, x, c, g, k, l, y, z, n, o, b, p, A int32
	var q, r, s, t, u, h, v, B, w, C, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		i = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	return d
a:
	return i
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
		return 20199788
	}
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	g = *(*int32)(unsafe.Add(a, uint32(c+84)))
	k = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if g&4 == f {
		o = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+444)))
	y = *(*int32)(unsafe.Add(a, uint32(l+16)))
	z = *(*int32)(unsafe.Add(a, uint32(l+12)))
	n = y + z
	o = k + n<<2 + (n+3)&-4 + 4
d:
	b = Fn4220(m, o, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
e:
	Fn2196(m, b)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if A&4 == 0 {
		goto b
	}
	Fn1892(m, b, c)
	a = m.M
b:
	if b == 0 {
		i = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
f:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = b + -4
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | B&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	w = r + 3824
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	i = b
	goto a
}
func Fn2957(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, j, e, f, x, c, g, k, l, y, z, n, o, b, p, A int32
	var q, r, s, t, u, h, v, B, w, C, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		i = d
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = j + 1
	return d
a:
	return i
c:
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
		return 20199788
	}
	f = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	c = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[62])))
	g = *(*int32)(unsafe.Add(a, uint32(c+84)))
	k = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if g&4 == f {
		o = k
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+444)))
	y = *(*int32)(unsafe.Add(a, uint32(l+16)))
	z = *(*int32)(unsafe.Add(a, uint32(l+12)))
	n = y + z
	o = k + n<<2 + (n+3)&-4 + 4
d:
	b = Fn4220(m, o, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != f))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = c
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = p + 1
e:
	Fn2196(m, b)
	a = m.M
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if A&4 == 0 {
		goto b
	}
	Fn1892(m, b, c)
	a = m.M
b:
	if b == 0 {
		i = f
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = q + 1
f:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = h
	v = b + -4
	B = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | B&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	w = r + 3824
	C = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = C + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	i = b
	goto a
}
func Fn2959(m *base.Module, l0 int32) {
	a := m.M
	var e, f, c, s, g, h, i, j, k, t, u, l, v, w, n, d int32
	var b, o, p, x, y, q, r int32
	e = 0
	f = -4
	c = l0 + f
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	g = s & f
	h = l0 + -8
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g))) = i
	j = 4
	k = i + j
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = t&3 | g
	*(*int32)(unsafe.Add(a, uint32(h))) = e
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	l = u + 3824
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = v + -1
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = w & 1
	n = l0 + j
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == e {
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
	Fn3366(m, l0)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = *(*int32)(unsafe.Add(a, uint32(x+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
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
	return
}
func Fn3006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var ba, f, Y, Z, aa, ab, ac, A, bb, bc, ad, bd, be, bf, ae, af int32
	var ag, ah, ai, aj, ak, al, am, an, bg, ao, ap, bh, bi, aq, ar, as int32
	var bj, at, bk, bl, au, av, bm, aw, bn, ax, B, ay, az, aA, aB, aC int32
	var aD, p, aE, aF, bo, aG, aH, aI, aJ, aK, C, aL, D, bp, E, F int32
	var e, G, g, i, j, aM, bq, H, br, aN, aO, h, k, bs, bt, bu int32
	var bv, I, aP, q, r, J, K, L, aQ, aR, N, s, aS, O, aT, t int32
	var P, aU, aV, u, aW, b, l, bw, bx, by, bz, aX, Q, R, aY, aZ int32
	var S, bA, bB, bC, bD, v, T, w, U, n, o, x, a0, V, y, a1 int32
	var W, a2, z, X, a3, a4, d, c, bE, a5, bF, a6, a7, bG, bH, a8 int32
	var bI, bJ, a9, bK int32
	_ = bJ
	if l2 != 0 {
		goto e
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l3 != ba {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if f != 0 {
		goto p
	}
	B = 0
f:
	return B
e:
	if l3 == l2 {
		goto g
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if ay&64 != 0 {
		aD = 127
		goto q
	}
	az = 2
	aA = int32(uint32(ay)>>(uint(az)%32)) & 7
	if aA == az {
		goto r
	}
	aB = 1114111
s:
	if aA == 1 {
		goto t
	}
	aC = aB
u:
	aD = aC
q:
	p = l3 - l2
	aE = l0 + 12
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(aD) <= uint32(aF) {
		a5 = aF
		goto v
	}
	if l2 != 0 {
		goto h
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l3 != bo {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if aG&64 == 0 {
		goto w
	}
	c = 127
b:
	bE = *(*int32)(unsafe.Add(a, uint32(aE)))
	if uint32(bE) < uint32(c) {
		a7 = c
		goto x
	}
	a5 = c
v:
	bF = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if p <= bF-a6 {
		a8 = a6
		goto i
	}
	a7 = a5
x:
	bG = Fn2995(m, l0, p, a7)
	a = m.M
	if 0 <= bG {
		goto y
	}
	return -1
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if Y&64 != 0 {
		A = 127
		goto z
	}
	Z = 2
	aa = int32(uint32(Y)>>(uint(Z)%32)) & 7
	if aa == Z {
		goto A
	}
	ab = 1114111
B:
	if aa == 1 {
		goto C
	}
	ac = ab
D:
	A = ac
z:
	bb = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(bb) < uint32(A) {
		goto E
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f <= bc-ad {
		au = ad
		goto j
	}
E:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if bd != 0 {
		goto k
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0+32))))
	if be != 0 {
		goto k
	}
	bf = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+33))) = uint8(bf)
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ae {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 1
F:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	af = l1 + 16
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag&64 != 0 {
		al = 127
		goto G
	}
	ah = 2
	ai = int32(uint32(ag)>>(uint(ah)%32)) & 7
	if ai == ah {
		goto H
	}
	aj = 1114111
I:
	if ai == 1 {
		goto J
	}
	ak = aj
K:
	al = ak
G:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = al
	am = *(*int32)(unsafe.Add(a, uint32(af)))
	if am&32 == 0 {
		goto L
	}
	if am&64 != 0 {
		goto M
	}
	an = 28
N:
	ao = l1 + an
O:
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = ao
	ap = 0
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if bh != 0 {
		aq = ap
		ar = ap
		goto P
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	aq = int32(uint32(bi)>>2) & 7
	ar = f
P:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = ar
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = aq
	as = l0 + 20
	bj = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = bj + f
	B = 0
	goto f
A:
	ab = 65535
	goto B
C:
	ac = 255
	goto D
l:
	B = ax
	goto f
j:
	av = 0
	bm = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3043(m, bm, au, l1, av, f)
	a = m.M
	aw = l0 + 20
	bn = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = bn + f
	ax = av
	goto l
k:
	at = -1
	bk = Fn2995(m, l0, f, A)
	a = m.M
	if bk == at {
		ax = at
		goto l
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	au = bl
	goto j
H:
	aj = 65535
	goto I
J:
	ak = 255
	goto K
L:
	bg = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	ao = bg
	goto O
M:
	an = 20
	goto N
g:
	return 0
r:
	aB = 65535
	goto s
t:
	aC = 255
	goto u
i:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)))
	bJ = Fn3042(m, bI, a8, l1, l2, p, 0)
	a = m.M
	a9 = l0 + 20
	bK = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = bK + p
	goto g
h:
	if l2 != l3 {
		goto Q
	}
	c = 127
	goto b
w:
	aH = 2
	aI = int32(uint32(aG)>>(uint(aH)%32)) & 7
	if aI == aH {
		goto R
	}
	aJ = 1114111
S:
	if aI == 1 {
		goto T
	}
	aK = aJ
U:
	c = aK
	goto b
R:
	aJ = 65535
	goto S
T:
	aK = 255
	goto U
Q:
	C = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if C&64 != 0 {
		c = 127
		goto b
	}
	aL = l1 + 28
	D = int32(uint32(C)>>2) & 7
	if C&32 != 0 {
		E = aL
		goto V
	}
	bp = *(*int32)(unsafe.Add(a, uint32(aL)))
	E = bp
V:
	F = D * l2
	e = E + F
	G = D * l3
	g = E + G
	switch D + -1 {
	default:
	case 1:
		goto W
	case 2:
		goto X
	case 3:
		goto Y
	}
	i = e
Z:
	if uint32(i) < uint32(g) {
		goto aa
	}
	c = 127
	goto b
a:
	c = d
	goto b
W:
	u = e + (G-F)&-8
	if uint32(e) < uint32(u) {
		goto ab
	}
	n = 127
	o = e
	x = -128
c:
	if uint32(g) <= uint32(o) {
		d = n
		goto a
	}
	a0 = n
	V = o
	y = x
ac:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if y&a1 == 0 {
		X = a0
		a3 = y
		goto m
	}
	W = y
ad:
	if W != -128 {
		goto ae
	}
	a2 = 255
	z = -256
af:
	if z&a1 == 0 {
		X = a2
		a3 = z
		goto m
	}
	W = z
	goto ad
Y:
	aN = e + (G-F)&-16
	if uint32(e) < uint32(aN) {
		goto ag
	}
	K = 127
	L = e
	aQ = -128
ah:
	if uint32(g) <= uint32(L) {
		d = K
		goto a
	}
	aR = K
	N = L
	s = aQ
ai:
	aS = *(*int32)(unsafe.Add(a, uint32(N)))
	if aS&s == 0 {
		P = aR
		aU = s
		goto n
	}
	O = s
aj:
	if O != -128 {
		goto ak
	}
	aT = 255
	t = -256
al:
	if t&aS == 0 {
		P = aT
		aU = t
		goto n
	}
	O = t
	goto aj
X:
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	if i&3 == 0 {
		goto am
	}
	H = i
an:
	br = int32(*(*int8)(unsafe.Add(a, uint32(H))))
	if -1 < br {
		i = H + 1
		goto Z
	}
	d = 255
	goto a
am:
	j = i
ao:
	aM = j + 4
	if uint32(g) < uint32(aM) {
		goto ap
	}
	bq = *(*int32)(unsafe.Add(a, uint32(j)))
	if bq&-2139062144 == 0 {
		j = aM
		goto ao
	}
	c = 255
	goto b
ap:
	if j != g {
		H = j
		goto an
	}
	c = 127
	goto b
ag:
	aO = 127
	h = e
	k = -128
aq:
	bs = *(*int32)(unsafe.Add(a, uint32(h+4)))
	bt = *(*int32)(unsafe.Add(a, uint32(h)))
	bu = *(*int32)(unsafe.Add(a, uint32(h+8)))
	bv = *(*int32)(unsafe.Add(a, uint32(h+12)))
	I = bs | bt | bu | bv
	if I&k == 0 {
		q = aO
		r = k
		goto o
	}
	aP = 1114111
	if k == -128 {
		goto ar
	}
	if k == -65536 {
		d = aP
		goto a
	}
as:
	if 65536 <= uint32(I) {
		d = aP
		goto a
	}
	q = 65535
	r = -65536
o:
	J = h + 16
	if uint32(J) < uint32(aN) {
		aO = q
		h = J
		k = r
		goto aq
	}
	K = q
	L = J
	aQ = r
	goto ah
ar:
	if 256 <= uint32(I) {
		goto as
	}
	q = 255
	r = -256
	goto o
n:
	aV = N + 4
	if uint32(g) <= uint32(aV) {
		d = P
		goto a
	}
	aR = P
	N = aV
	s = aU
	goto ai
at:
	d = 1114111
	goto a
ak:
	if O == -65536 {
		goto at
	}
	aT = 65535
	t = -65536
	goto al
ab:
	aW = 127
	b = e
	l = -128
au:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b+2))))
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b+4))))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(b+6))))
	aX = bw | bx | by | bz
	if aX&l&65535 == 0 {
		v = aW
		T = b
		w = l
		goto d
	}
	if l == -128 {
		goto av
	}
	if l != -256 {
		goto aw
	}
	c = 65535
	goto b
ax:
	n = v
	o = U
	x = w
	goto c
d:
	U = T + 8
	if uint32(U) < uint32(u) {
		aW = v
		b = U
		l = w
		goto au
	}
	goto ax
ay:
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(b+10))))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(b+8))))
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(b+12))))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b+14))))
	if 256 <= uint32(bA|bB|bC|bD) {
		d = Q
		goto a
	}
	v = 255
	T = R
	w = -256
	goto d
aw:
	aY = 65535
	aZ = -65536
	S = b + 8
	if uint32(u) <= uint32(S) {
		n = aY
		o = S
		x = aZ
		goto c
	}
	v = aY
	T = S
	w = aZ
	goto d
av:
	Q = 65535
	if 256 <= uint32(aX&Q) {
		d = Q
		goto a
	}
	R = b + 8
	if uint32(R) < uint32(u) {
		goto ay
	}
	n = 255
	o = R
	x = -256
	goto c
az:
	d = X
	goto a
m:
	a4 = V + 2
	if uint32(a4) < uint32(g) {
		a0 = X
		V = a4
		y = a3
		goto ac
	}
	goto az
aA:
	c = 65535
	goto b
ae:
	if W == -256 {
		goto aA
	}
	a2 = 65535
	z = -65536
	goto af
y:
	bH = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	a8 = bH
	goto i
}
func Fn3065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var av, w, o, aw, G, p, H, I, ax, q, ay, r, az, J, s, aA int32
	var x, f, K, L, N, O, y, P, Q, R, z, S, T, aB, h, U int32
	var c, e, V, W, X, aC, aD, aE, aF, Y, aG, A, aH, aI, B, aJ int32
	var Z, aa, aK, C, t, ab, b, d, aL, ac, ad, ae, af, ag, ah, i int32
	var D, E, ai, aM, aN, aj, ak, aO, j, u, aP, k, al, aQ, am, aR int32
	var F, aS, aT, aU, an, ao, l, aV, aW, ap, aX, aq, ar, aY, aZ, as int32
	var a0, g, v, at, au, n int32
	_, _ = aP, aW
	av = m.G0
	w = av - 16
	m.G0 = w
	if l3 == -1 {
		goto l
	}
	if l3 < 1 {
		p = 0
		goto h
	}
	o = 0
m:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l1+o))))
	if aw == 0 {
		p = o
		goto h
	}
	G = o + 1
	if l3 != G {
		o = G
		goto m
	}
	p = l3
h:
	if p == l3 {
		goto n
	}
	H = 0
o:
	c = p
	e = H
p:
	V = -1
	if V < l2 {
		goto q
	}
	if c != 0 {
		goto r
	}
	W = 0
	if e == W {
		C = W
		goto e
	}
	X = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	t = X
f:
	n = t
d:
	m.G0 = w + 16
	return n
l:
	I = 0
	if l1&3 == I {
		f = l1
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if ax != 0 {
		goto s
	}
	U = l1 - l1
t:
	c = U
	e = I
	goto p
n:
	H = w + 12
	goto o
b:
	U = h - l1
	goto t
a:
	K = f + -5
	L = f + -4
u:
	N = 4
	O = K + N
	y = L + N
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	Q = -2139062144
	if (16843008-P|P)&Q == Q {
		K = O
		L = y
		goto u
	}
	R = O
	z = y
v:
	S = 1
	T = R + S
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aB != 0 {
		R = T
		z = z + S
		goto v
	}
	h = T
	goto b
s:
	q = l1 + 1
	if q&3 == 0 {
		f = q
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay == 0 {
		h = q
		goto b
	}
	r = l1 + 2
	if r&3 == 0 {
		f = r
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if az == 0 {
		h = r
		goto b
	}
	J = 3
	s = l1 + J
	if s&J == 0 {
		f = s
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aA == 0 {
		h = s
		goto b
	}
	x = l1 + 4
	if x&3 != 0 {
		h = x
		goto b
	}
	f = x
	goto a
q:
	ab = 0
	b = Fn3049(m, l1, c, ab, 16938035, e)
	a = m.M
	if b == ab {
		n = V
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if 0&base.B2i32(-1 < d) != 0 {
		goto i
	}
	if d < l2 {
		goto i
	}
	aL = Fn3002(m, l0, b)
	a = m.M
	v = aL
w:
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		n = v
		goto d
	}
	au = at + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = au
	if au != 0 {
		n = v
		goto d
	}
	Fn2143(m, b)
	a = m.M
	n = v
	goto d
e:
	t = C
	goto f
r:
	aC = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(aC) < 127 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aE = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c <= aD-aE {
		goto y
	}
x:
	aF = Fn2995(m, l0, c, 127)
	a = m.M
	if !(0 <= aF) {
		t = -1
		goto f
	}
y:
	Y = l1 + c
	aG = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aG != 1 {
		aa = l1
		goto j
	}
	A = l0 + 20
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aI = *(*int32)(unsafe.Add(a, uint32(A)))
	B = Fn3085(m, l1, Y, aH+aI)
	a = m.M
	aJ = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B + aJ
	if B != c {
		goto z
	}
	Z = 0
	if e == Z {
		C = Z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	t = 0
	goto f
j:
	aK = Fn3108(m, l0, l1, aa, Y, 3, 16938035, e)
	a = m.M
	C = aK
	goto e
z:
	aa = l1 + B
	goto j
i:
	ac = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if ac&64 != 0 {
		ah = 127
		goto A
	}
	ad = 2
	ae = int32(uint32(ac)>>(uint(ad)%32)) & 7
	if ae == ad {
		goto B
	}
	af = 1114111
C:
	if ae == 1 {
		goto D
	}
	ag = af
E:
	ah = ag
A:
	if l2 < d {
		goto F
	}
	i = l2
G:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(D) < uint32(ah) {
		goto H
	}
	ai = D
I:
	if i == 0 {
		goto g
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aN = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if aM-aN < i {
		aj = ai
		goto k
	}
g:
	j = l2 - d
	u = 0
	aP = base.B2i32(u < j)
	if u < j {
		goto J
	}
	k = u
K:
	al = l4 & 1
	if al != 0 {
		goto L
	}
	if u < j {
		goto M
	}
L:
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ao = aQ
N:
	l = 0
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = Fn3042(m, aV, ao, b, l, d, l)
	a = m.M
	ap = l0 + 20
	aX = *(*int32)(unsafe.Add(a, uint32(ap)))
	aq = aX + d
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	if al == l {
		g = l
		goto c
	}
	if j < 1 {
		g = l
		goto c
	}
	ar = -1
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	aZ = Fn3068(m, aY, aq, k, 32)
	a = m.M
	if aZ == ar {
		g = ar
		goto c
	}
	as = l0 + 20
	a0 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = a0 + k
	g = 0
c:
	v = g
	goto w
B:
	af = 65535
	goto C
D:
	ag = 255
	goto E
F:
	i = d
	goto G
k:
	ak = -1
	aO = Fn2995(m, l0, i, aj)
	a = m.M
	if aO == ak {
		g = ak
		goto c
	}
	goto g
O:
	if i == 0 {
		goto g
	}
	aj = E
	goto k
H:
	E = Fn3058(m, b, 0, d)
	a = m.M
	if uint32(D) < uint32(E) {
		goto O
	}
	ai = E
	goto I
J:
	k = j
	goto K
M:
	am = -1
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = l0 + 20
	aS = *(*int32)(unsafe.Add(a, uint32(F)))
	aT = Fn3068(m, aR, aS, k, 32)
	a = m.M
	if aT == am {
		g = am
		goto c
	}
	aU = *(*int32)(unsafe.Add(a, uint32(F)))
	an = aU + k
	*(*int32)(unsafe.Add(a, uint32(F))) = an
	ao = an
	goto N
}
func Fn3126(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var am, i, k, J, h, K, L, an, N, z, p, j, O, P, l, q int32
	var r, A, B, Q, R, S, T, s, n, U, V, C, W, X, c, a int32
	var g, Y, Z, u, aa, D, v, ab, E, ac, ad, ao, ae, F, w, af int32
	var ag, ah, t, o, d, e, f, G, H, ap, ai, aj, ak, x, al, I int32
	var y int32
	am = m.G0
	i = am - 16
	m.G0 = i
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = l0
	if 536870910 < l1 {
		goto g
	}
	k = Fn2357(m, l1<<2+4)
	b = m.M
	if k == 0 {
		goto g
	}
	J = 0
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = J
	h = l0 + l1
	if uint32(h) <= uint32(l0) {
		x = J
		goto h
	}
j:
	K = i + 12
	L = i + 8
	an = *(*int32)(unsafe.Add(b, uint32(L)))
	N = k + an<<2
	z = *(*int32)(unsafe.Add(b, uint32(K)))
	if uint32(z) < uint32(h) {
		goto k
	}
	d = N
	e = z
	f = 0
a:
	*(*int32)(unsafe.Add(b, uint32(K))) = e
	*(*int32)(unsafe.Add(b, uint32(L))) = (d - k) >> 2
	G = *(*int32)(unsafe.Add(b, uint32(i)+8))
	H = *(*int32)(unsafe.Add(b, uint32(i)+12))
	if f != 0 {
		goto l
	}
	if H == h {
		x = G
		goto h
	}
l:
	ap = int32(*(*uint8)(unsafe.Add(b, uint32(H))))
	*(*int32)(unsafe.Add(b, uint32(k+G<<2))) = ap | 56320
	ai = 1
	aj = G + ai
	*(*int32)(unsafe.Add(b, uint32(i)+8)) = aj
	ak = H + ai
	*(*int32)(unsafe.Add(b, uint32(i)+12)) = ak
	if uint32(ak) < uint32(h) {
		goto j
	}
	x = aj
h:
	al = 0
	*(*int32)(unsafe.Add(b, uint32(k+x<<2))) = al
	if l2 == al {
		y = k
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = x
	y = k
c:
	m.G0 = i + 16
	return y
g:
	I = 0
	if l2 == I {
		y = I
		goto c
	}
	*(*int32)(unsafe.Add(b, uint32(l2))) = -1
	y = I
	goto c
k:
	p = N
	j = z
m:
	O = int32(*(*int8)(unsafe.Add(b, uint32(j))))
	P = O & 255
	if 0 <= O {
		goto n
	}
	c = p
	a = j
	g = P
o:
	if 223 < uint32(g) {
		goto p
	}
	if 194 <= uint32(g) {
		goto q
	}
	d = c
	e = a
	f = 1
	goto a
r:
	d = t
	e = o
	f = 0
	goto a
b:
	if uint32(o) < uint32(h) {
		p = t
		j = o
		goto m
	}
	goto r
n:
	if j&3 == 0 {
		goto s
	}
	C = p
	W = j
	X = P
t:
	*(*int32)(unsafe.Add(b, uint32(C))) = X
	t = C + 4
	o = W + 1
	goto b
s:
	if uint32(j+4) <= uint32(h) {
		goto u
	}
	s = p
	n = j
i:
	if n != h {
		goto v
	}
	d = s
	e = n
	f = 0
	goto a
u:
	l = p
	q = j
w:
	r = *(*int32)(unsafe.Add(b, uint32(q)))
	if r&-2139062144 == 0 {
		goto x
	}
	s = l
	n = q
	goto i
y:
	s = S
	n = T
	goto i
x:
	*(*int32)(unsafe.Add(b, uint32(l+12))) = int32(uint32(r) >> 24)
	A = 127
	*(*int32)(unsafe.Add(b, uint32(l))) = r & A
	B = 8
	Q = 16
	*(*int32)(unsafe.Add(b, uint32(l+B))) = int32(uint32(r)>>(uint(Q)%32)) & A
	R = 4
	*(*int32)(unsafe.Add(b, uint32(l+R))) = int32(uint32(r)>>(uint(B)%32)) & A
	S = l + Q
	T = q + R
	if uint32(q+B) <= uint32(h) {
		l = S
		q = T
		goto w
	}
	goto y
v:
	U = int32(*(*int8)(unsafe.Add(b, uint32(n))))
	V = U & 255
	if U < 0 {
		c = s
		a = n
		g = V
		goto o
	}
	C = s
	W = n
	X = V
	goto t
p:
	if 239 < uint32(g) {
		goto z
	}
	Z = h - a
	if 2 < Z {
		goto A
	}
	u = 2
	if Z != u {
		goto d
	}
	aa = int32(*(*int8)(unsafe.Add(b, uint32(a+1))))
	if -65 < aa {
		d = c
		e = a
		f = u
		goto a
	}
	if 4294967199 < uint32(aa) {
		goto B
	}
	if g != 224 {
		goto d
	}
	d = c
	e = a
	f = u
	goto a
q:
	if !(2 <= h-a) {
		d = c
		e = a
		f = 0
		goto a
	}
	Y = int32(*(*int8)(unsafe.Add(b, uint32(a+1))))
	if !(Y <= -65) {
		d = c
		e = a
		f = 2
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g<<6 + Y&255 + -12416
	t = c + 4
	o = a + 2
	goto b
z:
	if uint32(g) <= 244 {
		goto C
	}
	d = c
	e = a
	f = 1
	goto a
A:
	D = 2
	v = int32(*(*int8)(unsafe.Add(b, uint32(a+1))))
	if -65 < v {
		d = c
		e = a
		f = D
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	if g != 224 {
		goto D
	}
	if 4294967200 <= uint32(v) {
		goto e
	}
	d = c
	e = a
	f = D
	goto a
d:
	d = c
	e = a
	f = 0
	goto a
B:
	if g == 237 {
		d = c
		e = a
		f = u
		goto a
	}
	goto d
e:
	if base.I32_extend8_s(ab) < -64 {
		goto E
	}
	d = c
	e = a
	f = 3
	goto a
D:
	if g != 237 {
		goto e
	}
	if 4294967199 < uint32(v) {
		d = c
		e = a
		f = D
		goto a
	}
	goto e
E:
	*(*int32)(unsafe.Add(b, uint32(c))) = g<<12 + v&255<<6 + ab + -925824
	t = c + 4
	o = a + 3
	goto b
C:
	E = h - a
	if 3 < E {
		goto F
	}
	ac = 0
	if E < 2 {
		d = c
		e = a
		f = ac
		goto a
	}
	ad = int32(*(*int8)(unsafe.Add(b, uint32(a+1))))
	if ad <= -65 {
		goto G
	}
	d = c
	e = a
	f = 2
	goto a
F:
	F = 2
	w = int32(*(*int8)(unsafe.Add(b, uint32(a+1))))
	if -65 < w {
		d = c
		e = a
		f = F
		goto a
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(a+3))))
	ag = int32(*(*uint8)(unsafe.Add(b, uint32(a+2))))
	if g != 240 {
		goto H
	}
	if 4294967184 <= uint32(w) {
		goto f
	}
	d = c
	e = a
	f = F
	goto a
G:
	if 4294967183 < uint32(ad) {
		goto I
	}
	if g == 240 {
		d = c
		e = a
		f = 2
		goto a
	}
J:
	if E != 3 {
		d = c
		e = a
		f = ac
		goto a
	}
	ao = int32(*(*int8)(unsafe.Add(b, uint32(a+2))))
	if ao < -64 {
		goto K
	}
	ae = 3
L:
	d = c
	e = a
	f = ae
	goto a
I:
	if g != 244 {
		goto J
	}
	d = c
	e = a
	f = 2
	goto a
K:
	ae = 0
	goto L
f:
	if base.I32_extend8_s(ag) <= -65 {
		goto M
	}
	d = c
	e = a
	f = 3
	goto a
H:
	if g != 244 {
		goto f
	}
	if 4294967183 < uint32(w) {
		d = c
		e = a
		f = F
		goto a
	}
	goto f
M:
	if !(base.I32_extend8_s(af) <= -65) {
		d = c
		e = a
		f = 4
		goto a
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = g<<18 + w&255<<12 + ag<<6 + af + -63447168
	ah = 4
	t = c + ah
	o = a + ah
	goto b
}
func Fn3183(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, b, e, f, g, h, i, j, k, l, n, o, p, q, r, s int32
	var t, u, c int32
	_, _, _ = i, o, t
	d = m.G0
	b = d - 48
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if f&16 != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		k = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
		if k&16 != 0 {
			p = *(*int32)(unsafe.Add(a, uint32(l2+4)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
			if q&16 != 0 {
				u = Fn3184(m, l0, l1, l2, l3)
				a = m.M
				c = u
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
				r = 0
				s = *(*int32)(unsafe.Add(a, _consts[6]))
				t = Fn4102(m, s, 16975259, b+32)
				a = m.M
				c = r
			}
		} else {
			*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
			l = 0
			n = *(*int32)(unsafe.Add(a, _consts[6]))
			o = Fn4102(m, n, 16975259, b+16)
			a = m.M
			c = l
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		g = 0
		h = *(*int32)(unsafe.Add(a, _consts[6]))
		i = Fn4102(m, h, 16975259, b)
		a = m.M
		c = g
	}
	m.G0 = b + 48
	return c
}
func Fn3367(m *base.Module, l0 int32) {
	a := m.M
	var s, t, i, j, b, k, c, l, u, v, w, x, n, e, o, p int32
	var y, q, z, f, d, A, r, g, B, h int32
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+104)))
	i = l0 + t
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
		goto b
	}
	b = j
c:
	k = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	if c == 20199788 {
		h = b
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if -1 < u {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if v&2 == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	x = *(*int32)(unsafe.Add(a, uint32(c+180)))
	n = x + -1
	e = w + n*28
	o = e + 91548
	if 10 < uint32(n) {
		goto e
	}
	p = e + 97240
f:
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	if y == c {
		goto g
	}
	q = p
h:
	f = q + 24
i:
	d = *(*int32)(unsafe.Add(a, uint32(b+24)))
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A != b {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = d
j:
	*(*int32)(unsafe.Add(a, uint32(k))) = 20199788
	r = b + 20
	g = *(*int32)(unsafe.Add(a, uint32(r)))
	if g == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g+24))) = d
k:
	if d == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = g
l:
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(i)))
	h = B
d:
	if h != 0 {
		b = h
		goto c
	}
b:
	return
a:
	z = *(*int32)(unsafe.Add(a, uint32(l+104)))
	f = c + z
	goto i
e:
	p = o
	goto f
g:
	q = o
	goto h
}
func Fn3368(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, j, e, k, l, y, n, o, p, b, q, c, r, z, A, B int32
	var C, s, f, t, u, D, v, E, g, d, F, w, h, G, i int32
	x = *(*int32)(unsafe.Add(a, uint32(l1+180)))
	j = x + -1
	e = l0 + j*28
	k = e + 91548
	if 10 < uint32(j) {
		goto b
	}
	l = e + 97240
c:
	y = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[63])))
	if y == l1 {
		goto d
	}
	n = l
e:
	o = n + 24
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if p == 0 {
		goto f
	}
	b = p
g:
	q = b + 8
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	if c == 20199788 {
		i = b
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+4)))
	z = *(*int32)(unsafe.Add(a, uint32(r+84)))
	if -1 < z {
		goto a
	}
	A = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if A&2 == 0 {
		goto a
	}
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(c+180)))
	s = C + -1
	f = B + s*28
	t = f + 91548
	if 10 < uint32(s) {
		goto i
	}
	u = f + 97240
j:
	D = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	if D == c {
		goto k
	}
	v = u
l:
	g = v + 24
m:
	d = *(*int32)(unsafe.Add(a, uint32(b+24)))
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if F != b {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = d
n:
	*(*int32)(unsafe.Add(a, uint32(q))) = 20199788
	w = b + 20
	h = *(*int32)(unsafe.Add(a, uint32(w)))
	if h == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h+24))) = d
o:
	if d == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d+20))) = h
p:
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	G = *(*int32)(unsafe.Add(a, uint32(o)))
	i = G
h:
	if i != 0 {
		b = i
		goto g
	}
f:
	return
b:
	l = k
	goto c
d:
	n = k
	goto e
a:
	E = *(*int32)(unsafe.Add(a, uint32(r+104)))
	g = c + E
	goto m
i:
	u = t
	goto j
k:
	v = t
	goto l
}
func Fn3608(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, h, i, j, k, l, n, b, o, c, d, e, p, f, q, r int32
	var s, t, u, v, w int32
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	switch g + -1 {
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
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, w, 16931992)
	a = m.M
	return v
f:
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o < 1 {
		goto a
	}
	c = b + 8
	d = 0
g:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e == 0 {
		goto h
	}
	p = Fn3610(m, e, 1)
	a = m.M
	if p == 0 {
		goto b
	}
	f = d + 1
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if q <= f {
		goto a
	}
	c = c + 4
	d = f
	goto g
e:
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = Fn3610(m, l, 1)
	a = m.M
	return n
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = Fn3609(m, j)
	a = m.M
	return k
c:
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = Fn3609(m, h)
	a = m.M
	return i
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	u = Fn3610(m, t, 1)
	a = m.M
	return u
h:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, s, 16788172)
	a = m.M
	return r
b:
	return 0
	goto b
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var n, c, g, o, p, q, r, e, h, i, s, t, b, u, d, j int32
	var k, f, l int32
	_ = r
	if l0 != 20231472 {
		goto a
	}
	if l3 == 0 {
		goto a
	}
	n = m.G0
	c = n - 16
	m.G0 = c
	g = 1
	if l3 == 0 {
		e = g
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if o == 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16866606
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[6]))
	r = Fn4102(m, q, 16806973, c)
	a = m.M
	e = p
b:
	m.G0 = c + 16
	if e == 0 {
		return 0
	}
a:
	h = l2 & 2147483647
	if h == 2 {
		goto c
	}
	i = 2
	s = Fn4244(m, 16866606, h, i, i)
	a = m.M
	if s == 0 {
		return 0
	}
c:
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	b = Fn570(m, t)
	a = m.M
	if b == 0 {
		return 0
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	d = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if d != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j <= 1073741823 {
		goto e
	}
	return 0
d:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
f:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = b
	*(*int32)(unsafe.Add(a, uint32(d+8))) = f
	return d
e:
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		return 0
	}
	Fn2143(m, b)
	a = m.M
	return 0
}
func Fn3793(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var z, g, b, A, q, l, B, C, D, e, r, E, F, s, n, G int32
	var h, f, H, c, j, I, o, t, J, K, L, u, v, p, w, N int32
	var O, d, i, x, y, k int32
	_, _, _, _ = J, K, N, O
	z = m.G0
	g = z - 16
	m.G0 = g
	b = Fn2165(m, l0, l2)
	a = m.M
	if b != 0 {
		goto e
	}
	k = 0
b:
	m.G0 = g + 16
	return k
e:
	if l1 == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	A = m.G0
	q = 16
	l = A - q
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = g
	B = *(*int32)(unsafe.Add(a, _consts[3]))
	C = Fn867(m, B, b, 16860558, g)
	a = m.M
	m.G0 = l + q
	i = C
c:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		k = i
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		k = i
		goto b
	}
	Fn2143(m, b)
	a = m.M
	k = i
	goto b
f:
	D = 0
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(r+85))))
	if E&8 == D {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(r+28)))
	s = *(*int32)(unsafe.Add(a, uint32(b+F)))
	if s != 0 {
		goto h
	}
g:
	n = 0
	G = Fn849(m, e, b, n, n, n)
	a = m.M
	i = G
	goto c
h:
	h = 0
	f = m.T0[s].(func(*base.Module, int32, int32, int32, int32) int32)(m, b, h, h, h)
	a = m.M
	H = m.G0
	c = H - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if f != 0 {
		goto i
	}
	if j == 0 {
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if I != 0 {
		d = 0
		goto a
	}
j:
	o = 0
	t = *(*int32)(unsafe.Add(a, _consts[11]))
	if b == o {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b
	J = Fn4107(m, e, t, 16879879, c+16)
	a = m.M
	d = o
a:
	m.G0 = c + 64
	i = d
	goto c
i:
	if j == 0 {
		d = f
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if L == 0 {
		d = f
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	p = 0
	w = *(*int32)(unsafe.Add(a, _consts[11]))
	if b == p {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b
	N = Fn4132(m, e, w, 16797469, c+48)
	a = m.M
	d = p
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	K = Fn4107(m, e, t, 16879833, c)
	a = m.M
	d = o
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	O = Fn4132(m, e, w, 16797426, c+32)
	a = m.M
	d = p
	goto a
}
func Fn3803(m *base.Module, l0 int32) int32 {
	a := m.M
	var aE, c, L, d, N, O, P, e, at, f, g, Q, h, R, S, T int32
	var i, au, j, k, U, l, V, W, X, n, av, o, p, Y, q, Z int32
	var aa, ab, r, aw, s, t, ac, u, ad, ae, af, v, ax, w, x, ag int32
	var y, ah, ai, aj, z, ay, A, B, ak, C, al, am, an, D, az, E int32
	var F, ao, G, ap, aq, ar, H, aA, I, J, aF, aG, aH, b, as, aB int32
	var aC, K, aI, aJ, aD int32
	_ = aJ
	aE = m.G0
	c = aE - 16
	m.G0 = c
	L = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if d == 0 {
		f = L
		g = d
		goto b
	}
	if d != L&255 {
		f = L
		g = d
		goto b
	}
	N = l0 + 1
	O = 16798101
k:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if e == 0 {
		f = P
		g = e
		goto b
	}
	at = 1
	if e == P&255 {
		N = N + at
		O = O + at
		goto k
	}
	f = P
	g = e
b:
	if g-f&255 == 0 {
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h == 0 {
		j = Q
		k = h
		goto c
	}
	if h != Q&255 {
		j = Q
		k = h
		goto c
	}
	R = l0 + 1
	S = 16917318
l:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if i == 0 {
		j = T
		k = i
		goto c
	}
	au = 1
	if i == T&255 {
		R = R + au
		S = S + au
		goto l
	}
	j = T
	k = i
c:
	if k-j&255 == 0 {
		goto a
	}
	U = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == 0 {
		o = U
		p = l
		goto d
	}
	if l != U&255 {
		o = U
		p = l
		goto d
	}
	V = l0 + 1
	W = 16938036
m:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if n == 0 {
		o = X
		p = n
		goto d
	}
	av = 1
	if n == X&255 {
		V = V + av
		W = W + av
		goto m
	}
	o = X
	p = n
d:
	if p-o&255 == 0 {
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if q == 0 {
		s = Y
		t = q
		goto e
	}
	if q != Y&255 {
		s = Y
		t = q
		goto e
	}
	Z = l0 + 1
	aa = 16938014
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if r == 0 {
		s = ab
		t = r
		goto e
	}
	aw = 1
	if r == ab&255 {
		Z = Z + aw
		aa = aa + aw
		goto n
	}
	s = ab
	t = r
e:
	if t-s&255 == 0 {
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if u == 0 {
		w = ac
		x = u
		goto f
	}
	if u != ac&255 {
		w = ac
		x = u
		goto f
	}
	ad = l0 + 1
	ae = 16937997
o:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if v == 0 {
		w = af
		x = v
		goto f
	}
	ax = 1
	if v == af&255 {
		ad = ad + ax
		ae = ae + ax
		goto o
	}
	w = af
	x = v
f:
	if x-w&255 == 0 {
		goto a
	}
	ag = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if y == 0 {
		A = ag
		B = y
		goto g
	}
	if y != ag&255 {
		A = ag
		B = y
		goto g
	}
	ah = l0 + 1
	ai = 16938032
p:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if z == 0 {
		A = aj
		B = z
		goto g
	}
	ay = 1
	if z == aj&255 {
		ah = ah + ay
		ai = ai + ay
		goto p
	}
	A = aj
	B = z
g:
	if B-A&255 == 0 {
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if C == 0 {
		E = ak
		F = C
		goto h
	}
	if C != ak&255 {
		E = ak
		F = C
		goto h
	}
	al = l0 + 1
	am = 16809079
q:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if D == 0 {
		E = an
		F = D
		goto h
	}
	az = 1
	if D == an&255 {
		al = al + az
		am = am + az
		goto q
	}
	E = an
	F = D
h:
	if F-E&255 == 0 {
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if G == 0 {
		I = ao
		J = G
		goto i
	}
	if G != ao&255 {
		I = ao
		J = G
		goto i
	}
	ap = l0 + 1
	aq = 16919916
r:
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if H == 0 {
		I = ar
		J = H
		goto i
	}
	aA = 1
	if H == ar&255 {
		ap = ap + aA
		aq = aq + aA
		goto r
	}
	I = ar
	J = H
i:
	if J-I&255 == 0 {
		goto a
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[1]))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+uint32(_consts[72])))
	b = Fn3051(m, l0)
	a = m.M
	if b != 0 {
		goto s
	}
	K = -1
j:
	aD = K
t:
	m.G0 = c + 16
	return aD
a:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	aI = *(*int32)(unsafe.Add(a, _consts[2]))
	aJ = Fn4102(m, aI, 17047720, c)
	a = m.M
	aD = -1
	goto t
s:
	as = Fn1821(m, aH, b, aF)
	a = m.M
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aB {
		K = as
		goto j
	}
	aC = aB + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = aC
	if aC != 0 {
		K = as
		goto j
	}
	Fn2143(m, b)
	a = m.M
	K = as
	goto j
}
func Fn3913(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var ah, C, d, D, s, ai, e, t, aj, ak, al, E, F, g, am, G int32
	var H, an, I, ao, J, K, ap, L, N, O, aq, i, P, Q, R, k int32
	var l, u, S, b, ar, n, o, as, at, j, au, T, p, U, V, h int32
	var av, W, X, v, w, Y, c, x, aw, ax, ay, Z, aa, az, y, z int32
	var ab, A, ac, aA, q, aB, aC, aD, r, B, ad, ae, af, ag, f int32
	_, _, _ = ap, au, av
	ah = m.G0
	C = 16
	d = ah - C
	m.G0 = d
	D = -1
	s = d + 12
	ai = m.G0
	e = ai - C
	m.G0 = e
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 20194384 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(t+84)))
	if aj&536870912 != 0 {
		goto c
	}
	ak = Fn2626(m, t, 20194384)
	a = m.M
	if ak != 0 {
		goto c
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
f:
	m.G0 = e + 16
	if u < 0 {
		f = D
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if S != 0 {
		goto k
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 1029 < uint32(b+5) {
		goto l
	}
	c = b<<4 + 20253584
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	if c == 0 {
		f = D
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x+87))))
	if aw&32 != 0 {
		goto m
	}
	if x == 20194384 {
		goto n
	}
	ax = Fn2626(m, x, 20194384)
	a = m.M
	if ax == 0 {
		goto o
	}
n:
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ay, 16792923)
	a = m.M
	y = -1
g:
	if -1 < y {
		r = b
		goto h
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < ab {
		f = -1
		goto a
	}
	A = -1
	ac = ab + A
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	if ac == 0 {
		af = z
		ag = A
		goto i
	}
	f = A
a:
	m.G0 = d + 16
	return f
c:
	al = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if al != 20226624 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if E != -1 {
		O = E
		goto j
	}
p:
	F = Fn2164(m, l1)
	a = m.M
	if F != -1 {
		O = F
		goto j
	}
	g = Fn4124(m)
	a = m.M
	am = *(*int32)(unsafe.Add(a, uint32(g+4)))
	G = *(*int32)(unsafe.Add(a, _consts[6]))
	if am == G {
		goto q
	}
	Fn4104(m, g)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	u = -1
	goto f
j:
	aq = Fn1780(m, l0, l1, O, e+12)
	a = m.M
	if aq != -3 {
		goto r
	}
	k = 0
	l = -1
e:
	*(*int32)(unsafe.Add(a, uint32(s))) = k
	u = l
	goto f
q:
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if H != 20194384 {
		goto s
	}
	J = 17038132
	K = G
t:
	*(*int32)(unsafe.Add(a, uint32(e))) = l1
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = g
	ap = Fn4102(m, K, J, e)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < L {
		goto d
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = N
	if N != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
	goto d
s:
	an = Fn2626(m, H, 20194384)
	a = m.M
	if an != 0 {
		goto u
	}
	I = 17038173
v:
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	J = I
	K = ao
	goto t
u:
	I = 17038132
	goto v
r:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i == 0 {
		P = 0
		k = P
		l = P
		goto e
	}
	Q = 1
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < R {
		k = i
		l = Q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = R + 1
	k = i
	l = Q
	goto e
i:
	Fn2143(m, af)
	a = m.M
	f = ag
	goto a
h:
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ad = *(*int32)(unsafe.Add(a, uint32(B)))
	if ad <= 1073741823 {
		goto w
	}
	f = r
	goto a
k:
	aA = m.G0
	q = aA - 16
	m.G0 = q
	aB = Fn1652(m, S, q+12)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if aC == 0 {
		goto x
	}
	aD = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, aD, 16902024)
	a = m.M
x:
	m.G0 = q + 16
	r = aB
	goto h
l:
	if 2147483646 < uint32(b+1073741823) {
		goto y
	}
	ar = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	if o == ar {
		goto z
	}
	as = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = as
	at = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))) = at + -1
	Fn2196(m, o)
	a = m.M
	p = o
A:
	U = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = b ^ U - U
	V = 8
	*(*int32)(unsafe.Add(a, uint32(p+V))) = int32(uint32(b)>>30)&2 | V
	c = p
	goto b
y:
	h = Fn2371(m, 20)
	a = m.M
	if h != 0 {
		goto B
	}
	av = Fn4136(m)
	a = m.M
	c = 0
	goto b
z:
	j = Fn2371(m, 16)
	a = m.M
	if j == 0 {
		au = Fn4136(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20190420
	T = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < T {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = T + 1
C:
	Fn2196(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto A
B:
	W = b >> 31
	*(*int32)(unsafe.Add(a, uint32(h+4))) = 20190420
	X = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < X {
		goto D
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = X + 1
D:
	Fn2196(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h+8))) = int32(uint32(b)>>30)&2 | 16
	v = h + 12
	w = b ^ W - W
E:
	*(*int32)(unsafe.Add(a, uint32(v))) = w & 1073741823
	Y = int32(uint32(w) >> 30)
	if Y != 0 {
		v = v + 4
		w = Y
		goto E
	}
	c = h
	goto b
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < Z {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = Z + 1
F:
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < aa {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = aa + 1
G:
	az = Fn1791(m, l0, l1, c)
	a = m.M
	y = az
	goto g
o:
	Fn4146(m, 16961811, 2799)
	a = m.M
	y = -1
	goto g
w:
	ae = ad + -1
	*(*int32)(unsafe.Add(a, uint32(B))) = ae
	if ae != 0 {
		f = r
		goto a
	}
	af = B
	ag = r
	goto i
}
func Fn3927(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, o, N, e, p, f, q, O, r, P, s, Q, g, t, h int32
	var u, R, v, S, w, T, i, x, j, y, U, z, V, A, W, k int32
	var X, B, C, D, Y, c, E, Z, aa, F, G, l, H, I, ab, ac int32
	var J, n, K, ad, ae, af, d int32
	var ag, ah int64
	_ = af
	L = m.G0
	b = L - 32
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	N = *(*int32)(unsafe.Add(a, uint32(o+4)))
	if N != 1 {
		B = o
		goto h
	}
	e = 5
	p = 16965866
	f = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if q&64 == f {
		g = f
		goto b
	}
	O = Fn12684(m, p)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if O != r {
		g = f
		goto b
	}
	if q&32 == 0 {
		goto i
	}
	s = l1 + 20
j:
	Q = Fn12674(m, s, p, r)
	a = m.M
	g = base.B2i32(Q == 0)
b:
	if g != 0 {
		d = e
		goto a
	}
	t = 16965518
	h = 0
	u = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if u&64 == h {
		i = h
		goto c
	}
	R = Fn12684(m, t)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if R != v {
		i = h
		goto c
	}
	if u&32 == 0 {
		goto k
	}
	w = l1 + 20
l:
	T = Fn12674(m, w, t, v)
	a = m.M
	i = base.B2i32(T == 0)
c:
	if i != 0 {
		d = e
		goto a
	}
	x = 16965950
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if y&64 == j {
		k = j
		goto d
	}
	U = Fn12684(m, x)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if U != z {
		k = j
		goto d
	}
	if y&32 == 0 {
		goto m
	}
	A = l1 + 20
n:
	W = Fn12674(m, A, x, z)
	a = m.M
	k = base.B2i32(W == 0)
d:
	if k != 0 {
		d = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	B = X
h:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	D = 0
	Y = m.G0
	c = Y - 16
	m.G0 = c
	E = 12
	Z = *(*int32)(unsafe.Add(a, uint32(C+E)))
	aa = Fn1798(m, Z, l1, c+E)
	a = m.M
	if aa < D {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if F == 0 {
		J = D
		goto f
	}
	G = Fn1653(m, F)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < H {
		goto g
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = I
	if I != 0 {
		goto g
	}
	Fn2143(m, l)
	a = m.M
g:
	if -1 < G {
		J = G
		goto f
	}
	ab = Fn4116(m)
	a = m.M
	if ab != 0 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, ac, 16893983)
	a = m.M
e:
	n = -1
o:
	m.G0 = c + 16
	if n != 0 {
		d = n
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(C+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ad = *(*int32)(unsafe.Add(a, uint32(K+720)))
	ah = *(*int64)(unsafe.Add(a, uint32(K+732)))
	*(*int64)(unsafe.Add(a, uint32(b+16))) = base.I64_rotl(ah, int64(32))
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ad
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ag
	ae = *(*int32)(unsafe.Add(a, _consts[11]))
	af = Fn4102(m, ae, 16984492, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 32
	return d
i:
	P = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	s = P
	goto j
k:
	S = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	w = S
	goto l
m:
	V = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	A = V
	goto n
f:
	n = int32(uint32(J)>>12) & 15
	goto o
}
func Fn3971(m *base.Module, l0 int32) int32 {
	a := m.M
	var Z, t, u, v, j, k, aa, ab, w, c, x, y, z, A, B, C int32
	var D, E, p, F, ac, G, ad, l, n, q, H, d, f, ae, e, I int32
	var J, af, ag, r, K, L, N, g, s, O, P, Q, R, S, ah, ai int32
	var b, T, U, aj, ak, al, V, o, h, W, X, i int32
	var Y int64
	_ = aj
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = Z
	t = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(t+136)))
	if u != 0 {
		q = u
		goto d
	}
	v = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74])))
	if k == v {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[74]))) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[75]))) = ab + -1
	Fn2196(m, k)
	a = m.M
	c = k
g:
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(c+16))) = Y
	*(*int64)(unsafe.Add(a, uint32(c+8))) = Y
	x = Fn4291(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = x
	if x != 0 {
		goto h
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		l = y
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		l = y
		goto c
	}
	Fn2143(m, c)
	a = m.M
	n = 0
i:
	if n != 0 {
		goto j
	}
	return -1
d:
	H = -1
	d = *(*int32)(unsafe.Add(a, uint32(q+12)))
	f = 0
	ae = m.G0
	e = ae - 16
	m.G0 = e
	I = Fn2164(m, l0)
	a = m.M
	if I == H {
		b = f
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	af = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ag = Fn4286(m, af, J, I, l0, e+12)
	a = m.M
	switch ag {
	default:
		b = f
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	}
a:
	m.G0 = e + 16
	if b == 0 {
		i = H
		goto b
	}
	if d != b {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = U
	if U != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, _consts[76]))
	al = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4106(m, al, ak, l0)
	a = m.M
	return -1
j:
	*(*int32)(unsafe.Add(a, uint32(t+136))) = n
	q = n
	goto d
c:
	n = l
	goto i
f:
	w = Fn4219(m, 20234224)
	a = m.M
	if w == 0 {
		l = v
		goto c
	}
	c = w
	goto g
h:
	B = *(*int32)(unsafe.Add(a, _consts[1]))
	C = *(*int32)(unsafe.Add(a, uint32(B+3836)))
	D = C + 4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	p = c + -8
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	F = c + -4
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = E | ac&3
	G = B + 3824
	ad = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = ad + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = C
	*(*int32)(unsafe.Add(a, uint32(D))) = p
	l = c
	goto c
b:
	return i
m:
	g = Fn4219(m, 20236656)
	a = m.M
	if g != 0 {
		goto o
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < O {
		b = f
		goto a
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = P
	if P != 0 {
		b = f
		goto a
	}
	Fn2143(m, s)
	a = m.M
	b = f
	goto a
k:
	N = *(*int32)(unsafe.Add(a, uint32(d)))
	if N <= 1073741823 {
		goto p
	}
	b = d
	goto a
l:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	K = r + 114792
	L = *(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73])))
	if 1073741823 < L {
		b = K
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+uint32(_consts[73]))) = L + 1
	b = K
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(d))) = N + 1
	b = d
	goto a
o:
	Q = g + 8
	*(*int64)(unsafe.Add(a, uint32(Q))) = 0
	R = 16
	S = g + R
	*(*int32)(unsafe.Add(a, uint32(S))) = 0
	Fn4214(m, g)
	a = m.M
	ah = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d+R)))
	*(*int32)(unsafe.Add(a, uint32(S))) = ai + -1
	b = g
	goto a
n:
	V = q + 12
	o = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = b
	h = 0
	if o == h {
		i = h
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < W {
		i = h
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = X
	if X != 0 {
		i = h
		goto b
	}
	Fn2143(m, o)
	a = m.M
	i = h
	goto b
}
func Fn4067(m *base.Module, l0 int32) {
	a := m.M
	var e, b, f, n, g, h, c, i, j, k int32
	var l, d int64
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == e {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(b+4)))
		if f == 0 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(b+8)))
			if n == 0 {
			} else {
				Fn2360(m, f)
				a = m.M
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(b))) = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if g == 0 {
	} else {
		Fn2360(m, g)
		a = m.M
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if h == 0 {
	} else {
		Fn2360(m, h)
		a = m.M
	}
	c = l0 + 20
	i = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if i == 0 {
	} else {
		Fn2360(m, i)
		a = m.M
	}
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	j = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if j == 0 {
	} else {
		Fn2360(m, j)
		a = m.M
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if k == 0 {
	} else {
		Fn2360(m, k)
		a = m.M
	}
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	return
}
func Fn4340(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, b, c, f int32
	var d int64
	e = 0
	b = Fn2361(m, 40)
	a = m.M
	if b == e {
		f = e
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 68719476736
	c = Fn2361(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = c
	if c != 0 {
		goto c
	}
	Fn2364(m, b)
	a = m.M
	return 0
a:
	return f
c:
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(b+36))) = 1814
	*(*int32)(unsafe.Add(a, uint32(b+32))) = 1815
	*(*int64)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = l0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1816
	if l0 != 1776 {
		goto b
	}
	if l1 != 1777 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 1817
b:
	f = b
	goto a
}
func Fn4342(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, c, o, h, b, i, j, p, k, q, r, s, d, l int32
	var t, n, u, v int32
	e = l0 + 4
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
	} else {
		g = f
		c = 0
		for {
			o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			h = *(*int32)(unsafe.Add(a, uint32(o+c<<2)))
			if h == 0 {
				d = g
			} else {
				b = h
				for {
					i = *(*int32)(unsafe.Add(a, uint32(b)))
					j = *(*int32)(unsafe.Add(a, uint32(l0+24)))
					if j == 0 {
					} else {
						p = *(*int32)(unsafe.Add(a, uint32(b+8)))
						m.T0[j].(func(*base.Module, int32))(m, p)
						a = m.M
					}
					k = *(*int32)(unsafe.Add(a, uint32(l0+28)))
					if k == 0 {
					} else {
						q = *(*int32)(unsafe.Add(a, uint32(b+12)))
						m.T0[k].(func(*base.Module, int32))(m, q)
						a = m.M
					}
					r = *(*int32)(unsafe.Add(a, uint32(l0+36)))
					m.T0[r].(func(*base.Module, int32))(m, b)
					a = m.M
					if i != 0 {
						b = i
						continue
					}
					break
					break
				}
				s = *(*int32)(unsafe.Add(a, uint32(e)))
				d = s
			}
			l = c + 1
			if uint32(l) < uint32(d) {
				g = d
				c = l
				continue
			}
			break
			break
		}
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = l0 + 36
	u = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[u].(func(*base.Module, int32))(m, t)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	m.T0[v].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn4361(m *base.Module, l0 int32) {
	a := m.M
	var e, v, w, h, x, y, R, f, i, z, j, k, A, B, C, l int32
	var D, S, E, n, o, F, T, U, V, W, G, p, H, g, I, J int32
	var K, q, L, b, r, s, X, Y, Z, c, N, O, P, aa, d, t int32
	var ab, Q, u int32
	_ = U
	e = *(*int32)(unsafe.Add(a, uint32(l0+3852)))
	if e == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if v < 1 {
		b = e
		r = v
		goto h
	}
	w = 0
	h = w
	x = e
	y = w
i:
	R = *(*int32)(unsafe.Add(a, uint32(x+12)))
	f = *(*int32)(unsafe.Add(a, uint32(R+h)))
	i = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if i == 20199196 {
		goto j
	}
	z = 20199196
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto k
	}
	k = i
l:
	if k != z {
		goto m
	}
	o = 1
d:
	if o == 0 {
		goto a
	}
j:
	F = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if F == 20199196 {
		goto e
	}
	T = Fn2626(m, F, 20199196)
	a = m.M
	if T != 0 {
		goto e
	}
	U = Fn4135(m)
	a = m.M
	p = 0
n:
	if p == 0 {
		goto a
	}
	H = p + 16
	g = *(*int32)(unsafe.Add(a, uint32(H)))
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto a
	}
	Fn2143(m, g)
	a = m.M
a:
	K = y + 1
	q = *(*int32)(unsafe.Add(a, uint32(l0+3852)))
	L = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if K < L {
		h = h + 4
		x = q
		y = K
		goto i
	}
	b = q
	r = L
h:
	s = 0
	X = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&2 != 0 {
		goto o
	}
	Fn4146(m, 16961758, 1095)
	a = m.M
	d = -1
b:
	if d != 0 {
		t = 0
		ab = m.G0
		Q = 16
		u = ab - Q
		m.G0 = u
		*(*int32)(unsafe.Add(a, uint32(u)+12)) = t
		Fn4119(m, 16788266, t, t)
		a = m.M
		m.G0 = u + Q
	}
g:
	return
c:
	o = n
	goto d
k:
	B = 0
	C = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if C < 1 {
		n = B
		goto c
	}
	l = j + 16
	D = C
p:
	S = *(*int32)(unsafe.Add(a, uint32(l)))
	if S == z {
		goto q
	}
	E = D + -1
	if E == 0 {
		n = B
		goto c
	}
	l = l + 4
	D = E
	goto p
r:
	n = 0
	goto c
m:
	A = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if A != 0 {
		k = A
		goto l
	}
	goto r
q:
	o = 1
	goto d
e:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f+24))))
	if V != 1 {
		G = 0
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(f+44)))
	G = W
s:
	p = G
	goto n
o:
	if b != s {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(b+8)))
	c = Fn1568(m, b, 0, Z)
	a = m.M
	if c != 0 {
		goto u
	}
	d = -1
	goto b
f:
	d = N
	goto b
t:
	aa = Fn1573(m, b, s, r, 0)
	a = m.M
	d = aa
	goto b
u:
	N = Fn1573(m, b, s, r, c)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto f
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = P
	if P != 0 {
		goto f
	}
	Fn2143(m, c)
	a = m.M
	d = N
	goto b
}
func Fn4414(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, x, y, k, z, b, l, A, B, n, C, c, o, p, g int32
	var f, h, q, r, d, s, t, u, v, w, e int32
	i = 0
	j = Fn12684(m, l0)
	a = m.M
	if -1 < j {
		goto e
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, y, 16901505)
	a = m.M
	b = x
f:
	if b == 0 {
		e = i
		goto a
	}
	l = Fn12684(m, l1)
	a = m.M
	if -1 < l {
		goto g
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, B, 16901505)
	a = m.M
	c = A
h:
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		e = i
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	g = 0
	if p == g {
		w = g
		goto c
	}
	e = g
a:
	return e
e:
	k = 0
	z = Fn3049(m, l0, j, 1, k, k)
	a = m.M
	b = z
	goto f
c:
	Fn2143(m, b)
	a = m.M
	e = w
	goto a
i:
	f = Fn4395(m, b)
	a = m.M
	if f != 0 {
		goto j
	}
	d = 0
b:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = t
	if t != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
d:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		e = d
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		e = d
		goto a
	}
	w = d
	goto c
g:
	n = 0
	C = Fn3049(m, l1, l, 1, n, n)
	a = m.M
	c = C
	goto h
j:
	h = Fn2166(m, f, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < q {
		d = h
		goto b
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = r
	if r != 0 {
		d = h
		goto b
	}
	Fn2143(m, f)
	a = m.M
	d = h
	goto b
}
func Fn4429(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, D, E, F, c, G, H, I, l, J, n, K, L, d, o int32
	var N, O, e, f, p, P, g, Q, q, r, s, t, u, R, v, k int32
	var w, x, j, y, S, h, T, z, A, U, B, i int32
	_ = J
	C = m.G0
	b = C - 32
	m.G0 = b
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(D+87))))
	if E&16 != 0 {
		n = Fn4385(m, l1, b+12)
		a = m.M
		if n&3 == 0 {
			U = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
			if U != 0 {
				B = 20151768
			} else {
				B = 20151784
			}
			i = B
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = l1
			K = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[77])))
			L = m.G0
			d = L - 48
			m.G0 = d
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = b
			o = d + 12
			Fn2993(m, o)
			a = m.M
			N = Fn3064(m, o, K, b)
			a = m.M
			if -1 < N {
				O = Fn3010(m, d+12)
				a = m.M
				e = O
			} else {
				Fn2997(m, d+12)
				a = m.M
				e = 0
			}
			m.G0 = d + 48
			if e == 0 {
				u = 0
				R = *(*int32)(unsafe.Add(a, _consts[3]))
				v = R + 88
				k = *(*int32)(unsafe.Add(a, uint32(v)))
				*(*int32)(unsafe.Add(a, uint32(v))) = u
				if k == u {
				} else {
					w = *(*int32)(unsafe.Add(a, uint32(k)))
					if 1073741823 < w {
					} else {
						x = w + -1
						*(*int32)(unsafe.Add(a, uint32(k))) = x
						if x != 0 {
						} else {
							Fn2143(m, k)
							a = m.M
						}
					}
				}
				j = 0
				y = *(*int32)(unsafe.Add(a, _consts[3]))
				S = *(*int32)(unsafe.Add(a, _consts[78]))
				h = Fn4142(m, y, S, j, l1, j, j)
				a = m.M
				if h == j {
				} else {
					T = *(*int32)(unsafe.Add(a, uint32(h+4)))
					Fn4106(m, y, T, h)
					a = m.M
					z = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < z {
					} else {
						A = z + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = A
						if A != 0 {
						} else {
							Fn2143(m, h)
							a = m.M
						}
					}
				}
				i = j
			} else {
				f = 0
				p = *(*int32)(unsafe.Add(a, _consts[3]))
				P = *(*int32)(unsafe.Add(a, _consts[78]))
				g = Fn4142(m, p, P, e, l1, f, f)
				a = m.M
				if g == f {
				} else {
					Q = *(*int32)(unsafe.Add(a, uint32(g+4)))
					Fn4106(m, p, Q, g)
					a = m.M
					q = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < q {
					} else {
						r = q + -1
						*(*int32)(unsafe.Add(a, uint32(g))) = r
						if r != 0 {
						} else {
							Fn2143(m, g)
							a = m.M
						}
					}
				}
				s = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < s {
					i = f
				} else {
					t = s + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = t
					if t != 0 {
						i = f
					} else {
						Fn2143(m, e)
						a = m.M
						i = f
					}
				}
			}
		}
	} else {
		F = m.G0
		c = F - 16
		m.G0 = c
		G = *(*int32)(unsafe.Add(a, _consts[6]))
		if l1 != 20199788 {
			H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			I = *(*int32)(unsafe.Add(a, uint32(H+12)))
			l = I
		} else {
			l = 16921210
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861008
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(c))) = 16931495
		J = Fn4102(m, G, 16849158, c)
		a = m.M
		m.G0 = c + 16
		i = 0
	}
	m.G0 = b + 32
	return i
}
func Fn4468(m *base.Module, l0 int32) {
	a := m.M
	var d, c int32
	var e, b int64
	d = 0
	base.MemoryFill(m, l0+24, d, int32(268))
	e = -1
	*(*int64)(unsafe.Add(a, uint32(l0+28))) = e
	*(*int64)(unsafe.Add(a, uint32(l0+36))) = e
	*(*int64)(unsafe.Add(a, uint32(l0+44))) = 8589934591
	*(*int64)(unsafe.Add(a, uint32(l0+292))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = d
	c = 1
	*(*int32)(unsafe.Add(a, uint32(l0+184))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+208))) = -1
	b = 0
	*(*int64)(unsafe.Add(a, uint32(l0+132))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = c
	*(*int64)(unsafe.Add(a, uint32(l0+140))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+200))) = -4294967296
	*(*int32)(unsafe.Add(a, uint32(l0+168))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+148))) = c
	*(*int64)(unsafe.Add(a, uint32(l0+156))) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967299
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = b
	*(*int64)(unsafe.Add(a, uint32(l0+32))) = b
	*(*int32)(unsafe.Add(a, uint32(l0+192))) = 4300
	*(*int32)(unsafe.Add(a, uint32(l0+212))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+188))) = c
	return
}
func Fn4491(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, c, f, d, q, g, h, i, b, j, k, l, r, s, n, o int32
	var e int32
	_ = s
	p = m.G0
	c = p - 16
	m.G0 = c
	f = c + 12
	d = Fn3051(m, l1)
	a = m.M
	if d != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	i = -1
f:
	if i < 0 {
		goto g
	}
	b = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if b != 0 {
		goto h
	}
g:
	e = -1
a:
	m.G0 = c + 16
	return e
h:
	j = base.B2i32(b == 20151768)
	if j == base.B2i32(b != 20151784) {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto b
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = Fn4102(m, r, 16860533, c)
	a = m.M
	e = -1
	goto a
e:
	q = Fn1798(m, l0, d, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	if h != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	i = q
	goto f
i:
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto d
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	e = 0
	goto a
}
func Fn4522(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, g, k, z, A, B, h, C, D, E, c, l, F, n, G, o int32
	var H, I, i, J, K, L, d, j, N, b, O, P, Q, R, S, T int32
	var U, V, p, W, q, r, s, f, t, X, u, Y, v, w, x, Z int32
	var e int32
	_, _, _ = Q, V, Z
	y = m.G0
	g = y - 16
	m.G0 = g
	if l2 == 3 {
		goto c
	}
	k = 3
	z = Fn4244(m, 16898264, l2, k, k)
	a = m.M
	if z != 0 {
		goto c
	}
	e = 0
a:
	m.G0 = g + 16
	return e
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = m.G0
	h = B - 16
	m.G0 = h
	C = Fn1652(m, A, h+12)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if D == 0 {
		c = C
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, E, 16791302)
	a = m.M
	c = -1
d:
	m.G0 = h + 16
	if c != -1 {
		goto e
	}
	l = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if n == l {
		o = l
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = G
f:
	if o != 0 {
		e = 0
		goto a
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = m.G0
	i = I - 16
	m.G0 = i
	J = Fn1652(m, H, i+12)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if K == 0 {
		d = J
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, L, 16791302)
	a = m.M
	d = -1
g:
	m.G0 = i + 16
	if d == -1 {
		goto h
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	N = m.G0
	b = N - 48
	m.G0 = b
	if uint32(c) < 6 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = c
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = Fn4102(m, P, 17039502, b)
	a = m.M
	f = O
b:
	m.G0 = b + 48
	e = f
	goto a
h:
	t = 0
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if u == t {
		v = t
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = Y
j:
	if v == 0 {
		goto k
	}
	e = 0
	goto a
i:
	if base.I32_popcnt(d) != 1 {
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, S, 16922238)
		a = m.M
		f = R
		goto b
	}
	if !(uint32(d) < 524288) {
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = d
		T = 0
		U = *(*int32)(unsafe.Add(a, _consts[2]))
		V = Fn4102(m, U, 16958145, b+16)
		a = m.M
		f = T
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = j
	p = 0
	W = Fn5018(m, 16898249, 16986242, b+32)
	a = m.M
	if W < p {
		f = p
		goto b
	}
	if j == 20199788 {
		goto l
	}
	q = j
m:
	r = Fn4514(m, c, base.I32_clz(d)^31, q)
	a = m.M
	if r != 0 {
		goto n
	}
	s = 20199788
o:
	f = s
	goto b
l:
	q = 0
	goto m
n:
	s = r
	goto o
k:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if !(uint32(c) < 6) {
		*(*int32)(unsafe.Add(a, uint32(g))) = c
		Z = Fn4102(m, x, 17039502, g)
		a = m.M
		e = w
		goto a
	}
	Fn4115(m, x, 16922238)
	a = m.M
	e = w
	goto a
}
func Fn4523(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, o, p, q, r, s, t, e, u, f, d, v int32
	var w, g, h, i, c int32
	_, _ = n, s
	j = m.G0
	b = j - 48
	m.G0 = b
	if uint32(l0) < 6 {
		if base.I32_popcnt(l1) == 1 {
			if uint32(l1) < 524288 {
				*(*int32)(unsafe.Add(a, uint32(b)+32)) = l2
				t = 0
				e = b + 32
				u = m.G0
				f = 16
				d = u - f
				m.G0 = d
				v = *(*int32)(unsafe.Add(a, _consts[3]))
				*(*int32)(unsafe.Add(a, uint32(d)+12)) = e
				w = Fn5017(m, v, 16898249, 16986242, e)
				a = m.M
				m.G0 = d + f
				if w < 0 {
					c = t
				} else {
					if l2 == 20199788 {
						g = 0
					} else {
						g = l2
					}
					h = Fn4514(m, l0, base.I32_clz(l1)^31, g)
					a = m.M
					if h != 0 {
						i = h
					} else {
						i = 20199788
					}
					c = i
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
				q = 0
				r = *(*int32)(unsafe.Add(a, _consts[2]))
				s = Fn4102(m, r, 16958145, b+16)
				a = m.M
				c = q
			}
		} else {
			o = 0
			p = *(*int32)(unsafe.Add(a, _consts[2]))
			Fn4115(m, p, 16922238)
			a = m.M
			c = o
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = l0
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[2]))
		n = Fn4102(m, l, 17039502, b)
		a = m.M
		c = k
	}
	m.G0 = b + 48
	return c
}
func Fn4526(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var y, d, j, z, A, B, g, C, D, E, c, k, F, l, G, n int32
	var H, I, h, J, K, L, b, N, e, O, P, Q, R, S, T, o int32
	var p, U, V, q, r, W, s, i, t, X, u, Y, v, w, x, Z int32
	var aa, f int32
	_, _, _, _, _ = Q, T, V, Z, aa
	y = m.G0
	d = y - 32
	m.G0 = d
	if l2 == 2 {
		goto c
	}
	j = 2
	z = Fn4244(m, 16804945, l2, j, j)
	a = m.M
	if z != 0 {
		goto c
	}
	f = 0
a:
	m.G0 = d + 32
	return f
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	B = m.G0
	g = B - 16
	m.G0 = g
	C = Fn1652(m, A, g+12)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if D == 0 {
		c = C
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, E, 16791302)
	a = m.M
	c = -1
d:
	m.G0 = g + 16
	if c != -1 {
		goto e
	}
	k = 0
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if l == k {
		n = k
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = G
f:
	if n != 0 {
		f = 0
		goto a
	}
e:
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = m.G0
	h = I - 16
	m.G0 = h
	J = Fn1652(m, H, h+12)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if K == 0 {
		b = J
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, L, 16791302)
	a = m.M
	b = -1
g:
	m.G0 = h + 16
	if b == -1 {
		goto h
	}
	N = m.G0
	e = N - 32
	m.G0 = e
	if uint32(c) < 6 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = Fn4102(m, P, 17039502, e)
	a = m.M
	i = O
b:
	m.G0 = e + 32
	f = i
	goto a
h:
	t = 0
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	u = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if u == t {
		v = t
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = Y
j:
	if v == 0 {
		goto k
	}
	f = 0
	goto a
i:
	if !(uint32(b) < 524288) {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = b
		R = 0
		S = *(*int32)(unsafe.Add(a, _consts[2]))
		T = Fn4102(m, S, 16785816, e+16)
		a = m.M
		i = R
		goto b
	}
	if b&196608 == 0 {
		goto l
	}
	o = 196624
	if b&o != o {
		p = 0
		U = *(*int32)(unsafe.Add(a, _consts[2]))
		V = Fn4102(m, U, 16783243, p)
		a = m.M
		i = p
		goto b
	}
l:
	q = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4802(m, q)
	a = m.M
	if uint32(b) < 262144 {
		goto m
	}
	r = b&64767 | 768
n:
	W = Fn4510(m, c, r)
	a = m.M
	Fn4803(m, q)
	a = m.M
	if W != 0 {
		goto o
	}
	s = 20199788
p:
	i = s
	goto b
m:
	r = b & 327679
	goto n
o:
	s = 0
	goto p
k:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	if !(uint32(c) < 6) {
		*(*int32)(unsafe.Add(a, uint32(d))) = c
		Z = Fn4102(m, x, 17039502, d)
		a = m.M
		f = w
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = -1
	aa = Fn4102(m, x, 16785816, d+16)
	a = m.M
	f = w
	goto a
}
func Fn4551(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, G, l, H, c, q, I, J, K, L, N, d, O, e, r, P int32
	var Q, R, S, T, f, U, V, n, o, W, g, s, X, Y, Z, aa int32
	var ab, h, t, u, p, v, w, ac, ad, x, y, b, z, ae, i, af int32
	var A, B, C, D, E, ag, F, ah int32
	var j int64
	_, _, _ = N, T, ab
	if l0 == 20238912 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	G = 0
	l = *(*int32)(unsafe.Add(a, _consts[83]))
	if l1 == G {
		n = k
		o = l
		goto b
	}
	if k != l {
		n = k
		o = l
		goto b
	}
	H = m.G0
	c = H - 16
	m.G0 = c
	q = 1
	if l1 == 0 {
		d = q
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if I == 20217248 {
		goto j
	}
	Fn4146(m, 16962332, 2967)
	a = m.M
	d = 0
c:
	m.G0 = c + 16
	if d != 0 {
		goto k
	}
	return 0
a:
	t = 20238912
	u = 0
	p = *(*int32)(unsafe.Add(a, _consts[79]))
	v = *(*int32)(unsafe.Add(a, _consts[80]))
	if p&4 == u {
		y = v
		goto l
	}
	w = *(*int32)(unsafe.Add(a, _consts[81]))
	ac = *(*int32)(unsafe.Add(a, uint32(w+16)))
	ad = *(*int32)(unsafe.Add(a, uint32(w+12)))
	x = ac + ad
	y = v + x<<2 + (x+3)&-4 + 4
l:
	b = Fn4220(m, y, (int32(uint32(p)>>14)&1+base.B2i32(p&24 != u))<<3)
	a = m.M
	if b == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = t
	z = *(*int32)(unsafe.Add(a, _consts[82]))
	if 1073741823 < z {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[82])) = z + 1
m:
	Fn2196(m, b)
	a = m.M
	ae = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if ae&4 == 0 {
		goto f
	}
	Fn1892(m, b, t)
	a = m.M
f:
	if b != 0 {
		goto n
	}
	return 0
g:
	W = m.G0
	g = W - 16
	m.G0 = g
	s = 1
	if l2 == 0 {
		h = s
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if X == 20191392 {
		goto o
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	h = 0
d:
	m.G0 = g + 16
	if h != 0 {
		goto a
	}
	return 0
h:
	if l2 == 0 {
		goto a
	}
	goto g
b:
	if l2 == 0 {
		goto a
	}
	if n == o {
		goto g
	}
	goto a
k:
	U = *(*int32)(unsafe.Add(a, uint32(l0+148)))
	V = *(*int32)(unsafe.Add(a, _consts[83]))
	n = U
	o = V
	goto b
i:
	if l1 == 0 {
		goto h
	}
	O = m.G0
	e = O - 16
	m.G0 = e
	r = 1
	if l1 == 0 {
		f = r
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if P == 20217248 {
		goto p
	}
	Fn4146(m, 16962332, 2967)
	a = m.M
	f = 0
e:
	m.G0 = e + 16
	if f != 0 {
		goto h
	}
	return 0
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if J == 0 {
		d = q
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16919588
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = Fn4102(m, L, 16806393, c)
	a = m.M
	d = K
	goto c
p:
	Q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Q == 0 {
		f = r
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16919588
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	T = Fn4102(m, S, 16806393, e)
	a = m.M
	f = R
	goto e
o:
	Y = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Y == 0 {
		h = s
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16919588
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	ab = Fn4102(m, aa, 16806929, g)
	a = m.M
	h = Z
	goto d
n:
	j = 0
	*(*int64)(unsafe.Add(a, uint32(b+32))) = j
	*(*int64)(unsafe.Add(a, uint32(b+24))) = j
	*(*int64)(unsafe.Add(a, uint32(b+16))) = j
	*(*int64)(unsafe.Add(a, uint32(b+8))) = j
	i = b + -8
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	if af == 0 {
		goto q
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	return b
q:
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = *(*int32)(unsafe.Add(a, uint32(A+3836)))
	C = B + 4
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(D))) = i
	E = b + -4
	ag = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D | ag&3
	F = A + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = B
	*(*int32)(unsafe.Add(a, uint32(C))) = i
	goto r
}
func Fn4587(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var N, d, l, O, f, r, s, t, e, u, P, g, Q, h, i, R int32
	var S, v, b, w, n, x, y, z, j, T, U, o, A, B, C, D int32
	var E, F, p, G, V, H, W, c, I, J, q, K, L, k int32
	N = m.G0
	d = N - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l+4)))
	f = *(*int32)(unsafe.Add(a, uint32(l+20)))
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = r + 1
b:
	if f != 0 {
		e = f
		goto c
	}
	s = 20199788
	t = *(*int32)(unsafe.Add(a, _consts[48]))
	if 1073741823 < t {
		e = s
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[48])) = t + 1
	e = s
c:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(d))) = O
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e
	u = 3
	P = m.G0
	g = P - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d
	Q = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84])))
	if i == Q {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[84]))) = R
	S = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))) = S + -1
	Fn2196(m, i)
	a = m.M
	b = i
g:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	w = u
	n = b + 16
	x = 0
h:
	y = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y + 4
	z = 1
	j = *(*int32)(unsafe.Add(a, uint32(y)))
	if x&z != 0 {
		o = z
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(j+4)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+85))))
	o = int32(uint32(U&64) >> 6)
i:
	A = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < A {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = A + 1
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = j
	B = w + -1
	if B != 0 {
		w = B
		n = n + 4
		x = o
		goto h
	}
	if o == 0 {
		c = b
		goto d
	}
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	p = b + -8
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	G = b + -4
	V = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | V&3
	H = C + 3824
	W = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = W + 1
	*(*int32)(unsafe.Add(a, uint32(p))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = p
	c = b
d:
	m.G0 = g + 16
	I = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = J
	if J != 0 {
		goto e
	}
	Fn2143(m, e)
	a = m.M
e:
	if c != 0 {
		goto k
	}
	k = 0
a:
	m.G0 = d + 16
	return k
l:
	c = 0
	goto d
f:
	v = Fn4221(m, 20217248, u)
	a = m.M
	if v != 0 {
		b = v
		goto g
	}
	goto l
k:
	q = Fn4593(m, l0, c)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		k = q
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		k = q
		goto a
	}
	Fn2143(m, c)
	a = m.M
	k = q
	goto a
}
func Fn4780(m *base.Module, l0 int32) {
	a := m.M
	var n, o, p, b, q, r, s, t, u, v, e, w, f, c, d, x int32
	var g, y, h, i, z, j, k, A, B, l, C, D, E, F, G int32
	_ = x
	if l0 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+792)))
	if o != 0 {
		goto d
	}
	p = m.G0
	b = p - 48
	m.G0 = b
	q = Fn12487(m)
	a = m.M
	r = Fn12478(m, q, b)
	a = m.M
	if r != 0 {
		goto a
	}
	s = Fn12472(m, b, b+40)
	a = m.M
	t = Fn12473(m, b, b+36, b+44)
	a = m.M
	u = Fn12471(m, b)
	a = m.M
	if s|t|u != 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+44))
	e = *(*int32)(unsafe.Add(a, uint32(b)+36))
	w = *(*int32)(unsafe.Add(a, uint32(b)+40))
	c = w + e
	d = v + e
e:
	*(*int32)(unsafe.Add(a, uint32(l0+792))) = c + 8192
	*(*int32)(unsafe.Add(a, uint32(l0+784))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+800))) = d
	*(*int32)(unsafe.Add(a, uint32(l0+796))) = c
	*(*int32)(unsafe.Add(a, uint32(l0+788))) = c + 16384
	m.G0 = b + 48
d:
	if l0 != 0 {
		goto f
	}
	Fn4733(m, 16897808, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	F = *(*int32)(unsafe.Add(a, _consts[86]))
	G = Fn12624(m, F)
	a = m.M
	Fn4722(m, G, 1, 16900908, 16915637, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	D = *(*int32)(unsafe.Add(a, _consts[86]))
	E = Fn12624(m, D)
	a = m.M
	Fn4722(m, E, 1, 16900908, 17038996, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	f = (b + 4127) & -4096
	c = f + -4000000
	d = f
	goto e
g:
	x = 0
	*(*int32)(unsafe.Add(a, _consts[3])) = l0
	g = 8
	y = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	*(*int32)(unsafe.Add(a, _consts[1])) = y
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 1
	h = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i&g != 0 {
		l = i
		goto h
	}
	z = 0
	j = *(*int32)(unsafe.Add(a, _consts[87]))
	if j == z {
		goto i
	}
	k = j + 16
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = A & -9
i:
	*(*int32)(unsafe.Add(a, _consts[87])) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = B | 8
h:
	*(*int32)(unsafe.Add(a, uint32(h))) = l | 16
	C = *(*int32)(unsafe.Add(a, uint32(l0+120)))
	if C != 0 {
	}
	return
f:
	Fn4265(m, l0)
	a = m.M
	goto g
}
func Fn4884(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, i, b, u, c, v, j, k, l, e, n int32
	var o, p, q, w, r, f, d, g, s, h int64
	t = m.G0
	i = 16
	b = t - i
	m.G0 = b
	u = m.G0
	c = u - i
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[88]))
	j = Fn12341(m, v, 1, c+8)
	a = m.M
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = j
	l = -1
d:
	m.G0 = c + 16
	if l != 0 {
		goto e
	}
	r = 9223372036854775807
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(f+9223372036) < 18446744073 {
		goto f
	}
	d = f>>63 ^ r
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = base.I64_extend_i32_s(e)
	if e < 1 {
		goto h
	}
	if d <= g^9223372036854775807 {
		goto a
	}
	h = r
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = 0
i:
	m.G0 = b + 16
	return n
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	n = -1
	goto i
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	w = o - q*p
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(w)
	l = k
	goto d
f:
	d = f * 1000000000
	goto g
a:
	h = d + g
	goto b
h:
	if e == 0 {
		goto a
	}
	s = int64(-9223372036854775807 - 1)
	if d < s-g {
		h = s
		goto b
	}
	goto a
	goto a
}
func Fn4888(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, i, b, u, c, v, j, k, l, e, n int32
	var o, p, q, w, r, f, d, g, s, h int64
	t = m.G0
	i = 16
	b = t - i
	m.G0 = b
	u = m.G0
	c = u - i
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[89]))
	j = Fn12341(m, v, 1, c+8)
	a = m.M
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = j
	l = -1
d:
	m.G0 = c + 16
	if l != 0 {
		goto e
	}
	r = 9223372036854775807
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(f+9223372036) < 18446744073 {
		goto f
	}
	d = f>>63 ^ r
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = base.I64_extend_i32_s(e)
	if e < 1 {
		goto h
	}
	if d <= g^9223372036854775807 {
		goto a
	}
	h = r
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = 0
i:
	m.G0 = b + 16
	return n
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	n = -1
	goto i
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	w = o - q*p
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(w)
	l = k
	goto d
f:
	d = f * 1000000000
	goto g
a:
	h = d + g
	goto b
h:
	if e == 0 {
		goto a
	}
	s = int64(-9223372036854775807 - 1)
	if d < s-g {
		h = s
		goto b
	}
	goto a
	goto a
}
func Fn4892(m *base.Module, l0 int32) int32 {
	a := m.M
	var t, i, b, u, c, v, j, k, l, e, n int32
	var o, p, q, w, r, f, d, g, s, h int64
	t = m.G0
	i = 16
	b = t - i
	m.G0 = b
	u = m.G0
	c = u - i
	m.G0 = c
	v = *(*int32)(unsafe.Add(a, _consts[89]))
	j = Fn12341(m, v, 1, c+8)
	a = m.M
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = j
	l = -1
d:
	m.G0 = c + 16
	if l != 0 {
		goto e
	}
	r = 9223372036854775807
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(f+9223372036) < 18446744073 {
		goto f
	}
	d = f>>63 ^ r
g:
	e = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g = base.I64_extend_i32_s(e)
	if e < 1 {
		goto h
	}
	if d <= g^9223372036854775807 {
		goto a
	}
	h = r
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	n = 0
i:
	m.G0 = b + 16
	return n
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	n = -1
	goto i
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	o = *(*int64)(unsafe.Add(a, uint32(c)+8))
	p = 1000000000
	q = base.I64_div_u_s(o, p)
	*(*int64)(unsafe.Add(a, uint32(b))) = q
	w = o - q*p
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(w)
	l = k
	goto d
f:
	d = f * 1000000000
	goto g
a:
	h = d + g
	goto b
h:
	if e == 0 {
		goto a
	}
	s = int64(-9223372036854775807 - 1)
	if d < s-g {
		h = s
		goto b
	}
	goto a
	goto a
}
func Fn5022(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, p, b, e, f, g, d, q, r, s, h, i, t, j, k, c int32
	var l, u int32
	var v, w, n int64
	o = 0
	p = m.G0
	b = p - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[90]))
	if e == o {
		goto a
	}
	f = l1 + 104
	g = b + 4
	d = e
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	Fn4462(m, b, f, r, q)
	a = m.M
	v = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = v
	s = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h != 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if i == 0 {
		goto e
	}
	d = i
	goto c
b:
	m.G0 = b + 32
	return
a:
	n = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	goto b
e:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[90]))
	*(*int32)(unsafe.Add(a, _consts[90])) = j
	if k == j {
		goto a
	}
	c = k
f:
	l = *(*int32)(unsafe.Add(a, uint32(c+4)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	Fn12724(m, u)
	a = m.M
	Fn12724(m, c)
	a = m.M
	if l != 0 {
		c = l
		goto f
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	w = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = w
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
	goto b
}
func Fn5073(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, u, c, R, j, S, T, U, b, v, e, V, W, f, w, x int32
	var X, Y, y, o, Z, aa, p, z, k, A, B, g, C, D, d, ab int32
	var q, r, E, ac, F, l, G, ad, H, ae, I, af, s, n, ag, J int32
	var t, ah, K, ai, L, N, aj, ak, h, O, P, i int32
	_, _ = ac, ag
	Q = m.G0
	u = 16
	c = Q - u
	m.G0 = c
	R = m.G0
	j = R - u
	m.G0 = j
	S = Fn1652(m, l1, j+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if T == 0 {
		b = S
	} else {
		U = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, U, 16791302)
		a = m.M
		b = -1
	}
	m.G0 = j + 16
	if b == -1 {
		t = 0
		ah = *(*int32)(unsafe.Add(a, _consts[3]))
		K = *(*int32)(unsafe.Add(a, uint32(ah+88)))
		if K == t {
			L = t
		} else {
			ai = *(*int32)(unsafe.Add(a, uint32(K+4)))
			L = ai
		}
		if L != 0 {
			i = t
		} else {
			N = 0
			aj = *(*int32)(unsafe.Add(a, _consts[3]))
			ak = *(*int32)(unsafe.Add(a, _consts[2]))
			h = Fn3051(m, 17003511)
			a = m.M
			if h == N {
			} else {
				Fn4106(m, aj, ak, h)
				a = m.M
				O = *(*int32)(unsafe.Add(a, uint32(h)))
				if 1073741823 < O {
				} else {
					P = O + -1
					*(*int32)(unsafe.Add(a, uint32(h))) = P
					if P != 0 {
					} else {
						Fn2143(m, h)
						a = m.M
					}
				}
			}
			i = N
		}
	} else {
		v = 0
		e = *(*int32)(unsafe.Add(a, _consts[3]))
		if v < b {
			X = *(*int32)(unsafe.Add(a, uint32(e+40)))
			Y = *(*int32)(unsafe.Add(a, uint32(e+36)))
			y = X - Y
			if y < b {
				d = *(*int32)(unsafe.Add(a, _consts[1]))
				Fn4802(m, d)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(d+4))) = b
				ab = *(*int32)(unsafe.Add(a, uint32(d+3720)))
				q = ab + 920
				r = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
				if r != 0 {
					E = r
				} else {
					E = 1
				}
				*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(E)
				if r == 0 {
				} else {
					ac = Fn4594(m, q, -1, 0)
					a = m.M
				}
				F = *(*int32)(unsafe.Add(a, uint32(d+3696)))
				if F == 0 {
				} else {
					l = F
					for {
						G = l + 40
						ad = *(*int32)(unsafe.Add(a, uint32(G)))
						*(*int32)(unsafe.Add(a, uint32(G))) = b
						H = l + 36
						ae = *(*int32)(unsafe.Add(a, uint32(H)))
						*(*int32)(unsafe.Add(a, uint32(H))) = b - ad + ae
						I = *(*int32)(unsafe.Add(a, uint32(l+4)))
						if I != 0 {
							l = I
							continue
						}
						break
						break
					}
				}
				af = *(*int32)(unsafe.Add(a, uint32(d+3720)))
				s = af + 920
				n = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
				ag = base.B2i32(n == 1)
				if n == 1 {
					J = 0
				} else {
					J = n
				}
				*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(J)
				if n == 1 {
				} else {
					Fn4610(m, s)
					a = m.M
				}
				Fn4803(m, d)
				a = m.M
				i = 20199788
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = b
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
				o = 0
				Z = *(*int32)(unsafe.Add(a, _consts[55]))
				aa = m.G0
				p = aa - 16
				m.G0 = p
				z = e + 88
				k = *(*int32)(unsafe.Add(a, uint32(z)))
				*(*int32)(unsafe.Add(a, uint32(z))) = o
				*(*int32)(unsafe.Add(a, uint32(p)+12)) = c
				if k == o {
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(k)))
					if 1073741823 < A {
					} else {
						B = A + -1
						*(*int32)(unsafe.Add(a, uint32(k))) = B
						if B != 0 {
						} else {
							Fn2143(m, k)
							a = m.M
						}
					}
				}
				g = Fn3063(m, 16786045, c)
				a = m.M
				if g == 0 {
				} else {
					Fn4106(m, e, Z, g)
					a = m.M
					C = *(*int32)(unsafe.Add(a, uint32(g)))
					if 1073741823 < C {
					} else {
						D = C + -1
						*(*int32)(unsafe.Add(a, uint32(g))) = D
						if D != 0 {
						} else {
							Fn2143(m, g)
							a = m.M
						}
					}
				}
				m.G0 = p + 16
				i = o
			}
		} else {
			V = 0
			W = *(*int32)(unsafe.Add(a, _consts[2]))
			f = Fn3051(m, 17003511)
			a = m.M
			if f == V {
			} else {
				Fn4106(m, e, W, f)
				a = m.M
				w = *(*int32)(unsafe.Add(a, uint32(f)))
				if 1073741823 < w {
				} else {
					x = w + -1
					*(*int32)(unsafe.Add(a, uint32(f))) = x
					if x != 0 {
					} else {
						Fn2143(m, f)
						a = m.M
					}
				}
			}
			i = v
		}
	}
	m.G0 = c + 16
	return i
}
func Fn5094(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, d, b, f, g, h, e, l, n, o, p, i, q, r, j, s int32
	var t, u, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		h = l1
		goto c
	}
b:
	b = 0
	f = 1
	g = Fn4243(m, l1, l2, b, l3, 20429448, f, f, b, b, d+12)
	a = m.M
	if g == b {
		c = b
		goto a
	}
	h = g
c:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	l = *(*int32)(unsafe.Add(a, uint32(e+4)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if n&16 != 0 {
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, p, 17048952)
	a = m.M
	c = o
a:
	m.G0 = d + 16
	return c
d:
	i = 0
	q = Fn3168(m, e, 16895978)
	a = m.M
	if q == i {
		j = i
		goto e
	}
	r = Fn3168(m, e, 16894587)
	a = m.M
	if r != 0 {
		goto f
	}
	j = 1
e:
	s = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, uint32(s+3880))) = j
	c = 20199788
	goto a
f:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, u, 17048921)
	a = m.M
	c = t
	goto a
}
func Fn5134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, x, y, z, A, B, C, g, c, D, E, F, h, i, e, j int32
	var k, G, H, l, n, b, o, I, p, q, d, J, r, s, t, u int32
	var v, K, w, L int32
	_, _ = B, F
	f = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	y = *(*int32)(unsafe.Add(a, uint32(f+28)))
	if l0 == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if z != 20430332 {
		goto d
	}
c:
	A = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if A == 20185276 {
		goto e
	}
d:
	B = 0
	C = m.G0
	g = 16
	c = C - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16962436
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 86
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	E = *(*int32)(unsafe.Add(a, _consts[11]))
	F = Fn4107(m, D, E, 16881121, c)
	a = m.M
	m.G0 = c + g
	return 0
e:
	h = 20430332
	i = 0
	e = *(*int32)(unsafe.Add(a, _consts[91]))
	j = *(*int32)(unsafe.Add(a, _consts[92]))
	if e&4 == i {
		n = j
		goto f
	}
	k = *(*int32)(unsafe.Add(a, _consts[93]))
	G = *(*int32)(unsafe.Add(a, uint32(k+16)))
	H = *(*int32)(unsafe.Add(a, uint32(k+12)))
	l = G + H
	n = j + l<<2 + (l+3)&-4 + 4
f:
	b = Fn4220(m, n, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != i))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = h
	o = *(*int32)(unsafe.Add(a, _consts[94]))
	if 1073741823 < o {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[94])) = o + 1
g:
	Fn2196(m, b)
	a = m.M
	I = int32(*(*uint8)(unsafe.Add(a, _consts[91])))
	if I&4 == 0 {
		goto a
	}
	Fn1892(m, b, h)
	a = m.M
a:
	if b == 0 {
		return 0
	}
	if l0 == 0 {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
b:
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = q + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+16))) = y - x&-2 + -128
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	d = b + -8
	J = *(*int32)(unsafe.Add(a, uint32(d)))
	if J == 0 {
		goto i
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return b
i:
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(u))) = d
	v = b + -4
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | K&3
	w = r + 3824
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	goto j
}
func Fn5177(m *base.Module) {
	a := m.M
	var k, e, f, l, n, o, p, q, r, s, t, u, v, w, d, x int32
	var g, h, i, c, b, y, j int32
	_, _, _, _, _, _, _ = k, l, p, v, w, x, y
	k = 5744
	e = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if e != 0 {
		goto c
	}
	f = 1
d:
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(f)
	if e == 0 {
		goto e
	}
	l = Fn4594(m, 20249936, -1, 0)
	a = m.M
e:
	n = *(*int32)(unsafe.Add(a, _consts[96]))
	if n == 0 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[97]))
	p = Fn12488(m, o, 20151768)
	a = m.M
	q = *(*int32)(unsafe.Add(a, _consts[98]))
	Fn4341(m, q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[99]))
	Fn4341(m, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, _consts[100]))
	Fn4341(m, s)
	a = m.M
	t = *(*int32)(unsafe.Add(a, _consts[101]))
	Fn4341(m, t)
	a = m.M
	*(*int64)(unsafe.Add(a, _consts[102])) = 0
	u = *(*int32)(unsafe.Add(a, _consts[97]))
	v = Fn12488(m, u, 0)
	a = m.M
f:
	w = 5744
	d = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	x = base.B2i32(d == 1)
	if d == 1 {
		goto g
	}
	g = d
h:
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(g)
	if d == 1 {
		goto a
	}
	h = 20249936
	i = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	if i&1 == 0 {
		goto b
	}
	c = i
i:
	if c&2 == 0 {
		goto j
	}
	Fn4673(m, h, 1904, h)
	a = m.M
a:
	return
c:
	f = e
	goto d
g:
	g = 0
	goto h
b:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto b
j:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[95])))
	y = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	j = b
m:
	*(*uint8)(unsafe.Add(a, _consts[95])) = uint8(j)
	if b == c&255 {
		goto a
	}
	if b&1 != 0 {
		c = b
		goto i
	}
	goto k
l:
	j = 0
	goto m
}
func Fn5344(m *base.Module, l0 int32) int32 {
	a := m.M
	var N, p, O, P, Q, q, r, d, R, s, t, e, S, u, v, f int32
	var T, w, x, g, U, y, z, h, V, A, B, i, W, C, D, l int32
	var X, Y, Z, aa, E, n, ab, ac, ad, ae, F, G, af, j, ag, ah int32
	var ai, aj, H, ak, b, c, I, al, J, o, K, am, an, k, L int32
	var ao int64
	_ = P
	N = *(*int32)(unsafe.Add(a, _consts[3]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if p == 20199196 {
		goto i
	}
	O = Fn2626(m, p, 20199196)
	a = m.M
	if O != 0 {
		goto i
	}
	P = Fn4135(m)
	a = m.M
	q = 0
m:
	r = 0
	d = Fn1647(m, r)
	a = m.M
	R = Fn4653(m, l0, 16986278, d)
	a = m.M
	if d == r {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	if R < 0 {
		goto a
	}
	e = Fn1647(m, 1)
	a = m.M
	S = Fn4653(m, l0, 16991932, e)
	a = m.M
	if e == 0 {
		goto d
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
	Fn2143(m, e)
	a = m.M
d:
	if S < 0 {
		goto a
	}
	f = Fn1647(m, 2)
	a = m.M
	T = Fn4653(m, l0, 16988879, f)
	a = m.M
	if f == 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		goto e
	}
	Fn2143(m, f)
	a = m.M
e:
	if T < 0 {
		goto a
	}
	g = Fn1647(m, 3)
	a = m.M
	U = Fn4653(m, l0, 16988898, g)
	a = m.M
	if g == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		goto f
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		goto f
	}
	Fn2143(m, g)
	a = m.M
f:
	if U < 0 {
		goto a
	}
	h = Fn1647(m, 4)
	a = m.M
	V = Fn4653(m, l0, 16988722, h)
	a = m.M
	if h == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < A {
		goto g
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	if B != 0 {
		goto g
	}
	Fn2143(m, h)
	a = m.M
g:
	if V < 0 {
		goto a
	}
	i = Fn1647(m, 5)
	a = m.M
	W = Fn4653(m, l0, 16994805, i)
	a = m.M
	if i == 0 {
		goto h
	}
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = D
	if D != 0 {
		goto h
	}
	Fn2143(m, i)
	a = m.M
h:
	if W < 0 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, _consts[103]))
	X = Fn2607(m, l)
	a = m.M
	if X != 0 {
		goto j
	}
	Y = Fn2677(m, l)
	a = m.M
	if 0 <= Y {
		goto j
	}
	E = -1
n:
	if E < 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[104]))
	ab = Fn2607(m, n)
	a = m.M
	if ab != 0 {
		goto k
	}
	ac = Fn2677(m, n)
	a = m.M
	if 0 <= ac {
		goto k
	}
	F = -1
o:
	if F < 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(N+8)))
	if G != -5524 {
		goto p
	}
	Fn4126(m)
	a = m.M
	j = 0
q:
	ag = Fn2607(m, j)
	a = m.M
	if ag != 0 {
		goto l
	}
	ah = Fn2677(m, j)
	a = m.M
	if 0 <= ah {
		goto l
	}
	H = -1
r:
	if H < 0 {
		goto a
	}
	ak = m.G0
	b = ak - 16
	m.G0 = b
	c = Fn2651(m, l0, 20434936, 0)
	a = m.M
	if c != 0 {
		goto s
	}
	k = -1
b:
	m.G0 = b + 16
	if -1 < k {
		L = 0
		goto t
	}
a:
	L = -1
t:
	return L
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	q = Q
	goto m
j:
	Z = Fn2618(m, l)
	a = m.M
	aa = Fn4653(m, l0, Z, l)
	a = m.M
	E = aa
	goto n
k:
	ad = Fn2618(m, n)
	a = m.M
	ae = Fn4653(m, l0, ad, n)
	a = m.M
	F = ae
	goto o
p:
	af = *(*int32)(unsafe.Add(a, uint32(G)+uint32(_consts[105])))
	j = af
	goto q
l:
	ai = Fn2618(m, j)
	a = m.M
	aj = Fn4653(m, l0, ai, j)
	a = m.M
	H = aj
	goto r
s:
	I = -1
	al = Fn4658(m, l0, c)
	a = m.M
	if I < al {
		goto u
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		k = I
		goto b
	}
	o = -1
	K = J + o
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		k = o
		goto b
	}
	Fn2143(m, c)
	a = m.M
	k = o
	goto b
u:
	*(*int32)(unsafe.Add(a, uint32(q+4))) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2156
	am = Fn4804(m)
	a = m.M
	ao = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(b))) = ao
	an = Fn4016(m, am, 20197620, b)
	a = m.M
	k = an >> 31
	goto b
}
func Fn5405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, l, e, b, i, n, d, o, j, f, p, q, g, k, r, s int32
	var c int32
	h = 0
	l = m.G0
	e = 16
	b = l - e
	m.G0 = b
	i = 12
	*(*int32)(unsafe.Add(a, uint32(b))) = b + i
	n = m.G0
	d = n - e
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	o = Fn4229(m, l2, h, h, 16872077, d+i, 1)
	a = m.M
	m.G0 = d + e
	if o != 0 {
		goto b
	}
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	j = -1
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if !(j < f) {
		p = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, p, 16892173)
		a = m.M
		c = j
		goto a
	}
	if !(uint32(f) < 65536) {
		q = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, q, 16891980)
		a = m.M
		c = -1
		goto a
	}
	g = 0
	if l1 < g {
		c = g
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if k == 0 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if l1 < r {
		goto d
	}
c:
	s = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, s, 16930464)
	a = m.M
	c = -1
	goto a
d:
	*(*uint16)(unsafe.Add(a, uint32(k+l1<<1))) = uint16(f)
	c = g
	goto a
}
func Fn5500(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, b, e, j, k, l, n, c, f, g, h, d int32
	_ = n
	i = m.G0
	b = i - 16
	m.G0 = b
	if l1 != 0 {
		goto c
	}
	e = Fn3081(m, 17060449, 2, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	if e != 0 {
		goto a
	}
	d = -1
b:
	m.G0 = b + 16
	return d
a:
	d = 0
	goto b
c:
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if k&16 == 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 16863308
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		l = *(*int32)(unsafe.Add(a, _consts[6]))
		n = Fn4102(m, l, 16976612, b)
		a = m.M
		d = -1
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < f {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = f + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if c == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto a
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
	goto a
}
func Fn5518(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, c, b, h, l, n, o, p, d, i, q, e, r, s, t, j int32
	var f, g int32
	_, _ = n, s
	k = m.G0
	c = k - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	if b < h {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	n = Fn4102(m, l, 17034465, c)
	a = m.M
	g = -1
a:
	m.G0 = c + 16
	return g
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if b == o {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	j = p
	f = b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = f + 1
	*(*int32)(unsafe.Add(a, uint32(j+f<<2))) = l2
	g = 0
	goto a
c:
	if b != 0 {
		goto e
	}
	d = 4096
f:
	if 536870911 < uint32(d) {
		goto g
	}
	i = l0 + 24
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	e = Fn2363(m, q, d<<2)
	a = m.M
	if e != 0 {
		goto h
	}
g:
	r = *(*int32)(unsafe.Add(a, _consts[3]))
	s = Fn1131(m, r)
	a = m.M
	g = -1
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = d
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	t = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	j = e
	f = t
	goto d
e:
	d = b << 1
	goto f
}
func Fn5585(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, f, h, u, i, v, b, j, w, x, y, z, k, g, l, n int32
	var A, B, e, C, o, p, d, q, r, s, c int32
	_ = z
	t = m.G0
	f = t - 16
	m.G0 = f
	h = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if h == 0 {
		goto e
	}
	u = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	c = u
a:
	m.G0 = f + 16
	return c
e:
	i = -1
	v = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	b = Fn861(m, v, l2)
	a = m.M
	if b == 0 {
		c = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if w&16 != 0 {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	z = Fn4102(m, y, 16849053, f)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = i
		goto a
	}
	g = -1
	l = k + g
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l == 0 {
		s = g
		goto c
	}
	c = g
	goto a
c:
	Fn2143(m, b)
	a = m.M
	c = s
	goto a
f:
	n = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if n != 20226624 {
		goto g
	}
	A = Fn3002(m, l1, b)
	a = m.M
	d = A
b:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		c = d
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if r != 0 {
		c = d
		goto a
	}
	s = d
	goto c
g:
	if n == 20190420 {
		B = Fn1683(m, l1, b, 10, 0)
		a = m.M
		d = B
		goto b
	}
	e = Fn2151(m, b)
	a = m.M
	if e == 0 {
		d = -1
		goto b
	}
	C = Fn3002(m, l1, e)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto d
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto d
	}
	Fn2143(m, e)
	a = m.M
d:
	d = C
	goto b
}
func Fn5611(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, C, D, E, F, G, e, H, b, i, I, c, f, j, k, J int32
	var l, n, o, K, p, q, L, N, O, d, r, P, s, t, u, Q int32
	var v, w, R, S, x, y, T, z, A int32
	var U, V, g, W, X, B, Y, Z, aa, ab int64
	if l2 == 4 {
		goto d
	}
	h = 4
	C = Fn4244(m, 16898317, l2, h, h)
	a = m.M
	if C == 0 {
		return 0
	}
d:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l0+20))))
	if D&4 == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	F = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	G = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	e = Fn5590(m, E, F, G)
	a = m.M
	if e == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if H != 0 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
		goto c
	}
	i = 8
	I = *(*int32)(unsafe.Add(a, uint32(e+i)))
	c = Fn5616(m, l0+i, I)
	a = m.M
	if c == 0 {
		goto e
	}
	U = Fn5613(m, l0)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)))
	g = U - V
	W = *(*int64)(unsafe.Add(a, uint32(b+8)))
	f = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if f == 0 {
		goto f
	}
	j = f + 8
	X = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j))) = X + g
f:
	B = g - W
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = f
	k = c + 40
	J = *(*int32)(unsafe.Add(a, uint32(k)))
	l = J + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = l
	if l != 0 {
		goto g
	}
	n = c + 16
	Y = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(n))) = Y + g
h:
	p = c + 24
	Z = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p))) = Z + B
	q = c + 32
	L = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = L + 1
	if f == 0 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if N&2 == 0 {
		goto b
	}
	O = *(*int32)(unsafe.Add(a, uint32(f+20)))
	d = Fn5616(m, O+44, c)
	a = m.M
	if d == 0 {
		goto b
	}
	r = d + 40
	P = *(*int32)(unsafe.Add(a, uint32(r)))
	s = P + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = s
	if s != 0 {
		goto i
	}
	t = d + 16
	aa = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(t))) = aa + g
j:
	v = d + 24
	ab = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(v))) = ab + B
	w = d + 32
	R = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = R + 1
b:
	x = 16
	y = l0 + x
	T = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(b+x))) = T
	*(*int32)(unsafe.Add(a, uint32(y))) = b
c:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
a:
	return 20199788
e:
	S = *(*int32)(unsafe.Add(a, uint32(b+16)))
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = S
	goto b
g:
	o = c + 36
	K = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = K + 1
	goto h
i:
	u = d + 36
	Q = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = Q + 1
	goto j
}
func Fn5623(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, y, z, A, q, B, C, e, an, n, o, ao, ap, i, aq, D int32
	var p, E, f, ar, F, r, s, G, j, H, b, I, J, K, L, N int32
	var t, O, P, Q, as, u, k, g, at, R, S, T, U, V, d, W int32
	var X, Y, Z, v, aa, ab, ac, au, w, l, h, av, ad, ae, af, ag int32
	var ah, c, aw, ai, aj, ak, al, am int32
	_, _ = aq, ar
	x = l1 - l0
	y = int32(uint32(x) >> 1)
	if 65 < uint32(x) {
		goto e
	}
	if 32 < uint32(y*l2) {
		goto e
	}
	z = l0 + 2
	if uint32(l1) <= uint32(z) {
		e = l0
		goto m
	}
	A = l0
	q = z
n:
	B = A * q
	C = q + 2
	if uint32(C) < uint32(l1) {
		A = B
		q = C
		goto n
	}
	e = B
m:
	if 1024 < uint32(e) {
		goto o
	}
	j = e<<4 + 20253584
a:
	return j
e:
	H = 1
	b = y + l0 | H
	I = 32 - base.I32_clz(b+-2)
	J = b - l0
	K = int32(uint32(J) >> (uint(H) % 32))
	if 65 < uint32(J) {
		goto f
	}
	if 32 < uint32(K*I) {
		goto f
	}
	L = l0 + 2
	if uint32(b) <= uint32(L) {
		Q = l0
		goto p
	}
	N = l0
	t = L
q:
	O = N * t
	P = t + 2
	if uint32(P) < uint32(b) {
		N = O
		t = P
		goto q
	}
	Q = O
p:
	as = Fn1648(m, Q)
	a = m.M
	d = as
g:
	if d != 0 {
		goto r
	}
	return 0
o:
	if 1073741823 < uint32(e) {
		goto s
	}
	an = 0
	n = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27])))
	if o == an {
		goto t
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[27]))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[28]))) = ap + -1
	Fn2196(m, o)
	a = m.M
	p = o
u:
	*(*int32)(unsafe.Add(a, uint32(p+12))) = e
	E = 8
	*(*int32)(unsafe.Add(a, uint32(p+E))) = E
	j = p
	goto a
s:
	f = Fn2371(m, 20)
	a = m.M
	if f != 0 {
		goto v
	}
	ar = Fn4136(m)
	a = m.M
	j = 0
	goto a
t:
	i = Fn2371(m, 16)
	a = m.M
	if i == 0 {
		aq = Fn4136(m)
		a = m.M
		j = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20190420
	D = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < D {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = D + 1
w:
	Fn2196(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	p = i
	goto u
v:
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < F {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = F + 1
x:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 16
	r = e
	s = f + 12
y:
	*(*int32)(unsafe.Add(a, uint32(s))) = r & 1073741823
	G = int32(uint32(r) >> 30)
	if G != 0 {
		r = G
		s = s + 4
		goto y
	}
	j = f
	goto a
r:
	W = l1 - b
	X = int32(uint32(W) >> 1)
	if 65 < uint32(W) {
		goto h
	}
	if 32 < uint32(X*l2) {
		goto h
	}
	Y = b + 2
	if uint32(l1) <= uint32(Y) {
		ac = b
		goto z
	}
	Z = b
	v = Y
A:
	aa = Z * v
	ab = v + 2
	if uint32(ab) < uint32(l1) {
		Z = aa
		v = ab
		goto A
	}
	ac = aa
z:
	au = Fn1648(m, ac)
	a = m.M
	c = au
i:
	if c != 0 {
		goto B
	}
	ai = 0
C:
	aj = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < aj {
		goto j
	}
	ak = aj + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	if ak != 0 {
		goto j
	}
	Fn2143(m, d)
	a = m.M
j:
	if c == 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < al {
		goto b
	}
	am = al + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = am
	if am != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
b:
	return ai
f:
	u = K + l0 | 1
	k = Fn5623(m, l0, u, 32-base.I32_clz(u+-2))
	a = m.M
	if k == 0 {
		d = 0
		goto g
	}
	g = Fn5623(m, u, b, I)
	a = m.M
	if g != 0 {
		goto D
	}
	R = 0
E:
	S = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < S {
		goto k
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = T
	if T != 0 {
		goto k
	}
	Fn2143(m, k)
	a = m.M
k:
	if g == 0 {
		goto c
	}
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		goto c
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		goto c
	}
	Fn2143(m, g)
	a = m.M
c:
	d = R
	goto g
D:
	at = Fn531(m, k, g)
	a = m.M
	R = at
	goto E
B:
	aw = Fn531(m, d, c)
	a = m.M
	ai = aw
	goto C
h:
	w = X + b | 1
	l = Fn5623(m, b, w, 32-base.I32_clz(w+-2))
	a = m.M
	if l == 0 {
		c = 0
		goto i
	}
	h = Fn5623(m, w, l1, l2)
	a = m.M
	if h != 0 {
		goto F
	}
	ad = 0
G:
	ae = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ae {
		goto l
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = af
	if af != 0 {
		goto l
	}
	Fn2143(m, l)
	a = m.M
l:
	if h == 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ag {
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = ah
	if ah != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
d:
	c = ad
	goto i
F:
	av = Fn531(m, l, h)
	a = m.M
	ad = av
	goto G
}
func Fn5711(m *base.Module, l0 int32) int32 {
	a := m.M
	var V, h, i, W, X, w, e, x, y, z, A, B, o, C, Y, D int32
	var Z, d, E, F, aa, G, p, q, b, ab, j, ac, k, l, ad, ae int32
	var g, af, H, n, I, J, f, ag, K, L, r, s, N, c, t, ah int32
	var ai, aj, O, P, ak, u, Q, R, al, v, S, am, T, U int32
	_, _ = af, ag
	V = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24])))
	if i == V {
		goto f
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[24]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[25]))) = X + -1
	Fn2196(m, i)
	a = m.M
	e = i
g:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	o = e + -8
	*(*int32)(unsafe.Add(a, uint32(B))) = o
	C = e + -4
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | Y&3
	*(*int32)(unsafe.Add(a, uint32(e+28))) = x
	*(*int32)(unsafe.Add(a, uint32(e+24))) = 20194596
	*(*int64)(unsafe.Add(a, uint32(e+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	D = y + 3824
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = o
	d = e
h:
	if d == 0 {
		return 0
	}
	E = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	aa = *(*int32)(unsafe.Add(a, uint32(F+16)))
	if aa != 0 {
		goto i
	}
	return d
f:
	w = Fn4219(m, 20191392)
	a = m.M
	if w != 0 {
		e = w
		goto g
	}
	Fn1776(m, 20194596)
	a = m.M
	d = 0
	goto h
i:
	G = 0
	p = G
	q = F
	b = G
j:
	ab = *(*int32)(unsafe.Add(a, uint32(q+12)))
	j = *(*int32)(unsafe.Add(a, uint32(ab+p)))
	if j == 0 {
		v = q
		goto k
	}
	if 1029 < uint32(b+5) {
		goto l
	}
	c = b<<4 + 20253584
a:
	if c == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(d+4)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if ah&32 != 0 {
		goto m
	}
	if t == 20194384 {
		goto n
	}
	ai = Fn2626(m, t, 20194384)
	a = m.M
	if ai == 0 {
		goto o
	}
n:
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aj, 16792923)
	a = m.M
	u = -1
c:
	Q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < Q {
		goto d
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = R
	if R != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
d:
	if u < 0 {
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)))
	v = al
k:
	S = b + 1
	am = *(*int32)(unsafe.Add(a, uint32(v+16)))
	if uint32(S) < uint32(am) {
		p = p + 4
		q = v
		b = S
		goto j
	}
	return d
b:
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < T {
		goto e
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = U
	if U != 0 {
		goto e
	}
	Fn2143(m, d)
	a = m.M
e:
	return 0
l:
	if 2147483646 < uint32(b+1073741823) {
		goto p
	}
	ac = 0
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27])))
	if l == ac {
		goto q
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[27]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[28]))) = ae + -1
	Fn2196(m, l)
	a = m.M
	n = l
r:
	I = b >> 31
	*(*int32)(unsafe.Add(a, uint32(n+12))) = b ^ I - I
	J = 8
	*(*int32)(unsafe.Add(a, uint32(n+J))) = int32(uint32(b)>>30)&2 | J
	c = n
	goto a
p:
	f = Fn2371(m, 20)
	a = m.M
	if f != 0 {
		goto s
	}
	ag = Fn4136(m)
	a = m.M
	c = 0
	goto a
q:
	g = Fn2371(m, 16)
	a = m.M
	if g == 0 {
		af = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20190420
	H = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < H {
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = H + 1
t:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto r
s:
	K = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	L = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < L {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = L + 1
u:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	r = f + 12
	s = b ^ K - K
v:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	N = int32(uint32(s) >> 30)
	if N != 0 {
		r = r + 4
		s = N
		goto v
	}
	c = f
	goto a
m:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
w:
	P = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < P {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = P + 1
x:
	ak = Fn1791(m, d, c, j)
	a = m.M
	u = ak
	goto c
o:
	Fn4146(m, 16961811, 2799)
	a = m.M
	u = -1
	goto c
}
func Fn5730(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, e, k, l, n, o, p, d, q, r, s int32
	var t, c int32
	_ = p
	f = m.G0
	b = f - 16
	m.G0 = b
	if l3 != 0 {
		goto c
	}
	if l4 == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if g == 0 {
		goto b
	}
c:
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, i, 16806092)
	a = m.M
	c = h
a:
	m.G0 = b + 16
	return c
b:
	j = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	e = *(*int32)(unsafe.Add(a, uint32(j+12)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+108)))
	if k == 0 {
		l = *(*int32)(unsafe.Add(a, uint32(e+8)))
		n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		o = *(*int32)(unsafe.Add(a, uint32(n+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = o
		p = Fn4102(m, l, 17041167, b)
		a = m.M
		c = 0
		goto a
	}
	d = l0 + 156
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	if q != 0 {
		r = 0
		s = *(*int32)(unsafe.Add(a, _consts[106]))
		Fn4115(m, s, 16951732)
		a = m.M
		c = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 1
	t = Fn5642(m, e, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = t
	goto a
}
func Fn5777(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, p, c, e, q, E, f, F, i, G, r, s, j, t, u, H int32
	var k, I, v, J, K, L, N, l, O, P, Q, w, x, y, R, S int32
	var n, T, b, o, U, V, z, A, W, g, B, C, h, X, Y, Z int32
	var aa, d int32
	_, _ = N, S
	D = m.G0
	p = 16
	c = D - p
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = 20443664
	E = m.G0
	f = E - p
	m.G0 = f
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if F&2 == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if i == 0 {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if G == q {
		l = i
		goto d
	}
h:
	r = *(*int32)(unsafe.Add(a, uint32(e+172)))
	s = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if s < 2 {
		goto c
	}
	j = r + 20
	t = s + -1
i:
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(u+85))))
	if H&2 == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(u+448)))
	if k == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if I == q {
		l = k
		goto d
	}
e:
	v = t + -1
	if v != 0 {
		j = j + 4
		t = v
		goto i
	}
c:
	J = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = J
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[6]))
	N = Fn4102(m, L, 16924376, f)
	a = m.M
	l = K
d:
	m.G0 = f + 16
	O = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if O != 0 {
		goto j
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn4115(m, Q, 16948360)
	a = m.M
	d = P
a:
	m.G0 = c + 16
	return d
j:
	w = 12
	x = *(*int32)(unsafe.Add(a, uint32(l+w)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	if l2 != y {
		R = *(*int32)(unsafe.Add(a, uint32(x+12)))
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = l2
		*(*int32)(unsafe.Add(a, uint32(c))) = y
		S = Fn4102(m, R, 17034729, c)
		a = m.M
		d = 0
		goto a
	}
	n = 0
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn742(m, T, n)
	a = m.M
	if b == 0 {
		d = n
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if o == 0 {
		z = b
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if U == 0 {
		goto k
	}
	V = *(*int32)(unsafe.Add(a, uint32(o+20)))
	A = V
l:
	W = Fn5784(m, l0, l1, A, x)
	a = m.M
	if W == 0 {
		goto m
	}
	if b == 0 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if g == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	if C != 0 {
		goto b
	}
	Fn2143(m, g)
	a = m.M
b:
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	X = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107])))
	if X != 0 {
		goto n
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[107]))) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[108]))) = b
o:
	d = n
	goto a
m:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aa = Fn743(m, b, Z)
	a = m.M
	d = aa
	goto a
f:
	A = z
	goto l
k:
	z = o + 16
	goto f
g:
	goto o
n:
	Fn2364(m, b)
	a = m.M
	goto g
}
func Fn5804(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, u, v, w, x, e, f, c, g, h, i, j, y, k, l int32
	var n, z, A, o, B, p, C, D, E, F, q, G, r, H, I, J int32
	var s, K, d int32
	_, _ = G, K
	t = m.G0
	b = t - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&1 != 0 {
		goto d
	}
	w = Fn558(m, l2)
	a = m.M
	if w != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, x, 16871316)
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
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if o == n {
		p = n
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = B
j:
	C = Fn4117(m, p, z)
	a = m.M
	if C == 0 {
		d = -1
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	q = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(q) >> (uint(32-E<<3) % 32))
	G = Fn4102(m, D, 16786814, b)
	a = m.M
	d = q
a:
	m.G0 = b + 32
	return d
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(r) < 256 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	s = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(uint32(s) >> (uint(32-I<<3) % 32))
	K = Fn4102(m, H, 16786814, b+16)
	a = m.M
	d = s
	goto a
b:
	g = Fn1653(m, c)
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
		goto l
	}
	y = Fn4116(m)
	a = m.M
	if y != 0 {
		k = j
		goto g
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g
	l = 0
	goto h
e:
	f = Fn506(m, l2)
	a = m.M
	if f != 0 {
		c = f
		goto b
	}
	goto f
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
	c = l2
	goto b
k:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(r)
	d = 0
	goto a
}
func Fn5832(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var A, b, B, C, D, E, h, i, c, j, k, l, n, F, o, p int32
	var q, G, H, r, I, s, J, K, t, u, d, v, e, f, w, x int32
	var y, L, z, N, O, g int32
	_ = O
	A = m.G0
	b = A - 16
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&1 != 0 {
		goto d
	}
	D = Fn558(m, l2)
	a = m.M
	if D != 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, E, 16871316)
	a = m.M
f:
	o = -1
g:
	p = o
h:
	if -1 < p {
		goto i
	}
	q = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	r = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if r == q {
		s = q
		goto j
	}
	I = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = I
j:
	J = Fn4117(m, s, G)
	a = m.M
	if J == 0 {
		g = -1
		goto b
	}
	K = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	y = K << 3
k:
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	z = -1
	N = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(z) >> (uint(32-y) % 32))
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	O = Fn4102(m, L, 16786814, b)
	a = m.M
	g = z
b:
	m.G0 = b + 16
	return g
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	u = 4
	d = *(*int32)(unsafe.Add(a, uint32(l3+u)))
	if d == u {
		goto l
	}
	v = d << 3
	if int32(uint32(t)>>(uint(v)%32)) != 0 {
		y = v
		goto k
	}
l:
	e = t
	f = d
m:
	*(*uint8)(unsafe.Add(a, uint32(l1+-1+f))) = uint8(e)
	w = 0
	x = f + -1
	if w < x {
		e = int32(uint32(e) >> 8)
		f = x
		goto m
	}
	g = w
	goto b
a:
	j = Fn1656(m, c)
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
	n = -1
	if j != n {
		goto n
	}
	F = Fn4116(m)
	a = m.M
	if F != 0 {
		o = n
		goto g
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	p = 0
	goto h
e:
	i = Fn506(m, l2)
	a = m.M
	if i != 0 {
		c = i
		goto a
	}
	goto f
d:
	h = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < h {
		c = l2
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = h + 1
	c = l2
	goto a
}
func Fn5851(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var t, b, u, v, w, x, e, f, c, g, h, i, j, y, k, l int32
	var n, z, A, o, B, p, C, D, E, F, q, G, r, H, I, J int32
	var s, K, d int32
	_, _ = G, K
	t = m.G0
	b = t - 32
	m.G0 = b
	u = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u+87))))
	if v&1 != 0 {
		goto d
	}
	w = Fn558(m, l2)
	a = m.M
	if w != 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn4115(m, x, 16871316)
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
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if o == n {
		p = n
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = B
j:
	C = Fn4117(m, p, z)
	a = m.M
	if C == 0 {
		d = -1
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	E = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	F = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	q = -1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(q) >> (uint(32-E<<3) % 32))
	G = Fn4102(m, D, 16786814, b)
	a = m.M
	d = q
a:
	m.G0 = b + 32
	return d
i:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(r) < 65536 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	I = *(*int32)(unsafe.Add(a, uint32(l3+4)))
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = J
	s = -1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = int32(uint32(s) >> (uint(32-I<<3) % 32))
	K = Fn4102(m, H, 16786814, b+16)
	a = m.M
	d = s
	goto a
b:
	g = Fn1653(m, c)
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
		goto l
	}
	y = Fn4116(m)
	a = m.M
	if y != 0 {
		k = j
		goto g
	}
l:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = g
	l = 0
	goto h
e:
	f = Fn506(m, l2)
	a = m.M
	if f != 0 {
		c = f
		goto b
	}
	goto f
d:
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < e {
		c = l2
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = e + 1
	c = l2
	goto b
k:
	*(*uint16)(unsafe.Add(a, uint32(l1))) = uint16(r)
	d = 0
	goto a
}
func Fn5921(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var J, e, b, p, j, k, K, c, l, L, N, O, q, r, d, P int32
	var s, t, Q, u, R, v, w, S, x, y, z, T, f, A, B, C int32
	var h, i, n, o, D, U, V, g, W, X, E, F, G, H, Y, I int32
	_, _ = S, X
	J = m.G0
	e = J - 16
	m.G0 = e
	b = Fn1647(m, l1)
	a = m.M
	if b != 0 {
		goto h
	}
	I = 0
i:
	m.G0 = e + 16
	return I
h:
	p = 16
	j = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	k = e + 12
	K = m.G0
	c = K - p
	m.G0 = c
	l = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if l == 20194384 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if L&536870912 != 0 {
		goto b
	}
	N = Fn2626(m, l, 20194384)
	a = m.M
	if N != 0 {
		goto b
	}
	Fn4146(m, 16961811, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	n = -1
e:
	m.G0 = c + 16
	if n != 0 {
		goto a
	}
	o = 0
	D = *(*int32)(unsafe.Add(a, _consts[109]))
	U = *(*int32)(unsafe.Add(a, uint32(D+12)))
	V = *(*int32)(unsafe.Add(a, uint32(D+36)))
	g = m.T0[V].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, o, l1, o, 1, U)
	a = m.M
	if g == o {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	X = Fn1838(m, W, b, g, e+12, 1)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < E {
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = F
	if F != 0 {
		goto a
	}
	Fn2143(m, g)
	a = m.M
a:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	Y = *(*int32)(unsafe.Add(a, uint32(e)+12))
	I = Y
	goto i
b:
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if O != 20226624 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if q != -1 {
		z = q
		goto g
	}
j:
	r = Fn2164(m, b)
	a = m.M
	if r != -1 {
		z = r
		goto g
	}
	d = Fn4124(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if P == s {
		goto k
	}
	Fn4104(m, d)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	n = -1
	goto e
g:
	T = Fn1780(m, j, b, z, c+12)
	a = m.M
	if T != -3 {
		goto l
	}
	h = 0
	i = -1
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	n = i
	goto e
k:
	t = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if t != 20194384 {
		goto m
	}
	v = 17038132
	w = s
n:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	S = Fn4102(m, w, v, c)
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
	Fn2143(m, d)
	a = m.M
	goto c
m:
	Q = Fn2626(m, t, 20194384)
	a = m.M
	if Q != 0 {
		goto o
	}
	u = 17038173
p:
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	v = u
	w = R
	goto n
o:
	u = 17038132
	goto p
l:
	f = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if f == 0 {
		A = 0
		h = A
		i = A
		goto d
	}
	B = 1
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < C {
		h = f
		i = B
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = C + 1
	h = f
	i = B
	goto d
}
func Fn5992(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, s, P, t, Q, u, v, R, w, S, x, T, j, o, U, V int32
	var k, W, y, e, z int32
	var X, A, f, B, b, C, c, D, E, g, d, F, G, l, n, p float64
	var h, q, H, I, J, i, r, K, L, N int64
	O = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if O != 20184012 {
		goto h
	}
	X = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	f = X
i:
	if base.F64_ne(f, f) != 0 {
		n = f
		goto d
	}
	B = f
j:
	b = base.F64_abs(B)
	C = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(b, C) != 0 {
		p = C
		goto a
	}
	c = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(b, b)&base.F64_eq(c, c) != 0 {
		goto k
	}
	g = base.F64_add(b, c)
b:
	if base.F64_ne(base.F64_abs(g), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto l
	}
	d = math.Float64frombits(uint64(0xfff0000000000000))
	if base.F64_eq(b, b)&base.F64_eq(d, d) != 0 {
		goto m
	}
	l = base.F64_add(b, d)
c:
	n = base.F64_sub(b, l)
d:
	if base.F64_ne(n, float64(-1)) != 0 {
		p = n
		goto a
	}
	v = 0
	R = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(R+88)))
	if w == v {
		x = v
		goto n
	}
	S = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = S
n:
	if x == 0 {
		p = float64(-1)
		goto a
	}
o:
	return 0
a:
	T = 0
	j = *(*int32)(unsafe.Add(a, _consts[1]))
	o = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110])))
	if o == T {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[110]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[112]))) = V + -1
	e = o
e:
	Fn2196(m, e)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(e+8))) = p
	z = e
q:
	return z
h:
	A = Fn1340(m, l1)
	a = m.M
	if base.F64_ne(A, float64(-1)) != 0 {
		f = A
		goto i
	}
	s = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	t = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if t == s {
		u = s
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = Q
r:
	if u == 0 {
		B = float64(-1)
		goto j
	}
	goto o
l:
	n = base.F64_sub(g, b)
	goto d
k:
	h = base.I64_reinterpret_f64(b)
	q = base.I64_reinterpret_f64(c)
	if h == q {
		E = c
		goto f
	}
	H = 9223372036854775807
	I = q & H
	J = h & H
	if J != 0 {
		goto s
	}
	if I == 0 {
		goto t
	}
	D = base.F64_copysign(float64(5e-324), c)
u:
	g = D
	goto b
f:
	g = E
	goto b
s:
	if uint64(I) < uint64(J) {
		goto v
	}
	if -1 < q^h {
		goto w
	}
v:
	g = base.F64_reinterpret_i64(h + -1)
	goto b
t:
	D = c
	goto u
w:
	E = base.F64_reinterpret_i64(h + 1)
	goto f
m:
	i = base.I64_reinterpret_f64(b)
	r = base.I64_reinterpret_f64(d)
	if i == r {
		G = d
		goto g
	}
	K = 9223372036854775807
	L = r & K
	N = i & K
	if N != 0 {
		goto x
	}
	if L == 0 {
		goto y
	}
	F = base.F64_copysign(float64(5e-324), d)
z:
	l = F
	goto c
g:
	l = G
	goto c
x:
	if uint64(L) < uint64(N) {
		goto A
	}
	if -1 < r^i {
		goto B
	}
A:
	l = base.F64_reinterpret_i64(i + -1)
	goto c
y:
	F = d
	goto z
B:
	G = base.F64_reinterpret_i64(i + 1)
	goto g
p:
	k = Fn2371(m, 16)
	a = m.M
	if k == 0 {
		W = Fn4136(m)
		a = m.M
		z = W
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k+4))) = 20184012
	y = *(*int32)(unsafe.Add(a, _consts[111]))
	if 1073741823 < y {
		e = k
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = y + 1
	e = k
	goto e
}
func Fn5995(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var bg, k, bh, bi, bj, bk, l, bl, bm, bn, R, bo, bp, S, bq, T int32
	var br, U, x, bs, bt, V, bu, W, bv, X, bw, Y, n, Z, aa, ab int32
	var ac, bx, b, y, d, ad, z, by, ae, bz, af, ag, o, ah, p, ai int32
	var aj, A, ak, al, am, g, c, an, B, ao, ap, aq, q, ar, as, r int32
	var at, C, au, av, aw, ax, ay, az, aA, aB, aC, bA, D, aD, bB, aE int32
	var bC, e, aF, E, bD, s, bE, aG, F, aH, aI, aJ, aK, bF, aL, G int32
	var h, aM, bG, bH, aN, bI, bJ, aO, aP, bK, t, H, bL, bM, u, bN int32
	var aQ, j, aR, I int32
	var bO, bP, i, J, aS, aT, K, aU, v, aV, L, aW, N, aX, aY, bQ float64
	var bR, bS, bT, aZ float64
	var a0, f, a1, a2, O, a3, bU, a4, a5, bV, a6, a7, P, a8, bW, a9 int64
	var ba, Q, bb, w, bc, bX, bd, bY, bZ, be, b0, b1, bf, b2, b3 int64
	bg = m.G0
	k = bg - 16
	m.G0 = k
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if bh&3 == 0 {
		goto h
	}
	bi = 0
	bj = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, bj, 16787659)
	a = m.M
	I = bi
d:
	m.G0 = k + 16
	return I
h:
	bk = m.G0
	l = bk - 16
	m.G0 = l
	if l0 != 0 {
		goto i
	}
	Fn4146(m, 16961948, 3573)
	a = m.M
	i = float64(-1)
a:
	m.G0 = l + 16
	if base.F64_ne(i, float64(-1)) != 0 {
		goto e
	}
	S = 0
	bq = *(*int32)(unsafe.Add(a, _consts[3]))
	T = *(*int32)(unsafe.Add(a, uint32(bq+88)))
	if T == S {
		U = S
		goto j
	}
	br = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = br
j:
	if U == 0 {
		goto e
	}
	x = 0
	bs = *(*int32)(unsafe.Add(a, _consts[12]))
	bt = *(*int32)(unsafe.Add(a, _consts[3]))
	V = *(*int32)(unsafe.Add(a, uint32(bt+88)))
	if V == x {
		W = x
		goto k
	}
	bu = *(*int32)(unsafe.Add(a, uint32(V+4)))
	W = bu
k:
	bv = Fn4117(m, W, bs)
	a = m.M
	if bv == 0 {
		I = x
		goto d
	}
	X = 0
	bw = *(*int32)(unsafe.Add(a, _consts[3]))
	Y = bw + 88
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	if n == X {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < Z {
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = aa
	if aa != 0 {
		goto c
	}
	Fn2143(m, n)
	a = m.M
c:
	ab = 8
	ac = k + ab
	bx = m.G0
	b = bx - 16
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+ab)))
	d = int32(uint32(y) >> 3)
	if d != 0 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(ac))) = 0
	aY = float64(0)
m:
	bQ = m.T0[l1].(func(*base.Module, float64) float64)(m, float64(2))
	a = m.M
	b3 = *(*int64)(unsafe.Add(a, uint32(k)+8))
	bR = m.T0[l1].(func(*base.Module, float64) float64)(m, aY)
	a = m.M
	bS = Fn12578(m, bQ, base.F64_convert_i64_s(b3), bR)
	a = m.M
	aZ = bS
n:
	bK = 0
	t = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110])))
	if H == bK {
		goto o
	}
	bL = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[110]))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[112])))
	*(*int32)(unsafe.Add(a, uint32(t)+uint32(_consts[112]))) = bM + -1
	j = H
f:
	Fn2196(m, j)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(j+8))) = aZ
	aR = j
p:
	I = aR
	goto d
e:
	bT = m.T0[l1].(func(*base.Module, float64) float64)(m, i)
	a = m.M
	aZ = bT
	goto n
i:
	bl = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl+87))))
	if bm&1 == 0 {
		bn = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, bn, 16952475)
		a = m.M
		i = float64(-1)
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(R)) {
		bo = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		i = base.F64_convert_i32_s(bo * (1 - R&3))
		goto a
	}
	bO = Fn1694(m, l0, l+8)
	a = m.M
	a0 = *(*int64)(unsafe.Add(a, uint32(l)+8))
	if !(a0 < 1025) {
		bp = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, bp, 16802109)
		a = m.M
		i = float64(-1)
		goto a
	}
	bP = Fn12582(m, bO, base.I32_wrap_i64(a0))
	a = m.M
	i = bP
	goto a
l:
	ad = d + -1
	z = l0 + 12
	by = *(*int32)(unsafe.Add(a, uint32(z+ad<<2)))
	f = base.I64_extend_i32_u(ad)*30 + base.I64_extend_i32_u(32-base.I32_clz(by))
	if 55 < uint64(f) {
		goto q
	}
	a1 = 25
	if uint64(a1) < uint64(f) {
		goto r
	}
	a2 = a1
s:
	O = a2 - f
	ae = 0
	bz = base.B2i32(uint64(f) < 26)
	if uint64(f) < 26 {
		goto t
	}
	af = ae
u:
	ag = b | af
	if d == 1 {
		ak = ae
		a8 = 0
		goto v
	}
	o = l0 + 16
	ah = 0
	a3 = 0
	p = ag
w:
	bU = int64(*(*uint32)(unsafe.Add(a, uint32(o+-4))))
	a4 = 4294967295
	a5 = bU<<(uint(O)%64) | a3&a4
	ai = 1073741823
	*(*int32)(unsafe.Add(a, uint32(p))) = base.I32_wrap_i64(a5) & ai
	bV = int64(*(*uint32)(unsafe.Add(a, uint32(o))))
	a6 = 30
	a7 = bV<<(uint(O)%64) | int64(uint64(a5)>>(uint(a6)%64))&a4
	*(*int32)(unsafe.Add(a, uint32(p+4))) = base.I32_wrap_i64(a7) & ai
	P = int64(uint64(a7) >> (uint(a6) % 64))
	aj = 8
	A = ah + 2
	if d&536870910 != A {
		o = o + aj
		ah = A
		a3 = P
		p = p + aj
		goto w
	}
	if y&8 == 0 {
		ba = P
		goto x
	}
	ak = A
	a8 = P
v:
	al = ak << 2
	bW = int64(*(*uint32)(unsafe.Add(a, uint32(z+al))))
	a9 = bW<<(uint(O)%64) | a8&4294967295
	*(*int32)(unsafe.Add(a, uint32(ag+al))) = base.I32_wrap_i64(a9) & 1073741823
	ba = int64(uint64(a9) >> 30)
x:
	am = d + bz
	*(*uint32)(unsafe.Add(a, uint32(b+am<<2))) = uint32(ba)
	e = am + 1
b:
	aF = *(*int32)(unsafe.Add(a, uint32(b)))
	E = 2
	bD = *(*int32)(unsafe.Add(a, uint32(aF&7<<(uint(E)%32))+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(b))) = bD + aF
	s = e + -1
	bE = *(*int32)(unsafe.Add(a, uint32(b+s<<(uint(E)%32))))
	J = base.F64_convert_i32_u(bE)
	if e < E {
		L = J
		goto g
	}
	aG = s & 3
	if aG == 0 {
		G = s
		K = J
		goto y
	}
	F = e<<2 + b + -8
	aH = aG
	aI = s
	aS = J
z:
	aJ = -1
	aK = aI + aJ
	bF = *(*int32)(unsafe.Add(a, uint32(F)))
	aT = base.F64_add(base.F64_mul(aS, float64(1.073741824e+09)), base.F64_convert_i32_u(bF))
	aL = aH + aJ
	if aL != 0 {
		F = F + -4
		aH = aL
		aI = aK
		aS = aT
		goto z
	}
	G = aK
	K = aT
y:
	if uint32(e+-2) < 3 {
		L = K
		goto g
	}
	h = G<<2 + b + -16
	aM = G + 4
	aU = K
A:
	v = float64(1.073741824e+09)
	bG = *(*int32)(unsafe.Add(a, uint32(h+12)))
	bH = *(*int32)(unsafe.Add(a, uint32(h+8)))
	aN = 4
	bI = *(*int32)(unsafe.Add(a, uint32(h+aN)))
	bJ = *(*int32)(unsafe.Add(a, uint32(h)))
	aV = base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(base.F64_add(base.F64_mul(aU, v), base.F64_convert_i32_u(bG)), v), base.F64_convert_i32_u(bH)), v), base.F64_convert_i32_u(bI)), v), base.F64_convert_i32_u(bJ))
	aO = aM + -4
	if aN < aO {
		h = h + -16
		aM = aO
		aU = aV
		goto A
	}
	L = aV
g:
	aW = base.F64_mul(L, float64(2.7755575615628914e-17))
	aP = base.F64_eq(aW, float64(1))
	*(*int64)(unsafe.Add(a, uint32(ac))) = f + base.I64_extend_i32_u(aP)
	if aP != 0 {
		goto B
	}
	N = aW
C:
	if y&3 == 2 {
		goto D
	}
	aX = N
E:
	aY = aX
	goto m
q:
	Q = f + -55
	bb = base.I64_div_u_s(Q, int64(30))
	g = base.I32_wrap_i64(bb)
	c = d - g
	if c < 1 {
		goto F
	}
	an = -1
	w = Q - bb*30
	B = int32(int64(an<<(uint(base.I32_wrap_i64(w))%32)) ^ int64(an))
	if d == g+1 {
		ay = 0
		az = c
		goto G
	}
	ao = 2
	ap = d << (uint(ao) % 32)
	aq = c & 2147483646
	q = ap - g<<(uint(ao)%32) + b + -8
	ar = 0
	as = c
	r = ap + l0 + 4
H:
	at = 4
	bc = 30
	bX = int64(*(*uint32)(unsafe.Add(a, uint32(r+at))))
	bd = base.I64_extend_i32_u(ar)<<(uint(bc)%64) | bX
	bY = int64(uint64(bd) >> (uint(w) % 64))
	*(*uint32)(unsafe.Add(a, uint32(q+at))) = uint32(bY)
	bZ = int64(*(*uint32)(unsafe.Add(a, uint32(r))))
	be = base.I64_extend_i32_u(base.I32_wrap_i64(bd)&B)<<(uint(bc)%64) | bZ
	b0 = int64(uint64(be) >> (uint(w) % 64))
	*(*uint32)(unsafe.Add(a, uint32(q))) = uint32(b0)
	C = base.I32_wrap_i64(be) & B
	au = -8
	av = -2
	aw = as + av
	ax = aq + av
	if ax != 0 {
		aq = ax
		q = q + au
		ar = C
		as = aw
		r = r + au
		goto H
	}
	if c&1 == 0 {
		aC = C
		goto I
	}
	ay = C
	az = aw
G:
	aA = 2
	aB = az<<(uint(aA)%32) + -4
	b1 = int64(*(*uint32)(unsafe.Add(a, uint32(z+g<<(uint(aA)%32)+aB))))
	bf = base.I64_extend_i32_u(ay)<<30 | b1
	b2 = int64(uint64(bf) >> (uint(w) % 64))
	*(*uint32)(unsafe.Add(a, uint32(b+aB))) = uint32(b2)
	aC = base.I32_wrap_i64(bf) & B
I:
	if aC != 0 {
		goto J
	}
F:
	if uint64(Q) < 30 {
		e = c
		goto b
	}
	D = g<<2 + l0 + 8
	aD = g + 1
K:
	bB = *(*int32)(unsafe.Add(a, uint32(D)))
	if bB != 0 {
		goto L
	}
	aE = aD + -1
	if aE < 2 {
		e = c
		goto b
	}
	D = D + -4
	aD = aE
	goto K
r:
	a2 = 55
	goto s
t:
	af = 4
	goto u
J:
	bA = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bA | 1
	e = c
	goto b
L:
	bC = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = bC | 1
	e = c
	goto b
B:
	N = float64(0.5)
	goto C
D:
	aX = base.F64_neg(N)
	goto E
o:
	u = Fn2371(m, 16)
	a = m.M
	if u == 0 {
		bN = Fn4136(m)
		a = m.M
		aR = bN
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(u+4))) = 20184012
	aQ = *(*int32)(unsafe.Add(a, _consts[111]))
	if 1073741823 < aQ {
		j = u
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[111])) = aQ + 1
	j = u
	goto f
}
func Fn6001(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T float64
	u = m.G0
	b = u - 48
	m.G0 = b
	c = b + 32
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20159388 {
		goto e
	}
	v = Fn2626(m, k, 20159388)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+40))
	R = *(*float64)(unsafe.Add(a, uint32(b)+32))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = q
	Fn6002(m, b+32, base.F64_neg(Q), R)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_neg(T)
	r = *(*int32)(unsafe.Add(a, _consts[47]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, A, 16863694)
	a = m.M
	h = z
b:
	m.G0 = b + 48
	return h
f:
	d = Fn973(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4116(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1340(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = E + -1
	e = j
d:
	Fn2196(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, B, 16863953)
	a = m.M
	h = q
	goto b
k:
	g = Fn2371(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4136(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20159388
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = s + 1
	e = g
	goto d
}
func Fn6021(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T float64
	u = m.G0
	b = u - 48
	m.G0 = b
	c = b + 32
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20159388 {
		goto e
	}
	v = Fn2626(m, k, 20159388)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+40))
	R = *(*float64)(unsafe.Add(a, uint32(b)+32))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = q
	Fn6022(m, b+32, base.F64_neg(Q), R)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_neg(T)
	r = *(*int32)(unsafe.Add(a, _consts[47]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, A, 16863694)
	a = m.M
	h = z
b:
	m.G0 = b + 48
	return h
f:
	d = Fn973(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4116(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1340(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = E + -1
	e = j
d:
	Fn2196(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, B, 16863953)
	a = m.M
	h = q
	goto b
k:
	g = Fn2371(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4136(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20159388
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = s + 1
	e = g
	goto d
}
func Fn6025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R, S, T float64
	u = m.G0
	b = u - 48
	m.G0 = b
	c = b + 32
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20159388 {
		goto e
	}
	v = Fn2626(m, k, 20159388)
	a = m.M
	if v == 0 {
		goto f
	}
e:
	G = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	*(*int64)(unsafe.Add(a, uint32(c))) = H
a:
	Q = *(*float64)(unsafe.Add(a, uint32(b)+40))
	R = *(*float64)(unsafe.Add(a, uint32(b)+32))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if o == i {
		p = i
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = y
g:
	if p != 0 {
		h = i
		goto b
	}
	q = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = q
	Fn6026(m, b+32, base.F64_neg(Q), R)
	a = m.M
	S = *(*float64)(unsafe.Add(a, uint32(b)+40))
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = S
	T = *(*float64)(unsafe.Add(a, uint32(b)+32))
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = base.F64_neg(T)
	r = *(*int32)(unsafe.Add(a, _consts[47]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, A, 16863694)
	a = m.M
	h = z
b:
	m.G0 = b + 48
	return h
f:
	d = Fn973(m, l1)
	a = m.M
	if d == 0 {
		goto j
	}
	N = *(*float64)(unsafe.Add(a, uint32(d+16)))
	O = *(*float64)(unsafe.Add(a, uint32(d+8)))
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	if n != 0 {
		goto c
	}
	Fn2143(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4116(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1340(m, l1)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*float64)(unsafe.Add(a, uint32(c))) = P
	goto a
i:
	I = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b))) = J
	C = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[14]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[16]))) = E + -1
	e = j
d:
	Fn2196(m, e)
	a = m.M
	K = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e+16))) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e+8))) = L
	t = e
l:
	h = t
	goto b
h:
	B = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, B, 16863953)
	a = m.M
	h = q
	goto b
k:
	g = Fn2371(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4136(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20159388
	s = *(*int32)(unsafe.Add(a, _consts[15]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[15])) = s + 1
	e = g
	goto d
}
func Fn6094(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, c, o, d, k, p, l, q, n, r, f, y, z, A, B, s int32
	var g, C, D, E, F, t, h, G, H, I, J, u, i, K, L, N int32
	var O, v, e, P, w, x, b int32
	j = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = Fn2641(m, j, 20451492, j, l0, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	d = -1
	if o == 0 {
		b = d
		goto a
	}
	k = 0
	p = Fn2641(m, k, 20451512, k, l0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+4))) = p
	if p == 0 {
		b = d
		goto a
	}
	l = 0
	q = Fn2641(m, l, 20451532, l, l0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = q
	if q == 0 {
		b = d
		goto a
	}
	n = 0
	r = Fn2641(m, n, 20451552, n, l0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+12))) = r
	if r == 0 {
		b = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	y = Fn2607(m, f)
	a = m.M
	if y != 0 {
		goto c
	}
	z = Fn2677(m, f)
	a = m.M
	if 0 <= z {
		goto c
	}
	s = -1
g:
	if s < 0 {
		b = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	C = Fn2607(m, g)
	a = m.M
	if C != 0 {
		goto d
	}
	D = Fn2677(m, g)
	a = m.M
	if 0 <= D {
		goto d
	}
	t = -1
h:
	if t < 0 {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(c+8)))
	G = Fn2607(m, h)
	a = m.M
	if G != 0 {
		goto e
	}
	H = Fn2677(m, h)
	a = m.M
	if 0 <= H {
		goto e
	}
	u = -1
i:
	if u < 0 {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+12)))
	K = Fn2607(m, i)
	a = m.M
	if K != 0 {
		goto f
	}
	L = Fn2677(m, i)
	a = m.M
	if 0 <= L {
		goto f
	}
	v = -1
j:
	if v < 0 {
		b = d
		goto a
	}
	e = Fn1647(m, 2048)
	a = m.M
	P = Fn4653(m, l0, 16991011, e)
	a = m.M
	if e == 0 {
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < w {
		goto b
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = x
	if x != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
b:
	b = P >> 31
a:
	return b
c:
	A = Fn2618(m, f)
	a = m.M
	B = Fn4653(m, l0, A, f)
	a = m.M
	s = B
	goto g
d:
	E = Fn2618(m, g)
	a = m.M
	F = Fn4653(m, l0, E, g)
	a = m.M
	t = F
	goto h
e:
	I = Fn2618(m, h)
	a = m.M
	J = Fn4653(m, l0, I, h)
	a = m.M
	u = J
	goto i
f:
	N = Fn2618(m, i)
	a = m.M
	O = Fn4653(m, l0, N, i)
	a = m.M
	v = O
	goto j
}
func Fn6112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, r, s, t, b, e, f, g, h, i, j, k, l, n, o, p int32
	var q, c int32
	_ = s
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if d == 20199196 {
		goto b
	}
	r = Fn2626(m, d, 20199196)
	a = m.M
	if r != 0 {
		goto b
	}
	s = Fn4135(m)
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
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n == 0 {
		goto h
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		c = o
		goto a
	}
h:
	p = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if p == 0 {
		goto i
	}
	q = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, p, l2)
	a = m.M
	if q != 0 {
		c = q
		goto a
	}
i:
	c = 0
a:
	return c
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = t
	goto c
}
func Fn6265(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, o, b, e, p, f, c, g, h, q, r, s, i, d, j int32
	var k int32
	l = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if l == 0 {
	} else {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[114]))
		if o == n {
		} else {
			b = 20455088
			e = 0
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l0+52)))
				f = p + e
				c = *(*int32)(unsafe.Add(a, uint32(f)))
				if c == 0 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(f))) = 0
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
				q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				r = *(*int32)(unsafe.Add(a, uint32(b+-28)))
				m.T0[r].(func(*base.Module, int32, int32))(m, q, 0)
				a = m.M
				s = *(*int32)(unsafe.Add(a, uint32(b)))
				if s != 0 {
					b = b + 32
					e = e + 4
					continue
				}
				break
				break
			}
		}
	}
	i = l0 + 48
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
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
	return 0
}
func Fn6335(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, j, k, l, n, e, o, p, q, r, f, s, t, u, b int32
	var v, d, w, x, y, F, z, g, A, G, h, B, C, D, H, E int32
	i = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(i)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(i))) = 0
		j = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < j {
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = k
			if k != 0 {
			} else {
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	l = l0 + 12
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if n == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		e = n & -2
		o = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = p
			if p != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	q = l0 + 16
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	if r == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		f = r & -2
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = t
			if t != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	u = l0 + 20
	b = *(*int32)(unsafe.Add(a, uint32(u)))
	if b == 0 {
	} else {
		v = 0
		*(*int32)(unsafe.Add(a, uint32(u))) = v
		if b == v {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(b)))
			if d == 0 {
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < w {
				} else {
					x = w + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = x
					if x != 0 {
					} else {
						Fn2143(m, d)
						a = m.M
					}
				}
			}
			y = b + 4
			F = *(*int32)(unsafe.Add(a, uint32(y)))
			if F < 1 {
			} else {
				z = 0
				g = z
				A = z
				for {
					G = *(*int32)(unsafe.Add(a, uint32(b+12)))
					h = *(*int32)(unsafe.Add(a, uint32(G+g)))
					B = *(*int32)(unsafe.Add(a, uint32(h)))
					if 1073741823 < B {
					} else {
						C = B + -1
						*(*int32)(unsafe.Add(a, uint32(h))) = C
						if C != 0 {
						} else {
							Fn2143(m, h)
							a = m.M
						}
					}
					D = A + 1
					H = *(*int32)(unsafe.Add(a, uint32(y)))
					if D < H {
						g = g + 4
						A = D
						continue
					}
					break
					break
				}
			}
			E = *(*int32)(unsafe.Add(a, uint32(b+12)))
			if E == b+16 {
			} else {
				Fn2364(m, E)
				a = m.M
			}
			Fn2364(m, b)
			a = m.M
		}
	}
	return 0
}
func Fn6361(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var H, c, I, l, e, r, n, s, J, K, t, L, g, N, u, v int32
	var O, P, Q, R, S, o, w, x, y, T, b, h, z, U, V, W int32
	var A, X, f, Y, B, p, i, Z, C, aa, D, q, j, ab, E, k int32
	var ac, F, d, G int32
	_ = R
	H = m.G0
	c = H - 32
	m.G0 = c
	if l4 == 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	l = I + l3
b:
	e = 0
	r = Fn4243(m, l2, l3, e, l4, 20459848, 1, 2, e, e, c+24)
	a = m.M
	if r == e {
		G = e
		goto f
	}
	n = r
	s = l
g:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if s == 1 {
		t = 20199788
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(n+4)))
	t = K
h:
	L = m.G0
	g = L - 16
	m.G0 = g
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if N&2 != 0 {
		goto i
	}
	v = 16918435
j:
	O = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = O
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[6]))
	R = Fn4102(m, Q, v, g)
	a = m.M
	o = P
k:
	m.G0 = g + 16
	w = *(*int32)(unsafe.Add(a, uint32(o+44)))
	x = *(*int32)(unsafe.Add(a, uint32(o+8)))
	y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	T = m.G0
	b = T - 16
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	if x == y {
		goto l
	}
	if w != 0 {
		goto m
	}
l:
	z = *(*int32)(unsafe.Add(a, uint32(h+88)))
	if z == 0 {
		goto n
	}
	U = *(*int32)(unsafe.Add(a, uint32(z+4)))
	if U != 0 {
		d = 0
		goto a
	}
n:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4114(m, h, W, 16921545)
	a = m.M
	d = V
a:
	m.G0 = b + 16
	G = d
f:
	m.G0 = c + 32
	return G
e:
	if l2 == 0 {
		l = l3
		goto b
	}
	if 2 <= uint32(l3+-1) {
		l = l3
		goto b
	}
	n = l2
	s = l3
	goto g
o:
	S = *(*int32)(unsafe.Add(a, uint32(u+12)))
	o = S
	goto k
i:
	u = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if u != 0 {
		goto o
	}
	v = 16924610
	goto j
m:
	A = 1
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = x | A
	X = Fn2178(m, h, b+12, w, b+8)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < X {
		goto p
	}
	if f&1 != 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	B = Y + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	p = 0
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if i&1 != 0 {
		d = p
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)))
	C = Z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		d = p
		goto a
	}
	Fn2143(m, i)
	a = m.M
	d = p
	goto a
p:
	aa = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	D = -2
	q = Fn874(m, h, aa&D, f&D, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j&1 != 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)))
	E = ab + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = E
	if E != 0 {
		goto d
	}
	Fn2143(m, j)
	a = m.M
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if k&1 != 0 {
		d = q
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	F = ac + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		d = q
		goto a
	}
	Fn2143(m, k)
	a = m.M
	d = q
	goto a
}
func Fn6676(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var H, f, b, o, p, q, c, g, r, s, d, h, i, t, u, v int32
	var j, w, I, x, k, l, y, z, n, A, B, C, D, E, J, K int32
	var F, G, e int32
	H = m.G0
	f = H - 16
	m.G0 = f
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		q = l1
		goto f
	}
c:
	b = 0
	o = 1
	p = Fn4243(m, l1, l2, b, l3, 20465796, o, o, b, b, f+12)
	a = m.M
	if p == b {
		e = b
		goto a
	}
	q = p
f:
	c = *(*int32)(unsafe.Add(a, uint32(q)))
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	r = 12
	s = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	d = *(*int32)(unsafe.Add(a, uint32(s+r)))
	if g == d {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto h
	}
	i = g
i:
	if i != d {
		goto j
	}
	l = 1
d:
	if l == 0 {
		goto k
	}
g:
	y = 20199788
	z = c + 80
	n = *(*int32)(unsafe.Add(a, uint32(z)))
	if n == 0 {
		e = y
		goto a
	}
	A = c + 84
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = n
	*(*int32)(unsafe.Add(a, uint32(n+4))) = B
	C = 0
	*(*int32)(unsafe.Add(a, uint32(z))) = C
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	e = y
a:
	m.G0 = f + 16
	return e
k:
	D = *(*int32)(unsafe.Add(a, uint32(s+28)))
	E = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if E == 20214736 {
		goto e
	}
	J = Fn2626(m, E, 20214736)
	a = m.M
	if J != 0 {
		goto e
	}
	Fn4146(m, 16961785, 3086)
	a = m.M
	F = -1
l:
	if F < 0 {
		goto m
	}
	G = 20199788
n:
	e = G
	goto a
b:
	l = k
	goto d
h:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if v < 1 {
		k = u
		goto b
	}
	j = h + 16
	w = v
o:
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	if I == d {
		goto p
	}
	x = w + -1
	if x == 0 {
		k = u
		goto b
	}
	j = j + 4
	w = x
	goto o
q:
	k = base.B2i32(d == 20218840)
	goto b
j:
	t = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if t != 0 {
		i = t
		goto i
	}
	goto q
p:
	l = 1
	goto d
e:
	K = Fn2467(m, D, c)
	a = m.M
	F = K
	goto l
m:
	G = 0
	goto n
}
func Fn6788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var w, b, x, e, g, c, n, o, p, h, y, q, i, z, A, f int32
	var r, s, t, d, j, u, B, C, D, E, F, G, k, v, l int32
	_, _ = z, A
	w = m.G0
	b = w - 16
	m.G0 = b
	if l3 == 0 {
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	g = x
b:
	c = 0
	n = Fn4243(m, l1, l2, c, l3, 20469056, c, 1, c, c, b+8)
	a = m.M
	if n == c {
		l = c
		goto c
	}
	o = n
	p = g
h:
	h = 0
	if l2 == h-p {
		q = h
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	q = y
i:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = q
	i = Fn6783(m, b+12)
	a = m.M
	if i < 0 {
		l = h
		goto c
	}
	z = Fn5241(m, i, 17057825, 57)
	a = m.M
	A = Fn5241(m, i, 17057390, 38)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if f == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
a:
	t = 0
	d = *(*int32)(unsafe.Add(a, _consts[3]))
	j = d + 12
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if u&16 == t {
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = B & -17
	Fn4218(m, d)
	a = m.M
j:
	if u&8 == 0 {
		goto d
	}
	C = Fn4281(m, d)
	a = m.M
	if 0 <= C {
		goto d
	}
	k = -1
e:
	if k != 0 {
		goto k
	}
	v = 20199788
l:
	l = v
c:
	m.G0 = b + 16
	return l
g:
	e = 0
	if l1 == e {
		g = e
		goto b
	}
	if uint32(l2) < 2 {
		o = l1
		p = e
		goto h
	}
	g = e
	goto b
d:
	D = *(*int32)(unsafe.Add(a, uint32(d+8)))
	E = Fn4828(m)
	a = m.M
	if E == 0 {
		goto f
	}
	F = Fn4808(m)
	a = m.M
	if D != F {
		goto f
	}
	G = Fn6923(m, d)
	a = m.M
	if !(0 <= G) {
		k = -1
		goto e
	}
f:
	k = 0
	goto e
k:
	v = t
	goto l
}
func Fn6794(m *base.Module, l0 int32) {
	a := m.M
	var f, b, g, h, i, j, c, k, l, n, d, o, p, q, r, s int32
	var t, e int32
	_, _, _ = h, n, o
	f = *(*int32)(unsafe.Add(a, _consts[115]))
	b = f + l0<<5
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g == 0 {
		goto a
	}
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[47]))
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = *(*int32)(unsafe.Add(a, uint32(b+28)))
	l = *(*int32)(unsafe.Add(a, _consts[116]))
	if l != 0 {
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = 1
	d = *(*int32)(unsafe.Add(a, _consts[87]))
	switch j + -1 {
	case 0:
		goto d
	case 1:
		goto b
	default:
	}
e:
	if d != 0 {
		Fn5145(m, c, d, 1)
		a = m.M
	}
f:
	s = 0
	*(*int32)(unsafe.Add(a, _consts[116])) = s
c:
	t = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if t == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[47])) = i
	m.T0[e].(func(*base.Module, int32))(m, l0)
	a = m.M
a:
	return
b:
	p = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = p
	q = Fn12335(m, c, 17057510, 52)
	a = m.M
	if -1 < q {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, _consts[47]))
	if r == 27 {
		goto b
	}
g:
	goto e
d:
	o = Fn5146(m, c, 0, d, k)
	a = m.M
	goto f
}
func Fn6812(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, f, Q, R, q, d, l, S, r, s, g, t, u, h, v, w int32
	var x, b, y, T, U, z, A, c, i, V, B, C, D, E, F, W int32
	var n, o, G, X, j, H, I, k, J, K, p, L, N, O, Y, Z int32
	var aa, ab, e int32
	P = m.G0
	f = P - 16
	m.G0 = f
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q != 20151944 {
		goto j
	}
	R = 0
	q = *(*int32)(unsafe.Add(a, _consts[117]))
	d = Fn3051(m, 16861885)
	a = m.M
	if d != 0 {
		goto k
	}
	x = -1
l:
	if x != 0 {
		e = R
		goto a
	}
j:
	b = Fn506(m, l0)
	a = m.M
	if b != 0 {
		goto m
	}
	e = 0
a:
	m.G0 = f + 16
	return e
k:
	l = 0
	S = *(*int32)(unsafe.Add(a, _consts[117]))
	if q != 0 {
		goto n
	}
	r = S
o:
	s = 0
	g = Fn3415(m, d, r, 1, s, s)
	a = m.M
	if g != 0 {
		goto p
	}
	h = -1
b:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < v {
		goto f
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	if w != 0 {
		goto f
	}
	Fn2143(m, d)
	a = m.M
f:
	x = h
	goto l
p:
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		h = l
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		h = l
		goto b
	}
	Fn2143(m, g)
	a = m.M
	h = l
	goto b
n:
	r = q
	goto o
m:
	y = f + 12
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if b != 0 {
		goto q
	}
	Fn4146(m, 16961948, 604)
	a = m.M
	p = -1
g:
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto h
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto h
	}
	Fn2143(m, b)
	a = m.M
h:
	O = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if O < 1 {
		goto r
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, Z, 16892146)
	a = m.M
	e = Y
	goto a
q:
	T = *(*int32)(unsafe.Add(a, uint32(b+4)))
	U = *(*int32)(unsafe.Add(a, uint32(T+84)))
	z = U & 16777216
	if z != 0 {
		c = b
		goto i
	}
	A = Fn506(m, b)
	a = m.M
	if A != 0 {
		c = A
		goto i
	}
	p = -1
	goto g
i:
	i = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(i) {
		goto s
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+12)))
	k = V * (1 - i&3)
c:
	if z != 0 {
		goto d
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < J {
		goto d
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = K
	if K != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
d:
	p = k
	goto g
s:
	B = 3
	C = int32(uint32(i) >> (uint(B) % 32))
	D = i & B
	E = 1 - D
	F = C<<2 + c
	W = *(*int32)(unsafe.Add(a, uint32(F+8)))
	n = W
	o = F + 4
	G = C + -1
t:
	if 4 <= uint32(n) {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	j = X | n<<30
	H = G + -1
	if 0 < H {
		n = j
		o = o + -4
		G = H
		goto t
	}
	if j < 0 {
		goto u
	}
	k = j * E
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(y))) = E
	k = -1
	goto c
u:
	if uint32(D) < 2 {
		goto e
	}
	I = -2147483648
	if j == I {
		k = I
		goto c
	}
	goto e
r:
	if !(-1 < O) {
		aa = 0
		ab = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, ab, 16892327)
		a = m.M
		e = aa
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = p
	e = 1
	goto a
}
func Fn6843(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, e, b, j, k, l, v, w, d, x, y, z, f, g, n, o int32
	var p, A, q, B, r, h, s, t, i, C, D, c int32
	_ = D
	u = m.G0
	e = u - 16
	m.G0 = e
	if l1 == 0 {
		goto b
	}
	if l2 != 1 {
		goto b
	}
	if l3 == 0 {
		l = l1
		goto d
	}
b:
	b = 0
	j = 1
	k = Fn4243(m, l1, l2, b, l3, 20471908, j, j, b, b, e+12)
	a = m.M
	if k == b {
		c = b
		goto a
	}
	l = k
d:
	v = *(*int32)(unsafe.Add(a, uint32(l)))
	w = m.G0
	d = w - 16
	m.G0 = d
	x = Fn1652(m, v, d+12)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if y == 0 {
		f = x
		goto e
	}
	z = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, z, 16791302)
	a = m.M
	f = -1
e:
	m.G0 = d + 16
	if f == -1 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4763(m, g)
	a = m.M
	Fn12439(m)
	a = m.M
	n = Fn12343(m, f)
	a = m.M
	if n != 0 {
		goto g
	}
	o = 0
h:
	if g != 0 {
		goto i
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = e + 16
	return c
c:
	i = 0
	C = *(*int32)(unsafe.Add(a, _consts[118]))
	D = Fn4138(m, C, i, i)
	a = m.M
	c = i
	goto a
f:
	p = 0
	A = *(*int32)(unsafe.Add(a, _consts[3]))
	q = *(*int32)(unsafe.Add(a, uint32(A+88)))
	if q == p {
		r = p
		goto j
	}
	B = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = B
j:
	if r == 0 {
		goto k
	}
	c = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, _consts[47])) = n
	o = -1
	goto h
l:
	if o < 0 {
		goto c
	}
	c = 20199788
	goto a
i:
	Fn4780(m, g)
	a = m.M
	goto l
k:
	h = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4763(m, h)
	a = m.M
	Fn12439(m)
	a = m.M
	s = Fn12343(m, -1)
	a = m.M
	if s != 0 {
		goto m
	}
	t = 0
n:
	if h != 0 {
		goto o
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[47])) = s
	t = -1
	goto n
p:
	if t <= -1 {
		goto c
	}
	c = 20199788
	goto a
o:
	Fn4780(m, h)
	a = m.M
	goto p
}
func Fn6867(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, c, L, N, j, x, y, z, O, P, A, b, Q, R, S, B int32
	var T, n, C, D, o, U, d, E, V, k, F, W, p, X, e, Y int32
	var q, Z, aa, f, ab, ac, ad, l, G, ae, r, af, H, s, ag, g int32
	var ah, ai, aj, ak, I, al, am, an, ao, ap, aq, t, u, v, ar, h int32
	var as, at, au, av, J, aw, ax, ay, az, aA, aB, w, i int32
	_ = aa
	K = m.G0
	c = K - 272
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(L+87))))
	if N&16 == 0 {
		goto k
	}
	j = Fn2165(m, l0, 16845568)
	a = m.M
	if j != 0 {
		goto l
	}
	o = 0
c:
	if o != 0 {
		goto m
	}
	i = 0
a:
	m.G0 = c + 272
	return i
m:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = U
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	E = 16
	V = m.G0
	k = V - E
	m.G0 = k
	if d != 0 {
		goto n
	}
	p = 16889744
d:
	*(*int32)(unsafe.Add(a, uint32(k))) = p
	X = Fn12656(m, c+E, 255, 16860554, k)
	a = m.M
	e = X + 1
o:
	m.G0 = k + 16
	if e != 0 {
		goto p
	}
	Y = *(*int32)(unsafe.Add(a, _consts[47]))
	if Y != 0 {
		goto q
	}
	i = 20199788
	goto a
b:
	Q = Fn558(m, b)
	a = m.M
	if Q != 0 {
		goto r
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, S, 16811188)
	a = m.M
	n = R
e:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto f
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	o = n
	goto c
k:
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < A {
		b = l1
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A + 1
	b = l1
	goto b
l:
	x = Fn503(m, j, l1)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto g
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = z
	if z != 0 {
		goto g
	}
	Fn2143(m, j)
	a = m.M
g:
	if x != 0 {
		b = x
		goto b
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, P, 16923263)
	a = m.M
	o = O
	goto c
r:
	B = Fn1654(m, b)
	a = m.M
	if B != -1 {
		goto s
	}
	T = Fn4116(m)
	a = m.M
	if T != 0 {
		n = 0
		goto e
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = B
	n = 1
	goto e
p:
	if uint32(e) < 255 {
		goto t
	}
	f = Fn2361(m, e)
	a = m.M
	if f != 0 {
		goto u
	}
	ab = *(*int32)(unsafe.Add(a, _consts[3]))
	ac = Fn1131(m, ab)
	a = m.M
	i = ac
	goto a
n:
	F = 17064835
	if d&-5 == 1 {
		p = F
		goto d
	}
	if 4294967259 < uint32(d+-1152) {
		p = F
		goto d
	}
	W = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = 28
	e = W
	goto o
q:
	q = 0
	Z = *(*int32)(unsafe.Add(a, _consts[118]))
	aa = Fn4138(m, Z, q, q)
	a = m.M
	i = q
	goto a
t:
	u = c + 16
	v = e + -1
	ar = 0
	h = *(*int32)(unsafe.Add(a, _consts[1]))
	as = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[119])))
	if as == ar {
		goto v
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[120])))
	au = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
	av = Fn3049(m, u, v, at, au, 0)
	a = m.M
	w = av
h:
	i = w
	goto a
u:
	ad = m.G0
	l = ad - 16
	m.G0 = l
	if d != 0 {
		goto w
	}
	r = 16889744
i:
	*(*int32)(unsafe.Add(a, uint32(l))) = r
	af = Fn12656(m, f, e, 16860554, l)
	a = m.M
	H = af + 1
x:
	m.G0 = l + 16
	s = H + -1
	ag = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	ah = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[119])))
	if ah == ag {
		goto y
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[120])))
	aj = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	ak = Fn3049(m, f, s, ai, aj, 0)
	a = m.M
	t = ak
j:
	Fn2364(m, f)
	a = m.M
	i = t
	goto a
w:
	G = 17064835
	if d&-5 == 1 {
		r = G
		goto i
	}
	if 4294967259 < uint32(d+-1152) {
		r = G
		goto i
	}
	ae = 0
	*(*int32)(unsafe.Add(a, _consts[47])) = 28
	H = ae
	goto x
y:
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	if I != 0 {
		al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
		am = Fn3078(m, f, s, I, al)
		a = m.M
		t = am
		goto j
	}
	an = Fn4788(m, g)
	a = m.M
	ao = *(*int32)(unsafe.Add(a, uint32(an+76)))
	ap = Fn3093(m, ao)
	a = m.M
	aq = Fn3104(m, f, s, ap, 0)
	a = m.M
	t = aq
	goto j
v:
	J = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[122])))
	if J != 0 {
		aw = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[121])))
		ax = Fn3078(m, u, v, J, aw)
		a = m.M
		w = ax
		goto h
	}
	ay = Fn4788(m, h)
	a = m.M
	az = *(*int32)(unsafe.Add(a, uint32(ay+76)))
	aA = Fn3093(m, az)
	a = m.M
	aB = Fn3104(m, u, v, aA, 0)
	a = m.M
	w = aB
	goto h
}
func Fn6954(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, g, n, h, o, d, i, c, j, k, e int32
	f = 0
	l = *(*int32)(unsafe.Add(a, _consts[123]))
	b = m.T0[l].(func(*base.Module, int32, int32) int32)(m, 20476112, f)
	a = m.M
	if b == f {
		e = f
	} else {
		g = 0
		*(*int32)(unsafe.Add(a, uint32(b+20))) = g
		*(*int32)(unsafe.Add(a, uint32(b+16))) = l1
		*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
		*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
		n = *(*int32)(unsafe.Add(a, _consts[124]))
		if b != n {
			h = 0
			o = *(*int32)(unsafe.Add(a, _consts[125]))
			d = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 20479968, h)
			a = m.M
			if d == h {
				c = g
			} else {
				i = *(*int32)(unsafe.Add(a, uint32(b)))
				if 1073741823 < i {
				} else {
					*(*int32)(unsafe.Add(a, uint32(b))) = i + 1
				}
				*(*int32)(unsafe.Add(a, uint32(d+12))) = 0
				*(*int32)(unsafe.Add(a, uint32(d+8))) = b
				c = d
			}
		} else {
			c = 20475452
		}
		j = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < j {
			e = c
		} else {
			k = j + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = k
			if k != 0 {
				e = c
			} else {
				Fn2143(m, b)
				a = m.M
				e = c
			}
		}
	}
	return e
}
func Fn6975(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, d, e, j, k, l, f, n, A, o, g, h, p, B, C int32
	var q, r, D, E, s, t, F, G, b, u, v, w, x, y, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if c == 20476112 {
		goto d
	}
	i = 20476112
	d = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if d != 0 {
		goto e
	}
	e = c
f:
	if e != i {
		goto g
	}
	h = 1
b:
	if h == 0 {
		return 20200580
	}
d:
	p = 12
	B = *(*int32)(unsafe.Add(a, uint32(l0+p)))
	C = *(*int32)(unsafe.Add(a, uint32(l1+p)))
	q = B - C
	if q != 0 {
		b = q
		goto c
	}
	r = 16
	D = *(*int32)(unsafe.Add(a, uint32(l0+r)))
	E = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	s = D - E
	if s != 0 {
		b = s
		goto c
	}
	t = 20
	F = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	G = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	b = F - G
c:
	switch l2 {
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
	}
	if b < 0 {
		goto m
	}
	w = 20151784
n:
	return w
a:
	h = g
	goto b
e:
	k = 0
	l = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if l < 1 {
		g = k
		goto a
	}
	f = d + 16
	n = l
o:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if A == i {
		goto p
	}
	o = n + -1
	if o == 0 {
		g = k
		goto a
	}
	f = f + 4
	n = o
	goto o
q:
	g = 0
	goto a
g:
	j = *(*int32)(unsafe.Add(a, uint32(e+128)))
	if j != 0 {
		e = j
		goto f
	}
	goto q
p:
	h = 1
	goto b
l:
	if -1 < b {
		goto r
	}
	z = 20151784
s:
	return z
h:
	if b < 1 {
		goto t
	}
	y = 20151784
u:
	return y
k:
	if 0 < b {
		goto v
	}
	x = 20151784
w:
	return x
j:
	if b != 0 {
		goto x
	}
	v = 20151784
y:
	return v
i:
	if b != 0 {
		goto z
	}
	u = 20151768
A:
	return u
z:
	u = 20151784
	goto A
x:
	v = 20151768
	goto y
m:
	w = 20151768
	goto n
v:
	x = 20151768
	goto w
t:
	y = 20151768
	goto u
r:
	z = 20151768
	goto s
}
func Fn6988(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, d, j, k, l, g, h, n, f, o, b, e int32
	_ = l
	i = m.G0
	c = i - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if uint32(d+999999999) < 1999999999 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 999999999
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[12]))
	l = Fn4102(m, k, 16959679, c)
	a = m.M
	e = j
a:
	m.G0 = c + 16
	return e
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	h = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g|d|h != 0 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, _consts[126]))
	if n == 20476112 {
		e = 20476420
		goto a
	}
c:
	f = 0
	o = *(*int32)(unsafe.Add(a, _consts[123]))
	b = m.T0[o].(func(*base.Module, int32, int32) int32)(m, 20476112, f)
	a = m.M
	if b == f {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	*(*int32)(unsafe.Add(a, uint32(b+16))) = g
	*(*int32)(unsafe.Add(a, uint32(b+12))) = d
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
	e = b
	goto a
}
func Fn7021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var c, o, b, e, f, g, h, i, j, k, l, n, d int32
	c = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[o].(func(*base.Module, int32, int32) int32)(m, l0, 3)
	a = m.M
	if b == c {
		d = c
		goto a
	}
	e = Fn1647(m, l1)
	a = m.M
	if e != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < f {
		d = c
		goto a
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	if g != 0 {
		d = c
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return d
b:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	h = Fn1647(m, l2)
	a = m.M
	if h != 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < i {
		d = c
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	if j != 0 {
		d = c
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
c:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = h
	k = Fn1647(m, l3)
	a = m.M
	if k != 0 {
		goto d
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		d = c
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		d = c
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
d:
	*(*int32)(unsafe.Add(a, uint32(b+24))) = k
	d = b
	goto a
}
func Fn7028(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var p, b, q, r, K, L, N, s, O, P, g, h, t, Q, R, u int32
	var v, w, x, y, z, c, A, B, i, C, D, d, E, F, G, j int32
	var e, H, S, k, l, n, T, I, U, V, o, J, f int32
	if !(4294957297 <= uint32(l0+-10000)) {
		return -4
	}
	p = -53
	if uint32(p) < uint32(l1+p) {
		goto a
	}
	if l1 == 53 {
		goto e
	}
	return -2
b:
	return f
a:
	if 4294967289 <= uint32(l2+-8) {
		goto f
	}
	return -3
e:
	b = -2
	q = l0 + -1
	r = q & 65535
	K = base.I32_div_u_s(r, int32(100))
	L = base.I32_div_u_s(r, int32(400))
	N = base.I32_rem_s(l0*365+int32(uint32(q)>>2)-K+L+-358, int32(7))
	switch N + b {
	case 0:
	case 1:
		goto a
	default:
		f = b
		goto b
	}
	if l0&3 != 0 {
		f = b
		goto b
	}
	s = l0 & 65535
	O = base.I32_rem_u_s(s, int32(400))
	P = base.I32_rem_u_s(s, int32(100))
	if P != 0 {
		goto a
	}
	if O != 0 {
		f = b
		goto b
	}
	goto a
f:
	g = 7
	h = l0 + -1
	t = h & 65535
	Q = base.I32_div_u_s(t, int32(100))
	R = base.I32_div_u_s(t, int32(400))
	u = int32(uint32(h)>>2) + h*365 - Q + R
	v = base.I32_rem_s(u+g, g)
	if 3 < v {
		goto g
	}
	w = 1
h:
	x = l1*g + l2 + (u - v + w) + -9
	y = 146097
	z = base.I32_div_s(x, y)
	c = x - z*y
	A = 36524
	B = base.I32_div_s(c, A)
	i = c - B*A
	C = 1461
	D = base.I32_div_s(i, C)
	d = i - D*C
	E = base.I32_div_s(base.I32_extend16_s(d), int32(365))
	F = base.I32_extend16_s(E) + (D<<2 + (B*100 + z*400))
	*(*int32)(unsafe.Add(a, uint32(l3))) = F + 1
	if d == 1460 {
		goto i
	}
	if c != 146096 {
		goto j
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l3))) = F + 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 12
	*(*int32)(unsafe.Add(a, uint32(l5))) = 31
k:
	f = 0
	goto b
g:
	w = 8
	goto h
j:
	G = 365
	j = base.I32_extend16_s(d - E*G)
	e = (j + 50) >> 5
	*(*int32)(unsafe.Add(a, uint32(l4))) = e
	H = 2
	S = *(*int32)(unsafe.Add(a, uint32(e<<(uint(H)%32))+uint32(_consts[127])))
	k = S + base.B2i32(H < e)&base.B2i32(uint32(d+-1095) < uint32(G))&(base.B2i32(i < 35064)|base.B2i32(uint32(c+-109572) < 36524))
	if k <= j {
		J = k
		goto l
	}
	l = e + -1
	*(*int32)(unsafe.Add(a, uint32(l4))) = l
	if l != 2 {
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n&3 != 0 {
		goto c
	}
	T = base.I32_rem_u_s(n, int32(400))
	I = 29
	U = base.I32_rem_u_s(n, int32(100))
	if U != 0 {
		o = I
		goto d
	}
	if T == 0 {
		o = I
		goto d
	}
c:
	V = *(*int32)(unsafe.Add(a, uint32(l<<2)+uint32(_consts[128])))
	o = V
d:
	J = k - o
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = j - J + 1
	goto k
}
func Fn7127(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, n, h, o, i, b, p, q, d, C, D, e, E, F, G, j int32
	var r, H, s, I, t, J, K, f, L, N, O, k, u, P, v, Q int32
	var w, R, S, g, T, U, V, l, x, W, y, X, z, A, Y, c int32
	B = m.G0
	n = 16
	h = B - n
	m.G0 = h
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	i = l1 + n
	if i == 0 {
		goto b
	}
	if l2 != 0 {
		goto b
	}
	if o == 3 {
		d = i
		goto e
	}
b:
	b = 0
	p = 3
	q = Fn4243(m, i, o, l2, b, 20480548, p, p, b, b, h+4)
	a = m.M
	if q == b {
		c = b
		goto a
	}
	d = q
e:
	C = *(*int32)(unsafe.Add(a, uint32(d)))
	D = m.G0
	e = D - 16
	m.G0 = e
	E = Fn1652(m, C, e+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if F == 0 {
		j = E
		goto f
	}
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, G, 16791302)
	a = m.M
	j = -1
f:
	m.G0 = e + 16
	if j != -1 {
		goto c
	}
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	s = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if s == r {
		t = r
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = I
g:
	if t == 0 {
		goto c
	}
	c = 0
a:
	m.G0 = h + 16
	return c
c:
	J = *(*int32)(unsafe.Add(a, uint32(d+4)))
	K = m.G0
	f = K - 16
	m.G0 = f
	L = Fn1652(m, J, f+12)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if N == 0 {
		k = L
		goto h
	}
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, O, 16791302)
	a = m.M
	k = -1
h:
	m.G0 = f + 16
	if k != -1 {
		goto i
	}
	u = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	v = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if v == u {
		w = u
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = Q
j:
	if w != 0 {
		c = 0
		goto a
	}
i:
	R = *(*int32)(unsafe.Add(a, uint32(d+8)))
	S = m.G0
	g = S - 16
	m.G0 = g
	T = Fn1652(m, R, g+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if U == 0 {
		l = T
		goto k
	}
	V = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, V, 16791302)
	a = m.M
	l = -1
k:
	m.G0 = g + 16
	if l != -1 {
		A = l
		goto d
	}
	x = 0
	W = *(*int32)(unsafe.Add(a, _consts[3]))
	y = *(*int32)(unsafe.Add(a, uint32(W+88)))
	if y == x {
		z = x
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(y+4)))
	z = X
l:
	if z == 0 {
		A = -1
		goto d
	}
	c = 0
	goto a
d:
	Y = Fn7021(m, l0, j, k, A)
	a = m.M
	c = Y
	goto a
}
func Fn7193(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, e, f, g, n, o, h, i, j, k, c, d int32
	_ = o
	l = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[l].(func(*base.Module, int32, int32) int32)(m, l0, 0)
	a = m.M
	if b == 0 {
		return 0
	}
	e = b + 36
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f != 0 {
		goto b
	}
	g = Fn2361(m, 264)
	a = m.M
	if g != 0 {
		c = g
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	o = Fn1131(m, n)
	a = m.M
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j <= 1073741823 {
		goto d
	}
	return 0
a:
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+104))) = d
	*(*int32)(unsafe.Add(a, uint32(b+36))) = d
	*(*int64)(unsafe.Add(a, uint32(b+28))) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 133143986208
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
	*(*int32)(unsafe.Add(a, uint32(b+12))) = c
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	return b
b:
	h = f + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	i = *(*int32)(unsafe.Add(a, uint32(b+h<<2+40)))
	if i != 0 {
		c = i
		goto a
	}
	goto c
d:
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		return 0
	}
	Fn2143(m, b)
	a = m.M
	return 0
}
func Fn7202(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, g, h, t, u, v, i, c, d, b, j, k, l, n, w, x int32
	var o, y, p, q, r, s, e int32
	f = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g+-1 < f {
		e = f
		goto a
	}
	h = l0 + 28
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	u = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	v = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	i = g
	c = u
	d = v
d:
	b = *(*int32)(unsafe.Add(a, uint32(c+d<<2+4)))
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = j + 1
e:
	k = Fn2161(m, b, l1, 2)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	if k != 0 {
		e = k
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == w {
		goto f
	}
	x = *(*int32)(unsafe.Add(a, _consts[106]))
	Fn4115(m, x, 16886624)
	a = m.M
	return -1
a:
	return e
c:
	e = r
	goto a
f:
	o = d + 1
	if o != 64 {
		p = c
		q = o
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(c+260)))
	p = y
	q = 0
g:
	r = 0
	s = i + -1
	if r < s {
		i = s
		c = p
		d = q
		goto d
	}
	goto c
	goto c
}
func Fn7206(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, f, g, c, h, i, j, k, C, l, D, n, e, E, F, o int32
	var G, p, H, q, I, r, d, s, t, u, v, w, x, y, z, A int32
	var b int32
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	f = *(*int32)(unsafe.Add(a, uint32(B+112)))
	g = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if g == 0 {
		goto e
	}
	c = g
f:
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
	j = m.T0[f].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if j != 0 {
		c = j
		goto f
	}
e:
	k = 0
	C = *(*int32)(unsafe.Add(a, _consts[3]))
	l = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if l == k {
		n = k
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = D
g:
	if n == 0 {
		goto a
	}
	e = 0
	E = *(*int32)(unsafe.Add(a, _consts[129]))
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	o = *(*int32)(unsafe.Add(a, uint32(F+88)))
	if o == e {
		p = e
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(o+4)))
	p = G
h:
	H = Fn4117(m, p, E)
	a = m.M
	if H == 0 {
		goto i
	}
	q = 0
	I = *(*int32)(unsafe.Add(a, _consts[3]))
	r = I + 88
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	if d == q {
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
a:
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u {
		b = 20199788
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	w = 20199788
	if v == 0 {
		A = w
		goto d
	}
	b = w
b:
	return b
d:
	Fn2143(m, l0)
	a = m.M
	b = A
	goto b
i:
	x = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < x {
		b = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	z = 0
	if y != 0 {
		b = z
		goto b
	}
	A = z
	goto d
}
func Fn7222(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, o, p, c, g, h, i, j, k, q, b, l, r, n, d int32
	e = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, p, 16910473)
		a = m.M
		return o
	}
	c = -1
	g = f + c
	*(*int32)(unsafe.Add(a, uint32(e))) = g
	h = l0 + 24
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	j = i + c
	*(*int32)(unsafe.Add(a, uint32(h))) = j
	k = l0 + 28
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q + 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	l = *(*int32)(unsafe.Add(a, uint32(b+i<<2+4)))
	if c < j {
		goto a
	}
	if g == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	n = l0 + 36
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if 15 < d {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0+d<<2+40))) = b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = 63
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = r
	return l
a:
	return l
b:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 133143986208
	goto a
c:
	Fn2364(m, b)
	a = m.M
	goto d
}
func Fn7223(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, o, p, f, g, h, i, j, k, q, b, l, r, n, c int32
	d = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == 0 {
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[9]))
		Fn4115(m, p, 16910473)
		a = m.M
		return o
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = f
	g = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	i = 1
	j = h + i
	*(*int32)(unsafe.Add(a, uint32(g))) = j
	k = l0 + 28
	q = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = q + i
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, uint32(b+h<<2+4)))
	if j != 64 {
		goto a
	}
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+260)))
	n = l0 + 36
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if 15 < c {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = c + 1
	*(*int32)(unsafe.Add(a, uint32(l0+c<<2+40))) = b
d:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = r
	return l
a:
	return l
b:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 133143986208
	goto a
c:
	Fn2364(m, b)
	a = m.M
	goto d
}
func Fn7259(m *base.Module, l0 int32, l1 int32) int64 {
	a := m.M
	var aa, l, b, ab, g, ac, ad, y, z, d, A, ae, B, t, af, C int32
	var D, E, F, ag, G, ah, f, u, e, ai, H, v, w, aj, n, ak int32
	var I, al, h, J, K, i, o, L, N, O, x, P, am, an, Q, R int32
	var ao, j, ap, aq, ar, as, at, c, p, S, au, T, q, U, V, av int32
	var aw, ax, ay, W, X int32
	var az, Y, r, Z, k, s int64
	_ = ay
	aa = m.G0
	l = aa - 16
	m.G0 = l
	b = Fn506(m, l0)
	a = m.M
	if b != 0 {
		goto l
	}
	s = -1
c:
	m.G0 = l + 16
	return s
l:
	ab = m.G0
	g = ab - 16
	m.G0 = g
	if b != 0 {
		goto m
	}
	Fn4146(m, 16961948, 1591)
	a = m.M
	r = -1
i:
	m.G0 = g + 16
	if r != -1 {
		k = r
		goto j
	}
	F = 0
	ag = *(*int32)(unsafe.Add(a, _consts[3]))
	G = *(*int32)(unsafe.Add(a, uint32(ag+88)))
	if G == F {
		f = F
		goto n
	}
	ah = *(*int32)(unsafe.Add(a, uint32(G+4)))
	f = ah
n:
	if f == 0 {
		goto d
	}
	u = 0
	e = *(*int32)(unsafe.Add(a, _consts[12]))
	if f == u {
		c = u
		goto a
	}
	if e == 0 {
		c = u
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e+4)))
	H = *(*int32)(unsafe.Add(a, uint32(ai+84)))
	if H&67108864 == 0 {
		goto o
	}
	v = 0
	w = *(*int32)(unsafe.Add(a, _consts[3]))
	aj = Fn3720(m, w, 2)
	a = m.M
	if aj == v {
		goto p
	}
	n = w + 88
	ak = *(*int32)(unsafe.Add(a, uint32(n)))
	I = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = I
	al = *(*int32)(unsafe.Add(a, _consts[55]))
	h = Fn3051(m, 16925332)
	a = m.M
	if h == I {
		goto e
	}
	Fn4106(m, w, al, h)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < J {
		goto e
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = K
	if K != 0 {
		goto e
	}
	Fn2143(m, h)
	a = m.M
e:
	i = 0
	Fn4118(m, 16925283, i)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = ak
	if o == i {
		c = i
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < L {
		c = i
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = N
	if N != 0 {
		c = i
		goto a
	}
	Fn2143(m, o)
	a = m.M
	p = 0
f:
	if p == 0 {
		goto d
	}
	S = 0
	au = *(*int32)(unsafe.Add(a, _consts[3]))
	T = au + 88
	q = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	if q == S {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = V
	if V != 0 {
		goto g
	}
	Fn2143(m, q)
	a = m.M
g:
	if l1 != 0 {
		goto q
	}
	av = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if av&3 == 2 {
		goto r
	}
	Z = 9223372036854775807
s:
	k = Z
j:
	W = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < W {
		s = k
		goto c
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	if X != 0 {
		s = k
		goto c
	}
	Fn2143(m, b)
	a = m.M
	s = k
	goto c
m:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac+84)))
	y = ad & 16777216
	if y != 0 {
		d = b
		goto k
	}
	z = Fn506(m, b)
	a = m.M
	if z != 0 {
		d = z
		goto k
	}
	r = -1
	goto i
k:
	A = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(A) {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_s(ae * (1 - A&3))
	C = 0
u:
	if y != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto h
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto h
	}
	Fn2143(m, d)
	a = m.M
h:
	az = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if C != 0 {
		goto v
	}
	Y = az
w:
	r = Y
	goto i
t:
	B = 8
	t = 1
	af = Fn1663(m, d, g+B, B, t, t, t)
	a = m.M
	C = int32(uint32(af) >> 31)
	goto u
v:
	Y = -1
	goto w
d:
	k = -1
	goto j
a:
	p = c
	goto f
o:
	R = *(*int32)(unsafe.Add(a, uint32(f+4)))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(R+87))))
	if ao&64 != 0 {
		goto x
	}
	j = f
y:
	ap = *(*int32)(unsafe.Add(a, uint32(j+4)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+84)))
	if -1 < aq {
		goto b
	}
	if -1 < H {
		goto b
	}
	ar = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if ar&1073741824 == 0 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(e+87))))
	if as&64 == 0 {
		goto b
	}
	at = Fn2626(m, j, e)
	a = m.M
	p = at
	goto f
p:
	O = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if O < 1 {
		c = v
		goto a
	}
	x = e + 16
	P = O
z:
	am = *(*int32)(unsafe.Add(a, uint32(x)))
	an = Fn4117(m, f, am)
	a = m.M
	if an != 0 {
		goto A
	}
	Q = P + -1
	if Q == 0 {
		c = v
		goto a
	}
	x = x + 4
	P = Q
	goto z
A:
	p = 1
	goto f
b:
	c = base.B2i32(j == e)
	goto a
x:
	j = R
	goto y
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = ax
	ay = Fn4102(m, l1, 16872241, l)
	a = m.M
	goto d
r:
	Z = int64(-9223372036854775807 - 1)
	goto s
}
func Fn7320(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, L, N, l, O, n, P, f, o, v, w, x, Q, p, R, S int32
	var T, g, h, U, V, c, W, y, i, q, z, A, r, j, s, d int32
	var e, B, X, C, k, D, E, F, G, Y, H int32
	var Z, b, I, J, t, K int64
	_, _ = S, W
	u = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(-1 < u) {
		L = 0
		N = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, N, 16926888)
		a = m.M
		return L
	}
	l = l0 + 12
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if O&32 == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4763(m, n)
	a = m.M
	P = m.G0
	f = P - 16
	m.G0 = f
	o = Fn12358(m, u, f+8)
	a = m.M
	if o == 0 {
		goto d
	}
	if o == 76 {
		goto e
	}
	v = o
f:
	*(*int32)(unsafe.Add(a, _consts[47])) = v
	b = -1
g:
	m.G0 = f + 16
	if n != 0 {
		goto h
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if base.I32_extend8_s(Y<<2)>>6 != 0 {
		goto i
	}
	H = 20151784
j:
	return H
d:
	Z = *(*int64)(unsafe.Add(a, uint32(f)+8))
	b = Z
	goto g
e:
	v = 70
	goto f
k:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if w&32 == 0 {
		goto l
	}
	if -1 < b {
		goto m
	}
	x = 0
n:
	Q = w&207 | x
	*(*uint8)(unsafe.Add(a, uint32(l0+12))) = uint8(Q)
l:
	if -1 < b {
		goto o
	}
	p = 0
	R = *(*int32)(unsafe.Add(a, _consts[118]))
	S = Fn4138(m, R, p, p)
	a = m.M
	e = p
p:
	if e != 0 {
		goto q
	}
	B = 0
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	C = X + 88
	k = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B
	if k == B {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = E
	if E != 0 {
		goto c
	}
	Fn2143(m, k)
	a = m.M
c:
	goto a
h:
	Fn4780(m, n)
	a = m.M
	goto k
m:
	x = 16
	goto n
o:
	if 1029 < uint64(b+5) {
		goto r
	}
	d = base.I32_wrap_i64(b)<<4 + 20253584
b:
	e = d
	goto p
r:
	if 2147483646 < uint64(b+1073741823) {
		goto s
	}
	T = 0
	g = *(*int32)(unsafe.Add(a, _consts[1]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27])))
	if h == T {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = U
	V = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = V + -1
	Fn2196(m, h)
	a = m.M
	i = h
u:
	q = base.I32_wrap_i64(b)
	z = q >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = q ^ z - z
	A = 8
	*(*int32)(unsafe.Add(a, uint32(i+A))) = int32(uint32(q)>>30)&2 | A
	d = i
	goto b
s:
	I = b >> 63
	J = b ^ I - I
	if uint64(J) < 1152921504606846976 {
		goto v
	}
	r = 3
w:
	j = Fn1645(m, r)
	a = m.M
	if j != 0 {
		goto x
	}
	d = 0
	goto b
t:
	c = Fn2371(m, 16)
	a = m.M
	if c == 0 {
		W = Fn4136(m)
		a = m.M
		d = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20190420
	y = *(*int32)(unsafe.Add(a, _consts[26]))
	if 1073741823 < y {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = y + 1
y:
	Fn2196(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = 1
	i = c
	goto u
x:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = r<<3 | base.I32_wrap_i64(int64(uint64(b)>>62))&2
	s = j + 12
	t = J
z:
	*(*int32)(unsafe.Add(a, uint32(s))) = base.I32_wrap_i64(t) & 1073741823
	K = int64(uint64(t) >> 30)
	if K != 0 {
		s = s + 4
		t = K
		goto z
	}
	d = j
	goto b
v:
	r = 2
	goto w
q:
	F = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < F {
		goto a
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = G
	if G != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
	goto a
i:
	H = 20151768
	goto j
}
func Fn7346(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var F, G, H, h, b, g, I, e, J, j, K, L, N, f, O, c int32
	var P, Q, R, o, p, S, q, k, r, l, s, T, U, t, u, V int32
	var W, d, v, w, x, y, z, A, B, n, X, C, Y, D, E, i int32
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if F == 0 {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, H, 17016575)
		a = m.M
		return G
	}
	h = 0
	b = Fn570(m, l1)
	a = m.M
	if b == h {
		i = h
		goto b
	}
f:
	g = Fn571(m, b)
	a = m.M
	if g == 0 {
		goto g
	}
	I = m.G0
	e = I - 48
	m.G0 = e
	J = Fn515(m, g, e+4, 8)
	a = m.M
	if 0 <= J {
		goto h
	}
	v = -1
i:
	m.G0 = e + 48
	w = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < w {
		goto c
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		goto c
	}
	Fn2143(m, g)
	a = m.M
c:
	if -1 < v {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < y {
		i = h
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = z
	if z != 0 {
		i = h
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return 0
b:
	return i
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	n = 0
	X = *(*int32)(unsafe.Add(a, _consts[3]))
	C = *(*int32)(unsafe.Add(a, uint32(X+88)))
	if C == n {
		D = n
		goto j
	}
	Y = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = Y
j:
	if D != 0 {
		goto k
	}
	E = 20199788
l:
	i = E
	goto b
h:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if j != 0 {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, K, 17016575)
	a = m.M
	d = -1
a:
	Fn514(m, e+4)
	a = m.M
	v = d
	goto i
m:
	L = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if !(L < 1) {
		N = *(*int32)(unsafe.Add(a, _consts[130]))
		Fn4115(m, N, 16948083)
		a = m.M
		d = -1
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if f == 0 {
		d = 0
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = O + f
	P = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if uint32(c) <= uint32(P) {
		goto n
	}
	Q = Fn7357(m, l0, c)
	a = m.M
	if !(0 <= Q) {
		d = -1
		goto a
	}
e:
	q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = l0 + 16
	l = *(*int32)(unsafe.Add(a, uint32(r)))
	if k <= l {
		t = k
		u = q
		goto o
	}
	s = k - l
	if s == 0 {
		goto p
	}
	base.MemoryFill(m, q+l+16, int32(0), s)
p:
	T = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = T
	u = U
o:
	if f == 0 {
		goto q
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+4))
	base.MemoryCopy(m, u+t+16, V, f)
q:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = c
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(c) <= uint32(W) {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = c
	d = f
	goto a
n:
	R = *(*int32)(unsafe.Add(a, uint32(j)))
	if R == 1 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if uint32(o) < uint32(c) {
		goto r
	}
	p = o
s:
	S = Fn7361(m, l0, p)
	a = m.M
	if 0 <= S {
		goto e
	}
	d = -1
	goto a
r:
	p = c
	goto s
k:
	E = n
	goto l
}
func Fn7365(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, f, B, C, D, j, d, E, F, G, H, b, k, I, l int32
	var n, o, e, g, p, q, J, h, r, s, K, t, L, N, u, v int32
	var w, x, i, y, z, O int32
	if l1 == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[130]))
		Fn4115(m, A, 16914935)
		a = m.M
		return -1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = c + 28
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+8)))
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if D == 1 {
		goto a
	}
	j = c + 16
	d = *(*int32)(unsafe.Add(a, uint32(j)))
	if -1 < d {
		goto f
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, F, 16908936)
	a = m.M
	e = E
b:
	if e != 0 {
		goto g
	}
	return -1
a:
	K = *(*int32)(unsafe.Add(a, uint32(c+8)))
	t = 16
	L = *(*int32)(unsafe.Add(a, uint32(c+t)))
	if l1 != 0 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4115(m, N, 16914989)
	a = m.M
c:
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = O + 1
	return 0
g:
	g = c + 8
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	if p == 0 {
		goto i
	}
	q = 16
	J = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, e+q, J+q, p)
i:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = e
	r = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	if s != 0 {
		goto a
	}
	Fn2143(m, h)
	a = m.M
	goto a
f:
	if d == 0 {
		e = 20269984
		goto b
	}
	if !(uint32(d) < 2147483631) {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4115(m, H, 16930143)
		a = m.M
		e = G
		goto b
	}
	b = Fn2371(m, d+17)
	a = m.M
	if b == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20155376
	k = *(*int32)(unsafe.Add(a, _consts[10]))
	if 1073741823 < k {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[10])) = k + 1
k:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b+d+16))) = uint8(I)
	n = b
l:
	o = n
m:
	e = o
	goto b
j:
	l = Fn4136(m)
	a = m.M
	if l != 0 {
		n = l
		goto l
	}
	o = 0
	goto m
h:
	if l2 == 0 {
		goto d
	}
	if l2 == 512 {
		goto n
	}
	if l2 != 256 {
		goto d
	}
n:
	Fn4146(m, 16962252, 785)
	a = m.M
	goto c
d:
	if l0 == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + t
	*(*int32)(unsafe.Add(a, uint32(l1+16))) = 0
	v = l1 + 8
	*(*int32)(unsafe.Add(a, uint32(v))) = L
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = l0
	w = l1 + 12
	x = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = x
	*(*int64)(unsafe.Add(a, uint32(l1+36))) = 0
	*(*int32)(unsafe.Add(a, uint32(l1+20))) = x
	i = 24
	*(*int32)(unsafe.Add(a, uint32(l1+i))) = l2 << 29 >> 31 & 16995153
	if l2&i == i {
		goto o
	}
	y = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l1+32))) = y
	z = 28
	*(*int32)(unsafe.Add(a, uint32(l1+z))) = l2 << (uint(z) % 32) >> 31 & v
	goto c
o:
	y = w
	goto p
}
func Fn7440(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var E, e, g, p, q, r, h, F, G, H, c, I, J, K, s, L int32
	var b, N, i, O, j, P, t, k, Q, l, d, u, v, w, x, n int32
	var y, z, A, o, B, C, R, f, D, S, T, U, V, W int32
	_ = L
	E = m.G0
	e = E - 16
	m.G0 = e
	if l2 == 0 {
		goto d
	}
	if l3 != 1 {
		goto d
	}
	if l4 == 0 {
		r = l2
		goto e
	}
d:
	g = 0
	p = 1
	q = Fn4243(m, l2, l3, g, l4, 20489352, p, p, g, g, e+12)
	a = m.M
	if q == g {
		goto c
	}
	r = q
e:
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	F = *(*int32)(unsafe.Add(a, uint32(h+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if G&16 != 0 {
		goto f
	}
	H = m.G0
	c = H - 16
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, _consts[6]))
	if h != 20199788 {
		goto g
	}
	s = 16921210
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(c))) = 16914812
	L = Fn4102(m, I, 16849158, c)
	a = m.M
	m.G0 = c + 16
c:
	m.G0 = e + 16
	return 0
f:
	b = Fn3113(m, h, e+8)
	a = m.M
	if b == 0 {
		goto c
	}
	if b&3 == 0 {
		d = b
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if N != 0 {
		goto i
	}
	D = b - b
j:
	S = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if D == S {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, T, 16868217)
	a = m.M
	goto c
g:
	J = *(*int32)(unsafe.Add(a, uint32(h+4)))
	K = *(*int32)(unsafe.Add(a, uint32(J+12)))
	s = K
	goto h
k:
	U = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	V = *(*int32)(unsafe.Add(a, uint32(U+12)))
	W = *(*int32)(unsafe.Add(a, uint32(V+4)))
	Fn4115(m, W, 16914812)
	a = m.M
	goto c
b:
	D = f - b
	goto j
a:
	u = d + -5
	v = d + -4
l:
	w = 4
	x = u + w
	n = v + w
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	z = -2139062144
	if (16843008-y|y)&z == z {
		u = x
		v = n
		goto l
	}
	A = x
	o = n
m:
	B = 1
	C = A + B
	R = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if R != 0 {
		A = C
		o = o + B
		goto m
	}
	f = C
	goto b
i:
	i = b + 1
	if i&3 == 0 {
		d = i
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if O == 0 {
		f = i
		goto b
	}
	j = b + 2
	if j&3 == 0 {
		d = j
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if P == 0 {
		f = j
		goto b
	}
	t = 3
	k = b + t
	if k&t == 0 {
		d = k
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if Q == 0 {
		f = k
		goto b
	}
	l = b + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	d = l
	goto a
}
func Fn7454(m *base.Module, l0 int32) {
	a := m.M
	var o, b, p, q, e, f, c, r, g, h, i, j, s, d, t, k int32
	var u, v, w, x, y, l, n int32
	_ = x
	o = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+56))) = uint8(o)
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p != 0 {
		Fn2148(m, l0)
		a = m.M
		e = 0
	} else {
		q = Fn2149(m, l0)
		a = m.M
		e = q
	}
	if e < 0 {
	} else {
		f = -4
		c = l0 + f
		r = *(*int32)(unsafe.Add(a, uint32(c)))
		g = r & f
		h = l0 + -8
		i = *(*int32)(unsafe.Add(a, uint32(h)))
		*(*int32)(unsafe.Add(a, uint32(g))) = i
		j = i + 4
		s = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = s&3 | g
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = d
		*(*int32)(unsafe.Add(a, uint32(h))) = d
		t = *(*int32)(unsafe.Add(a, _consts[1]))
		k = t + 3824
		u = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = u + -1
		v = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = v & 1
		w = *(*int32)(unsafe.Add(a, uint32(l0+100)))
		if w == d {
		} else {
			Fn3366(m, l0)
			a = m.M
		}
		x = Fn7455(m, l0)
		a = m.M
		y = *(*int32)(unsafe.Add(a, uint32(b+160)))
		m.T0[y].(func(*base.Module, int32))(m, l0)
		a = m.M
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
	return
}
func Fn7479(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, y, z, b, A, B, C, c, D, l, n, o, p, E, g, h int32
	var q, F, d, r, s, G, t, e, u, v, i, H, w, I, x, j int32
	var J, K, L, N, O, P, Q, k int32
	if uint32(l2) < 2 {
		goto g
	}
	f = 0
	y = Fn4244(m, 16921672, l2, f, 1)
	a = m.M
	if y == f {
		k = f
		goto a
	}
g:
	if l2 < 1 {
		j = -1
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn506(m, z)
	a = m.M
	if b == 0 {
		goto h
	}
	if b != 0 {
		goto i
	}
	Fn4146(m, 16961948, 714)
	a = m.M
d:
	t = -1
j:
	e = t
e:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		goto f
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		goto f
	}
	Fn2143(m, b)
	a = m.M
f:
	if e != -1 {
		j = e
		goto c
	}
h:
	i = 0
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	w = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if w == i {
		x = i
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(w+4)))
	x = I
k:
	if x != 0 {
		k = i
		goto a
	}
	j = -1
c:
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 0 < J {
		goto l
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4115(m, L, 16801249)
	a = m.M
	return K
a:
	return k
i:
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if B&1 == 0 {
		C = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, C, 16952475)
		a = m.M
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(c)) {
		D = *(*int32)(unsafe.Add(a, uint32(b+12)))
		e = D * (1 - c&3)
		goto e
	}
	l = 3
	n = int32(uint32(c) >> (uint(l) % 32))
	o = c & l
	p = n<<2 + b
	E = *(*int32)(unsafe.Add(a, uint32(p+8)))
	g = E
	h = p + 4
	q = n + -1
m:
	if 3 < uint32(g) {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	d = F | g<<30
	r = q + -1
	if 0 < r {
		g = d
		h = h + -4
		q = r
		goto m
	}
	if d < 0 {
		goto n
	}
	e = d * (1 - o)
	goto e
b:
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4115(m, G, 16803312)
	a = m.M
	goto d
n:
	if uint32(o) < 2 {
		goto b
	}
	s = -2147483648
	if d == s {
		t = s
		goto j
	}
	goto b
l:
	N = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if N != 0 {
		O = 0
		P = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4115(m, P, 16955208)
		a = m.M
		return O
	}
	Q = Fn7459(m, l0, j)
	a = m.M
	k = Q
	goto a
}
func Fn7491(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var l, b, n, f, o, g, h, p, i, c, e, j, k, d int32
	l = m.G0
	b = l - 16
	m.G0 = b
	if l1 == 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	g = n
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20253584
	h = 0
	p = Fn872(m, 20300140, b+8, -2147483646, h)
	a = m.M
	i = h
	c = p
d:
	*(*uint8)(unsafe.Add(a, uint32(l0+64))) = uint8(i)
	if c != 0 {
		goto e
	}
	d = -1
a:
	m.G0 = b + 16
	return d
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l2 != 0 {
		g = f
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	o = Fn872(m, 20299212, b+4, -2147483647, 0)
	a = m.M
	i = 1
	c = o
	goto d
e:
	e = 0
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		d = e
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		d = e
		goto a
	}
	Fn2143(m, c)
	a = m.M
	d = e
	goto a
}
func Fn7598(m *base.Module, l0 int32) {
	a := m.M
	var b, h, f, i, g, v, j, k, w, x, y, l, z, A, c, n int32
	var o, d, p, q, e, r, s, B, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
	} else {
		i = -4
		g = l0 + i
		v = *(*int32)(unsafe.Add(a, uint32(g)))
		j = v & i
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		k = f + 4
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w&3 | j
		x = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = x
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		l = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = A & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if d == 0 {
	} else {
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = s
			if s != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
	} else {
		u = t + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		if u != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7616(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, b, h, o, i, p, c, j, q, r, s, t, u, v, k, w int32
	var e, x, d, f, l, y, g int32
	n = m.G0
	b = n - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = -1
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		i = h
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	i = o + h
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	p = m.G0
	c = p - 16
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	j = 4
	q = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&j == 0 {
		goto a
	}
	if l2 == 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	t = *(*int32)(unsafe.Add(a, uint32(s+84)))
	if t&536870912 == 0 {
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	v = Fn4234(m, l1+16, u, l2, 0, 16803094, 20493776, c+12)
	a = m.M
	k = v
f:
	m.G0 = c + 16
	if k != 0 {
		goto g
	}
	g = 0
c:
	m.G0 = b + 16
	return g
g:
	if i != 2 {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if -1 < w {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
d:
	e = 0
	x = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	d = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l0, e)
	a = m.M
	if d == e {
		g = e
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = l + 1
h:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = f
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d+12))) = y
	g = d
	goto c
a:
	Fn4146(m, 16962332, 1435)
	a = m.M
	k = 0
	goto f
	goto b
}
func Fn7635(m *base.Module, l0 int32) {
	a := m.M
	var b, h, f, i, g, v, j, k, w, x, y, l, z, A, c, n int32
	var o, d, p, q, e, r, s, B, t, u int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
	} else {
		i = -4
		g = l0 + i
		v = *(*int32)(unsafe.Add(a, uint32(g)))
		j = v & i
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		k = f + 4
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w&3 | j
		x = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = x
		y = *(*int32)(unsafe.Add(a, _consts[1]))
		l = y + 3824
		z = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = z + -1
		A = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = A & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
	} else {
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if e == 0 {
	} else {
		r = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = s
			if s != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	B = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < t {
	} else {
		u = t + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = u
		if u != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7723(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, b int32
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
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	b = 0
a:
	return b
}
func Fn7761(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, G, b, H, i, I, v, w, j, x, y, J, k, K, z, L int32
	var N, O, P, l, Q, n, A, o, p, R, c, B, S, T, U, V int32
	var W, d, C, X, Y, q, r, Z, e, D, aa, ab, ac, ad, ae, f int32
	var af, g, E, ag, ah, ai, aj, ak, h, s, al, t, am, F int32
	_, _, _, _ = P, W, ae, ak
	u = 20496876
	G = m.G0
	b = G - 16
	m.G0 = b
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if H&2 == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if i == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+44)))
	if I == u {
		l = i
		goto g
	}
l:
	v = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	w = *(*int32)(unsafe.Add(a, uint32(v+8)))
	if w < 2 {
		goto f
	}
	j = v + 20
	x = w + -1
m:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(y+85))))
	if J&2 == 0 {
		goto h
	}
	k = *(*int32)(unsafe.Add(a, uint32(y+448)))
	if k == 0 {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(k+44)))
	if K == u {
		l = k
		goto g
	}
h:
	z = x + -1
	if z != 0 {
		j = j + 4
		x = z
		goto m
	}
f:
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	P = Fn4102(m, O, 16924376, b)
	a = m.M
	l = N
g:
	m.G0 = b + 16
	Q = *(*int32)(unsafe.Add(a, uint32(l+12)))
	n = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	if l0 == n {
		goto n
	}
	A = 148
	o = *(*int32)(unsafe.Add(a, uint32(n+A)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	if l1 == 0 {
		q = o
		r = p
		goto i
	}
	if p != o {
		q = o
		r = p
		goto i
	}
	R = m.G0
	c = R - 16
	m.G0 = c
	B = 1
	if l1 == 0 {
		d = B
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if S == 20217248 {
		goto o
	}
	Fn4146(m, 16962332, 2967)
	a = m.M
	d = 0
a:
	m.G0 = c + 16
	if d == 0 {
		goto b
	}
	C = 148
	X = *(*int32)(unsafe.Add(a, uint32(n+C)))
	Y = *(*int32)(unsafe.Add(a, uint32(l0+C)))
	q = X
	r = Y
i:
	if l2 == 0 {
		goto c
	}
	if r == q {
		goto j
	}
c:
	s = 0
	al = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	t = m.T0[al].(func(*base.Module, int32, int32) int32)(m, l0, s)
	a = m.M
	if t == s {
		F = s
		goto k
	}
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(t+8))) = uint8(am)
	return t
k:
	return F
b:
	F = 0
	goto k
j:
	af = m.G0
	g = af - 16
	m.G0 = g
	E = 1
	if l2 == 0 {
		h = E
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if ag == 20191392 {
		goto p
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	h = 0
d:
	m.G0 = g + 16
	if h != 0 {
		goto c
	}
	goto b
n:
	if l1 == 0 {
		goto q
	}
	Z = m.G0
	e = Z - 16
	m.G0 = e
	D = 1
	if l1 == 0 {
		f = D
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aa == 20217248 {
		goto r
	}
	Fn4146(m, 16962332, 2967)
	a = m.M
	f = 0
e:
	m.G0 = e + 16
	if f == 0 {
		goto b
	}
q:
	if l2 == 0 {
		goto c
	}
	goto j
o:
	T = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if T == 0 {
		d = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16897803
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[6]))
	W = Fn4102(m, V, 16806393, c)
	a = m.M
	d = U
	goto a
r:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if ab == 0 {
		f = D
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16897803
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[6]))
	ae = Fn4102(m, ad, 16806393, e)
	a = m.M
	f = ac
	goto e
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if ah == 0 {
		h = E
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 16897803
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[6]))
	ak = Fn4102(m, aj, 16806929, g)
	a = m.M
	h = ai
	goto d
}
func Fn7856(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, b int32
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
	l = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if l == 0 {
		goto f
	}
	n = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, l, l2)
	a = m.M
	if n != 0 {
		b = n
		goto a
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if o == 0 {
		goto g
	}
	p = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, o, l2)
	a = m.M
	if p != 0 {
		b = p
		goto a
	}
g:
	b = 0
a:
	return b
}
func Fn7906(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, r, d, s, t, u, b, v, w, x, j, y, k, e, z, A int32
	var B, c, C, D, E, l, F, g, f, n, h, G, H, I, o, p int32
	var q int32
	_, _ = y, F
	if l2 == 2 {
		goto a
	}
	i = 2
	r = Fn4244(m, 16894057, l2, i, i)
	a = m.M
	if r == 0 {
		return 0
	}
a:
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if t&16 != 0 {
		goto b
	}
	u = m.G0
	b = u - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	if d != 20199788 {
		goto c
	}
	j = 16921210
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(b))) = 16894057
	y = Fn4102(m, v, 16849158, b)
	a = m.M
	m.G0 = b + 16
	return 0
b:
	k = 4
	e = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	z = *(*int32)(unsafe.Add(a, uint32(e+k)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&16 != 0 {
		goto e
	}
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[6]))
	if e != 20199788 {
		goto f
	}
	l = 16921210
g:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(c))) = 16894057
	F = Fn4102(m, C, 16849158, c)
	a = m.M
	m.G0 = c + 16
	return 0
c:
	w = *(*int32)(unsafe.Add(a, uint32(d+4)))
	x = *(*int32)(unsafe.Add(a, uint32(w+12)))
	j = x
	goto d
e:
	g = 0
	f = Fn3073(m, d, g)
	a = m.M
	if f == g {
		q = g
		goto h
	}
	n = 0
	h = Fn3073(m, e, n)
	a = m.M
	if h != 0 {
		goto i
	}
	o = f
	p = n
j:
	Fn2364(m, o)
	a = m.M
	q = p
h:
	return q
f:
	D = *(*int32)(unsafe.Add(a, uint32(e+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	l = E
	goto g
i:
	G = *(*int32)(unsafe.Add(a, _consts[131]))
	if G != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[131])) = 20541344
k:
	H = Fn12697(m, f, h)
	a = m.M
	I = Fn1647(m, H)
	a = m.M
	Fn2364(m, f)
	a = m.M
	o = h
	p = I
	goto j
}
func Fn7925(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, d, e, H, I, j, b, k, l, n, J, o, p, q, r int32
	var s, g, t, K, u, L, c, v, N, w, x, O, P, y, Q, R int32
	var z, A, S, T, B, U, V, C, D, W, X, E, Y, F, G, h int32
	f = 6
	i = 0
	d = *(*int32)(unsafe.Add(a, _consts[1]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	if e == i {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132]))) = H
	I = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133]))) = I + -1
	Fn2196(m, e)
	a = m.M
	b = e
e:
	k = Fn2362(m, f, 4)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = k
	if k != 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto b
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	J = Fn4136(m)
	a = m.M
	o = J
g:
	c = o
h:
	if c == 0 {
		return 0
	}
	v = 0
	N = *(*int32)(unsafe.Add(a, _consts[134]))
	w = Fn3051(m, N)
	a = m.M
	if w == 0 {
		goto a
	}
	x = c + 12
	O = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(O))) = w
	P = *(*int32)(unsafe.Add(a, _consts[135]))
	y = Fn3051(m, P)
	a = m.M
	if y == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(Q+4))) = y
	R = *(*int32)(unsafe.Add(a, _consts[136]))
	z = Fn3051(m, R)
	a = m.M
	if z == 0 {
		goto a
	}
	A = c + 12
	S = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(S+8))) = z
	T = *(*int32)(unsafe.Add(a, _consts[137]))
	B = Fn3051(m, T)
	a = m.M
	if B == 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(U+12))) = B
	V = *(*int32)(unsafe.Add(a, _consts[138]))
	C = Fn3051(m, V)
	a = m.M
	if C == 0 {
		goto a
	}
	D = c + 12
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(W+16))) = C
	X = *(*int32)(unsafe.Add(a, _consts[139]))
	E = Fn3051(m, X)
	a = m.M
	if E == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(Y+20))) = E
	h = c
c:
	return h
f:
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
	r = q + 4
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(s))) = g
	t = b + -4
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = s | K&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = f
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	u = p + 3824
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	c = b
	goto h
d:
	j = Fn4219(m, 20188816)
	a = m.M
	if j == 0 {
		o = i
		goto g
	}
	b = j
	goto e
a:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		h = v
		goto c
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = G
	if G != 0 {
		h = v
		goto c
	}
	Fn2143(m, c)
	a = m.M
	return 0
}
func Fn8040(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var K, L, i, d, b, N, O, e, v, P, o, Q, R, S, p, w int32
	var x, T, g, q, y, z, j, A, B, C, U, r, k, c, V, W int32
	var f, D, X, s, Y, Z, aa, t, E, F, ab, h, u, G, H, l int32
	var I, J, n int32
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[140]))
	if L == K {
		goto h
	}
	i = 20504816
i:
	d = 0
	b = Fn2067(m, i, d, d, d)
	a = m.M
	if b == d {
		n = d
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	O = m.G0
	e = O - 16
	m.G0 = e
	v = Fn3051(m, N)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = v
	if v != 0 {
		goto j
	}
	j = -1
b:
	m.G0 = e + 16
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto d
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	if j <= -1 {
		n = d
		goto a
	}
	C = i + 16
	U = *(*int32)(unsafe.Add(a, uint32(C)))
	if U != 0 {
		i = C
		goto i
	}
h:
	if l1 != 0 {
		goto k
	}
	r = 20505024
l:
	k = 0
	c = Fn2067(m, r, k, k, k)
	a = m.M
	if c == k {
		n = 0
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)))
	W = m.G0
	f = W - 16
	m.G0 = f
	D = Fn3051(m, V)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = D
	if D != 0 {
		goto m
	}
	l = -1
c:
	m.G0 = f + 16
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		goto e
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		goto e
	}
	Fn2143(m, c)
	a = m.M
e:
	n = int32(uint32(l^-1) >> 31)
a:
	return n
j:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn3053(m, P, e+12)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if Q&32 != 0 {
		goto n
	}
	if o == 20194384 {
		goto o
	}
	R = Fn2626(m, o, 20194384)
	a = m.M
	if R == 0 {
		goto p
	}
o:
	S = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, S, 16792923)
	a = m.M
	g = -1
f:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < y {
		j = g
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = z
	if z != 0 {
		j = g
		goto b
	}
	Fn2143(m, q)
	a = m.M
	j = g
	goto b
n:
	p = *(*int32)(unsafe.Add(a, uint32(e)+12))
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < w {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = w + 1
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
r:
	T = Fn1791(m, l0, p, b)
	a = m.M
	g = T
	goto f
p:
	Fn4146(m, 16961811, 2799)
	a = m.M
	g = -1
	goto f
k:
	r = 20505008
	goto l
m:
	X = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn3053(m, X, f+12)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if Y&32 != 0 {
		goto s
	}
	if s == 20194384 {
		goto t
	}
	Z = Fn2626(m, s, 20194384)
	a = m.M
	if Z == 0 {
		goto u
	}
t:
	aa = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aa, 16792923)
	a = m.M
	h = -1
g:
	u = *(*int32)(unsafe.Add(a, uint32(f)+12))
	G = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < G {
		l = h
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = H
	if H != 0 {
		l = h
		goto c
	}
	Fn2143(m, u)
	a = m.M
	l = h
	goto c
s:
	t = *(*int32)(unsafe.Add(a, uint32(f)+12))
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < E {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
v:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < F {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = F + 1
w:
	ab = Fn1791(m, l0, t, c)
	a = m.M
	h = ab
	goto g
u:
	Fn4146(m, 16961811, 2799)
	a = m.M
	h = -1
	goto g
}
func Fn8076(m *base.Module, l0 int32, l1 int32, l2 int64) int32 {
	z := m.M
	var l, e, f, n, g, a, b, o, p, q, r, s, h, i, c, d int32
	var j, t, u, v, w, x int32
	var k, y int64
	l = -2147483648
	if l2 == 0 {
		i = l
		goto a
	}
	k = l2
	e = -2147483648
	f = 3
c:
	if k&1 == 0 {
		h = e
		goto b
	}
	n = *(*int32)(unsafe.Add(z, uint32(f&31<<2)+uint32(_consts[141])))
	g = 0
	a = -2147483648
	b = e
d:
	if a&n == 0 {
		p = g
		goto e
	}
	o = g ^ b
	if (a+-1)&n == 0 {
		h = o
		goto b
	}
	p = o
e:
	q = 1
	r = int32(uint32(b) >> (uint(q) % 32))
	if b&q != 0 {
		goto f
	}
	s = r
g:
	g = p
	a = int32(uint32(a) >> 1)
	b = s
	goto d
a:
	c = l0
	d = l
	j = 0
h:
	if d&i == 0 {
		u = j
		goto i
	}
	t = j ^ c
	if (d+-1)&i == 0 {
		goto j
	}
	u = t
i:
	v = 1
	w = int32(uint32(c) >> (uint(v) % 32))
	if c&v != 0 {
		goto k
	}
	x = w
l:
	c = x
	d = int32(uint32(d) >> 1)
	j = u
	goto h
m:
	i = h
	goto a
b:
	y = k >> 1
	if y != 0 {
		k = y
		e = h
		f = f + 1
		goto c
	}
	goto m
f:
	s = r ^ -306674912
	goto g
j:
	return t ^ l1
k:
	x = w ^ -306674912
	goto l
}
func Fn8150(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, k, l, n, o, p, q, r, s, t, u, v int64
	var d, f, g, b, w, h, c, x, e int32
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	g = base.I32_wrap_i64(base.I64_extend_i32_u(int32(64)) * base.I64_extend_i32_u(int32(1)))
	b = Fn12722(m, g)
	a = m.M
	if b == 0 {
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if w&3 == 0 {
		goto a
	}
	if g == 0 {
		goto a
	}
	base.MemoryFill(m, b, int32(0), g)
a:
	if b == 0 {
		goto d
	}
	j = *(*int64)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	h = base.I32_wrap_i64(base.I64_extend_i32_u(int32(8)) * base.I64_extend_i32_u(int32(4)))
	c = Fn12722(m, h)
	a = m.M
	if c == 0 {
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if x&3 == 0 {
		goto b
	}
	if h == 0 {
		goto b
	}
	base.MemoryFill(m, c, int32(0), h)
b:
	if c == 0 {
		goto c
	}
	s = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = s
	t = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = u
	v = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = v
	e = Fn12722(m, 16)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = b
	*(*int32)(unsafe.Add(a, uint32(e))) = c
	return e
d:
	return 0
c:
	Fn12725(m, b)
	a = m.M
	goto d
e:
	Fn12725(m, c)
	a = m.M
	goto c
	goto c
}
func Fn8158(m *base.Module) int32 {
	a := m.M
	var e, c, h, f, b, i, d int32
	var g int64
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(128)) * base.I64_extend_i32_u(int32(1)))
	c = Fn12722(m, e)
	a = m.M
	if c == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if h&3 == 0 {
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
	g = base.I64_extend_i32_u(int32(8))
	f = base.I32_wrap_i64(g * g)
	b = Fn12722(m, f)
	a = m.M
	if b == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if i&3 == 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b))) = 7640891576956012808
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 6620516959819538809
	*(*int64)(unsafe.Add(a, uint32(b+48))) = 2270897969802886507
	*(*int64)(unsafe.Add(a, uint32(b+40))) = -7276294671716946913
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 5840696475078001361
	*(*int64)(unsafe.Add(a, uint32(b+24))) = -6534734903238641935
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 4354685564936845355
	*(*int64)(unsafe.Add(a, uint32(b+8))) = -4942790177534073029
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
func Fn8165(m *base.Module) int32 {
	a := m.M
	var e, c, h, f, b, i, d int32
	var g int64
	e = base.I32_wrap_i64(base.I64_extend_i32_u(int32(128)) * base.I64_extend_i32_u(int32(1)))
	c = Fn12722(m, e)
	a = m.M
	if c == 0 {
		goto a
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c+-4))))
	if h&3 == 0 {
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
	g = base.I64_extend_i32_u(int32(8))
	f = base.I32_wrap_i64(g * g)
	b = Fn12722(m, f)
	a = m.M
	if b == 0 {
		goto b
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if i&3 == 0 {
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
	*(*int64)(unsafe.Add(a, uint32(b))) = -3766243637369397544
	*(*int64)(unsafe.Add(a, uint32(b+56))) = 5167115440072839076
	*(*int64)(unsafe.Add(a, uint32(b+48))) = -2662702644619276377
	*(*int64)(unsafe.Add(a, uint32(b+40))) = -8163818279084223215
	*(*int64)(unsafe.Add(a, uint32(b+32))) = 7436329637833083697
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 1526699215303891257
	*(*int64)(unsafe.Add(a, uint32(b+16))) = -7973340178411365097
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 7105036623409894663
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
func Fn8171(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, u, c, n, h, o, p, q, f, d, v, i, e, w, b, j int32
	var r, k, x, y, s, l, z int32
	var t int64
	_ = z
	g = l0
	u = m.G0
	c = u - 16
	m.G0 = c
	if 6 <= uint32((g+-8)&255) {
		goto f
	}
	n = 0
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[142]))))
	o = 1
	if h != 0 {
		goto g
	}
	f = 0
c:
	d = Fn12722(m, f)
	a = m.M
	if d == 0 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if v&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, d, int32(0), f)
a:
	if d == 0 {
		k = n
		goto d
	}
	i = base.I32_wrap_i64(base.I64_extend_i32_u(int32(25)) * base.I64_extend_i32_u(int32(8)))
	e = Fn12722(m, i)
	a = m.M
	if e == 0 {
		goto b
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(e+-4))))
	if w&3 == 0 {
		goto b
	}
	if i == 0 {
		goto b
	}
	base.MemoryFill(m, e, int32(0), i)
b:
	if e == 0 {
		r = n
		goto e
	}
	b = Fn12722(m, 24)
	a = m.M
	if b == 0 {
		goto h
	}
	j = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+1)) = uint16(j)
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(b)+3)) = uint8(j)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	k = b
d:
	m.G0 = c + 16
	return k
f:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 206
	*(*int32)(unsafe.Add(a, uint32(c))) = 16962629
	x = *(*int32)(unsafe.Add(a, _consts[86]))
	y = m.G0
	s = 16
	l = y - s
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = c
	z = Fn12716(m, x, 17056924, c)
	a = m.M
	m.G0 = l + s
	Fn12459(m)
	a = m.M
	Fn12620(m)
	a = m.M
	Fn12314(m, 253)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	t = base.I64_extend_i32_u(h) * base.I64_extend_i32_u(o)
	p = base.I32_wrap_i64(t)
	if uint32(o|h) < 65536 {
		f = p
		goto c
	}
	if base.I32_wrap_i64(int64(uint64(t)>>32)) != 0 {
		goto i
	}
	q = p
j:
	f = q
	goto c
i:
	q = -1
	goto j
e:
	Fn12725(m, d)
	a = m.M
	k = r
	goto d
h:
	Fn12725(m, e)
	a = m.M
	r = b
	goto e
}
func Fn8692(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var o, b, p, h, q, r, s, t, u, i, c, j, g, v, d, e int32
	var f, w, k, l, n, x, y int32
	var z, A, B int64
	o = m.G0
	b = o - 16
	m.G0 = b
	switch l2 + -7 {
	case 0:
		goto c
	default:
	case 5:
		goto d
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	i = 8
	c = l0 + i
	j = 17053298
	g = b + i
	v = m.G0
	d = v - 16
	m.G0 = d
	if g&1 == 0 {
		goto e
	}
	e = Fn12721(m, 8)
	a = m.M
	if e == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(g) >> 1)
	k = 19579128
	l = e
g:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(n)
	m.G0 = d + 16
	x = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(x)
a:
	m.G0 = b + 16
	return
h:
	y = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(y)
	goto a
d:
	z = *(*int64)(unsafe.Add(a, uint32(l1)))
	A = int64(*(*uint32)(unsafe.Add(a, uint32(l1+8))))
	if z^7162257679030446445|(A^1935961711) == 0 {
		goto h
	}
	goto b
c:
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	h = l1 + 3
	q = *(*int32)(unsafe.Add(a, uint32(h)))
	if p^946828137|(q^825243192) == 0 {
		r = 0
		*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(r)
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if s^1868785011|(t^1935961711) != 0 {
		goto b
	}
	u = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(u)
	goto a
i:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8586(m, d+4, j, g)
	a = m.M
	f = Fn12721(m, 12)
	a = m.M
	if f == 0 {
		goto i
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	B = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = B
	k = 19579144
	l = f
	goto g
}
func Fn8706(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, H, s, b, c, I, d, t, J, u, K, v, w, L, x, f int32
	var N, O, P, g, i, Q, R, e, j, y, S, T, U, z, A, k int32
	var V, h, l, n, B, C, D, o, E, W, F, p, q, G int32
	var X, Y, Z, aa int64
	_ = K
	r = 0
	H = m.G0
	s = 48
	b = H - s
	m.G0 = b
	c = b + 8
	I = m.G0
	d = I - s
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, _consts[143]))
	if t == r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	i = r
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.G0 = d + 48
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 0 {
		goto h
	}
	m.T0[y].(func(*base.Module, int32))(m, j)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != 0 {
		Fn12725(m, j)
		a = m.M
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, _consts[143]))
	h = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if k != h {
		goto i
	}
	G = 1
j:
	m.G0 = b + 48
	return G
f:
	J = *(*int32)(unsafe.Add(a, _consts[143]))
	if J != 0 {
		goto d
	}
	u = Fn881(m, 16988856, 1)
	a = m.M
	if u == 0 {
		goto d
	}
	K = 0
	v = *(*int32)(unsafe.Add(a, _consts[143]))
	if v != 0 {
		goto k
	}
	w = u
l:
	*(*int32)(unsafe.Add(a, _consts[143])) = w
d:
	L = 0
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	if x == L {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	i = 0
	goto c
k:
	w = v
	goto l
m:
	f = Fn4124(m)
	a = m.M
	if f == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, _consts[144]))
	if O == 2 {
		goto o
	}
	Fn8559(m, d+47)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, _consts[145]))
	if N == P {
		goto p
	}
	Fn8560(m, d+8, f)
	a = m.M
q:
	g = d + 8
	X = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	i = 1
	goto c
p:
	Fn8565(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8561(m, d+8)
	a = m.M
	goto q
g:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[146]))
	if !(T < U) {
		Fn8596(m, e)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto r
	}
	n = k
s:
	if n != h {
		goto t
	}
	q = 1
e:
	G = base.B2i32(q != 0)
	goto j
b:
	q = p
	goto e
r:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if D < 1 {
		p = C
		goto b
	}
	o = l + 16
	E = D
u:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if W == h {
		goto v
	}
	F = E + -1
	if F == 0 {
		p = C
		goto b
	}
	o = o + 4
	E = F
	goto u
w:
	p = base.B2i32(h == 20218840)
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if B != 0 {
		n = B
		goto s
	}
	goto w
v:
	q = 1
	goto e
}
func Fn8707(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, H, s, b, c, I, d, t, J, u, K, v, w, L, x, f int32
	var N, O, P, g, i, Q, R, e, j, y, S, T, U, z, A, k int32
	var V, h, l, n, B, C, D, o, E, W, F, p, q, G int32
	var X, Y, Z, aa int64
	_ = K
	r = 0
	H = m.G0
	s = 48
	b = H - s
	m.G0 = b
	c = b + 8
	I = m.G0
	d = I - s
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, _consts[143]))
	if t == r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	i = r
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.G0 = d + 48
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 0 {
		goto h
	}
	m.T0[y].(func(*base.Module, int32))(m, j)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != 0 {
		Fn12725(m, j)
		a = m.M
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, _consts[143]))
	h = *(*int32)(unsafe.Add(a, uint32(V)))
	if k != h {
		goto i
	}
	G = 1
j:
	m.G0 = b + 48
	return G
f:
	J = *(*int32)(unsafe.Add(a, _consts[143]))
	if J != 0 {
		goto d
	}
	u = Fn881(m, 16988856, 1)
	a = m.M
	if u == 0 {
		goto d
	}
	K = 0
	v = *(*int32)(unsafe.Add(a, _consts[143]))
	if v != 0 {
		goto k
	}
	w = u
l:
	*(*int32)(unsafe.Add(a, _consts[143])) = w
d:
	L = 0
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	if x == L {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	i = 0
	goto c
k:
	w = v
	goto l
m:
	f = Fn4124(m)
	a = m.M
	if f == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, _consts[144]))
	if O == 2 {
		goto o
	}
	Fn8559(m, d+47)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, _consts[145]))
	if N == P {
		goto p
	}
	Fn8560(m, d+8, f)
	a = m.M
q:
	g = d + 8
	X = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	i = 1
	goto c
p:
	Fn8565(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8561(m, d+8)
	a = m.M
	goto q
g:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[146]))
	if !(T < U) {
		Fn8596(m, e)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto r
	}
	n = k
s:
	if n != h {
		goto t
	}
	q = 1
e:
	G = base.B2i32(q != 0)
	goto j
b:
	q = p
	goto e
r:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if D < 1 {
		p = C
		goto b
	}
	o = l + 16
	E = D
u:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if W == h {
		goto v
	}
	F = E + -1
	if F == 0 {
		p = C
		goto b
	}
	o = o + 4
	E = F
	goto u
w:
	p = base.B2i32(h == 20218840)
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if B != 0 {
		n = B
		goto s
	}
	goto w
v:
	q = 1
	goto e
}
func Fn8708(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, H, s, b, c, I, d, t, J, u, K, v, w, L, x, f int32
	var N, O, P, g, i, Q, R, e, j, y, S, T, U, z, A, k int32
	var V, h, l, n, B, C, D, o, E, W, F, p, q, G int32
	var X, Y, Z, aa int64
	_ = K
	r = 0
	H = m.G0
	s = 48
	b = H - s
	m.G0 = b
	c = b + 8
	I = m.G0
	d = I - s
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, _consts[143]))
	if t == r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	i = r
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.G0 = d + 48
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 0 {
		goto h
	}
	m.T0[y].(func(*base.Module, int32))(m, j)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != 0 {
		Fn12725(m, j)
		a = m.M
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, _consts[143]))
	h = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if k != h {
		goto i
	}
	G = 1
j:
	m.G0 = b + 48
	return G
f:
	J = *(*int32)(unsafe.Add(a, _consts[143]))
	if J != 0 {
		goto d
	}
	u = Fn881(m, 16988856, 1)
	a = m.M
	if u == 0 {
		goto d
	}
	K = 0
	v = *(*int32)(unsafe.Add(a, _consts[143]))
	if v != 0 {
		goto k
	}
	w = u
l:
	*(*int32)(unsafe.Add(a, _consts[143])) = w
d:
	L = 0
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	if x == L {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	i = 0
	goto c
k:
	w = v
	goto l
m:
	f = Fn4124(m)
	a = m.M
	if f == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, _consts[144]))
	if O == 2 {
		goto o
	}
	Fn8559(m, d+47)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, _consts[145]))
	if N == P {
		goto p
	}
	Fn8560(m, d+8, f)
	a = m.M
q:
	g = d + 8
	X = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	i = 1
	goto c
p:
	Fn8565(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8561(m, d+8)
	a = m.M
	goto q
g:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[146]))
	if !(T < U) {
		Fn8596(m, e)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto r
	}
	n = k
s:
	if n != h {
		goto t
	}
	q = 1
e:
	G = base.B2i32(q != 0)
	goto j
b:
	q = p
	goto e
r:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if D < 1 {
		p = C
		goto b
	}
	o = l + 16
	E = D
u:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if W == h {
		goto v
	}
	F = E + -1
	if F == 0 {
		p = C
		goto b
	}
	o = o + 4
	E = F
	goto u
w:
	p = base.B2i32(h == 20218840)
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if B != 0 {
		n = B
		goto s
	}
	goto w
v:
	q = 1
	goto e
}
func Fn8709(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, H, s, b, c, I, d, t, J, u, K, v, w, L, x, f int32
	var N, O, P, g, i, Q, R, e, j, y, S, T, U, z, A, k int32
	var V, h, l, n, B, C, D, o, E, W, F, p, q, G int32
	var X, Y, Z, aa int64
	_ = K
	r = 0
	H = m.G0
	s = 48
	b = H - s
	m.G0 = b
	c = b + 8
	I = m.G0
	d = I - s
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, _consts[143]))
	if t == r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	i = r
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.G0 = d + 48
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 0 {
		goto h
	}
	m.T0[y].(func(*base.Module, int32))(m, j)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != 0 {
		Fn12725(m, j)
		a = m.M
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, _consts[143]))
	h = *(*int32)(unsafe.Add(a, uint32(V)+12))
	if k != h {
		goto i
	}
	G = 1
j:
	m.G0 = b + 48
	return G
f:
	J = *(*int32)(unsafe.Add(a, _consts[143]))
	if J != 0 {
		goto d
	}
	u = Fn881(m, 16988856, 1)
	a = m.M
	if u == 0 {
		goto d
	}
	K = 0
	v = *(*int32)(unsafe.Add(a, _consts[143]))
	if v != 0 {
		goto k
	}
	w = u
l:
	*(*int32)(unsafe.Add(a, _consts[143])) = w
d:
	L = 0
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	if x == L {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	i = 0
	goto c
k:
	w = v
	goto l
m:
	f = Fn4124(m)
	a = m.M
	if f == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, _consts[144]))
	if O == 2 {
		goto o
	}
	Fn8559(m, d+47)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, _consts[145]))
	if N == P {
		goto p
	}
	Fn8560(m, d+8, f)
	a = m.M
q:
	g = d + 8
	X = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	i = 1
	goto c
p:
	Fn8565(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8561(m, d+8)
	a = m.M
	goto q
g:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[146]))
	if !(T < U) {
		Fn8596(m, e)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto r
	}
	n = k
s:
	if n != h {
		goto t
	}
	q = 1
e:
	G = base.B2i32(q != 0)
	goto j
b:
	q = p
	goto e
r:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if D < 1 {
		p = C
		goto b
	}
	o = l + 16
	E = D
u:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if W == h {
		goto v
	}
	F = E + -1
	if F == 0 {
		p = C
		goto b
	}
	o = o + 4
	E = F
	goto u
w:
	p = base.B2i32(h == 20218840)
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if B != 0 {
		n = B
		goto s
	}
	goto w
v:
	q = 1
	goto e
}
func Fn8744(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, k, l, n, A, B, C, o, D, E, p, f, F, G, q int32
	var g, H, I, J, K, d, r, s, L, N, O, P, h, t, Q, u int32
	var b, R, v, e, i, w, j, x, S, y int32
	var T, U, V, W, X, Y, Z, aa int64
	z = m.G0
	c = z - 48
	m.G0 = c
	if l1 != 0 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[3]))
	n = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if n == k {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if A != 0 {
		p = k
		goto a
	}
e:
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4114(m, l, C, 16921545)
	a = m.M
	f = B
b:
	if f != 0 {
		goto f
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	q = G + 88
	g = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = F
	if g == 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(g)+4))
	I = *(*int32)(unsafe.Add(a, _consts[144]))
	if I == 2 {
		goto h
	}
	J = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	r = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = J
	s = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	L = *(*int32)(unsafe.Add(a, _consts[144]))
	if L != 2 {
		goto i
	}
	Fn4272(m, s)
	a = m.M
	N = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = r
	O = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if O == N {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = d + 16
h:
	P = *(*int32)(unsafe.Add(a, _consts[145]))
	if H == P {
		goto j
	}
	h = c + 8
	t = 0
	Q = m.G0
	u = 48
	b = Q - u
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(t)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(t)
	R = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(R)
	Fn11410(m, b+36, b+47)
	a = m.M
	T = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = W
	m.G0 = b + u
k:
	j = c + 8
	X = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aa
	y = 1
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = c + 48
	return
j:
	Fn8565(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	S = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	y = x
	goto l
a:
	f = p
	goto b
d:
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if o == 20191392 {
		goto m
	}
	if o != 20194384 {
		goto n
	}
m:
	D = Fn1836(m, l1)
	a = m.M
	f = D
	goto b
n:
	E = Fn582(m, l1, 20293768)
	a = m.M
	p = E
	goto a
g:
	v = 8
	e = c + v
	i = Fn12721(m, v)
	a = m.M
	if i != 0 {
		goto o
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11405(m, d+4)
	a = m.M
	goto c
o:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19766508
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(w)
	goto k
}
func Fn8755(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var s, c, t, d, u, v, w, i, j, e, x, f, y, b, k, l int32
	var g, z, n, o, p, q, h, A, r int32
	var B, C, D, E, F int64
	s = m.G0
	c = s - 48
	m.G0 = c
	Fn8820(m, c+8, l1)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if t != 1 {
		goto d
	}
	B = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = B
	C = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = C
	D = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = D
	E = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = c + 48
	return
d:
	d = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if d == 0 {
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2)+204))
	v = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(l2)+204)) = v
	w = *(*int32)(unsafe.Add(a, uint32(d)+64))
	Fn8821(m, l0, w+8, l1, l2)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l2)+204)) = u
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	if j != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
	goto a
e:
	e = l0 + 8
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = m.G0
	b = y - 32
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
f:
	l = b + 12
	Fn8717(m, l, f)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4640))<<32 | base.I64_extend_i32_u(l)
	Fn8586(m, b, 16779855, b+24)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	z = *(*int32)(unsafe.Add(a, uint32(b)+12))
	switch z + 1 {
	case 0:
		goto g
	case 1:
		goto b
	default:
	}
	Fn12724(m, g)
	a = m.M
b:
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
	h = Fn12721(m, 12)
	a = m.M
	if h != 0 {
		goto h
	}
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
g:
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto b
	}
	Fn2143(m, g)
	a = m.M
	goto b
h:
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = A
	F = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(h))) = F
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19578820
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	m.G0 = b + 32
	goto i
}
func Fn8771(m *base.Module, l0 int32) {
	a := m.M
	var q, b, e, r, d, s, f, g, t, u, c, h, i, v, j, w int32
	var k, x, l, y, n, z, A, o, p int32
	var B, C, D, E, F, G, H, I, J, K int64
	q = m.G0
	b = q - 80
	m.G0 = b
	e = 11
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19581431
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19583911
	r = *(*int32)(unsafe.Add(a, _consts[148]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if r != 2 {
		goto b
	}
	o = 20540544
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = o
	p = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = b + 80
	return
e:
	H = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	p = 1
	goto d
b:
	d = b + 24
	s = 20540540
	f = 64
	g = b + f
	t = 0
	u = m.G0
	c = u - f
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = t
	i = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	B = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c))) = B
	v = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = v
	j = 20540544
	w = *(*int32)(unsafe.Add(a, _consts[148]))
	if w != 2 {
		goto f
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	Fn4272(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[146])) = h
	x = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if x == k {
		goto a
	}
	Fn8558(m)
	a = m.M
a:
	m.G0 = c + 64
	z = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if z != 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(b)+28))
	o = A
	goto c
f:
	Fn9138(m, c+24, s, c)
	a = m.M
	C = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if C == 1 {
		D = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = D
		E = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = E
		F = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = F
		G = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = G
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto a
	}
	l = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = l
	y = *(*int32)(unsafe.Add(a, _consts[149]))
	if y != 0 {
		goto g
	}
	n = l
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = n
	goto a
g:
	n = j
	goto h
}
func Fn8773(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, d, r, e, f, s, t, c, g, h, u, i, v, j int32
	var w, k, x, l, y, z, n, o int32
	var A, B, C, D, E, F, G, H, I, J int64
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 7
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19581472
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19583911
	q = *(*int32)(unsafe.Add(a, _consts[150]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if q != 2 {
		goto b
	}
	n = 20540568
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	o = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 80
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	o = 1
	goto d
b:
	d = b + 24
	r = 20540564
	e = 64
	f = b + e
	s = 0
	t = m.G0
	c = t - e
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = s
	h = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	i = 20540568
	v = *(*int32)(unsafe.Add(a, _consts[150]))
	if v != 2 {
		goto f
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	Fn4272(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[146])) = g
	w = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if w == j {
		goto a
	}
	Fn8558(m)
	a = m.M
a:
	m.G0 = c + 64
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = z
	goto c
f:
	Fn9138(m, c+24, r, c)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if B == 1 {
		C = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
		D = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = D
		E = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
		F = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	x = *(*int32)(unsafe.Add(a, _consts[151]))
	if x != 0 {
		goto g
	}
	l = k
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	goto a
g:
	l = i
	goto h
}
func Fn8776(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, b, y, z, i, c, A, B, j, C, k, D, E, g, F, l int32
	var n, o, p, G, H, e, I, J, q, r, f, K, L, s, t, h int32
	var u, v, w, N, d int32
	var O, P, Q, R int64
	x = m.G0
	b = x - 48
	m.G0 = b
	y = int32(*(*uint8)(unsafe.Add(a, _consts[152])))
	if y == 3 {
		j = 20514496
		goto d
	}
	z = m.G0
	i = 16
	c = z - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19605436
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19602740
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8568(m, b+8, 20514456, 4652, 19579996, 21, c+4)
	a = m.M
	m.G0 = c + i
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if A != 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = B
d:
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	Fn8594(m, b+8, 20218840, C)
	a = m.M
	k = 1
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D != k {
		goto f
	}
	O = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = R
	E = 0
	g = *(*int32)(unsafe.Add(a, uint32(l1)+224))
	F = *(*int32)(unsafe.Add(a, _consts[146]))
	if E < F {
		goto g
	}
	Fn8596(m, g)
	a = m.M
c:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+228))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + -1
	if p != 1 {
		goto h
	}
	Fn8858(m, l1+228)
	a = m.M
h:
	Fn8859(m, l1)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	H = *(*int32)(unsafe.Add(a, uint32(l1)+220))
	Fn8860(m, G, H)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(l1)+236))
	if e == 0 {
		goto a
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[146]))
	if I < J {
		goto i
	}
	Fn8596(m, e)
	a = m.M
a:
	f = *(*int32)(unsafe.Add(a, uint32(l1)+240))
	if f == 0 {
		goto b
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[146]))
	if K < L {
		goto j
	}
	Fn8596(m, f)
	a = m.M
k:
	v = k
l:
	*(*int32)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = b + 48
	return
e:
	w = 16
	N = m.G0
	d = N - w
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579996
	Fn11407(m, b+w)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8589(m, 16964439, d+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, h+8, l1, int32(248))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	u = 0
	*(*int32)(unsafe.Add(a, uint32(h)+256)) = u
	v = u
	goto l
g:
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if n != 0 {
		goto c
	}
	Fn2143(m, g)
	a = m.M
	goto c
i:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
	goto a
b:
	goto k
j:
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
	goto b
}
func Fn8838(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var E, c, F, d, n, G, H, I, J, q, r, e, K, s, L, t int32
	var o, u, v, N, f, O, P, w, i, Q, R, S, T, g, x, y int32
	var U, V, W, X, Y, z, j, A, Z, B, b, aa, C, h, k, D int32
	var l, p int32
	var ab, ac, ad, ae, af, ag, ah, ai int64
	_ = L
	E = m.G0
	c = E - 48
	m.G0 = c
	F = m.G0
	d = F - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if n == 20214736 {
		goto b
	}
	if n == 20215312 {
		goto b
	}
	G = Fn2626(m, n, 20214736)
	a = m.M
	if G != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	I = Fn2626(m, H, 20215312)
	a = m.M
	if I != 0 {
		goto b
	}
	Fn4146(m, 16961785, 3069)
	a = m.M
	f = -1
a:
	m.G0 = d + 16
	switch f {
	case 0:
		goto g
	case 1:
		goto h
	default:
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	w = P + 88
	i = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = O
	if i == 0 {
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+4))
	R = *(*int32)(unsafe.Add(a, _consts[144]))
	if R == 2 {
		goto j
	}
	S = 0
	T = m.G0
	g = T - 16
	m.G0 = g
	x = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = S
	y = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = x
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c + 47
	U = *(*int32)(unsafe.Add(a, _consts[144]))
	if U != 2 {
		goto k
	}
	Fn4272(m, y)
	a = m.M
	V = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = x
	W = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if W == V {
		goto d
	}
	Fn8558(m)
	a = m.M
d:
	m.G0 = g + 16
j:
	X = *(*int32)(unsafe.Add(a, _consts[145]))
	if Q != X {
		goto l
	}
	Fn8565(m, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(p)
	m.G0 = c + 48
	return
e:
	l = c + 8
	af = *(*int64)(unsafe.Add(a, uint32(l)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = af
	ag = *(*int64)(unsafe.Add(a, uint32(l)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ag
	ah = *(*int64)(unsafe.Add(a, uint32(l)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ai
	p = 1
	goto c
i:
	C = 8
	h = c + C
	k = Fn12721(m, C)
	a = m.M
	if k != 0 {
		goto m
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	j = c + 8
	A = 0
	Z = m.G0
	B = 48
	b = Z - B
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(A)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(A)
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(aa)
	Fn11410(m, b+36, b+47)
	a = m.M
	ab = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(j))) = ae
	m.G0 = b + B
	goto e
g:
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(z)
	p = z
	goto c
h:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(Y)
	p = 0
	goto c
b:
	J = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if J != 20226624 {
		goto n
	}
	q = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	if q != -1 {
		v = q
		goto f
	}
n:
	r = Fn2164(m, l2)
	a = m.M
	if r != -1 {
		v = r
		goto f
	}
	e = Fn4124(m)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(e+4)))
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if K == s {
		goto o
	}
	Fn4104(m, e)
	a = m.M
	f = -1
	goto a
f:
	N = Fn2441(m, l1, l2, v, d+12)
	a = m.M
	f = N
	goto a
o:
	*(*int32)(unsafe.Add(a, uint32(d))) = l2
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e
	L = Fn4102(m, s, 17038208, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < t {
		f = -1
		goto a
	}
	o = -1
	u = t + o
	*(*int32)(unsafe.Add(a, uint32(e))) = u
	if u != 0 {
		f = o
		goto a
	}
	Fn2143(m, e)
	a = m.M
	f = o
	goto a
k:
	Fn11405(m, g+4)
	a = m.M
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(k))) = 19766508
	D = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+28)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(D)
	goto e
}
func Fn8880(m *base.Module, l0 int32) {
	a := m.M
	var c, j, d, k, e, f, l, g, n, o, h, p, q, r, w, x int32
	var s, t, y int32
	var z, i, A, u, v, b int64
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == 0 {
	} else {
		j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		if j == 0 {
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0)))
			z = *(*int64)(unsafe.Add(a, uint32(d)))
			k = j
			e = d
			f = d + 8
			i = (z ^ -1) & -9187201950435737472
			for {
				if i != 0 {
					h = e
					p = f
					b = i
				} else {
					l = e
					g = f
					for {
						n = g + 8
						o = l + -96
						A = *(*int64)(unsafe.Add(a, uint32(g)))
						u = -9187201950435737472
						v = A & u
						if v == u {
							l = o
							g = n
							continue
						}
						break
						break
					}
					h = o
					p = n
					b = v ^ -9187201950435737472
				}
				q = 0
				r = h + (q-int32(uint32(base.I32_wrap_i64(base.I64_ctz(b)))>>3))*12
				w = *(*int32)(unsafe.Add(a, uint32(r+-12)))
				if w == q {
				} else {
					x = *(*int32)(unsafe.Add(a, uint32(r+-8)))
					Fn12725(m, x)
					a = m.M
				}
				s = k + -1
				if s != 0 {
					k = s
					e = h
					f = p
					i = (b + -1) & b
					continue
				}
				break
				break
			}
		}
		t = c * 12 & -8
		if t+c == -25 {
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l0)))
			Fn12725(m, y-t+-16)
			a = m.M
		}
	}
	return
}
func Fn8963(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn8631(m, b+i, n, s, j, 4, 36)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if t != 1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, u, v)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8566(m, 1, l3)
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
	e = Fn12722(m, l3)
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
func Fn9029(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var f, b, g, h, i, j, k, c, l int32
	var d, e, n int64
	f = m.G0
	b = f - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967296
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if g != 1 {
		goto b
	}
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(h)
	d = 32
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(int32(4630))<<(uint(d)%64) | base.I64_extend_i32_u(l1)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4661))<<(uint(d)%64) | base.I64_extend_i32_u(b+23)
	i = Fn8793(m, b+8, 19619176, 16777511, b+24)
	a = m.M
	if i != 0 {
		goto a
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	n = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = n
	m.G0 = b + 48
	return
a:
	k = m.G0
	c = k - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
	e = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(e)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(e)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4630))<<32 | base.I64_extend_i32_u(l1)
	j = Fn8793(m, b+8, 19619176, 16777560, b+24)
	a = m.M
	if j == 0 {
		goto c
	}
	goto a
	goto a
}
func Fn9199(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, d, r, e, f, s, t, c, g, h, u, i, v, j int32
	var w, k, x, l, y, z, n, o int32
	var A, B, C, D, E, F, G, H, I, J int64
	p = m.G0
	b = p - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19599864
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 11
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 19599853
	q = *(*int32)(unsafe.Add(a, _consts[153]))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = b + 79
	if q != 2 {
		goto b
	}
	n = 20540676
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	o = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = o
	m.G0 = b + 80
	return
e:
	G = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
	o = 1
	goto d
b:
	d = b + 24
	r = 20540672
	e = 64
	f = b + e
	s = 0
	t = m.G0
	c = t - e
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = s
	h = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	A = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = A
	u = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = u
	i = 20540676
	v = *(*int32)(unsafe.Add(a, _consts[153]))
	if v != 2 {
		goto f
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = j
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = i
	Fn4272(m, h)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[146])) = g
	w = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if w == j {
		goto a
	}
	Fn8558(m)
	a = m.M
a:
	m.G0 = c + 64
	y = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if y != 0 {
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+28))
	n = z
	goto c
f:
	Fn8975(m, c+24, r, c)
	a = m.M
	B = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if B == 1 {
		C = *(*int64)(unsafe.Add(a, uint32(c)+56))
		*(*int64)(unsafe.Add(a, uint32(d)+32)) = C
		D = *(*int64)(unsafe.Add(a, uint32(c)+48))
		*(*int64)(unsafe.Add(a, uint32(d)+24)) = D
		E = *(*int64)(unsafe.Add(a, uint32(c)+40))
		*(*int64)(unsafe.Add(a, uint32(d)+16)) = E
		F = *(*int64)(unsafe.Add(a, uint32(c)+32))
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = F
		*(*int32)(unsafe.Add(a, uint32(d))) = 1
		goto a
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	x = *(*int32)(unsafe.Add(a, _consts[154]))
	if x != 0 {
		goto g
	}
	l = k
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	goto a
g:
	l = i
	goto h
}
func Fn9225(m *base.Module, l0 int32) int32 {
	a := m.M
	var y, b, e, z, A, B, C, d, f, l, D, n, o, p, q, r int32
	var s, E, g, h, t, u, v, F, i, j, G, H, w, I, J, K int32
	var c, L, N, O, P, k int32
	var x int64
	_, _ = D, N
	y = m.G0
	b = y - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, _consts[146]))
	if e <= -1 {
		goto d
	}
	z = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = e + 1
	A = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if A == z {
		goto e
	}
	B = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if f == 1 {
		goto f
	}
	l = f
g:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(l)
	if f != 1 {
		goto a
	}
	D = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[156]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[157]))
	E = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, _consts[158])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[156])) = r
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(r)
	g = p
j:
	h = *(*int32)(unsafe.Add(a, uint32(s+g)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto j
	}
	if E == 0 {
		goto a
	}
	Fn12724(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	x = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4679))<<(uint(x)%64) | base.I64_extend_i32_u(l0+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4680))<<(uint(x)%64) | base.I64_extend_i32_u(l0+64)
	Fn8586(m, b+4, 19593510, b+16)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < j {
		goto k
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, H, 16908986)
	a = m.M
	c = G
b:
	if c != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if L != 0 {
			Fn12725(m, i)
			a = m.M
		}
		N = 0
		O = *(*int32)(unsafe.Add(a, _consts[146]))
		*(*int32)(unsafe.Add(a, _consts[146])) = O + -1
		m.G0 = b + 32
		return c
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	P = m.G0
	k = P - 16
	m.G0 = k
	if e != -1 {
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, k+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = B
	goto g
i:
	F = 0
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(F)
	goto a
h:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	if i != 0 {
		w = 0
		I = Fn3049(m, i, j, 1, w, w)
		a = m.M
		c = I
		goto b
	}
	if j == 0 {
		c = 20276568
		goto b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[11]))
	Fn4115(m, K, 16909038)
	a = m.M
	c = J
	goto b
l:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9228(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, c, a, d, e, f, h int32
	g = m.G0
	c = 80
	a = g - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19612076
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 19611692
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19617732
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19614360
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19612768
	d = 19611772
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19611756
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l0 + 36
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = l0 + 38
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = l0 + 32
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l0 + 28
	e = 12
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l0 + e
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 24
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l0 + 37
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	f = 8
	h = Fn9316(m, l1, 19617848, 23, 19617784, f, a+e, f)
	b = m.M
	m.G0 = a + c
	return h
}
func Fn9229(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, c, a, d, e, f, g, i int32
	h = m.G0
	c = 80
	a = h - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19612076
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 19611692
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19617732
	d = 19612768
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	e = 19611772
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19611756
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l0 + 36
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = l0 + 38
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = l0 + 32
	f = 12
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l0 + f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0 + 28
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 24
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l0 + 37
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	g = 8
	i = Fn9316(m, l1, 19620016, 22, 19619952, g, a+f, g)
	b = m.M
	m.G0 = a + c
	return i
}
func Fn9231(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, e, f, g, c, p, q, r, s int32
	var t, u, v, w, x, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 19612835, 18)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = Fn8674(m, b+8, 19612853, 17, b+4, 4685)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if p&128 != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19776083, 1)
				a = m.M
				d = x
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				r = *(*int32)(unsafe.Add(a, uint32(c)+4))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19631645, 2)
				a = m.M
				d = t
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9253(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, e, f, g, c, p, q, r, s int32
	var t, u, v, w, x, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 19619931, 18)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = Fn8674(m, b+8, 19601050, 9, b+4, 4694)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if p&128 != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19776083, 1)
				a = m.M
				d = x
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				r = *(*int32)(unsafe.Add(a, uint32(c)+4))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19631645, 2)
				a = m.M
				d = t
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9285(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, e, f, g, c, p, q, r, s int32
	var t, u, v, w, x, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 19617717, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = Fn8674(m, b+8, 19601588, 7, b+4, 4696)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if p&128 != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19776083, 1)
				a = m.M
				d = x
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				r = *(*int32)(unsafe.Add(a, uint32(c)+4))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19631645, 2)
				a = m.M
				d = t
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9394(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, t, j, k, e, l, n, o, p, q, g, c, f, u int32
	var r, s, v, b, w int32
	h = (l0 + 3) & -4
	if h == l0 {
		k = 0
		goto c
	}
	i = h - l0
	d = 0
d:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d))))
	if t == 0 {
		s = d
		goto a
	}
	j = d + 1
	if i != j {
		d = j
		goto d
	}
	k = i
c:
	e = k
e:
	l = 16843008
	n = l0 + e
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(n+4)))
	q = -2139062144
	if (l-o|o)&(l-p|p)&q != q {
		c = e
		goto f
	}
	g = e + 8
	if uint32(g) <= uint32(l1+-8) {
		e = g
		goto e
	}
	c = g
f:
	if l1 == c {
		goto b
	}
	f = 0
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c+f))))
	if u == 0 {
		goto h
	}
	r = f + 1
	if l1-c != r {
		f = r
		goto g
	}
b:
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 51
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19767437
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19767464
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if s+1 != l1 {
		goto b
	}
	return l0
h:
	s = f + c
	goto a
}
func Fn9523(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, c, k, w, x, y, z, A, B, d, C, D, l, g, E, F int32
	var G, H, e, n, o, I, J, K, L, h, p, N, q, b, O, r int32
	var f, i, s, j, t, u int32
	var P, Q, R, S, T, U, V, W int64
	v = m.G0
	c = v - 48
	m.G0 = c
	k = 4
	w = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&k != 0 {
		goto c
	}
	Fn4146(m, 16962061, 107)
	a = m.M
	d = 0
a:
	if d != 0 {
		goto d
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	l = D + 88
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	if g == 0 {
		goto e
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)+4))
	F = *(*int32)(unsafe.Add(a, _consts[144]))
	if F == 2 {
		goto f
	}
	G = 0
	H = m.G0
	e = H - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = G
	o = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 47
	I = *(*int32)(unsafe.Add(a, _consts[144]))
	if I != 2 {
		goto g
	}
	Fn4272(m, o)
	a = m.M
	J = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = n
	K = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if K == J {
		goto b
	}
	Fn8558(m)
	a = m.M
b:
	m.G0 = e + 16
f:
	L = *(*int32)(unsafe.Add(a, _consts[145]))
	if E == L {
		goto h
	}
	h = c + 8
	p = 0
	N = m.G0
	q = 48
	b = N - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	O = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(O)
	Fn11410(m, b+36, b+47)
	a = m.M
	P = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = R
	S = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = S
	m.G0 = b + q
i:
	j = c + 8
	T = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = T
	U = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	u = 1
j:
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	m.G0 = c + 48
	return
h:
	Fn8565(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = t + 1
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	u = 0
	goto j
c:
	if l2 < 0 {
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 < y {
		goto m
	}
l:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[9]))
	Fn4115(m, A, 16930677)
	a = m.M
	d = z
	goto a
m:
	B = *(*int32)(unsafe.Add(a, uint32(l1+l2<<2+16)))
	d = B
	goto a
e:
	r = 8
	f = c + r
	i = Fn12721(m, r)
	a = m.M
	if i != 0 {
		goto n
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11405(m, e+4)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19766508
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(s)
	goto i
}
func Fn9597(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var l, c, n, o, f, e, p, b, g, q, h, r, i, j, k, s int32
	var t, u, v, d int32
	l = m.G0
	c = l - 16
	m.G0 = c
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if n != 0 {
		v = m.G0
		d = v - 16
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(4666))<<32 | base.I64_extend_i32_u(d+15)
		Fn8589(m, 16780778, d, 19582288)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = -1
		o = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		f = *(*int32)(unsafe.Add(a, uint32(o)+180))
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		p = *(*int32)(unsafe.Add(a, uint32(e)))
		b = *(*int32)(unsafe.Add(a, uint32(p)+4))
		g = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = g + 1
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
		q = Fn8686(m, f, e, c+12)
		a = m.M
		h = q & 255
		if h != 39 {
			i = h
		} else {
			r = Fn8687(m, f, e)
			a = m.M
			i = r & 255
		}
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
		s = *(*int32)(unsafe.Add(a, uint32(l1)))
		t = *(*int32)(unsafe.Add(a, uint32(l1)+8))
		Fn9067(m, l0, i, s, l2, t)
		a = m.M
		u = *(*int32)(unsafe.Add(a, uint32(l1)+4))
		*(*int32)(unsafe.Add(a, uint32(l1)+4)) = u + 1
		m.G0 = c + 16
		return
	}
}
func Fn9636(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, c, b, d, e int32
	var l, f, g, h, i, j int64
	k = m.G0
	c = k - 48
	m.G0 = c
	b = Fn12722(m, 72)
	a = m.M
	if b == 0 {
		Fn11116(m, 72, 8)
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
func Fn9713(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, H, s, b, c, I, d, t, J, u, K, v, w, L, x, f int32
	var N, O, P, g, i, Q, R, e, j, y, S, T, U, z, A, k int32
	var V, h, l, n, B, C, D, o, E, W, F, p, q, G int32
	var X, Y, Z, aa int64
	_ = K
	r = 0
	H = m.G0
	s = 48
	b = H - s
	m.G0 = b
	c = b + 8
	I = m.G0
	d = I - s
	m.G0 = d
	t = *(*int32)(unsafe.Add(a, _consts[143]))
	if t == r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	i = r
c:
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	m.G0 = d + 48
	Q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if Q == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if R == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)+40))
	j = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if j == 0 {
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if y == 0 {
		goto h
	}
	m.T0[y].(func(*base.Module, int32))(m, j)
	a = m.M
h:
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S != 0 {
		Fn12725(m, j)
		a = m.M
	}
a:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	V = *(*int32)(unsafe.Add(a, _consts[143]))
	h = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if k != h {
		goto i
	}
	G = 1
j:
	m.G0 = b + 48
	return G
f:
	J = *(*int32)(unsafe.Add(a, _consts[143]))
	if J != 0 {
		goto d
	}
	u = Fn881(m, 16988856, 1)
	a = m.M
	if u == 0 {
		goto d
	}
	K = 0
	v = *(*int32)(unsafe.Add(a, _consts[143]))
	if v != 0 {
		goto k
	}
	w = u
l:
	*(*int32)(unsafe.Add(a, _consts[143])) = w
d:
	L = 0
	x = *(*int32)(unsafe.Add(a, _consts[143]))
	if x == L {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = x
	i = 0
	goto c
k:
	w = v
	goto l
m:
	f = Fn4124(m)
	a = m.M
	if f == 0 {
		goto n
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, _consts[144]))
	if O == 2 {
		goto o
	}
	Fn8559(m, d+47)
	a = m.M
o:
	P = *(*int32)(unsafe.Add(a, _consts[145]))
	if N == P {
		goto p
	}
	Fn8560(m, d+8, f)
	a = m.M
q:
	g = d + 8
	X = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aa
	i = 1
	goto c
p:
	Fn8565(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8561(m, d+8)
	a = m.M
	goto q
g:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[146]))
	if !(T < U) {
		Fn8596(m, e)
		a = m.M
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
	goto a
i:
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto r
	}
	n = k
s:
	if n != h {
		goto t
	}
	q = 1
e:
	G = base.B2i32(q != 0)
	goto j
b:
	q = p
	goto e
r:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if D < 1 {
		p = C
		goto b
	}
	o = l + 16
	E = D
u:
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if W == h {
		goto v
	}
	F = E + -1
	if F == 0 {
		p = C
		goto b
	}
	o = o + 4
	E = F
	goto u
w:
	p = base.B2i32(h == 20218840)
	goto b
t:
	B = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if B != 0 {
		n = B
		goto s
	}
	goto w
v:
	q = 1
	goto e
}
func Fn9720(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, U, V, W, X, e, l, t, Y, u, v, w, x, y, z, Z int32
	var n, o, A, B, C, aa, ab, p, D, E, ac, f, g, ad, ae, F int32
	var b, G, H, I, J, q, K, af, L, ag, h, ah, i, j, ai, aj int32
	var N, c, O, P, Q, R, r, S, ak, T, al, d, am, an, ao, s int32
	_, _ = Y, am
	k = *(*int32)(unsafe.Add(a, _consts[146]))
	if k <= -1 {
		goto c
	}
	U = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = k + 1
	V = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if V == U {
		goto d
	}
	W = 0
	X = m.G0
	e = X - 16
	m.G0 = e
	l = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if l == 1 {
		goto e
	}
	t = l
f:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(t)
	if l != 1 {
		goto a
	}
	Y = 0
	u = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	v = 1
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(u)
	if u == v {
		goto g
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[156]))
	if x == w {
		goto h
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[157]))
	Z = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, _consts[158])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[156])) = y
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(y)
	n = w
i:
	o = *(*int32)(unsafe.Add(a, uint32(z+n)))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		goto b
	}
	Fn2143(m, o)
	a = m.M
b:
	C = n + 4
	if x<<2 != C {
		n = C
		goto i
	}
	if Z == 0 {
		goto a
	}
	Fn12724(m, z)
	a = m.M
a:
	m.G0 = e + 16
d:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1073741823 < D {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = D + 1
j:
	E = Fn1647(m, ab)
	a = m.M
	if E == 0 {
		goto k
	}
	ac = 0
	f = *(*int32)(unsafe.Add(a, _consts[1]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159])))
	if g == ac {
		goto l
	}
	ad = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[159]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[160]))) = ae + -1
	Fn2196(m, g)
	a = m.M
	b = g
m:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	base.MemoryFill(m, b+16, int32(0), int32(4))
	G = *(*int32)(unsafe.Add(a, _consts[1]))
	H = *(*int32)(unsafe.Add(a, uint32(G+3836)))
	I = H + 4
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	q = b + -8
	*(*int32)(unsafe.Add(a, uint32(J))) = q
	K = b + -4
	af = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = J | af&3
	L = G + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	*(*int32)(unsafe.Add(a, uint32(I))) = q
	h = b
n:
	if h == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = E
	ah = 0
	i = *(*int32)(unsafe.Add(a, _consts[1]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161])))
	if j == ah {
		goto p
	}
	ai = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[161]))) = ai
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[162]))) = aj + -1
	Fn2196(m, j)
	a = m.M
	c = j
q:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(8))
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	P = *(*int32)(unsafe.Add(a, uint32(O+3836)))
	Q = P + 4
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	r = c + -8
	*(*int32)(unsafe.Add(a, uint32(R))) = r
	S = c + -4
	ak = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = R | ak&3
	T = O + 3824
	al = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = al + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = P
	*(*int32)(unsafe.Add(a, uint32(Q))) = r
	d = c
r:
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = h
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
		am = 0
		an = *(*int32)(unsafe.Add(a, _consts[146]))
		*(*int32)(unsafe.Add(a, _consts[146])) = an + -1
		return d
	}
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	ao = m.G0
	s = ao - 16
	m.G0 = s
	if k != -1 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, s+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = W
	goto f
h:
	aa = 0
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(aa)
	goto a
g:
	Fn10196(m, e+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h = 0
	goto n
l:
	F = Fn4221(m, 20217248, 1)
	a = m.M
	if F != 0 {
		b = F
		goto m
	}
	goto t
u:
	d = 0
	goto r
p:
	N = Fn4221(m, 20217248, 2)
	a = m.M
	if N != 0 {
		c = N
		goto q
	}
	goto u
s:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9802(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, d, a, c, e, f, g, h, j int32
	i = m.G0
	d = 80
	a = i - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19613444
	e = 19614000
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 31
	f = 19611692
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 29
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19612024
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19613984
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 30
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19613968
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	g = 12
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + g
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	h = 8
	j = Fn9316(m, l1, 19614096, 18, 19614032, h, a+g, h)
	b = m.M
	m.G0 = a + d
	return j
}
func Fn9832(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var i, d, a, c, e, f, g, h, j int32
	i = m.G0
	d = 80
	a = i - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19612076
	e = 19611692
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 29
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19615252
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19611772
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c
	f = 19611756
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19611944
	g = 12
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + g
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + 30
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	h = 8
	j = Fn9316(m, l1, 19620724, 21, 19620660, h, a+g, h)
	b = m.M
	m.G0 = a + d
	return j
}
func Fn9886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, e, f, g, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, l1, l2)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	o = Fn8674(m, b+8, l3, l4, l5, l6)
	a = m.M
	p = Fn8674(m, o, l7, l8, l9, l10)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19776083, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19631645, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9937(m *base.Module, l0 int32) {
	a := m.M
	var b, d, j, e, k, f, l, g, n, o, h, p, q, v, w, r int32
	var s int32
	var x, i, y, t, u, c int64
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	if b == 0 {
	} else {
		d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if d == 0 {
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if j == 0 {
			} else {
				x = *(*int64)(unsafe.Add(a, uint32(b)))
				e = b
				k = j
				f = b + 8
				i = (x ^ -1) & -9187201950435737472
				for {
					if i != 0 {
						h = e
						p = f
						c = i
					} else {
						l = e
						g = f
						for {
							n = g + 8
							o = l + -128
							y = *(*int64)(unsafe.Add(a, uint32(g)))
							t = -9187201950435737472
							u = y & t
							if u == t {
								l = o
								g = n
								continue
							}
							break
							break
						}
						h = o
						p = n
						c = u ^ -9187201950435737472
					}
					q = h - base.I32_wrap_i64(base.I64_ctz(c))<<1&240
					v = *(*int32)(unsafe.Add(a, uint32(q+-16)))
					if v == 0 {
					} else {
						w = *(*int32)(unsafe.Add(a, uint32(q+-12)))
						Fn12725(m, w)
						a = m.M
					}
					r = k + -1
					if r != 0 {
						e = h
						k = r
						f = p
						i = (c + -1) & c
						continue
					}
					break
					break
				}
			}
			s = d << 4
			if s+d == -25 {
			} else {
				Fn12725(m, b-s+-16)
				a = m.M
			}
		}
	}
	return
}
func Fn10051(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, b, i, j, g, t, d, e, f, u, k, l, n, v, c, h int32
	var o, w, x, y, p, q int32
	var r, z int64
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	r = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4657))<<(uint(r)%64) | base.I64_extend_i32_u(l3)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(r)%64) | base.I64_extend_i32_u(b+8)
	i = 16780481
	j = 16
	g = b + j
	t = m.G0
	d = t - j
	m.G0 = d
	if g&1 == 0 {
		goto b
	}
	e = Fn12721(m, 8)
	a = m.M
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(g) >> 1)
	k = 19579128
	l = e
d:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	m.G0 = d + 16
	v = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if v == 0 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l3)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if o == 0 {
		goto f
	}
	m.T0[o].(func(*base.Module, int32))(m, h)
	a = m.M
f:
	w = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if w != 0 {
		Fn12725(m, h)
		a = m.M
	}
a:
	m.G0 = b + 32
	return
g:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8586(m, d+4, i, g)
	a = m.M
	f = Fn12721(m, 12)
	a = m.M
	if f == 0 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	z = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = z
	k = 19579144
	l = f
	goto d
e:
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[146]))
	if !(x < y) {
		Fn8596(m, c)
		a = m.M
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
	goto a
}
func Fn10084(m *base.Module) {
	a := m.M
	var x, b, y, z, A, i, B, C, e, D, j, k, E, F, G, H int32
	var d, f, l, I, n, o, p, q, r, s, J, g, h, t, u, v int32
	var K, L, c, w int32
	_, _, _ = z, D, I
	x = m.G0
	b = x - 16
	m.G0 = b
	y = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if y == 3 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 20505440
	Fn10195(m, b+8)
	a = m.M
d:
	z = 0
	A = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	i = 1
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(i)
	if A != i {
		goto a
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = B
	e = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4763(m, e)
	a = m.M
	D = 0
	j = int32(*(*uint8)(unsafe.Add(a, _consts[164])))
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[164])) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(j)
	if j == k {
		goto e
	}
	if e != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	L = m.G0
	c = L - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 17064835
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 15
	w = 20103944
	Fn9153(m, 0, c+8, w, c+12, w, 20104814, 65, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return
g:
	E = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = C
	F = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if F == E {
		goto a
	}
	G = 0
	H = m.G0
	d = H - 16
	m.G0 = d
	f = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if f == 1 {
		goto h
	}
	l = f
i:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(l)
	if f != 1 {
		goto b
	}
	I = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto j
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[156]))
	if q == p {
		goto k
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[157]))
	J = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, _consts[158])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[156])) = r
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(r)
	g = p
l:
	h = *(*int32)(unsafe.Add(a, uint32(s+g)))
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if u != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	v = g + 4
	if q<<2 != v {
		g = v
		goto l
	}
	if J == 0 {
		goto b
	}
	Fn12724(m, s)
	a = m.M
b:
	m.G0 = d + 16
	goto a
f:
	Fn4780(m, e)
	a = m.M
	goto g
h:
	l = G
	goto i
k:
	K = 0
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(K)
	goto b
j:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10195(m *base.Module, l0 int32) {
	a := m.M
	var g, b, e, f, h, c, i, d, j, k, l int32
	var n, o, p, q, r, s int64
	g = m.G0
	b = g - 48
	m.G0 = b
	e = int32(*(*uint8)(unsafe.Add(a, _consts[163])))
	if uint32(e) < 2 {
		goto b
	}
	switch e + -2 {
	default:
	case 1:
		goto a
	}
	i = m.G0
	d = i - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19764202
	j = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(j)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19765716
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 48
	return
c:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	m.T0[k].(func(*base.Module, int32))(m, b)
	a = m.M
	n = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = n
	o = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = o
	p = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = p
	q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q
	r = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c))) = s
	l = 3
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(l)
	goto a
b:
	f = 0
	h = 2
	*(*uint8)(unsafe.Add(a, _consts[163])) = uint8(h)
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = f
	if c == f {
		goto d
	}
	if e != 1 {
		goto c
	}
	Fn8589(m, 20105324, 93, 20105372)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8668(m, 19632748, 43, 19764544)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10274(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, b, d, e, i, f, j, k, c, g int32
	var l, n, o, p, q int64
	h = m.G0
	b = h - 48
	m.G0 = b
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+14)))
	if d == 2 {
		goto c
	}
	e = d
d:
	Fn10066(m, b+8, l2, e&1)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if i == -1 {
		goto e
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
	if j&1 != 0 {
		goto h
	}
	c = 20151784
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
	c = 20151768
	goto i
}
func Fn10340(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var p, b, i, j, k, f, d, q, c, g, l, r, n, h, s, t int32
	var u, v, w, o, e int32
	var x, y, z, A int64
	p = m.G0
	b = p - 16
	m.G0 = b
	Fn9683(m, b, l2)
	a = m.M
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(l2))) = j
	if j != 0 {
		goto a
	}
	Fn2143(m, l2)
	a = m.M
a:
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	if k == -1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if f != k {
		goto b
	}
	d = l1 + 56
	q = m.G0
	c = q - 16
	m.G0 = c
	g = 4
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	r = *(*int32)(unsafe.Add(a, uint32(d)+4))
	n = l << 1
	if uint32(g) < uint32(n) {
		goto e
	}
	h = g
f:
	Fn8631(m, c+g, l, r, h, 8, 16)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if s != 1 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, t, u)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8566(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	base.MemoryCopy(m, l0, l1, int32(72))
	m.G0 = b + 16
	return
d:
	e = Fn12722(m, 48)
	a = m.M
	if e == 0 {
		goto h
	}
	z = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = z
	A = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = A
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = 3
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(l1)+64)) = f + 1
	w = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	o = w + f<<4
	x = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(o))) = x
	y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = y
	goto c
e:
	h = n
	goto f
g:
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = v
	m.G0 = c + 16
	goto b
}
func Fn10348(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, c, i, d, e, b, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if h != -2 {
		Fn10453(m, l0, l1, l2)
		a = m.M
		return
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if c != 0 {
		goto b
	}
	e = 1
a:
	b = Fn12722(m, 72)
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
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn8566(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	d = Fn12722(m, c)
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
func Fn10416(m *base.Module, l0 int32) {
	a := m.M
	var n, c, d, f, g, h, i, o, b, e, j, p, q, r, k, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n != 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i == 0 {
		Fn2143(m, c)
		a = m.M
		return
	}
a:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if e == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto e
	}
	m.T0[j].(func(*base.Module, int32))(m, e)
	a = m.M
e:
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if p == 0 {
		goto a
	}
	Fn12725(m, e)
	a = m.M
	return
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[146]))
	if !(q < r) {
		Fn8596(m, b)
		a = m.M
		return
	}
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
	goto a
}
func Fn10445(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
	Fn10757(m, b, l2, b+40)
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
func Fn10480(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, j, e, d, f, g, k, h, l, b, n, o, p, q int32
	i = m.G0
	c = i - 112
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j != 2 {
		goto c
	}
	e = 8
	d = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Fn10484(m, c+e, d+e)
	a = m.M
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < f {
		goto b
	}
	g = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	if g != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	base.MemoryCopy(m, l0, c+8, int32(104))
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	if k == 2 {
		goto d
	}
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+84)))
	if uint32(h) < 2 {
		goto a
	}
	switch h + -2 {
	default:
	case 1:
		goto e
	}
	l = m.G0
	b = l - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 121
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 20104436
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 20104496
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8589(m, 19780656, 81, 19617292)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 112
	return l0
e:
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+84)) = uint8(o)
	p = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if 4294967293 < uint32(p+-1) {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	Fn12725(m, q)
	a = m.M
	goto a
	goto a
}
func Fn10555(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn8631(m, b+i, l, p, j, 8, 16)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 1 {
		goto h
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, r, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8566(m, 8, 48)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8566(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	d = Fn12722(m, l3)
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
	c = Fn12722(m, 48)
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
func Fn10570(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, b, i, j, k, x, y, e, z, A, l, n, o, B, C, f int32
	var D, E, p, q, c, F, d, g, r, G, H, I, s, t, J, K int32
	var h, L, N, u, v int32
	var O, P int64
	w = m.G0
	b = w - 32
	m.G0 = b
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 < i {
		goto e
	}
	j = 44
f:
	switch j {
	default:
	case 2, 12:
		goto g
	case 52:
		goto h
	case 58, 59:
		goto i
	case 61:
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if t == -1 {
		goto a
	}
	switch t {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
a:
	m.G0 = b + 32
	return
j:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l3
	O = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(b))) = O
	P = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 31
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)+4))
	if c == -1 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	d = F
m:
	if d == 0 {
		goto d
	}
	if d <= -1 {
		goto n
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if g == d {
		goto o
	}
	r = g
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if g != d {
		d = g
		goto m
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if G != 3 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(b)+20))
	Fn10570(m, l0, H+8, b, I)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s + -1
	if s != 1 {
		goto q
	}
	Fn9747(m, c)
	a = m.M
q:
	goto a
i:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	o = *(*int32)(unsafe.Add(a, uint32(l2)))
	if o == -1 {
		goto b
	}
	switch o {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
b:
	goto a
h:
	Fn10744(m, l0, l1+4, l2, l3)
	a = m.M
	goto a
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967295
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if k == -1 {
		goto c
	}
	switch k {
	case 0:
		goto t
	case 1:
		goto u
	default:
	}
c:
	goto a
e:
	j = i + -3
	goto f
u:
	e = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[146]))
	if z < A {
		goto v
	}
	Fn8596(m, e)
	a = m.M
	goto c
t:
	x = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if x == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12724(m, y)
	a = m.M
	goto c
v:
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
	goto c
s:
	f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[146]))
	if D < E {
		goto w
	}
	Fn8596(m, f)
	a = m.M
	goto b
r:
	B = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if B == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12724(m, C)
	a = m.M
	goto b
w:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
	goto b
d:
	Fn8619(m, 19582696)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	Fn8921(m, 19601388)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	r = d + 1
	goto p
l:
	h = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[146]))
	if L < N {
		goto x
	}
	Fn8596(m, h)
	a = m.M
	goto a
k:
	J = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if J == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Fn12724(m, K)
	a = m.M
	goto a
x:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto a
	}
	Fn2143(m, h)
	a = m.M
	goto a
}
func Fn10654(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var c, e, b, d, f int32
	if l4 != 0 {
		goto c
	}
	e = 1
a:
	b = Fn12722(m, 72)
	a = m.M
	if b == 0 {
		goto d
	}
	if l2 == 0 {
		f = 1
		goto b
	}
	d = Fn12722(m, l2)
	a = m.M
	if d == 0 {
		goto e
	}
	if l2 == 0 {
		f = d
		goto b
	}
	base.MemoryCopy(m, d, l1, l2)
	f = d
b:
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -2147483634
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	return
e:
	Fn8566(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn8566(m, 1, l4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	c = Fn12722(m, l4)
	a = m.M
	if c == 0 {
		goto f
	}
	if l4 == 0 {
		e = c
		goto a
	}
	base.MemoryCopy(m, c, l3, l4)
	e = c
	goto a
}
func Fn10666(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	var g, h, i, j, k int64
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
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(e)
	g = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, _consts[167]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, _consts[168]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, _consts[169]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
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
func Fn10668(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	var g, h, i, j, k int64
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
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(e)
	g = *(*int64)(unsafe.Add(a, _consts[170]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[171]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, _consts[172]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, _consts[173]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, _consts[174]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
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
func Fn10669(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, c, d, e, f int32
	var h, i, j, k, l int64
	g = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+37)) = uint8(g)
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
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(e)
	h = *(*int64)(unsafe.Add(a, _consts[175]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, _consts[176]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, _consts[177]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, _consts[178]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, _consts[179]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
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
func Fn10670(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	var g, h, i, j, k int64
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
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(e)
	g = *(*int64)(unsafe.Add(a, _consts[180]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[181]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, _consts[182]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, _consts[183]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, _consts[184]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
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
func Fn10671(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	var g, h, i, j, k int64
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
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(e)
	g = *(*int64)(unsafe.Add(a, _consts[185]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[186]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, _consts[187]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, _consts[188]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, _consts[189]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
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
func Fn10672(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var b, c, d, e, f int32
	var g, h, i, j, k int64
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
	e = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(e)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	f = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(e)
	g = *(*int64)(unsafe.Add(a, _consts[190]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = g
	h = *(*int64)(unsafe.Add(a, _consts[191]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = h
	i = *(*int64)(unsafe.Add(a, _consts[192]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = i
	j = *(*int64)(unsafe.Add(a, _consts[193]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = j
	k = *(*int64)(unsafe.Add(a, _consts[194]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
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
func Fn10694(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var e, f, b, c, d, g int32
	var h, i, j, k, l int64
	_ = g
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((e+-1)&255) {
		goto b
	}
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(f)
b:
	b = Fn12722(m, 72)
	a = m.M
	if b == 0 {
		goto c
	}
	if l2 == 0 {
		d = 1
		goto a
	}
	c = Fn12722(m, l2)
	a = m.M
	if c == 0 {
		goto d
	}
	if l2 == 0 {
		d = c
		goto a
	}
	base.MemoryCopy(m, c, l1, l2)
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	g = 0
	h = *(*int64)(unsafe.Add(a, _consts[195]))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
	i = *(*int64)(unsafe.Add(a, _consts[196]))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
	j = *(*int64)(unsafe.Add(a, _consts[197]))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
	k = *(*int64)(unsafe.Add(a, _consts[198]))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
	l = *(*int64)(unsafe.Add(a, _consts[199]))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
	return
d:
	Fn8566(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10820(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var g, b, h, i, d, j, e, k, c int32
	var l, n, f int64
	g = m.G0
	b = g - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 19619176
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b + 16
	h = Fn8808(m, b+28, l1, l2)
	a = m.M
	if h != 0 {
		k = m.G0
		c = k - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 47
		f = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(f)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(f)%64) | base.I64_extend_i32_u(c)
		Fn8589(m, 16780435, c+16, 20091028)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+24))
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
		l = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(b))) = l
		d = Fn12722(m, 12)
		a = m.M
		if d == 0 {
			Fn11116(m, 12, 4)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(b)+8))
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
			n = *(*int64)(unsafe.Add(a, uint32(b)))
			*(*int64)(unsafe.Add(a, uint32(d))) = n
			e = 0
			*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(e)
			*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19579176
			*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
			*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
			*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e)
			m.G0 = b + 48
			return
		}
	}
}
func Fn10950(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, f, D, E, F, G, d, g, l, H, n, o, p, q, r int32
	var s, I, h, i, t, u, v, J, w, K, L, N, j, x, O, P int32
	var y, e, z, A, Q, c, R, S, B, T, U, V, k int32
	_, _ = H, T
	C = m.G0
	b = C - 48
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, _consts[146]))
	if f <= -1 {
		goto d
	}
	D = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = f + 1
	E = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if E == D {
		goto e
	}
	F = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	g = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if g == 1 {
		goto f
	}
	l = g
g:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(l)
	if g != 1 {
		goto b
	}
	H = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[156]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[157]))
	I = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, _consts[158])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[156])) = r
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(r)
	h = p
j:
	i = *(*int32)(unsafe.Add(a, uint32(s+h)))
	t = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < t {
		goto c
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = u
	if u != 0 {
		goto c
	}
	Fn2143(m, i)
	a = m.M
c:
	v = h + 4
	if q<<2 != v {
		h = v
		goto j
	}
	if I == 0 {
		goto b
	}
	Fn12724(m, s)
	a = m.M
b:
	m.G0 = d + 16
e:
	w = 8
	Fn10951(m, b+w, l0+w)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if K != 0 {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = L
l:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = U + -1
	m.G0 = b + 48
	return B
d:
	V = m.G0
	k = V - 16
	m.G0 = k
	if f != -1 {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, k+8, 19765900)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = F
	goto g
i:
	J = 0
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(J)
	goto b
h:
	Fn10196(m, d+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	N = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if N != 1 {
		goto n
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+40))
	x = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if x != 0 {
		goto o
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	y = P + 88
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	if e == O {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	if A != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
a:
	B = 0
	goto l
o:
	R = *(*int32)(unsafe.Add(a, uint32(j+4)))
	S = *(*int32)(unsafe.Add(a, uint32(j+12)))
	Fn8562(m, x, R, S)
	a = m.M
	goto a
n:
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765564
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(c)
	Fn8589(m, 16780778, c+8, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	Fn8589(m, 19765916, 125, 19765980)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11020(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, e, v, d, w, b, f, o, x, p, g, q, y, z, A, B int32
	var C, h, i, D, E, c, j, r, F, s, k, G, H, I, J, K int32
	var l, L, t, u int32
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 65536 <= uint32(n) {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != v {
		goto a
	}
	d = l0 + 12
	w = m.G0
	b = w - 16
	m.G0 = b
	f = 4
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	p = o << 1
	if uint32(f) < uint32(p) {
		goto d
	}
	g = f
e:
	q = 4
	Fn11023(m, b+f, o, x, g, q, q)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y != 1 {
		goto f
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	Fn8629(m, z, A)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8566(m, 1, l2)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8589(m, 19622084, 111, 19622140)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(C+e<<2))) = n
	h = Fn12722(m, l2)
	a = m.M
	if h == 0 {
		goto g
	}
	if l2 == 0 {
		goto h
	}
	base.MemoryCopy(m, h, l1, l2)
h:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i != D {
		goto b
	}
	E = m.G0
	c = E - 16
	m.G0 = c
	j = 4
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	s = r << 1
	if uint32(j) < uint32(s) {
		goto i
	}
	k = j
j:
	Fn11023(m, c+j, r, F, k, 4, 12)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G != 1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, H, I)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto a
d:
	g = p
	goto e
f:
	B = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = B
	m.G0 = b + 16
	goto l
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = i + 1
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = K + i*12
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(l))) = l2
	L = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = L + l2
	t = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(t) < uint32(l2) {
		goto m
	}
	u = l2
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = u
	return
i:
	k = s
	goto j
k:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = J
	m.G0 = c + 16
	goto b
m:
	u = t
	goto n
}
func Fn11023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var q, c, e, j, b, r, k, l, f, s, t, d, n, o, g, h int32
	var i int32
	var p int64
	q = m.G0
	c = q - 16
	m.G0 = c
	e = 1
	j = 4
	p = base.I64_extend_i32_u(l5) * base.I64_extend_i32_u(l3)
	if base.I32_wrap_i64(int64(uint64(p)>>32)) == 0 {
		goto f
	}
	g = 0
	h = e
	i = j
a:
	*(*int32)(unsafe.Add(a, uint32(l0+i))) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = c + 16
	return
f:
	b = base.I32_wrap_i64(p)
	if !(uint32(b) <= uint32(-2147483648-l4)) {
		g = 0
		h = e
		i = j
		goto a
	}
	if l1 == 0 {
		goto g
	}
	r = Fn12727(m, l2, b)
	a = m.M
	d = r
b:
	if d != 0 {
		n = d
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l4
	o = e
i:
	g = b
	h = o
	i = 8
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	o = 0
	goto i
g:
	if b == 0 {
		n = l4
		goto c
	}
	if uint32(l4) <= uint32(b) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	if 1 < uint32(base.I32_popcnt(int32(1))) {
		l = 28
		goto d
	}
	if uint32(b) <= 4294967228 {
		goto k
	}
	f = 48
e:
	if f != 0 {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d = s
	goto b
j:
	t = Fn12722(m, b)
	a = m.M
	d = t
	goto b
d:
	f = l
	goto e
l:
	if k != 0 {
		goto m
	}
	f = 48
	goto e
k:
	k = Fn12730(m, 16, b)
	a = m.M
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = k
	l = 0
	goto d
}
func Fn11051(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, e, f, g, c, p, q, r, s int32
	var t, u, v, w, x, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 19624873, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = Fn8674(m, b+8, 19624825, 5, b+4, 4869)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if p&128 != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19776083, 1)
				a = m.M
				d = x
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				r = *(*int32)(unsafe.Add(a, uint32(c)+4))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19631645, 2)
				a = m.M
				d = t
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11072(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var p, d, i, g, q, r, s, t, j, h, k, e, u, b, v, c int32
	var w, l int32
	var f, n, o int64
	p = m.G0
	d = p - 16
	m.G0 = d
	if uint32(l5) < uint32(l4) {
		goto a
	}
	if uint32(l3) < uint32(l5) {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	i = l5 - l4
	g = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	if uint32(i) < uint32(g) {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	m.T0[r].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32))(m, d, l1, d+8, l2+l4, i, q, g)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)+4))
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	j = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if t&1 == j {
		goto c
	}
	h = s + l4
	k = h + g
	if uint32(k) < uint32(h) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	l = 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l
c:
	m.G0 = d + 16
	return
d:
	v = m.G0
	c = v - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19768424
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19768460
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = 0
	goto e
a:
	e = 19624768
	u = m.G0
	b = u - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto f
	}
	if uint32(l3) < uint32(l5) {
		goto g
	}
	f = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = f | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	o = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	n = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = n | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = n | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11082(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var x, n, h, o, y, b, z, g, i, p, q, A, j, B, C, f int32
	var k, r, D, s, l, t, E, F, G, H, I, J, c, K, d, L int32
	var u, N, e int32
	var v, w int64
	x = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	n = int32(uint32(l1) >> (uint(x) % 32))
	if uint32(n) < 2 {
		goto c
	}
	if l4 == 0 {
		goto d
	}
	h = n + -2
	o = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if uint32(o) <= uint32(h) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b = y + h*12
	z = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	g = l4
	i = z + 4
f:
	if uint32(l3) <= uint32(g) {
		u = g
		goto a
	}
	p = l2 + g<<3
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if j != B {
		goto b
	}
	C = m.G0
	f = C - 16
	m.G0 = f
	k = 4
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	s = r << 1
	if uint32(k) < uint32(s) {
		goto g
	}
	l = k
h:
	t = 4
	Fn11023(m, f+k, r, D, l, t, t)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if E != 1 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	Fn8629(m, F, G)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	N = m.G0
	e = N - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = u
	w = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = w | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = w | base.I64_extend_i32_u(e+12)
	Fn8589(m, 16778292, e+16, 19622020)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	K = m.G0
	d = K - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 73
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19621572
	L = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19621608
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if uint32(l3) <= uint32(l4) {
		u = l4
		goto a
	}
	J = m.G0
	c = J - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	v = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = v | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = v | base.I64_extend_i32_u(c+12)
	Fn8589(m, 16778292, c+16, 19621624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8668(m, 19632748, 43, 19621640)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	return
b:
	I = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(I+j<<2))) = A
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + 1
	if q != 0 {
		g = q
		i = i + 4
		goto f
	}
	goto j
g:
	l = s
	goto h
i:
	H = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	m.G0 = f + 16
	goto b
}
func Fn11207(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, z, j, A, B, C, k, l, c, D, d, E, n, F, f, o int32
	var p, q, r, G, H, g, I, s, t, J, h, K, L, u, b, v int32
	var N, O, P, Q, R, e, S, T, w, x, U, V, y int32
	i = l2 + -65438
	if 1 < uint32(i) {
		goto d
	}
	if l1&1 != 0 {
		goto e
	}
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if z != 0 {
		goto f
	}
	j = 65535
g:
	if uint32(l2) <= uint32(j) {
		goto h
	}
	A = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if uint32(A) <= uint32(l2) {
		goto i
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if B != 0 {
		goto j
	}
	k = 1020
k:
	l = int32(uint32(l2)>>14) + k
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(l) < uint32(c) {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = D + -1
a:
	e = b
b:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(e) < uint32(T) {
		goto m
	}
	w = l3
n:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
e:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55304
	if i != 0 {
		goto p
	}
	y = 12441
q:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	return
i:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = R + -2
	goto b
h:
	v = int32(uint32(l2) >> 6)
	N = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(v) < uint32(N) {
		goto r
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = O + -1
	goto b
f:
	j = 4095
	goto g
c:
	b = u + l2&15
	goto a
s:
	h = 1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(d+g<<(uint(h)%32)))))
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+t<<(uint(h)%32)))))
	u = K<<(uint(s<<(uint(h)%32)+2)%32)&196608 | L
	goto c
t:
	Fn8668(m, 19759080, 93, 19759176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	C = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if uint32(C) <= uint32(l2) {
		goto t
	}
	k = 64
	goto k
l:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	E = int32(*(*uint16)(unsafe.Add(a, uint32(d+l<<1))))
	n = int32(uint32(l2)>>9)&31 + E
	if !(uint32(n) < uint32(c)) {
		F = *(*int32)(unsafe.Add(a, uint32(l3)+20))
		b = F + -1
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
	G = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = G + -1
	goto a
u:
	g = int32(uint32(o)>>3) | f&24 + q&32767
	if uint32(g) < uint32(c) {
		goto w
	}
	I = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = I + -1
	goto a
v:
	H = int32(*(*uint16)(unsafe.Add(a, uint32(d+r<<1))))
	u = H
	goto c
w:
	s = f & 7
	t = s + g + 1
	if uint32(t) < uint32(c) {
		goto s
	}
	J = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = J + -1
	goto a
r:
	P = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(P+v<<1))))
	e = l2&63 + Q
	goto b
o:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	return
m:
	w = S + e<<2
	goto n
p:
	y = 12442
	goto q
}
func Fn11242(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, z, j, k, A, B, C, D, E, F, G, l, n, c, H, d int32
	var I, o, J, f, p, q, r, s, K, L, g, N, t, u, O, h int32
	var P, Q, v, b, R, e, S, T, w, x, U, V, y int32
	i = l2 + -65438
	if 1 < uint32(i) {
		goto d
	}
	if l1&1 != 0 {
		goto e
	}
d:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if z != 0 {
		goto f
	}
	j = 65535
g:
	if uint32(j) < uint32(l2) {
		goto h
	}
	k = int32(uint32(l2) >> 6)
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(k) < uint32(A) {
		goto i
	}
	B = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = B + -1
b:
	S = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	T = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(e) < uint32(T) {
		goto j
	}
	w = l3
k:
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	if x != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	return
e:
	V = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 55304
	if i != 0 {
		goto m
	}
	y = 12441
n:
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	return
h:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if uint32(E) <= uint32(l2) {
		goto o
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+44)))
	if F != 0 {
		goto p
	}
	l = 1020
q:
	n = int32(uint32(l2)>>14) + l
	c = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if uint32(n) < uint32(c) {
		goto r
	}
	H = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = H + -1
a:
	e = b
	goto b
f:
	j = 4095
	goto g
i:
	C = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	D = int32(*(*uint16)(unsafe.Add(a, uint32(C+k<<1))))
	e = l2&63 + D
	goto b
o:
	R = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	e = R + -2
	goto b
c:
	b = v + l2&15
	goto a
s:
	h = 1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(d+g<<(uint(h)%32)))))
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(d+u<<(uint(h)%32)))))
	v = P<<(uint(t<<(uint(h)%32)+2)%32)&196608 | Q
	goto c
t:
	Fn8668(m, 19759080, 93, 19759176)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+28))
	if uint32(G) <= uint32(l2) {
		goto t
	}
	l = 64
	goto q
r:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	I = int32(*(*uint16)(unsafe.Add(a, uint32(d+n<<1))))
	o = int32(uint32(l2)>>9)&31 + I
	if !(uint32(o) < uint32(c)) {
		J = *(*int32)(unsafe.Add(a, uint32(l3)+20))
		b = J + -1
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
	K = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = K + -1
	goto a
u:
	g = int32(uint32(p)>>3) | f&24 + r&32767
	if uint32(g) < uint32(c) {
		goto w
	}
	N = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = N + -1
	goto a
v:
	L = int32(*(*uint16)(unsafe.Add(a, uint32(d+s<<1))))
	v = L
	goto c
w:
	t = f & 7
	u = t + g + 1
	if uint32(u) < uint32(c) {
		goto s
	}
	O = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	b = O + -1
	goto a
l:
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	*(*int32)(unsafe.Add(a, uint32(l0))) = l2
	return
j:
	w = S + e<<2
	goto k
m:
	y = 12442
	goto n
}
func Fn11443(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var x, b, e, y, k, g, z, c, A, B, C, D, l, n, E, F int32
	var h, G, i, o, d, p, q, H, I, J, K, L, N, O, r, P int32
	var s, Q, t, f, u, v int32
	var R, j, w, S, T, U, V, W, X, Y, Z int64
	x = m.G0
	b = x - 64
	m.G0 = b
	e = Fn12722(m, 12)
	a = m.M
	if e != 0 {
		goto e
	}
	Fn11116(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = y
	R = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e))) = R
	k = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+28)) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19766492
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	g = 1
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(k)
	z = m.G0
	c = z - 16
	m.G0 = c
	A = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(g)
	if A != g {
		goto b
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = B
	D = Fn4271(m)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = 1
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	if l == n {
		goto f
	}
	Fn4272(m, D)
	a = m.M
	E = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = C
	F = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if F == E {
		goto b
	}
	Fn8558(m)
	a = m.M
b:
	j = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = j
	h = *(*int32)(unsafe.Add(a, _consts[200]))
	if 2 < uint32(h) {
		goto h
	}
	G = Fn11389(m, h)
	a = m.M
	d = G
i:
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = p + -1
	w = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if p != 1 {
		goto j
	}
	Fn11390(m, d)
	a = m.M
j:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = w
	if j == w {
		goto k
	}
g:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(q)
	H = *(*int32)(unsafe.Add(a, _consts[146]))
	*(*int32)(unsafe.Add(a, _consts[146])) = q
	I = Fn4271(m)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if J == 3 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	Fn11403(m, b+28, c+8)
	a = m.M
l:
	Fn4272(m, I)
	a = m.M
	K = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = H
	L = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if L == K {
		goto m
	}
	Fn8558(m)
	a = m.M
m:
	N = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if N != 1 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if O != 0 {
		goto c
	}
	m.G0 = c + 16
	S = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = S
	T = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = T
	U = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = V
	r = 32
	P = Fn10257(m, b+r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(s+r))) = uint8(Q)
	t = s + 28
	f = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = P
	if f == 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < u {
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = v
	if v != 0 {
		goto a
	}
	Fn2143(m, f)
	a = m.M
a:
	W = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	m.G0 = b + 64
	return
c:
	Fn8668(m, 19780656, 40, 19765548)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn11404(m, c, c+8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn10196(m, c+8, 17064835, 20104814, 20104848)
	a = m.M
	goto d
h:
	i = h + -8
	o = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = o + 1
	if o <= -1 {
		goto d
	}
	d = i
	goto i
}
func Fn11457(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D, E, F, G, H, I, J int64
	_ = A
	s = m.G0
	b = s - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 20540848
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn8591(m, 20540844, b+68, 19764296)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[156]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[157]))
	B = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, _consts[158])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[156])) = n
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(n)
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
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11459(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, t, u, v, g, w, x, y, z, c, d, h, A, i, j int32
	var k, l, n, o, B, e, f, p, q, r, C int32
	var D, E, F, G, H, I, J int64
	_ = A
	s = m.G0
	b = s - 80
	m.G0 = b
	t = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	D = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b))) = E
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 20505612
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn8591(m, 20505608, b+68, 19764316)
	a = m.M
	F = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if u == 0 {
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g != 0 {
		goto d
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 80
	return
e:
	w = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = v
	x = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if x == w {
		goto a
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	d = int32(*(*uint8)(unsafe.Add(a, _consts[147])))
	if d == 1 {
		goto f
	}
	h = d
g:
	*(*uint8)(unsafe.Add(a, _consts[147])) = uint8(h)
	if d != 1 {
		goto b
	}
	A = 0
	i = int32(*(*uint8)(unsafe.Add(a, _consts[155])))
	j = 1
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(i)
	if i == j {
		goto h
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[156]))
	if l == k {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[157]))
	B = *(*int32)(unsafe.Add(a, _consts[158]))
	*(*int64)(unsafe.Add(a, _consts[158])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[156])) = n
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(n)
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
	*(*uint8)(unsafe.Add(a, _consts[155])) = uint8(C)
	goto b
h:
	Fn10196(m, c+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11553(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, e, b, k, l, n, o, p, f, g, h, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	i = 0
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19778562, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8674(m, b+8, 19777726, 9, b+4, 4856)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19776083, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19631645, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11737(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, p, f, g, h, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19776875, 7)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 4
	p = Fn8674(m, b+8, 19777761, e, b+e, 4970)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19776083, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19631645, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11826(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, e, f, g, c, p, q, r, s int32
	var t, u, v, w, x, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 19776802, 11)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = Fn8674(m, b+8, 19776813, 2, b+4, 4991)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if p&128 != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19776083, 1)
				a = m.M
				d = x
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				r = *(*int32)(unsafe.Add(a, uint32(c)+4))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19631645, 2)
				a = m.M
				d = t
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11856(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, o, p, f, g, h, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 6
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19776863, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8674(m, b+8, 19776869, e, b+4, 4997)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19776083, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19631645, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11881(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, p, f, g, h, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19778488, 15)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 4
	p = Fn8674(m, b+8, 19777024, e, b+e, 4999)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19776083, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19631645, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, e, f, g, c, p, q, r, s int32
	var t, u, v, w, x, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 19777711, 15)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = Fn8674(m, b+8, 19777726, 9, b+4, 4856)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if p&128 != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19776083, 1)
				a = m.M
				d = x
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				r = *(*int32)(unsafe.Add(a, uint32(c)+4))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19631645, 2)
				a = m.M
				d = t
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11923(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, p, f, g, h, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19779230, 14)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 4
	p = Fn8674(m, b+8, 20091197, e, b+e, 5000)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19776083, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19631645, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11971(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, n, b, g, h, i, o, p, q, r, s, j, t, c, u, v int32
	var w, x, y, k, l, e, z, d, A int32
	f = 0
	n = m.G0
	b = n - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(h) < uint32(g) {
		e = f
		goto a
	}
	i = l1 + 4
	o = *(*int32)(unsafe.Add(a, uint32(l3)))
	if o == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11830(m, b+4, i, p, q, g, h)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if r == 0 {
		e = f
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(s) <= uint32(j) {
		l = j
		goto b
	}
	t = m.G0
	c = t - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19768424
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = m.G0
	d = z - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19768424
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = b + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = 1
	goto a
c:
	v = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	w = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11829(m, b+4, i, v, w, g, h)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if x == 0 {
		e = f
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(k) < uint32(y) {
		goto d
	}
	l = k
	goto b
}
func Fn11972(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, f, g, h, j, k, l, n, o, p, q, r, s, t, c int32
	var u, v, w, e, x, d, y int32
	i = m.G0
	b = i - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(g) < uint32(f) {
		e = 0
		goto a
	}
	h = l0 + 4
	j = *(*int32)(unsafe.Add(a, uint32(l2)))
	if j == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11830(m, b+4, h, k, l, f, g)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if n != 0 {
		goto d
	}
	e = 0
a:
	m.G0 = b + 16
	return e
e:
	x = m.G0
	d = x - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19768424
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	e = 1
	goto a
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(w) < uint32(v) {
		goto e
	}
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(r) <= uint32(s) {
		goto b
	}
	t = m.G0
	c = t - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19768424
	u = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(u)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11141(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11829(m, b+4, h, o, p, f, g)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q != 0 {
		goto f
	}
	e = 0
	goto a
}
func Fn11990(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, c, f, n, t, u, v, i, w, x, o, j, y, b, p int32
	var z, e, A, l, q, g int32
	var k, r, s int64
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(d) < uint32(c) {
		g = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == 0 {
		goto b
	}
	if uint32(f) <= uint32(c) {
		g = h
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+c))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	if v == 0 {
		g = h
		goto a
	}
	l = c
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l + q
	g = q
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	return
b:
	if uint32(f) < uint32(d) {
		goto d
	}
	if d == c {
		g = h
		goto a
	}
	i = 0
e:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n+c+i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if x != 0 {
		goto f
	}
	o = i + 1
	if d-c != o {
		i = o
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
f:
	p = i + c
	if p != -1 {
		l = p
		goto c
	}
	z = m.G0
	e = z - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19768424
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11141(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = 19777948
	y = m.G0
	b = y - 32
	m.G0 = b
	if uint32(f) < uint32(c) {
		goto g
	}
	if uint32(f) < uint32(d) {
		goto h
	}
	k = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(c) <= uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	s = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	r = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11991(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var h, d, c, f, l, t, u, v, i, w, x, n, j, y, b, o int32
	var p, q, g, z, e, A int32
	var k, r, s int64
	h = 0
	d = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(d) < uint32(c) {
		g = h
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == 0 {
		goto c
	}
	if uint32(f) <= uint32(c) {
		g = h
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	if v != 0 {
		p = c
		goto b
	}
	g = h
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g
	return
d:
	z = m.G0
	e = z - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19768424
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11141(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = p + q
	g = q
	goto a
c:
	if uint32(f) < uint32(d) {
		goto e
	}
	if d == c {
		g = h
		goto a
	}
	i = 0
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l+c+i))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if x != 0 {
		goto g
	}
	n = i + 1
	if d-c != n {
		i = n
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	return
g:
	o = i + c
	if o == -1 {
		goto d
	}
	p = o
	goto b
e:
	j = 19777948
	y = m.G0
	b = y - 32
	m.G0 = b
	if uint32(f) < uint32(c) {
		goto h
	}
	if uint32(f) < uint32(d) {
		goto i
	}
	k = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(c) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = k | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = k | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	s = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	r = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, j)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12003(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var i, s, c, g, f, t, j, u, k, v, b, w, l, x, y, n int32
	var z, A, B, o, C, d, D, E, F, G, H, p, q, h, I, e int32
	var J int32
	var r int64
	i = 0
	s = m.G0
	c = s - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	f = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(f) < uint32(g) {
		h = i
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == 0 {
		goto d
	}
	j = c + 4
	u = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	k = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	v = m.G0
	b = v - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = g
	if uint32(k) < uint32(f) {
		goto b
	}
	if uint32(f+1) < uint32(g) {
		goto b
	}
	w = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+24)) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	Fn11003(m, b+28, l1+48, b+8)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if l == 2 {
		goto e
	}
	if l != 1 {
		n = 0
		goto f
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = y
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = x
	n = 1
f:
	*(*int32)(unsafe.Add(a, uint32(j))) = n
	m.G0 = b + 48
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A == 0 {
		h = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(B) <= uint32(o) {
		q = o
		goto c
	}
	C = m.G0
	d = C - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19768424
	D = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	I = m.G0
	e = I - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19768424
	J = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(J)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11141(m, e+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = c + 16
	return
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	h = 1
	goto a
d:
	E = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11846(m, c+4, l1, E, F, g, f)
	a = m.M
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G == 0 {
		h = i
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	p = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(p) < uint32(H) {
		goto g
	}
	q = p
	goto c
e:
	z = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = z
	Fn8595(m, 19777834, 34, b+44, 19768256, 19777868)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = k
	r = 32
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4630))<<(uint(r)%64) | base.I64_extend_i32_u(b+44)
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4956))<<(uint(r)%64) | base.I64_extend_i32_u(b+28)
	Fn8589(m, 16778523, b+8, 19767584)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12023(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, l, c, d, h, n, o, p, q, g, r, s, i, t, u, v int32
	var w, j, x, b, y, k, e int32
	f = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(h) < uint32(d) {
		e = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(o) <= uint32(d) {
		e = f
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	q = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(q+d))))
	if p == g {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if r&255 == g {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+6)))
	if s&255 != g {
		e = f
		goto a
	}
b:
	k = d + 1
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	e = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = c + 16
	return
c:
	i = 4
	t = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	Fn11866(m, c+i, l1+i, t, u, d, h)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v == 0 {
		e = f
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(w) <= uint32(j) {
		k = j
		goto d
	}
	x = m.G0
	b = x - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19768424
	y = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(y)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11141(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var W, e, b, c, X, Y, Z, aa, ab, z, t, A, B, h, k, i int32
	var n, C, o, ac, D, ad, u, E, F, G, p, ae, H, I, v, w int32
	var x, j, af, J, K, ag, L, N, y, O, q, ah, P, l, r, ai int32
	var Q, s, R, S, f, aj, ak, al, am, T, an, U, ao, ap, g, aq int32
	var ar, d int32
	var V int64
	W = m.G0
	e = W - 16
	m.G0 = e
	b = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(c) < uint32(b) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if X == 0 {
		goto g
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(Y) <= uint32(b) {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+b))))
	if Z == ab {
		goto e
	}
b:
	m.G0 = e + 16
	return
h:
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = 0
	ar = m.G0
	d = ar - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(d))) = 19774948
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19774932
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = e + 4
	V = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(V)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(V)%64) | base.I64_extend_i32_u(d)
	Fn8589(m, 16780435, d+16, 19774992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	ap = m.G0
	g = ap - 32
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 19768424
	aq = 1
	*(*uint16)(unsafe.Add(a, uint32(g)+28)) = uint16(aq)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 12
	Fn11141(m, g+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	am = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if am == 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l3)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if an != 0 {
		goto b
	}
	U = 1
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(U)
	ao = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ao + U
	goto b
g:
	z = 4
	t = e + z
	A = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(c) < uint32(b) {
		goto f
	}
	if uint32(B) < uint32(c) {
		goto f
	}
	h = 0
	if uint32(c) <= uint32(b) {
		f = h
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+z))))
	i = A + b
	n = c - b
	if 3 < uint32(n) {
		goto j
	}
	C = n
	o = i
k:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if k == ac {
		s = o
		goto c
	}
	D = C + -1
	if D != 0 {
		C = D
		o = o + 1
		goto k
	}
	f = h
a:
	*(*int32)(unsafe.Add(a, uint32(t))) = f
	aj = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aj == 0 {
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(al) < uint32(ak) {
		goto i
	}
	goto e
c:
	R = s - i + b
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = R
	S = 1
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = R + S
	f = S
	goto a
d:
	if uint32(x) <= uint32(l) {
		f = h
		goto a
	}
	r = l
l:
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if k == ai {
		s = r
		goto c
	}
	Q = r + 1
	if Q != x {
		r = Q
		goto l
	}
	f = h
	goto a
m:
	if uint32(c) <= uint32(v+b) {
		f = h
		goto a
	}
	O = c + I - b + -4
	q = w
n:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if k == ah {
		s = q
		goto c
	}
	P = O + -1
	if P != 0 {
		O = P
		q = q + 1
		goto n
	}
	f = h
	goto a
f:
	Fn8613(m, b, c, B, 19777884)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	u = k * 16843009
	E = ad ^ u
	F = -2139062144
	if (16843008-E|E)&F == F {
		goto o
	}
	G = n
	p = i
p:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if k == ae {
		s = p
		goto c
	}
	H = G + -1
	if H != 0 {
		G = H
		p = p + 1
		goto p
	}
	f = h
	goto a
o:
	I = i & 3
	v = 4 - I
	w = i + v
	if uint32(n) < 9 {
		goto m
	}
	x = A + c
	if c+-8 < v+b {
		l = w
		goto d
	}
	j = w
q:
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	J = af ^ u
	K = -2139062144
	if (16843008-J|J)&K != K {
		l = j
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(j+4)))
	L = ag ^ u
	N = -2139062144
	if (16843008-L|L)&N != N {
		l = j
		goto d
	}
	y = j + 8
	if uint32(y) <= uint32(x+-8) {
		j = y
		goto q
	}
	l = y
	goto d
}
func Fn12088(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, e, f, g, c, p, q, r, s int32
	var t, u, v, w, x, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 20091082, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = Fn8674(m, b+8, 20088386, 3, b+4, 5014)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if p&128 != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19776083, 1)
				a = m.M
				d = x
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				r = *(*int32)(unsafe.Add(a, uint32(c)+4))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19631645, 2)
				a = m.M
				d = t
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12089(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, e, f, g, c, p, q, r, s int32
	var t, u, v, w, x, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 20088376, 10)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = Fn8674(m, b+8, 20088386, 3, b+4, 5015)
	a = m.M
	e = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	g = e | f
	if e != 1 {
		d = g
	} else {
		if f&1 != 0 {
			d = g
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(o)))
			p = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if p&128 != 0 {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19776083, 1)
				a = m.M
				d = x
			} else {
				q = *(*int32)(unsafe.Add(a, uint32(c)))
				r = *(*int32)(unsafe.Add(a, uint32(c)+4))
				s = *(*int32)(unsafe.Add(a, uint32(r)+12))
				t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, q, 19631645, 2)
				a = m.M
				d = t
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12122(m *base.Module, l0 int32) {
	a := m.M
	var e, c, b, d, f int32
	var g, h int64
	e = m.G0
	c = e - 16
	m.G0 = c
	b = Fn12722(m, 80)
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
		Fn11582(m, c)
		a = m.M
		g = *(*int64)(unsafe.Add(a, uint32(c)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = g
		h = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = c + 16
		return
	}
	Fn8566(m, 4, 80)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12137(m *base.Module, l0 int32) {
	a := m.M
	var e, f, g, h, b, i, c, j, s, k, t, l, n, o, p, d int32
	var q, u, r int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e == -1 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto c
	}
	h = g
	b = f
d:
	Fn11577(m, b)
	a = m.M
	i = h + -1
	if i != 0 {
		h = i
		b = b + 8
		goto d
	}
c:
	if e != 0 {
		Fn12725(m, f)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if c < 0 {
		goto e
	}
	j = 1
f:
	switch j {
	case 0:
		goto a
	case 1:
		goto g
	default:
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if s == 0 {
		goto a
	}
	k = 44
h:
	t = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	Fn12725(m, t)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	Fn11577(m, l)
	a = m.M
	r = l
i:
	Fn12725(m, r)
	a = m.M
j:
	return
b:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if o == 0 {
		goto k
	}
	p = o
	d = n
l:
	Fn11577(m, d)
	a = m.M
	q = p + -1
	if q != 0 {
		p = q
		d = d + 8
		goto l
	}
k:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if u == 0 {
		goto j
	}
	r = n
	goto i
g:
	if c == 0 {
		goto a
	}
	k = 40
	goto h
e:
	j = c ^ -2147483648
	goto f
}
func Fn12181(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, p, f, g, h, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 20091184, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 4
	p = Fn8674(m, b+8, 20091197, e, b+e, 5026)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != 1 {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if q&128 != 0 {
				v = *(*int32)(unsafe.Add(a, uint32(c)))
				w = *(*int32)(unsafe.Add(a, uint32(c)+4))
				x = *(*int32)(unsafe.Add(a, uint32(w)+12))
				y = m.T0[x].(func(*base.Module, int32, int32, int32) int32)(m, v, 19776083, 1)
				a = m.M
				d = y
			} else {
				r = *(*int32)(unsafe.Add(a, uint32(c)))
				s = *(*int32)(unsafe.Add(a, uint32(c)+4))
				t = *(*int32)(unsafe.Add(a, uint32(s)+12))
				u = m.T0[t].(func(*base.Module, int32, int32, int32) int32)(m, r, 19631645, 2)
				a = m.M
				d = u
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12202(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var C, b, c, h, s, d, D, e, f, i, t, E, F, u, j, v int32
	var G, H, w, k, x, I, g int32
	var l, n, o, p, J, K, y, q, z, L, N, A, r, B int64
	_, _ = F, H
	C = m.G0
	b = C - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	h = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	l = *(*int64)(unsafe.Add(a, uint32(l1)))
	n = *(*int64)(unsafe.Add(a, uint32(l2)))
	if l == n {
		goto a
	}
	s = base.B2i32(n <= l)
b:
	if s != 0 {
		goto c
	}
	d = b + 8
	D = m.G0
	e = D - 32
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = *(*int64)(unsafe.Add(a, uint32(l2)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)))
	if o == p {
		goto d
	}
	t = base.B2i32(p <= o)
e:
	if t != 0 {
		goto f
	}
	Fn12202(m, e+8, l1, l2)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = E
	J = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(e)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = K ^ 1
g:
	m.G0 = e + 32
	G = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = G
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = N ^ 1
h:
	m.G0 = b + 32
	return
i:
	I = m.G0
	g = I - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 25
	*(*int32)(unsafe.Add(a, uint32(g))) = 20104380
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8589(m, 16780778, g+8, 20104408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	H = base.B2i32(uint32(c) < uint32(h))
	if uint32(c) < uint32(h) {
		goto j
	}
	A = 0
k:
	r = A - n + l
	if uint32(c) < uint32(h) {
		goto l
	}
	w = c
m:
	k = w - h
	if uint32(k) < 1000000000 {
		x = k
		B = r
		goto n
	}
	if r == -1 {
		goto i
	}
	x = k + -1000000000
	B = r + 1
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = x
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = B
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	goto h
a:
	s = base.B2i32(uint32(h) <= uint32(c))
	goto b
o:
	Fn8563(m, 20104380, 25, 20104408)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	F = base.B2i32(uint32(f) < uint32(i))
	if uint32(f) < uint32(i) {
		goto p
	}
	y = 0
q:
	q = y - p + o
	if uint32(f) < uint32(i) {
		goto r
	}
	u = f
s:
	j = u - i
	if uint32(j) < 1000000000 {
		v = j
		z = q
		goto t
	}
	if q == -1 {
		goto o
	}
	v = j + -1000000000
	z = q + 1
t:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = v
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = z
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto g
d:
	t = base.B2i32(uint32(i) <= uint32(f))
	goto e
p:
	y = -1
	goto q
r:
	u = f + 1000000000
	goto s
j:
	A = -1
	goto k
l:
	w = c + 1000000000
	goto m
}
func Fn12241(m *base.Module, l0 int32) {
	a := m.M
	var n, e, o, p, q, r, f, b, g, d, h, s, t, i, j, k int32
	var u, l, v, w, x, y, c int32
	_ = r
	n = *(*int32)(unsafe.Add(a, _consts[201]))
	if n != 0 {
		goto b
	}
d:
	e = *(*int32)(unsafe.Add(a, _consts[202]))
	if e != 0 {
		goto e
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[204]))
	if p != o {
		q = *(*int32)(unsafe.Add(a, _consts[203]))
		Fn12725(m, q)
		a = m.M
	}
	r = 0
	*(*int32)(unsafe.Add(a, _consts[203])) = 4
	*(*int64)(unsafe.Add(a, _consts[201])) = 0
	f = *(*int32)(unsafe.Add(a, _consts[200]))
	if uint32(f) < 3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[200])) = 2
	b = f + -8
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = g + -1
	if g != 1 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if d == 0 {
		goto c
	}
	h = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(h)
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if s == h {
		goto c
	}
	Fn12724(m, d)
	a = m.M
c:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if t == 2 {
		goto f
	}
	if b == -1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = i + -1
	if i != 1 {
		goto a
	}
	Fn12724(m, b)
	a = m.M
a:
	return
b:
	y = m.G0
	c = y - 16
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(int32(4666))<<32 | base.I64_extend_i32_u(c+15)
	Fn8589(m, 16780778, c, 20105824)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto b
e:
	j = 0
	k = e + -1
	*(*int32)(unsafe.Add(a, _consts[202])) = k
	u = *(*int32)(unsafe.Add(a, _consts[203]))
	l = u + k<<3
	v = *(*int32)(unsafe.Add(a, uint32(l)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, _consts[201])) = j
	m.T0[v].(func(*base.Module, int32))(m, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, _consts[201]))
	if x == j {
		goto d
	}
	goto g
f:
	Fn8589(m, 20104436, 121, 20104496)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12256(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var v, b, w, x, f, n, o, g, d, e, y, c, h, p, q, z int32
	var r, i, s, j, A, B, C, D, k, E, l, F, t int32
	var u int64
	_ = F
	v = m.G0
	b = v - 32
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	if w != -1 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 4294967296
	n = *(*int32)(unsafe.Add(a, uint32(x)))
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	g = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if g&1 == f {
		goto d
	}
	d = int32(uint32(g) >> 1)
	if d == 0 {
		l = f
		goto a
	}
	e = b + 20
	y = m.G0
	c = y - 16
	m.G0 = c
	h = d + 0
	if uint32(d) <= uint32(h) {
		goto e
	}
	p = 0
	Fn8629(m, p, p)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20106064
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	m.G0 = b + 32
	return
c:
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l1))) = u
	goto b
d:
	F = Fn8793(m, b+20, 20104672, o, g)
	a = m.M
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l + d
	goto c
f:
	k = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if d == 0 {
		l = k
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(b)+24))
	base.MemoryCopy(m, E+k, o, d)
	l = k
	goto a
e:
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	z = *(*int32)(unsafe.Add(a, uint32(e)+4))
	r = q << 1
	if uint32(h) < uint32(r) {
		goto g
	}
	i = h
h:
	s = 8
	if uint32(s) < uint32(i) {
		goto i
	}
	j = s
j:
	Fn12223(m, c+4, q, z, j)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if A != 1 {
		goto k
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	C = *(*int32)(unsafe.Add(a, uint32(c)+12))
	Fn8629(m, B, C)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	i = r
	goto h
i:
	j = i
	goto j
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = D
	m.G0 = c + 16
	goto f
}
func Fn12528(m *base.Module, l0 int32) int32 {
	d := m.M
	var b, j, k, c, p, q, e, r, f, g, s, t, l, n, u, v int32
	var w, h, i, o, x, y, a int32
	b = 53
	j = *(*int32)(unsafe.Add(d, uint32(l0)+28))
	k = *(*int32)(unsafe.Add(d, uint32(l0)+24))
	c = 7
	p = base.I32_rem_u_s(k+6, c)
	q = base.I32_div_u_s(j-p+c, c)
	e = k - j
	r = base.I32_rem_u_s(e+369, c)
	f = q + base.B2i32(uint32(r) < 3)
	if f == b {
		goto d
	}
	if f != 0 {
		a = f
		goto a
	}
	g = 52
	s = base.I32_rem_u_s(e+6, int32(7))
	switch s + -4 {
	case 0:
		goto b
	case 1:
		goto e
	default:
		a = g
	}
a:
	return a
d:
	w = base.I32_rem_u_s(e+371, int32(7))
	switch w + -3 {
	case 0:
		goto f
	case 1:
		a = b
		goto a
	default:
	}
c:
	a = 1
	goto a
b:
	return 53
e:
	t = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	l = base.I32_rem_s(t, int32(400))
	if l&3 != 1 {
		a = g
		goto a
	}
	n = (l + 1899) & 65535
	u = base.I32_rem_u_s(n, int32(400))
	v = base.I32_rem_u_s(n, int32(100))
	if v != 0 {
		goto b
	}
	if u != 0 {
		a = g
		goto a
	}
	goto b
f:
	h = *(*int32)(unsafe.Add(d, uint32(l0)+20))
	if 2147481747 < h {
		goto g
	}
	i = h
h:
	if i&3 != 0 {
		goto c
	}
	o = i + 1900
	x = base.I32_rem_s(o, int32(400))
	y = base.I32_rem_s(o, int32(100))
	if y != 0 {
		a = b
		goto a
	}
	if x == 0 {
		a = b
		goto a
	}
	goto c
g:
	i = h + -2000
	goto h
}
func Fn12564(m *base.Module, l0 float64) float64 {
	k := m.M
	var A, i, j, B int32
	var l, b, n, o, p, h, a, q, c, r, s, t, e, u, v, d float64
	var w, x, y, f, z, g float64
	A = m.G0
	i = A - 16
	m.G0 = i
	j = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l0))>>32)) & 2147483647
	if 1072243195 < uint32(j) {
		if uint32(j) < 2146435072 {
			B = Fn12562(m, l0, i)
			k = m.M
			h = *(*float64)(unsafe.Add(k, uint32(i)+8))
			a = *(*float64)(unsafe.Add(k, uint32(i)))
			switch B & 3 {
			default:
				q = float64(1)
				c = base.F64_mul(a, a)
				r = base.F64_mul(c, float64(0.5))
				s = base.F64_sub(q, r)
				t = base.F64_mul(c, c)
				g = base.F64_add(s, base.F64_add(base.F64_sub(base.F64_sub(q, s), r), base.F64_sub(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(t, t), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h))))
			case 1:
				e = base.F64_mul(a, a)
				u = base.F64_mul(a, e)
				g = base.F64_neg(base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(e, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(u, base.F64_add(base.F64_mul(base.F64_mul(e, base.F64_mul(e, e)), base.F64_add(base.F64_mul(e, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(e, base.F64_add(base.F64_mul(e, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(u, float64(0.16666666666666632)))))
			case 2:
				v = float64(1)
				d = base.F64_mul(a, a)
				w = base.F64_mul(d, float64(0.5))
				x = base.F64_sub(v, w)
				y = base.F64_mul(d, d)
				g = base.F64_neg(base.F64_add(x, base.F64_add(base.F64_sub(base.F64_sub(v, x), w), base.F64_sub(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(y, y), base.F64_add(base.F64_mul(d, base.F64_add(base.F64_mul(d, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(a, h)))))
			case 3:
				f = base.F64_mul(a, a)
				z = base.F64_mul(a, f)
				g = base.F64_sub(a, base.F64_add(base.F64_sub(base.F64_mul(f, base.F64_sub(base.F64_mul(h, float64(0.5)), base.F64_mul(z, base.F64_add(base.F64_mul(base.F64_mul(f, base.F64_mul(f, f)), base.F64_add(base.F64_mul(f, float64(1.58969099521155e-10)), float64(-2.5050760253406863e-08))), base.F64_add(base.F64_mul(f, base.F64_add(base.F64_mul(f, float64(2.7557313707070068e-06)), float64(-0.0001984126982985795))), float64(0.00833333333332249)))))), h), base.F64_mul(z, float64(0.16666666666666632))))
			}
		} else {
			g = base.F64_sub(l0, l0)
		}
	} else {
		if uint32(j) < 1044816030 {
			g = float64(1)
		} else {
			l = float64(1)
			b = base.F64_mul(l0, l0)
			n = base.F64_mul(b, float64(0.5))
			o = base.F64_sub(l, n)
			p = base.F64_mul(b, b)
			g = base.F64_add(o, base.F64_add(base.F64_sub(base.F64_sub(l, o), n), base.F64_sub(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(2.480158728947673e-05)), float64(-0.001388888888887411))), float64(0.0416666666666666))), base.F64_mul(base.F64_mul(p, p), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(-1.1359647557788195e-11)), float64(2.087572321298175e-09))), float64(-2.7557314351390663e-07))))), base.F64_mul(l0, float64(0)))))
		}
	}
	m.G0 = i + 16
	return g
}
func Fn12610(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, v, b, g, k, l, n, w, e, o, x, p, y, c, h, q int32
	var z, r, d, s, A, t, u, f, B, C, i int32
	j = 0
	v = m.G0
	b = v - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	k = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = k
	l = l2 - base.B2i32(g != j)
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	n = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if l == j {
		y = m.G0
		c = y - 16
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
		h = Fn12354(m, n, c+8, 1, c+4)
		a = m.M
		if h == 0 {
			z = *(*int32)(unsafe.Add(a, uint32(c)+4))
			r = z
		} else {
			if h == 76 {
				q = 8
			} else {
				q = h
			}
			*(*int32)(unsafe.Add(a, _consts[47])) = q
			r = -1
		}
		m.G0 = c + 16
		d = r
	} else {
		w = m.G0
		e = w - 16
		m.G0 = e
		o = Fn12354(m, n, b, 2, e+12)
		a = m.M
		if o == 0 {
			x = *(*int32)(unsafe.Add(a, uint32(e)+12))
			p = x
		} else {
			*(*int32)(unsafe.Add(a, _consts[47])) = o
			p = -1
		}
		m.G0 = e + 16
		d = p
	}
	s = 0
	if s < d {
		u = *(*int32)(unsafe.Add(a, uint32(b)+4))
		if uint32(u) < uint32(d) {
			f = *(*int32)(unsafe.Add(a, uint32(l0)+40))
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = f + (d - u)
			B = *(*int32)(unsafe.Add(a, uint32(l0)+44))
			if B == 0 {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f + 1
				C = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
				*(*uint8)(unsafe.Add(a, uint32(l1+l2+-1))) = uint8(C)
			}
			i = l2
		} else {
			i = d
		}
	} else {
		A = *(*int32)(unsafe.Add(a, uint32(l0)))
		if d != 0 {
			t = 32
		} else {
			t = 16
		}
		*(*int32)(unsafe.Add(a, uint32(l0))) = A | t
		i = s
	}
	m.G0 = b + 16
	return i
}
func Fn12613(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, y, z, i, A, B, j, b, k, o, p, f, q, r, d, s int32
	var l, t, c, C, e, u, D, E, F, G, v, H, n, I, J, g int32
	var w, h int32
	_ = I
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[205]))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if y == 20542480 {
		goto c
	}
	i = 20542480
	*(*int32)(unsafe.Add(a, _consts[205])) = i
	A = 0
	*(*int32)(unsafe.Add(a, _consts[206])) = A
	*(*int32)(unsafe.Add(a, _consts[207])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[208])) = 16777216
	B = *(*int32)(unsafe.Add(a, _consts[209]))
	*(*int32)(unsafe.Add(a, _consts[210])) = B
	*(*int32)(unsafe.Add(a, _consts[211])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[212])) = i
	*(*int32)(unsafe.Add(a, _consts[213])) = i
c:
	j = *(*int32)(unsafe.Add(a, _consts[214]))
	if z&-1073741825 == j {
		h = x
		goto b
	}
	b = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto d
	}
	o = j
e:
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = 1
	if k == 0 {
		h = p
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	q = j | 1073741824
	if f != 0 {
		goto f
	}
	r = q
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	if f == 0 {
		h = p
		goto b
	}
	d = f
h:
	if d&1073741824 != 0 {
		c = d
		goto i
	}
	s = d | 1073741824
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == d {
		goto j
	}
	t = l
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if l != d {
		goto l
	}
	c = s
i:
	C = m.G0
	e = C - 16
	m.G0 = e
	u = -100
m:
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if D != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if E != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if F != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != c {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	v = u + 4
	if v != 0 {
		u = v
		goto m
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != c {
		goto a
	}
n:
	n = 0
	I = Fn12710(m, b, c, n, n, n)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(b)))
	if J == c {
		goto n
	}
a:
	m.G0 = e + 16
l:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g != 0 {
		goto o
	}
	w = q
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if g != 0 {
		d = g
		goto h
	}
	h = 1
b:
	return h
d:
	o = k
	goto e
f:
	r = f
	goto g
j:
	t = s
	goto k
o:
	w = g
	goto p
}
func Fn12644(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, n, o, p, i, u, q, v, r, d, w, x, j, y, c, z int32
	var s, e, A, t, B, f, b, g, h, C, k int32
	l = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if l != 0 {
		r = l
		goto c
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, uint32(l2)+64))
	*(*int32)(unsafe.Add(a, uint32(l2)+64)) = o + -1 | o
	p = *(*int32)(unsafe.Add(a, uint32(l2)))
	if p&8 == n {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = p | 32
	q = -1
e:
	if q != 0 {
		k = n
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	r = v
c:
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(l1) <= uint32(r-d) {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, l1)
	a = m.M
	return x
a:
	return k
d:
	*(*int64)(unsafe.Add(a, uint32(l2)+4)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l2)+40))
	*(*int32)(unsafe.Add(a, uint32(l2)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = i
	u = *(*int32)(unsafe.Add(a, uint32(l2)+44))
	*(*int32)(unsafe.Add(a, uint32(l2)+16)) = i + u
	q = 0
	goto e
f:
	j = 0
	y = *(*int32)(unsafe.Add(a, uint32(l2)+72))
	if y < j {
		f = l0
		b = l1
		g = d
		h = j
		goto b
	}
	if l1 == 0 {
		f = l0
		b = l1
		g = d
		h = j
		goto b
	}
	c = 0
g:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+l1+c+-1))))
	if z == 10 {
		goto h
	}
	s = c + -1
	if l1+s != 0 {
		c = s
		goto g
	}
	f = l0
	b = l1
	g = d
	h = 0
b:
	if b == 0 {
		goto i
	}
	base.MemoryCopy(m, g, f, b)
i:
	C = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(l2)+20)) = C + b
	k = h + b
	goto a
h:
	e = l1 + c
	A = *(*int32)(unsafe.Add(a, uint32(l2)+32))
	t = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, l2, l0, e)
	a = m.M
	if uint32(t) < uint32(e) {
		k = t
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f = e + l0
	b = 0 - c
	g = B
	h = e
	goto b
}
