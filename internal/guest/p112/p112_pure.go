//go:build !arm64 && !amd64

package p112

import (
	base "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/base"
	_ "github.com/rin2yh/go-fastapi-wasm2go/internal/guest/p111"
	"math"
	"unsafe"
)

func Fn92(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, z, A, c, al, B, C, D, E, F, am, h, an, i, ao, G int32
	var j, ap, q, d, H, I, J, K, r, L, N, O, s, P, Q, aq int32
	var f, R, S, T, k, U, V, ar, t, u, W, b, X, Y, as, v int32
	var at, l, au, n, av, Z, o, aw, w, e, aa, ab, ac, ad, x, ae int32
	var af, ag, y, ah, ai, ax, g, aj, ak, ay int32
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(p+12)))
	if z != 0 {
		goto f
	}
	A = 2732
g:
	c = *(*int32)(unsafe.Add(a, uint32(p+A)))
	if c == 0 {
		al = *(*int32)(unsafe.Add(a, _consts[0]))
		return al
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if B != 0 {
		goto h
	}
	C = -1
i:
	D = C + l1
	if z != 0 {
		goto j
	}
	E = 8
k:
	F = *(*int32)(unsafe.Add(a, uint32(p+E)))
	if uint32(c) <= uint32(F) {
		S = F
		goto l
	}
	if c&3 == 0 {
		d = c
		goto a
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if am != 0 {
		goto m
	}
	R = c - c
n:
	S = c + R
l:
	if D < 1 {
		b = c
		goto e
	}
	T = D
	k = c
o:
	U = 10
	V = Fn12678(m, k, U)
	a = m.M
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ar == U {
		goto p
	}
	t = 0
q:
	if t == 0 {
		b = k
		goto e
	}
	u = t + 1
	if uint32(S) < uint32(u) {
		b = k
		goto e
	}
	W = T + -1
	if W != 0 {
		T = W
		k = u
		goto o
	}
	b = u
e:
	X = 10
	Y = Fn12678(m, b, X)
	a = m.M
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if as == X {
		goto r
	}
	v = 0
s:
	if v != 0 {
		ak = v
		goto t
	}
	if b&3 == 0 {
		e = b
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at != 0 {
		goto u
	}
	aj = b - b
v:
	ak = b + aj
t:
	ay = Fn3050(m, b, ak-b, 0, 16936858, 0)
	a = m.M
	return ay
f:
	A = 16
	goto g
h:
	C = 0 - B
	goto i
j:
	E = 20
	goto k
c:
	R = f - c
	goto n
a:
	H = d + -5
	I = d + -4
w:
	J = 4
	K = H + J
	r = I + J
	L = *(*int32)(unsafe.Add(a, uint32(r)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = r
		goto w
	}
	O = K
	s = r
x:
	P = 1
	Q = O + P
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aq != 0 {
		O = Q
		s = s + P
		goto x
	}
	f = Q
	goto c
m:
	h = c + 1
	if h&3 == 0 {
		d = h
		goto a
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if an == 0 {
		f = h
		goto c
	}
	i = c + 2
	if i&3 == 0 {
		d = i
		goto a
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if ao == 0 {
		f = i
		goto c
	}
	G = 3
	j = c + G
	if j&G == 0 {
		d = j
		goto a
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if ap == 0 {
		f = j
		goto c
	}
	q = c + 4
	if q&3 != 0 {
		f = q
		goto c
	}
	d = q
	goto a
p:
	t = V
	goto q
r:
	v = Y
	goto s
d:
	aj = g - b
	goto v
b:
	aa = e + -5
	ab = e + -4
y:
	ac = 4
	ad = aa + ac
	x = ab + ac
	ae = *(*int32)(unsafe.Add(a, uint32(x)))
	af = -2139062144
	if (16843008-ae|ae)&af == af {
		aa = ad
		ab = x
		goto y
	}
	ag = ad
	y = x
z:
	ah = 1
	ai = ag + ah
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ax != 0 {
		ag = ai
		y = y + ah
		goto z
	}
	g = ai
	goto d
u:
	l = b + 1
	if l&3 == 0 {
		e = l
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if au == 0 {
		g = l
		goto d
	}
	n = b + 2
	if n&3 == 0 {
		e = n
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if av == 0 {
		g = n
		goto d
	}
	Z = 3
	o = b + Z
	if o&Z == 0 {
		e = o
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aw == 0 {
		g = o
		goto d
	}
	w = b + 4
	if w&3 != 0 {
		g = w
		goto d
	}
	e = w
	goto b
}
func Fn153(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, i, j, u, d, k, v, w, x, y, z, g, b, A, B, C int32
	var l, n, o, p, q, D, r, s, E, F, t, G, H, I, J, K int32
	var c, h, e int32
	_, _ = z, A
	f = 0
	i = 4
	j = *(*int32)(unsafe.Add(a, uint32(l1+i)))
	u = m.G0
	d = u - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(j+i)))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k+87))))
	if v&8 != 0 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = w
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Fn4103(m, y, 16944285, d)
	a = m.M
	g = x
f:
	m.G0 = d + 16
	if g == 0 {
		e = f
		goto a
	}
	b = Fn442(m, l0, l1)
	a = m.M
	if b != 0 {
		goto g
	}
	A = Fn91(m, l0, 0)
	a = m.M
	return 0
a:
	return e
e:
	g = j + 16
	goto f
g:
	B = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	C = *(*int32)(unsafe.Add(a, uint32(B+8)))
	l = Fn1567(m, C, b)
	a = m.M
	if l < 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto b
	}
	Fn2144(m, b)
	a = m.M
b:
	if -1 < l {
		goto h
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		e = f
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	if q != 0 {
		e = f
		goto a
	}
	Fn2144(m, b)
	a = m.M
	return 0
h:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if D != 117 {
		s = 0
		goto c
	}
	r = Fn75(m, l0, 16787080)
	a = m.M
	if r != 0 {
		s = r
		goto c
	}
	return 0
c:
	E = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	F = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	t = 20
	G = *(*int32)(unsafe.Add(a, uint32(l1+t)))
	H = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+t)))
	if b != 0 {
		goto i
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, K, 16794695)
	a = m.M
	h = J
d:
	e = h
	goto a
i:
	c = Fn4698(m, I, 36)
	a = m.M
	if c == 0 {
		h = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 22
	*(*int32)(unsafe.Add(a, uint32(c+32))) = H
	*(*int32)(unsafe.Add(a, uint32(c+28))) = G
	*(*int32)(unsafe.Add(a, uint32(c+24))) = F
	*(*int32)(unsafe.Add(a, uint32(c+20))) = E
	*(*int32)(unsafe.Add(a, uint32(c+8))) = s
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	h = c
	goto d
}
func Fn167(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, E, q, r, s, t, F, G, u, c, H int32
	var I, J, f, K, v, L, w, g, N, x, O, P, Q, h, R, y int32
	var S, z, i, T, A, U, V, W, j, X, B, Y, C, k, e, D int32
	var Z int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
		goto f
	}
	I = Fn64(m, l0)
	a = m.M
	if I < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 717 {
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
h:
	g = w
i:
	if g != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != O {
		h = x
		goto j
	}
	P = Fn64(m, l0)
	a = m.M
	if P < 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S != 49 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	z = y
l:
	i = z
m:
	if i != 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != U {
		j = A
		goto n
	}
	V = Fn64(m, l0)
	a = m.M
	if V < 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = W
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(X+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y != 716 {
		C = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	C = B
p:
	k = C
q:
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	e = 0
b:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, F, 16915269)
	a = m.M
	goto d
e:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		r = 1
		s = o
		goto s
	}
	Fn3722(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
s:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
r:
	m.G0 = d
	if t == 0 {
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
}
func Fn200(m *base.Module, l0 int32) {
	a := m.M
	var w, c, g, h, b, d, i, j, x, k, l, n, o, y, z, p int32
	var A, q, r, s, B, C, D, t, E, F, f, G, H, e, u, I int32
	var J, v, K int32
	w = m.G0
	c = w - 16
	m.G0 = c
	g = l0 + 88
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = h + 1
	if h == 4000 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	z = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if z != 0 {
		goto d
	}
	p = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(p)))
	q = Fn165(m, l0)
	a = m.M
	if q == 0 {
		goto e
	}
	r = l0 + 88
	s = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = s + 1
	if s == 4000 {
		goto h
	}
	B = Fn4805(m)
	a = m.M
	C = Fn3721(m, B, 1)
	a = m.M
	if C == 0 {
		goto i
	}
h:
	Fn95(m, l0)
	a = m.M
i:
	D = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if D != 0 {
		e = 0
		goto a
	}
	t = l0 + 8
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	F = Fn70(m, l0, 698)
	a = m.M
	if F == 0 {
		goto f
	}
	f = Fn74(m, l0)
	a = m.M
	if f == 0 {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G == 0 {
		e = f
		goto a
	}
	H = Fn4117(m)
	a = m.M
	if H == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
j:
	e = 0
a:
	u = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = I + -1
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(c))) = q
d:
	v = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = K + -1
	m.G0 = c + 16
	return
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	y = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, y, 16915269)
	a = m.M
	goto c
g:
	d = m.G0
	i = *(*int32)(unsafe.Add(a, uint32(b+788)))
	j = 8192
	if uint32(i+j) < uint32(d) {
		o = 0
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if x != 0 {
		l = 1
		n = i
		goto l
	}
	Fn3722(m, b)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b+788)))
	l = base.B2i32(uint32(d) <= uint32(k+j))
	n = k
l:
	o = l & base.B2i32(uint32(n+-16384) <= uint32(d))
k:
	m.G0 = d
	if o == 0 {
		goto c
	}
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(p))) = A
	goto d
f:
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	goto j
}
func Fn248(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, E, q, r, s, t, F, G, u, c, H int32
	var I, J, f, K, v, L, w, g, N, x, O, P, Q, h, R, y int32
	var S, z, i, T, A, U, V, W, j, X, B, Y, C, k, e, D int32
	var Z int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
		goto f
	}
	I = Fn64(m, l0)
	a = m.M
	if I < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 3 {
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
h:
	g = w
i:
	if g != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != O {
		h = x
		goto j
	}
	P = Fn64(m, l0)
	a = m.M
	if P < 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S != 59 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	z = y
l:
	i = z
m:
	if i != 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != U {
		j = A
		goto n
	}
	V = Fn64(m, l0)
	a = m.M
	if V < 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = W
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(X+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y != 62 {
		C = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	C = B
p:
	k = C
q:
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	e = 0
b:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, F, 16915269)
	a = m.M
	goto d
e:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		r = 1
		s = o
		goto s
	}
	Fn3722(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
s:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
r:
	m.G0 = d
	if t == 0 {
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
}
func Fn258(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, b, e, q, r, O, s, t, u, v, P, w, Q, x, i int32
	var R, S, T, j, U, y, V, z, A, c, B, C, W, f, X, Y int32
	var D, k, Z, E, aa, ab, d, F, l, n, G, ac, g, ad, ae, af int32
	var H, I, ag, J, ah, K, ai, L, h, N, aj int32
	_, _ = Z, ag
	o = l0 + 88
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + 1
	if p == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto f
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	w = 0
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		h = w
		goto a
	}
	x = l0 + 8
	i = *(*int32)(unsafe.Add(a, uint32(x)))
	R = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != R {
		j = i
		goto g
	}
	S = Fn64(m, l0)
	a = m.M
	if S < 0 {
		goto h
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = T
g:
	U = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(U+j<<2)))
	V = *(*int32)(unsafe.Add(a, uint32(y)))
	if V != 16 {
		z = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	z = y
i:
	A = z
j:
	if A == 0 {
		goto k
	}
	c = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = 16886814
	W = m.G0
	f = W - 16
	m.G0 = f
	X = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if X == c {
		goto l
	}
	Y = Fn4117(m)
	a = m.M
	if Y != 0 {
		goto e
	}
l:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if D != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	k = 0
	Z = Fn89(m, l0, B, k, k, k, -1, C, c)
	a = m.M
e:
	m.G0 = f + 16
	J = 0
	ah = *(*int32)(unsafe.Add(a, _consts[4]))
	K = *(*int32)(unsafe.Add(a, uint32(ah+88)))
	if K == J {
		L = J
		goto n
	}
	ai = *(*int32)(unsafe.Add(a, uint32(K+4)))
	L = ai
n:
	if L == 0 {
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
a:
	N = l0 + 88
	aj = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = aj + -1
	return h
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, P, 16915269)
	a = m.M
	goto d
f:
	e = m.G0
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = 8192
	if uint32(q+r) < uint32(e) {
		v = 0
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if O != 0 {
		t = 1
		u = q
		goto p
	}
	Fn3722(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b+788)))
	t = base.B2i32(uint32(e) <= uint32(s+r))
	u = s
p:
	v = t & base.B2i32(uint32(u+-16384) <= uint32(e))
o:
	m.G0 = e
	if v == 0 {
		goto d
	}
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(x))) = i
	h = w
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	A = 0
	goto j
m:
	E = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if E != 0 {
		d = E
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ab = *(*int32)(unsafe.Add(a, uint32(aa+(D+-1)<<2)))
	d = ab
q:
	F = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if F != -1 {
		goto r
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	n = *(*int32)(unsafe.Add(a, uint32(l+4)))
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if n != G {
		goto s
	}
	g = 0
b:
	ad = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = c
	ae = *(*int32)(unsafe.Add(a, uint32(d+12)))
	af = *(*int32)(unsafe.Add(a, uint32(d+20)))
	H = ad + 1
	if H != 0 {
		goto t
	}
	I = -1
u:
	ag = Fn89(m, l0, B, ae, g, af, I, C, c)
	a = m.M
	goto e
r:
	g = F + 1
	goto b
s:
	if G == 0 {
		g = n - 0
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l+2708)))
	g = n - ac
	goto b
t:
	I = H
	goto u
}
func Fn265(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, E, q, r, s, t, F, G, u, c, H int32
	var I, J, f, K, v, L, w, g, N, x, O, P, Q, h, R, y int32
	var S, z, i, T, A, U, V, W, j, X, B, Y, C, k, e, D int32
	var Z int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
		goto f
	}
	I = Fn64(m, l0)
	a = m.M
	if I < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 7 {
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
h:
	g = w
i:
	if g != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != O {
		h = x
		goto j
	}
	P = Fn64(m, l0)
	a = m.M
	if P < 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S != 9 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	z = y
l:
	i = z
m:
	if i != 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != U {
		j = A
		goto n
	}
	V = Fn64(m, l0)
	a = m.M
	if V < 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = W
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(X+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y != 23 {
		C = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	C = B
p:
	k = C
q:
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	e = 0
b:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, F, 16915269)
	a = m.M
	goto d
e:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		r = 1
		s = o
		goto s
	}
	Fn3722(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
s:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
r:
	m.G0 = d
	if t == 0 {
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
}
func Fn282(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, e, l, n, c, f, o, p, F, q, r, s, t, G, u, H int32
	var v, g, I, J, K, h, L, b, N, O, w, x, P, Q, y, R int32
	var S, T, U, z, d, A, V, W, X, i, Y, B, Z, C, j, k int32
	var D, aa int32
	E = m.G0
	e = E - 16
	m.G0 = e
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	u = 0
	H = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if H != 0 {
		k = u
		goto d
	}
	v = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	I = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != I {
		h = g
		goto h
	}
	J = Fn64(m, l0)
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
		z = 0
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	O = *(*int32)(unsafe.Add(a, uint32(b+4)))
	w = Fn759(m, O)
	a = m.M
	if w != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
a:
	if d == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != V {
		i = A
		goto k
	}
	W = Fn64(m, l0)
	a = m.M
	if W < 0 {
		goto l
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = X
k:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(Y+i<<2)))
	Z = *(*int32)(unsafe.Add(a, uint32(B)))
	if Z != 22 {
		C = 0
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	C = B
m:
	j = C
n:
	if j == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	k = 20244784
d:
	D = l0 + 88
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = aa + -1
	m.G0 = e + 16
	return k
b:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	G = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, G, 16915269)
	a = m.M
	goto c
g:
	f = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = 8192
	if uint32(o+p) < uint32(f) {
		t = 0
		goto o
	}
	F = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if F != 0 {
		r = 1
		s = o
		goto p
	}
	Fn3722(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = base.B2i32(uint32(f) <= uint32(q+p))
	s = q
p:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(f))
o:
	m.G0 = f
	if t == 0 {
		goto c
	}
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	k = u
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto a
e:
	d = z
	goto a
j:
	x = Fn75(m, l0, w)
	a = m.M
	if x == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Q = *(*int32)(unsafe.Add(a, uint32(b+16)))
	y = 20
	R = *(*int32)(unsafe.Add(a, uint32(b+y)))
	S = *(*int32)(unsafe.Add(a, uint32(b+24)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	U = Fn3510(m, x, 1, P, Q, R, S, T)
	a = m.M
	z = U
	goto e
l:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto n
}
func Fn293(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, c, e, o, p, G, q, r, s, t, H, I, u, g, J int32
	var K, L, h, N, v, O, w, i, x, P, Q, R, j, S, b, T int32
	var U, y, z, V, W, A, X, Y, Z, aa, B, d, k, ab, C, ac int32
	var D, ad, E, f, F, ae int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if I != 0 {
		f = 0
		goto a
	}
	u = l0 + 8
	g = *(*int32)(unsafe.Add(a, uint32(u)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != J {
		h = g
		goto h
	}
	K = Fn64(m, l0)
	a = m.M
	if K < 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = L
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(N+h<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O != 54 {
		w = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	w = v
j:
	i = w
k:
	if i == 0 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	P = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != P {
		j = x
		goto l
	}
	Q = Fn64(m, l0)
	a = m.M
	if Q < 0 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = R
l:
	S = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	b = *(*int32)(unsafe.Add(a, uint32(S+j<<2)))
	T = *(*int32)(unsafe.Add(a, uint32(b)))
	if T != 1 {
		B = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	U = *(*int32)(unsafe.Add(a, uint32(b+4)))
	y = Fn759(m, U)
	a = m.M
	if y != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
b:
	if d == 0 {
		goto e
	}
	k = Fn138(m, l0, i, d)
	a = m.M
	if k == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ab == 0 {
		f = k
		goto a
	}
o:
	C = 0
	ac = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(ac+88)))
	if D == C {
		E = C
		goto p
	}
	ad = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = ad
p:
	if E == 0 {
		f = k
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
q:
	f = 0
a:
	F = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + -1
	return f
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, H, 16915269)
	a = m.M
	goto d
g:
	e = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(c+788)))
	p = 8192
	if uint32(o+p) < uint32(e) {
		t = 0
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if G != 0 {
		r = 1
		s = o
		goto s
	}
	Fn3722(m, c)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c+788)))
	r = base.B2i32(uint32(e) <= uint32(q+p))
	s = q
s:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(e))
r:
	m.G0 = e
	if t == 0 {
		goto d
	}
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(u))) = g
	goto q
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	d = 0
	goto b
f:
	d = B
	goto b
n:
	z = Fn75(m, l0, y)
	a = m.M
	if z == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
		d = 0
		goto b
	}
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	W = *(*int32)(unsafe.Add(a, uint32(b+16)))
	A = 20
	X = *(*int32)(unsafe.Add(a, uint32(b+A)))
	Y = *(*int32)(unsafe.Add(a, uint32(b+24)))
	Z = *(*int32)(unsafe.Add(a, uint32(l0+A)))
	aa = Fn3510(m, z, 1, V, W, X, Y, Z)
	a = m.M
	B = aa
	goto f
}
func Fn299(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, E, q, r, s, t, F, G, u, c, H int32
	var I, J, f, K, v, L, w, g, N, x, O, P, Q, h, R, y int32
	var S, z, i, T, A, U, V, W, j, X, B, Y, C, k, e, D int32
	var Z int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
		goto f
	}
	I = Fn64(m, l0)
	a = m.M
	if I < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 54 {
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
h:
	g = w
i:
	if g != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != O {
		h = x
		goto j
	}
	P = Fn64(m, l0)
	a = m.M
	if P < 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S != 11 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	z = y
l:
	i = z
m:
	if i != 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != U {
		j = A
		goto n
	}
	V = Fn64(m, l0)
	a = m.M
	if V < 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = W
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(X+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y != 26 {
		C = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	C = B
p:
	k = C
q:
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	e = 0
b:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, F, 16915269)
	a = m.M
	goto d
e:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		r = 1
		s = o
		goto s
	}
	Fn3722(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
s:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
r:
	m.G0 = d
	if t == 0 {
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
}
func Fn322(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, G, q, r, s, t, H, I, u, c, J int32
	var K, L, g, N, v, O, w, h, P, x, Q, R, S, i, T, y int32
	var U, z, j, V, A, W, X, Y, B, C, Z, D, aa, ab, E, ac int32
	var ad, k, e, f, F, ae int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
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
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != J {
		g = c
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
	v = *(*int32)(unsafe.Add(a, uint32(N+g<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	if O != 651 {
		w = 0
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	w = v
j:
	h = w
k:
	if h != 0 {
		f = h
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != Q {
		i = x
		goto l
	}
	R = Fn64(m, l0)
	a = m.M
	if R < 0 {
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	i = S
l:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(T+i<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if U != 650 {
		z = 0
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i + 1
	z = y
n:
	j = z
o:
	if j != 0 {
		f = j
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if V != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != W {
		B = A
		goto p
	}
	X = Fn64(m, l0)
	a = m.M
	if X < 0 {
		goto q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = Y
p:
	C = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(Z+B<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if aa != 1 {
		k = C
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = Fn759(m, ab)
	a = m.M
	if E != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
f:
	if e != 0 {
		f = e
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	f = 0
b:
	F = l0 + 88
	ae = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ae + -1
	return f
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, H, 16915269)
	a = m.M
	goto e
g:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto s
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if G != 0 {
		r = 1
		s = o
		goto t
	}
	Fn3722(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
t:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
s:
	m.G0 = d
	if t == 0 {
		goto e
	}
	goto d
i:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	h = 0
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	j = 0
	goto o
q:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	e = 0
	goto f
c:
	e = k
	goto f
r:
	ac = Fn12679(m, E, 16781332)
	a = m.M
	if ac != 0 {
		k = C
		goto c
	}
	ad = Fn74(m, l0)
	a = m.M
	k = ad
	goto c
}
func Fn378(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, E, q, r, s, t, F, G, u, c, H int32
	var I, J, f, K, v, L, w, g, N, x, O, P, Q, h, R, y int32
	var S, z, i, T, A, U, V, W, j, X, B, Y, C, k, e, D int32
	var Z int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
		goto f
	}
	I = Fn64(m, l0)
	a = m.M
	if I < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 16 {
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
h:
	g = w
i:
	if g != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != O {
		h = x
		goto j
	}
	P = Fn64(m, l0)
	a = m.M
	if P < 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S != 35 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	z = y
l:
	i = z
m:
	if i != 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != U {
		j = A
		goto n
	}
	V = Fn64(m, l0)
	a = m.M
	if V < 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = W
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(X+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y != 17 {
		C = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	C = B
p:
	k = C
q:
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	e = 0
b:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, F, 16915269)
	a = m.M
	goto d
e:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		r = 1
		s = o
		goto s
	}
	Fn3722(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
s:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
r:
	m.G0 = d
	if t == 0 {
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
}
func Fn392(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, c, k, l, b, d, n, o, C, p, q, r, s, D, t, E int32
	var u, e, F, G, H, f, I, v, J, w, g, x, K, L, N, h int32
	var O, y, P, z, i, j, A, Q int32
	B = m.G0
	c = B - 16
	m.G0 = c
	k = l0 + 88
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l + 1
	if l == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	t = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if E != 0 {
		j = t
		goto c
	}
	u = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != F {
		f = e
		goto f
	}
	G = Fn64(m, l0)
	a = m.M
	if G < 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = H
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(I+f<<2)))
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	if J != 4 {
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
h:
	g = w
i:
	if g == 0 {
		goto d
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != K {
		h = x
		goto j
	}
	L = Fn64(m, l0)
	a = m.M
	if L < 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = N
j:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(O+h<<2)))
	P = *(*int32)(unsafe.Add(a, uint32(y)))
	if P != 5 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	z = y
l:
	i = z
m:
	if i == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	j = 20244784
c:
	A = l0 + 88
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = Q + -1
	m.G0 = c + 16
	return j
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, D, 16915269)
	a = m.M
	goto b
e:
	d = m.G0
	n = *(*int32)(unsafe.Add(a, uint32(b+788)))
	o = 8192
	if uint32(n+o) < uint32(d) {
		s = 0
		goto n
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if C != 0 {
		q = 1
		r = n
		goto o
	}
	Fn3722(m, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b+788)))
	q = base.B2i32(uint32(d) <= uint32(p+o))
	r = p
o:
	s = q & base.B2i32(uint32(r+-16384) <= uint32(d))
n:
	m.G0 = d
	if s == 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(u))) = e
	j = t
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	i = 0
	goto m
}
func Fn401(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, j, b, c, k, l, E, n, o, p, q, F, G, r, e, H int32
	var I, J, f, K, s, L, t, u, g, N, v, w, O, P, Q, h int32
	var R, x, S, y, z, T, A, U, B, V, C, d, D, W int32
	i = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		d = 0
		goto a
	}
	r = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(r)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != H {
		f = e
		goto f
	}
	I = Fn64(m, l0)
	a = m.M
	if I < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(s)))
	if L != 7 {
		t = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	t = s
h:
	u = t
i:
	if u == 0 {
		goto b
	}
	g = Fn238(m, l0)
	a = m.M
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		goto b
	}
	v = 8
	w = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if w != O {
		h = w
		goto j
	}
	P = Fn64(m, l0)
	a = m.M
	if P < 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(x)))
	if S != v {
		y = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	y = x
l:
	z = y
m:
	if z == 0 {
		goto b
	}
	if g == 0 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T == 0 {
		d = g
		goto a
	}
n:
	A = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	B = *(*int32)(unsafe.Add(a, uint32(U+88)))
	if B == A {
		C = A
		goto o
	}
	V = *(*int32)(unsafe.Add(a, uint32(B+4)))
	C = V
o:
	if C == 0 {
		d = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
p:
	d = 0
a:
	D = l0 + 88
	W = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = W + -1
	return d
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, F, 16915269)
	a = m.M
	goto d
e:
	c = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(b+788)))
	l = 8192
	if uint32(k+l) < uint32(c) {
		q = 0
		goto q
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		o = 1
		p = k
		goto r
	}
	Fn3722(m, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b+788)))
	o = base.B2i32(uint32(c) <= uint32(n+l))
	p = n
r:
	q = o & base.B2i32(uint32(p+-16384) <= uint32(c))
q:
	m.G0 = c
	if q == 0 {
		goto d
	}
	goto c
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	u = 0
	goto i
k:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = 0
	goto m
}
func Fn403(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, d, h, i, b, e, j, k, C, l, n, o, p, D, q, E int32
	var r, F, s, G, c, t, u, H, I, v, J, w, K, x, y, L int32
	var f, z, N, O, g, A, P int32
	B = m.G0
	d = B - 16
	m.G0 = d
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if E != 0 {
		g = q
		goto c
	}
	r = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Fn165(m, l0)
	a = m.M
	if s == 0 {
		goto d
	}
	G = m.G0
	c = G - 16
	m.G0 = c
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto h
	}
	H = Fn4805(m)
	a = m.M
	I = Fn3721(m, H, 1)
	a = m.M
	if I == 0 {
		goto i
	}
h:
	Fn95(m, l0)
	a = m.M
i:
	v = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		f = v
		goto e
	}
	w = l0 + 8
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Fn70(m, l0, 698)
	a = m.M
	if x == 0 {
		goto f
	}
	y = Fn261(m, l0)
	a = m.M
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	L = Fn96(m, l0, c)
	a = m.M
	f = L
e:
	z = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = N + -1
	m.G0 = c + 16
	O = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	g = 20244784
c:
	A = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = P + -1
	m.G0 = d + 16
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, D, 16915269)
	a = m.M
	goto b
g:
	e = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(e) {
		p = 0
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if C != 0 {
		n = 1
		o = j
		goto k
	}
	Fn3722(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(e) <= uint32(l+k))
	o = l
k:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(e))
j:
	m.G0 = e
	if p == 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	g = q
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	f = v
	goto e
}
func Fn404(m *base.Module, l0 int32) int32 {
	a := m.M
	var B, d, h, i, b, e, j, k, C, l, n, o, p, D, q, E int32
	var r, F, s, G, c, t, u, H, I, v, J, w, K, x, y, L int32
	var f, z, N, O, g, A, P int32
	B = m.G0
	d = B - 16
	m.G0 = d
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto g
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	q = 0
	E = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if E != 0 {
		g = q
		goto c
	}
	r = l0 + 8
	F = *(*int32)(unsafe.Add(a, uint32(r)))
	s = Fn162(m, l0)
	a = m.M
	if s == 0 {
		goto d
	}
	G = m.G0
	c = G - 16
	m.G0 = c
	t = l0 + 88
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = u + 1
	if u == 4000 {
		goto h
	}
	H = Fn4805(m)
	a = m.M
	I = Fn3721(m, H, 1)
	a = m.M
	if I == 0 {
		goto i
	}
h:
	Fn95(m, l0)
	a = m.M
i:
	v = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if J != 0 {
		f = v
		goto e
	}
	w = l0 + 8
	K = *(*int32)(unsafe.Add(a, uint32(w)))
	x = Fn70(m, l0, 698)
	a = m.M
	if x == 0 {
		goto f
	}
	y = Fn261(m, l0)
	a = m.M
	if y == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	L = Fn96(m, l0, c)
	a = m.M
	f = L
e:
	z = l0 + 88
	N = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = N + -1
	m.G0 = c + 16
	O = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if O != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	g = 20244784
c:
	A = l0 + 88
	P = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = P + -1
	m.G0 = d + 16
	return g
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	D = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, D, 16915269)
	a = m.M
	goto b
g:
	e = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(e) {
		p = 0
		goto j
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if C != 0 {
		n = 1
		o = j
		goto k
	}
	Fn3722(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(e) <= uint32(l+k))
	o = l
k:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(e))
j:
	m.G0 = e
	if p == 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	g = q
	goto c
f:
	*(*int32)(unsafe.Add(a, uint32(w))) = K
	f = v
	goto e
}
func Fn405(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, c, i, j, b, d, k, l, y, n, o, p, q, z, r, A int32
	var s, e, B, C, D, f, E, t, F, u, g, v, h, w, G int32
	x = m.G0
	c = x - 16
	m.G0 = c
	i = l0 + 88
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = j + 1
	if j == 4000 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = 0
	A = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if A != 0 {
		h = r
		goto c
	}
	s = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(s)))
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
	t = *(*int32)(unsafe.Add(a, uint32(E+f<<2)))
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F != 698 {
		u = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	u = t
h:
	g = u
i:
	if g == 0 {
		goto d
	}
	v = Fn261(m, l0)
	a = m.M
	if v == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = v
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	h = 20244784
c:
	w = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G + -1
	m.G0 = c + 16
	return h
a:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, z, 16915269)
	a = m.M
	goto b
e:
	d = m.G0
	k = *(*int32)(unsafe.Add(a, uint32(b+788)))
	l = 8192
	if uint32(k+l) < uint32(d) {
		q = 0
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if y != 0 {
		o = 1
		p = k
		goto k
	}
	Fn3722(m, b)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b+788)))
	o = base.B2i32(uint32(d) <= uint32(n+l))
	p = n
k:
	q = o & base.B2i32(uint32(p+-16384) <= uint32(d))
j:
	m.G0 = d
	if q == 0 {
		goto b
	}
	goto a
d:
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	h = r
	goto c
g:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	g = 0
	goto i
}
func Fn406(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, G, q, r, s, t, H, I, u, c, v int32
	var J, K, L, f, N, w, O, x, g, P, y, z, Q, R, S, h int32
	var T, A, U, B, i, V, C, W, X, Y, j, Z, D, aa, E, k int32
	var e, F, ab int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	I = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if I != 0 {
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 12
	J = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if c != J {
		f = c
		goto f
	}
	K = Fn64(m, l0)
	a = m.M
	if K < 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = L
f:
	N = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = *(*int32)(unsafe.Add(a, uint32(N+f<<2)))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if O != v {
		x = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	x = w
h:
	g = x
i:
	if g != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	P = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if P != 0 {
		goto a
	}
	y = 8
	z = *(*int32)(unsafe.Add(a, uint32(l0+y)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if z != Q {
		h = z
		goto j
	}
	R = Fn64(m, l0)
	a = m.M
	if R < 0 {
		goto k
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = S
j:
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	A = *(*int32)(unsafe.Add(a, uint32(T+h<<2)))
	U = *(*int32)(unsafe.Add(a, uint32(A)))
	if U != y {
		B = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	B = A
l:
	i = B
m:
	if i != 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	V = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if V != 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if C != W {
		j = C
		goto n
	}
	X = Fn64(m, l0)
	a = m.M
	if X < 0 {
		goto o
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = Y
n:
	Z = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	D = *(*int32)(unsafe.Add(a, uint32(Z+j<<2)))
	aa = *(*int32)(unsafe.Add(a, uint32(D)))
	if aa != 11 {
		E = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	E = D
p:
	k = E
q:
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	e = 0
b:
	F = l0 + 88
	ab = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = ab + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, H, 16915269)
	a = m.M
	goto d
e:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto r
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if G != 0 {
		r = 1
		s = o
		goto s
	}
	Fn3722(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
s:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
r:
	m.G0 = d
	if t == 0 {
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
}
func Fn415(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, n, b, d, o, p, E, q, r, s, t, F, G, u, c, H int32
	var I, J, f, K, v, L, w, g, N, x, O, P, Q, h, R, y int32
	var S, z, i, T, A, U, V, W, j, X, B, Y, C, k, e, D int32
	var Z int32
	l = l0 + 88
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = n + 1
	if n == 4000 {
		goto c
	}
	b = *(*int32)(unsafe.Add(a, _consts[4]))
	if b != 0 {
		goto e
	}
	Fn4734(m, 16797950, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		goto a
	}
	u = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(u)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c != H {
		f = c
		goto f
	}
	I = Fn64(m, l0)
	a = m.M
	if I < 0 {
		goto g
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
f:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(v)))
	if L != 23 {
		w = 0
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	w = v
h:
	g = w
i:
	if g != 0 {
		e = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = c
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if x != O {
		h = x
		goto j
	}
	P = Fn64(m, l0)
	a = m.M
	if P < 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	h = Q
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = *(*int32)(unsafe.Add(a, uint32(R+h<<2)))
	S = *(*int32)(unsafe.Add(a, uint32(y)))
	if S != 7 {
		z = 0
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = h + 1
	z = y
l:
	i = z
m:
	if i != 0 {
		e = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
	T = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if T != 0 {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if A != U {
		j = A
		goto n
	}
	V = Fn64(m, l0)
	a = m.M
	if V < 0 {
		goto o
	}
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	j = W
n:
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	B = *(*int32)(unsafe.Add(a, uint32(X+j<<2)))
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if Y != 22 {
		C = 0
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = j + 1
	C = B
p:
	k = C
q:
	if k != 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = c
a:
	e = 0
b:
	D = l0 + 88
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + -1
	return e
c:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4116(m, F, 16915269)
	a = m.M
	goto d
e:
	d = m.G0
	o = *(*int32)(unsafe.Add(a, uint32(b+788)))
	p = 8192
	if uint32(o+p) < uint32(d) {
		t = 0
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		r = 1
		s = o
		goto s
	}
	Fn3722(m, b)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b+788)))
	r = base.B2i32(uint32(d) <= uint32(q+p))
	s = q
s:
	t = r & base.B2i32(uint32(s+-16384) <= uint32(d))
r:
	m.G0 = d
	if t == 0 {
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
}
func Fn469(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, n, E, d, F, e, G, o, f, H, i, b, p, q, r, s int32
	var j, t, u, v, k, w, x, I, c, g, y, z, J, A, B, h int32
	var C, D, K, L int32
	_ = K
	if l1 == 0 {
		goto c
	}
	l = l0 + 16
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	if l1&3 == 0 {
		b = l1
		goto a
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if E != 0 {
		goto d
	}
	g = l1 - l1
e:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(l1+g-base.B2i32(0 < g)))))
	z = g + base.B2i32(y != 10)
	J = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	A = J - n
	B = z + A
	h = Fn2364(m, n, B+1)
	a = m.M
	if h != 0 {
		goto f
	}
	C = *(*int32)(unsafe.Add(a, uint32(l)))
	if C == 0 {
		goto g
	}
	Fn2365(m, C)
	a = m.M
g:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 15
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	return -1
c:
	return 0
f:
	D = h + A
	K = Fn12680(m, D, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = 0
	if y == 10 {
		goto h
	}
	L = 10
	*(*uint16)(unsafe.Add(a, uint32(h+B+-1))) = uint16(L)
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[6]))) = 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = D + z
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = h
	goto c
b:
	g = c - l1
	goto e
a:
	p = b + -5
	q = b + -4
i:
	r = 4
	s = p + r
	j = q + r
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	u = -2139062144
	if (16843008-t|t)&u == u {
		p = s
		q = j
		goto i
	}
	v = s
	k = j
j:
	w = 1
	x = v + w
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if I != 0 {
		v = x
		k = k + w
		goto j
	}
	c = x
	goto b
d:
	d = l1 + 1
	if d&3 == 0 {
		b = d
		goto a
	}
	F = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if F == 0 {
		c = d
		goto b
	}
	e = l1 + 2
	if e&3 == 0 {
		b = e
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if G == 0 {
		c = e
		goto b
	}
	o = 3
	f = l1 + o
	if f&o == 0 {
		b = f
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if H == 0 {
		c = f
		goto b
	}
	i = l1 + 4
	if i&3 != 0 {
		c = i
		goto b
	}
	b = i
	goto a
}
func Fn555(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, e, f, g, p, h, q, b, i, j, k, l, n, r, s int32
	var t, u, v, d int32
	_ = v
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == e {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		d = e
		goto a
	}
d:
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	b = Fn3052(m, 16920368)
	a = m.M
	if b == h {
		goto b
	}
	Fn4107(m, f, q, b)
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
	Fn2144(m, b)
	a = m.M
b:
	d = h
a:
	m.G0 = c + 16
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+24)))
	if n != 0 {
		r = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		d = r
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn4103(m, u, 17045246, c)
	a = m.M
	d = t
	goto a
}
func Fn556(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, e, f, g, p, h, q, b, i, j, k, l, n, r, s int32
	var t, u, v, d int32
	_ = v
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == e {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		d = e
		goto a
	}
d:
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	b = Fn3052(m, 16920368)
	a = m.M
	if b == h {
		goto b
	}
	Fn4107(m, f, q, b)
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
	Fn2144(m, b)
	a = m.M
b:
	d = h
a:
	m.G0 = c + 16
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+28)))
	if n != 0 {
		r = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		d = r
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn4103(m, u, 17045285, c)
	a = m.M
	d = t
	goto a
}
func Fn557(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, e, f, g, p, h, q, b, i, j, k, l, n, r, s int32
	var t, u, v, d int32
	_ = v
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == e {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		d = e
		goto a
	}
d:
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	b = Fn3052(m, 16920368)
	a = m.M
	if b == h {
		goto b
	}
	Fn4107(m, f, q, b)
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
	Fn2144(m, b)
	a = m.M
b:
	d = h
a:
	m.G0 = c + 16
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+40)))
	if n != 0 {
		r = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		d = r
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn4103(m, u, 17045091, c)
	a = m.M
	d = t
	goto a
}
func Fn558(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, c, e, f, g, p, h, q, b, i, j, k, l, n, r, s int32
	var t, u, v, d int32
	_ = v
	o = m.G0
	c = o - 16
	m.G0 = c
	if l0 != 0 {
		goto c
	}
	e = 0
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == e {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		d = e
		goto a
	}
d:
	h = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	b = Fn3052(m, 16920368)
	a = m.M
	if b == h {
		goto b
	}
	Fn4107(m, f, q, b)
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
	Fn2144(m, b)
	a = m.M
b:
	d = h
a:
	m.G0 = c + 16
	return d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	l = *(*int32)(unsafe.Add(a, uint32(k+48)))
	if l == 0 {
		goto e
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if n != 0 {
		r = m.T0[n].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		d = r
		goto a
	}
e:
	s = *(*int32)(unsafe.Add(a, uint32(k+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[1]))
	v = Fn4103(m, u, 17045324, c)
	a = m.M
	d = t
	goto a
}
func Fn573(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, l, n, D, E, F, d, o, p, e, q, h, i, G, H, r int32
	var b, s, t, u, v, j, w, I, x, J, c, y, K, f, z, A int32
	var B, C, g int32
	if l0 != 0 {
		goto d
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	n = *(*int32)(unsafe.Add(a, uint32(l+88)))
	if n == k {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if D != 0 {
		g = k
		goto a
	}
e:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	d = Fn3052(m, 16920368)
	a = m.M
	if d == E {
		goto b
	}
	Fn4107(m, l, F, d)
	a = m.M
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
	return 0
a:
	return g
d:
	e = 0
	q = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9])))
	if i == q {
		goto f
	}
	G = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[9]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[10]))) = H + -1
	Fn2197(m, i)
	a = m.M
	b = i
g:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	j = b + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	w = b + -4
	I = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | I&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = e
	*(*int32)(unsafe.Add(a, uint32(b+8))) = e
	x = s + 3824
	J = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	c = b
h:
	if c == 0 {
		g = e
		goto a
	}
	y = 0
	K = Fn1576(m, c, l0)
	a = m.M
	if K < y {
		goto i
	}
	f = 20198636
j:
	if f != 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		g = e
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	if A != 0 {
		g = e
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
l:
	c = q
	goto h
f:
	r = Fn4220(m, 20187664)
	a = m.M
	if r == 0 {
		goto l
	}
	b = r
	goto g
k:
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < B {
		goto c
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = C
	if C != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	g = c
	goto a
i:
	f = y
	goto j
}
func Fn597(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, c, s, g, t, u, v, h, e, f, i, w, x, j, k, y int32
	var z, A, l, n, o, d, p, q, b int32
	_ = v
	r = m.G0
	c = r - 16
	m.G0 = c
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(s+112)))
	if g != 0 {
		h = m.T0[g].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l1))) = h
		if h == 0 {
			e = 0
			f = *(*int32)(unsafe.Add(a, _consts[4]))
			i = *(*int32)(unsafe.Add(a, uint32(f+88)))
			if i == e {
				b = e
			} else {
				w = *(*int32)(unsafe.Add(a, uint32(i+4)))
				if w == 0 {
					b = e
				} else {
					x = 0
					j = *(*int32)(unsafe.Add(a, _consts[11]))
					k = *(*int32)(unsafe.Add(a, uint32(f+88)))
					if k != 0 {
						z = *(*int32)(unsafe.Add(a, uint32(k+4)))
						A = Fn4118(m, z, j)
						a = m.M
						l = A
					} else {
						y = Fn4118(m, 0, j)
						a = m.M
						l = y
					}
					if l != 0 {
						n = 0
						o = f + 88
						d = *(*int32)(unsafe.Add(a, uint32(o)))
						*(*int32)(unsafe.Add(a, uint32(o))) = n
						if d == n {
						} else {
							p = *(*int32)(unsafe.Add(a, uint32(d)))
							if 1073741823 < p {
							} else {
								q = p + -1
								*(*int32)(unsafe.Add(a, uint32(d))) = q
								if q != 0 {
								} else {
									Fn2144(m, d)
									a = m.M
								}
							}
						}
						b = x
					} else {
						b = -1
					}
				}
			}
		} else {
			b = 1
		}
	} else {
		t = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = t
		*(*int32)(unsafe.Add(a, uint32(c))) = l0
		u = *(*int32)(unsafe.Add(a, _consts[1]))
		v = Fn4103(m, u, 17050114, c)
		a = m.M
		b = -1
	}
	m.G0 = c + 16
	return b
}
func Fn629(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ah, f, ai, z, g, A, aj, B, C, D, ak, al, am, an, E, j int32
	var F, G, b, H, ao, I, ap, J, K, aq, L, r, N, O, ar, P int32
	var as, Q, at, R, au, S, av, k, T, U, l, aw, n, V, W, o int32
	var ax, p, X, Y, Z, q, ay, aa, e, c, d, az, s, w, aA, ab int32
	var ac, ad, x, y, t, h, i, u, ae, aB, af, ag, v int32
	ah = m.G0
	f = ah - 48
	m.G0 = f
	ai = m.G0
	z = ai - 16
	m.G0 = z
	g = Fn507(m, l2)
	a = m.M
	if g != 0 {
		goto l
	}
	b = -1
d:
	m.G0 = z + 16
	if b != -1 {
		goto m
	}
	H = 0
	ao = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(ao+88)))
	if I == H {
		J = H
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(I+4)))
	J = ap
n:
	if J == 0 {
		goto h
	}
	K = 0
	aq = *(*int32)(unsafe.Add(a, _consts[4]))
	L = aq + 88
	r = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = K
	if r == K {
		goto e
	}
	N = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < N {
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = O
	if O != 0 {
		goto e
	}
	Fn2144(m, r)
	a = m.M
e:
	ar = Fn516(m, l2, f+4, 0)
	a = m.M
	if ar != 0 {
		v = -1
		goto f
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if P != 0 {
		goto o
	}
	R = 1
p:
	Fn515(m, f+4)
	a = m.M
	v = R
f:
	m.G0 = f + 48
	return v
q:
	S = 0
	if l0&3 == S {
		goto i
	}
	if l1 == 0 {
		goto i
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if av != b&255 {
		goto r
	}
	h = l0
	i = l1
b:
	u = h
	ae = i
s:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aB != b&255 {
		goto t
	}
	ag = u
u:
	v = base.B2i32(ag != 0)
	goto f
h:
	au = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, au, 17038282)
	a = m.M
	v = -1
	goto f
m:
	if uint32(b) < 256 {
		goto q
	}
	goto h
l:
	A = Fn1656(m, g)
	a = m.M
	if A != -1 {
		j = A
		goto j
	}
	aj = 0
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if C == aj {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if D == 0 {
		goto g
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[12]))
	am = Fn4118(m, D, al)
	a = m.M
	if am == ak {
		goto g
	}
	Fn4109(m, B)
	a = m.M
	an = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if an&3 == 2 {
		goto v
	}
	E = 2147483647
w:
	j = E
j:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < F {
		b = j
		goto d
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = G
	if G != 0 {
		b = j
		goto d
	}
	Fn2144(m, g)
	a = m.M
	b = j
	goto d
g:
	j = -1
	goto j
v:
	E = -2147483648
	goto w
o:
	as = *(*int32)(unsafe.Add(a, uint32(f)+4))
	Q = -1
	at = Fn624(m, l0, l1, as, P, Q, 1)
	a = m.M
	R = int32(uint32(at^Q) >> 31)
	goto p
c:
	ag = 0
	goto u
a:
	if e == 0 {
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if az == b&255 {
		y = c
		t = d
		goto k
	}
	if uint32(d) < 4 {
		y = c
		t = d
		goto k
	}
	s = c
	w = d
x:
	aA = *(*int32)(unsafe.Add(a, uint32(s)))
	ab = aA ^ b&255*16843009
	ac = -2139062144
	if (16843008-ab|ab)&ac != ac {
		h = s
		i = w
		goto b
	}
	ad = s + 4
	x = w + -4
	if 3 < uint32(x) {
		s = ad
		w = x
		goto x
	}
	y = ad
	t = x
k:
	if t == 0 {
		goto c
	}
	h = y
	i = t
	goto b
i:
	e = base.B2i32(l1 != S)
	c = l0
	d = l1
	goto a
r:
	k = l1 + -1
	T = 0
	U = base.B2i32(k != T)
	l = l0 + 1
	if l&3 == T {
		e = U
		c = l
		d = k
		goto a
	}
	if k == 0 {
		e = U
		c = l
		d = k
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aw == b&255 {
		h = l
		i = k
		goto b
	}
	n = l1 + -2
	V = 0
	W = base.B2i32(n != V)
	o = l0 + 2
	if o&3 == V {
		e = W
		c = o
		d = n
		goto a
	}
	if n == 0 {
		e = W
		c = o
		d = n
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ax == b&255 {
		h = o
		i = n
		goto b
	}
	p = l1 + -3
	X = 0
	Y = base.B2i32(p != X)
	Z = 3
	q = l0 + Z
	if q&Z == X {
		e = Y
		c = q
		d = p
		goto a
	}
	if p == 0 {
		e = Y
		c = q
		d = p
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay == b&255 {
		h = q
		i = p
		goto b
	}
	aa = l1 + -4
	e = base.B2i32(aa != 0)
	c = l0 + 4
	d = aa
	goto a
t:
	af = ae + -1
	if af != 0 {
		u = u + 1
		ae = af
		goto s
	}
	goto c
	goto c
}
func Fn648(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, k, B, C, D, l, d, j, E, n, o, g, p, q, h int32
	var r, s, t, F, u, v, w, G, H, e, I, c, x, J, K, i int32
	var y, z, f int32
	A = m.G0
	b = A - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	if k != 0 {
		goto e
	}
	Fn4734(m, 16905253, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 16
	return f
c:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(F+12)))
	v = Fn12692(m, u, 46)
	a = m.M
	if v != 0 {
		goto f
	}
	w = u
g:
	G = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	e = Fn762(m, G, H, 1, 16784489)
	a = m.M
	if e != 0 {
		goto h
	}
	f = 0
	goto a
i:
	C = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[13])))
	if C == 0 {
		goto c
	}
	D = 0
	l = *(*int32)(unsafe.Add(a, _consts[14]))
	d = Fn3052(m, 16935859)
	a = m.M
	if d != 0 {
		goto j
	}
	t = -1
k:
	if t != 0 {
		f = D
		goto a
	}
	goto c
e:
	B = *(*int32)(unsafe.Add(a, uint32(k+8)))
	goto i
j:
	j = 0
	E = *(*int32)(unsafe.Add(a, _consts[15]))
	if l != 0 {
		goto l
	}
	n = E
m:
	o = 0
	g = Fn3416(m, d, n, 1, o, o)
	a = m.M
	if g != 0 {
		goto n
	}
	h = -1
b:
	r = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	t = h
	goto k
n:
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		h = j
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		h = j
		goto b
	}
	Fn2144(m, g)
	a = m.M
	h = j
	goto b
l:
	n = l
	goto m
f:
	w = v + 1
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	I = m.G0
	c = I - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	x = c + 12
	Fn2994(m, x)
	a = m.M
	J = Fn3065(m, x, 17036786, b)
	a = m.M
	if -1 < J {
		goto o
	}
	Fn2998(m, c+12)
	a = m.M
	i = 0
p:
	m.G0 = c + 48
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		f = i
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		f = i
		goto a
	}
	Fn2144(m, e)
	a = m.M
	f = i
	goto a
o:
	K = Fn3011(m, c+12)
	a = m.M
	i = K
	goto p
}
func Fn741(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, f, c, g, h, b, i, j, d, k int32
	if l0 != 0 {
		if uint32(l0) < 2147483631 {
			c = l0 + 17
			if l1 == 0 {
				h = Fn2372(m, c)
				a = m.M
				b = h
			} else {
				g = Fn2373(m, 1, c)
				a = m.M
				b = g
			}
			if b != 0 {
				*(*int32)(unsafe.Add(a, uint32(b+4))) = 20154224
				d = *(*int32)(unsafe.Add(a, _consts[16]))
				if 1073741823 < d {
				} else {
					*(*int32)(unsafe.Add(a, _consts[16])) = d + 1
				}
				Fn2197(m, b)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
				*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
				if l1 != 0 {
				} else {
					k = 0
					*(*uint8)(unsafe.Add(a, uint32(b+l0+16))) = uint8(k)
				}
				return b
			}
			i = *(*int32)(unsafe.Add(a, _consts[4]))
			j = Fn1132(m, i)
			a = m.M
			return j
		}
		e = 0
		f = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, f, 16928966)
		a = m.M
		return e
	}
	return 20268832
}
func Fn760(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, f, C, D, o, d, E, F, G, p, H, I, J, K, b, L int32
	var q, N, g, O, h, P, i, Q, j, c, r, s, t, u, k, v int32
	var w, x, l, y, z, R, e, A, S, T, n int32
	_, _, _ = C, G, K
	B = m.G0
	f = B - 16
	m.G0 = f
	if l1 != 0 {
		goto e
	}
	C = 0
	D = m.G0
	o = 16
	d = D - o
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = 16960689
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1352
	E = *(*int32)(unsafe.Add(a, _consts[4]))
	F = *(*int32)(unsafe.Add(a, _consts[7]))
	G = Fn4108(m, E, F, 16879944, d)
	a = m.M
	m.G0 = d + o
c:
	n = -1
d:
	m.G0 = f + 16
	return n
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if H&8 == 0 {
		I = *(*int32)(unsafe.Add(a, uint32(p+12)))
		*(*int32)(unsafe.Add(a, uint32(f))) = I
		J = *(*int32)(unsafe.Add(a, _consts[1]))
		K = Fn4103(m, J, 16944285, f)
		a = m.M
		goto c
	}
	b = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(l1))) = b
	if l2 != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(l2))) = L
		n = 0
		goto d
	}
	q = 0
	if b&3 == q {
		c = b
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if N != 0 {
		goto f
	}
	A = b - b
g:
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if A == S {
		n = q
		goto d
	}
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, T, 16912549)
	a = m.M
	goto c
b:
	A = e - b
	goto g
a:
	r = c + -5
	s = c + -4
h:
	t = 4
	u = r + t
	k = s + t
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	w = -2139062144
	if (16843008-v|v)&w == w {
		r = u
		s = k
		goto h
	}
	x = u
	l = k
i:
	y = 1
	z = x + y
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if R != 0 {
		x = z
		l = l + y
		goto i
	}
	e = z
	goto b
f:
	g = l0 + 17
	if g&3 == 0 {
		c = g
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if O == 0 {
		e = g
		goto b
	}
	h = l0 + 18
	if h&3 == 0 {
		c = h
		goto a
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if P == 0 {
		e = h
		goto b
	}
	i = l0 + 19
	if i&3 == 0 {
		c = i
		goto a
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if Q == 0 {
		e = i
		goto b
	}
	j = l0 + 20
	if j&3 != 0 {
		e = j
		goto b
	}
	c = j
	goto a
}
func Fn774(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, w, x, y, f, c, z, A, B, g, h, d, i, j, C, D int32
	var k, l, b, n, E, o, p, q, r, s, e, t, F, u, G int32
	_, _ = x, B
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&8 != 0 {
		g = 20154512
		h = 0
		d = *(*int32)(unsafe.Add(a, _consts[17]))
		i = *(*int32)(unsafe.Add(a, _consts[18]))
		if d&4 == h {
			l = i
		} else {
			j = *(*int32)(unsafe.Add(a, _consts[19]))
			C = *(*int32)(unsafe.Add(a, uint32(j+16)))
			D = *(*int32)(unsafe.Add(a, uint32(j+12)))
			k = C + D
			l = i + k<<2 + (k+3)&-4 + 4
		}
		b = Fn4221(m, l, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
		a = m.M
		if b == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b+4))) = g
			n = *(*int32)(unsafe.Add(a, _consts[20]))
			if 1073741823 < n {
			} else {
				*(*int32)(unsafe.Add(a, _consts[20])) = n + 1
			}
			Fn2197(m, b)
			a = m.M
			E = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
			if E&4 == 0 {
			} else {
				Fn1893(m, b, g)
				a = m.M
			}
		}
		if b != 0 {
			*(*int32)(unsafe.Add(a, uint32(b+8))) = 0
			o = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < o {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = o + 1
			}
			p = *(*int32)(unsafe.Add(a, _consts[8]))
			q = *(*int32)(unsafe.Add(a, uint32(p+3836)))
			r = q + 4
			s = *(*int32)(unsafe.Add(a, uint32(r)))
			e = b + -8
			*(*int32)(unsafe.Add(a, uint32(s))) = e
			t = b + -4
			F = *(*int32)(unsafe.Add(a, uint32(t)))
			*(*int32)(unsafe.Add(a, uint32(t))) = s | F&3
			*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
			u = p + 3824
			G = *(*int32)(unsafe.Add(a, uint32(u)))
			*(*int32)(unsafe.Add(a, uint32(u))) = G + 1
			*(*int32)(unsafe.Add(a, uint32(e))) = q
			*(*int32)(unsafe.Add(a, uint32(r))) = e
			return b
		}
		return 0
	}
	x = 0
	y = m.G0
	f = 16
	c = y - f
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = 16960689
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 3632
	z = *(*int32)(unsafe.Add(a, _consts[4]))
	A = *(*int32)(unsafe.Add(a, _consts[7]))
	B = Fn4108(m, z, A, 16879944, c)
	a = m.M
	m.G0 = c + f
	return 0
}
func Fn804(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, ak, c, o, al, f, g, C, D, E, F, am, G, H, an, I int32
	var J, ao, p, ap, aq, q, K, h, L, N, O, P, ar, Q, R, as int32
	var S, T, at, r, au, av, s, aw, d, j, t, ax, b, ay, U, V int32
	var az, aA, aB, aC, aD, W, u, aE, aF, aG, X, Y, Z, aH, aI, aJ int32
	var k, v, w, aa, ab, ac, x, y, ad, ae, z, l, af, ag, A, ah int32
	var ai, B, aj, e, n int32
	_ = aD
	i = 0
	ak = m.G0
	c = ak - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	o = 2147483647
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	if uint32(l2+-1) < 3 {
		goto r
	}
	al = Fn4245(m, 16790951, l2, 1, 3)
	a = m.M
	if al == 0 {
		n = i
		goto b
	}
r:
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		d = o
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	C = c + 12
	if g == 20198636 {
		p = 1
		goto c
	}
	D = *(*int32)(unsafe.Add(a, _consts[4]))
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if E != 20189268 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(F) {
		goto g
	}
	am = *(*int32)(unsafe.Add(a, uint32(g+12)))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(C))) = am * (G - F&3)
	q = G
h:
	if q == 0 {
		n = i
		goto b
	}
	if l2 == 2 {
		d = o
		goto f
	}
	K = 8
	h = *(*int32)(unsafe.Add(a, uint32(l1+K)))
	L = c + K
	if h == 20198636 {
		r = 1
		goto d
	}
	N = *(*int32)(unsafe.Add(a, _consts[4]))
	O = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if O != 20189268 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(P) {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h+12)))
	Q = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = ar * (Q - P&3)
	s = Q
j:
	if s == 0 {
		n = i
		goto b
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d = aw
f:
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ax = m.G0
	b = ax - 64
	m.G0 = b
	ay = Fn514(m, f)
	a = m.M
	if ay != 0 {
		goto s
	}
	U = *(*int32)(unsafe.Add(a, uint32(f+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+48)))
	if V == 0 {
		goto t
	}
	az = *(*int32)(unsafe.Add(a, uint32(V+132)))
	if az != 0 {
		goto u
	}
t:
	aA = *(*int32)(unsafe.Add(a, uint32(U+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = aA
	aB = 0
	aC = *(*int32)(unsafe.Add(a, _consts[1]))
	aD = Fn4103(m, aC, 17043704, b)
	a = m.M
	e = aB
a:
	m.G0 = b + 64
	n = e
b:
	m.G0 = c + 16
	return n
k:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, D, aq, 16943332)
	a = m.M
	q = ap
	goto h
c:
	q = p
	goto h
g:
	H = *(*int32)(unsafe.Add(a, uint32(E+48)))
	if H == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(H+132)))
	if an == 0 {
		goto k
	}
	I = Fn505(m, g, 0)
	a = m.M
	if I != -1 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(D+88)))
	if J == 0 {
		goto l
	}
	ao = *(*int32)(unsafe.Add(a, uint32(J+4)))
	if ao != 0 {
		p = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(C))) = I
	p = 1
	goto c
m:
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, N, av, 16943332)
	a = m.M
	s = au
	goto j
d:
	s = r
	goto j
i:
	R = *(*int32)(unsafe.Add(a, uint32(O+48)))
	if R == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(R+132)))
	if as == 0 {
		goto m
	}
	S = Fn505(m, h, 0)
	a = m.M
	if S != -1 {
		goto n
	}
	T = *(*int32)(unsafe.Add(a, uint32(N+88)))
	if T == 0 {
		goto n
	}
	at = *(*int32)(unsafe.Add(a, uint32(T+4)))
	if at != 0 {
		r = 0
		goto d
	}
n:
	*(*int32)(unsafe.Add(a, uint32(L))) = S
	r = 1
	goto d
e:
	if j < d {
		x = j
		goto o
	}
	if d <= -1 {
		goto v
	}
	x = d
o:
	y = 0
	ad = t + j
	if y < ad {
		goto w
	}
	ae = y
x:
	if t < 0 {
		goto y
	}
	z = t
z:
	l = x - z
	if l < 0 {
		B = y
		goto p
	}
	if k != 0 {
		goto A
	}
	af = l + 1
	if af < l {
		goto B
	}
	ag = af
C:
	B = ag
p:
	aj = Fn1670(m, B)
	a = m.M
	if v != 0 {
		e = aj
		goto a
	}
	Fn515(m, b+16)
	a = m.M
	e = aj
	goto a
s:
	if f != 0 {
		goto D
	}
	Y = 1
	k = Y
	v = Y
	w = b + 63
	goto e
u:
	W = 0
	u = Fn505(m, f, W)
	a = m.M
	if u != -1 {
		goto E
	}
	aE = Fn4117(m)
	a = m.M
	if aE == 0 {
		goto q
	}
	e = W
	goto a
F:
	*(*uint8)(unsafe.Add(a, uint32(b)+63)) = uint8(u)
	X = 1
	k = X
	v = X
	w = b + 63
	goto e
q:
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, aG, 17038282)
	a = m.M
	e = aF
	goto a
E:
	if uint32(u) < 256 {
		goto F
	}
	goto q
D:
	Z = 0
	aH = Fn516(m, f, b+16, Z)
	a = m.M
	if aH != 0 {
		e = Z
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(b)+24))
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	k = aI
	v = 0
	w = aJ
	goto e
v:
	aa = d + j
	ab = 0
	if ab < aa {
		goto G
	}
	ac = ab
H:
	x = ac
	goto o
G:
	ac = aa
	goto H
w:
	ae = ad
	goto x
y:
	z = ae
	goto z
A:
	A = 0
	ah = Fn624(m, l0+16+z, l, w, k, 2147483647, A)
	a = m.M
	if A < ah {
		goto I
	}
	ai = A
J:
	B = ai
	goto p
B:
	ag = 2147483647
	goto C
I:
	ai = ah
	goto J
}
func Fn806(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, E, b, g, F, G, c, n, o, p, q, H, r, s, I, t int32
	var u, J, h, K, L, i, v, d, w, x, y, z, N, A, B, O int32
	var C, D, P, j, Q, R, k, S, l, T, U, V, f int32
	e = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	F = Fn4245(m, 16898726, l2, 1, 3)
	a = m.M
	if F == 0 {
		f = e
		goto a
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 20198636 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 20189268 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = H * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 20198636 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 20189268 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = N * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn631(m, l0+16, T, 16898726, G, U, l, 1)
	a = m.M
	f = V
a:
	m.G0 = b + 16
	return f
i:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, o, L, 16943332)
	a = m.M
	i = K
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if I == 0 {
		goto i
	}
	t = Fn505(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if J != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, x, R, 16943332)
	a = m.M
	k = Q
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if O == 0 {
		goto k
	}
	C = Fn505(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if P != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
}
func Fn808(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, G, b, g, H, I, c, n, o, p, q, J, r, s, K, t int32
	var u, L, h, N, O, i, v, d, w, x, y, z, P, A, B, Q int32
	var C, D, R, j, S, T, k, U, l, V, W, E, X, F, f int32
	e = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	H = Fn4245(m, 16944799, l2, 1, 3)
	a = m.M
	if H == 0 {
		f = e
		goto a
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 20198636 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 20189268 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = J * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 20198636 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 20189268 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = P * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = U
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn623(m, l0+16, V, I, W, l, 1)
	a = m.M
	if E == -2 {
		F = 0
		goto n
	}
	X = Fn1670(m, E)
	a = m.M
	F = X
n:
	f = F
a:
	m.G0 = b + 16
	return f
i:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, o, O, 16943332)
	a = m.M
	i = N
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if K == 0 {
		goto i
	}
	t = Fn505(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if L != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, x, T, 16943332)
	a = m.M
	k = S
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if Q == 0 {
		goto k
	}
	C = Fn505(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if R != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
}
func Fn811(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, H, b, g, I, J, c, n, o, p, q, K, r, s, L, t int32
	var u, N, h, O, P, i, v, d, w, x, y, z, Q, A, B, R int32
	var C, D, S, j, T, U, k, V, l, W, X, E, Y, Z, aa, F int32
	var G, f int32
	e = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	I = Fn4245(m, 16785308, l2, 1, 3)
	a = m.M
	if I == 0 {
		f = e
		goto a
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 20198636 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 20189268 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = K * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 20198636 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 20189268 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Q * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn623(m, l0+16, W, J, X, l, 1)
	a = m.M
	switch E + 2 {
	case 0:
		F = 0
		goto n
	case 1:
		goto o
	default:
	}
	aa = Fn1670(m, E)
	a = m.M
	F = aa
n:
	G = F
p:
	f = G
a:
	m.G0 = b + 16
	return f
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, o, P, 16943332)
	a = m.M
	i = O
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if L == 0 {
		goto i
	}
	t = Fn505(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if N != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, x, U, 16943332)
	a = m.M
	k = T
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if R == 0 {
		goto k
	}
	C = Fn505(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if S != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
o:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, Z, 16943728)
	a = m.M
	G = Y
	goto p
}
func Fn830(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, G, b, g, H, I, c, n, o, p, q, J, r, s, K, t int32
	var u, L, h, N, O, i, v, d, w, x, y, z, P, A, B, Q int32
	var C, D, R, j, S, T, k, U, l, V, W, E, X, F, f int32
	e = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	H = Fn4245(m, 16944798, l2, 1, 3)
	a = m.M
	if H == 0 {
		f = e
		goto a
	}
m:
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 20198636 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 20189268 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = J * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 20198636 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 20189268 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = P * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = U
d:
	V = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	W = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn623(m, l0+16, V, I, W, l, -1)
	a = m.M
	if E == -2 {
		F = 0
		goto n
	}
	X = Fn1670(m, E)
	a = m.M
	F = X
n:
	f = F
a:
	m.G0 = b + 16
	return f
i:
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, o, O, 16943332)
	a = m.M
	i = N
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	K = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if K == 0 {
		goto i
	}
	t = Fn505(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	L = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if L != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, x, T, 16943332)
	a = m.M
	k = S
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	Q = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if Q == 0 {
		goto k
	}
	C = Fn505(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	R = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if R != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
}
func Fn831(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, H, b, g, I, J, c, n, o, p, q, K, r, s, L, t int32
	var u, N, h, O, P, i, v, d, w, x, y, z, Q, A, B, R int32
	var C, D, S, j, T, U, k, V, l, W, X, E, Y, Z, aa, F int32
	var G, f int32
	e = 0
	H = m.G0
	b = H - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	I = Fn4245(m, 16785284, l2, 1, 3)
	a = m.M
	if I == 0 {
		f = e
		goto a
	}
m:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 20198636 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 20189268 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	K = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = K * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 20198636 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 20189268 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = Q * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = V
d:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	X = *(*int32)(unsafe.Add(a, uint32(b)+12))
	E = Fn623(m, l0+16, W, J, X, l, -1)
	a = m.M
	switch E + 2 {
	case 0:
		F = 0
		goto n
	case 1:
		goto o
	default:
	}
	aa = Fn1670(m, E)
	a = m.M
	F = aa
n:
	G = F
p:
	f = G
a:
	m.G0 = b + 16
	return f
i:
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, o, P, 16943332)
	a = m.M
	i = O
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if L == 0 {
		goto i
	}
	t = Fn505(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	N = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if N != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, x, U, 16943332)
	a = m.M
	k = T
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if R == 0 {
		goto k
	}
	C = Fn505(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	S = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if S != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
o:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, Z, 16943728)
	a = m.M
	G = Y
	goto p
}
func Fn838(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, E, b, g, F, G, c, n, o, p, q, H, r, s, I, t int32
	var u, J, h, K, L, i, v, d, w, x, y, z, N, A, B, O int32
	var C, D, P, j, Q, R, k, S, l, T, U, V, f int32
	e = 0
	E = m.G0
	b = E - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	g = 2147483647
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	if uint32(l2+-1) < 3 {
		goto m
	}
	F = Fn4245(m, 16898715, l2, 1, 3)
	a = m.M
	if F == 0 {
		f = e
		goto a
	}
m:
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		l = g
		goto d
	}
	c = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = b + 12
	if c == 20198636 {
		h = 1
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 20189268 {
		goto e
	}
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(q) {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+12)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = H * (r - q&3)
	i = r
f:
	if i == 0 {
		f = e
		goto a
	}
	if l2 == 2 {
		l = g
		goto d
	}
	v = 8
	d = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	w = b + v
	if d == 20198636 {
		j = 1
		goto c
	}
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	y = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if y != 20189268 {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if 15 < uint32(z) {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(d+12)))
	A = 1
	*(*int32)(unsafe.Add(a, uint32(w))) = N * (A - z&3)
	k = A
h:
	if k == 0 {
		f = e
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l = S
d:
	T = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	U = *(*int32)(unsafe.Add(a, uint32(b)+12))
	V = Fn631(m, l0+16, T, 16898715, G, U, l, -1)
	a = m.M
	f = V
a:
	m.G0 = b + 16
	return f
i:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, o, L, 16943332)
	a = m.M
	i = K
	goto f
b:
	i = h
	goto f
e:
	s = *(*int32)(unsafe.Add(a, uint32(p+48)))
	if s == 0 {
		goto i
	}
	I = *(*int32)(unsafe.Add(a, uint32(s+132)))
	if I == 0 {
		goto i
	}
	t = Fn505(m, c, 0)
	a = m.M
	if t != -1 {
		goto j
	}
	u = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if u == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if J != 0 {
		h = 0
		goto b
	}
j:
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	h = 1
	goto b
k:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, x, R, 16943332)
	a = m.M
	k = Q
	goto h
c:
	k = j
	goto h
g:
	B = *(*int32)(unsafe.Add(a, uint32(y+48)))
	if B == 0 {
		goto k
	}
	O = *(*int32)(unsafe.Add(a, uint32(B+132)))
	if O == 0 {
		goto k
	}
	C = Fn505(m, d, 0)
	a = m.M
	if C != -1 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if D == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if P != 0 {
		j = 0
		goto c
	}
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = C
	j = 1
	goto c
}
func Fn929(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aS, b, aT, R, s, S, f, t, T, u, U, V, W, d, X, g int32
	var h, aU, aV, Y, aW, aX, v, Z, aa, ab, ac, ad, w, ae, x, af int32
	var aY, ag, ah, i, aZ, ai, a0, a1, aj, ak, al, a2, y, am, an, a3 int32
	var z, a4, A, ao, j, c, a5, ap, aq, B, C, ar, as, at, D, au int32
	var av, aw, k, a6, ax, a7, ay, a8, az, l, E, n, a9, o, F, G int32
	var aA, aB, p, aC, e, H, aD, I, aE, aF, aG, aH, J, aI, K, aJ int32
	var aK, L, aL, aM, aN, q, ba, aO, N, aP, aQ, O, bb, P, aR, bc int32
	var Q, r int32
	aS = m.G0
	b = aS - 32
	m.G0 = b
	if -1 < l1 {
		goto i
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	r = aT
a:
	m.G0 = b + 32
	return r
i:
	R = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	if R == 0 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(R+68)))
	if s == 0 {
		goto d
	}
	S = 2
	f = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	t = s + int32(uint32(l1)>>1)*f
	T = t + S
	u = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if uint32(f) < 3 {
		i = u
		goto e
	}
	U = f + -2
	V = 3
	W = U & V
	if uint32((f+-3)&255) < uint32(V) {
		ab = T
		ac = u
		ad = S
		goto j
	}
	d = 32
	X = u
	g = 0
k:
	h = t + g
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h+6))))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(h+5))))
	Y = 4
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(h+Y))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(h+3))))
	v = int32(int64(aU<<(uint(d)%32)) | int64(int32(int64(aV<<(uint(d+-8)%32))|int64(int32(int64(aW<<(uint(d+-16)%32))|int64(int32(int64(aX<<(uint(d+-24)%32))|int64(X))))))))
	Z = g + Y
	if U&-4 != Z {
		d = d + 32
		X = v
		g = Z
		goto k
	}
	if W == 0 {
		i = v
		goto e
	}
	aa = g + 6
	ab = aa + t
	ac = v
	ad = aa
j:
	w = ab + 1
	ae = ac
	x = ad<<3 + -8
	af = W
l:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	ag = int32(int64(aY<<(uint(x)%32)) | int64(ae))
	ah = af + -1
	if ah != 0 {
		w = w + 1
		ae = ag
		x = x + 8
		af = ah
		goto l
	}
	i = ag
e:
	if i != 0 {
		goto m
	}
	ai = -1
n:
	r = ai
	goto a
d:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if a0<<1 <= l1 {
		r = -1
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = -1
	a1 = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a1
	aj = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	ak = aj + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ak
	al = 8
	a2 = *(*int32)(unsafe.Add(a, uint32(aj+al)))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ak + a2
	y = b + al
	am = b + 12
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an <= l1 {
		goto o
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(y)))
	G = a3
p:
	if G <= l1 {
		goto q
	}
	aA = b + 24
	aB = b + 20
	p = G
r:
	if 1 <= p {
		goto s
	}
	Q = -1
f:
	r = Q
	goto a
m:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	ai = i + aZ + -2
	goto n
q:
	bc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	Q = bc
	goto f
g:
	Q = aR
	goto f
o:
	z = b + 24
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(b+28)))
	ao = b + 20
	j = an
	c = a4
t:
	if uint32(A) <= uint32(c) {
		aR = -1
		goto g
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	switch int32(uint32(a5)>>3)&15 + -11 {
	case 0:
		k = 1
		goto b
	case 1:
		goto u
	case 2, 3:
		goto v
	default:
	}
	k = 0
b:
	a6 = *(*int32)(unsafe.Add(a, uint32(ao)))
	ax = a6 + k
	*(*int32)(unsafe.Add(a, uint32(ao))) = ax
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*int32)(unsafe.Add(a, uint32(y))) = j
	if uint32(a7) < 248 {
		goto w
	}
	ay = -1
x:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = ay
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	az = 1
	l = c + az
	*(*int32)(unsafe.Add(a, uint32(z))) = l
	E = a8<<(uint(az)%32)&14 + j + 2
	*(*int32)(unsafe.Add(a, uint32(am))) = E
	if uint32(A) <= uint32(l) {
		F = l
		goto h
	}
	n = l
y:
	a9 = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if a9 <= -1 {
		F = n
		goto h
	}
	o = n + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = o
	if uint32(o) < uint32(A) {
		n = o
		goto y
	}
	F = o
h:
	if E <= l1 {
		j = E
		c = F
		goto t
	}
	G = j
	goto p
u:
	k = 2
	goto b
v:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	aq = ap & 63
	if ap&64 == 0 {
		D = aq
		goto z
	}
	B = 6
	C = c + 2
	ar = aq
A:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	at = int32(int64(as&63<<(uint(B)%32)) | int64(ar))
	if as&64 != 0 {
		B = B + 6
		C = C + 1
		ar = at
		goto A
	}
	D = at
z:
	au = 1
	av = int32(uint32(D) >> (uint(au) % 32))
	if D&au != 0 {
		goto B
	}
	aw = av
C:
	k = aw
	goto b
B:
	aw = 0 - av
	goto C
w:
	ay = ax
	goto x
D:
	aR = P
	goto g
s:
	aC = *(*int32)(unsafe.Add(a, uint32(aA)))
	e = aC + 1
	H = aC + -2
E:
	aD = e + -2
	*(*int32)(unsafe.Add(a, uint32(aA))) = aD
	I = -1
	aE = e + I
	aF = int32(*(*int8)(unsafe.Add(a, uint32(aD))))
	if I < aF {
		e = aE
		H = H + I
		goto E
	}
	switch int32(uint32(aF)>>3)&15 + -11 {
	case 0:
		q = -1
		goto c
	case 1:
		goto F
	case 2, 3:
		goto G
	default:
	}
	q = 0
c:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = p
	ba = *(*int32)(unsafe.Add(a, uint32(aB)))
	aO = ba + q
	*(*int32)(unsafe.Add(a, uint32(aB))) = aO
	N = H
H:
	aP = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	aQ = -1
	if aQ < aP {
		N = N + aQ
		goto H
	}
	O = p - aP<<1&14 + -2
	*(*int32)(unsafe.Add(a, uint32(y))) = O
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(e+-3))))
	if uint32(bb) < 248 {
		goto I
	}
	P = -1
J:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = P
	if l1 < O {
		p = O
		goto r
	}
	goto D
F:
	q = -2
	goto c
G:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	aH = aG & 63
	if aG&64 == 0 {
		L = aH
		goto K
	}
	J = e
	aI = aH
	K = 6
L:
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	aK = int32(int64(aJ&63<<(uint(K)%32)) | int64(aI))
	if aJ&64 != 0 {
		J = J + 1
		aI = aK
		K = K + 6
		goto L
	}
	L = aK
K:
	aL = 1
	aM = int32(uint32(L) >> (uint(aL) % 32))
	if L&aL != 0 {
		goto M
	}
	aN = 0 - aM
N:
	q = aN
	goto c
M:
	aN = aM
	goto N
I:
	P = aO
	goto J
}
func Fn970(m *base.Module, l0 int32) float64 {
	d := m.M
	var k, q, D, e, f, g, a, r, s, b, c, l, t, u, v, w float64
	var i, n, x, j, o, y, h, z float64
	var E, F, G, H int32
	var p, A, B, C int64
	_ = G
	k = *(*float64)(unsafe.Add(d, uint32(l0)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(k)<<1) {
		goto e
	}
	q = *(*float64)(unsafe.Add(d, uint32(l0)+8))
	if uint64(base.I64_reinterpret_f64(q)<<1) < 18437736874454810624 {
		goto f
	}
e:
	if base.F64_ne(base.F64_abs(k), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto g
	}
	E = 0
	*(*int32)(unsafe.Add(d, _consts[21])) = E
	return math.Float64frombits(uint64(0x7ff0000000000000))
b:
	return z
f:
	e = base.F64_abs(k)
	f = base.F64_abs(q)
	G = base.B2i32(uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)))
	if uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)) {
		goto h
	}
	g = f
i:
	p = base.I64_reinterpret_f64(g)
	A = int64(uint64(p) >> 52)
	if A == 2047 {
		y = g
		goto c
	}
	if uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)) {
		goto j
	}
	a = e
k:
	if base.B2i32(p == 0) == 0 {
		goto l
	}
	h = a
a:
	if uint64(base.I64_reinterpret_f64(h)<<1) < 18437736874454810624 {
		goto m
	}
	*(*int32)(unsafe.Add(d, _consts[21])) = 68
	return h
g:
	D = *(*float64)(unsafe.Add(d, uint32(l0)+8))
	if base.F64_ne(base.F64_abs(D), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		z = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	F = 0
	*(*int32)(unsafe.Add(d, _consts[21])) = F
	return math.Float64frombits(uint64(0x7ff0000000000000))
m:
	H = 0
	*(*int32)(unsafe.Add(d, _consts[21])) = H
	z = h
	goto b
c:
	h = y
	goto a
h:
	g = e
	goto i
j:
	a = f
	goto k
l:
	B = base.I64_reinterpret_f64(a)
	C = int64(uint64(B) >> 52)
	if C == 2047 {
		h = a
		goto a
	}
	if !(base.I32_wrap_i64(C)-base.I32_wrap_i64(A) < 65) {
		h = base.F64_add(e, f)
		goto a
	}
	if uint64(B) < 6908521828386340864 {
		goto n
	}
	r = float64(1.90109156629516e-211)
	b = base.F64_mul(g, r)
	c = base.F64_mul(a, r)
	l = float64(5.260135901548374e+210)
d:
	t = base.F64_mul(c, c)
	u = base.F64_mul(b, b)
	v = float64(1.34217729e+08)
	w = base.F64_mul(b, v)
	i = base.F64_add(w, base.F64_sub(b, w))
	n = base.F64_sub(b, i)
	x = base.F64_mul(c, v)
	j = base.F64_add(x, base.F64_sub(c, x))
	o = base.F64_sub(c, j)
	y = base.F64_mul(l, base.F64_sqrt(base.F64_add(t, base.F64_add(u, base.F64_add(base.F64_add(base.F64_mul(n, n), base.F64_add(base.F64_mul(base.F64_add(i, i), n), base.F64_sub(base.F64_mul(i, i), u))), base.F64_add(base.F64_mul(o, o), base.F64_add(base.F64_mul(base.F64_add(j, j), o), base.F64_sub(base.F64_mul(j, j), t))))))))
	goto c
n:
	if 2580562586483294207 < uint64(p) {
		b = g
		c = a
		l = float64(1)
		goto d
	}
	s = float64(5.260135901548374e+210)
	b = base.F64_mul(g, s)
	c = base.F64_mul(a, s)
	l = float64(1.90109156629516e-211)
	goto d
}
func Fn991(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, L, N, O, P, l, p, Q, R, n, S, w, h, x int32
	var q, r, y, e, f, g, b, z, A, c, d, s, B, C, D, E float64
	var i, t, F, j, u, G, k, o float64
	var v, H, I, J int64
	_ = L
	K = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = K
	q = *(*float64)(unsafe.Add(a, uint32(l0+16)))
	r = *(*float64)(unsafe.Add(a, uint32(l0+8)))
	if 18437736874454810623 < uint64(base.I64_reinterpret_f64(r)<<1) {
		goto f
	}
	if uint64(base.I64_reinterpret_f64(q)<<1) <= 18437736874454810623 {
		goto g
	}
f:
	y = math.Float64frombits(uint64(0x7ff0000000000000))
	if base.F64_eq(base.F64_abs(r), y) != 0 {
		o = y
		goto a
	}
	if base.F64_ne(base.F64_abs(q), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		o = math.Float64frombits(uint64(0x7ff8000000000000))
		goto a
	}
	o = math.Float64frombits(uint64(0x7ff0000000000000))
a:
	P = 0
	l = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22])))
	if p == P {
		goto h
	}
	Q = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22]))) = Q
	R = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24])))
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24]))) = R + -1
	h = p
c:
	Fn2197(m, h)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(h+8))) = o
	x = h
i:
	return x
g:
	e = base.F64_abs(r)
	f = base.F64_abs(q)
	L = base.B2i32(uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)))
	if uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)) {
		goto j
	}
	g = f
k:
	v = base.I64_reinterpret_f64(g)
	H = int64(uint64(v) >> 52)
	if H == 2047 {
		G = g
		goto d
	}
	if uint64(base.I64_reinterpret_f64(e)) < uint64(base.I64_reinterpret_f64(f)) {
		goto l
	}
	b = e
m:
	if base.B2i32(v == 0) == 0 {
		goto n
	}
	k = b
b:
	if uint64(base.I64_reinterpret_f64(k)<<1) < 18437736874454810624 {
		o = k
		goto a
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 68
	O = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, O, 16929167)
	a = m.M
	return N
d:
	k = G
	goto b
j:
	g = e
	goto k
l:
	b = f
	goto m
n:
	I = base.I64_reinterpret_f64(b)
	J = int64(uint64(I) >> 52)
	if J == 2047 {
		k = b
		goto b
	}
	if !(base.I32_wrap_i64(J)-base.I32_wrap_i64(H) < 65) {
		k = base.F64_add(e, f)
		goto b
	}
	if uint64(I) < 6908521828386340864 {
		goto o
	}
	z = float64(1.90109156629516e-211)
	c = base.F64_mul(g, z)
	d = base.F64_mul(b, z)
	s = float64(5.260135901548374e+210)
e:
	B = base.F64_mul(d, d)
	C = base.F64_mul(c, c)
	D = float64(1.34217729e+08)
	E = base.F64_mul(c, D)
	i = base.F64_add(E, base.F64_sub(c, E))
	t = base.F64_sub(c, i)
	F = base.F64_mul(d, D)
	j = base.F64_add(F, base.F64_sub(d, F))
	u = base.F64_sub(d, j)
	G = base.F64_mul(s, base.F64_sqrt(base.F64_add(B, base.F64_add(C, base.F64_add(base.F64_add(base.F64_mul(t, t), base.F64_add(base.F64_mul(base.F64_add(i, i), t), base.F64_sub(base.F64_mul(i, i), C))), base.F64_add(base.F64_mul(u, u), base.F64_add(base.F64_mul(base.F64_add(j, j), u), base.F64_sub(base.F64_mul(j, j), B))))))))
	goto d
o:
	if 2580562586483294207 < uint64(v) {
		c = g
		d = b
		s = float64(1)
		goto e
	}
	A = float64(5.260135901548374e+210)
	c = base.F64_mul(g, A)
	d = base.F64_mul(b, A)
	s = float64(1.90109156629516e-211)
	goto e
h:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		S = Fn4137(m)
		a = m.M
		x = S
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20182860
	w = *(*int32)(unsafe.Add(a, _consts[23]))
	if 1073741823 < w {
		h = n
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[23])) = w + 1
	h = n
	goto c
}
func Fn1000(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, e, q, r, f, g, s, c, h, t, u, i, j, v, k int32
	var w, d, l, x, y, n, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e+4)))
		r = *(*int32)(unsafe.Add(a, uint32(q+84)))
		f = r << 3 >> 31 & e
	} else {
		f = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 20217688 {
		j = 12
		v = *(*int32)(unsafe.Add(a, uint32(g+j)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16997009
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16943614
		k = b + 16
		w = m.G0
		d = w - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		l = d + j
		Fn2994(m, l)
		a = m.M
		x = Fn3065(m, l, 16997215, k)
		a = m.M
		if -1 < x {
			y = Fn3011(m, d+12)
			a = m.M
			n = y
		} else {
			Fn2998(m, d+12)
			a = m.M
			n = 0
		}
		m.G0 = d + 48
		o = n
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16997009
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 16943614
		s = m.G0
		c = s - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + 12
		Fn2994(m, h)
		a = m.M
		t = Fn3065(m, h, 16999140, b)
		a = m.M
		if -1 < t {
			u = Fn3011(m, c+12)
			a = m.M
			i = u
		} else {
			Fn2998(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		o = i
	}
	m.G0 = b + 32
	return o
}
func Fn1005(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, e, q, r, f, g, s, c, h, t, u, i, j, v, k int32
	var w, d, l, x, y, n, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e+4)))
		r = *(*int32)(unsafe.Add(a, uint32(q+84)))
		f = r << 3 >> 31 & e
	} else {
		f = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 20217688 {
		j = 12
		v = *(*int32)(unsafe.Add(a, uint32(g+j)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16997009
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16872497
		k = b + 16
		w = m.G0
		d = w - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		l = d + j
		Fn2994(m, l)
		a = m.M
		x = Fn3065(m, l, 16997215, k)
		a = m.M
		if -1 < x {
			y = Fn3011(m, d+12)
			a = m.M
			n = y
		} else {
			Fn2998(m, d+12)
			a = m.M
			n = 0
		}
		m.G0 = d + 48
		o = n
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16997009
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 16872497
		s = m.G0
		c = s - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + 12
		Fn2994(m, h)
		a = m.M
		t = Fn3065(m, h, 16999140, b)
		a = m.M
		if -1 < t {
			u = Fn3011(m, c+12)
			a = m.M
			i = u
		} else {
			Fn2998(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		o = i
	}
	m.G0 = b + 32
	return o
}
func Fn1008(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, e, q, r, f, g, s, c, h, t, u, i, j, v, k int32
	var w, d, l, x, y, n, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e+4)))
		r = *(*int32)(unsafe.Add(a, uint32(q+84)))
		f = r << 3 >> 31 & e
	} else {
		f = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 20217688 {
		j = 12
		v = *(*int32)(unsafe.Add(a, uint32(g+j)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16997009
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16913313
		k = b + 16
		w = m.G0
		d = w - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		l = d + j
		Fn2994(m, l)
		a = m.M
		x = Fn3065(m, l, 16997215, k)
		a = m.M
		if -1 < x {
			y = Fn3011(m, d+12)
			a = m.M
			n = y
		} else {
			Fn2998(m, d+12)
			a = m.M
			n = 0
		}
		m.G0 = d + 48
		o = n
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16997009
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 16913313
		s = m.G0
		c = s - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + 12
		Fn2994(m, h)
		a = m.M
		t = Fn3065(m, h, 16999140, b)
		a = m.M
		if -1 < t {
			u = Fn3011(m, c+12)
			a = m.M
			i = u
		} else {
			Fn2998(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		o = i
	}
	m.G0 = b + 32
	return o
}
func Fn1011(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, b, e, q, r, f, g, s, c, h, t, u, i, j, v, k int32
	var w, d, l, x, y, n, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if e != 0 {
		q = *(*int32)(unsafe.Add(a, uint32(e+4)))
		r = *(*int32)(unsafe.Add(a, uint32(q+84)))
		f = r << 3 >> 31 & e
	} else {
		f = 0
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g != 20217688 {
		j = 12
		v = *(*int32)(unsafe.Add(a, uint32(g+j)))
		*(*int32)(unsafe.Add(a, uint32(b)+28)) = v
		*(*int32)(unsafe.Add(a, uint32(b)+24)) = 16997009
		*(*int32)(unsafe.Add(a, uint32(b)+20)) = f
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = 16867715
		k = b + 16
		w = m.G0
		d = w - 48
		m.G0 = d
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		l = d + j
		Fn2994(m, l)
		a = m.M
		x = Fn3065(m, l, 16997215, k)
		a = m.M
		if -1 < x {
			y = Fn3011(m, d+12)
			a = m.M
			n = y
		} else {
			Fn2998(m, d+12)
			a = m.M
			n = 0
		}
		m.G0 = d + 48
		o = n
	} else {
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16997009
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 16867715
		s = m.G0
		c = s - 48
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
		h = c + 12
		Fn2994(m, h)
		a = m.M
		t = Fn3065(m, h, 16999140, b)
		a = m.M
		if -1 < t {
			u = Fn3011(m, c+12)
			a = m.M
			i = u
		} else {
			Fn2998(m, c+12)
			a = m.M
			i = 0
		}
		m.G0 = c + 48
		o = i
	}
	m.G0 = b + 32
	return o
}
func Fn1078(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, g, n, o, p, h, d, e, i, f, j, k, b int32
	_ = p
	l = m.G0
	c = l - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g == 2 {
		h = l0 + 24
		d = *(*int32)(unsafe.Add(a, uint32(h)))
		e = *(*int32)(unsafe.Add(a, uint32(l1+20)))
		if e == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < i {
			} else {
				*(*int32)(unsafe.Add(a, uint32(e))) = i + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(h))) = e
		f = 20198636
		if d == 0 {
			b = f
		} else {
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < j {
				b = f
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = k
				if k != 0 {
					b = f
				} else {
					Fn2144(m, d)
					a = m.M
					b = f
				}
			}
		}
	} else {
		*(*int32)(unsafe.Add(a, uint32(c))) = g
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = Fn4103(m, o, 16889683, c)
		a = m.M
		b = n
	}
	m.G0 = c + 16
	return b
}
func Fn1082(m *base.Module, l0 int32) {
	a := m.M
	var g, e, h, f, s, i, j, t, u, v, k, w, x, b, l, n int32
	var c, o, p, d, q, r, y, z int32
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		i = s & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
		u = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = u
		v = *(*int32)(unsafe.Add(a, _consts[8]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if c == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = p
			if p != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if d == 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	z = *(*int32)(unsafe.Add(a, uint32(y+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn1085(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var n, e, a, o, d, f, g, c, i, h, j, p, q, k, r, l int32
	n = m.G0
	e = n - 16
	m.G0 = e
	a = *(*int32)(unsafe.Add(b, uint32(l1+8)))
	if l2 == 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(b, uint32(l2+8)))
	f = l1 + 16
	g = o + a
a:
	c = 0
	i = Fn4244(m, f, a, l2, c, 20162164, 1, 2, c, c, e+8)
	b = m.M
	if i == c {
		l = c
		goto c
	}
	h = i
	j = g
d:
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	if j == 1 {
		k = 0
		goto e
	}
	q = *(*int32)(unsafe.Add(b, uint32(h+4)))
	k = q
e:
	r = Fn1086(m, l0, p, k)
	b = m.M
	l = r
c:
	m.G0 = e + 16
	return l
b:
	d = l1 + 16
	if d == 0 {
		f = d
		g = a
		goto a
	}
	if 2 <= uint32(a+-1) {
		f = d
		g = a
		goto a
	}
	h = d
	j = a
	goto d
}
func Fn1127(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, g, e, h, i, o, p, q, j, r, z, s, k, l, A int32
	var B, t, C, D, u, E, n, v, f, d, w, x, b int32
	_ = B
	y = m.G0
	c = y - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	if g == e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto e
	}
	i = g
f:
	if i != e {
		goto g
	}
	l = 1
d:
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16863775
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = Fn4103(m, A, 16976946, c)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	t = Fn12685(m, l1)
	a = m.M
	if -1 < t {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, D, 16900328)
	a = m.M
	n = C
i:
	if n != 0 {
		goto j
	}
	b = -1
	goto a
b:
	l = k
	goto d
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if q < 1 {
		k = p
		goto b
	}
	j = h + 16
	r = q
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == e {
		goto l
	}
	s = r + -1
	if s == 0 {
		k = p
		goto b
	}
	j = j + 4
	r = s
	goto k
m:
	k = base.B2i32(e == 20217688)
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if o != 0 {
		i = o
		goto f
	}
	goto m
l:
	l = 1
	goto d
j:
	v = l0 + 52
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	d = 0
	if f == d {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		b = d
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = d
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = d
	goto a
h:
	u = 0
	E = Fn3050(m, l1, t, 1, u, u)
	a = m.M
	n = E
	goto i
}
func Fn1128(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, g, e, h, i, o, p, q, j, r, z, s, k, l, A int32
	var B, t, C, D, u, E, n, v, f, d, w, x, b int32
	_ = B
	y = m.G0
	c = y - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	if g == e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto e
	}
	i = g
f:
	if i != e {
		goto g
	}
	l = 1
d:
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16863807
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = Fn4103(m, A, 16976946, c)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	t = Fn12685(m, l1)
	a = m.M
	if -1 < t {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, D, 16900328)
	a = m.M
	n = C
i:
	if n != 0 {
		goto j
	}
	b = -1
	goto a
b:
	l = k
	goto d
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if q < 1 {
		k = p
		goto b
	}
	j = h + 16
	r = q
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == e {
		goto l
	}
	s = r + -1
	if s == 0 {
		k = p
		goto b
	}
	j = j + 4
	r = s
	goto k
m:
	k = base.B2i32(e == 20217688)
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if o != 0 {
		i = o
		goto f
	}
	goto m
l:
	l = 1
	goto d
j:
	v = l0 + 52
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	d = 0
	if f == d {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		b = d
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = d
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = d
	goto a
h:
	u = 0
	E = Fn3050(m, l1, t, 1, u, u)
	a = m.M
	n = E
	goto i
}
func Fn1129(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, c, g, e, h, i, o, p, q, j, r, z, s, k, l, A int32
	var B, t, C, D, u, E, n, v, f, d, w, x, b int32
	_ = B
	y = m.G0
	c = y - 16
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, _consts[25]))
	if g == e {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+172)))
	if h != 0 {
		goto e
	}
	i = g
f:
	if i != e {
		goto g
	}
	l = 1
d:
	if l != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16863588
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	A = *(*int32)(unsafe.Add(a, _consts[1]))
	B = Fn4103(m, A, 16976946, c)
	a = m.M
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	t = Fn12685(m, l1)
	a = m.M
	if -1 < t {
		goto h
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, D, 16900328)
	a = m.M
	n = C
i:
	if n != 0 {
		goto j
	}
	b = -1
	goto a
b:
	l = k
	goto d
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if q < 1 {
		k = p
		goto b
	}
	j = h + 16
	r = q
k:
	z = *(*int32)(unsafe.Add(a, uint32(j)))
	if z == e {
		goto l
	}
	s = r + -1
	if s == 0 {
		k = p
		goto b
	}
	j = j + 4
	r = s
	goto k
m:
	k = base.B2i32(e == 20217688)
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(i+128)))
	if o != 0 {
		i = o
		goto f
	}
	goto m
l:
	l = 1
	goto d
j:
	v = l0 + 52
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	d = 0
	if f == d {
		b = d
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < w {
		b = d
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = x
	if x != 0 {
		b = d
		goto a
	}
	Fn2144(m, f)
	a = m.M
	b = d
	goto a
h:
	u = 0
	E = Fn3050(m, l1, t, 1, u, u)
	a = m.M
	n = E
	goto i
}
func Fn1138(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, g, b, d, e int32
	var f int64
	c = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	b = m.T0[g].(func(*base.Module, int32, int32) int32)(m, l0, c)
	a = m.M
	if b == c {
		return c
	}
	f = 0
	*(*int64)(unsafe.Add(a, uint32(b+16))) = f
	d = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	*(*int64)(unsafe.Add(a, uint32(b+24))) = f
	*(*uint8)(unsafe.Add(a, uint32(b+32))) = uint8(d)
	if l1 == d {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = 20309452
		return b
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < e {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
	}
	*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
	return b
}
func Fn1160(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, j, k, c, d, l, e, b, f, g int32
	if l1 == 0 {
		h = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, h, 16949759)
		a = m.M
		return -1
	}
	if l1 == 20198636 {
		d = 0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if j&64 != 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, k, 16879273)
	a = m.M
	return -1
b:
	l = 1
	*(*uint8)(unsafe.Add(a, uint32(l0+32))) = uint8(l)
	e = l0 + 28
	b = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = d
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
	Fn2144(m, b)
	a = m.M
a:
	return 0
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < c {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c + 1
d:
	d = l1
	goto b
}
func Fn1171(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, o, c, p, q, r, d, s, t, u, e, v, w int32
	var x, f, y, z, A, g, B, C, D, h, E, F, G, i, H, I int32
	var J, j, K, L int32
	k = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	o = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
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
	r = l0 + 44
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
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
	u = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = w
			if w != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	x = l0 + 12
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = z
			if z != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	A = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = C
			if C != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	D = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = F
			if F != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	G = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = I
			if I != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	J = l0 + 24
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = L
			if L != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1210(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, l, n, o, c, p, q, r, d, s, t, u, e, v, w int32
	var x, f, y, z, A, g, B, C, D, h, E, F, G, i, H, I int32
	var J, j, K, L int32
	k = l0 + 36
	b = *(*int32)(unsafe.Add(a, uint32(k)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(k))) = 0
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < l {
		} else {
			n = l + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = n
			if n != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
	}
	o = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(o))) = 0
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
	r = l0 + 52
	d = *(*int32)(unsafe.Add(a, uint32(r)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(r))) = 0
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
	u = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(u))) = 0
		v = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < v {
		} else {
			w = v + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = w
			if w != 0 {
			} else {
				Fn2144(m, e)
				a = m.M
			}
		}
	}
	x = l0 + 12
	f = *(*int32)(unsafe.Add(a, uint32(x)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(x))) = 0
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < y {
		} else {
			z = y + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = z
			if z != 0 {
			} else {
				Fn2144(m, f)
				a = m.M
			}
		}
	}
	A = l0 + 16
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = 0
		B = *(*int32)(unsafe.Add(a, uint32(g)))
		if 1073741823 < B {
		} else {
			C = B + -1
			*(*int32)(unsafe.Add(a, uint32(g))) = C
			if C != 0 {
			} else {
				Fn2144(m, g)
				a = m.M
			}
		}
	}
	D = l0 + 20
	h = *(*int32)(unsafe.Add(a, uint32(D)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(D))) = 0
		E = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < E {
		} else {
			F = E + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = F
			if F != 0 {
			} else {
				Fn2144(m, h)
				a = m.M
			}
		}
	}
	G = l0 + 28
	i = *(*int32)(unsafe.Add(a, uint32(G)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(G))) = 0
		H = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < H {
		} else {
			I = H + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = I
			if I != 0 {
			} else {
				Fn2144(m, i)
				a = m.M
			}
		}
	}
	J = l0 + 24
	j = *(*int32)(unsafe.Add(a, uint32(J)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(J))) = 0
		K = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < K {
		} else {
			L = K + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = L
			if L != 0 {
			} else {
				Fn2144(m, j)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1252(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, f, g, c, o, h, i, j, k, l, n, b int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	c = l0 + 36
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+35))))
	if o == 5 {
		goto e
	}
	h = Fn4186(m, c, l1, l2)
	a = m.M
	if h == 0 {
		goto b
	}
	b = h
a:
	return b
b:
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	b = 0
	goto a
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if i == 1 {
		goto b
	}
	j = 3
	if i&j == j {
		goto b
	}
	k = Fn4194(m, c, l1, l2)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	goto b
	goto b
}
func Fn1266(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, h, e, C, D, E, F, i, G, H, I, J, j, k, f, K int32
	var L, l, N, n, O, o, b, p, P, Q, q, R, r, S, T, U int32
	var s, g, c, t, u, v, w, V, x, W, y, z, A, d int32
	B = m.G0
	h = 16
	e = B - h
	m.G0 = e
	C = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	switch C {
	case 0:
		goto c
	default:
	case 2:
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = l1
	f = D
e:
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(f+34))) = uint8(K)
	L = Fn1254(m, f, k, e+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if L != 0 {
		n = l
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Fn1268(m, N, l)
	a = m.M
	n = 0
f:
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	o = Fn1269(m, O, n)
	a = m.M
	if o != 0 {
		b = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 2
	b = 0
b:
	m.G0 = e + 16
	*(*int32)(unsafe.Add(a, uint32(l2))) = b
	if b == 0 {
		goto g
	}
	return 1
c:
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(i+34))))
	if G == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 2
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4116(m, I, 16903832)
	a = m.M
	b = H
	goto b
d:
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4116(m, F, 17039950)
	a = m.M
	b = E
	goto b
h:
	if l1 == 0 {
		goto i
	}
	if l1 != 20198636 {
		j = l1
		goto j
	}
i:
	J = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = J
j:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = 1
	k = j
	f = i
	goto e
g:
	p = 0
	P = *(*int32)(unsafe.Add(a, _consts[11]))
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(Q+88)))
	if q == p {
		r = p
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(q+4)))
	r = R
k:
	S = Fn4118(m, r, P)
	a = m.M
	if S == 0 {
		goto l
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[4]))
	s = U + 88
	g = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = T
	c = *(*int32)(unsafe.Add(a, uint32(g+36)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
m:
	u = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < u {
		d = c
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = v
	if v != 0 {
		d = c
		goto a
	}
	Fn2144(m, g)
	a = m.M
	d = c
a:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
	return 0
l:
	w = 0
	V = *(*int32)(unsafe.Add(a, _consts[4]))
	x = *(*int32)(unsafe.Add(a, uint32(V+88)))
	if x == w {
		y = w
		goto n
	}
	W = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = W
n:
	if y != 0 {
		return -1
	}
	z = 20198636
	A = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < A {
		d = z
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = A + 1
	d = z
	goto a
}
func Fn1441(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, e, v, w, x, y, z, A, B, C, i, D, b, j, E, F int32
	var k, l, G, n, o, H, f, g, I, c, p, J, K, q, r, L int32
	var s, t, N, h, d int32
	_ = y
	u = m.G0
	e = u - 16
	m.G0 = e
	if l1 != 0 {
		z = *(*int32)(unsafe.Add(a, uint32(l1+4)))
		if z == 20150792 {
			if l1 != 20150616 {
				g = 0
				*(*uint8)(unsafe.Add(a, uint32(l0+25))) = uint8(g)
				I = m.G0
				c = I - 16
				m.G0 = c
				p = 12
				J = *(*int32)(unsafe.Add(a, uint32(l0+p)))
				K = *(*int32)(unsafe.Add(a, uint32(J)))
				q = *(*int32)(unsafe.Add(a, _consts[8]))
				Fn4803(m, q)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
				r = K & -2
				L = Fn4513(m, r, 7, c+p)
				a = m.M
				if g <= L {
					s = *(*int32)(unsafe.Add(a, uint32(c)+12))
					if s&64 != 0 {
						t = s & -65
						*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
						N = Fn4512(m, r, 7, t)
						a = m.M
						h = N
					} else {
						h = 0
					}
				} else {
					h = -1
				}
				Fn4804(m, q)
				a = m.M
				m.G0 = c + 16
				d = h
			} else {
				B = 1
				*(*uint8)(unsafe.Add(a, uint32(l0+25))) = uint8(B)
				C = *(*int32)(unsafe.Add(a, uint32(l0+16)))
				if C != 0 {
					i = 0
					D = m.G0
					b = D - 16
					m.G0 = b
					j = 12
					E = *(*int32)(unsafe.Add(a, uint32(l0+j)))
					F = *(*int32)(unsafe.Add(a, uint32(E)))
					k = *(*int32)(unsafe.Add(a, _consts[8]))
					Fn4803(m, k)
					a = m.M
					*(*int32)(unsafe.Add(a, uint32(b)+12)) = i
					l = F & -2
					G = Fn4513(m, l, 7, b+j)
					a = m.M
					if i <= G {
						n = *(*int32)(unsafe.Add(a, uint32(b)+12))
						if n&64 == 0 {
							o = n | 64
							*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
							H = Fn4512(m, l, 7, o)
							a = m.M
							f = H
						} else {
							f = 0
						}
					} else {
						f = -1
					}
					Fn4804(m, k)
					a = m.M
					m.G0 = b + 16
					d = f
				} else {
					d = 0
				}
			}
		} else {
			A = *(*int32)(unsafe.Add(a, _consts[1]))
			Fn4116(m, A, 16892664)
			a = m.M
			d = -1
		}
	} else {
		v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		w = *(*int32)(unsafe.Add(a, uint32(v+12)))
		*(*int32)(unsafe.Add(a, uint32(e))) = w
		x = *(*int32)(unsafe.Add(a, _consts[28]))
		y = Fn4103(m, x, 16949176, e)
		a = m.M
		d = -1
	}
	m.G0 = e + 16
	return d
}
func Fn1475(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, b, Z, w, x, y, z, k, A, aa, B, ab, d, C, D, E int32
	var F, e, ac, c, G, ad, H, l, n, I, J, f, o, K, ae, L int32
	var p, q, N, O, g, P, af, Q, r, s, R, S, h, T, ag, U int32
	var t, u, V, W, i, j, X, Y int32
	v = 0
	b = Fn2624(m, 20185492, v)
	a = m.M
	if b == v {
		goto h
	}
	Z = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if Z&64 == 0 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	k = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = k
	A = b + -4
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | aa&3
	B = w + 3824
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = ab + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = k
h:
	if b == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if d != l0 {
		goto i
	}
	return b
a:
	return 0
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
j:
	D = b + 8
	*(*int32)(unsafe.Add(a, uint32(D))) = l0
	if d == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	if F != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	e = *(*int32)(unsafe.Add(a, uint32(D)))
	ac = m.G0
	c = ac - 16
	m.G0 = c
	G = 20279936
	ad = Fn2158(m, e, G, c+12)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if H == 0 {
		f = ad
		goto c
	}
	l = Fn2171(m, b, G, H)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < I {
		f = l
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = J
	if J != 0 {
		f = l
		goto c
	}
	Fn2144(m, n)
	a = m.M
	f = l
c:
	o = -1
	if f < 0 {
		j = o
		goto d
	}
	K = 20280032
	ae = Fn2158(m, e, K, c+12)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if L == 0 {
		g = ae
		goto e
	}
	p = Fn2171(m, b, K, L)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	N = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < N {
		g = p
		goto e
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = O
	if O != 0 {
		g = p
		goto e
	}
	Fn2144(m, q)
	a = m.M
	g = p
e:
	if g < 0 {
		j = o
		goto d
	}
	P = 20280564
	af = Fn2158(m, e, P, c+12)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Q == 0 {
		h = af
		goto f
	}
	r = Fn2171(m, b, P, Q)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < R {
		h = r
		goto f
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = S
	if S != 0 {
		h = r
		goto f
	}
	Fn2144(m, s)
	a = m.M
	h = r
f:
	if h < 0 {
		j = o
		goto d
	}
	T = 20278032
	ag = Fn2158(m, e, T, c+12)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 0 {
		i = ag
		goto g
	}
	t = Fn2171(m, b, T, U)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < V {
		i = t
		goto g
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = W
	if W != 0 {
		i = t
		goto g
	}
	Fn2144(m, u)
	a = m.M
	i = t
g:
	j = i >> 31
d:
	m.G0 = c + 16
	if !(j <= -1) {
		return b
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < X {
		goto a
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = Y
	if Y != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn1522(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, e, u, v, f, g, w, h, x, y, i, z, j, A, d, B int32
	var C, k, D, l, E, n, F, o, c, p, q, r, s, t int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e != 2147483647 {
		goto d
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, v, 16928892)
	a = m.M
	return u
c:
	return t
a:
	t = 0
	goto c
d:
	f = Fn506(m, b, e)
	a = m.M
	if f != 0 {
		g = l0 + 8
		w = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = w + 1
		return f
	}
	h = 0
	x = *(*int32)(unsafe.Add(a, _consts[30]))
	y = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(y+88)))
	if i == h {
		j = h
		goto e
	}
	z = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = z
e:
	A = Fn4118(m, j, x)
	a = m.M
	if A != 0 {
		goto f
	}
	d = 0
	B = *(*int32)(unsafe.Add(a, _consts[11]))
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	k = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if k == d {
		l = d
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(k+4)))
	l = D
g:
	E = Fn4118(m, l, B)
	a = m.M
	if E == 0 {
		t = d
		goto c
	}
f:
	n = 0
	F = *(*int32)(unsafe.Add(a, _consts[4]))
	o = F + 88
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = n
	if c == n {
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < p {
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	if q != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn1584(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, r, s, g, b, t, u, v, h, d, i, e, j, f, k int32
	var c, l, n, o int32
	_, _ = r, v
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if q&2 != 0 {
		h = l0 + 12
		d = *(*int32)(unsafe.Add(a, uint32(h)))
		if d != 0 {
			*(*int64)(unsafe.Add(a, uint32(h))) = 0
			i = l0 + 8
			e = *(*int32)(unsafe.Add(a, uint32(i)))
			j = 0
			*(*int32)(unsafe.Add(a, uint32(i))) = j
			if e+-1 < j {
			} else {
				f = e<<2 + d + -4
				k = e
				for {
					c = *(*int32)(unsafe.Add(a, uint32(f)))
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
					o = k + -1
					if 0 < o {
						f = f + -4
						k = o
						continue
					}
					break
					break
				}
			}
			Fn2365(m, d)
			a = m.M
			return 0
		}
		return 0
	}
	r = 0
	s = m.G0
	g = 16
	b = s - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16960581
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 1574
	t = *(*int32)(unsafe.Add(a, _consts[4]))
	u = *(*int32)(unsafe.Add(a, _consts[7]))
	v = Fn4108(m, t, u, 16879944, b)
	a = m.M
	m.G0 = b + g
	return -1
}
func Fn1735(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, i, d, s, j, k, l, b, t, u, v, w, f, g, x, y int32
	var n, e, z, o, h, c, p, q int32
	_, _ = v, z
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 20189268 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto e
	}
	return l0
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(d) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = d & 3
	k = s * (1 - j)
	if uint32(k+-1025) < 4294966266 {
		l = j
		goto a
	}
	return k<<4 + 20252432
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	return l0
a:
	b = int32(uint32(d) >> 3)
	if b < 536870909 {
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, u, 16870112)
	a = m.M
	c = t
b:
	if c != 0 {
		goto h
	}
	return 0
f:
	l = d & 3
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l | d&-8
	p = b << 2
	if p == 0 {
		goto i
	}
	q = 12
	base.MemoryCopy(m, c+q, l0+q, p)
i:
	return c
g:
	v = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto c
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	if g == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = y + -1
	Fn2197(m, g)
	a = m.M
	h = g
j:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b<<3 | base.B2i32(b == 0)
	c = h
	goto b
c:
	if 1 < uint32(b) {
		goto k
	}
	n = 1
l:
	e = Fn2372(m, n<<2+12)
	a = m.M
	if e == 0 {
		z = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = o + 1
m:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto j
k:
	n = b
	goto l
}
func Fn1761(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, i, d, s, j, k, l, b, t, u, v, w, f, g, x, y int32
	var n, e, z, o, h, c, p, q int32
	_, _ = v, z
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 20189268 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto e
	}
	return l0
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(d) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = d & 3
	k = s * (1 - j)
	if uint32(k+-1025) < 4294966266 {
		l = j
		goto a
	}
	return k<<4 + 20252432
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	return l0
a:
	b = int32(uint32(d) >> 3)
	if b < 536870909 {
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, u, 16870112)
	a = m.M
	c = t
b:
	if c != 0 {
		goto h
	}
	return 0
f:
	l = d & 3
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l | d&-8
	p = b << 2
	if p == 0 {
		goto i
	}
	q = 12
	base.MemoryCopy(m, c+q, l0+q, p)
i:
	return c
g:
	v = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto c
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	if g == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = y + -1
	Fn2197(m, g)
	a = m.M
	h = g
j:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b<<3 | base.B2i32(b == 0)
	c = h
	goto b
c:
	if 1 < uint32(b) {
		goto k
	}
	n = 1
l:
	e = Fn2372(m, n<<2+12)
	a = m.M
	if e == 0 {
		z = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = o + 1
m:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto j
k:
	n = b
	goto l
}
func Fn1768(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, e, f, y, p, q, r, c, z, A, B, C, h, i, D, E int32
	var s, g, F, t, n, d, u, v, j, w, o, G, b, k, H, I int32
	var J, l int32
	_, _ = B, F
	x = m.G0
	e = x - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(f) {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = f & 3
	q = y * (1 - p)
	if uint32(q+-1025) < 4294966266 {
		r = p
		goto c
	}
	j = q<<4 + 20252432
a:
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	w = 17037769
	o = 0
	G = m.G0
	b = G - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	k = Fn4648(m, w, o)
	a = m.M
	if k < o {
		l = o
		goto b
	}
	if k != 0 {
		goto g
	}
	l = 20198636
b:
	m.G0 = b + 16
	m.G0 = e + 16
	return l
c:
	c = int32(uint32(f) >> 3)
	if c < 536870909 {
		goto h
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, A, 16870112)
	a = m.M
	d = z
d:
	if d != 0 {
		goto i
	}
	j = 0
	goto a
f:
	r = f & 3
	goto c
i:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = r | f&-8
	u = c << 2
	if u == 0 {
		j = d
		goto a
	}
	v = 12
	base.MemoryCopy(m, d+v, l0+v, u)
	j = d
	goto a
h:
	B = base.B2i32(1 < uint32(c))
	if 1 < uint32(c) {
		goto e
	}
	C = 0
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32])))
	if i == C {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[32]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[33]))) = E + -1
	Fn2197(m, i)
	a = m.M
	n = i
j:
	*(*int32)(unsafe.Add(a, uint32(n+8))) = c<<3 | base.B2i32(c == 0)
	d = n
	goto d
e:
	if 1 < uint32(c) {
		goto k
	}
	s = 1
l:
	g = Fn2372(m, s<<2+12)
	a = m.M
	if g == 0 {
		F = Fn4137(m)
		a = m.M
		d = 0
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	t = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < t {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = t + 1
m:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto j
k:
	s = c
	goto l
g:
	H = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	if k == 1 {
		I = Fn4649(m, b+8, b+4)
		a = m.M
		l = I
		goto b
	}
	J = Fn4650(m, b+8, b+4, 0, k)
	a = m.M
	l = J
	goto b
}
func Fn1772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var r, i, d, s, j, k, l, b, t, u, v, w, f, g, x, y int32
	var n, e, z, o, h, c, p, q int32
	_, _ = v, z
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if r != 20189268 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i <= 1073741823 {
		goto e
	}
	return l0
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(d) {
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = d & 3
	k = s * (1 - j)
	if uint32(k+-1025) < 4294966266 {
		l = j
		goto a
	}
	return k<<4 + 20252432
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i + 1
	return l0
a:
	b = int32(uint32(d) >> 3)
	if b < 536870909 {
		goto g
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, u, 16870112)
	a = m.M
	c = t
b:
	if c != 0 {
		goto h
	}
	return 0
f:
	l = d & 3
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = l | d&-8
	p = b << 2
	if p == 0 {
		goto i
	}
	q = 12
	base.MemoryCopy(m, c+q, l0+q, p)
i:
	return c
g:
	v = base.B2i32(1 < uint32(b))
	if 1 < uint32(b) {
		goto c
	}
	w = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32])))
	if g == w {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[32]))) = x
	y = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[33]))) = y + -1
	Fn2197(m, g)
	a = m.M
	h = g
j:
	*(*int32)(unsafe.Add(a, uint32(h+8))) = b<<3 | base.B2i32(b == 0)
	c = h
	goto b
c:
	if 1 < uint32(b) {
		goto k
	}
	n = 1
l:
	e = Fn2372(m, n<<2+12)
	a = m.M
	if e == 0 {
		z = Fn4137(m)
		a = m.M
		c = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	o = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < o {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = o + 1
m:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	h = e
	goto j
k:
	n = b
	goto l
}
func Fn1902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, s, f, g, t, h, u, i, j, v, k, c, l, n, o, p int32
	var q, b, r, d int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(e+16)))
	f = l0 + s
	g = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	if g == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+444)))
	h = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if h != -1 {
		o = h
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[34]))
	i = m.T0[u].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	if i != -1 {
		o = i
		goto c
	}
	j = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	k = v + 88
	c = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = j
	if c == j {
		goto a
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
	Fn2144(m, c)
	a = m.M
a:
	q = -3
e:
	b = *(*int32)(unsafe.Add(a, uint32(f+q<<2+4)))
	if b != 0 {
		goto f
	}
	d = 0
b:
	*(*int32)(unsafe.Add(a, uint32(l2))) = d
d:
	return base.B2i32(g != 0)
c:
	p = Fn1778(m, t, l1, o)
	a = m.M
	if p != -1 {
		q = p
		goto e
	}
	d = 0
	goto b
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		d = b
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = r + 1
	d = b
	goto b
}
func Fn1903(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, c, u, j, v, k, w, e, x, l, f, n, y, o, g, d int32
	var z, A, p, q, r, s, h, t, B, b int32
	i = 1
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(c+144)))
	if u == 0 {
		b = i
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if j&4 == 0 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+16)))
	k = l0 + v
	w = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	if w == 0 {
		goto d
	}
	e = 1
	x = *(*int32)(unsafe.Add(a, uint32(c+444)))
	l = *(*int32)(unsafe.Add(a, uint32(x+16)))
	if l < e {
		b = e
		goto a
	}
	f = k + 4
	n = l
e:
	y = *(*int32)(unsafe.Add(a, uint32(f)))
	if y != 0 {
		goto f
	}
	o = n + -1
	if o == 0 {
		b = e
		goto a
	}
	f = f + 4
	n = o
	goto e
a:
	return b
b:
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t == 0 {
		b = i
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(t+8)))
	b = base.B2i32(B == 0)
	goto a
c:
	if j&16 == 0 {
		goto g
	}
	h = l0 + -12
	goto b
d:
	h = l0 + -12
	goto b
f:
	return 0
g:
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(g+144)))
	if d != 0 {
		goto h
	}
	s = 0
i:
	h = s
	goto b
h:
	if -1 < d {
		r = d
		goto j
	}
	z = *(*int32)(unsafe.Add(a, uint32(g+16)))
	A = *(*int32)(unsafe.Add(a, uint32(g+20)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	q = p >> 31
	r = (z+A*(p^q-q)+3)&-4 + d
j:
	s = l0 + r
	goto i
}
func Fn1911(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, d, n, o, e, c int32
	var p int64
	_ = o
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&32 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, i, 16782744)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	if uint32(l0) <= 7 {
		goto c
	}
	d = 16958475
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = Fn4103(m, n, d, b)
	a = m.M
	c = -1
	goto a
e:
	e = l1 + 16
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = p | int64(1)<<(uint(base.I64_extend_i32_u(l0))%64)
	c = j
	goto a
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k+l0<<2)+uint32(_consts[35])))
	if l != 0 {
		goto e
	}
	d = 16958445
	goto d
}
func Fn1912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, b, g, h, i, j, k, l, d, n, o, e, c int32
	var p int64
	_ = o
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if h&32 != 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, i, 16782744)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	if uint32(l0) <= 7 {
		goto c
	}
	d = 16958475
d:
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	n = *(*int32)(unsafe.Add(a, _consts[2]))
	o = Fn4103(m, n, d, b)
	a = m.M
	c = -1
	goto a
e:
	e = l1 + 16
	p = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = p & base.I64_rotl(int64(-2), base.I64_extend_i32_u(l0))
	c = j
	goto a
c:
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k+l0<<2)+uint32(_consts[35])))
	if l != 0 {
		goto e
	}
	d = 16958445
	goto d
}
func Fn2080(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var d, e, r, f, g, s, t, u, h, v, I, w, i, j, k, x int32
	var l, n, y, z, A, o, B, J, C, p, q, D, K, L, E, N int32
	var F, O, P, Q, G, b, H, c int32
	d = 20199428
	if uint32(l2+-4) < 4294967294 {
		c = d
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20197256 {
		goto f
	}
	r = 20197256
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto g
	}
	g = e
h:
	if g != r {
		goto i
	}
	j = 1
d:
	if j == 0 {
		c = d
		goto a
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20197256 {
		goto j
	}
	x = 20197256
	l = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if l != 0 {
		goto k
	}
	n = k
l:
	if n != x {
		goto m
	}
	q = 1
e:
	if q == 0 {
		c = d
		goto a
	}
j:
	D = 12
	K = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	L = *(*int32)(unsafe.Add(a, uint32(l1+D)))
	if K != L {
		G = 0
		goto n
	}
	E = 8
	N = *(*int32)(unsafe.Add(a, uint32(l0+E)))
	F = 4
	O = *(*int32)(unsafe.Add(a, uint32(N+F)))
	P = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	Q = *(*int32)(unsafe.Add(a, uint32(P+F)))
	G = base.B2i32(O == Q)
n:
	if base.B2i32(l2 == 2)^G != 0 {
		goto o
	}
	b = 20150616
p:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = H + 1
	c = b
a:
	return c
b:
	j = i
	goto d
g:
	t = 0
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if u < 1 {
		i = t
		goto b
	}
	h = f + 16
	v = u
q:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if I == r {
		goto r
	}
	w = v + -1
	if w == 0 {
		i = t
		goto b
	}
	h = h + 4
	v = w
	goto q
s:
	i = 0
	goto b
i:
	s = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if s != 0 {
		g = s
		goto h
	}
	goto s
r:
	j = 1
	goto d
c:
	q = p
	goto e
k:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if A < 1 {
		p = z
		goto c
	}
	o = l + 16
	B = A
t:
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if J == x {
		goto u
	}
	C = B + -1
	if C == 0 {
		p = z
		goto c
	}
	o = o + 4
	B = C
	goto t
v:
	p = 0
	goto c
m:
	y = *(*int32)(unsafe.Add(a, uint32(n+128)))
	if y != 0 {
		n = y
		goto l
	}
	goto v
u:
	q = 1
	goto e
o:
	b = 20150632
	goto p
}
func Fn2170(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var A, c, j, B, k, f, C, D, e, l, n, o, b, E, i, p int32
	var g, q, r, s, t, F, u, G, v, H, I, h, w, J, K, L int32
	var x, d, N, y, z int32
	if l2 != 0 {
		goto b
	}
	A = 0
	c = *(*int32)(unsafe.Add(a, _consts[4]))
	j = *(*int32)(unsafe.Add(a, uint32(c+88)))
	if j == A {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if B == 0 {
		goto b
	}
	k = c + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	e = Fn3052(m, 16797587)
	a = m.M
	if e == C {
		goto c
	}
	Fn4107(m, c, D, e)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	if f == 0 {
		goto a
	}
	o = c + 88
	b = *(*int32)(unsafe.Add(a, uint32(o)))
	if b != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = f
d:
	return -1
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(F+36)))
	if u == 0 {
		goto g
	}
	G = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	return G
a:
	goto d
f:
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if E == 0 {
		goto h
	}
	i = c + 88
	p = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	Fn1104(m, b, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = b
	if g == p {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto a
	}
	Fn2144(m, g)
	a = m.M
	goto d
h:
	*(*int32)(unsafe.Add(a, uint32(c+88))) = f
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
g:
	v = Fn12685(m, l1)
	a = m.M
	if -1 < v {
		goto i
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, I, 16900328)
	a = m.M
	d = H
j:
	if d == 0 {
		return -1
	}
	N = Fn2171(m, l0, d, l2)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < y {
		goto e
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = z
	if z != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	return N
i:
	h = 0
	w = Fn3050(m, l1, v, 1, h, h)
	a = m.M
	if w == h {
		x = h
		goto k
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = Fn3053(m, K, w, J)
	a = m.M
	x = L
k:
	d = x
	goto j
}
func Fn2252(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var cb, x, cc, cd, ce, a0, cf, aa, cg, l, c, ch, a1, B, n, b int32
	var ab, a2, au, av, ac, a3, a4, ad, p, C, a5, ae, aw, a6, af, ag int32
	var k, a7, ax, ah, D, a8, a9, ba, t, i, E, bb, bc, ay, bd, be int32
	var F, ai, y, z, az, aA, bf, aj, bg, bh, bi, bj, bk, bl, bm, ci int32
	var cj, bn, ck, bo, bp, bq, ak, f, q, br, bs, bt, r, s, G, H int32
	var aB, bu, bv, I, bw, A, bx, J, aC, cl, aD, aE, aF, by, K, u int32
	var cm, L, cn, N, bz, co, O, cp, aG, bA, bB, bC, v, al, cq, bD int32
	var aH, aI, P, aJ, cr, Q, bE, R, bF, S, aK, cs, aL, aM, aN, bG int32
	var T, w, ct, U, cu, V, bH, cv, W, cw, aO, bI, aP, bJ, bK, bL int32
	var bM, cx, d, g, e, h, j, X, aQ, bN, bO, bP, bQ, aR, am, bR int32
	var bS, bT, bU, an, ao, bV, ap, cy, bW, cz, bX, cA, cB, aS, aT, aU int32
	var aV, bY, cC, aW, bZ, aX, b0, b1, aq, o, cD, cE, b2, cF, cG, b3 int32
	var b4, aY, cH int32
	var cI, cJ, Y, b5, b6, ar, as, b7, b8, cK, cL, Z, b9, at, aZ, ca int64
	_ = cG
	cb = m.G0
	x = cb - 528
	m.G0 = x
	cc = *(*int32)(unsafe.Add(a, _consts[36]))
	if cc != 0 {
		goto p
	}
	Fn2216(m, 20205384)
	a = m.M
p:
	cd = 0
	ce = *(*int32)(unsafe.Add(a, _consts[37]))
	if ce == cd {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = l1
	if l0 == 0 {
		goto d
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if a0 != 0 {
		goto q
	}
	cf = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(cf)
q:
	if a0^1 == 0 {
		goto d
	}
	aa = x + 16
	cg = m.G0
	l = cg - 160
	m.G0 = l
	if aa == 0 {
		goto g
	}
	if l0 == 0 {
		goto g
	}
	c = x + 526
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ch)
	if uint32(c) <= uint32(aa) {
		o = aa
		goto b
	}
	a1 = l + -1
	B = l0
	n = l1
	b = aa
r:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ab == 0 {
		o = b
		goto b
	}
	a2 = B + 1
	au = ab & 255
	if au == 37 {
		goto s
	}
	if uint32((ab+-32)&255) < 95 {
		goto t
	}
	if 13 < uint32(au) {
		av = b
		goto h
	}
	if int32(1)<<(uint(au)%32)&9728 == 0 {
		av = b
		goto h
	}
t:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(ab)
	av = b + 1
h:
	b0 = a2
	b1 = n
	aq = av
u:
	if uint32(aq) < uint32(c) {
		B = b0
		n = b1
		b = aq
		goto r
	}
	o = aq
b:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(cD)
g:
	m.G0 = l + 160
	cE = 0
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(cE)
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if b2 != 0 {
		goto v
	}
	cF = 1
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(cF)
v:
	if b2^1 == 0 {
		goto d
	}
	cG = 0
	b3 = *(*int32)(unsafe.Add(a, _consts[39]))
	b4 = *(*int32)(unsafe.Add(a, _consts[40]))
	if b4 != 0 {
		goto w
	}
	aY = 989
x:
	m.T0[aY].(func(*base.Module, int32, int32))(m, 17053015, b3)
	a = m.M
	m.T0[aY].(func(*base.Module, int32, int32))(m, x+16, b3)
	a = m.M
	cH = 0
	*(*uint8)(unsafe.Add(a, _consts[38])) = uint8(cH)
d:
	m.G0 = x + 528
	return
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ac == 0 {
		o = b
		goto b
	}
	a3 = B + 2
	switch ac + -32 {
	case 0, 11:
		goto y
	default:
		ad = a3
		p = 0
		C = ac
	}
z:
	if C == 45 {
		goto A
	}
	ae = ad
	aw = C
B:
	if aw != 48 {
		af = ae
		ag = aw
		k = 32
		goto C
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if a6 == 0 {
		o = b
		goto b
	}
	af = ae + 1
	ag = a6
	k = 48
C:
	if uint32((ag+-49)&255) <= 8 {
		goto D
	}
	t = af
	i = 0
	E = ag
E:
	bb = E + -76
	switch (bb<<7 | int32(uint32(bb&254)>>1)) & 255 {
	case 0, 20, 23:
		goto F
	default:
		F = 100
		ai = t
		y = E
	case 16:
		goto G
	}
e:
	z = y & 255
	if z != 115 {
		goto H
	}
	az = n + 4
	aA = *(*int32)(unsafe.Add(a, uint32(n)))
	if aA != 0 {
		goto I
	}
	d = b
	g = i
	e = b
	h = k
	j = az
a:
	X = d - e
	if uint32(X) < uint32(g) {
		goto J
	}
	aX = d
i:
	b0 = ai
	b1 = j
	aq = aX
	goto u
y:
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if a4 == 0 {
		o = b
		goto b
	}
	ad = B + 3
	p = ac
	C = a4
	goto z
A:
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if a5 == 0 {
		o = b
		goto b
	}
	ae = ad + 1
	aw = a5
	goto B
D:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	if a7 == 0 {
		o = b
		goto b
	}
	ax = a7
	ah = af + 1
	D = (ag + -48) & 255
K:
	a8 = (ax + -48) & 255
	if !(uint32(a8) <= 9) {
		t = ah
		i = D
		E = ax
		goto E
	}
	if uint32(D) < 4194303 {
		goto L
	}
	a9 = D
M:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	if ba != 0 {
		ax = ba
		ah = ah + 1
		D = a9
		goto K
	}
	o = b
	goto b
L:
	a9 = D*10 + a8
	goto M
G:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ay == 0 {
		o = b
		goto b
	}
	bd = t + 1
	if ay == 108 {
		goto N
	}
	F = E
	ai = bd
	y = ay
	goto e
F:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bc == 0 {
		o = b
		goto b
	}
	F = E
	ai = t + 1
	y = bc
	goto e
N:
	be = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if be == 0 {
		o = b
		goto b
	}
	F = 76
	ai = t + 2
	y = be
	goto e
H:
	switch z + -100 {
	case 0, 5:
		goto O
	default:
	case 12:
		goto P
	case 17, 20:
		goto Q
	}
	if uint32((y+-32)&255) <= 94 {
		goto R
	}
	aH = b
j:
	d = aH
	g = i
	e = b
	h = k
	j = n
	goto a
I:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if bf == 0 {
		d = b
		g = i
		e = b
		h = k
		j = az
		goto a
	}
	aj = 0
	bg = bf
S:
	bh = b + aj
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(bg)
	bi = 1
	bj = aj + bi
	if uint32(c) <= uint32(bh+bi) {
		goto T
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(aA+1+aj))))
	if bk&255 != 0 {
		aj = bj
		bg = bk
		goto S
	}
T:
	d = b + bj
	g = i
	e = b
	h = k
	j = az
	goto a
k:
	cx = 48
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(cx)
	d = aP + 1
	g = bJ
	e = bK
	h = bL
	j = bM
	goto a
l:
	P = 0
	aJ = 1
	at = b9
U:
	aZ = 10
	ca = base.I64_div_u_s(at, aZ)
	cr = base.I32_wrap_i64(at-ca*aZ) | 48
	*(*uint8)(unsafe.Add(a, uint32(l+P))) = uint8(cr)
	Q = P + 1
	if uint64(at) < uint64(aZ) {
		goto V
	}
	if uint32(P) < 159 {
		P = Q
		aJ = aJ + 1
		at = ca
		goto U
	}
V:
	bE = P + 0
	if 158 < uint32(bE) {
		d = b
		g = i
		e = b
		h = k
		j = v
		goto a
	}
	if aI == 0 {
		R = b
		goto W
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(aI)
	R = b + 1
W:
	if uint32(c) <= uint32(R) {
		d = R
		g = i
		e = b
		h = k
		j = v
		goto a
	}
	if Q&3 == 0 {
		aN = R
		bG = Q
		goto X
	}
	bF = 0
	S = R
	aK = bF
Y:
	if uint32(c) <= uint32(S) {
		aL = S
		goto Z
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(a1+Q+aK))))
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(cs)
	aL = S + 1
Z:
	aM = aK + -1
	if bF-aJ&3 != aM {
		S = aL
		aK = aM
		goto Y
	}
	aN = aL
	bG = Q + aM
X:
	if uint32(bE) < 3 {
		d = aN
		g = i
		e = b
		h = k
		j = v
		goto a
	}
	T = aN
	w = bG + -4
aa:
	if uint32(c) <= uint32(T) {
		U = T
		goto ab
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l+w+3))))
	*(*uint8)(unsafe.Add(a, uint32(T))) = uint8(ct)
	U = T + 1
ab:
	if uint32(c) <= uint32(U) {
		V = U
		goto ac
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l+w+2))))
	*(*uint8)(unsafe.Add(a, uint32(U))) = uint8(cu)
	V = U + 1
ac:
	if uint32(c) <= uint32(V) {
		W = V
		goto ad
	}
	bH = 1
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l+w+bH))))
	*(*uint8)(unsafe.Add(a, uint32(V))) = uint8(cv)
	W = V + bH
ad:
	if uint32(c) <= uint32(W) {
		aO = W
		goto ae
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l+w))))
	*(*uint8)(unsafe.Add(a, uint32(W))) = uint8(cw)
	aO = W + 1
ae:
	bI = 4
	if bI < w+bI {
		T = aO
		w = w + -4
		goto aa
	}
	d = aO
	g = i
	e = b
	h = k
	j = v
	goto a
O:
	bB = F + -76
	switch (bB<<7 | int32(uint32(bB&254)>>1)) & 255 {
	case 0:
		goto af
	default:
	}
	cL = int64(*(*int32)(unsafe.Add(a, uint32(n))))
	v = n + 4
	Z = cL
ag:
	if -1 < Z {
		goto ah
	}
	aI = 45
	b9 = 0 - Z
	goto l
f:
	if ak != 0 {
		r = ak
		s = k
		goto m
	}
	switch z + -112 {
	case 0, 8:
		goto ai
	default:
		r = 0
		s = k
	}
m:
	if Y != 0 {
		goto aj
	}
	if p == 0 {
		G = f
		goto n
	}
	if uint32(c) <= uint32(f) {
		G = f
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	G = f + 1
n:
	if uint32(c) <= uint32(G) {
		d = G
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	aP = G
	bJ = r
	bK = f
	bL = s
	bM = q
	goto k
P:
	ci = *(*int32)(unsafe.Add(a, uint32(n)))
	cj = 48
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cj)
	bn = b + 1
	if uint32(c) <= uint32(bn) {
		bo = bn
		goto ak
	}
	ck = 120
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(ck)
	bo = b + 2
ak:
	bp = i + -2
	if uint32(i) < uint32(bp) {
		goto al
	}
	bq = bp
am:
	ak = bq
	f = bo
	q = n + 4
	Y = base.I64_extend_i32_u(ci)
	goto f
Q:
	bl = F + -76
	switch (bl<<7 | int32(uint32(bl&254)>>1)) & 255 {
	case 0:
		goto an
	default:
	}
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(n))))
	ak = i
	f = b
	q = n + 4
	Y = cJ
	goto f
an:
	bm = (n + 7) & -8
	cI = *(*int64)(unsafe.Add(a, uint32(bm)))
	ak = i
	f = b
	q = bm + 8
	Y = cI
	goto f
al:
	bq = 0
	goto am
ai:
	if uint64(Y+-281474976710656) < 18446462603027808256 {
		goto ao
	}
	br = 12
ap:
	if z == 112 {
		goto aq
	}
	bs = 2
ar:
	if C == 45 {
		goto as
	}
	bt = 48
at:
	r = bs
	s = bt
	goto m
ao:
	br = 8
	goto ap
aq:
	bs = br
	goto ar
as:
	bt = k
	goto at
aj:
	b5 = 16
	if z == 112 {
		goto au
	}
	b6 = 10
av:
	if z == 120 {
		goto aw
	}
	ar = b6
ax:
	H = 0
	aB = 1
	as = Y
ay:
	b7 = base.I64_div_u_s(as, ar)
	b8 = as - b7*ar
	bu = base.I32_wrap_i64(b8)
	if uint64(b8) < 10 {
		goto az
	}
	bv = bu + 55
aA:
	*(*uint8)(unsafe.Add(a, uint32(l+H))) = uint8(bv)
	I = H + 1
	if uint64(as) < uint64(ar) {
		goto aB
	}
	if uint32(H) < 159 {
		H = I
		aB = aB + 1
		as = b7
		goto ay
	}
aB:
	bw = H + 0
	if 158 < uint32(bw) {
		d = f
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	if p == 0 {
		A = f
		goto o
	}
	if uint32(c) <= uint32(f) {
		A = f
		goto o
	}
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(p)
	A = f + 1
o:
	if uint32(c) <= uint32(A) {
		d = A
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	if I&3 == 0 {
		aF = A
		by = I
		goto aC
	}
	bx = 0
	J = A
	aC = bx
aD:
	if uint32(c) <= uint32(J) {
		aD = J
		goto aE
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(a1+I+aC))))
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(cl)
	aD = J + 1
aE:
	aE = aC + -1
	if bx-aB&3 != aE {
		J = aD
		aC = aE
		goto aD
	}
	aF = aD
	by = I + aE
aC:
	if uint32(bw) < 3 {
		d = aF
		g = r
		e = f
		h = s
		j = q
		goto a
	}
	K = aF
	u = by + -4
aF:
	if uint32(c) <= uint32(K) {
		L = K
		goto aG
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l+u+3))))
	*(*uint8)(unsafe.Add(a, uint32(K))) = uint8(cm)
	L = K + 1
aG:
	if uint32(c) <= uint32(L) {
		N = L
		goto aH
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l+u+2))))
	*(*uint8)(unsafe.Add(a, uint32(L))) = uint8(cn)
	N = L + 1
aH:
	if uint32(c) <= uint32(N) {
		O = N
		goto aI
	}
	bz = 1
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l+u+bz))))
	*(*uint8)(unsafe.Add(a, uint32(N))) = uint8(co)
	O = N + bz
aI:
	if uint32(c) <= uint32(O) {
		aG = O
		goto aJ
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l+u))))
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(cp)
	aG = O + 1
aJ:
	bA = 4
	if bA < u+bA {
		K = aG
		u = u + -4
		goto aF
	}
	d = aG
	g = r
	e = f
	h = s
	j = q
	goto a
au:
	b6 = b5
	goto av
aw:
	ar = b5
	goto ax
az:
	bv = bu | 48
	goto aA
af:
	bC = (n + 7) & -8
	cK = *(*int64)(unsafe.Add(a, uint32(bC)))
	v = bC + 8
	Z = cK
	goto ag
ah:
	if Z != 0 {
		aI = p
		b9 = Z
		goto l
	}
	if p == 0 {
		al = b
		goto aK
	}
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	al = b + 1
aK:
	if uint32(al) < uint32(c) {
		aP = al
		bJ = i
		bK = b
		bL = k
		bM = v
		goto k
	}
	d = al
	g = i
	e = b
	h = k
	j = v
	goto a
R:
	cq = 37
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(cq)
	bD = b + 1
	if uint32(c) <= uint32(bD) {
		aH = bD
		goto j
	}
	*(*uint8)(unsafe.Add(a, uint32(b+1))) = uint8(y)
	aH = b + 2
	goto j
J:
	aQ = g - X
	if uint32(c) <= uint32(d) {
		am = d
		goto aL
	}
	bN = -1
	bO = d ^ bN + c
	bP = aQ + bN
	if uint32(bO) < uint32(bP) {
		goto aM
	}
	bQ = bP
aN:
	aR = bQ + 1
	if aR == 0 {
		goto aO
	}
	base.MemoryFill(m, d, h, aR)
aO:
	am = d + aR
aL:
	if C == 45 {
		goto c
	}
	if uint32(c) < uint32(am) {
		goto c
	}
	if uint32(c) <= uint32(e+g) {
		goto c
	}
	if d == e {
		goto c
	}
	bR = X & 3
	if 4294967292 < uint32(e-d) {
		aT = 1
		goto aP
	}
	bS = 0
	bT = -4
	bU = e + bT
	an = bS
aQ:
	ao = bU + g + an
	bV = 3
	ap = bU + X + an
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bV))))
	*(*uint8)(unsafe.Add(a, uint32(ao+bV))) = uint8(cy)
	bW = 2
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bW))))
	*(*uint8)(unsafe.Add(a, uint32(ao+bW))) = uint8(cz)
	bX = 1
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(ap+bX))))
	*(*uint8)(unsafe.Add(a, uint32(ao+bX))) = uint8(cA)
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(cB)
	aS = an + -4
	if bS-X&bT != aS {
		an = aS
		goto aQ
	}
	if bR == 0 {
		goto aR
	}
	aT = 1 - aS
aP:
	aU = d - aT
	aV = e + (g - aT)
	bY = bR
aS:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(cC)
	aW = -1
	bZ = bY + aW
	if bZ != 0 {
		aU = aU + aW
		aV = aV + aW
		bY = bZ
		goto aS
	}
aR:
	if aQ == 0 {
		goto c
	}
	base.MemoryFill(m, e, h, aQ)
	aX = am
	goto i
aM:
	bQ = bO
	goto aN
c:
	aX = am
	goto i
w:
	aY = b4
	goto x
}
func Fn2327(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, c, d, g, b, h, p, q, i, r, j, s, t, k, l int32
	var u, f int32
	var n int64
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if l1 == 1 {
		c = l2
		goto b
	}
	n = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l2)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != 0 {
		f = o
		goto a
	}
	c = base.I32_wrap_i64(n)
b:
	if 512 < uint32(c) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+(c+3)&-4+196)))
	g = d + 16
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != 0 {
		goto d
	}
	h = 0
	p = Fn2226(m, e, c, 1, h, h)
	a = m.M
	return p
a:
	return f
c:
	l = 0
	u = Fn2226(m, e, c, 1, l, l)
	a = m.M
	f = u
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	i = d + 24
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = 1
	s = r + j
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	if t&j != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		return b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if k == 0 {
		f = b
		goto a
	}
	base.MemoryFill(m, b, int32(0), k)
	return b
}
func Fn2331(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, c, d, g, b, h, p, q, i, r, j, s, t, k, l int32
	var u, f int32
	var n int64
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if l1 == 1 {
		c = l2
		goto b
	}
	n = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l2)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != 0 {
		f = o
		goto a
	}
	c = base.I32_wrap_i64(n)
b:
	if 512 < uint32(c) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+(c+3)&-4+196)))
	g = d + 16
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != 0 {
		goto d
	}
	h = 0
	p = Fn2226(m, e, c, 1, h, h)
	a = m.M
	return p
a:
	return f
c:
	l = 0
	u = Fn2226(m, e, c, 1, l, l)
	a = m.M
	f = u
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	i = d + 24
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = 1
	s = r + j
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	if t&j != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		return b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if k == 0 {
		f = b
		goto a
	}
	base.MemoryFill(m, b, int32(0), k)
	return b
}
func Fn2335(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, e, c, d, g, b, h, p, q, i, r, j, s, t, k, l int32
	var u, f int32
	var n int64
	o = 0
	e = *(*int32)(unsafe.Add(a, _consts[41]))
	if l1 == 1 {
		c = l2
		goto b
	}
	n = base.I64_extend_i32_u(l1) * base.I64_extend_i32_u(l2)
	if base.I32_wrap_i64(int64(uint64(n)>>32)) != 0 {
		f = o
		goto a
	}
	c = base.I32_wrap_i64(n)
b:
	if 512 < uint32(c) {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(e+(c+3)&-4+196)))
	g = d + 16
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b != 0 {
		goto d
	}
	h = 0
	p = Fn2226(m, e, c, 1, h, h)
	a = m.M
	return p
a:
	return f
c:
	l = 0
	u = Fn2226(m, e, c, 1, l, l)
	a = m.M
	f = u
	goto a
d:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	i = d + 24
	r = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	j = 1
	s = r + j
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(s)
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+15))))
	if t&j != 0 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 0
		return b
	}
	k = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if k == 0 {
		f = b
		goto a
	}
	base.MemoryFill(m, b, int32(0), k)
	return b
}
func Fn2350(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, g, h, i, b, d, j, k, l, e, f, n, o int32
	c = 0
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if g == c {
		n = *(*int32)(unsafe.Add(a, _consts[42]))
		o = Fn12625(m, n)
		a = m.M
		Fn4723(m, o, 1, 16959009, 16986741, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		if 2147483635 < uint32(l1) {
			f = c
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
			i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			b = m.T0[i].(func(*base.Module, int32, int32) int32)(m, h, l1+12)
			a = m.M
			if b == 0 {
				f = c
			} else {
				d = 8
				*(*int32)(unsafe.Add(a, uint32(b))) = int32(uint32((l1^base.I32_rotr(l1, int32(16)))&-16711936)>>(uint(d)%32)) ^ base.I32_rotr(l1, d)
				j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
				k = -515
				*(*uint16)(unsafe.Add(a, uint32(b+5))) = uint16(k)
				*(*uint8)(unsafe.Add(a, uint32(b+4))) = uint8(j)
				l = -3
				*(*uint8)(unsafe.Add(a, uint32(b+7))) = uint8(l)
				e = b + d
				if l1 == 0 {
				} else {
					if l1 == 0 {
					} else {
						base.MemoryFill(m, e, int32(205), l1)
					}
				}
				*(*int32)(unsafe.Add(a, uint32(e+l1))) = -33686019
				f = e
			}
		}
		return f
	}
}
func Fn2443(m *base.Module, l0 int32) {
	a := m.M
	var j, k, e, l, f, t, n, o, u, v, w, p, x, y, z, q int32
	var d, g, c, h, r, s, b, A, i, B, C int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	k = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e == 0 {
	} else {
		l = -4
		f = l0 + l
		t = *(*int32)(unsafe.Add(a, uint32(f)))
		n = t & l
		*(*int32)(unsafe.Add(a, uint32(n))) = e
		o = e + 4
		u = *(*int32)(unsafe.Add(a, uint32(o)))
		*(*int32)(unsafe.Add(a, uint32(o))) = u&3 | n
		v = 0
		*(*int32)(unsafe.Add(a, uint32(k))) = v
		w = *(*int32)(unsafe.Add(a, _consts[8]))
		p = w + 3824
		x = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = x + -1
		y = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = y & 1
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	if z == 0 {
	} else {
		Fn3367(m, l0)
		a = m.M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if j < 1 {
		i = q
	} else {
		d = j
		g = q
		for {
			c = *(*int32)(unsafe.Add(a, uint32(g)))
			if c == 0 {
				b = d
			} else {
				if c == 20214372 {
					b = d
				} else {
					h = d + -1
					r = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < r {
						b = h
					} else {
						s = r + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = s
						if s != 0 {
							b = h
						} else {
							Fn2144(m, c)
							a = m.M
							b = h
						}
					}
				}
			}
			if 0 < b {
				d = b
				g = g + 8
				continue
			}
			break
			break
		}
		A = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		i = A
	}
	if i == l0+32 {
	} else {
		Fn2365(m, i)
		a = m.M
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = *(*int32)(unsafe.Add(a, uint32(B+160)))
	m.T0[C].(func(*base.Module, int32))(m, l0)
	a = m.M
	return
}
func Fn2474(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, c, j, k, p, e, f, g, l, b, h, d, n, o, q, r int32
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i == 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	k = 3
	p = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	e = c + p&j<<(uint(k)%32)
	f = *(*int32)(unsafe.Add(a, uint32(e)))
	if f == 0 {
		goto c
	}
	if f != 20214372 {
		d = e
		n = f
		goto d
	}
c:
	g = e
a:
	l = g + 8
	if uint32(c+j<<(uint(k)%32)) < uint32(l) {
		goto e
	}
	b = l
f:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h == 0 {
		g = b
		goto a
	}
	if h == 20214372 {
		g = b
		goto a
	}
	d = b
	n = h
d:
	*(*int32)(unsafe.Add(a, uint32(d))) = 20214372
	o = -1
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = i + o
	*(*int32)(unsafe.Add(a, uint32(d+4))) = o
	*(*int32)(unsafe.Add(a, uint32(l0+28))) = (d-c)>>3 + 1
	return n
b:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[43]))
	Fn4116(m, r, 16797009)
	a = m.M
	return q
e:
	b = c
	goto f
}
func Fn2477(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var S, v, b, w, T, x, U, V, W, y, z, A, B, C, i, X int32
	var Y, c, j, k, Z, D, aa, E, ab, F, G, H, ac, e, g, l int32
	var ad, I, ae, h, n, J, K, L, f, o, N, O, af, p, q, r int32
	var s, ag, P, d, Q, ah, t, R, ai, u int32
	S = m.G0
	v = 16
	b = S - v
	m.G0 = b
	w = 8
	T = *(*int32)(unsafe.Add(a, uint32(l0+w)))
	x = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	U = *(*int32)(unsafe.Add(a, uint32(l0+v)))
	if (T+x)*5 < U*3 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	W = Fn2437(m, l0, (V+x)<<1)
	a = m.M
	if W != 0 {
		u = -1
		goto c
	}
e:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
f:
	z = b + 12
	A = b + 8
	B = 4
	C = b + B
	i = *(*int32)(unsafe.Add(a, uint32(l1+B)))
	if i == 20193232 {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if X&536870912 != 0 {
		goto b
	}
	Y = Fn2627(m, i, 20193232)
	a = m.M
	if Y != 0 {
		goto b
	}
	Q = 0
g:
	if Q == 0 {
		u = y
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < R {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = R + 1
h:
	ai = Fn2436(m, l0, t, ah)
	a = m.M
	if ai == 0 {
		goto f
	}
	u = -1
c:
	m.G0 = b + 16
	return u
b:
	c = *(*int32)(unsafe.Add(a, uint32(z)))
	j = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if j == 0 {
		goto i
	}
	k = 0
	if c < k {
		d = k
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if Z <= c {
		d = k
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(D+5))))
	E = j + 4
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	F = 2
	G = int32(*(*uint8)(unsafe.Add(a, uint32(E+ab<<(uint(F)%32)+c))))
	H = *(*int32)(unsafe.Add(a, uint32(int32(int64(D)+int64(int32(1)<<(uint(aa)%32)))+G<<3+20)))
	ac = *(*int32)(unsafe.Add(a, uint32(E+G<<(uint(F)%32))))
	p = H + 12
	q = c
	r = ac
	s = H
d:
	ag = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(z))) = q + 1
	if A == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(A))) = s
j:
	if C == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(C))) = r
k:
	P = 1
	if b == 0 {
		d = P
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = ag
	d = P
a:
	Q = d
	goto g
i:
	e = 0
	if c < e {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	l = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if l <= c {
		d = e
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	I = int32(int64(g)+int64(int32(1)<<(uint(ad)%32))) + 20
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(g+6))))
	if ae == 0 {
		goto l
	}
	h = I + c<<3
	n = c
m:
	J = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if J != 0 {
		goto n
	}
	K = n + 1
	if l != K {
		h = h + 8
		n = K
		goto m
	}
	d = e
	goto a
l:
	f = I + c*12
	o = c
o:
	N = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if N != 0 {
		goto p
	}
	O = o + 1
	if l != O {
		f = f + 12
		o = O
		goto o
	}
	d = e
	goto a
n:
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	p = L + 12
	q = n
	r = J
	s = L
	goto d
p:
	af = *(*int32)(unsafe.Add(a, uint32(f+4)))
	p = f
	q = o
	r = N
	s = af
	goto d
}
func Fn2709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, c, e, g, d, h, i, j, k, l, n, o, p, q, b int32
	_ = q
	f = m.G0
	c = f - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if g != 0 {
		goto b
	}
	d = 0
	if l2 == d {
		b = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if i&32 == 0 {
		b = d
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if j == 0 {
		b = d
		goto a
	}
b:
	k = *(*int32)(unsafe.Add(a, uint32(e+148)))
	if k == 1175 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, l, 17030881)
	a = m.M
d:
	b = -1
a:
	m.G0 = c + 16
	return b
c:
	n = *(*int32)(unsafe.Add(a, uint32(e+156)))
	if n != 1176 {
		b = 0
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	q = Fn4103(m, p, 17030955, c)
	a = m.M
	goto d
}
func Fn2714(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, b, f, i, d, g, j, e, k, l, n, c int32
	_ = n
	h = m.G0
	b = h - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if f&16384 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+92)))
	if i != 0 {
		goto b
	}
	e = 16879985
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	n = Fn4103(m, l, e, b)
	a = m.M
	c = -1
a:
	m.G0 = b + 16
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	if f&16 == 0 {
		goto d
	}
	if d == -1 {
		goto e
	}
	e = 16911852
	goto c
d:
	if d <= 7 {
		goto f
	}
	c = 0
	goto a
e:
	c = 0
	goto a
f:
	g = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g < j+d {
		c = g
		goto a
	}
	e = 16892966
	goto c
}
func Fn2772(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var H, e, I, J, K, p, h, q, r, L, s, t, i, j, k, N int32
	var b, l, O, P, Q, u, v, c, R, w, x, S, y, T, z, A int32
	var U, B, C, D, V, d, E, F, G, f, g, n, W, o int32
	_ = U
	H = m.G0
	e = H - 16
	m.G0 = e
	if l0 != 20217284 {
		goto g
	}
	o = 20309452
d:
	m.G0 = e + 16
	return o
g:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if I&2 == 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, _consts[8]))
	K = *(*int32)(unsafe.Add(a, uint32(l0+180)))
	p = K + -1
	h = J + p*28
	q = h + 91548
	if 10 < uint32(p) {
		goto i
	}
	r = h + 97240
j:
	L = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[44])))
	if L == l0 {
		goto k
	}
	s = r
l:
	t = s + 16
m:
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	j = 20281832
	k = e + 12
	N = m.G0
	b = N - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(i+4)))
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
e:
	m.G0 = b + 16
	if n != 0 {
		goto n
	}
	o = 20309452
	goto d
h:
	t = l0 + 132
	goto m
i:
	r = q
	goto j
k:
	s = q
	goto l
n:
	W = *(*int32)(unsafe.Add(a, uint32(e)+12))
	o = W
	goto d
a:
	Q = *(*int32)(unsafe.Add(a, _consts[45]))
	if Q != 20225472 {
		goto o
	}
	u = *(*int32)(unsafe.Add(a, _consts[46]))
	if u != -1 {
		D = u
		goto f
	}
o:
	v = Fn2165(m, j)
	a = m.M
	if v != -1 {
		D = v
		goto f
	}
	c = Fn4125(m)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(c+4)))
	w = *(*int32)(unsafe.Add(a, _consts[1]))
	if R == w {
		goto p
	}
	Fn4105(m, c)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	n = -1
	goto e
f:
	V = Fn1781(m, i, j, D, b+12)
	a = m.M
	if V != -3 {
		goto q
	}
	f = 0
	g = -1
c:
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	n = g
	goto e
p:
	x = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if x != 20193232 {
		goto r
	}
	z = 17036955
	A = w
s:
	*(*int32)(unsafe.Add(a, uint32(b))) = j
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	U = Fn4103(m, A, z, b)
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
	Fn2144(m, c)
	a = m.M
	goto b
r:
	S = Fn2627(m, x, 20193232)
	a = m.M
	if S != 0 {
		goto t
	}
	y = 17036996
u:
	T = *(*int32)(unsafe.Add(a, _consts[1]))
	z = y
	A = T
	goto s
t:
	y = 17036955
	goto u
q:
	d = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if d == 0 {
		E = 0
		f = E
		g = E
		goto c
	}
	F = 1
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		f = d
		g = F
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = G + 1
	f = d
	g = F
	goto c
}
func Fn2777(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, e, k, l, f, b, g, d, n, h, i, c int32
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(j+104)))
	if e == 0 {
		k = 0
		l = *(*int32)(unsafe.Add(a, _consts[28]))
		Fn4116(m, l, 16966375)
		a = m.M
		return k
	}
	f = l0 + e
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b != 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < g {
		c = 20198636
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = g + 1
	return 20198636
a:
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	if d < 1 {
		goto c
	}
	if 1073741823 < uint32(d) {
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 1
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	return n
c:
	h = 20198636
	i = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < i {
		c = h
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = i + 1
	c = h
	goto a
}
func Fn2810(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, l, n, o, e, f, p, q, g, d, r, h, s, i, j int32
	var t, u, c int32
	_ = q
	k = m.G0
	b = k - 16
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l == 20216096 {
		e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if e == 0 {
			g = m.T0[l2].(func(*base.Module, int32) int32)(m, l0)
			a = m.M
			if g != 0 {
				c = g
			} else {
				d = 0
				r = *(*int32)(unsafe.Add(a, _consts[4]))
				h = *(*int32)(unsafe.Add(a, uint32(r+88)))
				if h == d {
					i = d
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(h+4)))
					i = s
				}
				if i != 0 {
					c = d
				} else {
					j = 0
					t = *(*int32)(unsafe.Add(a, _consts[11]))
					u = *(*int32)(unsafe.Add(a, _consts[4]))
					Fn4107(m, u, t, j)
					a = m.M
					c = j
				}
			}
		} else {
			f = 0
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16859381
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
			p = *(*int32)(unsafe.Add(a, _consts[1]))
			q = Fn4103(m, p, 16937850, b)
			a = m.M
			c = f
		}
	} else {
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, o, 16924280)
		a = m.M
		c = n
	}
	m.G0 = b + 16
	return c
}
func Fn2812(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, G, q, b, H, h, r, I, J, K, L, e, N, g, s, t int32
	var c, d, O, P, u, Q, R, S, T, U, V, v, w, i, x, y int32
	var z, j, k, W, X, A, B, f, C, D, l, E, F, n, Y, Z int32
	var aa, o int32
	p = 0
	G = m.G0
	q = 16
	b = G - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	H = m.G0
	h = H - q
	m.G0 = h
	r = 4
	I = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&r != 0 {
		goto c
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, L, 16924280)
	a = m.M
	f = K
a:
	m.G0 = h + 16
	if f == 0 {
		o = p
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 20198636 {
		l = C
		goto d
	}
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = D
	l = D
d:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E != 20198636 {
		n = E
		goto e
	}
	F = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = F
	n = F
e:
	if n|l != 0 {
		goto f
	}
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, Z, 16945893)
	a = m.M
	o = Y
b:
	m.G0 = b + 16
	return o
c:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	N = Fn4245(m, 16964333, e, 1, 2)
	a = m.M
	if N == 0 {
		f = 0
		goto a
	}
	g = 1
	if e < g {
		f = g
		goto a
	}
	s = e & 3
	if uint32(e) < 4 {
		x = 0
		y = b
		goto g
	}
	t = 0
	c = l1 + 28
	d = b
h:
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	P = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(O))) = P
	u = 4
	Q = *(*int32)(unsafe.Add(a, uint32(d+u)))
	R = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = R
	S = *(*int32)(unsafe.Add(a, uint32(d+8)))
	T = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	U = *(*int32)(unsafe.Add(a, uint32(d+12)))
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(U))) = V
	v = 16
	w = d + v
	i = t + u
	if e&2147483644 != i {
		t = i
		c = c + v
		d = w
		goto h
	}
	if s == 0 {
		f = g
		goto a
	}
	x = i
	y = w
g:
	z = s
	j = x<<2 + l1 + 16
	k = y
i:
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(W))) = X
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		j = j + A
		k = k + A
		goto i
	}
	f = g
	goto a
f:
	aa = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, l, n)
	a = m.M
	o = aa
	goto b
}
func Fn2836(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n, o, e, p, d int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 20216096 {
		c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if uint32(c+-1) < 2 {
			n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			if c != 2 {
				e = 20198636
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l1+20)))
				e = o
			}
			p = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, n, e)
			a = m.M
			d = p
		} else {
			*(*int64)(unsafe.Add(a, uint32(b))) = 8589934593
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
			j = 0
			k = *(*int32)(unsafe.Add(a, _consts[1]))
			l = Fn4103(m, k, 16937507, b)
			a = m.M
			d = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, i, 16924280)
		a = m.M
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn2837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, n, o, e, p, d int32
	_ = l
	f = m.G0
	b = f - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if g == 20216096 {
		c = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		if uint32(c+-1) < 2 {
			n = *(*int32)(unsafe.Add(a, uint32(l1+16)))
			if c != 2 {
				e = 20198636
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l1+20)))
				e = o
			}
			p = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, n, l0, e)
			a = m.M
			d = p
		} else {
			*(*int64)(unsafe.Add(a, uint32(b))) = 8589934593
			*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
			j = 0
			k = *(*int32)(unsafe.Add(a, _consts[1]))
			l = Fn4103(m, k, 16937507, b)
			a = m.M
			d = j
		}
	} else {
		h = 0
		i = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, i, 16924280)
		a = m.M
		d = h
	}
	m.G0 = b + 16
	return d
}
func Fn2873(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, j, k, l, d, n, o, p, e, q, r, f, s, g, t int32
	var h, c int32
	_ = p
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if j == 20216096 {
		goto b
	}
	k = 0
	l = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, l, 16924280)
	a = m.M
	c = k
a:
	m.G0 = b + 16
	return c
b:
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if d != 1 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[1]))
		p = Fn4103(m, o, 16937850, b)
		a = m.M
		c = n
		goto a
	}
	e = 0
	q = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	r = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, q, e)
	a = m.M
	if r != -1 {
		goto c
	}
	f = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if g == f {
		h = f
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = t
d:
	if h != 0 {
		c = e
		goto a
	}
c:
	c = 20198636
	goto a
}
func Fn2880(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, l, b, d, n, o, p, q, r, g, s, h, t, i, u, e int32
	var j, k, c int32
	_ = r
	f = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	d = Fn2637(m, l0, 20277696, l1, b+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if n == f {
		if d != 0 {
			e = Fn2163(m, d)
			a = m.M
			j = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < j {
				c = e
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = k
				if k != 0 {
					c = e
				} else {
					Fn2144(m, d)
					a = m.M
					c = e
				}
			}
		} else {
			g = 0
			s = *(*int32)(unsafe.Add(a, _consts[4]))
			h = *(*int32)(unsafe.Add(a, uint32(s+88)))
			if h == g {
				i = g
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(h+4)))
				i = t
			}
			if i != 0 {
				c = -1
			} else {
				u = Fn575(m, l0, l1, 3)
				a = m.M
				c = u
			}
		}
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		p = *(*int32)(unsafe.Add(a, uint32(o+12)))
		*(*int32)(unsafe.Add(a, uint32(b))) = p
		q = *(*int32)(unsafe.Add(a, _consts[1]))
		r = Fn4103(m, q, 16867877, b)
		a = m.M
		c = -1
	}
	m.G0 = b + 16
	return c
}
func Fn2881(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var j, b, k, l, n, e, o, p, q, r, f, d, s, g, t, h int32
	var i, c int32
	_ = q
	j = m.G0
	b = j - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20216096 {
		goto b
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, n, 16924280)
	a = m.M
	c = l
a:
	m.G0 = b + 16
	return c
b:
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if e != 1 {
		*(*int32)(unsafe.Add(a, uint32(b))) = 1
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 17063712
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
		o = 0
		p = *(*int32)(unsafe.Add(a, _consts[1]))
		q = Fn4103(m, p, 16937850, b)
		a = m.M
		c = o
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = m.T0[l2].(func(*base.Module, int32, int32) int32)(m, l0, r)
	a = m.M
	if f != -1 {
		goto c
	}
	d = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(s+88)))
	if g == d {
		h = d
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(g+4)))
	h = t
d:
	if h != 0 {
		c = d
		goto a
	}
c:
	if f != 0 {
		goto e
	}
	i = 20150632
f:
	c = i
	goto a
e:
	i = 20150616
	goto f
}
func Fn2887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, c, d, g, h, w, x, i, j, b, k, y, l, n, o int32
	var p, q, r, e, s, z, t, u, A int32
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[47])))
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d&4 == f {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c+444)))
		w = *(*int32)(unsafe.Add(a, uint32(h+16)))
		x = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = w + x
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4221(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != f))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = c
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
		}
		Fn2197(m, b)
		a = m.M
		y = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
		if y&4 == 0 {
		} else {
			Fn1893(m, b, c)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
		}
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[8]))
		p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
		q = p + 4
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		e = b + -8
		*(*int32)(unsafe.Add(a, uint32(r))) = e
		s = b + -4
		z = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = r | z&3
		t = 1
		*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(t)
		*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(n)
		*(*int32)(unsafe.Add(a, uint32(b+12))) = n
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
		*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
		u = o + 3824
		A = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = A + t
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		*(*int32)(unsafe.Add(a, uint32(q))) = e
	}
	return b
}
func Fn2888(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, v, c, d, g, h, w, x, i, j, b, k, y, l, n, o int32
	var p, q, r, e, s, z, t, u, A int32
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	c = *(*int32)(unsafe.Add(a, uint32(v)+uint32(_consts[48])))
	d = *(*int32)(unsafe.Add(a, uint32(c+84)))
	g = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if d&4 == f {
		j = g
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c+444)))
		w = *(*int32)(unsafe.Add(a, uint32(h+16)))
		x = *(*int32)(unsafe.Add(a, uint32(h+12)))
		i = w + x
		j = g + i<<2 + (i+3)&-4 + 4
	}
	b = Fn4221(m, j, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != f))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = c
		k = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < k {
		} else {
			*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
		}
		Fn2197(m, b)
		a = m.M
		y = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
		if y&4 == 0 {
		} else {
			Fn1893(m, b, c)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < l {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
		}
		n = 0
		o = *(*int32)(unsafe.Add(a, _consts[8]))
		p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
		q = p + 4
		r = *(*int32)(unsafe.Add(a, uint32(q)))
		e = b + -8
		*(*int32)(unsafe.Add(a, uint32(r))) = e
		s = b + -4
		z = *(*int32)(unsafe.Add(a, uint32(s)))
		*(*int32)(unsafe.Add(a, uint32(s))) = r | z&3
		t = 1
		*(*uint8)(unsafe.Add(a, uint32(b+26))) = uint8(t)
		*(*uint16)(unsafe.Add(a, uint32(b+24))) = uint16(n)
		*(*int32)(unsafe.Add(a, uint32(b+12))) = n
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
		*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
		u = o + 3824
		A = *(*int32)(unsafe.Add(a, uint32(u)))
		*(*int32)(unsafe.Add(a, uint32(u))) = A + t
		*(*int32)(unsafe.Add(a, uint32(e))) = p
		*(*int32)(unsafe.Add(a, uint32(q))) = e
	}
	return b
}
func Fn2893(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, aa, j, c, h, v, w, o, p, x, y, z, A, B, C, b int32
	var D, ab, i, ac, k, l, ad, ae, E, d, F, q, G, H, I, n int32
	var af, ag, r, J, K, L, N, O, P, s, Q, ah, R, ai, e, S int32
	var T, t, u, U, V, W, X, Y, Z, f int32
	g = 0
	aa = m.G0
	j = aa - 16
	m.G0 = j
	c = Fn4395(m, 16903456)
	a = m.M
	if c == g {
		b = g
		goto a
	}
	h = Fn2166(m, c, 16897010)
	a = m.M
	if h != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		b = g
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	o = 0
	if w == o {
		B = o
		C = c
		goto c
	}
	b = o
a:
	if b == 0 {
		f = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	D = 1
	ab = m.G0
	i = ab - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = j
	ac = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49])))
	if l == ac {
		goto j
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[49]))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[50]))) = ae + -1
	Fn2197(m, l)
	a = m.M
	d = l
k:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	F = D
	q = d + 16
	G = 0
l:
	H = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = H + 4
	I = 1
	n = *(*int32)(unsafe.Add(a, uint32(H)))
	if G&I != 0 {
		r = I
		goto m
	}
	af = *(*int32)(unsafe.Add(a, uint32(n+4)))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(af+85))))
	r = int32(uint32(ag&64) >> 6)
m:
	J = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < J {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = J + 1
n:
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	K = F + -1
	if K != 0 {
		F = K
		q = q + 4
		G = r
		goto l
	}
	if r == 0 {
		e = d
		goto d
	}
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = *(*int32)(unsafe.Add(a, uint32(L+3836)))
	O = N + 4
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	s = d + -8
	*(*int32)(unsafe.Add(a, uint32(P))) = s
	Q = d + -4
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = P | ah&3
	R = L + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(s))) = N
	*(*int32)(unsafe.Add(a, uint32(O))) = s
	e = d
d:
	m.G0 = i + 16
	if e != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < S {
		f = g
		goto b
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = T
	t = 0
	if T == t {
		Y = b
		Z = t
		goto e
	}
	f = t
b:
	m.G0 = j + 16
	return f
c:
	Fn2144(m, C)
	a = m.M
	b = B
	goto a
i:
	p = Fn504(m, h, l0)
	a = m.M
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
f:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < z {
		b = p
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	if A != 0 {
		b = p
		goto a
	}
	B = p
	C = h
	goto c
e:
	Fn2144(m, Y)
	a = m.M
	f = Z
	goto b
o:
	u = Fn571(m, e)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < U {
		goto g
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = V
	if V != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		f = u
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	if X != 0 {
		f = u
		goto b
	}
	Y = e
	Z = u
	goto e
h:
	e = 0
	goto d
j:
	E = Fn4222(m, 20216096, D)
	a = m.M
	if E != 0 {
		d = E
		goto k
	}
	goto h
	goto h
}
func Fn2938(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, b int32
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	n = Fn1904(m, l0, l1, l2)
	a = m.M
	b = n
a:
	return b
}
func Fn2948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, b int32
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+20)))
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
	n = Fn1904(m, l0, l1, l2)
	a = m.M
	b = n
a:
	return b
}
func Fn3008(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var v, g, b, w, x, y, z, A, B, C, D, E, F, G, H, I int32
	var h, i, j, k, l, n, c, o, p, e, J, q, K, r, s, L int32
	var N, t, O, u, P, f, d int32
	_, _, _ = z, C, G
	v = m.G0
	g = 16
	b = v - g
	m.G0 = b
	w = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&g != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	z = Fn4103(m, y, 16973985, b)
	a = m.M
	d = -1
a:
	m.G0 = b + 16
	return d
f:
	if l2 < 0 {
		goto g
	}
	if l2 <= l3 {
		goto h
	}
g:
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = Fn4103(m, B, 16791655, A)
	a = m.M
	d = -1
	goto a
h:
	D = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if !(l3 <= D) {
		E = 0
		F = *(*int32)(unsafe.Add(a, _consts[2]))
		G = Fn4103(m, F, 16792670, E)
		a = m.M
		d = -1
		goto a
	}
	if l2 != 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l3 != H {
		goto b
	}
	I = Fn3003(m, l0, l1)
	a = m.M
	f = I
c:
	d = f
	goto a
b:
	if l3 == l2 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if h&64 != 0 {
		n = 127
		goto i
	}
	i = 2
	j = int32(uint32(h)>>(uint(i)%32)) & 7
	if j == i {
		goto j
	}
	k = 1114111
k:
	if j == 1 {
		goto l
	}
	l = k
m:
	n = l
i:
	c = l3 - l2
	o = l0 + 12
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(n) <= uint32(p) {
		q = p
		goto n
	}
	e = Fn3059(m, l1, l2, l3)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(J) < uint32(e) {
		s = e
		goto o
	}
	q = e
n:
	K = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c <= K-r {
		t = r
		goto e
	}
	s = q
o:
	L = Fn2996(m, l0, c, s)
	a = m.M
	if 0 <= L {
		goto p
	}
	f = -1
	goto c
d:
	f = 0
	goto c
j:
	k = 65535
	goto k
l:
	l = 255
	goto m
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn3044(m, O, t, l1, l2, c)
	a = m.M
	u = l0 + 20
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = P + c
	goto d
p:
	N = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	t = N
	goto e
}
func Fn3011(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, f, i, j, k, A, B, l, n, o, b, C, g, p, q, r int32
	var h, s, D, t, u, v, e, w, x, y, d, z int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f != 0 {
		goto e
	}
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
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
	return 20275416
e:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = k
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l0+33))))
	if A != k {
		return c
	}
	B = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if B != f {
		goto f
	}
	b = c
g:
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	switch C {
	case 0:
		goto h
	case 1:
		goto i
	default:
		d = b
	}
a:
	z = d
j:
	return z
f:
	l = Fn3041(m, c, f)
	a = m.M
	if l != 0 {
		b = l
		goto g
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	return 0
d:
	Fn2144(m, b)
	a = m.M
	d = y
	goto a
i:
	h = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if h&28 == 4 {
		goto k
	}
	z = b
	goto j
h:
	g = 20275416
	if b == g {
		d = g
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		d = g
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = q
	r = 20275416
	if q == 0 {
		y = r
		goto d
	}
	d = r
	goto a
k:
	if h&32 == 0 {
		goto l
	}
	if h&64 != 0 {
		goto m
	}
	s = 28
n:
	t = b + s
o:
	u = int32(*(*int8)(unsafe.Add(a, uint32(t))))
	v = u & 255
	if u < 0 {
		goto p
	}
	e = v*24 + 20302276
q:
	if b == e {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = e
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		d = e
		goto a
	}
	y = e
	goto d
l:
	D = *(*int32)(unsafe.Add(a, uint32(b+28)))
	t = D
	goto o
m:
	s = 20
	goto n
p:
	e = v<<5 + 20301252
	goto q
}
func Fn3014(m *base.Module, l0 int32) int32 {
	var b, c, a int32
	b = 1
	if 5759 < l0 {
		goto d
	}
	c = l0 + -9
	if 23 < uint32(c) {
		goto c
	}
	if int32(1)<<(uint(c)%32)&16252959 == 0 {
		goto c
	}
	a = b
a:
	return a
b:
	a = 0
	goto a
c:
	if l0 == 133 {
		a = b
		goto a
	}
	if l0 == 160 {
		a = b
		goto a
	}
	goto b
d:
	switch l0 + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		a = b
		goto a
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto b
	default:
	}
	if l0 == 5760 {
		a = b
		goto a
	}
	if l0 == 12288 {
		a = b
		goto a
	}
	goto b
	goto b
}
func Fn3102(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var D, b, h, k, E, F, G, l, H, I, J, K, d, p, q, L int32
	var N, O, r, n, P, Q, e, s, t, R, S, T, u, o, U, f int32
	var v, w, V, W, X, x, y, i, g, z, A, c, j, B, C int32
	_, _, _, _ = E, O, T, X
	D = m.G0
	b = D - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if h != 0 {
		goto g
	}
	k = 16
	*(*int32)(unsafe.Add(a, uint32(b+k))) = l5
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l3
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l4
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[51]))
	G = m.G0
	l = G - k
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = b
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = Fn868(m, H, F, 16835663, b)
	a = m.M
	m.G0 = l + k
	*(*int32)(unsafe.Add(a, uint32(l0))) = I
a:
	m.G0 = b + 32
	return
g:
	J = 0
	K = m.G0
	d = K - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, uint32(h+4)))
	q = *(*int32)(unsafe.Add(a, _consts[25]))
	if p == q {
		goto c
	}
	L = Fn2627(m, p, q)
	a = m.M
	if L != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 16863775
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = h
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = Fn4103(m, N, 16976946, d)
	a = m.M
	r = -1
h:
	m.G0 = d + 16
	if r != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = 0
	Q = m.G0
	e = Q - 16
	m.G0 = e
	s = *(*int32)(unsafe.Add(a, uint32(n+4)))
	t = *(*int32)(unsafe.Add(a, _consts[25]))
	if s == t {
		goto e
	}
	R = Fn2627(m, s, t)
	a = m.M
	if R != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 16863775
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = n
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn4103(m, S, 16976946, e)
	a = m.M
	u = -1
i:
	m.G0 = e + 16
	if u != 0 {
		goto d
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	U = m.G0
	f = U - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(o+4)))
	w = *(*int32)(unsafe.Add(a, _consts[25]))
	if v == w {
		goto f
	}
	V = Fn2627(m, v, w)
	a = m.M
	if V != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 16863775
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = o
	W = *(*int32)(unsafe.Add(a, _consts[1]))
	X = Fn4103(m, W, 16976946, f)
	a = m.M
	c = -1
b:
	m.G0 = f + 16
	if c == 0 {
		goto a
	}
d:
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto a
	}
	Fn2144(m, j)
	a = m.M
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(h+44))) = l3
	r = J
	goto h
e:
	*(*int32)(unsafe.Add(a, uint32(n+48))) = l4
	u = P
	goto i
f:
	x = Fn3052(m, l5)
	a = m.M
	if x == 0 {
		c = -1
		goto b
	}
	y = o + 52
	i = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x
	g = 0
	if i == g {
		c = g
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < z {
		c = g
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		c = g
		goto b
	}
	Fn2144(m, i)
	a = m.M
	c = g
	goto b
}
func Fn3187(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	a := m.M
	var p, q, c, d, e, f, g, h, i, j, k, l, n, o, b int32
	switch l0 + -1 {
	default:
	case 1:
		goto c
	case 2:
		goto d
	case 3:
		goto e
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l1+16))))
	if p&64 == 0 {
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l4+16))))
	if q&64 == 0 {
		goto b
	}
	if l6 == 0 {
		b = l7
		goto a
	}
	c = 0
	d = Fn3158(m, l2, l3, l5, l6, 1)
	a = m.M
	if d < c {
		goto f
	}
	e = l7
g:
	return e + d
d:
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
e:
	if l6 == 0 {
		b = l7
		goto a
	}
	l = 0
	n = Fn3154(m, l2, l3, l5, l6, -1, 1)
	a = m.M
	if n < l {
		goto h
	}
	o = l7
i:
	b = o + n
	goto a
c:
	if l6 == 0 {
		b = l7
		goto a
	}
	i = 0
	j = Fn3153(m, l2, l3, l5, l6, -1, 1)
	a = m.M
	if j < i {
		goto j
	}
	k = l7
k:
	return k + j
b:
	if l6 == 0 {
		b = l7
		goto a
	}
	f = 0
	g = Fn3155(m, l2, l3, l5, l6, -1, 1)
	a = m.M
	if g < f {
		goto l
	}
	h = l7
m:
	return h + g
f:
	e = c
	goto g
l:
	h = f
	goto m
j:
	k = i
	goto k
h:
	o = l
	goto i
}
func Fn3305(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var f, y, z, T, U, r, A, V, W, B, C, D, E, s, F, X int32
	var b, Y, k, l, Z, aa, g, ab, G, n, H, I, d, ac, J, K int32
	var t, u, L, h, v, c, ad, o, p, ae, af, i, ag, N, q, O int32
	var P, e, ah, Q, R, w, x, S, j int32
	_, _, _, _ = ab, ac, ag, ah
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	y = 96
	if f&y == y {
		goto d
	}
	z = 32
	if f&z != 0 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if T == 0 {
		r = z
		goto f
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = (U+1)*(int32(uint32(f)>>2)&7) + 32
f:
	A = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if A == 0 {
		b = r
		goto c
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	E = V
	s = r
	F = A
g:
	if F == E {
		b = s
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	b = s + X + 1
c:
	if 1029 < uint32(b+5) {
		goto h
	}
	h = b<<4 + 20252432
a:
	return h
d:
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = v + 21
	if 1029 < uint32(v+26) {
		goto i
	}
	j = c<<4 + 20252432
b:
	return j
e:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = (W+1)*(int32(uint32(f)>>2)&7) + 28
	C = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if C == 0 {
		b = B
		goto c
	}
	if f&64 != 0 {
		goto j
	}
	D = 28
k:
	E = l0 + D
	s = B
	F = C
	goto g
j:
	D = 20
	goto k
h:
	if 2147483646 < uint32(b+1073741823) {
		goto l
	}
	Y = 0
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32])))
	if l == Y {
		goto m
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[32]))) = Z
	aa = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[33]))) = aa + -1
	Fn2197(m, l)
	a = m.M
	n = l
n:
	H = b >> 31
	*(*int32)(unsafe.Add(a, uint32(n+12))) = b ^ H - H
	I = 8
	*(*int32)(unsafe.Add(a, uint32(n+I))) = int32(uint32(b)>>30)&2 | I
	h = n
	goto a
l:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto o
	}
	ac = Fn4137(m)
	a = m.M
	h = 0
	goto a
m:
	g = Fn2372(m, 16)
	a = m.M
	if g == 0 {
		ab = Fn4137(m)
		a = m.M
		h = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20189268
	G = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = G + 1
p:
	Fn2197(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	n = g
	goto n
o:
	J = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	K = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < K {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = K + 1
q:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	t = d + 12
	u = b ^ J - J
r:
	*(*int32)(unsafe.Add(a, uint32(t))) = u & 1073741823
	L = int32(uint32(u) >> 30)
	if L != 0 {
		t = t + 4
		u = L
		goto r
	}
	h = d
	goto a
i:
	if 2147483646 < uint32(v+1073741844) {
		goto s
	}
	ad = 0
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32])))
	if p == ad {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[32]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[33]))) = af + -1
	Fn2197(m, p)
	a = m.M
	q = p
u:
	O = c >> 31
	*(*int32)(unsafe.Add(a, uint32(q+12))) = c ^ O - O
	P = 8
	*(*int32)(unsafe.Add(a, uint32(q+P))) = int32(uint32(c)>>30)&2 | P
	j = q
	goto b
s:
	e = Fn2372(m, 20)
	a = m.M
	if e != 0 {
		goto v
	}
	ah = Fn4137(m)
	a = m.M
	j = 0
	goto b
t:
	i = Fn2372(m, 16)
	a = m.M
	if i == 0 {
		ag = Fn4137(m)
		a = m.M
		j = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < N {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = N + 1
w:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 1
	q = i
	goto u
v:
	Q = c >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	R = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < R {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = R + 1
x:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(c)>>30)&2 | 16
	w = e + 12
	x = c ^ Q - Q
y:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	S = int32(uint32(x) >> 30)
	if S != 0 {
		w = w + 4
		x = S
		goto y
	}
	j = e
	goto b
}
func Fn3323(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, e, c, f, j, k, l, n, o, b, g, h, p, d int32
	_ = o
	i = m.G0
	e = 16
	c = i - e
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f+87))))
	if j&e != 0 {
		b = Fn2147(m, 20227220)
		a = m.M
		if b != 0 {
			g = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < g {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = g + 1
			}
			h = 8
			*(*int32)(unsafe.Add(a, uint32(b+h))) = l1
			*(*int32)(unsafe.Add(a, uint32(b+16))) = 0
			*(*int32)(unsafe.Add(a, uint32(b+12))) = l1
			p = *(*int32)(unsafe.Add(a, uint32(l1+h)))
			*(*int32)(unsafe.Add(a, uint32(b+20))) = p
			d = b
		} else {
			d = 0
		}
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(f+12)))
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		l = 0
		n = *(*int32)(unsafe.Add(a, _consts[1]))
		o = Fn4103(m, n, 16858235, c)
		a = m.M
		d = l
	}
	m.G0 = c + 16
	return d
}
func Fn3344(m *base.Module, l0 int32) {
	a := m.M
	var b, g, l, n, o, p, h, d, i, j, q, k, r, e, c, s int32
	var f int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20198636 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	l = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if -1 < l {
		goto a
	}
	n = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if n&2 == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(b+180)))
	h = p + -1
	d = o + h*28
	i = d + 91548
	if 10 < uint32(h) {
		goto c
	}
	j = d + 97240
d:
	q = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[44])))
	if q == b {
		goto e
	}
	k = j
f:
	e = k + 24
g:
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	if s != l0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = c
h:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 20198636
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if f == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f+24))) = c
i:
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = f
j:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
b:
	return
a:
	r = *(*int32)(unsafe.Add(a, uint32(g+104)))
	e = b + r
	goto g
c:
	j = i
	goto d
e:
	k = i
	goto f
}
func Fn3366(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, v, l, b, w, x, y, e, n, f, g, o, p, q, h, r int32
	var z, s, i, j, t, A, B, c, k, d int32
	_ = y
	if l0 == 0 {
		u = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = u
		v = m.G0
		l = 16
		b = v - l
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16960798
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 983
		w = *(*int32)(unsafe.Add(a, _consts[4]))
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		y = Fn4108(m, w, x, 16879944, b)
		a = m.M
		m.G0 = b + l
		return -1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20228184 {
		goto a
	}
	n = 20228184
	f = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if f != 0 {
		goto e
	}
	g = e
f:
	if g != n {
		goto g
	}
	j = 1
c:
	if j != 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if t == 20228640 {
		goto a
	}
	if t != 20228852 {
		A = 0
		*(*int32)(unsafe.Add(a, uint32(l1))) = A
		B = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, B, 16906034)
		a = m.M
		return -1
	}
a:
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if c == 20198636 {
		d = 0
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if k < 1 {
		d = 0
		goto d
	}
	if 1073741823 < uint32(k) {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
h:
	d = c
d:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	return base.B2i32(d != 0)
b:
	j = i
	goto c
e:
	p = 0
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if q < 1 {
		i = p
		goto b
	}
	h = f + 16
	r = q
i:
	z = *(*int32)(unsafe.Add(a, uint32(h)))
	if z == n {
		goto j
	}
	s = r + -1
	if s == 0 {
		i = p
		goto b
	}
	h = h + 4
	r = s
	goto i
k:
	i = 0
	goto b
g:
	o = *(*int32)(unsafe.Add(a, uint32(g+128)))
	if o != 0 {
		g = o
		goto f
	}
	goto k
j:
	j = 1
	goto c
}
func Fn3417(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, g, i, r, d, j, s, t, b, u, k, e, h, l, n, c int32
	var o, p, f int32
	q = m.G0
	g = q - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l3
	i = *(*int32)(unsafe.Add(a, _consts[52]))
	r = m.G0
	d = r - 48
	m.G0 = d
	j = d + 12
	Fn2994(m, j)
	a = m.M
	s = Fn3065(m, j, l2, l3)
	a = m.M
	if -1 < s {
		t = Fn3011(m, d+12)
		a = m.M
		b = t
	} else {
		Fn2998(m, d+12)
		a = m.M
		b = 0
	}
	m.G0 = d + 48
	if b != 0 {
		u = *(*int32)(unsafe.Add(a, _consts[15]))
		if i != 0 {
			k = i
		} else {
			k = u
		}
		e = Fn3416(m, b, k, l1, l0, 0)
		a = m.M
		if e != 0 {
			h = 0
			l = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < l {
				c = h
			} else {
				n = l + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = n
				if n != 0 {
					c = h
				} else {
					Fn2144(m, e)
					a = m.M
					c = h
				}
			}
		} else {
			c = -1
		}
		o = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < o {
			f = c
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = p
			if p != 0 {
				f = c
			} else {
				Fn2144(m, b)
				a = m.M
				f = c
			}
		}
	} else {
		f = -1
	}
	m.G0 = g + 16
	return f
}
func Fn3430(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var t, d, u, v, g, h, e, w, x, i, y, j, z, k, A, l int32
	var f, n, o, p, B, q, b, C, r, s, D, c int32
	_ = C
	t = m.G0
	d = t - 16
	m.G0 = d
	if l2 == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, _consts[53]))
	if u != 0 {
		g = 1
		goto f
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0+3724)))
	g = base.B2i32(v != 0)
f:
	if g != 0 {
		goto c
	}
	h = Fn4396(m, 20301804)
	a = m.M
	if h != 0 {
		b = h
		goto d
	}
	e = 0
	w = *(*int32)(unsafe.Add(a, _consts[54]))
	x = *(*int32)(unsafe.Add(a, _consts[4]))
	i = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if i == e {
		j = e
		goto g
	}
	y = *(*int32)(unsafe.Add(a, uint32(i+4)))
	j = y
g:
	z = Fn4118(m, j, w)
	a = m.M
	if z == 0 {
		c = e
		goto a
	}
	k = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	l = A + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = k
	if f == k {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto b
	}
	Fn2144(m, f)
	a = m.M
b:
	c = e
a:
	m.G0 = d + 16
	return c
d:
	C = Fn2158(m, b, l1, d+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if s != 0 {
		goto e
	}
	Fn2144(m, b)
	a = m.M
e:
	D = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = D
	goto a
c:
	p = 0
	B = *(*int32)(unsafe.Add(a, uint32(l0+3848)))
	if B == 0 {
		c = p
		goto a
	}
	q = Fn4353(m, 20301804)
	a = m.M
	if q == 0 {
		c = p
		goto a
	}
	b = q
	goto d
}
func Fn3592(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var g, c, h, i, d, j, k, e, l, n, f, o, p, b int32
	_ = p
	g = m.G0
	c = g - 16
	m.G0 = c
	h = *(*int32)(unsafe.Add(a, uint32(l0+300)))
	i = *(*int32)(unsafe.Add(a, _consts[4]))
	d = Fn586(m, i, l1, h)
	a = m.M
	switch d + 1 {
	case 0:
		b = d
	case 1:
		j = *(*int32)(unsafe.Add(a, uint32(l0+480)))
		k = *(*int32)(unsafe.Add(a, _consts[4]))
		e = Fn586(m, k, l1, j)
		a = m.M
		switch e + 1 {
		case 0:
			b = e
		case 1:
			l = *(*int32)(unsafe.Add(a, uint32(l0+124)))
			n = *(*int32)(unsafe.Add(a, _consts[4]))
			f = Fn586(m, n, l1, l)
			a = m.M
			switch f + 1 {
			case 0:
				b = f
			case 1:
				*(*int32)(unsafe.Add(a, uint32(c))) = l1
				o = *(*int32)(unsafe.Add(a, _consts[1]))
				p = Fn4103(m, o, 16980362, c)
				a = m.M
				b = -1
			default:
				*(*int32)(unsafe.Add(a, uint32(l2))) = 3
				b = 0
			}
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
func Fn3720(m *base.Module, l0 int32) {
	a := m.M
	var e, s, h, i, j, t, k, f, l, u, n, v, o, w, b, g int32
	var x, p, q, d, c, y, r int32
	_, _, _ = t, x, y
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	*(*int32)(unsafe.Add(a, uint32(e+4))) = l0
	s = *(*int32)(unsafe.Add(a, uint32(e+3720)))
	h = s + 920
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if i != 0 {
		goto c
	}
	j = 1
d:
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(j)
	if i == 0 {
		goto e
	}
	t = Fn4595(m, h, -1, 0)
	a = m.M
e:
	k = *(*int32)(unsafe.Add(a, uint32(e+3696)))
	if k == 0 {
		goto f
	}
	f = k
g:
	l = f + 40
	u = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = l0
	n = f + 36
	v = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = l0 - u + v
	o = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if o != 0 {
		f = o
		goto g
	}
f:
	w = *(*int32)(unsafe.Add(a, uint32(e+3720)))
	b = w + 920
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	x = base.B2i32(g == 1)
	if g == 1 {
		goto h
	}
	p = g
i:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(p)
	if g == 1 {
		goto a
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q&1 == 0 {
		goto b
	}
	d = q
j:
	if d&2 == 0 {
		goto k
	}
	Fn4674(m, b, 1904, b)
	a = m.M
a:
	return
c:
	j = i
	goto d
h:
	p = 0
	goto i
b:
	Fn4734(m, 16895877, 16953874)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto b
k:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	y = base.B2i32(c == d&255)
	if c == d&255 {
		goto m
	}
	r = c
n:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(r)
	if c == d&255 {
		goto a
	}
	if c&1 != 0 {
		d = c
		goto j
	}
	goto l
m:
	r = 0
	goto n
}
func Fn3722(m *base.Module, l0 int32) {
	a := m.M
	var p, b, q, r, s, g, t, d, u, v, h, w, i, x, j, k int32
	var l, y, n, z, o, e, f int32
	var c int64
	_, _ = r, s
	p = m.G0
	b = p - 48
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, _consts[55]))
	if q == 20541328 {
		goto b
	}
	r = Fn12480(m, 20541328)
	a = m.M
b:
	s = 20541328
	g = 0
	t = m.G0
	d = t - 48
	c = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(b))) = c
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = c
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	u = *(*int32)(unsafe.Add(a, _consts[56]))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.B2i32(2 < u)
	v = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = v
	h = *(*int32)(unsafe.Add(a, _consts[58]))
	if h != 0 {
		goto c
	}
	i = 52
d:
	if i != 0 {
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b+40))) = x
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j != 0 {
		goto e
	}
	l = 28
f:
	if 0|l|0 != 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+44))
	n = *(*int32)(unsafe.Add(a, uint32(b)+36))
	z = *(*int32)(unsafe.Add(a, uint32(b)+40))
	e = z + n
	f = y + n
g:
	*(*int32)(unsafe.Add(a, uint32(l0+792))) = e + 8192
	*(*int32)(unsafe.Add(a, uint32(l0+784))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+800))) = f
	*(*int32)(unsafe.Add(a, uint32(l0+796))) = e
	*(*int32)(unsafe.Add(a, uint32(l0+788))) = e + 16384
	m.G0 = b + 48
	return
a:
	o = (b + 4127) & -4096
	e = o + -4000000
	f = o
	goto g
c:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	w = *(*int32)(unsafe.Add(a, _consts[59]))
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	i = 0
	goto d
e:
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b+44))) = k
	*(*int32)(unsafe.Add(a, uint32(b+36))) = j - k
	l = 0
	goto f
}
func Fn3769(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, l, f, d, n, g, b, h, i, j, k, o, p, q, r int32
	_ = p
	c = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	l = m.G0
	f = 16
	d = l - f
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	n = Fn5018(m, e, 16865436, c, c)
	a = m.M
	m.G0 = d + f
	if 0 <= n {
		g = e + 128
		b = *(*int32)(unsafe.Add(a, uint32(g)))
		if l0 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(g))) = l0
		if b == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = j
				if j != 0 {
				} else {
					k = *(*int32)(unsafe.Add(a, _consts[60]))
					if k == 0 {
					} else {
						o = *(*int32)(unsafe.Add(a, _consts[61]))
						p = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, o)
						a = m.M
					}
					q = *(*int32)(unsafe.Add(a, uint32(b+4)))
					r = *(*int32)(unsafe.Add(a, uint32(q+24)))
					m.T0[r].(func(*base.Module, int32))(m, b)
					a = m.M
				}
			}
		}
		return 0
	}
	return -1
}
func Fn3771(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, e, l, f, d, n, g, b, h, i, j, k, o, p, q, r int32
	_ = p
	c = 0
	e = *(*int32)(unsafe.Add(a, _consts[4]))
	l = m.G0
	f = 16
	d = l - f
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c
	n = Fn5018(m, e, 16864764, c, c)
	a = m.M
	m.G0 = d + f
	if 0 <= n {
		g = e + 132
		b = *(*int32)(unsafe.Add(a, uint32(g)))
		if l0 == 0 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l0))) = h + 1
			}
		}
		*(*int32)(unsafe.Add(a, uint32(g))) = l0
		if b == 0 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < i {
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = j
				if j != 0 {
				} else {
					k = *(*int32)(unsafe.Add(a, _consts[60]))
					if k == 0 {
					} else {
						o = *(*int32)(unsafe.Add(a, _consts[61]))
						p = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, b, 1, o)
						a = m.M
					}
					q = *(*int32)(unsafe.Add(a, uint32(b+4)))
					r = *(*int32)(unsafe.Add(a, uint32(q+24)))
					m.T0[r].(func(*base.Module, int32))(m, b)
					a = m.M
				}
			}
		}
		return 0
	}
	return -1
}
func Fn3777(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, q, c, f, g, b, h, r, s, i, t, j, u, k, e, l int32
	var n, v, o, w, x, d, y, z, A, B int32
	_ = y
	p = 0
	q = m.G0
	c = q - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, _consts[4]))
	g = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if g == p {
		goto c
	}
	b = g
d:
	h = int32(*(*int8)(unsafe.Add(a, uint32(b+38))))
	if 2 < h {
		goto e
	}
	if h == 1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(b+28)))
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	i = s & -2
	t = *(*int32)(unsafe.Add(a, uint32(i+120)))
	if uint32(i+t<<1+128) <= uint32(r) {
		goto b
	}
e:
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j != 0 {
		b = j
		goto d
	}
c:
	u = *(*int32)(unsafe.Add(a, uint32(f+8)))
	k = u + 3844
f:
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	l = c + 12
	n = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if n == 20190240 {
		goto g
	}
	if n != 20193232 {
		goto h
	}
g:
	v = Fn1799(m, e, l0, l)
	a = m.M
	d = v
a:
	if d == 0 {
		y = 0
		z = *(*int32)(unsafe.Add(a, _consts[28]))
		A = *(*int32)(unsafe.Add(a, _consts[4]))
		Fn4107(m, A, z, l0)
		a = m.M
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.G0 = c + 16
	return B
b:
	k = b + 16
	goto f
h:
	o = Fn504(m, e, l0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l))) = o
	if o != 0 {
		d = 1
		goto a
	}
	w = *(*int32)(unsafe.Add(a, _consts[43]))
	x = Fn4122(m, w)
	a = m.M
	if x == 0 {
		d = -1
		goto a
	}
	Fn4127(m)
	a = m.M
	d = 0
	goto a
}
func Fn3784(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, h, i, x, j, k, y, z, l, b, n, A, o, p, q, B int32
	var C, D, E, r, c, s, t, d, u, F, f, G, H, e, v, w int32
	if l0 == 20198636 {
		f = 1
		goto a
	}
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if h != 20189268 {
		goto e
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(i) {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = x * (j - i&3)
	return j
f:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[1]))
	e = Fn3052(m, 16943332)
	a = m.M
	if e == G {
		goto b
	}
	Fn4107(m, g, H, e)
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
	Fn2144(m, e)
	a = m.M
b:
	return 0
a:
	return f
e:
	k = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if k == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(k+132)))
	if y == 0 {
		goto f
	}
	z = m.G0
	l = z - 16
	m.G0 = l
	b = Fn507(m, l0)
	a = m.M
	if b != 0 {
		goto i
	}
	d = -1
c:
	m.G0 = l + 16
	if d != -1 {
		goto g
	}
	u = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if u == 0 {
		goto g
	}
	F = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if F != 0 {
		f = 0
		goto a
	}
g:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	f = 1
	goto a
i:
	n = Fn1656(m, b)
	a = m.M
	if n != -1 {
		c = n
		goto h
	}
	A = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if p == A {
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if q == 0 {
		goto d
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[12]))
	D = Fn4118(m, q, C)
	a = m.M
	if D == B {
		goto d
	}
	Fn4109(m, o)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if E&3 == 2 {
		goto j
	}
	r = 2147483647
k:
	c = r
h:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		d = c
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		d = c
		goto c
	}
	Fn2144(m, b)
	a = m.M
	d = c
	goto c
d:
	c = -1
	goto h
j:
	r = -2147483648
	goto k
}
func Fn3904(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, x, b, S, l, f, y, T, z, c, A, n, U, V, B, W int32
	var C, D, g, o, X, p, h, q, E, Y, d, F, r, Z, aa, G int32
	var ab, H, I, i, s, ac, t, j, J, ad, K, e, L, u, ae, af int32
	var N, ag, O, P, k, v, Q, w int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar, as, at, au, av int64
	R = m.G0
	x = 48
	b = R - x
	m.G0 = b
	S = *(*int32)(unsafe.Add(a, uint32(l0+x)))
	l = *(*int32)(unsafe.Add(a, uint32(S+28)))
	ah = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = ah
	ai = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = ai
	f = -1
	y = b + 32
	T = m.G0
	z = 16
	c = T - z
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 429496729644
	A = l + 8
	aj = *(*int64)(unsafe.Add(a, uint32(A)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aj
	n = l + z
	U = *(*int32)(unsafe.Add(a, uint32(n)))
	V = Fn3828(m, c, U+1)
	a = m.M
	if V == f {
		o = f
	} else {
		B = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(A))) = B
		W = *(*int32)(unsafe.Add(a, uint32(c)+4))
		*(*int32)(unsafe.Add(a, uint32(l+12))) = W
		C = *(*int32)(unsafe.Add(a, uint32(n)))
		D = C + 1
		*(*int32)(unsafe.Add(a, uint32(n))) = D
		if D == 0 {
			o = f
		} else {
			g = B + C*44
			*(*int32)(unsafe.Add(a, uint32(g))) = 57
			*(*int32)(unsafe.Add(a, uint32(g+4))) = 3
			ak = *(*int64)(unsafe.Add(a, uint32(y)))
			*(*int64)(unsafe.Add(a, uint32(g+8))) = ak
			al = *(*int64)(unsafe.Add(a, uint32(y)+8))
			*(*int64)(unsafe.Add(a, uint32(g+16))) = al
			o = 0
		}
	}
	m.G0 = c + 16
	if o == -1 {
		w = f
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l0+48)))
		p = *(*int32)(unsafe.Add(a, uint32(X+28)))
		am = *(*int64)(unsafe.Add(a, uint32(l1)+8))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = am
		an = *(*int64)(unsafe.Add(a, uint32(l1)))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = an
		h = -1
		q = 16
		E = b + q
		Y = m.G0
		d = Y - q
		m.G0 = d
		*(*int64)(unsafe.Add(a, uint32(d)+8)) = 429496729644
		F = p + 8
		ao = *(*int64)(unsafe.Add(a, uint32(F)))
		*(*int64)(unsafe.Add(a, uint32(d))) = ao
		r = p + q
		Z = *(*int32)(unsafe.Add(a, uint32(r)))
		aa = Fn3828(m, d, Z+1)
		a = m.M
		if aa == h {
			s = h
		} else {
			G = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(F))) = G
			ab = *(*int32)(unsafe.Add(a, uint32(d)+4))
			*(*int32)(unsafe.Add(a, uint32(p+12))) = ab
			H = *(*int32)(unsafe.Add(a, uint32(r)))
			I = H + 1
			*(*int32)(unsafe.Add(a, uint32(r))) = I
			if I == 0 {
				s = h
			} else {
				i = G + H*44
				*(*int32)(unsafe.Add(a, uint32(i))) = 27
				*(*int32)(unsafe.Add(a, uint32(i+4))) = 0
				ap = *(*int64)(unsafe.Add(a, uint32(E)))
				*(*int64)(unsafe.Add(a, uint32(i+8))) = ap
				aq = *(*int64)(unsafe.Add(a, uint32(E)+8))
				*(*int64)(unsafe.Add(a, uint32(i+16))) = aq
				s = 0
			}
		}
		m.G0 = d + 16
		if s == -1 {
			w = h
		} else {
			ac = *(*int32)(unsafe.Add(a, uint32(l0+48)))
			t = *(*int32)(unsafe.Add(a, uint32(ac+28)))
			ar = *(*int64)(unsafe.Add(a, uint32(l1)+8))
			*(*int64)(unsafe.Add(a, uint32(b)+8)) = ar
			as = *(*int64)(unsafe.Add(a, uint32(l1)))
			*(*int64)(unsafe.Add(a, uint32(b))) = as
			j = -1
			J = 1
			ad = m.G0
			K = 16
			e = ad - K
			m.G0 = e
			*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
			L = t + 8
			at = *(*int64)(unsafe.Add(a, uint32(L)))
			*(*int64)(unsafe.Add(a, uint32(e))) = at
			u = t + K
			ae = *(*int32)(unsafe.Add(a, uint32(u)))
			af = Fn3828(m, e, ae+J)
			a = m.M
			if af == j {
				v = j
			} else {
				N = *(*int32)(unsafe.Add(a, uint32(e)))
				*(*int32)(unsafe.Add(a, uint32(L))) = N
				ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
				*(*int32)(unsafe.Add(a, uint32(t+12))) = ag
				O = *(*int32)(unsafe.Add(a, uint32(u)))
				P = O + 1
				*(*int32)(unsafe.Add(a, uint32(u))) = P
				if P == 0 {
					v = j
				} else {
					k = N + O*44
					*(*int32)(unsafe.Add(a, uint32(k))) = 104
					*(*int32)(unsafe.Add(a, uint32(k+4))) = J
					au = *(*int64)(unsafe.Add(a, uint32(b)))
					*(*int64)(unsafe.Add(a, uint32(k+8))) = au
					av = *(*int64)(unsafe.Add(a, uint32(b)+8))
					*(*int64)(unsafe.Add(a, uint32(k+16))) = av
					v = 0
				}
			}
			m.G0 = e + 16
			if v == -1 {
				Q = j
			} else {
				Q = 0
			}
			w = Q
		}
	}
	m.G0 = b + 48
	return w
}
func Fn3912(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, t, K, L, d, u, i, v, N, w, O, x, P, j, y, Q int32
	var k, l, z, R, S, e, A, n, T, o, p, U, f, V, W, g int32
	var X, B, b, q, C, Y, Z, D, aa, ab, ac, ad, ae, E, F, G int32
	var H, r, I, af, J, ag, ah, s, c int32
	h = 0
	t = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	if K != 26 {
		c = h
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if L != 2 {
		c = h
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = 16905946
	i = 0
	v = *(*int32)(unsafe.Add(a, uint32(d+16)))
	if v&64 == i {
		j = i
		goto e
	}
	N = Fn12685(m, u)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d+8)))
	if N != w {
		j = i
		goto e
	}
	if v&32 == 0 {
		goto j
	}
	x = d + 20
k:
	P = Fn12675(m, x, u, w)
	a = m.M
	j = base.B2i32(P == 0)
e:
	if j == 0 {
		c = h
		goto a
	}
	y = l0 + 52
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	k = *(*int32)(unsafe.Add(a, uint32(Q+8)))
	if k+-1 < 0 {
		goto c
	}
	l = k<<2 + -4
	z = k
l:
	R = *(*int32)(unsafe.Add(a, uint32(y)))
	S = *(*int32)(unsafe.Add(a, uint32(R+12)))
	e = *(*int32)(unsafe.Add(a, uint32(S+l)))
	A = 16795467
	n = 16800297
	if e == 0 {
		f = n
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if T != 20155396 {
		f = n
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if o == 0 {
		f = n
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if p == 0 {
		goto m
	}
	U = Fn12679(m, A, p)
	a = m.M
	if U != 0 {
		goto f
	}
	g = o
g:
	X = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if X == 1 {
		goto n
	}
	B = z + -1
	if B < 1 {
		goto c
	}
	l = l + -4
	z = B
	goto l
a:
	return c
j:
	O = *(*int32)(unsafe.Add(a, uint32(d+28)))
	x = O
	goto k
c:
	c = 0
	goto a
n:
	b = *(*int32)(unsafe.Add(a, uint32(g+12)))
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if C == 20213584 {
		goto o
	}
	Y = Fn2627(m, C, 20213584)
	a = m.M
	if Y == 0 {
		goto p
	}
o:
	Z = Fn2470(m, b, q)
	a = m.M
	s = Z
h:
	if s == -1 {
		c = -1
		goto a
	}
	goto c
b:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, W, f)
	a = m.M
	g = V
	goto g
f:
	f = 16921896
	goto b
m:
	if A == p {
		g = o
		goto g
	}
	goto f
p:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if D == 20214160 {
		goto q
	}
	aa = Fn2627(m, D, 20214160)
	a = m.M
	if aa == 0 {
		goto i
	}
q:
	ab = *(*int32)(unsafe.Add(a, uint32(b)))
	if ab != 1 {
		goto i
	}
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ac != 20214160 {
		goto d
	}
	ad = Fn4225(m, b)
	a = m.M
	if ad != 0 {
		goto d
	}
	ae = Fn4225(m, q)
	a = m.M
	if ae == 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, _consts[8]))
	F = *(*int32)(unsafe.Add(a, uint32(E+3836)))
	G = F + 4
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	r = b + -8
	*(*int32)(unsafe.Add(a, uint32(H))) = r
	I = b + -4
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = H | af&3
	J = E + 3824
	ag = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = ag + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	*(*int32)(unsafe.Add(a, uint32(G))) = r
d:
	ah = Fn2470(m, b, q)
	a = m.M
	s = ah
	goto h
i:
	Fn4147(m, 16960608, 3121)
	a = m.M
	s = -1
	goto h
}
func Fn3986(m *base.Module, l0 int32) int32 {
	a := m.M
	var x, d, y, f, n, z, A, q, B, c, C, b, D, E, F, G int32
	var g, H, I, J, e, K, r, s, h, L, o, t, N, u, O, i int32
	var P, Q, j, v, w, k, R, S, p int32
	var l int64
	x = m.G0
	d = x - 16
	m.G0 = d
	y = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	n = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62])))
	if n == y {
		goto g
	}
	z = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[62]))) = z
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[63]))) = A + -1
	c = n
h:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	*(*int32)(unsafe.Add(a, uint32(c+28))) = 127
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(c+32))) = uint8(C)
	b = c
i:
	if b == 0 {
		p = 0
		goto d
	}
	D = Fn3006(m, b, 16890161, 6)
	a = m.M
	if D < 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if E == 0 {
		goto j
	}
	F = Fn3006(m, b, 16950711, 5)
	a = m.M
	if F < 0 {
		goto a
	}
j:
	G = Fn3006(m, b, 16999226, 5)
	a = m.M
	if G < 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g != 0 {
		goto k
	}
	H = Fn3006(m, b, 16998968, 6)
	a = m.M
	h = H
b:
	if h < 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	L = m.G0
	o = L - 16
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = d
	t = b + 20
	N = *(*int32)(unsafe.Add(a, uint32(t)))
	u = Fn3065(m, b, 16998128, d)
	a = m.M
	if -1 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = N
l:
	m.G0 = o + 16
	if u < 0 {
		goto a
	}
	O = Fn3011(m, b)
	a = m.M
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63])))
	if P != 0 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[63]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[62]))) = b
n:
	p = O
d:
	m.G0 = d + 16
	return p
g:
	q = Fn2362(m, 36)
	a = m.M
	if q != 0 {
		c = q
		goto h
	}
	B = Fn4137(m)
	a = m.M
	b = B
	goto i
a:
	if b == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = 0
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto c
	}
	Fn2144(m, j)
	a = m.M
c:
	k = *(*int32)(unsafe.Add(a, _consts[8]))
	R = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63])))
	if R != 0 {
		goto o
	}
	S = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62])))
	*(*int32)(unsafe.Add(a, uint32(b))) = S
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[63]))) = 1
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[62]))) = b
p:
	p = 0
	goto d
k:
	I = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if I == 20189268 {
		J = Fn1684(m, b, g, 10, 0)
		a = m.M
		h = J
		goto b
	}
	e = Fn2153(m, g)
	a = m.M
	if e == 0 {
		h = -1
		goto b
	}
	K = Fn3003(m, b, e)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < r {
		goto f
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	if s != 0 {
		goto f
	}
	Fn2144(m, e)
	a = m.M
f:
	h = K
	goto b
m:
	Fn2365(m, b)
	a = m.M
	goto n
e:
	goto p
o:
	Fn2365(m, b)
	a = m.M
	goto e
}
func Fn3992(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var x, y, z, k, f, l, n, A, o, B, C, g, D, E, b, p int32
	var F, h, G, H, I, i, q, r, J, c, j, s, t, d, e, u int32
	var v int32
	var w int64
	x = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if x&2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, _consts[66]))
	k = z + -1
	f = y + k*28
	l = f + 91548
	if 10 < uint32(k) {
		goto f
	}
	n = f + 97240
g:
	A = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[44])))
	if A == 20233756 {
		goto h
	}
	o = n
i:
	B = *(*int32)(unsafe.Add(a, uint32(o+16)))
	g = B
j:
	D = 20309500
	E = m.G0
	b = E - 16
	m.G0 = b
	p = Fn3052(m, 16988364)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = p
	if p != 0 {
		goto k
	}
	d = -1
a:
	m.G0 = b + 16
	e = *(*int32)(unsafe.Add(a, _consts[67]))
	if d == 0 {
		goto l
	}
	if 1073741823 < e {
		goto b
	}
	u = e + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, 20309500)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16843374
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795551
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
e:
	C = *(*int32)(unsafe.Add(a, _consts[65]))
	g = C
	goto j
f:
	n = l
	goto g
h:
	o = l
	goto i
k:
	F = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, F, b+12)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(g+4)))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
	if G&32 != 0 {
		goto m
	}
	if h == 20193232 {
		goto n
	}
	H = Fn2627(m, h, 20193232)
	a = m.M
	if H == 0 {
		goto o
	}
n:
	I = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, I, 16792923)
	a = m.M
	c = -1
c:
	j = *(*int32)(unsafe.Add(a, uint32(b)+12))
	s = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < s {
		d = c
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = t
	if t != 0 {
		d = c
		goto a
	}
	Fn2144(m, j)
	a = m.M
	d = c
	goto a
m:
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	q = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < q {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = q + 1
p:
	r = *(*int32)(unsafe.Add(a, _consts[67]))
	if 1073741823 < r {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[67])) = r + 1
q:
	J = Fn1792(m, g, i, D)
	a = m.M
	c = J
	goto c
o:
	Fn4147(m, 16960634, 2799)
	a = m.M
	c = -1
	goto c
l:
	if 1073741823 < e {
		goto d
	}
	v = e + -1
	*(*int32)(unsafe.Add(a, _consts[67])) = v
	if v != 0 {
		goto d
	}
	Fn2144(m, 20309500)
	a = m.M
d:
	w = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
	*(*int64)(unsafe.Add(a, uint32(l0))) = w
	return
}
func Fn4033(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var E, d, n, F, G, o, H, b, h, p, e, I, J, i, q, r int32
	var s, t, u, v, K, L, w, N, c, j, x, f, O, P, k, y int32
	var z, A, B, Q, l, g, C, D int32
	E = m.G0
	d = E - 16
	m.G0 = d
	if l2 == 0 {
		goto e
	}
	n = Fn12685(m, l2)
	a = m.M
	if -1 < n {
		goto f
	}
	F = 0
	G = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, G, 16900328)
	a = m.M
	b = F
g:
	if b == 0 {
		goto a
	}
	h = Fn4110(m, l0)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p != -5524 {
		goto h
	}
	Fn4127(m)
	a = m.M
i:
	J = *(*int32)(unsafe.Add(a, _consts[1]))
	i = J
b:
	Fn4107(m, l0, i, b)
	a = m.M
	Fn4130(m, l0, h)
	a = m.M
	if l3 == 0 {
		goto j
	}
	q = Fn4110(m, l0)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < r {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = r + 1
k:
	Fn1102(m, q, l3)
	a = m.M
	Fn4100(m, l0, q)
	a = m.M
j:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto a
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	m.G0 = d + 16
	return
e:
	if l1 != 0 {
		goto l
	}
	u = 16962247
	v = Fn12685(m, u)
	a = m.M
	if -1 < v {
		goto m
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, L, 16900328)
	a = m.M
	c = K
n:
	if c == 0 {
		goto a
	}
	j = Fn4110(m, l0)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x != -5524 {
		goto o
	}
	Fn4127(m)
	a = m.M
p:
	P = *(*int32)(unsafe.Add(a, _consts[1]))
	k = P
c:
	Fn4107(m, l0, k, c)
	a = m.M
	Fn4130(m, l0, j)
	a = m.M
	if l3 == 0 {
		goto q
	}
	y = Fn4110(m, l0)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < z {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = z + 1
r:
	Fn1102(m, y, l3)
	a = m.M
	Fn4100(m, l0, y)
	a = m.M
q:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
f:
	o = 0
	H = Fn3050(m, l2, n, 1, o, o)
	a = m.M
	b = H
	goto g
h:
	e = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[68])))
	if e == 0 {
		goto i
	}
	if h == 0 {
		i = e
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if I != e {
		i = e
		goto b
	}
	Fn4100(m, l0, h)
	a = m.M
	i = e
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	Q = m.G0
	l = Q - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = d
	g = Fn3064(m, 16962294, d)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4024(m, l0, l3, 0, g)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = D
	if D != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	m.G0 = l + 16
	goto a
m:
	w = 0
	N = Fn3050(m, u, v, 1, w, w)
	a = m.M
	c = N
	goto n
o:
	f = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[68])))
	if f == 0 {
		goto p
	}
	if j == 0 {
		k = f
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if O != f {
		k = f
		goto c
	}
	Fn4100(m, l0, j)
	a = m.M
	k = f
	goto c
}
func Fn4129(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, D, f, g, E, F, n, c, o, p, q, r, i, s, G, t int32
	var H, d, j, u, e, v, w, x, h, k, y, z, A, B, l, C int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)))
	D = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69])))
	if g == D {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[69]))) = E
	F = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[70]))) = F + -1
	Fn2197(m, g)
	a = m.M
	c = g
d:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(12))
	o = *(*int32)(unsafe.Add(a, _consts[8]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	i = c + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = i
	s = c + -4
	G = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | G&3
	t = o + 3824
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = i
	d = c
e:
	if d == 0 {
		goto f
	}
	if b == 0 {
		goto a
	}
	if b == 20198636 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < u {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = u + 1
g:
	e = *(*int32)(unsafe.Add(a, uint32(b+20)))
	if e == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < v {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = v + 1
b:
	w = d + 16
	*(*int32)(unsafe.Add(a, uint32(w))) = j
	if e != 0 {
		goto h
	}
	x = 20198636
i:
	y = x
	z = w
j:
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = A + 1
k:
	B = y
	l = z
	C = b
l:
	*(*int32)(unsafe.Add(a, uint32(l+8))) = B
	*(*int32)(unsafe.Add(a, uint32(l+4))) = C
f:
	return d
m:
	d = 0
	goto e
c:
	n = Fn4222(m, 20216096, 3)
	a = m.M
	if n != 0 {
		c = n
		goto d
	}
	goto m
a:
	h = 20198636
	k = d + 16
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	if b == 0 {
		B = h
		l = k
		C = h
		goto l
	}
	y = h
	z = k
	goto j
h:
	x = e
	goto i
}
func Fn4193(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, o, d, e, G, H, p, b, q, r, s, t, h, u, I int32
	var v, J, i, w, x, f, g, K, L, y, c, z, A, B, C, j int32
	var D, N, E, O, k int32
	var F int64
	l = Fn2359(m, 1, 848)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l1+3804))) = l
	if l == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795694
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
		return
	}
	n = 0
	o = 0
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	e = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9])))
	if e == o {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[9]))) = G
	H = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[10]))) = H + -1
	Fn2197(m, e)
	a = m.M
	b = e
b:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = h
	u = b + -4
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | I&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = n
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	v = q + 3824
	J = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = J + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = h
	i = b
c:
	*(*int32)(unsafe.Add(a, uint32(l1+3816))) = i
	if i != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795694
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
e:
	i = o
	goto c
a:
	p = Fn4220(m, 20187664)
	a = m.M
	if p == 0 {
		goto e
	}
	b = p
	goto b
d:
	w = 0
	x = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	g = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9])))
	if g == x {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[9]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[10]))) = L + -1
	Fn2197(m, g)
	a = m.M
	c = g
g:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = 0
	z = *(*int32)(unsafe.Add(a, _consts[8]))
	A = *(*int32)(unsafe.Add(a, uint32(z+3836)))
	B = A + 4
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	j = c + -8
	*(*int32)(unsafe.Add(a, uint32(C))) = j
	D = c + -4
	N = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = C | N&3
	*(*int32)(unsafe.Add(a, uint32(c+16))) = w
	*(*int32)(unsafe.Add(a, uint32(c+8))) = w
	E = z + 3824
	O = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = A
	*(*int32)(unsafe.Add(a, uint32(B))) = j
	k = c
h:
	*(*int32)(unsafe.Add(a, uint32(l1+3820))) = k
	if k != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16952822
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16795694
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	return
j:
	k = x
	goto h
f:
	y = Fn4220(m, 20187664)
	a = m.M
	if y == 0 {
		goto j
	}
	c = y
	goto g
i:
	F = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = F
	*(*int64)(unsafe.Add(a, uint32(l0))) = F
	return
}
func Fn4264(m *base.Module, l0 int32) {
	a := m.M
	var b, B, C, k, D, E, g, c, l, i, d, n, o, p, q, r int32
	var s, F, t, G, H, h, e, u, j, f, v, w, x, y, z, A int32
	var I, J, K, L, N int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if B == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if C < 0 {
		goto c
	}
	k = b + 16
	D = *(*int32)(unsafe.Add(a, uint32(k)))
	if D == 0 {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if E == 0 {
		goto a
	}
	g = b + 28
e:
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == c {
		goto f
	}
	l = c
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = l
	if c != c {
		goto e
	}
	i = b + 24
h:
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == d {
		goto i
	}
	n = d
j:
	*(*int32)(unsafe.Add(a, uint32(i))) = n
	if d != d {
		goto h
	}
	o = 0
	Fn12491(m, i, -1, o)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if p&2147483647 == o {
		goto a
	}
	q = p
k:
	r = 0
	Fn12490(m, g, r, q, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if s&2147483647 != 0 {
		q = s
		goto k
	}
a:
	F = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if 128 < F {
		goto l
	}
	t = b + 88
	G = *(*int32)(unsafe.Add(a, uint32(t)))
	if G == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if H == 0 {
		goto b
	}
	h = b + 100
m:
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	if e == e {
		goto n
	}
	u = e
o:
	*(*int32)(unsafe.Add(a, uint32(h))) = u
	if e != e {
		goto m
	}
	j = b + 96
p:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	if f == f {
		goto q
	}
	v = f
r:
	*(*int32)(unsafe.Add(a, uint32(j))) = v
	if f != f {
		goto p
	}
	w = 0
	Fn12491(m, j, -1, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(h)))
	if x&2147483647 == w {
		goto b
	}
	y = x
s:
	z = 0
	Fn12490(m, h, z, y, z)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if A&2147483647 != 0 {
		y = A
		goto s
	}
b:
	I = *(*int32)(unsafe.Add(a, uint32(b+136)))
	if 128 < I {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b+8))) = -1
d:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 0
c:
	return
t:
	L = *(*int32)(unsafe.Add(a, _consts[42]))
	N = Fn12625(m, L)
	a = m.M
	Fn4723(m, N, 1, 16893450, 16953047, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	J = *(*int32)(unsafe.Add(a, _consts[42]))
	K = Fn12625(m, J)
	a = m.M
	Fn4723(m, K, 1, 16893450, 16953184, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	l = c | -2147483648
	goto g
i:
	n = d + 1
	goto j
n:
	u = e | -2147483648
	goto o
q:
	v = f + 1
	goto r
}
func Fn4276(m *base.Module, l0 int32) {
	a := m.M
	var I, J, aB, aC, K, aD, aE, aF, f, y, b, z, L, g, N, O int32
	var P, aG, Q, aH, A, o, aI, R, p, aJ, S, T, q, aK, aL, aM int32
	var aN, U, aO, aP, aQ, aR, V, aS, aT, W, aU, X, j, Y, r, aV int32
	var aW, Z, k, aX, aY, aZ, B, aa, d, a0, C, ab, s, ac, ad, ae int32
	var af, a1, a2, ag, a3, h, D, c, E, ah, i, ai, aj, ak, a4, al int32
	var a5, F, t, a6, am, u, a7, an, ao, v, a8, a9, ba, bb, ap, bc int32
	var bd, be, bf, aq, bg, bh, ar, bi, as, l, at, w, bj, bk, au, n int32
	var bl, bm, bn, G, av, e, bo, H, aw, x, ax, ay, az, aA, bp int32
	_, _, _, _, _, _, _, _ = aI, aJ, aV, aZ, a6, a7, bj, bn
	I = l0 + 8
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	aB = Fn5115(m)
	a = m.M
	aC = *(*int32)(unsafe.Add(a, _consts[71]))
	if aB == aC {
		goto j
	}
	ag = J + 24
g:
	a3 = m.G0
	h = a3 - 16
	m.G0 = h
	D = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = D + 20
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if E != 0 {
		goto k
	}
	ah = 1
l:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ah)
	i = D + 16
	if E == 0 {
		goto m
	}
	Fn4610(m, c)
	a = m.M
m:
	ai = *(*int32)(unsafe.Add(a, uint32(i)))
	if ai == 0 {
		goto n
	}
	aj = 12
	ak = ai + aj
	a4 = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = a4 | 4
	al = l0 + aj
	a5 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = a5 & -5
	F = 0
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a6 = base.B2i32(t == 1)
	if t == 1 {
		goto o
	}
	am = t
p:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(am)
	if t == 1 {
		l = F
		goto c
	}
	Fn4611(m, c)
	a = m.M
	l = F
c:
	m.G0 = h + 16
	if -1 < l {
		goto q
	}
	at = l0 + 88
	w = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(at))) = 0
	bj = 0
	bk = m.G0
	au = 16
	n = bk - au
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n))) = 16961234
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 1017
	bl = *(*int32)(unsafe.Add(a, _consts[4]))
	bm = *(*int32)(unsafe.Add(a, _consts[7]))
	bn = Fn4108(m, bl, bm, 16879944, n)
	a = m.M
	m.G0 = n + au
	if w == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	av = G + 88
	e = *(*int32)(unsafe.Add(a, uint32(av)))
	if e != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(av))) = w
h:
	Fn4836(m, l0, 1)
	a = m.M
q:
	bp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 0 < bp {
		goto g
	}
s:
	return
j:
	K = J + 24
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	aE = *(*int32)(unsafe.Add(a, _consts[72]))
	if aD != aE {
		ag = K
		goto g
	}
t:
	aF = m.G0
	f = aF - 16
	m.G0 = f
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = y + 20
	z = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if z != 0 {
		goto u
	}
	L = 1
v:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(L)
	g = y + 16
	if z == 0 {
		goto w
	}
	Fn4610(m, b)
	a = m.M
w:
	N = *(*int32)(unsafe.Add(a, uint32(g)))
	if N == 0 {
		goto x
	}
	O = 12
	P = N + O
	aG = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = aG | 4
	Q = l0 + O
	aH = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aH & -5
	A = 0
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aI = base.B2i32(o == 1)
	if o == 1 {
		goto y
	}
	R = o
z:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(R)
	if o == 1 {
		j = A
		goto d
	}
	Fn4611(m, b)
	a = m.M
	j = A
d:
	m.G0 = f + 16
	if -1 < j {
		goto A
	}
	Y = l0 + 88
	r = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 0
	aV = 0
	aW = m.G0
	Z = 16
	k = aW - Z
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k))) = 16961234
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 1017
	aX = *(*int32)(unsafe.Add(a, _consts[4]))
	aY = *(*int32)(unsafe.Add(a, _consts[7]))
	aZ = Fn4108(m, aX, aY, 16879944, k)
	a = m.M
	m.G0 = k + Z
	if r == 0 {
		goto b
	}
	B = *(*int32)(unsafe.Add(a, _consts[4]))
	aa = B + 88
	d = *(*int32)(unsafe.Add(a, uint32(aa)))
	if d != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(aa))) = r
i:
	Fn4836(m, l0, 1)
	a = m.M
A:
	a1 = *(*int32)(unsafe.Add(a, _consts[73]))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)))
	if 0 < a1+a2 {
		goto t
	}
	goto s
u:
	L = z
	goto v
x:
	*(*int32)(unsafe.Add(a, uint32(g))) = l0
	p = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	aJ = base.B2i32(p == 1)
	if p == 1 {
		goto C
	}
	S = p
D:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(S)
	if p == 1 {
		goto E
	}
	Fn4611(m, b)
	a = m.M
E:
	T = 12
	q = l0 + T
	aK = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aK & -5
	aL = Fn4278(m, g, f+T)
	a = m.M
	if aL == 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = aM | 4
	j = -1
	goto d
y:
	R = A
	goto z
C:
	S = 0
	goto D
F:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aN < 1 {
		goto G
	}
	U = l0 + 12
	aO = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = aO | 4
G:
	aP = Fn4829(m)
	a = m.M
	if aP == 0 {
		goto e
	}
	aQ = Fn4809(m)
	a = m.M
	if y != aQ {
		goto e
	}
	aR = Fn4278(m, 20244980, f+12)
	a = m.M
	if aR == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	V = l0 + 12
	aS = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aS | 4
	j = -1
	goto d
e:
	X = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = X
	j = X
	goto d
H:
	aT = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if aT < 1 {
		goto e
	}
	W = l0 + 12
	aU = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aU | 4
	goto e
b:
	goto i
B:
	a0 = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if a0 == 0 {
		goto I
	}
	C = B + 88
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(C))) = ab
	Fn1104(m, d, r)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	if s == ab {
		goto b
	}
	ac = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ac {
		goto b
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ad
	if ad != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
	goto i
I:
	*(*int32)(unsafe.Add(a, uint32(B+88))) = r
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < ae {
		goto b
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = af
	if af != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
k:
	ah = E
	goto l
n:
	*(*int32)(unsafe.Add(a, uint32(i))) = l0
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	a7 = base.B2i32(u == 1)
	if u == 1 {
		goto J
	}
	an = u
K:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(an)
	if u == 1 {
		goto L
	}
	Fn4611(m, c)
	a = m.M
L:
	ao = 12
	v = l0 + ao
	a8 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = a8 & -5
	a9 = Fn4278(m, i, h+ao)
	a = m.M
	if a9 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	ba = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = ba | 4
	l = -1
	goto c
o:
	am = F
	goto p
J:
	an = 0
	goto K
M:
	bb = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bb < 1 {
		goto N
	}
	ap = l0 + 12
	bc = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bc | 4
N:
	bd = Fn4829(m)
	a = m.M
	if bd == 0 {
		goto f
	}
	be = Fn4809(m)
	a = m.M
	if D != be {
		goto f
	}
	bf = Fn4278(m, 20244980, h+12)
	a = m.M
	if bf == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	aq = l0 + 12
	bg = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = bg | 4
	l = -1
	goto c
f:
	as = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = as
	l = as
	goto c
O:
	bh = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if bh < 1 {
		goto f
	}
	ar = l0 + 12
	bi = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = bi | 4
	goto f
a:
	goto h
r:
	bo = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if bo == 0 {
		goto P
	}
	H = G + 88
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(H))) = aw
	Fn1104(m, e, w)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	if x == aw {
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < ax {
		goto a
	}
	ay = ax + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = ay
	if ay != 0 {
		goto a
	}
	Fn2144(m, x)
	a = m.M
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(G+88))) = w
	az = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < az {
		goto a
	}
	aA = az + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = aA
	if aA != 0 {
		goto a
	}
	Fn2144(m, e)
	a = m.M
	goto a
}
func Fn4325(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var x, ag, b, ah, p, y, ai, aj, ak, al, h, am, k, z, A, d int32
	var e, an, ao, B, ap, aq, ar, as, at, au, C, D, q, E, F, G int32
	var r, s, av, aw, H, I, i, J, t, ax, u, ay, c, l, K, L int32
	var N, O, P, Q, R, S, T, U, V, W, X, az, n, Y, aA, Z int32
	var aa, aB, aC, ab, f, ac, j, v, ad, o, ae, af, w, g int32
	x = 0
	ag = m.G0
	b = ag - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	ah = m.G0
	p = ah - 16
	m.G0 = p
	y = 4
	ai = *(*int32)(unsafe.Add(a, uint32(l1+y)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&y != 0 {
		goto h
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, al, 16924280)
	a = m.M
	i = ak
c:
	m.G0 = p + 16
	if i == 0 {
		g = x
		goto a
	}
	J = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = J
	t = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ax = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if ax != 0 {
		goto i
	}
	j = 1
d:
	switch j {
	default:
		g = J
	case 1:
		goto j
	case 2:
		goto k
	}
a:
	m.G0 = b + 32
	return g
h:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	am = Fn4245(m, 16797906, h, 1, 2)
	a = m.M
	if am == 0 {
		i = 0
		goto c
	}
	k = 1
	if h < k {
		i = k
		goto c
	}
	z = h & 3
	if uint32(h) < 4 {
		E = 0
		F = b
		goto l
	}
	A = 0
	d = l1 + 28
	e = b
m:
	an = *(*int32)(unsafe.Add(a, uint32(e)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	B = 4
	ap = *(*int32)(unsafe.Add(a, uint32(e+B)))
	aq = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	ar = *(*int32)(unsafe.Add(a, uint32(e+8)))
	as = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	at = *(*int32)(unsafe.Add(a, uint32(e+12)))
	au = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	C = 16
	D = e + C
	q = A + B
	if h&2147483644 != q {
		A = q
		d = d + C
		e = D
		goto m
	}
	if z == 0 {
		i = k
		goto c
	}
	E = q
	F = D
l:
	G = z
	r = E<<2 + l1 + 16
	s = F
n:
	av = *(*int32)(unsafe.Add(a, uint32(s)))
	aw = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(av))) = aw
	H = 4
	I = G + -1
	if I != 0 {
		G = I
		r = r + H
		s = s + H
		goto n
	}
	i = k
	goto c
e:
	*(*int32)(unsafe.Add(a, uint32(w))) = af + 1
	g = w
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if o != 0 {
		goto o
	}
	g = 20198636
	goto a
k:
	v = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(v)))
	if ad < 1073741824 {
		af = ad
		w = v
		goto e
	}
	g = v
	goto a
i:
	u = Fn2165(m, t)
	a = m.M
	if u == -1 {
		j = 0
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = ay
	l = 0
p:
	K = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if K != 20235928 {
		goto q
	}
	L = 1
	N = *(*int32)(unsafe.Add(a, uint32(c+12)))
	O = L << (uint(int32(uint32(u)>>(uint(l)%32))) % 32)
	if N&O == 0 {
		f = L
		goto b
	}
	P = c + base.I32_popcnt(N&int32(int64(O)+int64(int32(-1))))<<3
	Q = *(*int32)(unsafe.Add(a, uint32(P+20)))
	R = *(*int32)(unsafe.Add(a, uint32(P+16)))
	if R == 0 {
		ac = Q
		goto f
	}
	S = 0
	T = Fn2162(m, t, R, 2)
	a = m.M
	if T < S {
		f = S
		goto b
	}
	U = 1
	if T == U {
		ab = Q
		goto g
	}
	f = U
b:
	j = f
	goto d
f:
	c = ac
	l = l + 5
	goto p
g:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = ab
	f = 2
	goto b
q:
	if K != 20235716 {
		goto r
	}
	V = *(*int32)(unsafe.Add(a, uint32(c+int32(uint32(u)>>(uint(l)%32))&31<<2+8)))
	if V != 0 {
		ac = V
		goto f
	}
	j = 1
	goto d
r:
	W = 1
	X = c + 8
	az = *(*int32)(unsafe.Add(a, uint32(X)))
	if az < W {
		f = W
		goto b
	}
	n = c + 20
	Y = 0
s:
	aA = *(*int32)(unsafe.Add(a, uint32(n+-4)))
	Z = Fn2162(m, t, aA, 2)
	a = m.M
	if 0 <= Z {
		goto t
	}
	j = 0
	goto d
u:
	aC = *(*int32)(unsafe.Add(a, uint32(n)))
	ab = aC
	goto g
t:
	if Z == 1 {
		goto u
	}
	aa = Y + 2
	aB = *(*int32)(unsafe.Add(a, uint32(X)))
	if aa < aB {
		n = n + 8
		Y = aa
		goto s
	}
	f = 1
	goto b
o:
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741824 <= ae {
		g = o
		goto a
	}
	af = ae
	w = o
	goto e
}
func Fn4442(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var j, f, G, k, b, l, n, o, H, I, J, p, K, L, N, O int32
	var g, c, q, r, s, t, u, h, v, d, P, w, Q, R, e, x int32
	var y, z, A, B, i, C, D, S, E, F int32
	_ = O
	j = l0 + 80
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	G = m.G0
	k = 16
	b = G - k
	m.G0 = b
	l = 4
	n = *(*int32)(unsafe.Add(a, uint32(l1+l)))
	o = *(*int32)(unsafe.Add(a, uint32(f+l)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if H&k == 0 {
		goto d
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(n+87))))
	if I&16 == 0 {
		goto d
	}
	if f != l1 {
		goto g
	}
	g = 0
e:
	m.G0 = b + 16
	if g != 0 {
		goto f
	}
	c = *(*int32)(unsafe.Add(a, uint32(j)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < q {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = q + 1
h:
	*(*int32)(unsafe.Add(a, uint32(l0+80))) = l2
	if c == 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	t = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = *(*int32)(unsafe.Add(a, uint32(t+8)))
	if u < 1 {
		goto f
	}
	h = t + 16
	v = u
i:
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if P != 20157512 {
		goto b
	}
	w = d + 80
	Q = *(*int32)(unsafe.Add(a, uint32(w)))
	R = Fn3167(m, Q, l1)
	a = m.M
	if R != 0 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(w)))
	x = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = x + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d+80))) = l2
	if e == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto c
	}
	Fn2144(m, e)
	a = m.M
c:
	A = *(*int32)(unsafe.Add(a, uint32(d+12)))
	B = *(*int32)(unsafe.Add(a, uint32(A+8)))
	if B < 1 {
		goto b
	}
	i = A + 16
	C = B
k:
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	S = *(*int32)(unsafe.Add(a, uint32(D+4)))
	if S != 20157512 {
		goto l
	}
	Fn4442(m, D, l1, l2)
	a = m.M
l:
	E = C + -1
	if E != 0 {
		i = i + 4
		C = E
		goto k
	}
b:
	F = v + -1
	if F != 0 {
		h = h + 4
		v = F
		goto i
	}
f:
	return
d:
	p = 12
	K = *(*int32)(unsafe.Add(a, uint32(n+p)))
	L = *(*int32)(unsafe.Add(a, uint32(o+p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = K
	N = *(*int32)(unsafe.Add(a, _consts[1]))
	O = Fn4103(m, N, 16856136, b)
	a = m.M
	g = -1
	goto e
g:
	J = Fn3168(m, f, l1)
	a = m.M
	g = J
	goto e
}
func Fn4497(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, c, k, g, l, n, o, h, p, q, d, r, s, t, e, i int32
	var f, u, j, v int32
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0+l1<<1+128))))
	c = b & 255
	if uint32(c) < 233 {
		f = c
		goto a
	}
	switch b&255 + -253 {
	case 0:
		goto b
	case 1:
		goto c
	default:
		d = c
	}
d:
	if d != 237 {
		e = d
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	s = *(*int32)(unsafe.Add(a, uint32(r+76)))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s+l1))))
	e = t
e:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(e)+uint32(_consts[75]))))
	if i != 0 {
		j = i
		goto f
	}
	f = e
a:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(f)+uint32(_consts[74]))))
	j = u
f:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(j&255)+uint32(_consts[76]))))
	return v + 1
b:
	o = *(*int32)(unsafe.Add(a, uint32(l0+112)))
	h = *(*int32)(unsafe.Add(a, uint32(o+68)))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h+l1*p+1))))
	d = q
	goto d
c:
	k = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	g = 8
	l = *(*int32)(unsafe.Add(a, uint32(k+int32(uint32(b)>>(uint(g)%32))<<2+g)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l+16))))
	f = n
	goto a
}
func Fn4520(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, k, e, l, n, o, c, p, q, r, g, s, t, u, f int32
	var v, h, w, i, x, y, z, d int32
	_, _ = r, z
	j = m.G0
	b = j - 32
	m.G0 = b
	k = m.G0
	e = k - 16
	m.G0 = e
	l = Fn1653(m, l1, e+12)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if n == 0 {
		c = l
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, o, 16791302)
	a = m.M
	c = -1
b:
	m.G0 = e + 16
	if c == -1 {
		goto c
	}
	if uint32(c) < 6 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = Fn4103(m, q, 17038325, b+16)
	a = m.M
	d = p
a:
	m.G0 = b + 32
	return d
c:
	f = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	h = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if h == f {
		i = f
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = w
e:
	if i != 0 {
		d = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -1
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	z = Fn4103(m, y, 17038325, b)
	a = m.M
	d = x
	goto a
d:
	g = 0
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(s+c<<2)+uint32(_consts[77])))
	if t == g {
		goto f
	}
	u = Fn4514(m, c)
	a = m.M
	if u < 0 {
		d = g
		goto a
	}
f:
	d = 20198636
	goto a
}
func Fn4534(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, f, i, L, N, s, b, t, u, v, w, x, l, y, O, z int32
	var P, c, n, o, A, Q, d, R, e, B, S, p, T, U, V, q int32
	var C, D, W, g, r, E, F, j, G, H, I, J, K, k int32
	h = 0
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78])))
	if i == h {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[78]))) = L
	N = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[79]))) = N + -1
	Fn2197(m, i)
	a = m.M
	b = i
g:
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[8]))
	v = *(*int32)(unsafe.Add(a, uint32(u+3836)))
	w = v + 4
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(x))) = l
	y = b + -4
	O = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = x | O&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = t
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = t
	z = u + 3824
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = P + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = v
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	c = b
h:
	if c == 0 {
		k = h
		goto a
	}
	n = f + 114036
	o = -64
i:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if A == 0 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(o)+uint32(_consts[80])))
	d = Fn1648(m, A)
	a = m.M
	R = m.G0
	e = R - 16
	m.G0 = e
	B = Fn3052(m, Q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = B
	if B != 0 {
		goto j
	}
	j = -1
b:
	m.G0 = e + 16
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = H
	if H != 0 {
		goto d
	}
	Fn2144(m, d)
	a = m.M
d:
	if -1 < j {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < I {
		k = h
		goto a
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	if J != 0 {
		k = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	return 0
a:
	return k
f:
	s = Fn4220(m, 20190240)
	a = m.M
	if s != 0 {
		b = s
		goto g
	}
	Fn1777(m, 20193444)
	a = m.M
	c = 0
	goto h
k:
	k = c
	goto a
c:
	K = o + 4
	if K != 0 {
		n = n + 1
		o = K
		goto i
	}
	goto k
j:
	S = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, S, e+12)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(p+87))))
	if T&32 != 0 {
		goto l
	}
	if p == 20193232 {
		goto m
	}
	U = Fn2627(m, p, 20193232)
	a = m.M
	if U == 0 {
		goto n
	}
m:
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, V, 16792923)
	a = m.M
	g = -1
e:
	r = *(*int32)(unsafe.Add(a, uint32(e)+12))
	E = *(*int32)(unsafe.Add(a, uint32(r)))
	if 1073741823 < E {
		j = g
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(r))) = F
	if F != 0 {
		j = g
		goto b
	}
	Fn2144(m, r)
	a = m.M
	j = g
	goto b
l:
	q = *(*int32)(unsafe.Add(a, uint32(e)+12))
	C = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = C + 1
o:
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = D + 1
p:
	W = Fn1792(m, c, q, d)
	a = m.M
	g = W
	goto e
n:
	Fn4147(m, 16960634, 2799)
	a = m.M
	g = -1
	goto e
}
func Fn4538(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, l, c, f, d, g, n, h, i, j, k, e int32
	b = 0
	l = m.G0
	c = l - 16
	m.G0 = c
	f = Fn1648(m, l0)
	a = m.M
	if f == b {
		e = b
		goto a
	}
	d = Fn1648(m, l1)
	a = m.M
	if d == 0 {
		goto b
	}
	g = Fn1648(m, l2)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = f
	n = Fn2577(m, c+4, 3)
	a = m.M
	e = n
a:
	m.G0 = c + 16
	return e
b:
	h = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < h {
		goto c
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = i
	if i != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	if d == 0 {
		e = b
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		e = b
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		e = b
		goto a
	}
	Fn2144(m, d)
	a = m.M
	e = b
	goto a
}
func Fn4540(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var C, b, o, c, p, d, q, r, s, D, t, E, e, u, k, v int32
	var F, f, G, w, g, x, h, i, H, j, l, y, z, n, A, I int32
	var J, B int32
	_, _, _ = E, G, H
	C = m.G0
	b = C - 16
	m.G0 = b
	o = l0 + 28
	c = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 42949672964
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = c
	p = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	if d != 0 {
		goto c
	}
	q = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if l1 < q {
		goto d
	}
	r = l1
e:
	s = r + q
	D = *(*int32)(unsafe.Add(a, uint32(b+8)))
	t = Fn2363(m, s, D)
	a = m.M
	if t != 0 {
		h = t
		i = s
		goto a
	}
	E = Fn4137(m)
	a = m.M
	j = -1
b:
	if j == -1 {
		B = -1
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(p))) = l
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(o))) = y
	if y <= c {
		goto g
	}
	z = c
	n = l + c<<2
h:
	*(*int32)(unsafe.Add(a, uint32(n))) = -111
	A = z + 1
	I = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if A < I {
		z = A
		n = n + 4
		goto h
	}
g:
	J = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	*(*int32)(unsafe.Add(a, uint32(l+l1<<2))) = J
	B = 0
f:
	m.G0 = b + 16
	return B
i:
	H = Fn4137(m)
	a = m.M
	j = -1
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	j = 0
	goto b
c:
	e = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if l1 < e {
		h = d
		i = e
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b+8)))
	k = u * e
	v = e << 1
	if l1 < v {
		f = v
		goto j
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+12)))
	f = F + l1
j:
	if -1 < k {
		goto k
	}
	G = Fn4137(m)
	a = m.M
	j = -1
	goto b
d:
	r = 0
	goto e
k:
	w = f * u
	g = Fn2364(m, d, w)
	a = m.M
	if g == 0 {
		goto i
	}
	x = w - k
	if x == 0 {
		h = g
		i = f
		goto a
	}
	base.MemoryFill(m, g+k, int32(0), x)
	h = g
	i = f
	goto a
}
func Fn4572(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, d, F, G, h, i, H, j, b, k, l, c, I, n, J, K int32
	var o, L, p, N, q, O, r, P, s, Q, t, R, u, S, v, T int32
	var w, U, x, V, y, W, z, X, A, Y, B, C, f, D, g, Z int32
	var e int32
	E = m.G0
	d = E - 16
	m.G0 = d
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	h = G & -2
	i = d + 12
	H = m.G0
	j = H - 16
	m.G0 = j
	b = *(*int32)(unsafe.Add(a, uint32(h+112)))
	if b != 0 {
		goto c
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	C = k
d:
	m.G0 = j + 16
	if 0 <= C {
		goto e
	}
	e = -1
a:
	m.G0 = d + 16
	return e
e:
	f = *(*int32)(unsafe.Add(a, uint32(d)+12))
	D = f & 64
	if l1 == 0 {
		goto f
	}
	if D == 0 {
		goto g
	}
	e = 0
	goto a
c:
	l = 0
	c = 128
	I = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	if c&I != 0 {
		goto h
	}
	n = l
i:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b+2))))
	if c&K != 0 {
		goto j
	}
	o = 0
k:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(b+3))))
	if c&L != 0 {
		goto l
	}
	p = 0
m:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(b+4))))
	if c&N != 0 {
		goto n
	}
	q = 0
o:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b+5))))
	if c&O != 0 {
		goto p
	}
	r = 0
q:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(b+6))))
	if c&P != 0 {
		goto r
	}
	s = 0
s:
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(b+7))))
	if c&Q != 0 {
		goto t
	}
	t = 0
u:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(b+8))))
	if c&R != 0 {
		goto v
	}
	u = 0
w:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b+9))))
	if c&S != 0 {
		goto x
	}
	v = 0
y:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(b+10))))
	if c&T != 0 {
		goto z
	}
	w = 0
A:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(b+11))))
	if c&U != 0 {
		goto B
	}
	x = 0
C:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+12))))
	if c&V != 0 {
		goto D
	}
	y = 0
E:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(b+13))))
	if c&W != 0 {
		goto F
	}
	z = 0
G:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(b+14))))
	if c&X != 0 {
		goto H
	}
	A = 0
I:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b+15))))
	if c&Y != 0 {
		goto J
	}
	B = 0
K:
	*(*int32)(unsafe.Add(a, uint32(i))) = n | int32(uint32(J)>>7)&1 | o | p | q | r | s | t | u | v | w | x | y | z | A | B
	C = l
	goto d
h:
	n = 2
	goto i
j:
	o = 4
	goto k
l:
	p = 8
	goto m
n:
	q = 16
	goto o
p:
	r = 32
	goto q
r:
	s = 64
	goto s
t:
	t = 128
	goto u
v:
	u = 256
	goto w
x:
	v = 512
	goto y
z:
	w = 1024
	goto A
B:
	x = 2048
	goto C
D:
	y = 4096
	goto E
F:
	z = 8192
	goto G
H:
	A = 16384
	goto I
J:
	B = 32768
	goto K
b:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = g
	Z = Fn4512(m, h, 7, g)
	a = m.M
	e = Z
	goto a
f:
	if D != 0 {
		goto L
	}
	e = 0
	goto a
g:
	g = f | 64
	goto b
L:
	g = f & -65
	goto b
}
func Fn4576(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, c, e, f, d, g, h, i, j int32
	b = Fn2147(m, 20238208)
	a = m.M
	if b != 0 {
		*(*int32)(unsafe.Add(a, uint32(b+12))) = l2
		*(*int32)(unsafe.Add(a, uint32(b+8))) = l1
		c = Fn4515(m, l0, l3, b)
		a = m.M
		if c == 0 {
		} else {
			e = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < e {
			} else {
				f = e + -1
				*(*int32)(unsafe.Add(a, uint32(c))) = f
				if f != 0 {
				} else {
					Fn2144(m, c)
					a = m.M
				}
			}
		}
		if l4 < 0 {
		} else {
			d = Fn4515(m, l0, l4, b)
			a = m.M
			if d == 0 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(d)))
				if 1073741823 < g {
				} else {
					h = g + -1
					*(*int32)(unsafe.Add(a, uint32(d))) = h
					if h != 0 {
					} else {
						Fn2144(m, d)
						a = m.M
					}
				}
			}
		}
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
			} else {
				Fn2144(m, b)
				a = m.M
			}
		}
		return 0
	}
	return -1
}
func Fn4578(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, q, r, e, s, f, c, g, t, u, h, v, i, j, k, b int32
	var w, x, l, y, z, A, B, n, o, p int32
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	q = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if q == 0 {
		return 20198636
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	e = 0
	s = *(*int32)(unsafe.Add(a, _consts[4]))
	f = *(*int32)(unsafe.Add(a, uint32(s+56)))
	if f == e {
		b = e
		goto a
	}
	c = f
d:
	g = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < g {
		goto e
	}
	if g == 1 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(c+28)))
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	h = u & -2
	v = *(*int32)(unsafe.Add(a, uint32(h+120)))
	if uint32(h+v<<1+128) <= uint32(t) {
		goto b
	}
e:
	i = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if i != 0 {
		c = i
		goto d
	}
	b = e
a:
	if b == 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[7]))
		Fn4116(m, x, 17009383)
		a = m.M
		return w
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
f:
	y = *(*int32)(unsafe.Add(a, uint32(d+80)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	A = *(*int32)(unsafe.Add(a, uint32(d+72)))
	B = m.T0[A].(func(*base.Module, int32, int32, int32, int32) int32)(m, y, b, z, r)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	if o != 0 {
		goto c
	}
	Fn2144(m, b)
	a = m.M
c:
	if B != 0 {
		goto g
	}
	p = 20198636
h:
	return p
b:
	j = *(*int32)(unsafe.Add(a, uint32(c+24)))
	if j != 0 {
		b = j
		goto a
	}
	k = Fn4187(m, c)
	a = m.M
	if k != 0 {
		b = k
		goto a
	}
	Fn4127(m)
	a = m.M
	b = 0
	goto a
g:
	p = 0
	goto h
}
func Fn4608(m *base.Module, l0 int32) {
	a := m.M
	var l, d, n, o, p, f, q, r, s, g, h, e, t, i, j, c int32
	var b, u, k, v, w, x, y int32
	var z, A int64
	_, _, _ = q, t, u
	l = m.G0
	d = l - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[81]))
	if n != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 1
	o = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if o != 0 {
		goto d
	}
	p = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(p)
d:
	f = 20244208
	q = Fn12477(m, f)
	a = m.M
	r = Fn12478(m, f, 20130272)
	a = m.M
	if r != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = f
a:
	s = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	z = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	m.G0 = d + 16
	A = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if z != A {
		goto e
	}
	g = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = h + -1
b:
	return
e:
	x = *(*int32)(unsafe.Add(a, _consts[42]))
	y = Fn12625(m, x)
	a = m.M
	Fn4723(m, y, 1, 16895892, 16955804, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	t = base.B2i32(e == 1)
	if e == 1 {
		goto g
	}
	i = e
h:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(i)
	if e == 1 {
		goto b
	}
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if j&1 == 0 {
		goto c
	}
	c = j
i:
	if c&2 == 0 {
		goto j
	}
	Fn4674(m, l0, 1904, l0)
	a = m.M
	return
g:
	i = 0
	goto h
c:
	v = *(*int32)(unsafe.Add(a, _consts[42]))
	w = Fn12625(m, v)
	a = m.M
	Fn4723(m, w, 1, 16895877, 16953874, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c
j:
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	u = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	k = b
m:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	if b == c&255 {
		goto b
	}
	if b&1 != 0 {
		c = b
		goto i
	}
	goto k
l:
	k = 0
	goto m
}
func Fn4609(m *base.Module, l0 int32) int32 {
	a := m.M
	var p, d, q, r, s, g, t, u, v, h, i, j, e, w, k, l int32
	var c, n, b, x, o, y, z, f int32
	var A, B int64
	_, _, _ = t, w, x
	p = m.G0
	d = p - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, _consts[81]))
	if q != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[81])) = 1
	r = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	if r != 0 {
		goto d
	}
	s = 1
	*(*uint8)(unsafe.Add(a, _consts[82])) = uint8(s)
d:
	g = 20244208
	t = Fn12477(m, g)
	a = m.M
	u = Fn12478(m, g, 20130272)
	a = m.M
	if u != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[83])) = g
b:
	v = Fn12488(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	A = int64(*(*uint32)(unsafe.Add(a, uint32(d)+12)))
	m.G0 = d + 16
	B = *(*int64)(unsafe.Add(a, uint32(l0+8)))
	if A != B {
		f = -1
		goto a
	}
	h = l0 + 16
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	if i == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = i + -1
f:
	f = 0
a:
	return f
e:
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = 0
	j = 0
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = base.B2i32(e == 1)
	if e == 1 {
		goto g
	}
	k = e
h:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	if e == 1 {
		f = j
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l&1 == 0 {
		goto c
	}
	c = l
i:
	if c&2 == 0 {
		goto j
	}
	Fn4674(m, l0, 1904, l0)
	a = m.M
	goto f
g:
	k = j
	goto h
c:
	y = *(*int32)(unsafe.Add(a, _consts[42]))
	z = Fn12625(m, y)
	a = m.M
	Fn4723(m, z, 1, 16895877, 16953874, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto c
j:
	n = 0
	b = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	x = base.B2i32(b == c&255)
	if b == c&255 {
		goto l
	}
	o = b
m:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(o)
	if b == c&255 {
		f = n
		goto a
	}
	if b&1 != 0 {
		c = b
		goto i
	}
	goto k
l:
	o = n
	goto m
}
func Fn4666(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var H, h, q, aA, I, J, K, L, i, k, N, r, s, aB, t, O int32
	var P, Q, c, j, g, R, S, u, aC, v, T, w, aD, aE, U, V int32
	var W, aF, aG, X, Y, Z, aH, aI, aa, x, ab, aJ, aK, ac, ad, y int32
	var aL, ae, af, aM, aN, ag, ah, z, aO, ai, aj, aP, aQ, ak, al, A int32
	var aR, B, am, aS, aT, an, d, b, ao, l, ap, aq, ar, aU, C, n int32
	var o, p, aV, as, D, E, aW, at, au, F, av, G, aX, aY, aw, f int32
	var e, ax, ay, az int32
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if H == 0 {
		J = l0
		goto g
	}
	h = l0 + 1
	q = H
h:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(q&255<<2)+uint32(_consts[84]))))
	if aA&8 == 0 {
		goto i
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if I != 0 {
		h = h + 1
		q = I
		goto h
	}
	J = h + 0
g:
	i = J
	k = 0
e:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if N != 0 {
		goto j
	}
	c = i
	j = 0
k:
	switch l2 {
	case 0:
		goto l
	default:
	case 2:
		goto m
	case 8:
		goto n
	case 16:
		goto o
	}
	if uint32(l2+-37) < 4294967261 {
		goto p
	}
	d = c
	b = l2
a:
	ao = d + -1
q:
	l = ao + 1
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ap == 48 {
		ao = l
		goto q
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[85]))))
	if uint32(b) <= uint32(aq) {
		au = l
		F = 0
		goto r
	}
	ar = b << 2
	aU = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[86])))
	C = l
	n = aU
	o = 0
	p = aq
s:
	if n < 1 {
		goto t
	}
	D = p + o*b
u:
	E = C + 1
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+uint32(_consts[85]))))
	if uint32(at) < uint32(b) {
		C = E
		n = n + -1
		o = D
		p = at
		goto s
	}
	au = E
	F = D
r:
	if l1 == 0 {
		f = F
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = au
	e = F
c:
	if e < 0 {
		goto v
	}
	if k != 0 {
		goto w
	}
	ax = e
x:
	return ax
i:
	K = q & 255
	L = base.B2i32(K == 45)
	switch K + -43 {
	case 0, 2:
		i = h
		k = L
		goto e
	default:
	}
	i = h + -1
	k = L
	goto e
v:
	ay = -2147483648
	if k&base.B2i32(e == ay) != 0 {
		az = ay
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 68
	az = 2147483647
y:
	return az
j:
	r = i
	s = N
z:
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(s&255<<2)+uint32(_consts[84]))))
	if aB&8 == 0 {
		P = r
		Q = s
		goto A
	}
	t = r + 1
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 0 {
		r = t
		s = O
		goto z
	}
	P = t
	Q = 0
A:
	c = P
	j = base.B2i32(Q&255 == 48)
	goto k
b:
	e = f
	goto c
p:
	aw = 0
	if l1 == aw {
		f = aw
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = c
	e = 0
	goto c
m:
	al = 2
	if j == 0 {
		d = c
		b = al
		goto a
	}
	A = c + 1
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aR|32 == 98 {
		goto B
	}
	d = A
	b = al
	goto a
n:
	ah = 8
	if j == 0 {
		d = c
		b = ah
		goto a
	}
	z = c + 1
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aO|32 == 111 {
		goto C
	}
	d = z
	b = ah
	goto a
o:
	ad = 16
	if j == 0 {
		d = c
		b = ad
		goto a
	}
	y = c + 1
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aL|32 == 120 {
		goto D
	}
	d = y
	b = ad
	goto a
l:
	if j == 0 {
		d = c
		b = 10
		goto a
	}
	g = c + 1
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch R + -66 {
	case 0, 32:
		goto E
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 14, 15, 16, 17, 18, 19, 20, 21, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 46, 47, 48, 49, 50, 51, 52, 53:
		v = g
		goto f
	case 13, 45:
		goto F
	case 22, 54:
		goto G
	default:
	}
	if R != 48 {
		v = g
		goto f
	}
	S = g
H:
	u = S + 1
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aC == 48 {
		S = u
		goto H
	}
	v = u
f:
	T = v + -1
I:
	w = T + 1
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[84]))))
	if aE&8 != 0 {
		T = w
		goto I
	}
	U = 0
	if l1 == U {
		f = U
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	e = 0
	goto c
E:
	x = 2
	ab = c + x
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+uint32(_consts[85]))))
	if uint32(aK) < uint32(x) {
		d = ab
		b = x
		goto a
	}
	ac = 0
	if l1 == ac {
		f = ac
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	e = 0
	goto c
F:
	Y = 8
	Z = c + 2
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[85]))))
	if uint32(aI) < uint32(Y) {
		d = Z
		b = Y
		goto a
	}
	aa = 0
	if l1 == aa {
		f = aa
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	e = 0
	goto c
G:
	V = 16
	W = c + 2
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+uint32(_consts[85]))))
	if uint32(aG) < uint32(V) {
		d = W
		b = V
		goto a
	}
	X = 0
	if l1 == X {
		f = X
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = g
	e = 0
	goto c
D:
	ae = 16
	af = c + 2
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+uint32(_consts[85]))))
	if uint32(aN) < uint32(ae) {
		d = af
		b = ae
		goto a
	}
	ag = 0
	if l1 == ag {
		f = ag
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	e = 0
	goto c
C:
	ai = 8
	aj = c + 2
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+uint32(_consts[85]))))
	if uint32(aQ) < uint32(ai) {
		d = aj
		b = ai
		goto a
	}
	ak = 0
	if l1 == ak {
		f = ak
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = z
	e = 0
	goto c
B:
	B = 2
	am = c + B
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[85]))))
	if uint32(aT) < uint32(B) {
		d = am
		b = B
		goto a
	}
	an = 0
	if l1 == an {
		f = an
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	e = 0
	goto c
d:
	if l1 == 0 {
		goto J
	}
	av = C + -1
K:
	G = av + 1
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[85]))))
	if uint32(aY) < uint32(b) {
		av = G
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
J:
	*(*int32)(unsafe.Add(a, _consts[21])) = 68
	f = -1
	goto b
t:
	if n < 0 {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ar)+uint32(_consts[87])))
	if uint32(aV) < uint32(o) {
		goto d
	}
	as = p + o*b
	if uint32(as) < uint32(p) {
		goto d
	}
	D = as
	goto u
w:
	ax = 0 - e
	goto x
}
func Fn4671(m *base.Module, l0 int32, l1 int64) int32 {
	a := m.M
	var R, b, S, h, v, T, w, x, U, d, V, i, W, X, y, z int32
	var Y, A, j, B, e, k, Z, C, aa, ab, D, ac, E, F, G, l int32
	var H, n, o, p, c, I int32
	var J, q, f, r, K, s, t, L, N, g, u, O, P, Q, ad int64
	_, _ = T, ab
	R = m.G0
	b = R - 32
	m.G0 = b
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if S&15 != 0 {
		goto h
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if h != 0 {
		goto i
	}
	v = 10
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = v
	if h == 0 {
		goto k
	}
h:
	T = Fn12505(m, l0, 0)
	a = m.M
k:
	w = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if w != 0 {
		A = -3
		j = w
		goto l
	}
	if l1 < 0 {
		goto m
	}
	x = b + 8
	U = m.G0
	d = U - 16
	m.G0 = d
	V = Fn12324(m, 20130276, d)
	a = m.M
	if V != 0 {
		goto n
	}
	J = 9223372036854775807
	q = *(*int64)(unsafe.Add(a, uint32(d)))
	if uint64(q+9223372036) < 18446744073 {
		goto o
	}
	f = q>>63 ^ J
p:
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	r = base.I64_extend_i32_s(i)
	if i < 1 {
		goto q
	}
	if f <= r^9223372036854775807 {
		goto a
	}
	s = J
d:
	*(*int64)(unsafe.Add(a, uint32(x))) = s
r:
	m.G0 = d + 16
	t = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if l1 < 1 {
		goto s
	}
	L = 9223372036854775807
	if t <= l1^L {
		goto b
	}
	g = L
e:
	u = 1000000000
	O = base.I64_div_s(g, u)
	P = g - O*u
	Q = P >> 63
	*(*int64)(unsafe.Add(a, uint32(b+16))) = Q + O
	ad = Q&u + P
	*(*uint32)(unsafe.Add(a, uint32(b+24))) = uint32(ad)
	W = Fn12501(m, l0+24, l0, b+16)
	a = m.M
	y = W
t:
	if y != 0 {
		goto u
	}
	z = -3
v:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	A = z
	j = Y
l:
	if j < 1 {
		B = A
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0+72))) = j + -1
	B = 0
w:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	k = e & 128
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	C = e & 15
	if C != 0 {
		goto x
	}
	n = 0
	o = 0
f:
	p = l0 + 4
y:
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == c {
		goto z
	}
	I = c
A:
	*(*int32)(unsafe.Add(a, uint32(p))) = I
	if c != c {
		goto y
	}
	if C == 0 {
		goto g
	}
	if k == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(o)+80)) = 0
g:
	if Z != 0 {
		goto B
	}
	if -1 < c {
		goto c
	}
B:
	Fn12491(m, p, 1, k^128)
	a = m.M
c:
	m.G0 = b + 32
	return B
i:
	v = h
	goto j
m:
	X = Fn12501(m, l0+24, l0, 0)
	a = m.M
	y = X
	goto t
n:
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	goto r
o:
	f = q * 1000000000
	goto p
a:
	s = f + r
	goto d
q:
	if i == 0 {
		goto a
	}
	K = int64(-9223372036854775807 - 1)
	if f < K-r {
		s = K
		goto d
	}
	goto a
b:
	g = l1 + t
	goto e
s:
	if l1 == 0 {
		goto b
	}
	N = int64(-9223372036854775807 - 1)
	if t < N-l1 {
		g = N
		goto e
	}
	goto b
u:
	z = -2
	goto v
x:
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
	if aa == 20541328 {
		goto C
	}
	ab = Fn12480(m, 20541328)
	a = m.M
C:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ac = *(*int32)(unsafe.Add(a, _consts[88]))
	if D&1073741823 != ac {
		goto c
	}
	if e&3 != 1 {
		goto D
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if E != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E + -1
		goto c
	}
D:
	if k == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[89])) = l0 + 16
E:
	F = D << 1 & (e << 29) >> 31 & 2147483647
	G = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(G))) = l
	H = 20541328
	if l == 20541400 {
		n = F
		o = H
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l+-4))) = G
	n = F
	o = H
	goto f
z:
	I = n
	goto A
}
func Fn4837(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var B, c, o, C, D, f, E, p, q, d, F, r, i, G, b, s int32
	var t, H, e, u, I, j, J, K, L, k, v, w, N, g, l, x int32
	var y, h, z, A, n int32
	B = m.G0
	c = B - 16
	m.G0 = c
	o = -1
	C = *(*int32)(unsafe.Add(a, _consts[8]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3856)))
	f = Fn2166(m, D, 16894582)
	a = m.M
	if f != 0 {
		goto g
	}
	d = 0
h:
	if d == 0 {
		n = o
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1
	*(*int32)(unsafe.Add(a, uint32(c))) = 16965734
	F = m.G0
	r = 16
	i = F - r
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = c
	G = *(*int32)(unsafe.Add(a, _consts[4]))
	b = Fn868(m, G, d, 16984599, c)
	a = m.M
	m.G0 = i + r
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
c:
	if b == 0 {
		n = o
		goto b
	}
	H = m.G0
	e = H - 16
	m.G0 = e
	u = Fn3052(m, 16965543)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = u
	if u != 0 {
		goto i
	}
	h = -1
a:
	m.G0 = e + 16
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto d
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	n = h >> 31
b:
	m.G0 = c + 16
	return n
g:
	E = Fn2166(m, f, l2)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		goto e
	}
	Fn2144(m, f)
	a = m.M
e:
	d = E
	goto h
i:
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, I, e+12)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if J&32 != 0 {
		goto j
	}
	if j == 20193232 {
		goto k
	}
	K = Fn2627(m, j, 20193232)
	a = m.M
	if K == 0 {
		goto l
	}
k:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, L, 16792923)
	a = m.M
	g = -1
f:
	l = *(*int32)(unsafe.Add(a, uint32(e)+12))
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < x {
		h = g
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = y
	if y != 0 {
		h = g
		goto a
	}
	Fn2144(m, l)
	a = m.M
	h = g
	goto a
j:
	k = *(*int32)(unsafe.Add(a, uint32(e)+12))
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = v + 1
m:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
n:
	N = Fn1792(m, l0, k, b)
	a = m.M
	g = N
	goto f
l:
	Fn4147(m, 16960634, 2799)
	a = m.M
	g = -1
	goto f
}
func Fn4897(m *base.Module, l0 int64) int64 {
	a := m.M
	var s, i, b, t, c, u, j, k, l, f int32
	var n, o, p, v, q, g, d, h, r, e int64
	s = m.G0
	i = 16
	b = s - i
	m.G0 = b
	t = m.G0
	c = t - i
	m.G0 = c
	u = *(*int32)(unsafe.Add(a, _consts[90]))
	j = Fn12342(m, u, 1, c+8)
	a = m.M
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = j
	l = -1
d:
	m.G0 = c + 16
	if l != 0 {
		e = 0
		goto b
	}
	q = 9223372036854775807
	g = *(*int64)(unsafe.Add(a, uint32(b)))
	if uint64(g+9223372036) < 18446744073 {
		goto e
	}
	d = g>>63 ^ q
f:
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h = base.I64_extend_i32_s(f)
	if f < 1 {
		goto g
	}
	if d <= h^9223372036854775807 {
		goto a
	}
	e = q
b:
	m.G0 = b + 16
	return l0 - e
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	n = *(*int64)(unsafe.Add(a, uint32(c)+8))
	o = 1000000000
	p = base.I64_div_u_s(n, o)
	*(*int64)(unsafe.Add(a, uint32(b))) = p
	v = n - p*o
	*(*uint32)(unsafe.Add(a, uint32(b)+8)) = uint32(v)
	l = k
	goto d
e:
	d = g * 1000000000
	goto f
a:
	e = d + h
	goto b
g:
	if f == 0 {
		goto a
	}
	r = int64(-9223372036854775807 - 1)
	if d < r-h {
		e = r
		goto b
	}
	goto a
	goto a
}
func Fn4909(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var g, h, i, b, j, c, d, k, l, e, n, f int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if h&4 == 0 {
		goto d
	}
	if l5 != 0 {
		goto e
	}
	return 0
a:
	return f
b:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(l1+12))) = l2
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = l3
	n = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(n)
	f = 1
	goto a
d:
	if h&16 != 0 {
		c = -12
		goto c
	}
	b = *(*int32)(unsafe.Add(a, uint32(g+144)))
	if uint32(b) <= 32755 {
		goto f
	}
	return 0
e:
	*(*int32)(unsafe.Add(a, uint32(l1+8))) = l5
	if l4 != 0 {
		goto g
	}
	i = -64
h:
	e = i
	goto b
g:
	i = -67
	goto h
c:
	d = 0
	if l4 == d {
		f = d
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+c)))
	if k != 0 {
		f = d
		goto a
	}
	l = c + 12
	*(*uint16)(unsafe.Add(a, uint32(l1+8))) = uint16(l)
	e = 187
	goto b
f:
	if b != 0 {
		c = b
		goto c
	}
	if l4 != 0 {
		goto i
	}
	j = -65
j:
	e = j
	goto b
i:
	j = -68
	goto j
}
func Fn4914(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var f, g, c, h, r, d, i, j, s, t, k, u, e, v, l, n int32
	var w, o, p, q, b int32
	f = 7
	g = 24
	c = *(*int32)(unsafe.Add(a, uint32(l0+g)))
	h = *(*int32)(unsafe.Add(a, uint32(c+g)))
	if h&12 != 0 {
		d = f
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(c+36)))
	if r != 0 {
		d = f
		goto b
	}
	d = (h ^ -1) << 3 & 8
b:
	i = -1
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	s = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[91])))
	if s != 0 {
		goto c
	}
	k = 1
d:
	if k == 0 {
		b = i
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0+68)))
	if u != 626 {
		b = i
		goto a
	}
	e = -1
	switch d {
	case 0:
		goto e
	default:
		l = e
	case 8:
		b = e
		goto a
	}
f:
	n = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if uint32(n) < 2 {
		b = e
		goto a
	}
	w = 416
	*(*uint16)(unsafe.Add(a, uint32(l1+2))) = uint16(w)
	*(*int32)(unsafe.Add(a, uint32(l1+4))) = n
	if l3 != 0 {
		goto g
	}
	o = -92
h:
	if l3 != 0 {
		goto i
	}
	p = -91
j:
	if l == l2+l3 {
		goto k
	}
	q = p
l:
	*(*uint8)(unsafe.Add(a, uint32(l1))) = uint8(q)
	b = 0
a:
	return b
c:
	t = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[92])))
	k = base.B2i32(t != 0)
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(c+28)))
	l = v
	goto f
g:
	o = -111
	goto h
i:
	p = -110
	goto j
k:
	q = o
	goto l
}
func Fn4917(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var d, e, f, b, g, i, j, k, c, l, n, o, h, p, q int32
	d = -2
	e = l0 & d
	f = 4
	b = *(*int32)(unsafe.Add(a, uint32(e+f)))
	g = l1 & d
	i = *(*int32)(unsafe.Add(a, uint32(g+f)))
	if b != i {
		goto a
	}
	if b != 20182860 {
		goto c
	}
	c = 169
b:
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(c)
	l = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(l)
	return
a:
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	o = int32(*(*uint8)(unsafe.Add(a, uint32(n)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(o)
	h = l2 + 2
	p = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(p&7<<1)+uint32(_consts[93]))))
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(q)
	return
c:
	if b != 20189268 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 15 < uint32(j) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if 15 < uint32(k) {
		goto a
	}
	c = 170
	goto b
d:
	if b != 20225472 {
		goto a
	}
	if uint32(l3>>5+-4) <= 4294967293 {
		goto a
	}
	c = 171
	goto b
}
func Fn4926(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c, f, g, h, i, b, j, k, l, d, n, o, p, q, r, s int32
	var e, t, u int32
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	f = *(*int32)(unsafe.Add(a, uint32(l1+48)))
	if f != 0 {
		goto b
	}
	if c != 128 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(g)+uint32(_consts[94]))))
	if h != 1 {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	b = i & -2
	if b == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if j != 20157512 {
		goto a
	}
	k = int32(*(*uint16)(unsafe.Add(a, uint32(b+24))))
	if k&672 != 0 {
		goto a
	}
	l = 201
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(l)
	d = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	n = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[95]))))
	o = int32(*(*uint16)(unsafe.Add(a, uint32(d)+uint32(_consts[96]))))
	p = n<<3 | o
	*(*uint16)(unsafe.Add(a, uint32(l0+2))) = uint16(p)
	return
b:
	s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[74]))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	e = l0 + 2
	t = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(t&7<<1)+uint32(_consts[93]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(u)
	return
a:
	q = 200
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(q)
	r = 416
	*(*uint16)(unsafe.Add(a, uint32(l0+2))) = uint16(r)
	return
}
func Fn4976(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, k, d, l, b, c, v, w, n, x, y, o, e, p, z int32
	var q, A, r, B, f, C, g, s, t, D, E, F, u, h int32
	if l1 == 0 {
		return 1
	}
	i = 1
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	if j < i {
		h = i
		goto a
	}
	k = j
	d = l1 + 8
	l = 0
c:
	b = *(*int32)(unsafe.Add(a, uint32(d)))
	c = *(*int32)(unsafe.Add(a, uint32(b)))
	if c == 0 {
		g = k
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+20)))
	w = *(*int32)(unsafe.Add(a, uint32(b+12)))
	n = 16
	x = *(*int32)(unsafe.Add(a, uint32(b+n)))
	y = *(*int32)(unsafe.Add(a, uint32(b+8)))
	o = 16966298
	e = 0
	p = *(*int32)(unsafe.Add(a, uint32(c+n)))
	if p&64 == e {
		f = e
		goto b
	}
	z = Fn12685(m, o)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if z != q {
		f = e
		goto b
	}
	if p&32 == 0 {
		goto e
	}
	r = c + 20
f:
	B = Fn12675(m, r, o, q)
	a = m.M
	f = base.B2i32(B == 0)
b:
	if f != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = C
d:
	s = 1
	t = l + s
	if t < g {
		k = g
		d = d + 4
		l = t
		goto c
	}
	h = s
a:
	return h
g:
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4116(m, E, 16966257)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0)))
	u = 1
	Fn4157(m, F, y, w+u, x, v+u)
	a = m.M
	h = D
	goto a
e:
	A = *(*int32)(unsafe.Add(a, uint32(c+28)))
	r = A
	goto f
}
func Fn5000(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var l, n, x, o, p, h, q, y, b, i, j, z, c, r, s, t int32
	var A, B, C, u, D, E, F, G, k, v, w, H, I, J, K, L int32
	var d, N, O, P, Q, R, e, S, T, U, V, W, f, X, Y, Z int32
	var aa, ab, g, ac, ad, ae, af int32
	_ = G
	l = l0 + 32
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	x = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if x < 1 {
		goto c
	}
	o = 0
	p = n
	h = o
	q = o
d:
	y = *(*int32)(unsafe.Add(a, uint32(p+12)))
	b = *(*int32)(unsafe.Add(a, uint32(y+h)))
	i = 16
	j = *(*int32)(unsafe.Add(a, uint32(b+i)))
	z = m.G0
	c = z - i
	m.G0 = c
	r = 4
	s = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	t = *(*int32)(unsafe.Add(a, uint32(j+r)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if A&i == 0 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(s+87))))
	if B&16 == 0 {
		goto a
	}
	if j != l1 {
		goto e
	}
	k = 0
b:
	m.G0 = c + 16
	if k == 0 {
		goto f
	}
	v = q + 1
	w = *(*int32)(unsafe.Add(a, uint32(l)))
	H = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if !(H <= v) {
		p = w
		h = h + 4
		q = v
		goto d
	}
c:
	af = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4116(m, af, 16890118)
	a = m.M
	return
f:
	I = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	K = *(*int32)(unsafe.Add(a, uint32(b+20)))
	L = m.G0
	d = L - 16
	m.G0 = d
	N = Fn1653(m, K, d+12)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if O == 0 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, P, 16900847)
	a = m.M
g:
	m.G0 = d + 16
	Q = *(*int32)(unsafe.Add(a, uint32(b+24)))
	R = m.G0
	e = R - 16
	m.G0 = e
	S = Fn1653(m, Q, e+12)
	a = m.M
	T = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if T == 0 {
		goto h
	}
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, U, 16900847)
	a = m.M
h:
	m.G0 = e + 16
	V = *(*int32)(unsafe.Add(a, uint32(b+28)))
	W = m.G0
	f = W - 16
	m.G0 = f
	X = Fn1653(m, V, f+12)
	a = m.M
	Y = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if Y == 0 {
		goto i
	}
	Z = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, Z, 16900847)
	a = m.M
i:
	m.G0 = f + 16
	aa = *(*int32)(unsafe.Add(a, uint32(b+32)))
	ab = m.G0
	g = ab - 16
	m.G0 = g
	ac = Fn1653(m, aa, g+12)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if ad == 0 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ae, 16900847)
	a = m.M
j:
	m.G0 = g + 16
	Fn4157(m, J, N, S+1, X, ac+1)
	a = m.M
	return
a:
	u = 12
	D = *(*int32)(unsafe.Add(a, uint32(s+u)))
	E = *(*int32)(unsafe.Add(a, uint32(t+u)))
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn4103(m, F, 16856136, c)
	a = m.M
	k = -1
	goto b
e:
	C = Fn3168(m, j, l1)
	a = m.M
	k = C
	goto b
}
func Fn5007(m *base.Module, l0 int32) int32 {
	a := m.M
	var A, b, B, C, D, E, F, G, H, I, f, J, i, K, c, j int32
	var L, N, O, n, o, d, P, p, q, Q, r, R, s, t, S, u int32
	var v, w, T, e, x, y, z, g, h, k, U, V, W, l int32
	_, _, _ = F, S, V
	A = m.G0
	b = A - 32
	m.G0 = b
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B+87))))
	if C&16 != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[1]))
	F = Fn4103(m, E, 17050044, b)
	a = m.M
	l = D
d:
	m.G0 = b + 32
	return l
g:
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	I = *(*int32)(unsafe.Add(a, uint32(H+8)))
	f = *(*int32)(unsafe.Add(a, uint32(I+3840)))
	if f == 0 {
		J = *(*int32)(unsafe.Add(a, _consts[26]))
		Fn4116(m, J, 16922840)
		a = m.M
		l = G
		goto d
	}
	i = b + 28
	K = m.G0
	c = K - 16
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if j == 20193232 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if L&536870912 != 0 {
		goto a
	}
	N = Fn2627(m, j, 20193232)
	a = m.M
	if N != 0 {
		goto a
	}
	Fn4147(m, 16960634, 2568)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	k = -1
e:
	m.G0 = c + 16
	if k != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	U = *(*int32)(unsafe.Add(a, _consts[26]))
	V = Fn4103(m, U, 16970224, b+16)
	a = m.M
h:
	W = *(*int32)(unsafe.Add(a, uint32(b)+28))
	l = W
	goto d
a:
	O = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if O != 20225472 {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if n != -1 {
		w = n
		goto f
	}
i:
	o = Fn2165(m, l0)
	a = m.M
	if o != -1 {
		w = o
		goto f
	}
	d = Fn4125(m)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(d+4)))
	p = *(*int32)(unsafe.Add(a, _consts[1]))
	if P == p {
		goto j
	}
	Fn4105(m, d)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	k = -1
	goto e
f:
	T = Fn1781(m, f, l0, w, c+12)
	a = m.M
	if T != -3 {
		goto k
	}
	g = 0
	h = -1
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	k = h
	goto e
j:
	q = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if q != 20193232 {
		goto l
	}
	s = 17036955
	t = p
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d
	S = Fn4103(m, t, s, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
	goto b
l:
	Q = Fn2627(m, q, 20193232)
	a = m.M
	if Q != 0 {
		goto n
	}
	r = 17036996
o:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	s = r
	t = R
	goto m
n:
	r = 17036955
	goto o
k:
	e = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if e == 0 {
		x = 0
		g = x
		h = x
		goto c
	}
	y = 1
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < z {
		g = e
		h = y
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = z + 1
	g = e
	h = y
	goto c
}
func Fn5013(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var p, I, J, i, q, K, L, N, r, c, k, O, l, P, Q, R int32
	var s, t, S, n, u, T, U, v, V, b, f, W, X, g, o, Y int32
	var Z, aa, ab, ac, w, x, d, ad, y, z, ae, A, af, B, C, ag int32
	var D, E, F, ah, h, e, j, G, H int32
	_ = ag
	if l2 == 0 {
		goto g
	}
	p = Fn12685(m, l1)
	a = m.M
	if -1 < p {
		goto h
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, J, 16900328)
	a = m.M
	c = I
i:
	if c != 0 {
		goto j
	}
	return -1
a:
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < G {
		goto d
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = H
	if H != 0 {
		goto d
	}
	Fn2144(m, e)
	a = m.M
d:
	return j
g:
	u = Fn12685(m, l1)
	a = m.M
	if -1 < u {
		goto k
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, U, 16900328)
	a = m.M
	b = T
l:
	if b != 0 {
		goto m
	}
	return -1
j:
	k = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	if k != 0 {
		goto n
	}
	O = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4116(m, O, 16922840)
	a = m.M
	e = c
	j = -1
	goto a
h:
	i = 0
	q = Fn3050(m, l1, p, 1, i, i)
	a = m.M
	if q == i {
		r = i
		goto o
	}
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[8]))
	N = Fn3053(m, L, q, K)
	a = m.M
	r = N
o:
	c = r
	goto i
n:
	l = *(*int32)(unsafe.Add(a, uint32(k+4)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if P&32 != 0 {
		goto p
	}
	if l == 20193232 {
		goto q
	}
	Q = Fn2627(m, l, 20193232)
	a = m.M
	if Q == 0 {
		goto r
	}
q:
	R = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, R, 16792923)
	a = m.M
	n = -1
e:
	e = c
	j = n
	goto a
p:
	s = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < s {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = s + 1
s:
	t = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < t {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = t + 1
t:
	S = Fn1792(m, k, c, l2)
	a = m.M
	n = S
	goto e
r:
	Fn4147(m, 16960634, 2799)
	a = m.M
	n = -1
	goto e
m:
	f = *(*int32)(unsafe.Add(a, uint32(l0+3840)))
	if f != 0 {
		goto u
	}
	W = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4116(m, W, 16922840)
	a = m.M
	e = b
	j = -1
	goto a
k:
	v = 0
	V = Fn3050(m, l1, u, 1, v, v)
	a = m.M
	b = V
	goto l
u:
	X = m.G0
	g = X - 16
	m.G0 = g
	o = *(*int32)(unsafe.Add(a, uint32(f+4)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(o+87))))
	if Y&32 != 0 {
		goto v
	}
	if o == 20193232 {
		goto w
	}
	Z = Fn2627(m, o, 20193232)
	a = m.M
	if Z == 0 {
		goto x
	}
w:
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aa, 16879578)
	a = m.M
	h = -1
b:
	m.G0 = g + 16
	e = b
	j = h >> 31
	goto a
v:
	ab = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if ab != 0 {
		goto y
	}
	h = 0
	goto b
x:
	Fn4147(m, 16960634, 3288)
	a = m.M
	h = -1
	goto b
y:
	ac = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if ac != 20225472 {
		goto z
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if w != -1 {
		F = w
		goto f
	}
z:
	x = Fn2165(m, b)
	a = m.M
	if x != -1 {
		F = x
		goto f
	}
	d = Fn4125(m)
	a = m.M
	ad = *(*int32)(unsafe.Add(a, uint32(d+4)))
	y = *(*int32)(unsafe.Add(a, _consts[1]))
	if ad == y {
		goto A
	}
	Fn4105(m, d)
	a = m.M
c:
	h = -1
	goto b
f:
	ah = Fn1821(m, f, b, F, 0)
	a = m.M
	h = ah
	goto b
A:
	z = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if z != 20193232 {
		goto B
	}
	B = 17036955
	C = y
C:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	ag = Fn4103(m, C, B, g)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		goto c
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
B:
	ae = Fn2627(m, z, 20193232)
	a = m.M
	if ae != 0 {
		goto D
	}
	A = 17036996
E:
	af = *(*int32)(unsafe.Add(a, _consts[1]))
	B = A
	C = af
	goto C
D:
	A = 17036955
	goto E
}
func Fn5055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var K, n, L, h, o, d, t, u, v, p, N, w, q, O, c, P int32
	var x, Q, y, R, S, z, T, A, U, V, W, X, Y, Z, aa, b int32
	var B, ab, C, ac, D, ad, i, j, ae, af, f, ag, E, k, F, G int32
	var e, ah, H, I, r, s, J, g, l int32
	_, _ = ag, ah
	K = m.G0
	n = K - 16
	m.G0 = n
	if l3 == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	o = L
c:
	d = 0
	t = Fn4244(m, l1, l2, d, l3, 20427908, d, d, d, d, n+12)
	a = m.M
	if t == d {
		l = d
		goto b
	}
	u = t
	v = o
f:
	p = 0
	if l2 == p-v {
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	w = Fn2163(m, N)
	a = m.M
	if w < 0 {
		l = p
		goto b
	}
	if w == 0 {
		goto d
	}
	q = 0
	O = m.G0
	c = O - 16
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, _consts[8]))
	x = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[97])))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = q
	Q = Fn1786(m, x, c+4, c+12, c+8)
	a = m.M
	if Q == q {
		A = q
		goto g
	}
	y = 0
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R+16)))
	z = y + base.B2i32(S&3 == 2)
	T = Fn1786(m, x, c+4, c+12, c+8)
	a = m.M
	if T != 0 {
		y = z
		goto h
	}
	A = z
g:
	U = *(*int32)(unsafe.Add(a, _consts[98]))
	V = Fn4333(m, U)
	a = m.M
	m.G0 = c + 16
	b = V + A
i:
	if b != -1 {
		goto j
	}
	B = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	C = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if C == B {
		D = B
		goto k
	}
	ac = *(*int32)(unsafe.Add(a, uint32(C+4)))
	D = ac
k:
	if D != 0 {
		l = p
		goto b
	}
j:
	if 1029 < uint32(b+5) {
		goto l
	}
	g = b<<4 + 20252432
a:
	l = g
b:
	m.G0 = n + 16
	return l
e:
	h = 0
	if l1 == h {
		o = h
		goto c
	}
	if l2 == 0 {
		u = l1
		v = h
		goto f
	}
	o = h
	goto c
d:
	W = *(*int32)(unsafe.Add(a, _consts[8]))
	X = *(*int32)(unsafe.Add(a, uint32(W)+uint32(_consts[97])))
	Y = *(*int32)(unsafe.Add(a, _consts[98]))
	Z = Fn4333(m, Y)
	a = m.M
	aa = *(*int32)(unsafe.Add(a, uint32(X+8)))
	b = Z + aa
	goto i
l:
	if 2147483646 < uint32(b+1073741823) {
		goto m
	}
	ad = 0
	i = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32])))
	if j == ad {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[32]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[33]))) = af + -1
	Fn2197(m, j)
	a = m.M
	k = j
o:
	F = b >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = b ^ F - F
	G = 8
	*(*int32)(unsafe.Add(a, uint32(k+G))) = int32(uint32(b)>>30)&2 | G
	g = k
	goto a
m:
	e = Fn2372(m, 20)
	a = m.M
	if e != 0 {
		goto p
	}
	ah = Fn4137(m)
	a = m.M
	g = 0
	goto a
n:
	f = Fn2372(m, 16)
	a = m.M
	if f == 0 {
		ag = Fn4137(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20189268
	E = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < E {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = E + 1
q:
	Fn2197(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto o
p:
	H = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < I {
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = I + 1
r:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	r = e + 12
	s = b ^ H - H
s:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	J = int32(uint32(s) >> 30)
	if J != 0 {
		r = r + 4
		s = J
		goto s
	}
	g = e
	goto a
}
func Fn5064(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, f, b, d, k, l, c, n, o, p, g, q, r, h, i, s int32
	var t, u, v, w, x, y, e int32
	_, _ = q, y
	j = m.G0
	f = 16
	b = j - f
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d+87))))
	if k&f != 0 {
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
		if d != 20225472 {
			v = *(*int32)(unsafe.Add(a, uint32(d+12)))
			*(*int32)(unsafe.Add(a, uint32(b))) = v
			w = 0
			x = *(*int32)(unsafe.Add(a, _consts[1]))
			y = Fn4103(m, x, 16848384, b)
			a = m.M
			e = w
		} else {
			r = *(*int32)(unsafe.Add(a, _consts[8]))
			h = *(*int32)(unsafe.Add(a, uint32(l1)))
			if 1073741823 < h {
			} else {
				*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
			}
			i = b + 12
			s = *(*int32)(unsafe.Add(a, uint32(i)))
			t = Fn3053(m, r, s, 0)
			a = m.M
			*(*int32)(unsafe.Add(a, uint32(i))) = t
			u = *(*int32)(unsafe.Add(a, uint32(b)+12))
			e = u
		}
	} else {
		l = m.G0
		c = l - 16
		m.G0 = c
		n = *(*int32)(unsafe.Add(a, _consts[1]))
		if l1 != 20198636 {
			o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			p = *(*int32)(unsafe.Add(a, uint32(o+12)))
			g = p
		} else {
			g = 16920033
		}
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16859831
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(c))) = 16877597
		q = Fn4103(m, n, 16847981, c)
		a = m.M
		m.G0 = c + 16
		e = 0
	}
	m.G0 = b + 16
	return e
}
func Fn5234(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var D, d, E, p, F, f, q, i, G, r, c, H, n, I, g, s int32
	var j, J, t, b, o, K, h, u, k, L, v, e, w, N, O, l int32
	var x, y, z, A, B, C int64
	_ = O
	D = m.G0
	d = D - 32
	m.G0 = d
	if l1 != 0 {
		goto h
	}
	if l2 == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E != -1 {
		goto j
	}
	p = 0
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = p
	F = m.G0
	f = F - 32
	m.G0 = f
	switch p {
	case 0:
		c = 1
		goto a
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	default:
	case 6, 7, 8:
		goto n
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
d:
	c = -1
a:
	m.G0 = f + 32
	if c == -1 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = c & 1
j:
	H = *(*int32)(unsafe.Add(a, uint32(l2)))
	if H != 0 {
		l = 0
		goto e
	}
h:
	n = 0
	I = m.G0
	g = I - 32
	m.G0 = g
	switch n {
	case 0:
		b = 1
		goto b
	case 1:
		goto o
	case 2:
		goto p
	case 3:
		goto q
	default:
	case 6, 7, 8:
		goto r
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
f:
	b = -1
b:
	m.G0 = g + 32
	if b < 0 {
		goto i
	}
	if l1 != 0 {
		goto s
	}
	o = b | 1
t:
	if o == b {
		l = n
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = o
	K = m.G0
	h = K - 32
	m.G0 = h
	switch int32(1) {
	case 0:
		e = 2
		goto c
	case 1:
		goto u
	case 2:
		goto v
	case 3:
		goto w
	default:
	case 6, 7, 8:
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
g:
	e = -1
c:
	m.G0 = h + 32
	if -1 < e {
		l = n
		goto e
	}
i:
	w = 0
	N = *(*int32)(unsafe.Add(a, _consts[99]))
	O = Fn4139(m, N, w, w)
	a = m.M
	l = -1
e:
	m.G0 = d + 32
	return l
n:
	*(*int32)(unsafe.Add(a, _consts[21])) = 58
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = d + 20
	G = *(*int32)(unsafe.Add(a, uint32(d+16)))
	r = Fn12347(m, l0, G&4095)
	a = m.M
	if r != 0 {
		goto y
	}
	c = 0
	goto a
l:
	q = Fn12346(m, l0, f+8)
	a = m.M
	if q == 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = q
	goto d
k:
	c = 0
	goto a
z:
	x = *(*int64)(unsafe.Add(a, uint32(f)+16))
	y = x & 64
	i = int32(*(*uint16)(unsafe.Add(a, uint32(f)+10)))
	if x&16386 == 0 {
		goto A
	}
	if y == 0 {
		goto B
	}
	c = i | 335544320
	goto a
A:
	if y == 0 {
		goto C
	}
	c = i | 268435456
	goto a
B:
	c = i | 67108864
	goto a
C:
	c = i | 134217728
	goto a
y:
	*(*int32)(unsafe.Add(a, _consts[21])) = r
	goto d
r:
	*(*int32)(unsafe.Add(a, _consts[21])) = 58
	goto f
q:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 4
	J = *(*int32)(unsafe.Add(a, 0))
	t = Fn12347(m, l0, J&4095)
	a = m.M
	if t != 0 {
		goto D
	}
	b = 0
	goto b
p:
	s = Fn12346(m, l0, g+8)
	a = m.M
	if s == 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = s
	goto f
o:
	b = 0
	goto b
E:
	z = *(*int64)(unsafe.Add(a, uint32(g)+16))
	A = z & 64
	j = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if z&16386 == 0 {
		goto F
	}
	if A == 0 {
		goto G
	}
	b = j | 335544320
	goto b
F:
	if A == 0 {
		goto H
	}
	b = j | 268435456
	goto b
G:
	b = j | 67108864
	goto b
H:
	b = j | 134217728
	goto b
D:
	*(*int32)(unsafe.Add(a, _consts[21])) = t
	goto f
s:
	o = b & 2147483646
	goto t
x:
	*(*int32)(unsafe.Add(a, _consts[21])) = 58
	goto g
w:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = d + 4
	L = *(*int32)(unsafe.Add(a, uint32(d)))
	v = Fn12347(m, l0, L&4095)
	a = m.M
	if v != 0 {
		goto I
	}
	e = 0
	goto c
v:
	u = Fn12346(m, l0, h+8)
	a = m.M
	if u == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = u
	goto g
u:
	e = 0
	goto c
J:
	B = *(*int64)(unsafe.Add(a, uint32(h)+16))
	C = B & 64
	k = int32(*(*uint16)(unsafe.Add(a, uint32(h)+10)))
	if B&16386 == 0 {
		goto K
	}
	if C == 0 {
		goto L
	}
	e = k | 335544320
	goto c
K:
	if C == 0 {
		goto M
	}
	e = k | 268435456
	goto c
L:
	e = k | 67108864
	goto c
M:
	e = k | 134217728
	goto c
I:
	*(*int32)(unsafe.Add(a, _consts[21])) = v
	goto g
}
func Fn5304(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var V, b, t, u, l, W, n, v, X, Y, Z, aa, e, ab, h, w int32
	var x, c, d, ac, ad, y, ae, af, ag, ah, ai, aj, z, A, o, B int32
	var C, D, p, q, ak, al, E, F, f, r, am, an, G, ao, ap, aq int32
	var H, ar, as, at, au, I, g, s, av, J, K, i, L, N, j, O int32
	var P, Q, R, S, aw, ax, T, ay, U, k int32
	_ = at
	V = m.G0
	b = V - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 28
	t = 1
	u = 16
	l = b + u
	W = m.G0
	n = W - u
	m.G0 = n
	v = 4
	X = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(X+87))))
	if Y&v != 0 {
		goto e
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, aa, 16924280)
	a = m.M
	f = Z
a:
	m.G0 = n + 16
	if f != 0 {
		goto f
	}
	k = 0
b:
	m.G0 = b + 32
	return k
f:
	r = *(*int32)(unsafe.Add(a, uint32(b)+28))
	am = *(*int32)(unsafe.Add(a, uint32(r+4)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am+87))))
	if an&16 == 0 {
		H = r
		goto g
	}
	G = 16965591
	ao = Fn12685(m, G)
	a = m.M
	ap = Fn3171(m, r, G, ao)
	a = m.M
	if ap != 0 {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)+28))
	H = aq
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[28]))
	at = Fn4103(m, as, 16982893, b)
	a = m.M
	k = ar
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = l
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ab = Fn4245(m, 16965206, e, t, t)
	a = m.M
	if ab == 0 {
		f = 0
		goto a
	}
	h = 1
	if e < h {
		f = h
		goto a
	}
	w = e & 3
	if uint32(e) < 4 {
		B = 0
		C = l
		goto i
	}
	x = 0
	c = l1 + 28
	d = l
j:
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(c+-12)))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	y = 4
	ae = *(*int32)(unsafe.Add(a, uint32(d+y)))
	af = *(*int32)(unsafe.Add(a, uint32(c+-8)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(d+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(c+-4)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(d+12)))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	z = 16
	A = d + z
	o = x + y
	if e&2147483644 != o {
		x = o
		c = c + z
		d = A
		goto j
	}
	if w == 0 {
		f = h
		goto a
	}
	B = o
	C = A
i:
	D = w
	p = B<<2 + l1 + 16
	q = C
k:
	ak = *(*int32)(unsafe.Add(a, uint32(q)))
	al = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	E = 4
	F = D + -1
	if F != 0 {
		D = F
		p = p + E
		q = q + E
		goto k
	}
	f = h
	goto a
h:
	au = 0
	I = *(*int32)(unsafe.Add(a, _consts[100]))
	g = Fn3052(m, 17002789)
	a = m.M
	if g != 0 {
		goto l
	}
	Q = -1
m:
	if Q < 0 {
		k = au
		goto b
	}
	R = 17002935
	S = Fn12685(m, R)
	a = m.M
	if -1 < S {
		goto n
	}
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, ax, 16900328)
	a = m.M
	U = aw
o:
	k = U
	goto b
l:
	s = 0
	av = *(*int32)(unsafe.Add(a, _consts[15]))
	if I != 0 {
		goto p
	}
	J = av
q:
	K = 0
	i = Fn3416(m, g, J, 1, K, K)
	a = m.M
	if i != 0 {
		goto r
	}
	j = -1
c:
	O = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < O {
		goto d
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = P
	if P != 0 {
		goto d
	}
	Fn2144(m, g)
	a = m.M
d:
	Q = j
	goto m
r:
	L = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < L {
		j = s
		goto c
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = N
	if N != 0 {
		j = s
		goto c
	}
	Fn2144(m, i)
	a = m.M
	j = s
	goto c
p:
	J = I
	goto q
n:
	T = 0
	ay = Fn3050(m, R, S, 1, T, T)
	a = m.M
	U = ay
	goto o
}
func Fn5452(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, x, c, d, y, V, e, W, j, X, z, A, k, B, C, Y int32
	var l, Z, D, aa, ab, ac, ad, n, o, E, b, p, q, F, G, H int32
	var r, I, ae, J, s, t, af, u, K, ag, ah, L, N, ai, aj, O int32
	var v, f, P, ak, al, am, Q, an, w, ao, ap, R, S, aq, ar, as int32
	var at, g, h, T, au, av, aw, ax, ay, i int32
	_, _, _ = ad, am, ay
	U = m.G0
	x = 16
	c = U - x
	m.G0 = c
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	y = 20434968
	V = m.G0
	e = V - x
	m.G0 = e
	W = int32(*(*uint8)(unsafe.Add(a, uint32(d+85))))
	if W&2 == 0 {
		goto e
	}
	j = *(*int32)(unsafe.Add(a, uint32(d+448)))
	if j == 0 {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if X == y {
		n = j
		goto f
	}
j:
	z = *(*int32)(unsafe.Add(a, uint32(d+172)))
	A = *(*int32)(unsafe.Add(a, uint32(z+8)))
	if A < 2 {
		goto e
	}
	k = z + 20
	B = A + -1
k:
	C = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(C+85))))
	if Y&2 == 0 {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(C+448)))
	if l == 0 {
		goto g
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if Z == y {
		n = l
		goto f
	}
g:
	D = B + -1
	if D != 0 {
		k = k + 4
		B = D
		goto k
	}
e:
	aa = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aa
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	ad = Fn4103(m, ac, 16923199, e)
	a = m.M
	n = ab
f:
	m.G0 = e + 16
	o = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	E = *(*int32)(unsafe.Add(a, uint32(n+12)))
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	if o == b {
		u = b
		goto l
	}
	p = *(*int32)(unsafe.Add(a, uint32(o+172)))
	if p != 0 {
		goto m
	}
	q = o
n:
	if q != b {
		goto o
	}
	t = 1
h:
	if t == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(E)))
	u = af
l:
	K = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if K == u {
		goto i
	}
	ag = Fn2627(m, K, u)
	a = m.M
	if ag != 0 {
		goto i
	}
	ah = Fn5438(m, l0, l1)
	a = m.M
	h = ah
a:
	if h != -1 {
		goto q
	}
	i = 0
b:
	m.G0 = c + 16
	return i
p:
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	av = *(*int32)(unsafe.Add(a, uint32(au+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	aw = 0
	ax = *(*int32)(unsafe.Add(a, _consts[1]))
	ay = Fn4103(m, ax, 17040626, c)
	a = m.M
	i = aw
	goto b
c:
	t = s
	goto h
m:
	G = 0
	H = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if H < 1 {
		s = G
		goto c
	}
	r = p + 16
	I = H
r:
	ae = *(*int32)(unsafe.Add(a, uint32(r)))
	if ae == b {
		goto s
	}
	J = I + -1
	if J == 0 {
		s = G
		goto c
	}
	r = r + 4
	I = J
	goto r
t:
	s = base.B2i32(b == 20217688)
	goto c
o:
	F = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if F != 0 {
		q = F
		goto n
	}
	goto t
s:
	t = 1
	goto h
q:
	T = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < T {
		i = l0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = T + 1
	i = l0
	goto b
i:
	L = 20
	N = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	ai = *(*int32)(unsafe.Add(a, uint32(l1+L)))
	if N != ai {
		aj = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, aj, 16944742)
		a = m.M
		h = -1
		goto a
	}
	O = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0+O)))
	f = *(*int32)(unsafe.Add(a, uint32(l1+O)))
	if f^2147483647 < v {
		goto u
	}
	P = f + v
	ak = *(*int32)(unsafe.Add(a, uint32(N+4)))
	al = base.I32_div_s(int32(2147483647), ak)
	if P <= al {
		goto v
	}
u:
	am = Fn4137(m)
	a = m.M
	h = -1
	goto a
v:
	Q = -1
	an = Fn5440(m, l0, P)
	a = m.M
	if an == Q {
		g = Q
		goto d
	}
	w = 0
	if f < 1 {
		g = w
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	R = ap * f
	if R == 0 {
		g = w
		goto d
	}
	S = 12
	aq = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	at = *(*int32)(unsafe.Add(a, uint32(l1+S)))
	base.MemoryCopy(m, aq+as*v, at, R)
	g = w
d:
	h = g
	goto a
}
func Fn5464(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, D, q, j, k, E, F, d, r, s, t, u, l, v, G, b int32
	var H, g, h, I, J, e, K, w, i, x, y, c, L, z, A, n int32
	var o, B, f, C int32
	_, _ = K, L
	p = l0 + 8
	D = *(*int32)(unsafe.Add(a, uint32(p)))
	if 1 <= D {
		goto c
	}
	b = 0
d:
	if 1029 < uint32(b+5) {
		goto e
	}
	f = b<<4 + 20252432
a:
	C = f
f:
	return C
c:
	q = 0
	j = q
	k = q
g:
	E = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	d = m.T0[F].(func(*base.Module, int32, int32) int32)(m, l0, k)
	a = m.M
	if d != 0 {
		goto h
	}
	return 0
i:
	b = l
	goto d
h:
	r = Fn2162(m, d, l1, 2)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	if t != 0 {
		goto b
	}
	Fn2144(m, d)
	a = m.M
b:
	if r < 1 {
		goto j
	}
	l = j + 1
k:
	v = k + 1
	G = *(*int32)(unsafe.Add(a, uint32(p)))
	if v < G {
		j = l
		k = v
		goto g
	}
	goto i
j:
	u = 0
	if r < u {
		C = u
		goto f
	}
	l = j
	goto k
e:
	if 2147483646 < uint32(b+1073741823) {
		goto l
	}
	H = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32])))
	if h == H {
		goto m
	}
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = I
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[33]))) = J + -1
	Fn2197(m, h)
	a = m.M
	i = h
n:
	x = b >> 31
	*(*int32)(unsafe.Add(a, uint32(i+12))) = b ^ x - x
	y = 8
	*(*int32)(unsafe.Add(a, uint32(i+y))) = int32(uint32(b)>>30)&2 | y
	f = i
	goto a
l:
	c = Fn2372(m, 20)
	a = m.M
	if c != 0 {
		goto o
	}
	L = Fn4137(m)
	a = m.M
	f = 0
	goto a
m:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		K = Fn4137(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	w = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < w {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = w + 1
p:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	i = e
	goto n
o:
	z = b >> 31
	*(*int32)(unsafe.Add(a, uint32(c+4))) = 20189268
	A = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < A {
		goto q
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = A + 1
q:
	Fn2197(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c+8))) = int32(uint32(b)>>30)&2 | 16
	n = c + 12
	o = b ^ z - z
r:
	*(*int32)(unsafe.Add(a, uint32(n))) = o & 1073741823
	B = int32(uint32(o) >> 30)
	if B != 0 {
		n = n + 4
		o = B
		goto r
	}
	f = c
	goto a
}
func Fn5699(m *base.Module, l0 int32) {
	a := m.M
	var b, h, c, i, d, t, j, k, u, v, w, l, x, y, e, n int32
	var f, z, g, o, p, q, A, B, r, s int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(h)))
	if c == 0 {
	} else {
		i = -4
		d = l0 + i
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		j = t & i
		*(*int32)(unsafe.Add(a, uint32(j))) = c
		k = c + 4
		u = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = u&3 | j
		v = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = v
		w = *(*int32)(unsafe.Add(a, _consts[8]))
		l = w + 3824
		x = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = x + -1
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = y & 1
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e+-1 < 0 {
	} else {
		n = e
		f = e<<2 + -4
		for {
			z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
			g = *(*int32)(unsafe.Add(a, uint32(z+f)))
			o = *(*int32)(unsafe.Add(a, uint32(g)))
			if 1073741823 < o {
			} else {
				p = o + -1
				*(*int32)(unsafe.Add(a, uint32(g))) = p
				if p != 0 {
				} else {
					Fn2144(m, g)
					a = m.M
				}
			}
			q = n + -1
			if 0 < q {
				n = q
				f = f + -4
				continue
			}
			break
			break
		}
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2365(m, A)
	a = m.M
	B = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[B].(func(*base.Module, int32))(m, l0)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < r {
	} else {
		s = r + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = s
		if s != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn5733(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var aH, S, aI, aJ, B, aK, aL, C, b, aM, p, aN, q, aO, T, r int32
	var aP, D, f, U, V, W, X, E, Y, Z, aa, F, ab, ac, aQ, j int32
	var ad, G, c, aR, s, aS, t, aT, ae, u, aU, H, g, af, ag, ah int32
	var ai, I, aj, ak, al, J, am, an, aV, k, ao, K, d, aW, v, aX int32
	var w, aY, ap, x, aZ, L, h, aq, ar, as, at, N, au, av, aw, O int32
	var ax, ay, a0, l, az, e, P, a1, aA, a2, aB, a3, y, z, a4, a5 int32
	var n, a6, aC, A, aD, i, a7, aE, Q, R, aF, o, aG int32
	_, _ = a6, a7
	aH = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	S = *(*int32)(unsafe.Add(a, uint32(aH+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aI == 0 {
		B = S
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	B = aJ<<2 + S
h:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+136)))
	if aK == 0 {
		C = B
		goto i
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+144)))
	C = aL<<2 + B
i:
	b = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	if b == 0 {
		G = C
		goto j
	}
	if b&3 == 0 {
		f = b
		goto a
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aM != 0 {
		goto k
	}
	ad = b - b
l:
	G = C + ad + 1
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0+128)))
	if c == 0 {
		K = G
		goto m
	}
	if c&3 == 0 {
		g = c
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if aR != 0 {
		goto n
	}
	ao = c - c
o:
	K = G + ao + 1
m:
	d = *(*int32)(unsafe.Add(a, uint32(l0+132)))
	if d == 0 {
		e = K
		goto p
	}
	if d&3 == 0 {
		h = d
		goto c
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if aW != 0 {
		goto q
	}
	az = d - d
r:
	e = K + az + 1
p:
	if e != -1 {
		goto s
	}
	P = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[4]))
	aA = *(*int32)(unsafe.Add(a, uint32(a1+88)))
	if aA == P {
		aB = P
		goto t
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(aA+4)))
	aB = a2
t:
	if aB != 0 {
		aG = P
		goto u
	}
s:
	if 1024 < uint32(e) {
		goto v
	}
	o = e<<4 + 20252432
g:
	aG = o
u:
	return aG
d:
	ad = j - b
	goto l
a:
	U = f + -5
	V = f + -4
w:
	W = 4
	X = U + W
	E = V + W
	Y = *(*int32)(unsafe.Add(a, uint32(E)))
	Z = -2139062144
	if (16843008-Y|Y)&Z == Z {
		U = X
		V = E
		goto w
	}
	aa = X
	F = E
x:
	ab = 1
	ac = aa + ab
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if aQ != 0 {
		aa = ac
		F = F + ab
		goto x
	}
	j = ac
	goto d
k:
	p = b + 1
	if p&3 == 0 {
		f = p
		goto a
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if aN == 0 {
		j = p
		goto d
	}
	q = b + 2
	if q&3 == 0 {
		f = q
		goto a
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if aO == 0 {
		j = q
		goto d
	}
	T = 3
	r = b + T
	if r&T == 0 {
		f = r
		goto a
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if aP == 0 {
		j = r
		goto d
	}
	D = b + 4
	if D&3 != 0 {
		j = D
		goto d
	}
	f = D
	goto a
e:
	ao = k - c
	goto o
b:
	af = g + -5
	ag = g + -4
y:
	ah = 4
	ai = af + ah
	I = ag + ah
	aj = *(*int32)(unsafe.Add(a, uint32(I)))
	ak = -2139062144
	if (16843008-aj|aj)&ak == ak {
		af = ai
		ag = I
		goto y
	}
	al = ai
	J = I
z:
	am = 1
	an = al + am
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if aV != 0 {
		al = an
		J = J + am
		goto z
	}
	k = an
	goto e
n:
	s = c + 1
	if s&3 == 0 {
		g = s
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if aS == 0 {
		k = s
		goto e
	}
	t = c + 2
	if t&3 == 0 {
		g = t
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if aT == 0 {
		k = t
		goto e
	}
	ae = 3
	u = c + ae
	if u&ae == 0 {
		g = u
		goto b
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aU == 0 {
		k = u
		goto e
	}
	H = c + 4
	if H&3 != 0 {
		k = H
		goto e
	}
	g = H
	goto b
f:
	az = l - d
	goto r
c:
	aq = h + -5
	ar = h + -4
A:
	as = 4
	at = aq + as
	N = ar + as
	au = *(*int32)(unsafe.Add(a, uint32(N)))
	av = -2139062144
	if (16843008-au|au)&av == av {
		aq = at
		ar = N
		goto A
	}
	aw = at
	O = N
B:
	ax = 1
	ay = aw + ax
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if a0 != 0 {
		aw = ay
		O = O + ax
		goto B
	}
	l = ay
	goto f
q:
	v = d + 1
	if v&3 == 0 {
		h = v
		goto c
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aX == 0 {
		l = v
		goto f
	}
	w = d + 2
	if w&3 == 0 {
		h = w
		goto c
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if aY == 0 {
		l = w
		goto f
	}
	ap = 3
	x = d + ap
	if x&ap == 0 {
		h = x
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aZ == 0 {
		l = x
		goto f
	}
	L = d + 4
	if L&3 != 0 {
		l = L
		goto f
	}
	h = L
	goto c
v:
	if 1073741823 < uint32(e) {
		goto C
	}
	a3 = 0
	y = *(*int32)(unsafe.Add(a, _consts[8]))
	z = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32])))
	if z == a3 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[32]))) = a4
	a5 = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[33]))) = a5 + -1
	Fn2197(m, z)
	a = m.M
	A = z
E:
	*(*int32)(unsafe.Add(a, uint32(A+12))) = e
	aD = 8
	*(*int32)(unsafe.Add(a, uint32(A+aD))) = aD
	o = A
	goto g
C:
	i = Fn2372(m, 20)
	a = m.M
	if i != 0 {
		goto F
	}
	a7 = Fn4137(m)
	a = m.M
	o = 0
	goto g
D:
	n = Fn2372(m, 16)
	a = m.M
	if n == 0 {
		a6 = Fn4137(m)
		a = m.M
		o = 0
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n+4))) = 20189268
	aC = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < aC {
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = aC + 1
G:
	Fn2197(m, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(n+8))) = 1
	A = n
	goto E
F:
	*(*int32)(unsafe.Add(a, uint32(i+4))) = 20189268
	aE = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < aE {
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = aE + 1
H:
	Fn2197(m, i)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = 16
	Q = e
	R = i + 12
I:
	*(*int32)(unsafe.Add(a, uint32(R))) = Q & 1073741823
	aF = int32(uint32(Q) >> 30)
	if aF != 0 {
		Q = aF
		R = R + 4
		goto I
	}
	o = i
	goto g
}
func Fn5759(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, j, b, f, x, y, z, A, k, l, c, n, o, p, B, C int32
	var D, g, q, i, d, r, s, t, E, u, v, F, w, e int32
	h = 0
	j = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = Fn2642(m, h, 20442340, h, l0, h)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = b
	f = -1
	if b == 0 {
		e = f
		goto a
	}
	x = Fn2608(m, b)
	a = m.M
	if x != 0 {
		goto c
	}
	y = Fn2678(m, b)
	a = m.M
	if 0 <= y {
		goto c
	}
	k = -1
f:
	if k < 0 {
		e = f
		goto a
	}
	l = 0
	c = Fn1648(m, l)
	a = m.M
	if c == l {
		e = f
		goto a
	}
	if c != 0 {
		goto g
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[4]))
	p = *(*int32)(unsafe.Add(a, uint32(o+88)))
	if p == n {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(p+4)))
	if B != 0 {
		i = n
		goto b
	}
h:
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, o, D, 16920368)
	a = m.M
	d = C
i:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto d
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto d
	}
	Fn2144(m, c)
	a = m.M
d:
	if d == 0 {
		e = f
		goto a
	}
	t = j + 4
	E = Fn2166(m, d, 16965120)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(t))) = E
	u = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < u {
		goto e
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = v
	if v != 0 {
		goto e
	}
	Fn2144(m, d)
	a = m.M
e:
	F = *(*int32)(unsafe.Add(a, uint32(t)))
	if F != 0 {
		goto j
	}
	w = -1
k:
	e = w
a:
	return e
c:
	z = Fn2619(m, b)
	a = m.M
	A = Fn4654(m, l0, z, b)
	a = m.M
	k = A
	goto f
b:
	d = i
	goto i
g:
	g = *(*int32)(unsafe.Add(a, uint32(c+4)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		i = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = q + 1
	i = g
	goto b
j:
	w = 0
	goto k
}
func Fn5786(m *base.Module, l0 int32) int32 {
	a := m.M
	var E, g, h, i, F, G, r, b, s, t, u, v, w, l, x, H int32
	var y, I, n, e, o, c, J, K, L, N, z, p, A, O, P, q int32
	var j, Q, k, B, R, S, C, T, U, D, V, W, X, Y, f, d int32
	_, _ = P, X
	E = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = *(*int32)(unsafe.Add(a, _consts[8]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78])))
	if i == E {
		goto e
	}
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))) = F
	G = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))) = G + -1
	Fn2197(m, i)
	a = m.M
	b = i
f:
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[8]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	l = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	x = b + -4
	H = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | H&3
	*(*int32)(unsafe.Add(a, uint32(b+28))) = s
	*(*int32)(unsafe.Add(a, uint32(b+24))) = 20193444
	*(*int64)(unsafe.Add(a, uint32(b+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(b+8))) = s
	y = t + 3824
	I = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = I + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	n = b
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	e = -1
	if n == 0 {
		d = e
		goto a
	}
	o = 0
	c = Fn2642(m, o, 20442832, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+4))) = c
	if c == 0 {
		d = e
		goto a
	}
	J = Fn2608(m, c)
	a = m.M
	if J != 0 {
		goto c
	}
	K = Fn2678(m, c)
	a = m.M
	if 0 <= K {
		goto c
	}
	z = -1
h:
	if z < 0 {
		d = e
		goto a
	}
	p = 0
	A = Fn2642(m, p, 20442852, p, l0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = A
	if A == 0 {
		d = e
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if O == 4 {
		goto i
	}
	P = Fn4604(m, 20538760, 2467, 0)
	a = m.M
i:
	q = 0
	j = Fn4149(m, 16862411, q, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+12))) = j
	if j == q {
		d = e
		goto a
	}
	Q = m.G0
	k = Q - 16
	m.G0 = k
	B = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if B == 20198044 {
		goto d
	}
	R = Fn2627(m, B, 20198044)
	a = m.M
	if R != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, S, 16923486)
	a = m.M
	f = -1
b:
	m.G0 = k + 16
	d = f >> 31
a:
	return d
e:
	r = Fn4220(m, 20190240)
	a = m.M
	if r != 0 {
		b = r
		goto f
	}
	Fn1777(m, 20193444)
	a = m.M
	n = 0
	goto g
c:
	L = Fn2619(m, c)
	a = m.M
	N = Fn4654(m, l0, L, c)
	a = m.M
	z = N
	goto h
d:
	if j != 0 {
		goto j
	}
	C = -1
	T = Fn4117(m)
	a = m.M
	if T != 0 {
		f = C
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, U, 16986391)
	a = m.M
	f = C
	goto b
j:
	D = Fn2105(m, l0)
	a = m.M
	if D == 0 {
		V = *(*int32)(unsafe.Add(a, _consts[7]))
		W = Fn2106(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = W
		X = Fn4103(m, V, 16964383, k)
		a = m.M
		f = -1
		goto b
	}
	Y = Fn1870(m, D, 16862873, j)
	a = m.M
	f = Y
	goto b
}
func Fn6025(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20158236 {
		goto e
	}
	v = Fn2627(m, k, 20158236)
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
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, _consts[21])) = q
	Fn6000(m, b+16, R, Q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, A, 16862517)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn974(m, l1)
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
	Fn2144(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4117(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1341(m, l1)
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
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103]))) = E + -1
	e = j
d:
	Fn2197(m, e)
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
	Fn4116(m, B, 16862776)
	a = m.M
	h = q
	goto b
k:
	g = Fn2372(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4137(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20158236
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = s + 1
	e = g
	goto d
}
func Fn6028(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, b, c, k, v, d, l, n, w, i, x, o, y, p, q, r int32
	var z, A, B, C, f, j, D, E, g, F, s, e, t, h int32
	var G, H, I, J, K, L int64
	var N, O, P, Q, R float64
	u = m.G0
	b = u - 32
	m.G0 = b
	c = b + 16
	k = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if k == 20158236 {
		goto e
	}
	v = Fn2627(m, k, 20158236)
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
	Q = *(*float64)(unsafe.Add(a, uint32(b)+24))
	R = *(*float64)(unsafe.Add(a, uint32(b)+16))
	i = 0
	x = *(*int32)(unsafe.Add(a, _consts[4]))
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
	*(*int32)(unsafe.Add(a, _consts[21])) = q
	Fn6027(m, b+16, R, Q)
	a = m.M
	r = *(*int32)(unsafe.Add(a, _consts[21]))
	if r == 68 {
		goto h
	}
	if r != 18 {
		goto i
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, A, 16862517)
	a = m.M
	h = z
b:
	m.G0 = b + 32
	return h
f:
	d = Fn974(m, l1)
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
	Fn2144(m, d)
	a = m.M
c:
	*(*float64)(unsafe.Add(a, uint32(c)+8)) = N
	*(*float64)(unsafe.Add(a, uint32(c))) = O
	goto a
j:
	w = Fn4117(m)
	a = m.M
	if w != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
		*(*int64)(unsafe.Add(a, uint32(c))) = -4616189618054758400
		goto a
	}
	P = Fn1341(m, l1)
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
	f = *(*int32)(unsafe.Add(a, _consts[8]))
	j = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102])))
	if j == C {
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[102]))) = D
	E = *(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103])))
	*(*int32)(unsafe.Add(a, uint32(f)+uint32(_consts[103]))) = E + -1
	e = j
d:
	Fn2197(m, e)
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
	Fn4116(m, B, 16862776)
	a = m.M
	h = q
	goto b
k:
	g = Fn2372(m, 24)
	a = m.M
	if g == 0 {
		F = Fn4137(m)
		a = m.M
		t = F
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20158236
	s = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < s {
		e = g
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = s + 1
	e = g
	goto d
}
func Fn6125(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, E, c, F, e, f, G, H, g, I, h, J, i, j, K, L int32
	var k, N, l, O, n, o, P, Q, p, R, q, S, r, s, T, U int32
	var t, V, u, W, v, w, X, Y, x, Z, y, aa, z, A, ab, ac int32
	var B, ad, C, ae, af, D, d, ag, ah, ai int32
	_, _ = ae, ai
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(b+448)))
	c = *(*int32)(unsafe.Add(a, uint32(E+12)))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if b != F {
		J = *(*int32)(unsafe.Add(a, uint32(c+4)))
		if b != J {
			O = *(*int32)(unsafe.Add(a, uint32(c+8)))
			if b != O {
				S = *(*int32)(unsafe.Add(a, uint32(c+12)))
				if b != S {
					W = *(*int32)(unsafe.Add(a, uint32(c+16)))
					if b != W {
						aa = *(*int32)(unsafe.Add(a, uint32(c+20)))
						if b != aa {
							ae = 0
							af = m.G0
							D = 16
							d = af - D
							m.G0 = d
							*(*int32)(unsafe.Add(a, uint32(d))) = 16961341
							*(*int32)(unsafe.Add(a, uint32(d)+4)) = 374
							ag = *(*int32)(unsafe.Add(a, _consts[4]))
							ah = *(*int32)(unsafe.Add(a, _consts[7]))
							ai = Fn4108(m, ag, ah, 16879944, d)
							a = m.M
							m.G0 = d + D
							return 0
						}
						z = 16999986
						A = Fn12685(m, z)
						a = m.M
						if -1 < A {
							B = 0
							ad = Fn3050(m, z, A, 1, B, B)
							a = m.M
							C = ad
						} else {
							ab = 0
							ac = *(*int32)(unsafe.Add(a, _consts[12]))
							Fn4116(m, ac, 16900328)
							a = m.M
							C = ab
						}
						return C
					}
					v = 16999516
					w = Fn12685(m, v)
					a = m.M
					if -1 < w {
						x = 0
						Z = Fn3050(m, v, w, 1, x, x)
						a = m.M
						y = Z
					} else {
						X = 0
						Y = *(*int32)(unsafe.Add(a, _consts[12]))
						Fn4116(m, Y, 16900328)
						a = m.M
						y = X
					}
					return y
				}
				r = 17001782
				s = Fn12685(m, r)
				a = m.M
				if -1 < s {
					t = 0
					V = Fn3050(m, r, s, 1, t, t)
					a = m.M
					u = V
				} else {
					T = 0
					U = *(*int32)(unsafe.Add(a, _consts[12]))
					Fn4116(m, U, 16900328)
					a = m.M
					u = T
				}
				return u
			}
			n = 17000754
			o = Fn12685(m, n)
			a = m.M
			if -1 < o {
				p = 0
				R = Fn3050(m, n, o, 1, p, p)
				a = m.M
				q = R
			} else {
				P = 0
				Q = *(*int32)(unsafe.Add(a, _consts[12]))
				Fn4116(m, Q, 16900328)
				a = m.M
				q = P
			}
			return q
		}
		i = 17000019
		j = Fn12685(m, i)
		a = m.M
		if -1 < j {
			k = 0
			N = Fn3050(m, i, j, 1, k, k)
			a = m.M
			l = N
		} else {
			K = 0
			L = *(*int32)(unsafe.Add(a, _consts[12]))
			Fn4116(m, L, 16900328)
			a = m.M
			l = K
		}
		return l
	}
	e = 17000957
	f = Fn12685(m, e)
	a = m.M
	if -1 < f {
		g = 0
		I = Fn3050(m, e, f, 1, g, g)
		a = m.M
		h = I
	} else {
		G = 0
		H = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, H, 16900328)
		a = m.M
		h = G
	}
	return h
}
func Fn6313(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, e, d, p, f, g, h, i, j, k, l, n, o, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if c == 0 {
		goto b
	}
	e = c
	d = c<<3 + -8
c:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = *(*int32)(unsafe.Add(a, uint32(p+d)))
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
	h = e + -1
	if h != 0 {
		e = h
		d = d + -8
		goto c
	}
b:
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
	k = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+4)))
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
func Fn6315(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, s, i, f, b, t, u, v, j, w, x, k, l, e, n int32
	var o, p, q, c, r, h int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g&1 == 0 {
		c = g
		goto a
	}
	d = g & -2
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if s == 20187664 {
		goto e
	}
	c = d
a:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
f:
	h = c
b:
	return h
e:
	i = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == 0 {
		h = i
		goto b
	}
	b = Fn574(m, d, 16927446)
	a = m.M
	if b != 0 {
		goto g
	}
	e = 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	if e == 0 {
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		c = e
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = e
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = e
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&2 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+12)))
	j = v
j:
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	x = Fn3163(m, f, j, w)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	e = x
	goto h
i:
	j = b + 16
	goto j
}
func Fn6316(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, d, s, i, f, b, t, u, v, j, w, x, k, l, e, n int32
	var o, p, q, c, r, h int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if g&1 == 0 {
		c = g
		goto a
	}
	d = g & -2
	s = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if s == 20187664 {
		goto e
	}
	c = d
a:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
f:
	h = c
b:
	return h
e:
	i = 0
	f = *(*int32)(unsafe.Add(a, _consts[0]))
	if f == 0 {
		h = i
		goto b
	}
	b = Fn574(m, d, 16927446)
	a = m.M
	if b != 0 {
		goto g
	}
	e = 0
h:
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	if o != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
c:
	if e == 0 {
		h = i
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = e
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		c = e
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		c = e
		goto a
	}
	Fn2144(m, d)
	a = m.M
	c = e
	goto a
g:
	t = *(*int32)(unsafe.Add(a, uint32(b+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&2 == 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+12)))
	j = v
j:
	w = *(*int32)(unsafe.Add(a, uint32(b+8)))
	x = Fn3163(m, f, j, w)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		goto d
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		goto d
	}
	Fn2144(m, b)
	a = m.M
d:
	e = x
	goto h
i:
	j = b + 16
	goto j
}
func Fn6337(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, E, F, c, s, G, H, t, j, u, k, I, v, l, J int32
	var g, n, K, o, w, L, x, N, e, p, O, y, P, d, z, Q int32
	var R, A, S, B, f, T, U, q, V, r, h, W, C, X, Y, Z int32
	var aa, ab, ac, i int32
	_, _ = X, ac
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if E != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l0
	F = m.G0
	c = F - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	s = c + 12
	Fn2994(m, s)
	a = m.M
	G = Fn3065(m, s, 16997573, b)
	a = m.M
	if -1 < G {
		goto e
	}
	Fn2998(m, c+12)
	a = m.M
	t = 0
f:
	m.G0 = c + 48
	i = t
c:
	m.G0 = b + 48
	return i
d:
	j = Fn4796(m)
	a = m.M
	if j != 0 {
		goto g
	}
	p = 0
h:
	if p != 0 {
		goto i
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	y = b + 16
	P = m.G0
	d = P - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = y
	z = d + 12
	Fn2994(m, z)
	a = m.M
	Q = Fn3065(m, z, 16998053, y)
	a = m.M
	if -1 < Q {
		goto j
	}
	Fn2998(m, d+12)
	a = m.M
	A = 0
k:
	m.G0 = d + 48
	S = Fn4125(m)
	a = m.M
	B = Fn4796(m)
	a = m.M
	if B == 0 {
		goto a
	}
	f = Fn1801(m, B, 20276392)
	a = m.M
	if f == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(f+4)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&2 == 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(f+8)))
	if q+-1 < 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(f+12)))
	r = q<<2 + V + -4
	h = q
l:
	W = *(*int32)(unsafe.Add(a, uint32(r)))
	if W == l0 {
		goto m
	}
	C = h + -1
	if C < 1 {
		goto a
	}
	r = r + -4
	h = C
	goto l
e:
	H = Fn3011(m, c+12)
	a = m.M
	t = H
	goto f
i:
	if 1 <= p {
		goto n
	}
	i = 0
	goto c
g:
	u = Fn1801(m, j, 20276392)
	a = m.M
	if u != 0 {
		g = u
		goto o
	}
	k = -1
	I = Fn4117(m)
	a = m.M
	if I != 0 {
		e = k
		goto b
	}
	v = 0
	l = Fn1558(m, v)
	a = m.M
	if l == v {
		e = k
		goto b
	}
	J = Fn1804(m, j, 20276392, l)
	a = m.M
	if J < 0 {
		e = k
		goto b
	}
	g = l
o:
	n = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if n+-1 < 0 {
		goto p
	}
	K = *(*int32)(unsafe.Add(a, uint32(g+12)))
	o = n<<2 + K + -4
	w = n
q:
	L = *(*int32)(unsafe.Add(a, uint32(o)))
	if L == l0 {
		e = 1
		goto b
	}
	x = w + -1
	if 1 <= x {
		o = o + -4
		w = x
		goto q
	}
p:
	N = Fn1567(m, g, l0)
	a = m.M
	e = N >> 31
b:
	p = e
	goto h
j:
	R = Fn3011(m, d+12)
	a = m.M
	A = R
	goto k
r:
	i = A
	goto c
a:
	Fn4105(m, S)
	a = m.M
	goto r
m:
	X = Fn1573(m, f, h+-1, h, 0)
	a = m.M
	goto a
n:
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = Z
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[26]))
	ac = Fn4103(m, ab, 16965294, b+32)
	a = m.M
	i = aa
	goto c
}
func Fn6339(m *base.Module, l0 int32) {
	a := m.M
	var b, e, f, g, o, h, c, i, p, d, j, k, l, q, n int32
	if l0 == 0 {
	} else {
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
		g = l0 + 4
		o = *(*int32)(unsafe.Add(a, uint32(g)))
		if o < 1 {
		} else {
			h = 0
			c = h
			i = h
			for {
				p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
				d = *(*int32)(unsafe.Add(a, uint32(p+c)))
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
				l = i + 1
				q = *(*int32)(unsafe.Add(a, uint32(g)))
				if l < q {
					c = c + 4
					i = l
					continue
				}
				break
				break
			}
		}
		n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		if n == l0+16 {
		} else {
			Fn2365(m, n)
			a = m.M
		}
		Fn2365(m, l0)
		a = m.M
	}
	return
}
func Fn6360(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var d, e, f, g, x, y, h, i, b, j, z, k, l, n, o, p int32
	var A, B, c, C, q, r, s, t, u, D, v, E, w int32
	_ = B
	d = 0
	e = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if e&4 == d {
		i = f
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	x = *(*int32)(unsafe.Add(a, uint32(g+16)))
	y = *(*int32)(unsafe.Add(a, uint32(g+12)))
	h = x + y
	i = f + h<<2 + (h+3)&-4 + 4
d:
	b = Fn4221(m, i, (int32(uint32(e)>>14)&1+base.B2i32(e&24 != d))<<3)
	a = m.M
	if b == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
e:
	Fn2197(m, b)
	a = m.M
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if z&4 == 0 {
		goto a
	}
	Fn1893(m, b, l0)
	a = m.M
a:
	if b == 0 {
		w = d
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < k {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = k + 1
f:
	*(*int32)(unsafe.Add(a, uint32(b+28))) = l3
	*(*int32)(unsafe.Add(a, uint32(b+24))) = l2
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = l + 1
g:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = l1
	n = Fn2362(m, 64)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = n
	if n != 0 {
		goto h
	}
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
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	B = Fn1132(m, A)
	a = m.M
	return 0
b:
	return w
h:
	*(*int64)(unsafe.Add(a, uint32(b+12))) = 34359738368
	c = b + -8
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 0 {
		goto i
	}
	Fn2141(m, b, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = b
	goto b
i:
	q = *(*int32)(unsafe.Add(a, _consts[8]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(t))) = c
	u = b + -4
	D = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | D&3
	v = q + 3824
	E = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	goto j
}
func Fn6391(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var k, J, l, K, n, b, g, L, o, N, O, c, e, p, P, q int32
	var r, Q, R, S, s, t, T, U, u, V, v, W, h, i, w, x int32
	var y, z, X, A, j, B, C, f, D, E, Y, d, F, G, H, I int32
	k = 0
	J = *(*int32)(unsafe.Add(a, _consts[4]))
	l = *(*int32)(unsafe.Add(a, uint32(J+88)))
	if l == k {
		n = k
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l+4)))
	n = K
g:
	if n != 0 {
		goto a
	}
	b = Fn3050(m, l1, l2, 0, 16798100, 0)
	a = m.M
	if b == 0 {
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	L = *(*int32)(unsafe.Add(a, uint32(g+4)))
	o = 60
	N = *(*int32)(unsafe.Add(a, uint32(l0+o)))
	O = *(*int32)(unsafe.Add(a, uint32(N+o)))
	if L != O {
		goto h
	}
	c = g + 24
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if e != 0 {
		goto i
	}
	p = 20198636
	P = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if P == p {
		f = p
		goto d
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
j:
	*(*int32)(unsafe.Add(a, uint32(c))) = b
b:
	f = 20198636
d:
	D = f
k:
	d = D
e:
	F = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < F {
		goto f
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = G
	if G != 0 {
		goto f
	}
	Fn2144(m, b)
	a = m.M
f:
	if d == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto a
	}
	Fn2144(m, d)
	a = m.M
a:
	return
h:
	E = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if E != 0 {
		goto l
	}
	d = 0
	goto e
i:
	r = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if r != 20154224 {
		goto m
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)))
	if Q != 1 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if R != 20154224 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if S != 1 {
		goto c
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, uint32(e+8)))
	T = Fn780(m, c, t+1)
	a = m.M
	if T < s {
		f = s
		goto d
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)))
	u = 16
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b+u))))
	*(*uint8)(unsafe.Add(a, uint32(U+t+u))) = uint8(V)
	goto b
c:
	h = Fn1558(m, 2)
	a = m.M
	if h != 0 {
		goto n
	}
	D = 0
	goto k
m:
	if r != 20187664 {
		goto c
	}
	v = 0
	W = Fn1567(m, e, b)
	a = m.M
	if v <= W {
		goto b
	}
	f = v
	goto d
n:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	w = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < w {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = w + 1
o:
	x = h + 12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(y))) = i
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		A = y
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
	X = *(*int32)(unsafe.Add(a, uint32(x)))
	A = X
p:
	*(*int32)(unsafe.Add(a, uint32(A+4))) = b
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	B = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < B {
		goto b
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = C
	if C != 0 {
		goto b
	}
	Fn2144(m, j)
	a = m.M
	goto b
l:
	Y = Fn862(m, E, b)
	a = m.M
	d = Y
	goto e
}
func Fn6543(m *base.Module, l0 int32) {
	a := m.M
	var c, g, e, h, f, s, i, j, t, u, v, k, w, x, b, l int32
	var n, d, o, p, y, q, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto d
	}
	h = -4
	f = l0 + h
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	i = s & h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	j = e + 4
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	k = v + 3824
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if uint32(b) < 4 {
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if d == 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	return
}
func Fn6552(m *base.Module, l0 int32) {
	a := m.M
	var c, g, e, h, f, s, i, j, t, u, v, k, w, x, b, l int32
	var n, d, o, p, y, q, r int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto d
	}
	h = -4
	f = l0 + h
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	i = s & h
	*(*int32)(unsafe.Add(a, uint32(i))) = e
	j = e + 4
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
	u = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	v = *(*int32)(unsafe.Add(a, _consts[8]))
	k = v + 3824
	w = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
d:
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b == 0 {
		goto a
	}
	if b == 0 {
		goto e
	}
	if uint32(b) < 4 {
		goto a
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if d == 0 {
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
	y = *(*int32)(unsafe.Add(a, uint32(c+160)))
	m.T0[y].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		goto c
	}
	Fn2144(m, c)
	a = m.M
c:
	return
}
func Fn6670(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var g, k, e, l, c, h, n, o, d, f, i, j, b int32
	g = 0
	k = m.G0
	e = k - 16
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, _consts[4]))
	c = *(*int32)(unsafe.Add(a, uint32(l+804)))
	if c == g {
		n = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		o = *(*int32)(unsafe.Add(a, uint32(n+36)))
		d = Fn849(m, o)
		a = m.M
		if d == 0 {
			b = g
		} else {
			*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
			f = Fn873(m, 20290736, e+12, -2147483647, 0)
			a = m.M
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			if 1073741823 < i {
				b = f
			} else {
				j = i + -1
				*(*int32)(unsafe.Add(a, uint32(d))) = j
				if j != 0 {
					b = f
				} else {
					Fn2144(m, d)
					a = m.M
					b = f
				}
			}
		}
	} else {
		h = *(*int32)(unsafe.Add(a, uint32(c)))
		if h <= 1073741823 {
			*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
			b = c
		} else {
			b = c
		}
	}
	m.G0 = e + 16
	return b
}
func Fn6707(m *base.Module, l0 int32) int32 {
	a := m.M
	var W, w, d, h, x, X, i, Y, n, Z, y, z, o, A, B, aa int32
	var p, ab, C, ac, ad, ae, af, q, j, ag, ah, k, D, ai, E, F int32
	var G, r, aj, ak, s, al, H, am, an, I, J, K, ao, t, L, u int32
	var N, l, O, P, v, Q, e, ap, R, S, T, f, b, aq, g, ar int32
	var as, U, V, c int32
	_ = af
	W = m.G0
	w = 16
	d = W - w
	m.G0 = d
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	x = 20463968
	X = m.G0
	i = X - w
	m.G0 = i
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(h+85))))
	if Y&2 == 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(h+448)))
	if n == 0 {
		goto h
	}
	Z = *(*int32)(unsafe.Add(a, uint32(n+44)))
	if Z == x {
		q = n
		goto e
	}
h:
	y = *(*int32)(unsafe.Add(a, uint32(h+172)))
	z = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if z < 2 {
		goto d
	}
	o = y + 20
	A = z + -1
i:
	B = *(*int32)(unsafe.Add(a, uint32(o)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(B+85))))
	if aa&2 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(B+448)))
	if p == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(p+44)))
	if ab == x {
		q = p
		goto e
	}
f:
	C = A + -1
	if C != 0 {
		o = o + 4
		A = C
		goto i
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = ac
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[1]))
	af = Fn4103(m, ae, 16923199, i)
	a = m.M
	q = ad
e:
	m.G0 = i + 16
	j = *(*int32)(unsafe.Add(a, uint32(q+12)))
	ag = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if ag != 0 {
		goto j
	}
	ah = *(*int32)(unsafe.Add(a, uint32(j+48)))
	Fn4116(m, ah, 17016601)
	a = m.M
	c = 0
b:
	m.G0 = d + 16
	return c
j:
	k = 0
	D = d + 12
	ai = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	switch ai + -1 {
	case 0:
		goto k
	case 1:
		goto l
	default:
	}
	al = *(*int32)(unsafe.Add(a, uint32(j+48)))
	Fn4116(m, al, 17004832)
	a = m.M
	b = -1
a:
	switch b + 1 {
	case 0:
		c = k
		goto b
	case 1:
		goto m
	default:
	}
	g = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ar = *(*int32)(unsafe.Add(a, uint32(g+4)))
	as = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4107(m, as, ar, g)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < U {
		c = k
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = V
	if V != 0 {
		c = k
		goto b
	}
	Fn2144(m, g)
	a = m.M
	c = k
	goto b
m:
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	c = aq
	goto b
c:
	b = f
	goto a
g:
	ap = *(*int32)(unsafe.Add(a, uint32(j+44)))
	Fn4111(m, ap, e)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(e)))
	if R <= 1073741823 {
		goto n
	}
	b = -1
	goto a
l:
	H = l0 + 58
	am = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	an = am & 254
	*(*uint8)(unsafe.Add(a, uint32(H))) = uint8(an)
	I = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if I == 0 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if J != 0 {
		goto p
	}
	K = 20198636
q:
	ao = Fn1099(m, I, K)
	a = m.M
	if 0 <= ao {
		goto r
	}
	b = -1
	goto a
k:
	E = l0 + 44
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F != 0 {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		e = F
		goto g
	}
	G = *(*int32)(unsafe.Add(a, uint32(j+44)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if r == 0 {
		goto s
	}
	if r != 20198636 {
		goto t
	}
s:
	aj = Fn849(m, G)
	a = m.M
	s = aj
u:
	if s != 0 {
		e = s
		goto g
	}
	b = -1
	goto a
t:
	ak = Fn862(m, G, r)
	a = m.M
	s = ak
	goto u
o:
	v = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	Q = *(*int32)(unsafe.Add(a, uint32(v)))
	if 1073741823 < Q {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = Q + 1
v:
	*(*int32)(unsafe.Add(a, uint32(D))) = v
	f = 0
	goto c
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < L {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = L + 1
w:
	*(*int32)(unsafe.Add(a, uint32(D))) = t
	u = 1
	N = l0 + 28
	l = *(*int32)(unsafe.Add(a, uint32(N)))
	if l == 0 {
		f = u
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 0
	O = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < O {
		f = u
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	if P != 0 {
		f = u
		goto c
	}
	Fn2144(m, l)
	a = m.M
	b = 1
	goto a
p:
	K = J
	goto q
n:
	S = -1
	T = R + S
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		f = S
		goto c
	}
	Fn2144(m, e)
	a = m.M
	b = -1
	goto a
}
func Fn6715(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, p, K, f, L, j, N, q, r, k, s, t, O, l, P, u int32
	var Q, R, S, T, n, U, V, W, v, g, h, X, Y, Z, b, w int32
	var o, x, y, aa, ab, z, A, c, B, ac, d, C, i, ad, D, E int32
	var F, G, H, ae, I, af, J int32
	_ = T
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	p = 20463968
	K = m.G0
	f = K - 16
	m.G0 = f
	L = int32(*(*uint8)(unsafe.Add(a, uint32(e+85))))
	if L&2 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+448)))
	if j == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if N == p {
		n = j
		goto b
	}
f:
	q = *(*int32)(unsafe.Add(a, uint32(e+172)))
	r = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if r < 2 {
		goto a
	}
	k = q + 20
	s = r + -1
g:
	t = *(*int32)(unsafe.Add(a, uint32(k)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t+85))))
	if O&2 == 0 {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(t+448)))
	if l == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if P == p {
		n = l
		goto b
	}
c:
	u = s + -1
	if u != 0 {
		k = k + 4
		s = u
		goto g
	}
a:
	Q = *(*int32)(unsafe.Add(a, uint32(e+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = Q
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[1]))
	T = Fn4103(m, S, 16923199, f)
	a = m.M
	n = R
b:
	m.G0 = f + 16
	U = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if U == 0 {
		V = 0
		W = *(*int32)(unsafe.Add(a, _consts[26]))
		Fn4116(m, W, 17016601)
		a = m.M
		return V
	}
	v = 0
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105])))
	if h == v {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[105]))) = X
	Y = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[106]))) = Y + -1
	Fn2197(m, h)
	a = m.M
	d = h
i:
	C = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < C {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = C + 1
j:
	*(*int32)(unsafe.Add(a, uint32(d+8))) = l0
	i = d + -8
	ad = *(*int32)(unsafe.Add(a, uint32(i)))
	if ad == 0 {
		goto k
	}
	Fn2141(m, d, 0, 16860797, 16961392, 1941, 16896913)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	return J
h:
	Z = *(*int32)(unsafe.Add(a, uint32(n+12)))
	b = *(*int32)(unsafe.Add(a, uint32(Z)))
	w = 0
	o = *(*int32)(unsafe.Add(a, uint32(b+84)))
	x = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if o&4 == w {
		A = x
		goto l
	}
	y = *(*int32)(unsafe.Add(a, uint32(b+444)))
	aa = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ab = *(*int32)(unsafe.Add(a, uint32(y+12)))
	z = aa + ab
	A = x + z<<2 + (z+3)&-4 + 4
l:
	c = Fn4221(m, A, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != w))<<3)
	a = m.M
	if c == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = b
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = B + 1
m:
	Fn2197(m, c)
	a = m.M
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if ac&4 == 0 {
		goto e
	}
	Fn1893(m, c, b)
	a = m.M
e:
	if c == 0 {
		J = v
		goto d
	}
	d = c
	goto i
n:
	J = d
	goto d
k:
	D = *(*int32)(unsafe.Add(a, _consts[8]))
	E = *(*int32)(unsafe.Add(a, uint32(D+3836)))
	F = E + 4
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(G))) = i
	H = d + -4
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = G | ae&3
	I = D + 3824
	af = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = af + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	*(*int32)(unsafe.Add(a, uint32(F))) = i
	goto n
}
func Fn6758(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, c, f, p, q, b, i, r, s, g, j, h, k, l, d, n int32
	var e int32
	o = m.G0
	c = o - 16
	m.G0 = c
	f = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	if f != 0 {
		goto c
	}
	e = 20198636
b:
	m.G0 = c + 16
	return e
c:
	p = *(*int32)(unsafe.Add(a, uint32(f+4)))
	if p != 20189268 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	q = m.G0
	b = q - 48
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	i = b + 12
	Fn2994(m, i)
	a = m.M
	r = Fn3065(m, i, 16978846, c)
	a = m.M
	if -1 < r {
		goto d
	}
	Fn2998(m, b+12)
	a = m.M
	g = 0
e:
	m.G0 = b + 48
	if g != 0 {
		goto f
	}
	e = 0
	goto b
a:
	d = *(*int32)(unsafe.Add(a, uint32(l0+72)))
	n = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < n {
		e = d
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = n + 1
	e = d
	goto b
f:
	j = l0 + 72
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	k = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < k {
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = l
	if l != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
d:
	s = Fn3011(m, b+12)
	a = m.M
	g = s
	goto e
}
func Fn6796(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var u, k, d, v, e, w, x, y, b, z, A, f, B, C, D, E int32
	var F, G, H, l, c, I, n, J, K, o, g, p, q, r, L, N int32
	var O, h, j, P, s, Q, t, R, S, T, U, V, W, X, Y, Z int32
	var aa, i int32
	_, _, _ = K, O, aa
	u = m.G0
	k = 16
	d = u - k
	m.G0 = d
	v = m.G0
	e = v - k
	m.G0 = e
	w = Fn1653(m, l1, e+12)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if x == 0 {
		b = w
		goto f
	}
	y = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, y, 16791302)
	a = m.M
	b = -1
f:
	m.G0 = e + 16
	if b == -1 {
		goto g
	}
	z = 0
	A = m.G0
	f = A - 16
	m.G0 = f
	B = *(*int32)(unsafe.Add(a, _consts[107]))
	if B == b {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, _consts[108]))
	if C == b {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[109]))
	if D == b {
		goto a
	}
	E = *(*int32)(unsafe.Add(a, _consts[110]))
	if E == b {
		goto a
	}
	F = *(*int32)(unsafe.Add(a, _consts[111]))
	if F == b {
		goto a
	}
	if 4294967232 <= uint32(b+-65) {
		goto h
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, H, 16929704)
	a = m.M
	h = G
c:
	m.G0 = f + 16
	i = h
d:
	m.G0 = d + 16
	return i
g:
	j = 0
	P = *(*int32)(unsafe.Add(a, _consts[4]))
	s = *(*int32)(unsafe.Add(a, uint32(P+88)))
	if s == j {
		t = j
		goto i
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s+4)))
	t = Q
i:
	if t != 0 {
		i = j
		goto d
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[107]))
	if S == -1 {
		goto b
	}
	T = *(*int32)(unsafe.Add(a, _consts[108]))
	if T == -1 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, _consts[109]))
	if U == -1 {
		goto b
	}
	V = *(*int32)(unsafe.Add(a, _consts[110]))
	if V == -1 {
		goto b
	}
	W = *(*int32)(unsafe.Add(a, _consts[111]))
	if W == -1 {
		goto b
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, Y, 16929704)
	a = m.M
	i = X
	goto d
a:
	*(*int32)(unsafe.Add(a, uint32(f))) = b
	N = *(*int32)(unsafe.Add(a, _consts[26]))
	O = Fn4103(m, N, 16955364, f)
	a = m.M
	h = z
	goto c
h:
	l = *(*int32)(unsafe.Add(a, _consts[112]))
	if l == 0 {
		h = 20150632
		goto c
	}
	c = l + b<<5
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I != 0 {
		goto j
	}
	r = 0
k:
	L = Fn600(m, r)
	a = m.M
	h = L
	goto c
j:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	J = *(*int32)(unsafe.Add(a, uint32(c+20)))
	K = Fn8062(m, b, J)
	a = m.M
	o = c + 4
	g = *(*int32)(unsafe.Add(a, uint32(o)))
	if g == n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < p {
		goto e
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = q
	if q != 0 {
		goto e
	}
	Fn2144(m, g)
	a = m.M
e:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = -1
	r = 1
	goto k
b:
	*(*int32)(unsafe.Add(a, uint32(d))) = -1
	Z = *(*int32)(unsafe.Add(a, _consts[26]))
	aa = Fn4103(m, Z, 16955364, d)
	a = m.M
	i = R
	goto d
}
func Fn6819(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, k, q, b, r, y, R, S, T, U, z, l, V, A, B, W int32
	var X, Y, n, Z, o, aa, C, p, ab, s, e, D, E, F, G, t int32
	var H, I, J, u, K, L, ac, i, c, ad, ae, af, ag, ah, d, N int32
	var ai, O, j, v, f, aj, w, g, ak, al, am, an, P, ao, ap, aq int32
	var ar, as, at, x, Q, au, av int32
	_ = X
	h = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4764(m, h)
	a = m.M
	k = 1024
	q = 0
j:
	b = Fn2360(m, q, k)
	a = m.M
	if b == 0 {
		Q = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, _consts[113]))
	if b != 0 {
		goto k
	}
	y = Fn12683(m, r)
	a = m.M
	if y != 0 {
		z = y
		goto f
	}
	R = 0
	*(*int32)(unsafe.Add(a, _consts[21])) = 48
	l = R
g:
	if l != 0 {
		goto h
	}
	V = *(*int32)(unsafe.Add(a, _consts[21]))
	if V != 68 {
		goto h
	}
	A = k + 1024
	if A == -2147483648 {
		Q = b
		goto e
	}
	k = A
	q = b
	goto j
e:
	Fn2361(m, Q)
	a = m.M
	if h != 0 {
		goto l
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if h != 0 {
		goto n
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto m
f:
	l = z
	goto g
k:
	S = Fn12685(m, r)
	a = m.M
	if !(uint32(S+1) <= uint32(k)) {
		T = 0
		*(*int32)(unsafe.Add(a, _consts[21])) = 68
		l = T
		goto g
	}
	U = Fn12681(m, b, r)
	a = m.M
	z = U
	goto f
o:
	if l != 0 {
		goto p
	}
	B = 0
	W = *(*int32)(unsafe.Add(a, _consts[99]))
	X = Fn4139(m, W, B, B)
	a = m.M
	Fn2361(m, b)
	a = m.M
	return 0
n:
	Fn4781(m, h)
	a = m.M
	goto o
p:
	if l0 == 0 {
		goto q
	}
	if b&3 == 0 {
		e = b
		goto a
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if Y != 0 {
		goto r
	}
	c = b - b
s:
	if -1 < c {
		goto t
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, ae, 16907759)
	a = m.M
	f = ad
b:
	Fn2361(m, b)
	a = m.M
	return f
q:
	aj = 0
	w = Fn12685(m, b)
	a = m.M
	g = *(*int32)(unsafe.Add(a, _consts[8]))
	ak = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[114])))
	if ak == aj {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[115])))
	am = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
	an = Fn3050(m, b, w, al, am, 0)
	a = m.M
	x = an
i:
	Fn2361(m, b)
	a = m.M
	return x
c:
	c = i - b
	goto s
a:
	D = e + -5
	E = e + -4
v:
	F = 4
	G = D + F
	t = E + F
	H = *(*int32)(unsafe.Add(a, uint32(t)))
	I = -2139062144
	if (16843008-H|H)&I == I {
		D = G
		E = t
		goto v
	}
	J = G
	u = t
w:
	K = 1
	L = J + K
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if ac != 0 {
		J = L
		u = u + K
		goto w
	}
	i = L
	goto c
r:
	n = b + 1
	if n&3 == 0 {
		e = n
		goto a
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if Z == 0 {
		i = n
		goto c
	}
	o = b + 2
	if o&3 == 0 {
		e = o
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if aa == 0 {
		i = o
		goto c
	}
	C = 3
	p = b + C
	if p&C == 0 {
		e = p
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ab == 0 {
		i = p
		goto c
	}
	s = b + 4
	if s&3 != 0 {
		i = s
		goto c
	}
	e = s
	goto a
t:
	if b == 0 {
		goto x
	}
	if c == 1 {
		af = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
		f = af*24 + 20268852
		goto b
	}
x:
	if c == 0 {
		f = 20268832
		goto b
	}
	if !(uint32(c) < 2147483631) {
		ag = 0
		ah = *(*int32)(unsafe.Add(a, _consts[12]))
		Fn4116(m, ah, 16928966)
		a = m.M
		f = ag
		goto b
	}
	d = Fn2372(m, c+17)
	a = m.M
	if d == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20154224
	N = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < N {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = N + 1
z:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(d+8))) = c
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(d+c+16))) = uint8(ai)
	j = d
A:
	if b == 0 {
		v = j
		goto d
	}
	if c == 0 {
		v = j
		goto d
	}
	base.MemoryCopy(m, j+16, b, c)
	f = j
	goto b
d:
	f = v
	goto b
y:
	O = Fn4137(m)
	a = m.M
	if O != 0 {
		j = O
		goto A
	}
	v = 0
	goto d
u:
	P = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[117])))
	if P != 0 {
		ao = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[116])))
		ap = Fn3079(m, b, w, P, ao)
		a = m.M
		x = ap
		goto i
	}
	aq = Fn4789(m, g)
	a = m.M
	ar = *(*int32)(unsafe.Add(a, uint32(aq+76)))
	as = Fn3094(m, ar)
	a = m.M
	at = Fn3105(m, b, w, as, 0)
	a = m.M
	x = at
	goto i
B:
	au = *(*int32)(unsafe.Add(a, _consts[4]))
	av = Fn1132(m, au)
	a = m.M
	return av
l:
	Fn4781(m, h)
	a = m.M
	goto B
}
func Fn7056(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, d, X, r, x, e, y, Y, z, h, A, c, Z, i, B, C int32
	var aa, g, ab, j, k, ac, ad, D, f, E, s, F, G, H, l, ae int32
	var af, t, I, J, K, L, N, O, u, P, ag, Q, ah, v, R, S int32
	var ai, n, T, U, o, V, w, aj, b, p, ak, al, am, q int32
	W = m.G0
	d = W - 32
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = l0 + 13
	x = 6
	if r != 0 {
	}
	e = Fn2372(m, 23)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < y {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = y + 1
f:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+22))) = uint8(Y)
	h = e
g:
	if r == 0 {
		A = h
		goto c
	}
	base.MemoryCopy(m, h+16, r, x)
	c = h
h:
	if c != 0 {
		goto i
	}
	o = 0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	V = 17037698
	w = 0
	aj = m.G0
	b = aj - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	p = Fn4648(m, V, w)
	a = m.M
	if p < w {
		q = w
		goto b
	}
	if p != 0 {
		goto j
	}
	q = 20198636
b:
	m.G0 = b + 16
	m.G0 = d + 32
	return q
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if Z == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if i != 20198636 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	B = 1
	C = 16
	aa = m.G0
	g = aa - C
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d + C
	ab = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	if k == ab {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50]))) = ad + -1
	Fn2197(m, k)
	a = m.M
	f = k
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	E = B
	s = f + 16
	F = 0
o:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G + 4
	H = 1
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	if F&H != 0 {
		t = H
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85))))
	t = int32(uint32(af&64) >> 6)
p:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	J = E + -1
	if J != 0 {
		E = J
		s = s + 4
		F = t
		goto o
	}
	if t == 0 {
		v = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = f + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	P = f + -4
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ag&3
	Q = K + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	v = f
d:
	m.G0 = g + 16
	n = v
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		o = n
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		o = n
		goto a
	}
	Fn2144(m, c)
	a = m.M
	o = n
	goto a
c:
	c = A
	goto h
e:
	z = Fn4137(m)
	a = m.M
	if z != 0 {
		h = z
		goto g
	}
	A = 0
	goto c
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
s:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
t:
	ai = Fn2574(m, c, i)
	a = m.M
	n = ai
	goto r
u:
	v = 0
	goto d
m:
	D = Fn4222(m, 20216096, B)
	a = m.M
	if D != 0 {
		f = D
		goto n
	}
	goto u
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if p == 1 {
		al = Fn4649(m, b+8, b+4)
		a = m.M
		q = al
		goto b
	}
	am = Fn4650(m, b+8, b+4, 0, p)
	a = m.M
	q = am
	goto b
}
func Fn7102(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var W, d, X, r, x, e, y, Y, z, h, A, c, Z, i, B, C int32
	var aa, g, ab, j, k, ac, ad, D, f, E, s, F, G, H, l, ae int32
	var af, t, I, J, K, L, N, O, u, P, ag, Q, ah, v, R, S int32
	var ai, n, T, U, o, V, w, aj, b, p, ak, al, am, q int32
	W = m.G0
	d = W - 32
	m.G0 = d
	X = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	r = l0 + 13
	x = 10
	if r != 0 {
	}
	e = Fn2372(m, 27)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20154224
	y = *(*int32)(unsafe.Add(a, _consts[16]))
	if 1073741823 < y {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[16])) = y + 1
f:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = x
	Y = 0
	*(*uint8)(unsafe.Add(a, uint32(e+26))) = uint8(Y)
	h = e
g:
	if r == 0 {
		A = h
		goto c
	}
	base.MemoryCopy(m, h+16, r, x)
	c = h
h:
	if c != 0 {
		goto i
	}
	o = 0
a:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = o
	*(*int32)(unsafe.Add(a, uint32(d))) = X
	V = 17037698
	w = 0
	aj = m.G0
	b = aj - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = V
	p = Fn4648(m, V, w)
	a = m.M
	if p < w {
		q = w
		goto b
	}
	if p != 0 {
		goto j
	}
	q = 20198636
b:
	m.G0 = b + 16
	m.G0 = d + 32
	return q
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if Z == 0 {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if i != 20198636 {
		goto l
	}
k:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = c
	B = 1
	C = 16
	aa = m.G0
	g = aa - C
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = d + C
	ab = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49])))
	if k == ab {
		goto m
	}
	ac = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[49]))) = ac
	ad = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[50]))) = ad + -1
	Fn2197(m, k)
	a = m.M
	f = k
n:
	*(*int32)(unsafe.Add(a, uint32(f+12))) = -1
	E = B
	s = f + 16
	F = 0
o:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = G + 4
	H = 1
	l = *(*int32)(unsafe.Add(a, uint32(G)))
	if F&H != 0 {
		t = H
		goto p
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+85))))
	t = int32(uint32(af&64) >> 6)
p:
	I = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < I {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = I + 1
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	J = E + -1
	if J != 0 {
		E = J
		s = s + 4
		F = t
		goto o
	}
	if t == 0 {
		v = f
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[8]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	u = f + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = u
	P = f + -4
	ag = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ag&3
	Q = K + 3824
	ah = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = ah + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = u
	v = f
d:
	m.G0 = g + 16
	n = v
r:
	T = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < T {
		o = n
		goto a
	}
	U = T + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = U
	if U != 0 {
		o = n
		goto a
	}
	Fn2144(m, c)
	a = m.M
	o = n
	goto a
c:
	c = A
	goto h
e:
	z = Fn4137(m)
	a = m.M
	if z != 0 {
		h = z
		goto g
	}
	A = 0
	goto c
l:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = R + 1
s:
	S = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < S {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = S + 1
t:
	ai = Fn2574(m, c, i)
	a = m.M
	n = ai
	goto r
u:
	v = 0
	goto d
m:
	D = Fn4222(m, 20216096, B)
	a = m.M
	if D != 0 {
		f = D
		goto n
	}
	goto u
j:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ak
	if p == 1 {
		al = Fn4649(m, b+8, b+4)
		a = m.M
		q = al
		goto b
	}
	am = Fn4650(m, b+8, b+4, 0, p)
	a = m.M
	q = am
	goto b
}
func Fn7243(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, o, p, c, q, d, e, f, g, h, i, j, k, b, r, l int32
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	o = *(*int32)(unsafe.Add(a, uint32(n+28)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if o == p {
		d = l0 + 24
		e = *(*int32)(unsafe.Add(a, uint32(d)))
		if e != 0 {
			f = e + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = f
			g = l0 + 12
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			i = 1
			j = h + i
			*(*int32)(unsafe.Add(a, uint32(g))) = j
			k = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			b = *(*int32)(unsafe.Add(a, uint32(k+h<<2+4)))
			if f < i {
			} else {
				if j != 64 {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+12))) = 0
					r = *(*int32)(unsafe.Add(a, uint32(k+260)))
					*(*int32)(unsafe.Add(a, uint32(l0+8))) = r
				}
			}
			l = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < l {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
			}
			return b
		}
		return 0
	}
	c = 0
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = c
	q = *(*int32)(unsafe.Add(a, _consts[26]))
	Fn4116(m, q, 16885447)
	a = m.M
	return c
}
func Fn7247(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, l, n, o, d, p, e, f, g, h, i, j, b, q, k int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if c != 0 {
		l = *(*int32)(unsafe.Add(a, uint32(l0+16)))
		n = *(*int32)(unsafe.Add(a, uint32(l+28)))
		o = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if n == o {
			e = -1
			f = c + e
			*(*int32)(unsafe.Add(a, uint32(l0+24))) = f
			g = l0 + 12
			h = *(*int32)(unsafe.Add(a, uint32(g)))
			i = h + e
			*(*int32)(unsafe.Add(a, uint32(g))) = i
			j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
			b = *(*int32)(unsafe.Add(a, uint32(j+h<<2+4)))
			if f < 1 {
			} else {
				if -1 < i {
				} else {
					*(*int32)(unsafe.Add(a, uint32(l0+12))) = 63
					q = *(*int32)(unsafe.Add(a, uint32(j)))
					*(*int32)(unsafe.Add(a, uint32(l0+8))) = q
				}
			}
			k = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < k {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
			}
			return b
		}
		d = 0
		*(*int32)(unsafe.Add(a, uint32(l0+24))) = d
		p = *(*int32)(unsafe.Add(a, _consts[26]))
		Fn4116(m, p, 16885447)
		a = m.M
		return d
	}
	return 0
}
func Fn7278(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, b, e, l, f, c, g, h, n, o, i, j, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = Fn2158(m, l0, 20286236, b+12)
	a = m.M
	if e < 1 {
		i = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn2163(m, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	if f < 1 {
		i = f
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, o, 17015398)
	a = m.M
	d = n
c:
	m.G0 = b + 16
	return d
a:
	if i != 0 {
		d = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
d:
	d = l0
	goto c
}
func Fn7294(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, b, e, l, f, c, g, h, n, o, i, j, d int32
	k = m.G0
	b = k - 16
	m.G0 = b
	e = Fn2158(m, l0, 20286236, b+12)
	a = m.M
	if e < 1 {
		i = e
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	f = Fn2163(m, l)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < g {
		goto b
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	if h != 0 {
		goto b
	}
	Fn2144(m, c)
	a = m.M
b:
	if f < 1 {
		i = f
		goto a
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4116(m, o, 17015398)
	a = m.M
	d = n
c:
	m.G0 = b + 16
	return d
a:
	if i != 0 {
		d = 0
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < j {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = j + 1
d:
	d = l0
	goto c
}
func Fn7385(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, Z, f, aa, v, w, o, ab, x, p, ac, ad, g, q, ae, y int32
	var z, A, af, b, B, C, ag, ah, ai, c, d, h, D, E, aj, i int32
	var F, G, H, I, ak, J, K, al, am, an, r int32
	var L, N, O, P, Q, R, s, S, ao, ap, T, t, aq, U, ar, V int64
	var as, W, X, at, k, j, l, u, e, Y int64
	_ = an
	n = 0
	Z = m.G0
	f = Z - 16
	m.G0 = f
	aa = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aa == n {
		goto c
	}
	L = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if L == -1 {
		goto c
	}
	N = *(*int64)(unsafe.Add(a, uint32(l0+80)))
	if N == L {
		goto c
	}
	O = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	P = 0
	v = l0 + 64
	Q = *(*int64)(unsafe.Add(a, uint32(v)))
	if Q < P {
		goto k
	}
	R = Q - O
l:
	s = O - N + R
	if s == 0 {
		goto e
	}
	S = 0
	ao = Fn7388(m, l0, S-s, 1)
	a = m.M
	if S <= ao {
		goto m
	}
	b = 0
a:
	m.G0 = f + 16
	if b == 0 {
		r = n
		goto f
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		goto g
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C != 0 {
		goto g
	}
	Fn2144(m, b)
	a = m.M
g:
	ag = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if ag == 0 {
		goto n
	}
	ar = *(*int64)(unsafe.Add(a, uint32(l0+72)))
	if ar != -1 {
		goto o
	}
	V = 0
	ah = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ah == 0 {
		k = V
		goto d
	}
	as = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	if as == -1 {
		k = V
		goto d
	}
o:
	W = 0
	X = *(*int64)(unsafe.Add(a, uint32(l0+64)))
	if X < W {
		k = W
		goto d
	}
	at = *(*int64)(unsafe.Add(a, uint32(l0+56)))
	k = at - X
d:
	ai = m.G0
	c = ai - 32
	m.G0 = c
	j = -1
	d = Fn1669(m, k)
	a = m.M
	if d == 0 {
		e = j
		goto b
	}
	h = Fn1648(m, 1)
	a = m.M
	if h != 0 {
		goto p
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < D {
		e = j
		goto b
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	if E != 0 {
		e = j
		goto b
	}
	Fn2144(m, d)
	a = m.M
	e = j
b:
	m.G0 = c + 32
	Y = -1
	*(*int64)(unsafe.Add(a, uint32(l0+72))) = Y
	if e == Y {
		r = n
		goto f
	}
n:
	r = 20198636
f:
	return r
c:
	*(*int64)(unsafe.Add(a, uint32(l0+88))) = -1
	*(*int64)(unsafe.Add(a, uint32(l0+80))) = 0
	b = 20198636
	goto a
e:
	o = l0 + 80
q:
	T = *(*int64)(unsafe.Add(a, uint32(l0+88)))
	t = *(*int64)(unsafe.Add(a, uint32(o)))
	if T <= t {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	x = Fn7389(m, l0, ab+base.I32_wrap_i64(t), base.I32_wrap_i64(T-t))
	a = m.M
	switch x + 2 {
	case 0:
		goto r
	case 1:
		b = 0
		goto a
	default:
	}
	aq = *(*int64)(unsafe.Add(a, uint32(o)))
	U = aq + base.I64_extend_i32_u(x)
	*(*int64)(unsafe.Add(a, uint32(v))) = U
	*(*int64)(unsafe.Add(a, uint32(o))) = U
	A = 0
	af = Fn6923(m)
	a = m.M
	if A <= af {
		goto q
	}
	b = A
	goto a
k:
	R = P
	goto l
m:
	w = l0 + 64
	ap = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(w))) = ap - s
	goto e
r:
	Fn4127(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 16904159
	p = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	ac = *(*int32)(unsafe.Add(a, _consts[21]))
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	ad = *(*int32)(unsafe.Add(a, _consts[118]))
	g = Fn867(m, ad, 16876901, f)
	a = m.M
	if g == p {
		b = p
		goto a
	}
	q = 0
	ae = *(*int32)(unsafe.Add(a, _consts[118]))
	Fn4111(m, ae, g)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < y {
		b = q
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = z
	if z != 0 {
		b = q
		goto a
	}
	Fn2144(m, g)
	a = m.M
	b = q
	goto a
p:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d
	i = Fn874(m, aj, 20298564, c+16)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < F {
		goto h
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	if G != 0 {
		goto h
	}
	Fn2144(m, d)
	a = m.M
h:
	H = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < H {
		goto i
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = I
	if I != 0 {
		goto i
	}
	Fn2144(m, h)
	a = m.M
i:
	if i == 0 {
		e = j
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, _consts[2]))
	l = Fn7260(m, i, ak)
	a = m.M
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto j
	}
	K = J + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = K
	if K != 0 {
		goto j
	}
	Fn2144(m, i)
	a = m.M
j:
	u = -1
	if u < l {
		goto s
	}
	al = Fn4117(m)
	a = m.M
	if al != 0 {
		e = u
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c))) = l
	am = *(*int32)(unsafe.Add(a, _consts[99]))
	an = Fn4103(m, am, 16945270, c)
	a = m.M
	e = u
	goto b
s:
	*(*int64)(unsafe.Add(a, uint32(l0+40))) = l
	e = l
	goto b
}
func Fn7405(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, b, f, n, g, o, d, h, i, p, q, r, j, s, t, u int32
	var v, w, e, x, y, k, z, A, B, c int32
	_ = w
	l = m.G0
	b = l - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = -1
	if uint32(l2) < 2 {
		goto e
	}
	f = 0
	n = Fn4245(m, 16920495, l2, f, 1)
	a = m.M
	if n == f {
		c = f
		goto a
	}
e:
	if l2 < 1 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = m.G0
	d = o - 16
	m.G0 = d
	if g == 20198636 {
		e = 1
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+4)))
	i = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if i == 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(i+132)))
	if p == 0 {
		goto d
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[12]))
	j = Fn505(m, g, r)
	a = m.M
	if j != -1 {
		goto f
	}
	s = Fn4117(m)
	a = m.M
	if s != 0 {
		e = q
		goto b
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = j
	e = 1
b:
	m.G0 = d + 16
	if e != 0 {
		goto c
	}
	c = 0
a:
	m.G0 = b + 16
	return c
c:
	x = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if 0 < x {
		goto g
	}
	y = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if z == y {
		goto h
	}
	Fn4116(m, k, 16954067)
	a = m.M
	c = 0
	goto a
d:
	t = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = t
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[1]))
	w = Fn4103(m, v, 17044222, d)
	a = m.M
	e = u
	goto b
g:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	B = Fn7381(m, l0, A)
	a = m.M
	c = B
	goto a
h:
	Fn4116(m, k, 16801249)
	a = m.M
	c = 0
	goto a
}
func Fn7471(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, q, d, e, h, i, f, c, r, j, s, k, l, g, n, o int32
	var p int32
	b = 0
	q = m.G0
	d = q - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
	e = Fn873(m, 20290124, d+12, -2147483647, b)
	a = m.M
	if e != 0 {
		goto d
	}
	f = -1
a:
	m.G0 = d + 16
	if f < 0 {
		p = b
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if c != 0 {
		goto e
	}
	r = 0
	j = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if r < s {
		goto f
	}
	Fn4116(m, j, 16801249)
	a = m.M
	return 0
c:
	return p
d:
	h = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < h {
		f = b
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	if i != 0 {
		f = b
		goto a
	}
	Fn2144(m, e)
	a = m.M
	f = b
	goto a
e:
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		g = c
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = k + 1
	l = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if l == 0 {
		goto b
	}
	g = l
g:
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	if o != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = 1
	p = c
	goto c
f:
	Fn4116(m, j, 16954031)
	a = m.M
	return 0
}
func Fn7478(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, b, e, g, l, h, f, i, j, c int32
	k = m.G0
	d = k - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if b != 0 {
		h = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < h {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
		}
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
		f = Fn873(m, l1, d+12, -2147483647, 0)
		a = m.M
		i = *(*int32)(unsafe.Add(a, uint32(b)))
		if 1073741823 < i {
			c = f
		} else {
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			if j != 0 {
				c = f
			} else {
				Fn2144(m, b)
				a = m.M
				c = f
			}
		}
	} else {
		e = 0
		g = *(*int32)(unsafe.Add(a, _consts[2]))
		l = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		if e < l {
			Fn4116(m, g, 16954031)
			a = m.M
			c = e
		} else {
			Fn4116(m, g, 16801249)
			a = m.M
			c = e
		}
	}
	m.G0 = d + 16
	return c
}
func Fn7491(m *base.Module, l0 int32, l1 int64, l2 int32) int32 {
	a := m.M
	var r, b, j, s, t, u, e, g, l, v, w, x, c, y, z, A int32
	var B, C, D, E, h, n, o, d, f, k, p, q, i int32
	_ = D
	r = m.G0
	b = r - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if l1 != 0 {
		goto c
	}
	if l2 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	s = Fn873(m, 20298060, b+12, -2147483647, 0)
	a = m.M
	f = s
d:
	if f != 0 {
		goto e
	}
	i = -1
b:
	m.G0 = b + 16
	return i
c:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = 17063712
	t = 0
	u = m.G0
	e = u - 16
	m.G0 = e
	g = *(*int32)(unsafe.Add(a, _consts[4]))
	if j == t {
		goto f
	}
	c = Fn2167(m, j, 20298988)
	a = m.M
	if c != 0 {
		goto g
	}
	d = 0
a:
	m.G0 = e + 16
	f = d
	goto d
f:
	l = *(*int32)(unsafe.Add(a, uint32(g+88)))
	if l == 0 {
		goto h
	}
	v = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if v != 0 {
		d = 0
		goto a
	}
h:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4115(m, g, x, 16920368)
	a = m.M
	d = w
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	y = Fn2184(m, c)
	a = m.M
	if y != 0 {
		goto i
	}
	z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	A = *(*int32)(unsafe.Add(a, uint32(z+12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = A
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[1]))
	D = Fn4108(m, g, C, 16927714, e)
	a = m.M
	h = B
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < n {
		d = h
		goto a
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	if o != 0 {
		d = h
		goto a
	}
	Fn2144(m, c)
	a = m.M
	d = h
	goto a
i:
	E = Fn868(m, g, c, 17038937, b)
	a = m.M
	h = E
	goto j
e:
	k = 0
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		i = k
		goto b
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = q
	if q != 0 {
		i = k
		goto b
	}
	Fn2144(m, f)
	a = m.M
	i = k
	goto b
}
func Fn7517(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, d, e, f, c, g, j, h, k, l, n, i int32
	_ = l
	b = l1 + 1
	if b < 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(int32(uint32(d)>>1)) <= uint32(b) {
		goto c
	}
	c = l1 + 2
b:
	if 1073741823 < uint32(c) {
		goto a
	}
	g = l0 + 8
	j = *(*int32)(unsafe.Add(a, uint32(g)))
	h = Fn2364(m, j, c<<2)
	a = m.M
	if h != 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[4]))
	l = Fn1132(m, k)
	a = m.M
e:
	i = -1
f:
	return i
a:
	n = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, n, 16929141)
	a = m.M
	goto e
c:
	if uint32(b) < uint32(d) {
		i = 0
		goto f
	}
	if base.F64_lt(base.F64_mul(base.F64_convert_i32_u(d), float64(1.125)), base.F64_convert_i32_u(b)) != 0 {
		goto g
	}
	e = 3
	if uint32(b) < 9 {
		goto h
	}
	f = 6
i:
	c = int32(uint32(b)>>(uint(e)%32)) + b + f
	goto b
g:
	c = l1 + 2
	goto b
h:
	f = e
	goto i
d:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = c
	return 0
}
func Fn7556(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, z, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		i = s & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
		u = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = u
		v = *(*int32)(unsafe.Add(a, _consts[8]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2365(m, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = r
		if r != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7570(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, z, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		i = s & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
		u = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = u
		v = *(*int32)(unsafe.Add(a, _consts[8]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2365(m, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = r
		if r != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7608(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, s, i, j, t, u, v, k, w, x, c, l int32
	var n, d, o, p, y, z, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		s = *(*int32)(unsafe.Add(a, uint32(f)))
		i = s & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		t = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = t&3 | i
		u = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = u
		v = *(*int32)(unsafe.Add(a, _consts[8]))
		k = v + 3824
		w = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = w + -1
		x = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = x & 1
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		o = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < o {
		} else {
			p = o + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = p
			if p != 0 {
			} else {
				Fn2144(m, d)
				a = m.M
			}
		}
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	Fn2365(m, y)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[z].(func(*base.Module, int32))(m, l0)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
	} else {
		r = q + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = r
		if r != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7634(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, f, g, h, i, j, c, k, l, n, o, s, d, p, q, r int32
	var b int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 0 {
		goto b
	}
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, e, l2)
	a = m.M
	if f != 0 {
		b = f
		goto a
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if g == 0 {
		goto c
	}
	h = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if h != 0 {
		b = h
		goto a
	}
c:
	i = l0 + 12
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j < 1 {
		goto d
	}
	c = l0 + 24
	k = j
	l = 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(c)))
	if n == 0 {
		d = k
		goto f
	}
	o = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, n, l2)
	a = m.M
	if o != 0 {
		b = o
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	d = s
f:
	p = l + 1
	if p < d {
		c = c + 4
		k = d
		l = p
		goto e
	}
d:
	q = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if q == 0 {
		goto g
	}
	r = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, q, l2)
	a = m.M
	if r != 0 {
		b = r
		goto a
	}
g:
	b = 0
a:
	return b
}
func Fn7707(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var Q, o, i, t, u, v, d, p, R, l, S, w, x, T, U, V int32
	var W, y, q, X, Y, z, c, A, e, B, n, C, D, f, j, E int32
	var Z, aa, ab, F, ac, ad, ae, af, ag, g, G, H, I, J, h, K int32
	var ah, ai, r, aj, ak, L, N, b, s, O, P, k int32
	_, _ = W, ak
	Q = m.G0
	o = Q - 16
	m.G0 = o
	if l1 == 0 {
		goto d
	}
	if l2 != 1 {
		goto d
	}
	if l3 == 0 {
		v = l1
		goto g
	}
d:
	i = 0
	t = 1
	u = Fn4244(m, l1, l2, i, l3, 20495340, t, t, i, i, o+12)
	a = m.M
	if u == i {
		k = i
		goto c
	}
	v = u
g:
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	p = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	R = m.G0
	l = R - 16
	m.G0 = l
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p+85))))
	if S&2 != 0 {
		goto h
	}
	x = 16917258
i:
	T = *(*int32)(unsafe.Add(a, uint32(p+12)))
	*(*int32)(unsafe.Add(a, uint32(l))) = T
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[1]))
	W = Fn4103(m, V, x, l)
	a = m.M
	y = U
j:
	m.G0 = l + 16
	q = *(*int32)(unsafe.Add(a, uint32(y+12)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Y = m.G0
	z = 16
	c = Y - z
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(q+z)))
	if A != 0 {
		f = A
		goto b
	}
	e = Fn4415(m, 16917040, 16914661)
	a = m.M
	if e != 0 {
		goto k
	}
	b = 0
a:
	m.G0 = c + 16
	if b != 0 {
		goto l
	}
	k = 0
c:
	m.G0 = o + 16
	return k
l:
	s = Fn7692(m, b, l0)
	a = m.M
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		k = s
		goto c
	}
	P = O + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		k = s
		goto c
	}
	Fn2144(m, b)
	a = m.M
	k = s
	goto c
h:
	w = *(*int32)(unsafe.Add(a, uint32(p+448)))
	if w != 0 {
		y = w
		goto j
	}
	x = 16923433
	goto i
b:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = X
	j = 0
	E = Fn859(m, f, c+8, 2, j)
	a = m.M
	if E != 0 {
		h = E
		goto m
	}
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[1]))
	ab = Fn4122(m, aa)
	a = m.M
	if ab == Z {
		b = j
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if F == 20225472 {
		goto e
	}
	ac = *(*int32)(unsafe.Add(a, uint32(F+84)))
	if ac&268435456 == 0 {
		goto e
	}
	Fn4127(m)
	a = m.M
	ad = Fn3060(m, d)
	a = m.M
	g = ad
n:
	if g == 0 {
		b = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	G = 0
	H = Fn859(m, f, c+8, 2, G)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < I {
		goto f
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = J
	if J != 0 {
		goto f
	}
	Fn2144(m, g)
	a = m.M
f:
	if H == 0 {
		b = G
		goto a
	}
	h = H
m:
	K = *(*int32)(unsafe.Add(a, uint32(h+4)))
	ah = *(*int32)(unsafe.Add(a, uint32(q+12)))
	if K != ah {
		goto o
	}
	b = h
	goto a
k:
	B = q + 16
	n = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = e
	if n == 0 {
		f = e
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < C {
		f = e
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = D
	if D != 0 {
		f = e
		goto b
	}
	Fn2144(m, n)
	a = m.M
	f = e
	goto b
e:
	ae = Fn514(m, d)
	a = m.M
	if ae == 0 {
		b = j
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if af == 20154224 {
		b = j
		goto a
	}
	Fn4127(m)
	a = m.M
	ag = Fn767(m, d)
	a = m.M
	g = ag
	goto n
o:
	ai = *(*int32)(unsafe.Add(a, uint32(K+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = ai
	r = 0
	aj = *(*int32)(unsafe.Add(a, _consts[26]))
	ak = Fn4103(m, aj, 16851275, c)
	a = m.M
	L = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < L {
		b = r
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = N
	if N != 0 {
		b = r
		goto a
	}
	Fn2144(m, h)
	a = m.M
	b = r
	goto a
}
func Fn7764(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var j, B, C, D, E, e int32
	var f, a, k, d, l, n, o, p, F, G, q, H, I, g, r, s int64
	var t, u, v, w, h, x, y, z, A, i, c, J int64
	j = -1
	f = base.I64_extend_i32_s(j) * 1000000000
	*(*int64)(unsafe.Add(b, uint32(l2))) = f
	if l0 == 0 {
		goto f
	}
	B = Fn4873(m, l2, l0, 3, 1000000000)
	b = m.M
	if B < 0 {
		e = j
		goto b
	}
f:
	a = *(*int64)(unsafe.Add(b, uint32(l2)))
	if l1 != 0 {
		goto g
	}
	if a == f {
		goto h
	}
	C = *(*int32)(unsafe.Add(b, _consts[2]))
	Fn4116(m, C, 16893194)
	b = m.M
d:
	e = -1
b:
	return e
e:
	if a == f {
		e = 0
		goto b
	}
	switch int32(3) {
	case 0:
		goto i
	case 1:
		goto j
	case 2:
		goto k
	default:
	}
	if a < 0 {
		goto l
	}
	v = 1000
	w = base.I64_div_u_s(a, v)
	c = w + base.I64_extend_i32_u(base.B2i32(a-w*v != 0))
a:
	J = *(*int64)(unsafe.Add(b, _consts[119]))
	if c <= J {
		e = 0
		goto b
	}
	E = *(*int32)(unsafe.Add(b, _consts[12]))
	Fn4116(m, E, 16928991)
	b = m.M
	goto d
h:
	*(*int64)(unsafe.Add(b, uint32(l2))) = 0
	return 0
g:
	if -1 < a {
		goto e
	}
	if a == f {
		goto e
	}
	D = *(*int32)(unsafe.Add(b, _consts[2]))
	Fn4116(m, D, 16872256)
	b = m.M
	goto d
c:
	c = i
	goto a
i:
	if a < 0 {
		goto m
	}
	I = base.I64_div_u_s(a, int64(1000))
	c = I
	goto a
j:
	if a < 0 {
		goto n
	}
	p = 1000
	F = base.I64_div_u_s(a, p)
	G = base.I64_rem_u_s(a, p)
	c = F + base.I64_extend_i32_u(base.B2i32(G != 0))
	goto a
k:
	k = 1000
	d = base.I64_div_s(a, k)
	l = a - d*k
	n = l >> 63
	o = l ^ n - n
	if 500 < uint64(o) {
		goto o
	}
	if d&1 == 0 {
		i = d
		goto c
	}
	if o != 500 {
		i = d
		goto c
	}
o:
	if !(a < 0) {
		c = d + 1
		goto a
	}
	c = d + -1
	goto a
n:
	q = 0
	H = base.I64_div_u_s(q-a, int64(1000))
	c = q - H
	goto a
m:
	g = 0
	r = g - a
	s = 1000
	t = base.I64_div_u_s(r, s)
	if r-t*s != g {
		goto p
	}
	u = g
q:
	c = u - t
	goto a
p:
	u = -1
	goto q
l:
	h = 0
	x = h - a
	y = 1000
	z = base.I64_div_u_s(x, y)
	if x-z*y != h {
		goto r
	}
	A = h
s:
	i = A - z
	goto c
r:
	A = -1
	goto s
}
func Fn7865(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, v, w, x, l, y, d, z, f, A, n, o, g, p, q, B int32
	var h, C, r, D, E, F, G, i, j, b, s, e, c, H, t, k int32
	_ = G
	u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if u != 0 {
		goto f
	}
	if l2 == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if v == 0 {
		goto b
	}
f:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, x, 16805521)
	a = m.M
	return w
b:
	l = 20498752
	y = m.G0
	d = y - 16
	m.G0 = d
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0+85))))
	if z&2 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0+448)))
	if f == 0 {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, uint32(f+44)))
	if A == l {
		i = f
		goto d
	}
g:
	n = *(*int32)(unsafe.Add(a, uint32(l0+172)))
	o = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if o < 2 {
		goto c
	}
	g = n + 20
	p = o + -1
h:
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(q+85))))
	if B&2 == 0 {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(q+448)))
	if h == 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(h+44)))
	if C == l {
		i = h
		goto d
	}
e:
	r = p + -1
	if r != 0 {
		g = g + 4
		p = r
		goto h
	}
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	G = Fn4103(m, F, 16923199, d)
	a = m.M
	i = E
d:
	m.G0 = d + 16
	j = *(*int32)(unsafe.Add(a, uint32(i+12)))
	b = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if b == 0 {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		k = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s + 1
	return b
a:
	return k
i:
	e = 0
	c = Fn2626(m, l0, e, e)
	a = m.M
	if c == e {
		k = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if H != 0 {
		goto j
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
k:
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
j:
	k = c
	goto a
}
func Fn7887(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, e, f, l, c, g, h, n, b, i, j, k int32
	d = l0 + 12
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	if e == l0 {
		c = 0
	} else {
		f = l0 + 8
		l = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(l+12))) = 0
		*(*int32)(unsafe.Add(a, uint32(f))) = l0
		*(*int32)(unsafe.Add(a, uint32(d))) = l0
		c = e
	}
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+40))) = g
	h = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if n != 4266 {
		Fn1819(m, h)
		a = m.M
	} else {
		Fn1819(m, h)
		a = m.M
	}
	if c == 0 {
	} else {
		b = c
		for {
			i = *(*int32)(unsafe.Add(a, uint32(b+12)))
			j = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < j {
			} else {
				k = j + -1
				*(*int32)(unsafe.Add(a, uint32(b))) = k
				if k != 0 {
				} else {
					Fn2144(m, b)
					a = m.M
				}
			}
			if i != 0 {
				b = i
				continue
			}
			break
			break
		}
	}
	return 20198636
}
func Fn7892(m *base.Module, l0 int32) {
	a := m.M
	var b, g, e, h, f, u, i, j, v, w, x, k, y, z, l, c int32
	var n, o, p, d, q, r, A, s, t int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
	} else {
		h = -4
		f = l0 + h
		u = *(*int32)(unsafe.Add(a, uint32(f)))
		i = u & h
		*(*int32)(unsafe.Add(a, uint32(i))) = e
		j = e + 4
		v = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = v&3 | i
		w = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = w
		x = *(*int32)(unsafe.Add(a, _consts[8]))
		k = x + 3824
		y = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = y + -1
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = z & 1
	}
	l = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(l)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(c)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(c))) = o
			if o != 0 {
			} else {
				Fn2144(m, c)
				a = m.M
			}
		}
	}
	p = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(p)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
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
	A = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[A].(func(*base.Module, int32))(m, l0)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
	} else {
		t = s + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = t
		if t != 0 {
		} else {
			Fn2144(m, b)
			a = m.M
		}
	}
	return
}
func Fn7987(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, R, c, S, T, U, g, V, s, t, u, v, W, n, o int32
	var w, X, h, x, y, Y, z, i, A, B, C, Z, D, aa, E, p int32
	var b, F, ab, G, ac, H, ad, j, k, ae, af, e, ag, I, l, J int32
	var K, d, ah, L, N, q, r, O, f int32
	_, _ = ag, ah
	if uint32(l2+-1) < 2 {
		goto h
	}
	P = Fn4245(m, 16791013, l2, 1, 2)
	a = m.M
	if P == 0 {
		return 0
	}
h:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 2 <= l2 {
		goto i
	}
	p = 0
c:
	b = Fn503(m, Q, p)
	a = m.M
	if b != -1 {
		goto d
	}
	F = 0
	ab = *(*int32)(unsafe.Add(a, _consts[4]))
	G = *(*int32)(unsafe.Add(a, uint32(ab+88)))
	if G == F {
		H = F
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ac
j:
	if H == 0 {
		goto d
	}
	return 0
i:
	R = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn507(m, R)
	a = m.M
	if c == 0 {
		goto k
	}
	if c != 0 {
		goto l
	}
	Fn4147(m, 16960771, 714)
	a = m.M
e:
	z = -1
m:
	i = z
f:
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
	if i != -1 {
		p = i
		goto c
	}
k:
	C = 0
	Z = *(*int32)(unsafe.Add(a, _consts[4]))
	D = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if D == C {
		E = C
		goto n
	}
	aa = *(*int32)(unsafe.Add(a, uint32(D+4)))
	E = aa
n:
	if E == 0 {
		goto o
	}
	return 0
l:
	S = *(*int32)(unsafe.Add(a, uint32(c+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S+87))))
	if T&1 == 0 {
		U = *(*int32)(unsafe.Add(a, _consts[1]))
		Fn4116(m, U, 16951298)
		a = m.M
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(g)) {
		V = *(*int32)(unsafe.Add(a, uint32(c+12)))
		i = V * (1 - g&3)
		goto f
	}
	s = 3
	t = int32(uint32(g) >> (uint(s) % 32))
	u = g & s
	v = t<<2 + c
	W = *(*int32)(unsafe.Add(a, uint32(v+8)))
	n = W
	o = v + 4
	w = t + -1
p:
	if 3 < uint32(n) {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	h = X | n<<30
	x = w + -1
	if 0 < x {
		n = h
		o = o + -4
		w = x
		goto p
	}
	if h < 0 {
		goto q
	}
	i = h * (1 - u)
	goto f
b:
	Y = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, Y, 16803312)
	a = m.M
	goto e
q:
	if uint32(u) < 2 {
		goto b
	}
	y = -2147483648
	if h == y {
		z = y
		goto m
	}
	goto b
o:
	p = -1
	goto c
d:
	if 1029 < uint32(b+5) {
		goto r
	}
	f = b<<4 + 20252432
a:
	return f
r:
	if 2147483646 < uint32(b+1073741823) {
		goto s
	}
	ad = 0
	j = *(*int32)(unsafe.Add(a, _consts[8]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32])))
	if k == ad {
		goto t
	}
	ae = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[32]))) = ae
	af = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[33]))) = af + -1
	Fn2197(m, k)
	a = m.M
	l = k
u:
	J = b >> 31
	*(*int32)(unsafe.Add(a, uint32(l+12))) = b ^ J - J
	K = 8
	*(*int32)(unsafe.Add(a, uint32(l+K))) = int32(uint32(b)>>30)&2 | K
	f = l
	goto a
s:
	d = Fn2372(m, 20)
	a = m.M
	if d != 0 {
		goto v
	}
	ah = Fn4137(m)
	a = m.M
	f = 0
	goto a
t:
	e = Fn2372(m, 16)
	a = m.M
	if e == 0 {
		ag = Fn4137(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20189268
	I = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < I {
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = I + 1
w:
	Fn2197(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	l = e
	goto u
v:
	L = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20189268
	N = *(*int32)(unsafe.Add(a, _consts[31]))
	if 1073741823 < N {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[31])) = N + 1
x:
	Fn2197(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	q = d + 12
	r = b ^ L - L
y:
	*(*int32)(unsafe.Add(a, uint32(q))) = r & 1073741823
	O = int32(uint32(r) >> 30)
	if O != 0 {
		q = q + 4
		r = O
		goto y
	}
	f = d
	goto a
}
func Fn8015(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var l, b, f, g, n, o, c, h, p, q, r, s, d, t, i, u int32
	var j, k, v, w, x, y, z, e int32
	_ = s
	l = m.G0
	b = l - 32
	m.G0 = b
	f = l2 & 2147483647
	if f == 1 {
		goto a
	}
	g = 1
	n = Fn4245(m, 16868083, f, g, g)
	a = m.M
	if n != 0 {
		goto a
	}
	e = 0
b:
	m.G0 = b + 32
	return e
a:
	if l3 == 0 {
		goto d
	}
	o = m.G0
	c = o - 16
	m.G0 = c
	h = 1
	if l3 == 0 {
		d = h
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if p == 0 {
		d = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 16868083
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	s = Fn4103(m, r, 16806973, c)
	a = m.M
	d = q
c:
	m.G0 = c + 16
	if d == 0 {
		e = 0
		goto b
	}
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	i = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	u = *(*int32)(unsafe.Add(a, uint32(i+8)))
	j = u << 2
	if j == 0 {
		goto e
	}
	base.MemoryCopy(m, b|4, i+16, j)
e:
	k = 8
	v = *(*int32)(unsafe.Add(a, uint32(l0+k)))
	w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	x = *(*int32)(unsafe.Add(a, uint32(w+k)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	z = Fn873(m, v, b, x+1|-2147483648, y)
	a = m.M
	e = z
	goto b
}
func Fn8037(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, h, D, q, k, d, E, i, r, F, e, G, s, t, u, b int32
	var H, c, v, I, l, J, K, L, n, w, x, N, f, o, y, z int32
	var j, p, A, B, g int32
	C = m.G0
	h = C - 16
	m.G0 = h
	if l2 == 0 {
		goto d
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if D == 0 {
		goto d
	}
	q = 12
	k = h + q
	d = 0
	E = m.G0
	i = E - 16
	m.G0 = i
	r = Fn5224(m, l2, i+q, k, d, d, 2)
	a = m.M
	if r == d {
		goto g
	}
	if k == 0 {
		e = d
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = r
	e = d
e:
	m.G0 = i + 16
	if e != 0 {
		goto h
	}
	g = 0
a:
	m.G0 = h + 16
	return g
b:
	H = m.G0
	c = H - 16
	m.G0 = c
	v = Fn3052(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = v
	if v != 0 {
		goto i
	}
	j = -1
c:
	m.G0 = c + 16
	p = base.B2i32(j == 0)
	A = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < A {
		g = p
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = B
	if B != 0 {
		g = p
		goto a
	}
	Fn2144(m, b)
	a = m.M
	g = p
	goto a
d:
	t = 20198636
	u = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < u {
		b = t
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = u + 1
	b = t
	goto b
h:
	G = *(*int32)(unsafe.Add(a, uint32(h)+12))
	s = Fn3047(m, e, G)
	a = m.M
	Fn2361(m, e)
	a = m.M
	if s != 0 {
		b = s
		goto b
	}
	g = 0
	goto a
g:
	F = *(*int32)(unsafe.Add(a, uint32(i)+12))
	e = F
	goto e
i:
	I = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, I, c+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if J&32 != 0 {
		goto j
	}
	if l == 20193232 {
		goto k
	}
	K = Fn2627(m, l, 20193232)
	a = m.M
	if K == 0 {
		goto l
	}
k:
	L = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, L, 16792923)
	a = m.M
	f = -1
f:
	o = *(*int32)(unsafe.Add(a, uint32(c)+12))
	y = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < y {
		j = f
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = z
	if z != 0 {
		j = f
		goto c
	}
	Fn2144(m, o)
	a = m.M
	j = f
	goto c
j:
	n = *(*int32)(unsafe.Add(a, uint32(c)+12))
	w = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < w {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = w + 1
m:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = x + 1
n:
	N = Fn1792(m, l0, n, b)
	a = m.M
	f = N
	goto f
l:
	Fn4147(m, 16960634, 2799)
	a = m.M
	f = -1
	goto f
}
func Fn8040(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var al, p, b, L, q, w, am, an, x, N, y, z, ao, O, ap, P int32
	var h, A, Q, B, i, aq, r, R, ar, d, as, c, S, at, T, s int32
	var U, V, au, av, e, W, aw, C, ax, ay, az, D, X, Y, aA, j int32
	var E, Z, aa, t, aB, f, ab, aC, F, aD, aE, aF, G, ac, ad, aG int32
	var k, H, ae, af, g, ag, ah, l, ai, I, aH, aI, u, aj, n, o int32
	var J, aJ, aK, v, K, ak int32
	al = m.G0
	p = al - 16
	m.G0 = p
	b = l1 + 4
	Fn12408(m)
	a = m.M
	L = Fn12678(m, b, 61)
	a = m.M
	if L != b {
		goto m
	}
	A = 0
n:
	if A == 0 {
		goto h
	}
	Q = 12
	B = p + Q
	i = 0
	aq = m.G0
	r = aq - 16
	m.G0 = r
	R = Fn5224(m, A, r+Q, B, i, i, 2)
	a = m.M
	if R == i {
		goto o
	}
	if B == 0 {
		d = i
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = R
	d = i
i:
	m.G0 = r + 16
	if d == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(a, uint32(p)+12))
	c = Fn3047(m, d, as)
	a = m.M
	if c != 0 {
		goto p
	}
	S = 0
	at = *(*int32)(unsafe.Add(a, _consts[4]))
	T = at + 88
	s = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T))) = S
	if s == S {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < U {
		goto b
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = V
	if V != 0 {
		goto b
	}
	Fn2144(m, s)
	a = m.M
b:
	Fn2361(m, d)
	a = m.M
h:
	au = 20198636
	av = m.G0
	e = av - 16
	m.G0 = e
	W = Fn3052(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = W
	if W != 0 {
		goto q
	}
	t = -1
c:
	m.G0 = e + 16
	l = t
d:
	if l2 == 0 {
		goto e
	}
	if l != 0 {
		goto e
	}
	ai = Fn12678(m, b, 61)
	a = m.M
	if ai == b {
		goto r
	}
	I = ai - b
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b+I))))
	if aH == 0 {
		goto s
	}
r:
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
e:
	m.G0 = p + 16
	return base.B2i32(l == 0)
p:
	Fn2361(m, d)
	a = m.M
	aB = m.G0
	f = aB - 16
	m.G0 = f
	ab = Fn3052(m, l1)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ab
	if ab != 0 {
		goto t
	}
	g = -1
f:
	m.G0 = f + 16
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ag {
		l = g
		goto d
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = ah
	if ah != 0 {
		l = g
		goto d
	}
	Fn2144(m, c)
	a = m.M
	l = g
	goto d
m:
	q = 0
	w = L - b
	am = int32(*(*uint8)(unsafe.Add(a, uint32(b+w))))
	if am != 0 {
		h = q
		goto a
	}
	an = 0
	x = *(*int32)(unsafe.Add(a, _consts[120]))
	if x == an {
		h = q
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	if N == 0 {
		h = q
		goto a
	}
	y = N
	z = x + 4
u:
	ao = Fn12687(m, b, y, w)
	a = m.M
	if ao != 0 {
		goto v
	}
	O = y + w
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	if ap == 61 {
		goto w
	}
v:
	P = *(*int32)(unsafe.Add(a, uint32(z)))
	if P != 0 {
		y = P
		z = z + 4
		goto u
	}
	h = q
a:
	A = h
	goto n
w:
	h = O + 1
	goto a
o:
	ar = *(*int32)(unsafe.Add(a, uint32(r)+12))
	d = ar
	goto i
q:
	aw = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, aw, e+12)
	a = m.M
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(C+87))))
	if ax&32 != 0 {
		goto x
	}
	if C == 20193232 {
		goto y
	}
	ay = Fn2627(m, C, 20193232)
	a = m.M
	if ay == 0 {
		goto z
	}
y:
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, az, 16792923)
	a = m.M
	j = -1
j:
	E = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < Z {
		t = j
		goto c
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = aa
	if aa != 0 {
		t = j
		goto c
	}
	Fn2144(m, E)
	a = m.M
	t = j
	goto c
x:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	X = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < X {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = X + 1
A:
	Y = *(*int32)(unsafe.Add(a, _consts[27]))
	if 1073741823 < Y {
		goto B
	}
	*(*int32)(unsafe.Add(a, _consts[27])) = Y + 1
B:
	aA = Fn1792(m, l0, D, au)
	a = m.M
	j = aA
	goto j
z:
	Fn4147(m, 16960634, 2799)
	a = m.M
	j = -1
	goto j
t:
	aC = *(*int32)(unsafe.Add(a, _consts[8]))
	Fn3054(m, aC, f+12)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(F+87))))
	if aD&32 != 0 {
		goto C
	}
	if F == 20193232 {
		goto D
	}
	aE = Fn2627(m, F, 20193232)
	a = m.M
	if aE == 0 {
		goto E
	}
D:
	aF = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, aF, 16792923)
	a = m.M
	k = -1
k:
	H = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < ae {
		g = k
		goto f
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(H))) = af
	if af != 0 {
		g = k
		goto f
	}
	Fn2144(m, H)
	a = m.M
	g = k
	goto f
C:
	G = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ac {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = ac + 1
F:
	ad = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ad {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ad + 1
G:
	aG = Fn1792(m, l0, G, c)
	a = m.M
	k = aG
	goto k
E:
	Fn4147(m, 16960634, 2799)
	a = m.M
	k = -1
	goto k
s:
	Fn12408(m)
	a = m.M
	aI = 0
	u = *(*int32)(unsafe.Add(a, _consts[120]))
	if u == aI {
		goto g
	}
	aj = *(*int32)(unsafe.Add(a, uint32(u)))
	if aj == 0 {
		goto g
	}
	n = u
	o = aj
	J = u
H:
	aJ = Fn12687(m, b, o, I)
	a = m.M
	if aJ != 0 {
		goto l
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(o+I))))
	if aK != 61 {
		goto l
	}
	Fn12455(m, o, 0)
	a = m.M
	v = n
I:
	K = J + 4
	ak = *(*int32)(unsafe.Add(a, uint32(K)))
	if ak != 0 {
		n = v
		o = ak
		J = K
		goto H
	}
	if K == v {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
g:
	goto e
l:
	if J == n {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = o
J:
	v = n + 4
	goto I
}
func Fn8080(m *base.Module, l0 int32) int32 {
	a := m.M
	var e, w, x, c, y, g, n, z, h, o, i, p, j, A, k, B int32
	var q, d, b, C, r, D, l, s, t, u, E, f, F, G, H, I int32
	var v int64
	e = -2
	if l0 == 0 {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if w == 0 {
		d = e
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if x == 0 {
		d = e
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		d = e
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if y != l0 {
		d = e
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch g + -57 {
	case 0, 12, 16, 34, 46, 56:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 47, 48, 49, 50, 51, 52, 53, 54, 55:
		d = e
		goto a
	default:
	}
	if g == 666 {
		goto b
	}
	if g != 42 {
		d = e
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	n = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = n
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = n
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	h = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if -1 < h {
		i = h
		goto c
	}
	o = 0 - h
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = o
	i = o
c:
	if i == 2 {
		goto d
	}
	p = 42
e:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = p
	if i != 2 {
		goto f
	}
	j = 0
	A = Fn8076(m, j, j, j)
	a = m.M
	q = A
g:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = -2
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = q
	Fn8100(m, c)
	a = m.M
	d = 0
a:
	if d != 0 {
		goto h
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	C = *(*int32)(unsafe.Add(a, uint32(b)+44))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C << (uint(r) % 32)
	D = *(*int32)(unsafe.Add(a, uint32(b)+76))
	l = D<<(uint(r)%32) + -2
	s = *(*int32)(unsafe.Add(a, uint32(b)+68))
	t = 0
	*(*uint16)(unsafe.Add(a, uint32(l+s))) = uint16(t)
	if l == t {
		goto i
	}
	base.MemoryFill(m, s, int32(0), l)
i:
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[33]))) = u
	v = 8589934592
	*(*int64)(unsafe.Add(a, uint32(b)+116)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = u
	E = *(*int32)(unsafe.Add(a, uint32(b)+132))
	f = E * 12
	F = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[121]))))
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = F
	G = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[122]))))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = G
	H = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[123]))))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = H
	I = int32(*(*uint16)(unsafe.Add(a, uint32(f)+uint32(_consts[124]))))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = I
h:
	return d
d:
	p = 57
	goto e
f:
	k = 0
	B = Fn8073(m, k, k, k)
	a = m.M
	q = B
	goto g
}
func Fn8135(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var e, n, f, a, o, g, h, b, i, j, c, k, l int32
	e = 0
	n = m.G0
	f = 128
	a = n - f
	m.G0 = a
	base.MemoryFill(m, a, e, f)
	if l1 == e {
	} else {
		base.MemoryCopy(m, a, l2, l1)
	}
	o = 128
	*(*uint8)(unsafe.Add(d, uint32(a+l1))) = uint8(o)
	g = l1 + -56
	if uint32(g) < 4294967231 {
		h = 120
	} else {
		h = 56
	}
	b = base.I32_wrap_i64(l0)
	i = 65280
	j = 16711680
	c = base.I32_wrap_i64(int64(uint64(l0) >> 29))
	k = 24
	l = 8
	*(*int64)(unsafe.Add(d, uint32(a+h))) = base.I64_extend_i32_u(b<<27|int32(uint32(b)>>21)&255|int32(uint32(b)>>5)&i|b<<11&j)<<32 | base.I64_extend_i32_u(c<<(uint(k)%32)|int32(uint32(c)>>(uint(k)%32))|int32(uint32(c)>>(uint(l)%32))&i|c<<(uint(l)%32)&j)
	Fn8134(m, a, l3)
	d = m.M
	if 4294967230 < uint32(g) {
	} else {
		Fn8134(m, a+64, l3)
		d = m.M
	}
	m.G0 = a + 128
	return
}
func Fn8139(m *base.Module, l0 int64, l1 int32, l2 int32, l3 int32) {
	d := m.M
	var e, n, f, a, o, g, h, b, i, j, c, k, l int32
	e = 0
	n = m.G0
	f = 128
	a = n - f
	m.G0 = a
	base.MemoryFill(m, a, e, f)
	if l1 == e {
	} else {
		base.MemoryCopy(m, a, l2, l1)
	}
	o = 128
	*(*uint8)(unsafe.Add(d, uint32(a+l1))) = uint8(o)
	g = l1 + -56
	if uint32(g) < 4294967231 {
		h = 120
	} else {
		h = 56
	}
	b = base.I32_wrap_i64(l0)
	i = 65280
	j = 16711680
	c = base.I32_wrap_i64(int64(uint64(l0) >> 29))
	k = 24
	l = 8
	*(*int64)(unsafe.Add(d, uint32(a+h))) = base.I64_extend_i32_u(b<<27|int32(uint32(b)>>21)&255|int32(uint32(b)>>5)&i|b<<11&j)<<32 | base.I64_extend_i32_u(c<<(uint(k)%32)|int32(uint32(c)>>(uint(k)%32))|int32(uint32(c)>>(uint(l)%32))&i|c<<(uint(l)%32)&j)
	Fn8134(m, a, l3)
	d = m.M
	if 4294967230 < uint32(g) {
	} else {
		Fn8134(m, a+64, l3)
		d = m.M
	}
	m.G0 = a + 128
	return
}
func Fn8160(m *base.Module, l0 int32) int32 {
	a := m.M
	var i, h, j, k, l, n, o, p, q, r int64
	var s, c, f, d, t, g, b, u, e int32
	i = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = base.I32_wrap_i64(base.I64_extend_i32_u(int32(128)) * base.I64_extend_i32_u(int32(1)))
	d = Fn12723(m, f)
	a = m.M
	if d == 0 {
		goto a
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(d+-4))))
	if t&3 == 0 {
		goto a
	}
	if f == 0 {
		goto a
	}
	base.MemoryFill(m, d, int32(0), f)
a:
	if d == 0 {
		goto d
	}
	base.MemoryCopy(m, d, s, int32(128))
	h = base.I64_extend_i32_u(int32(8))
	g = base.I32_wrap_i64(h * h)
	b = Fn12723(m, g)
	a = m.M
	if b == 0 {
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(b+-4))))
	if u&3 == 0 {
		goto b
	}
	if g == 0 {
		goto b
	}
	base.MemoryFill(m, b, int32(0), g)
b:
	if b == 0 {
		goto c
	}
	j = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = j
	k = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = k
	l = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = l
	n = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = n
	o = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o
	p = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p
	q = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	r = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r
	e = Fn12723(m, 16)
	a = m.M
	if e == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(e))) = b
	return e
d:
	return 0
c:
	Fn12726(m, d)
	a = m.M
	goto d
e:
	Fn12726(m, b)
	a = m.M
	goto c
	goto c
}
func Fn8248(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, c, d, k, l, e, n, o, f, g, p, q, r, s, t int32
	var h, u, i int32
	j = m.G0
	b = j - 16
	m.G0 = b
	c = l0 + 164
	d = l0 + 248
	k = *(*int32)(unsafe.Add(a, uint32(d)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+252))))
	if l != 0 {
		goto a
	}
	e = 4455
b:
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, l0+168, c, k)
	a = m.M
	if n != 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	f = Fn8260(m, l0, o)
	a = m.M
	if f != 0 {
		i = f
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4456
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	g = *(*int32)(unsafe.Add(a, uint32(c)))
	p = *(*int32)(unsafe.Add(a, uint32(g)))
	q = m.T0[p].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, l1, l2, b+12)
	a = m.M
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	h = 0
	u = Fn8326(m, l0, r, l1, l2, q, s, l3, base.B2i32(t == h), 1, h)
	a = m.M
	i = u
d:
	m.G0 = b + 16
	return i
a:
	e = 4454
	goto b
}
func Fn8337(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var i, b, j, k, e, c, f, g, l, n, o, p, q, h, r, d int32
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	j = *(*int32)(unsafe.Add(a, uint32(l0+164)))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
	e = Fn8336(m, l0, j, b+8, l2, l3, base.B2i32(k == 0))
	a = m.M
	if e != 0 {
		d = e
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if c != 0 {
			*(*int32)(unsafe.Add(a, uint32(l0+300))) = 4456
			*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
			f = l0 + 164
			g = *(*int32)(unsafe.Add(a, uint32(f)))
			l = *(*int32)(unsafe.Add(a, uint32(g)))
			n = m.T0[l].(func(*base.Module, int32, int32, int32, int32) int32)(m, g, c, l2, b+12)
			a = m.M
			o = *(*int32)(unsafe.Add(a, uint32(f)))
			p = *(*int32)(unsafe.Add(a, uint32(b)+12))
			q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+524))))
			h = 0
			r = Fn8326(m, l0, o, c, l2, n, p, l3, base.B2i32(q == h), 1, h)
			a = m.M
			d = r
		} else {
			d = 0
		}
	}
	m.G0 = b + 16
	return d
}
func Fn8372(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var d, e, g, h, i, j, k, b, c, f int32
	switch l1 + -15 {
	case 0:
		f = 3
		goto c
	default:
	case 2:
		goto d
	case 3:
		goto e
	case 10:
		b = 7
		c = 4484
		goto a
	}
	if l1 != 28 {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if k != 0 {
		goto b
	}
	return 59
c:
	return f
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = c
	f = b
	goto c
b:
	b = -1
	c = 4479
	goto a
e:
	d = 3
	e = l4 + 24
	g = *(*int32)(unsafe.Add(a, uint32(e)))
	h = m.T0[g].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19568964)
	a = m.M
	if h == 0 {
		goto f
	}
	b = d
	c = 4486
	goto a
d:
	b = 8
	c = 4485
	goto a
f:
	i = *(*int32)(unsafe.Add(a, uint32(e)))
	j = m.T0[i].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19568971)
	a = m.M
	if j == 0 {
		goto b
	}
	b = d
	c = 4487
	goto a
}
func Fn8384(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	switch l1 + -15 {
	case 0:
		b = 11
		goto a
	default:
	case 3:
		goto c
	case 12:
		goto d
	}
	if l1 != 28 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h == 0 {
		b = 59
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
a:
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 11
	return 12
c:
	c = l4 + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19568964)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4500
		return 11
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19568971)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4501
	return 11
}
func Fn8386(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, d, e, f, g, h, c int32
	switch l1 + -15 {
	case 0:
		c = 39
		goto b
	default:
	case 3:
		goto c
	case 8:
		goto d
	}
	if l1 != 28 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h != 0 {
		goto a
	}
	return 59
b:
	return c
a:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	c = -1
	goto b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4504
	*(*int32)(unsafe.Add(a, uint32(l0+4))) = 1
	return 44
c:
	b = l4 + 24
	d = *(*int32)(unsafe.Add(a, uint32(b)))
	e = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19569102)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
		*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
		return 42
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19569108)
	a = m.M
	if g == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 39
	return 41
}
func Fn8388(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, b int32
	switch l1 + -15 {
	case 0:
		b = 11
		goto a
	default:
	case 3:
		goto c
	case 12:
		goto d
	}
	if l1 != 28 {
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if h == 0 {
		b = 59
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4479
	b = -1
a:
	return b
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4502
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 11
	return 12
c:
	c = l4 + 24
	d = *(*int32)(unsafe.Add(a, uint32(c)))
	e = m.T0[d].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19568964)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = 4507
		return 11
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	g = m.T0[f].(func(*base.Module, int32, int32, int32, int32) int32)(m, l4, l2, l3, 19568971)
	a = m.M
	if g == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 4508
	return 11
}
func Fn8423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var f, k, b, c, l, g, n, o, p, h, q, r, s, i, d, e int32
	var j int32
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(l2) <= uint32(f) {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	b = f
	c = k
b:
	if uint32(l4) <= uint32(c) {
		goto c
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0+372+l<<1))))
	if g != 0 {
		goto d
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0+368)))
	o = *(*int32)(unsafe.Add(a, uint32(l0+364)))
	p = m.T0[o].(func(*base.Module, int32, int32) int32)(m, n, b)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+q))))
	s = *(*int32)(unsafe.Add(a, uint32(l3)))
	i = p
	d = h + r + -3
	e = s
e:
	*(*int32)(unsafe.Add(a, uint32(l1))) = d
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(i)
	j = e + 2
	*(*int32)(unsafe.Add(a, uint32(l3))) = j
	if uint32(d) < uint32(l2) {
		b = d
		c = j
		goto b
	}
a:
	return 0
c:
	if c != l4 {
		goto a
	}
	return 2
d:
	i = g
	d = b + 1
	e = c
	goto e
}
func Fn8466(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var g, b, c, d, h, e, i, p, j, q, r, k, l, s, n, t int32
	var f, o int32
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	if g == l2 {
		goto a
	}
	b = g
b:
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	d = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	if -1 < d {
		goto c
	}
	h = 2
	if l4-c < h {
		o = h
		goto d
	}
	e = 1
	*(*int32)(unsafe.Add(a, uint32(l3))) = c + e
	i = 192
	p = int32(uint32(d&i)>>6) | i
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(p)
	j = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = j + e
	q = d & 191
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(q)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = r + e
	*(*int32)(unsafe.Add(a, uint32(l1))) = k
	f = k
e:
	if f != l2 {
		b = f
		goto b
	}
a:
	o = 0
d:
	return o
c:
	if c == l4 {
		return 2
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = b + l
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + l
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(s)
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = t
	goto e
}
func Fn8500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.M
	var d, e, f, a, g, q, h, r, c, i, s, j, t, k, l, n int32
	var o, p int32
	d = 2
	e = l1 + d
	f = l2 - e + -2
	if f < d {
		p = 1
		goto b
	}
	a = e
	g = f
f:
	q = int32(*(*uint8)(unsafe.Add(b, uint32(a+1))))
	if q != 0 {
		goto c
	}
	h = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	r = int32(*(*uint8)(unsafe.Add(b, uint32(l0+72+h))))
	c = r + -9
	if 26 < uint32(c) {
		goto d
	}
	i = int32(1) << (uint(c) % 32)
	if i&132499443 != 0 {
		goto a
	}
	if i&139264 != 0 {
		goto g
	}
	if c != 12 {
		goto d
	}
	s = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if s != 9 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(b, uint32(l3))) = a
	return 0
b:
	return p
h:
	p = n
	goto b
a:
	n = 1
	o = g + -2
	if n < o {
		a = a + 2
		g = o
		goto f
	}
	goto h
e:
	l = k & 255
	if l == 64 {
		goto a
	}
	if l != 36 {
		goto c
	}
	goto a
d:
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	k = t
	goto e
g:
	j = base.I32_extend8_s(h)
	if j < 0 {
		k = j
		goto e
	}
	goto a
	goto a
}
func Fn8528(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var e, f, g, b, h, q, c, r, s, d, i, t, j, u, k, l int32
	var n, o, p int32
	e = 2
	f = l1 + e
	g = l2 - f + -2
	if g < e {
		p = 1
		goto b
	}
	b = f
	h = g
f:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if q != 0 {
		goto c
	}
	c = b + 1
	r = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+72+r))))
	d = s + -9
	if 26 < uint32(d) {
		goto d
	}
	i = int32(1) << (uint(d) % 32)
	if i&132499443 != 0 {
		goto a
	}
	if i&139264 != 0 {
		goto g
	}
	if d != 12 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if t != 9 {
		goto a
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return 0
b:
	return p
h:
	p = n
	goto b
a:
	n = 1
	o = h + -2
	if n < o {
		b = b + 2
		h = o
		goto f
	}
	goto h
e:
	l = k & 255
	if l == 64 {
		goto a
	}
	if l != 36 {
		goto c
	}
	goto a
d:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	k = u
	goto e
g:
	j = int32(*(*int8)(unsafe.Add(a, uint32(c))))
	if j < 0 {
		k = j
		goto e
	}
	goto a
	goto a
}
func Fn8605(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, o, g, c, p, h, d, b, q, i, j, f, k, r, l, e int32
	_ = n
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = -1
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = g
d:
	p = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if p != 4608 {
		goto e
	}
	h = c
f:
	d = *(*int32)(unsafe.Add(a, uint32(h)+128))
	if d != 0 {
		goto g
	}
	i = 0
	j = 4608
h:
	f = m.T0[l1].(func(*base.Module, int32, int32) int32)(m, g, l2)
	a = m.M
	if i != 0 {
		e = f
		goto a
	}
	if f != 0 {
		e = f
		goto a
	}
	k = j
i:
	r = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, l1, l2)
	a = m.M
	e = r
a:
	*(*int32)(unsafe.Add(a, _consts[125])) = o
	return e
b:
	e = 0
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if l != 0 {
		c = l
		goto d
	}
	goto b
j:
	if b == 0 {
		goto b
	}
	k = b
	goto i
c:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+85)))
	if q&2 != 0 {
		goto j
	}
	i = base.B2i32(b == 0)
	j = b
	goto h
g:
	b = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if b == 4608 {
		h = d
		goto f
	}
	goto c
	goto c
}
func Fn8660(m *base.Module, l0 int32) {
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
						Fn2144(m, f)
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
		Fn12726(m, k)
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
						Fn2144(m, d)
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
func Fn8666(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var w, c, j, x, y, z, l, n, A, k, B, C, o, f, D, E int32
	var F, G, d, p, q, H, I, J, K, g, r, L, s, b, N, t int32
	var e, h, u, i int32
	var O, P, Q, R, S, T, U, V, v int64
	w = m.G0
	c = w - 48
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if x&32 != 0 {
		goto c
	}
	if j == 20193232 {
		goto d
	}
	y = Fn2627(m, j, 20193232)
	a = m.M
	if y == 0 {
		goto e
	}
d:
	z = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, z, 16792923)
	a = m.M
	k = -1
a:
	if -1 < k {
		v = 0
		goto f
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[4]))
	o = C + 88
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if f == 0 {
		goto g
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+4))
	E = *(*int32)(unsafe.Add(a, _consts[126]))
	if E == 2 {
		goto h
	}
	F = 0
	G = m.G0
	d = G - 16
	m.G0 = d
	p = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = F
	q = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	H = *(*int32)(unsafe.Add(a, _consts[126]))
	if H != 2 {
		goto i
	}
	Fn4273(m, q)
	a = m.M
	I = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = p
	J = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if J == I {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = d + 16
h:
	K = *(*int32)(unsafe.Add(a, _consts[128]))
	if D == K {
		goto j
	}
	g = c + 8
	r = 0
	L = m.G0
	s = 48
	b = L - s
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(r)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(r)
	N = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(N)
	Fn11411(m, b+36, b+47)
	a = m.M
	O = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = R
	m.G0 = b + s
k:
	i = c + 8
	S = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = S
	T = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = T
	U = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = U
	V = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = V
	v = 1
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	m.G0 = c + 48
	return
j:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 1073741823 < l {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = l + 1
l:
	n = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 1073741823 < n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = n + 1
m:
	A = Fn1792(m, l1, l2, l3)
	a = m.M
	k = A
	goto a
e:
	Fn4147(m, 16960634, 2799)
	a = m.M
	k = -1
	goto a
g:
	t = 8
	e = c + t
	h = Fn12722(m, t)
	a = m.M
	if h != 0 {
		goto n
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn11406(m, d+4)
	a = m.M
	goto b
n:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	u = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(u)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(u)
	goto k
}
func Fn8727(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, i, e, f, g int32
	var j int64
	h = m.G0
	b = h - 16
	m.G0 = b
	if l2&1 == 0 {
		goto a
	}
	c = Fn12723(m, 8)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l2) >> 1)
	e = 19578072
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
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8591(m, b+4, l1, l2)
	a = m.M
	d = Fn12723(m, 12)
	a = m.M
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	e = 19577000
	f = d
	goto c
}
func Fn8737(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var i, b, j, k, l, f, n, o, d, e, p, q, g, r, s, t int32
	var c, h int32
	var u, v, w, x int64
	i = m.G0
	b = i - 48
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1+20)))
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	Fn8734(m, b+8, l, j, k)
	a = m.M
	f = 1
	n = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if n != f {
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = x
	h = f
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 48
	return
d:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = *(*int32)(unsafe.Add(a, uint32(b)+12))
	d = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < e {
		goto e
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, q, 16907809)
	a = m.M
	c = p
a:
	if c == 0 {
		goto d
	}
	if !(o < 1) {
		Fn12726(m, d)
		a = m.M
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
	h = 0
	goto c
e:
	if d != 0 {
		g = 0
		r = Fn3050(m, d, e, 1, g, g)
		a = m.M
		c = r
		goto a
	}
	if e == 0 {
		c = 20275416
		goto a
	}
	s = 0
	t = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, t, 16907861)
	a = m.M
	c = s
	goto a
}
func Fn8755(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, j, u, d, k, v, e, l, w, n, x, o, p, y, q int32
	var f, z, A, B, g, h, C, D, i, r, E, c int32
	var F, G, H, I, J, K, L, N, s int64
	_ = x
	t = m.G0
	b = t - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Fn8714(m, j)
	a = m.M
	if u != 0 {
		goto c
	}
	d = b + 8
	k = 0
	v = m.G0
	e = v - 48
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, _consts[129]))
	if l == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	h = k
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.G0 = e + 48
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 1 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(D)+4))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
g:
	m.G0 = b + 80
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	s = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(s)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(s)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto g
d:
	w = *(*int32)(unsafe.Add(a, _consts[129]))
	if w != 0 {
		goto b
	}
	n = Fn882(m, 16987679, 1)
	a = m.M
	if n == 0 {
		goto b
	}
	x = 0
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	if o != 0 {
		goto h
	}
	p = n
i:
	*(*int32)(unsafe.Add(a, _consts[129])) = p
b:
	y = 0
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	if q == y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	h = 0
	goto a
h:
	p = o
	goto i
j:
	f = Fn4125(m)
	a = m.M
	if f == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	if A == 2 {
		goto l
	}
	Fn8564(m, e+47)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, _consts[128]))
	if z == B {
		goto m
	}
	Fn8565(m, e+8, f)
	a = m.M
n:
	g = e + 8
	F = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	h = 1
	goto a
m:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8566(m, e+8)
	a = m.M
	goto n
}
func Fn8757(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, j, u, d, k, v, e, l, w, n, x, o, p, y, q int32
	var f, z, A, B, g, h, C, D, i, r, E, c int32
	var F, G, H, I, J, K, L, N, s int64
	_ = x
	t = m.G0
	b = t - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Fn8715(m, j)
	a = m.M
	if u != 0 {
		goto c
	}
	d = b + 8
	k = 0
	v = m.G0
	e = v - 48
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, _consts[129]))
	if l == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	h = k
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.G0 = e + 48
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 1 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(D)))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
g:
	m.G0 = b + 80
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	s = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(s)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(s)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto g
d:
	w = *(*int32)(unsafe.Add(a, _consts[129]))
	if w != 0 {
		goto b
	}
	n = Fn882(m, 16987679, 1)
	a = m.M
	if n == 0 {
		goto b
	}
	x = 0
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	if o != 0 {
		goto h
	}
	p = n
i:
	*(*int32)(unsafe.Add(a, _consts[129])) = p
b:
	y = 0
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	if q == y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	h = 0
	goto a
h:
	p = o
	goto i
j:
	f = Fn4125(m)
	a = m.M
	if f == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	if A == 2 {
		goto l
	}
	Fn8564(m, e+47)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, _consts[128]))
	if z == B {
		goto m
	}
	Fn8565(m, e+8, f)
	a = m.M
n:
	g = e + 8
	F = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	h = 1
	goto a
m:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8566(m, e+8)
	a = m.M
	goto n
}
func Fn8759(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var t, b, j, u, d, k, v, e, l, w, n, x, o, p, y, q int32
	var f, z, A, B, g, h, C, D, i, r, E, c int32
	var F, G, H, I, J, K, L, N, s int64
	_ = x
	t = m.G0
	b = t - 80
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = Fn8716(m, j)
	a = m.M
	if u != 0 {
		goto c
	}
	d = b + 8
	k = 0
	v = m.G0
	e = v - 48
	m.G0 = e
	l = *(*int32)(unsafe.Add(a, _consts[129]))
	if l == k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l
	h = k
a:
	*(*int32)(unsafe.Add(a, uint32(d))) = h
	m.G0 = e + 48
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if C == 1 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(b)+12))
	i = *(*int32)(unsafe.Add(a, uint32(D)+8))
	r = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < r {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = r + 1
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
g:
	m.G0 = b + 80
	return
e:
	J = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	E = m.G0
	c = E - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 33
	*(*int32)(unsafe.Add(a, uint32(c))) = 19765580
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763416
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 48
	s = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(s)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(s)%64) | base.I64_extend_i32_u(c)
	Fn8594(m, 16780435, c+16, 19765616)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l1
	goto g
d:
	w = *(*int32)(unsafe.Add(a, _consts[129]))
	if w != 0 {
		goto b
	}
	n = Fn882(m, 16987679, 1)
	a = m.M
	if n == 0 {
		goto b
	}
	x = 0
	o = *(*int32)(unsafe.Add(a, _consts[129]))
	if o != 0 {
		goto h
	}
	p = n
i:
	*(*int32)(unsafe.Add(a, _consts[129])) = p
b:
	y = 0
	q = *(*int32)(unsafe.Add(a, _consts[129]))
	if q == y {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = q
	h = 0
	goto a
h:
	p = o
	goto i
j:
	f = Fn4125(m)
	a = m.M
	if f == 0 {
		goto k
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)+4))
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	if A == 2 {
		goto l
	}
	Fn8564(m, e+47)
	a = m.M
l:
	B = *(*int32)(unsafe.Add(a, _consts[128]))
	if z == B {
		goto m
	}
	Fn8565(m, e+8, f)
	a = m.M
n:
	g = e + 8
	F = *(*int64)(unsafe.Add(a, uint32(g)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = F
	G = *(*int64)(unsafe.Add(a, uint32(g)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = G
	H = *(*int64)(unsafe.Add(a, uint32(g)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = H
	I = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = I
	h = 1
	goto a
m:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8566(m, e+8)
	a = m.M
	goto n
}
func Fn8797(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var u, b, k, d, f, v, e, w, x, j, l, n, o, p, q, y int32
	var r, z, g, A, c, s, h, i, t, B int32
	u = m.G0
	b = u - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if k != d {
		goto b
	}
	f = b + 4
	v = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = d + 1
	if -1 < e {
		goto c
	}
	o = 1
	p = 4
	q = 0
d:
	*(*int32)(unsafe.Add(a, uint32(f+p))) = q
	*(*int32)(unsafe.Add(a, uint32(f))) = o
	y = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if y == 1 {
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(r+d))) = uint8(z)
	h = r
	i = e
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	m.G0 = b + 16
	return
f:
	Fn8571(m, 1, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if t == 0 {
		goto g
	}
	Fn8571(m, t, B)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	A = 0
	*(*uint8)(unsafe.Add(a, uint32(g+d))) = uint8(A)
	c = d + 1
	if uint32(k) <= uint32(c) {
		h = g
		i = c
		goto a
	}
	if c != 0 {
		goto h
	}
	Fn12726(m, g)
	a = m.M
	h = 1
	i = c
	goto a
c:
	if d == 0 {
		goto i
	}
	w = Fn12728(m, v, e)
	a = m.M
	j = w
j:
	if j != 0 {
		goto k
	}
	l = 1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l
	n = l
l:
	o = n
	p = 8
	q = e
	goto d
i:
	x = Fn12722(m, e)
	a = m.M
	j = x
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = j
	n = 0
	goto l
h:
	s = Fn12728(m, g, c)
	a = m.M
	if s == 0 {
		goto f
	}
	h = s
	i = c
	goto a
g:
	Fn8632(m)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8805(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var v, w, b, l, x, d, i, y, z, n, A, B, C, o, D, E int32
	var F, G, e, H, p, q, I, j, g, J, K, L, r, N, O, P int32
	var Q, R, S, h, c, T, f, s, t, U, k, u, V, W, X int32
	var Y, Z, aa, ab int64
	_, _ = V, W
	v = 0
	w = m.G0
	b = w - 80
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = m.G0
	d = x - 16
	m.G0 = d
	i = *(*int32)(unsafe.Add(a, _consts[125]))
	if v < i {
		goto c
	}
	if i == -1 {
		goto d
	}
	y = Fn4712(m)
	a = m.M
	z = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	if y == z {
		goto e
	}
	if n&255 == 3 {
		goto f
	}
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+14)) = uint8(A)
	Fn11401(m, d+14)
	a = m.M
f:
	B = Fn4710(m)
	a = m.M
	if B != 0 {
		goto g
	}
h:
	G = Fn11403(m)
	a = m.M
	e = G
a:
	m.G0 = d + 16
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	p = Fn2152(m, H)
	a = m.M
	if p != 0 {
		goto i
	}
	q = b + 48
	I = m.G0
	j = I - 16
	m.G0 = j
	g = Fn4125(m)
	a = m.M
	if g == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+4))
	K = *(*int32)(unsafe.Add(a, _consts[126]))
	if K == 2 {
		goto k
	}
	Fn8564(m, j+15)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, _consts[128]))
	if J == L {
		goto l
	}
	Fn8565(m, q, g)
	a = m.M
m:
	m.G0 = j + 16
	Y = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ab
	r = 1
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = r
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Q = Fn8801(m, N, b, O, P)
	a = m.M
	if e == 2 {
		goto o
	}
	R = 0
	S = m.G0
	h = S - 16
	m.G0 = h
	c = *(*int32)(unsafe.Add(a, _consts[130]))
	if c == R {
		goto p
	}
	T = *(*int32)(unsafe.Add(a, _consts[4]))
	if c != T {
		goto q
	}
	f = c + 100
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	Fn4760(m, c)
	a = m.M
	U = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = U + -1
	k = 0
	*(*int32)(unsafe.Add(a, _consts[4])) = k
	*(*int32)(unsafe.Add(a, _consts[8])) = k
	Fn4763(m, c, 1, k)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c != u+114856 {
		goto s
	}
	base.MemoryCopy(m, c, int32(17484064), int32(840))
	*(*int32)(unsafe.Add(a, uint32(u+3700))) = c
b:
	m.G0 = h + 16
o:
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = X + -1
	m.G0 = b + 80
	return Q
g:
	Fn8594(m, 19764260, 127, 19764324)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if n&255 == 3 {
		goto h
	}
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(E)
	Fn11402(m, d+15)
	a = m.M
	F = Fn11403(m)
	a = m.M
	e = F
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19764236))
	Fn8594(m, 16780778, d, 19764244)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = i + 1
	o = 2
	D = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if D == C {
		e = o
		goto a
	}
	Fn8563(m)
	a = m.M
	e = o
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	r = 0
	goto n
l:
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8566(m, q)
	a = m.M
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(h))) = c
	Fn4738(m, 16915629, 16901368, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn4734(m, 16915629, 16955872)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if e != 1 {
		goto b
	}
	V = Fn4272(m)
	a = m.M
	goto b
s:
	Fn2361(m, c)
	a = m.M
	goto b
}
func Fn8806(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, i, c, r, s, j, f, k, t, g, h, u, v int32
	var l, w, x, y, e, n, z, d int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, _consts[132])))
	if p == 3 {
		j = 20514464
		goto b
	}
	q = m.G0
	i = 16
	c = q - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19605204
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20514424, 4617, 19579921, 26, c+4)
	a = m.M
	m.G0 = c + i
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = s
b:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < h {
		goto e
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, v, 16907809)
	a = m.M
	e = u
a:
	if e != 0 {
		if t != 0 {
			Fn12726(m, g)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 48
		return
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = 16
	z = m.G0
	d = z - n
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 26
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579921
	Fn11408(m, b+n)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16963262, d+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if g != 0 {
		l = 0
		w = Fn3050(m, g, h, 1, l, l)
		a = m.M
		e = w
		goto a
	}
	if h == 0 {
		e = 20275416
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, y, 16907861)
	a = m.M
	e = x
	goto a
}
func Fn8898(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		n = Fn8694(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn8695(m, d, l2)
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
				Fn2144(m, b)
				a = m.M
			}
		}
		Fn8696(m, l0, g, l2, l3)
		a = m.M
	} else {
		Fn8828(m, l0, l1, l2, l3)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn8922(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
		n = Fn8694(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn8695(m, d, l2)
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
				Fn2144(m, b)
				a = m.M
			}
		}
		Fn9149(m, l0, g, l2, l3)
		a = m.M
	} else {
		Fn9148(m, l0, l1, l2, l3)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn8951(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var R, b, S, n, q, T, U, r, s, t, V, u, W, g, X, d int32
	var v, w, Y, Z, x, j, y, aa, f, ab, o, z, k, ac, ad, A int32
	var ae, e, af, B, c, C, ag, ah, D, E, p, F, l, ai, aj, G int32
	var H, I, ak, J, h, al, am, K, L, an, ao, i, ap, aq, N, O int32
	var ar, P, Q, as, at int64
	R = m.G0
	b = R - 64
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4644))<<32 | base.I64_extend_i32_u(b+12)
	Fn8591(m, b+52, 16963301, b+16)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(b)+12))
	n = *(*int32)(unsafe.Add(a, uint32(S)))
	q = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < q {
		r = n
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = q + 1
	T = *(*int32)(unsafe.Add(a, uint32(b)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	r = U
g:
	s = 32
	t = 4
	V = *(*int32)(unsafe.Add(a, uint32(l2+t)))
	Fn9151(m, b+s, V)
	a = m.M
	u = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = r
	ar = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = ar
	W = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = W
	g = b + 16
	X = m.G0
	d = X - s
	m.G0 = d
	v = Fn8818(m)
	a = m.M
	Fn8799(m, d+t, g)
	a = m.M
	if v == 2 {
		goto h
	}
	Fn4821(m, v)
	a = m.M
h:
	w = -1
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[125]))
	x = Z + w
	*(*int32)(unsafe.Add(a, _consts[125])) = x
	j = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if j == Y {
		goto c
	}
	if 0 < x {
		goto i
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	c = b + 16
	C = *(*int32)(unsafe.Add(a, uint32(c)))
	if C == 2 {
		goto d
	}
	if C != 0 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ag == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = ah
l:
	Fn12725(m, J)
	a = m.M
d:
	h = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if h == 0 {
		goto a
	}
	al = 0
	am = *(*int32)(unsafe.Add(a, _consts[125]))
	if al < am {
		goto m
	}
	Fn8601(m, h)
	a = m.M
a:
	an = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if an < 1 {
		goto n
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn12725(m, ao)
	a = m.M
n:
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if i == 0 {
		goto b
	}
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[125]))
	if ap < aq {
		goto o
	}
	Fn8601(m, i)
	a = m.M
p:
	m.G0 = b + 64
	return
c:
	aa = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aa != -1 {
		goto q
	}
	z = w
	Q = 0
r:
	k = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if k == 0 {
		goto e
	}
	ac = 0
	ad = *(*int32)(unsafe.Add(a, _consts[125]))
	if ac < ad {
		goto s
	}
	Fn8971(m, 19581392)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	y = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < y {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = y + 1
	goto c
e:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ae
	as = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = as
	e = Fn12722(m, 32)
	a = m.M
	if e == 0 {
		goto t
	}
	af = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	at = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(e))) = at
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = k
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = Q
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = z
	B = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(B)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 19591168
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	m.G0 = d + 32
	goto j
u:
	Fn8633(m, 1, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	f = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if f != 0 {
		goto v
	}
	P = 1
w:
	z = f
	Q = base.I64_extend_i32_u(f)<<32 | P
	goto r
v:
	ab = *(*int32)(unsafe.Add(a, uint32(g)+20))
	o = Fn12722(m, f)
	a = m.M
	if o == 0 {
		goto u
	}
	if f == 0 {
		goto x
	}
	base.MemoryCopy(m, o, ab, f)
x:
	P = base.I64_extend_i32_u(o)
	goto w
s:
	A = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < A {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = A + 1
	goto e
t:
	Fn8571(m, 4, 32)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if E == 0 {
		goto y
	}
	p = D
	F = E
z:
	l = *(*int32)(unsafe.Add(a, uint32(p)))
	ai = 0
	aj = *(*int32)(unsafe.Add(a, _consts[125]))
	if ai < aj {
		goto A
	}
	Fn8601(m, l)
	a = m.M
f:
	I = F + -1
	if I != 0 {
		p = p + 4
		F = I
		goto z
	}
y:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ak == 0 {
		goto d
	}
	J = D
	goto l
A:
	G = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < G {
		goto f
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = H
	if H != 0 {
		goto f
	}
	Fn2144(m, l)
	a = m.M
	goto f
m:
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto a
	}
	Fn2144(m, h)
	a = m.M
	goto a
b:
	goto p
o:
	N = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < N {
		goto b
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = O
	if O != 0 {
		goto b
	}
	Fn2144(m, i)
	a = m.M
	goto b
}
func Fn8972(m *base.Module, l0 int32) {
	a := m.M
	var h, i, b, j, k, d, e, l, n, c, o, p, f, g int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(h < 1) {
		i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12726(m, i)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b == 0 {
		goto a
	}
	j = 0
	k = *(*int32)(unsafe.Add(a, _consts[125]))
	if j < k {
		goto c
	}
	Fn8601(m, b)
	a = m.M
a:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if !(l < 1) {
		n = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		Fn12726(m, n)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if c == 0 {
		goto b
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[125]))
	if o < p {
		goto d
	}
	Fn8601(m, c)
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
	Fn2144(m, b)
	a = m.M
	goto a
b:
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
	Fn2144(m, c)
	a = m.M
	goto b
}
func Fn8988(m *base.Module, l0 int32) {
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
		Fn2144(m, c)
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
	Fn12726(m, d)
	a = m.M
	return
c:
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[125]))
	if !(n < o) {
		Fn8601(m, b)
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
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn9005(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		n = Fn8694(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn8695(m, d, l2)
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
				Fn2144(m, b)
				a = m.M
			}
		}
		Fn9011(m, l0, g, l2, l3, l4)
		a = m.M
	} else {
		Fn8994(m, l0, l1, l2, l3, l4)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn9012(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, e, f, g, i, d, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v int64
	h = m.G0
	b = h - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	e = Fn3114(m, l2, b+48)
	a = m.M
	if e != 0 {
		goto b
	}
	f = 16
	g = b + f
	i = m.G0
	d = i - f
	m.G0 = d
	c = Fn4125(m)
	a = m.M
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, _consts[126]))
	if k == 2 {
		goto d
	}
	Fn8564(m, d+15)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, _consts[128]))
	if j == l {
		goto e
	}
	Fn8565(m, g, c)
	a = m.M
f:
	m.G0 = d + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9002(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9023(m, b+8, l1, e, p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == -1 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto a
e:
	Fn8570(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8566(m, g)
	a = m.M
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn9045(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		n = Fn8694(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn8695(m, d, l2)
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
				Fn2144(m, b)
				a = m.M
			}
		}
		Fn9047(m, l0, g, l2, l3, l4)
		a = m.M
	} else {
		Fn8996(m, l0, l1, l2, l3, l4)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn9048(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, e, f, g, i, d, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v int64
	h = m.G0
	b = h - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	e = Fn3114(m, l2, b+48)
	a = m.M
	if e != 0 {
		goto b
	}
	f = 16
	g = b + f
	i = m.G0
	d = i - f
	m.G0 = d
	c = Fn4125(m)
	a = m.M
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, _consts[126]))
	if k == 2 {
		goto d
	}
	Fn8564(m, d+15)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, _consts[128]))
	if j == l {
		goto e
	}
	Fn8565(m, g, c)
	a = m.M
f:
	m.G0 = d + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9002(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9052(m, b+8, l1, e, p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == -1 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto a
e:
	Fn8570(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8566(m, g)
	a = m.M
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn9069(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		n = Fn8694(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn8695(m, d, l2)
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
				Fn2144(m, b)
				a = m.M
			}
		}
		Fn9074(m, l0, g, l2, l3, l4)
		a = m.M
	} else {
		Fn8997(m, l0, l1, l2, l3, l4)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn9075(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, e, f, g, i, d, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v int64
	h = m.G0
	b = h - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	e = Fn3114(m, l2, b+48)
	a = m.M
	if e != 0 {
		goto b
	}
	f = 16
	g = b + f
	i = m.G0
	d = i - f
	m.G0 = d
	c = Fn4125(m)
	a = m.M
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, _consts[126]))
	if k == 2 {
		goto d
	}
	Fn8564(m, d+15)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, _consts[128]))
	if j == l {
		goto e
	}
	Fn8565(m, g, c)
	a = m.M
f:
	m.G0 = d + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9002(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9094(m, b+8, l1, e, p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == -1 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto a
e:
	Fn8570(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8566(m, g)
	a = m.M
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn9100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
		n = Fn8694(m, d, l2, c+12)
		a = m.M
		f = n & 255
		if f != 39 {
			g = f
		} else {
			o = Fn8695(m, d, l2)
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
				Fn2144(m, b)
				a = m.M
			}
		}
		Fn9102(m, l0, g, l2, l3, l4)
		a = m.M
	} else {
		Fn8998(m, l0, l1, l2, l3, l4)
		a = m.M
	}
	m.G0 = c + 16
	return
}
func Fn9103(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, e, f, g, i, d, c, j, k, l, n, o, p, q, r int32
	var s, t, u, v int64
	h = m.G0
	b = h - 80
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 0
	e = Fn3114(m, l2, b+48)
	a = m.M
	if e != 0 {
		goto b
	}
	f = 16
	g = b + f
	i = m.G0
	d = i - f
	m.G0 = d
	c = Fn4125(m)
	a = m.M
	if c == 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, _consts[126]))
	if k == 2 {
		goto d
	}
	Fn8564(m, d+15)
	a = m.M
d:
	l = *(*int32)(unsafe.Add(a, _consts[128]))
	if j == l {
		goto e
	}
	Fn8565(m, g, c)
	a = m.M
f:
	m.G0 = d + 16
	n = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = o
	s = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(b)+68)) = s
	t = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = n
	Fn9002(m, l0, b+48)
	a = m.M
a:
	m.G0 = b + 80
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(b)+48))
	Fn9121(m, b+8, l1, e, p)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if q == -1 {
		goto g
	}
	r = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	v = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = v
	goto a
e:
	Fn8570(m, c)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8566(m, g)
	a = m.M
	goto f
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	goto a
}
func Fn9127(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, i, e, f, g int32
	var j int64
	h = m.G0
	b = h - 16
	m.G0 = b
	if l2&1 == 0 {
		goto a
	}
	c = Fn12723(m, 8)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l2) >> 1)
	e = 19578120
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
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8591(m, b+4, l1, l2)
	a = m.M
	d = Fn12723(m, 12)
	a = m.M
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	e = 19577732
	f = d
	goto c
}
func Fn9186(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, i, e, f, g int32
	var j int64
	h = m.G0
	b = h - 16
	m.G0 = b
	if l2&1 == 0 {
		goto a
	}
	c = Fn12723(m, 8)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l2) >> 1)
	e = 19578088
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
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8591(m, b+4, l1, l2)
	a = m.M
	d = Fn12723(m, 12)
	a = m.M
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	e = 19578104
	f = d
	goto c
}
func Fn9220(m *base.Module, l0 int32) {
	a := m.M
	var o, p, b, q, f, r, g, s, h, i, t, j, u, v, k, w int32
	var l, x, y, z, P, A, B, C, Q, D, E, F, R, G, H, S int32
	var d, T, U, I, J, c, V, W, K, L int32
	var X, n, Y, N, O, e int64
	o = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = p + -1
	if p != 1 {
		goto b
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	Fn8868(m, b+8)
	a = m.M
	if b == -1 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q + -1
	if q != 1 {
		goto b
	}
	Fn12725(m, b)
	a = m.M
b:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if r == 0 {
		goto e
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = *(*int64)(unsafe.Add(a, uint32(g)))
	s = r
	h = g
	i = g + 8
	n = (X ^ -1) & -9187201950435737472
f:
	if n != 0 {
		k = h
		w = i
		e = n
		goto g
	}
	t = h
	j = i
h:
	u = j + 8
	v = t + -96
	Y = *(*int64)(unsafe.Add(a, uint32(j)))
	N = -9187201950435737472
	O = Y & N
	if O == N {
		t = v
		j = u
		goto h
	}
	k = v
	w = u
	e = O ^ -9187201950435737472
g:
	l = k + (0-int32(uint32(base.I32_wrap_i64(base.I64_ctz(e)))>>3))*12
	x = l + -12
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z + -1
	if z != 1 {
		goto i
	}
	P = *(*int32)(unsafe.Add(a, uint32(x)))
	Fn8877(m, P)
	a = m.M
i:
	A = l + -8
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = C + -1
	if C != 1 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(A)))
	Fn8927(m, Q)
	a = m.M
j:
	D = l + -4
	E = *(*int32)(unsafe.Add(a, uint32(D)))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F + -1
	if F != 1 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(D)))
	Fn8878(m, R)
	a = m.M
k:
	G = s + -1
	if G != 0 {
		s = G
		h = k
		i = w
		n = (e + -1) & e
		goto f
	}
e:
	H = f * 12 & -8
	if H+f == -25 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	Fn12725(m, S-H+-16)
	a = m.M
d:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[125]))
	if T < U {
		goto l
	}
	Fn8601(m, d)
	a = m.M
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if c == 0 {
		goto a
	}
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[125]))
	if V < W {
		goto m
	}
	Fn8601(m, c)
	a = m.M
	return
l:
	I = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < I {
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = J
	if J != 0 {
		goto c
	}
	Fn2144(m, d)
	a = m.M
	goto c
a:
	return
m:
	K = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < K {
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = L
	if L != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
	goto a
}
func Fn9237(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, d, a, c, e, g int32
	f = m.G0
	d = 64
	a = f - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577764
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19611820
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19613248
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 72
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19619136
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 92
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19619120
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 80
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19619104
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 76
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	e = 6
	g = Fn9323(m, l1, 19619232, 23, 19619184, e, a+12, e)
	b = m.M
	m.G0 = a + d
	return g
}
func Fn9341(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, i, d, j, g, s, c, e, f, t, k, l, n, u, b, h int32
	var o, v, w, x, p, q int32
	var y int64
	r = m.G0
	i = 16
	d = r - i
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4658))<<32 | base.I64_extend_i32_u(l1)
	j = 16780565
	g = d + 8
	s = m.G0
	c = s - i
	m.G0 = c
	if g&1 == 0 {
		goto b
	}
	e = Fn12722(m, 8)
	a = m.M
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(g) >> 1)
	k = 19578008
	l = e
d:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	m.G0 = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto f
	}
	m.T0[o].(func(*base.Module, int32))(m, h)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 0 {
		Fn12726(m, h)
		a = m.M
	}
a:
	m.G0 = d + 16
	return
g:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8591(m, c+4, j, g)
	a = m.M
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	y = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	k = 19578024
	l = f
	goto d
e:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	if !(w < x) {
		Fn8601(m, b)
		a = m.M
		goto a
	}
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
	goto a
}
func Fn9343(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var r, i, d, j, g, s, c, e, f, t, k, l, n, u, b, h int32
	var o, v, w, x, p, q int32
	var y int64
	r = m.G0
	i = 16
	d = r - i
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4658))<<32 | base.I64_extend_i32_u(l1)
	j = 16780517
	g = d + 8
	s = m.G0
	c = s - i
	m.G0 = c
	if g&1 == 0 {
		goto b
	}
	e = Fn12722(m, 8)
	a = m.M
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(g) >> 1)
	k = 19578008
	l = e
d:
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+28)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = k
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(n)
	m.G0 = c + 16
	u = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if u == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if h == 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if o == 0 {
		goto f
	}
	m.T0[o].(func(*base.Module, int32))(m, h)
	a = m.M
f:
	v = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if v != 0 {
		Fn12726(m, h)
		a = m.M
	}
a:
	m.G0 = d + 16
	return
g:
	Fn8571(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn8591(m, c+4, j, g)
	a = m.M
	f = Fn12722(m, 12)
	a = m.M
	if f == 0 {
		goto g
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = t
	y = *(*int64)(unsafe.Add(a, uint32(c)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = y
	k = 19578024
	l = f
	goto d
e:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[125]))
	if !(w < x) {
		Fn8601(m, b)
		a = m.M
		goto a
	}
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
	goto a
}
func Fn9351(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, i, e, f, g int32
	var j int64
	h = m.G0
	b = h - 16
	m.G0 = b
	if l2&1 == 0 {
		goto a
	}
	c = Fn12723(m, 8)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l2) >> 1)
	e = 19578008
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
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8591(m, b+4, l1, l2)
	a = m.M
	d = Fn12723(m, 12)
	a = m.M
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	e = 19578024
	f = d
	goto c
}
func Fn9352(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var o, b, p, q, i, c, r, s, j, f, k, t, g, h, u, v int32
	var l, w, x, y, e, n, z, d int32
	o = m.G0
	b = o - 48
	m.G0 = b
	p = int32(*(*uint8)(unsafe.Add(a, _consts[133])))
	if p == 3 {
		j = 20513280
		goto b
	}
	q = m.G0
	i = 16
	c = q - i
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19602628
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19619716
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8573(m, b+8, 20513240, 4621, 19579708, 11, c+4)
	a = m.M
	m.G0 = c + i
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+12))
	j = s
b:
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < k {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = k + 1
d:
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < h {
		goto e
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, v, 16907809)
	a = m.M
	e = u
a:
	if e != 0 {
		if t != 0 {
			Fn12726(m, g)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
		*(*int32)(unsafe.Add(a, uint32(l0))) = f
		m.G0 = b + 48
		return
	}
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	n = 16
	z = m.G0
	d = z - n
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 11
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579708
	Fn11408(m, b+n)
	a = m.M
	Fn4155(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8594(m, 16963262, d+8, 19765732)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if g != 0 {
		l = 0
		w = Fn3050(m, g, h, 1, l, l)
		a = m.M
		e = w
		goto a
	}
	if h == 0 {
		e = 20275416
		goto a
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, y, 16907861)
	a = m.M
	e = x
	goto a
}
func Fn9393(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, j, c, x, y, k, z, A, B, C, d, e, l, D, n int32
	var o, p, q, r, s, E, f, g, t, u, v, F, h, G, H, I int32
	var i, J int32
	var K int64
	_ = D
	w = m.G0
	b = w - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if k != 0 {
		goto c
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = y
	A = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if A == z {
		goto e
	}
	B = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if e == 1 {
		goto f
	}
	l = e
g:
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(l)
	if e != 1 {
		goto a
	}
	D = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(n)
	if n == o {
		goto h
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[135]))
	if q == p {
		goto i
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[136]))
	E = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, _consts[137])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[135])) = r
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(r)
	f = p
j:
	g = *(*int32)(unsafe.Add(a, uint32(s+f)))
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	v = f + 4
	if q<<2 != v {
		f = v
		goto j
	}
	if E == 0 {
		goto a
	}
	Fn12725(m, s)
	a = m.M
a:
	m.G0 = d + 16
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(x)
	Fn8591(m, b+12, 17003561, b+24)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(j)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G < 1 {
		i = h
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn12726(m, H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(j)))
	i = I
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = K
	m.G0 = b + 32
	return 1
c:
	Fn4781(m, k)
	a = m.M
	goto d
f:
	l = B
	goto g
i:
	F = 0
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(F)
	goto a
h:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9394(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, b, c, x, y, j, z, A, B, C, d, e, k, D, l, n int32
	var o, p, q, r, E, f, g, s, t, u, F, v, h, G, H, I int32
	var i, J int32
	var K int64
	_ = D
	w = m.G0
	b = w - 32
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if j != 0 {
		goto c
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	z = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = y
	A = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if A == z {
		goto e
	}
	B = 0
	C = m.G0
	d = C - 16
	m.G0 = d
	e = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if e == 1 {
		goto f
	}
	k = e
g:
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(k)
	if e != 1 {
		goto a
	}
	D = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(l)
	if l == n {
		goto h
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[135]))
	if p == o {
		goto i
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[136]))
	E = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, _consts[137])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[135])) = q
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(q)
	f = o
j:
	g = *(*int32)(unsafe.Add(a, uint32(r+f)))
	s = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	if t != 0 {
		goto b
	}
	Fn2144(m, g)
	a = m.M
b:
	u = f + 4
	if p<<2 != u {
		f = u
		goto j
	}
	if E == 0 {
		goto a
	}
	Fn12725(m, r)
	a = m.M
a:
	m.G0 = d + 16
e:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4631))<<32 | base.I64_extend_i32_u(x)
	Fn8591(m, b+12, 17003561, b+24)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h = *(*int32)(unsafe.Add(a, uint32(v)))
	G = *(*int32)(unsafe.Add(a, uint32(h)))
	if G < 1 {
		i = h
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Fn12726(m, H)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(v)))
	i = I
k:
	J = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(i))) = K
	m.G0 = b + 32
	return 1
c:
	Fn4781(m, j)
	a = m.M
	goto d
f:
	k = B
	goto g
i:
	F = 0
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(F)
	goto a
h:
	Fn10203(m, d+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn9413(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, c, j, v, w, x, y, k, z, A, l, f, B, C, D, E int32
	var d, n, o, F, G, H, I, g, p, J, q, b, K, r, e, h int32
	var s, i int32
	var L, N, O, P, Q, R, S, T, t int64
	u = m.G0
	c = u - 48
	m.G0 = c
	if l1 == 0 {
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l2 == 0 {
		goto d
	}
	v = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if v&536870912 != 0 {
		goto e
	}
d:
	if j == 20193232 {
		goto f
	}
	w = Fn2627(m, j, 20193232)
	a = m.M
	if w == 0 {
		goto a
	}
f:
	x = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4116(m, x, 16792923)
	a = m.M
	k = -1
b:
	if -1 < k {
		t = 0
		goto g
	}
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[4]))
	l = A + 88
	f = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if f == 0 {
		goto h
	}
	B = *(*int32)(unsafe.Add(a, uint32(f)+4))
	C = *(*int32)(unsafe.Add(a, _consts[126]))
	if C == 2 {
		goto i
	}
	D = 0
	E = m.G0
	d = E - 16
	m.G0 = d
	n = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = D
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	F = *(*int32)(unsafe.Add(a, _consts[126]))
	if F != 2 {
		goto j
	}
	Fn4273(m, o)
	a = m.M
	G = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = n
	H = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if H == G {
		goto c
	}
	Fn8563(m)
	a = m.M
c:
	m.G0 = d + 16
i:
	I = *(*int32)(unsafe.Add(a, _consts[128]))
	if B == I {
		goto k
	}
	g = c + 8
	p = 0
	J = m.G0
	q = 48
	b = J - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	K = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(K)
	Fn11411(m, b+36, b+47)
	a = m.M
	L = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = O
	P = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = P
	m.G0 = b + q
l:
	i = c + 8
	Q = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = R
	S = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = S
	T = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = T
	t = 1
g:
	*(*int64)(unsafe.Add(a, uint32(l0))) = t
	m.G0 = c + 48
	return
k:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = Fn1825(m, l1, l2, 1, 0)
	a = m.M
	k = y
	goto b
a:
	Fn4147(m, 16960634, 4369)
	a = m.M
	k = -1
	goto b
h:
	r = 8
	e = c + r
	h = Fn12722(m, r)
	a = m.M
	if h != 0 {
		goto m
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn11406(m, d+4)
	a = m.M
	goto c
m:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(s)
	goto l
}
func Fn9433(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var h, b, c, d, i, e, f, g int32
	var j int64
	h = m.G0
	b = h - 16
	m.G0 = b
	if l2&1 == 0 {
		goto a
	}
	c = Fn12723(m, 8)
	a = m.M
	if c == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = int32(uint32(l2) >> 1)
	e = 19578040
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
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11121(m, 8, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8591(m, b+4, l1, l2)
	a = m.M
	d = Fn12723(m, 12)
	a = m.M
	if d == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = i
	j = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(d))) = j
	e = 19578056
	f = d
	goto c
}
func Fn9644(m *base.Module, l0 int32) {
	a := m.M
	var h, i, j, b, d, z, k, l, n, c, A, B, C, e, D, E int32
	var o, p, q, F, G, f, H, I, r, s, g, t, u, v, J, K int32
	var L, w, x, y, N int32
	h = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i == 0 {
		goto e
	}
	j = i
	b = h
f:
	Fn9357(m, b+16)
	a = m.M
	d = b + 56
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if z == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == 0 {
		goto g
	}
	n = l
	c = k
h:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	switch A {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	q = n + -1
	if q != 0 {
		n = q
		c = c + 16
		goto h
	}
g:
	F = *(*int32)(unsafe.Add(a, uint32(d)))
	if F == 0 {
		goto d
	}
	Fn12725(m, k)
	a = m.M
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if G != -1 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[125]))
	if H < I {
		goto l
	}
	Fn8601(m, f)
	a = m.M
c:
	y = j + -1
	if y != 0 {
		j = y
		b = b + 72
		goto f
	}
e:
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	if N != 0 {
		Fn12726(m, h)
		a = m.M
	}
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[125]))
	if D < E {
		goto m
	}
	Fn8601(m, e)
	a = m.M
	goto b
i:
	B = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if B == 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn12725(m, C)
	a = m.M
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
k:
	g = *(*int32)(unsafe.Add(a, uint32(b)))
	if g < 0 {
		goto n
	}
	t = 3
o:
	switch t {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	if v != 1 {
		goto a
	}
	Fn9646(m, b+4)
	a = m.M
a:
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
	if x != 1 {
		goto a
	}
	Fn9647(m, b+4)
	a = m.M
	goto a
q:
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if K < 1 {
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, L)
	a = m.M
	goto a
p:
	if g == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12725(m, J)
	a = m.M
	goto a
n:
	t = g ^ -2147483648
	goto o
}
func Fn9817(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, a, c, e, f, g, i int32
	h = m.G0
	d = 64
	a = h - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19577748
	e = 19612888
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 30
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 29
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19614804
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610680
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 24
	f = 12
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	i = Fn9323(m, l1, 19614868, 19, 19614820, g, a+f, g)
	b = m.M
	m.G0 = a + d
	return i
}
func Fn9821(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, e, a, h, c, d, f, i int32
	g = m.G0
	e = 64
	a = g - e
	m.G0 = a
	h = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(h)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19614912
	d = 19614896
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 80
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + e
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 6
	i = Fn9323(m, l1, 19614928, 23, 19611480, f, a+12, f)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn9826(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19611464
	d = 19611272
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	f = 12
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 4
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	i = Fn9323(m, l1, 19611528, 17, 19611480, g, a+f, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn9827(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19610936
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19611104
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 20
	e = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19610884
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 37
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 6
	h = Fn9323(m, l1, 19613019, 13, 19611136, f, a+12, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9828(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19610936
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19611104
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 20
	e = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19610884
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 36
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 37
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 6
	h = Fn9323(m, l1, 19611184, 14, 19611136, f, a+12, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9829(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, a, c, e, f, g, i int32
	h = m.G0
	d = 64
	a = h - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19610936
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 16
	e = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19610804
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 33
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 12
	g = 6
	i = Fn9323(m, l1, 19612516, f, 19611136, g, a+f, g)
	b = m.M
	m.G0 = a + d
	return i
}
func Fn9836(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, a, c, e, f, g, i int32
	h = m.G0
	d = 64
	a = h - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19610936
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19614140
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c
	e = 19610616
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610804
	f = 12
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	i = Fn9323(m, l1, 19616568, 23, 19616520, g, a+f, g)
	b = m.M
	m.G0 = a + d
	return i
}
func Fn9837(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, a, c, e, f, g, i int32
	h = m.G0
	d = 64
	a = h - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19610936
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19614140
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c
	e = 19610616
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610804
	f = 12
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	i = Fn9323(m, l1, 19618590, 22, 19616520, g, a+f, g)
	b = m.M
	m.G0 = a + d
	return i
}
func Fn9854(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19610936
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 16
	e = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19610804
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 33
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 6
	h = Fn9323(m, l1, 19612624, 18, 19611136, f, a+12, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19613900
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19612888
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 18
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19612872
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 17
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19614492
	e = 12
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + e
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19615992
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 19
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 6
	h = Fn9323(m, l1, 19616056, 20, 19616008, f, a+e, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9864(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 64
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19610936
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19610552
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19610632
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 16
	e = 19611088
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19610884
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 33
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	f = 6
	h = Fn9323(m, l1, 19613164, 18, 19613116, f, a+12, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn10139(m *base.Module) int32 {
	a := m.M
	var d, h, b, e, f, g, c int32
	var i, j int64
	_ = h
	d = Fn12723(m, 14)
	a = m.M
	if d == 0 {
		Fn8571(m, 1, 14)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = 0
		i = *(*int64)(unsafe.Add(a, _consts[138]))
		*(*int64)(unsafe.Add(a, uint32(d)+6)) = i
		j = *(*int64)(unsafe.Add(a, _consts[139]))
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		b = Fn12723(m, 120)
		a = m.M
		if b == 0 {
			Fn11121(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(e)
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(e)
			f = 0
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(f)
			g = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967282
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			c = Fn12723(m, 112)
			a = m.M
			if c == 0 {
				Fn11121(m, 112, 8)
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
func Fn10140(m *base.Module) int32 {
	a := m.M
	var d, g, b, e, h, f, c int32
	var i, j int64
	_ = g
	d = Fn12723(m, 14)
	a = m.M
	if d == 0 {
		Fn8571(m, 1, 14)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = 0
		i = *(*int64)(unsafe.Add(a, _consts[138]))
		*(*int64)(unsafe.Add(a, uint32(d)+6)) = i
		j = *(*int64)(unsafe.Add(a, _consts[139]))
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		b = Fn12723(m, 120)
		a = m.M
		if b == 0 {
			Fn11121(m, 120, 8)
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
			f = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967282
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = Fn12723(m, 112)
			a = m.M
			if c == 0 {
				Fn11121(m, 112, 8)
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
func Fn10141(m *base.Module) int32 {
	a := m.M
	var d, g, b, h, e, f, c int32
	var i, j int64
	_ = g
	d = Fn12723(m, 14)
	a = m.M
	if d == 0 {
		Fn8571(m, 1, 14)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = 0
		i = *(*int64)(unsafe.Add(a, _consts[138]))
		*(*int64)(unsafe.Add(a, uint32(d)+6)) = i
		j = *(*int64)(unsafe.Add(a, _consts[139]))
		*(*int64)(unsafe.Add(a, uint32(d))) = j
		b = Fn12723(m, 120)
		a = m.M
		if b == 0 {
			Fn11121(m, 120, 8)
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
			f = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967282
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = Fn12723(m, 112)
			a = m.M
			if c == 0 {
				Fn11121(m, 112, 8)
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
func Fn10142(m *base.Module) int32 {
	a := m.M
	var d, g, b, e, f, c int32
	var h, i int64
	_ = g
	d = Fn12723(m, 14)
	a = m.M
	if d == 0 {
		Fn8571(m, 1, 14)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = 0
		h = *(*int64)(unsafe.Add(a, _consts[138]))
		*(*int64)(unsafe.Add(a, uint32(d)+6)) = h
		i = *(*int64)(unsafe.Add(a, _consts[139]))
		*(*int64)(unsafe.Add(a, uint32(d))) = i
		b = Fn12723(m, 120)
		a = m.M
		if b == 0 {
			Fn11121(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(e)
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(e)
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(e)
			f = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967282
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 14
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = Fn12723(m, 112)
			a = m.M
			if c == 0 {
				Fn11121(m, 112, 8)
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
func Fn10143(m *base.Module) int32 {
	a := m.M
	var d, h, i, j, b, e, f, g, c int32
	_ = h
	d = Fn12723(m, 3)
	a = m.M
	if d == 0 {
		Fn8571(m, 1, 3)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		h = 0
		i = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(i)
		j = int32(*(*uint16)(unsafe.Add(a, _consts[141])))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(j)
		b = Fn12723(m, 120)
		a = m.M
		if b == 0 {
			Fn11121(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = 1
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(e)
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(e)
			f = 0
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(f)
			g = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967293
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
			*(*int32)(unsafe.Add(a, uint32(b))) = f
			c = Fn12723(m, 112)
			a = m.M
			if c == 0 {
				Fn11121(m, 112, 8)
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
func Fn10144(m *base.Module) int32 {
	a := m.M
	var d, g, h, i, b, e, j, f, c int32
	_ = g
	d = Fn12723(m, 3)
	a = m.M
	if d == 0 {
		Fn8571(m, 1, 3)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = 0
		h = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(h)
		i = int32(*(*uint16)(unsafe.Add(a, _consts[141])))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
		b = Fn12723(m, 120)
		a = m.M
		if b == 0 {
			Fn11121(m, 120, 8)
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
			f = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967293
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = Fn12723(m, 112)
			a = m.M
			if c == 0 {
				Fn11121(m, 112, 8)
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
func Fn10145(m *base.Module) int32 {
	a := m.M
	var d, g, h, i, b, j, e, f, c int32
	_ = g
	d = Fn12723(m, 3)
	a = m.M
	if d == 0 {
		Fn8571(m, 1, 3)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = 0
		h = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(h)
		i = int32(*(*uint16)(unsafe.Add(a, _consts[141])))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
		b = Fn12723(m, 120)
		a = m.M
		if b == 0 {
			Fn11121(m, 120, 8)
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
			f = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967293
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = Fn12723(m, 112)
			a = m.M
			if c == 0 {
				Fn11121(m, 112, 8)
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
func Fn10146(m *base.Module) int32 {
	a := m.M
	var d, g, h, i, b, e, f, c int32
	_ = g
	d = Fn12723(m, 3)
	a = m.M
	if d == 0 {
		Fn8571(m, 1, 3)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		g = 0
		h = int32(*(*uint8)(unsafe.Add(a, _consts[140])))
		*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(h)
		i = int32(*(*uint16)(unsafe.Add(a, _consts[141])))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(i)
		b = Fn12723(m, 120)
		a = m.M
		if b == 0 {
			Fn11121(m, 120, 8)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			e = 0
			*(*uint8)(unsafe.Add(a, uint32(b)+114)) = uint8(e)
			*(*uint16)(unsafe.Add(a, uint32(b)+112)) = uint16(e)
			*(*uint16)(unsafe.Add(a, uint32(b)+108)) = uint16(e)
			f = -1
			*(*int32)(unsafe.Add(a, uint32(b)+96)) = f
			*(*int64)(unsafe.Add(a, uint32(b)+80)) = -4294967293
			*(*int32)(unsafe.Add(a, uint32(b)+76)) = d
			*(*int32)(unsafe.Add(a, uint32(b)+72)) = 3
			*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
			*(*int32)(unsafe.Add(a, uint32(b))) = e
			c = Fn12723(m, 112)
			a = m.M
			if c == 0 {
				Fn11121(m, 112, 8)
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
func Fn10154(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var q, d, r, e, i, s, t, u, v, j, f, w, x, y, z, c int32
	var k, l, A, B, C, D, g, n, E, o, b, F, h, p int32
	var G, H, I, J, K, L, N, O int64
	q = m.G0
	d = q - 48
	m.G0 = d
	r = m.G0
	e = r - 16
	m.G0 = e
	i = Fn1653(m, l1, e+12)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if s == 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, _consts[12]))
	Fn4116(m, t, 16900847)
	a = m.M
c:
	m.G0 = e + 16
	if i != -1 {
		goto a
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	j = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if f == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[126]))
	if x == 2 {
		goto d
	}
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = y
	l = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d + 47
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	if A != 2 {
		goto e
	}
	Fn4273(m, l)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = k
	C = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if C == B {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = c + 16
d:
	D = *(*int32)(unsafe.Add(a, _consts[128]))
	if w == D {
		goto f
	}
	g = d + 8
	n = 0
	E = m.G0
	o = 48
	b = E - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn11411(m, b+36, b+47)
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
	h = d + 8
	K = *(*int64)(unsafe.Add(a, uint32(h)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(h)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(h)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	p = 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	m.G0 = d + 48
	return
f:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	p = 0
	goto g
e:
	Fn11406(m, c+4)
	a = m.M
	goto b
}
func Fn10155(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var A, e, B, f, C, D, l, n, c, o, E, p, k, F, q, r int32
	var s, G, H, t, g, I, J, K, L, d, u, v, N, O, P, Q int32
	var h, w, R, x, b, S, i int32
	var T, y, j, U, V, W, X, Y, Z, aa, ab, z int64
	A = m.G0
	e = A - 48
	m.G0 = e
	B = m.G0
	f = B - 16
	m.G0 = f
	if l1 != 0 {
		goto g
	}
	Fn4147(m, 16960771, 1591)
	a = m.M
	j = -1
b:
	m.G0 = f + 16
	if j != -1 {
		goto c
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[4]))
	t = H + 88
	g = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = G
	if g == 0 {
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+4))
	J = *(*int32)(unsafe.Add(a, _consts[126]))
	if J == 2 {
		goto h
	}
	K = 0
	L = m.G0
	d = L - 16
	m.G0 = d
	u = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = K
	v = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = e + 47
	N = *(*int32)(unsafe.Add(a, _consts[126]))
	if N != 2 {
		goto i
	}
	Fn4273(m, v)
	a = m.M
	O = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = u
	P = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if P == O {
		goto d
	}
	Fn8563(m)
	a = m.M
d:
	m.G0 = d + 16
h:
	Q = *(*int32)(unsafe.Add(a, _consts[128]))
	if I != Q {
		goto j
	}
	Fn8570(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int64)(unsafe.Add(a, uint32(l0))) = z
	m.G0 = e + 48
	return
j:
	h = e + 8
	w = 0
	R = m.G0
	x = 48
	b = R - x
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(w)
	S = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(S)
	Fn11411(m, b+36, b+47)
	a = m.M
	U = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = X
	m.G0 = b + x
	i = e + 8
	Y = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = aa
	ab = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ab
	z = 1
	goto e
c:
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = j
	z = 0
	goto e
g:
	C = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+84)))
	l = D & 16777216
	if l != 0 {
		c = l1
		goto f
	}
	n = Fn507(m, l1)
	a = m.M
	if n != 0 {
		c = n
		goto f
	}
	j = -1
	goto b
f:
	o = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if 15 < uint32(o) {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_s(E * (1 - o&3))
	q = 0
l:
	if l != 0 {
		goto a
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto a
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = s
	if s != 0 {
		goto a
	}
	Fn2144(m, c)
	a = m.M
a:
	T = *(*int64)(unsafe.Add(a, uint32(f)+8))
	if q != 0 {
		goto m
	}
	y = T
n:
	j = y
	goto b
k:
	p = 8
	k = 1
	F = Fn1664(m, c, f+p, p, k, k, k)
	a = m.M
	q = int32(uint32(F) >> 31)
	goto l
m:
	y = -1
	goto n
i:
	Fn11406(m, d+4)
	a = m.M
	goto d
}
func Fn10263(m *base.Module, l0 int32) {
	a := m.M
	var i, g, z, b, j, d, A, k, l, n, c, B, C, D, e, E int32
	var F, o, p, q, G, H, f, I, J, r, s, h, t, u, v, K int32
	var L, N, w, x, y, O, P int32
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	z = base.I32_div_u_s(i-g, int32(72))
	if i == g {
		goto e
	}
	b = g
	j = z
f:
	Fn9357(m, b+16)
	a = m.M
	d = b + 56
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A == -1 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(d)+4))
	l = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if l == 0 {
		goto g
	}
	n = l
	c = k
h:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	switch B {
	case 0:
		goto i
	case 1:
		goto j
	default:
	}
b:
	q = n + -1
	if q != 0 {
		n = q
		c = c + 16
		goto h
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(d)))
	if G == 0 {
		goto d
	}
	Fn12725(m, k)
	a = m.M
d:
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if H != -1 {
		goto k
	}
	f = *(*int32)(unsafe.Add(a, uint32(b+4)))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[125]))
	if I < J {
		goto l
	}
	Fn8601(m, f)
	a = m.M
c:
	y = j + -1
	if y != 0 {
		b = b + 72
		j = y
		goto f
	}
e:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O != 0 {
		P = *(*int32)(unsafe.Add(a, uint32(l0)))
		Fn12726(m, P)
		a = m.M
	}
	return
j:
	e = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[125]))
	if E < F {
		goto m
	}
	Fn8601(m, e)
	a = m.M
	goto b
i:
	C = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if C == 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn12725(m, D)
	a = m.M
	goto b
m:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = p
	if p != 0 {
		goto b
	}
	Fn2144(m, e)
	a = m.M
	goto b
k:
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if h < 0 {
		goto n
	}
	t = 3
o:
	switch t {
	case 0, 1, 2, 4:
		goto a
	case 3:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	default:
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = v + -1
	if v != 1 {
		goto a
	}
	Fn9646(m, b+4)
	a = m.M
a:
	goto c
l:
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, f)
	a = m.M
	goto c
r:
	w = *(*int32)(unsafe.Add(a, uint32(b)+4))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = x + -1
	if x != 1 {
		goto a
	}
	Fn9647(m, b+4)
	a = m.M
	goto a
q:
	L = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if L < 1 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fn12725(m, N)
	a = m.M
	goto a
p:
	if h == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+4))
	Fn12725(m, K)
	a = m.M
	goto a
n:
	t = h ^ -2147483648
	goto o
}
func Fn10321(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn10267(m, b+e, i+e, l2, l3)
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
	Fn10267(m, l0, p+8, l2, l3)
	a = m.M
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10267(m, l0, o+8, l2, l3)
	a = m.M
	goto b
c:
	d = g
	goto d
f:
	Fn9637(m, b+8)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((l+-1)&255) {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(n)
	goto a
}
func Fn10479(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, d, x, i, y, z, A, B, c, e, j, C, k, l, n, o int32
	var p, q, D, f, g, r, s, t, E, u, F, b, G, H, v, w int32
	var I int32
	_ = C
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if i != 0 {
		goto d
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = x
	z = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if z == y {
		goto f
	}
	A = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if e == 1 {
		goto g
	}
	j = e
h:
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(j)
	if e != 1 {
		goto b
	}
	C = 0
	k = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	l = 1
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(k)
	if k == l {
		goto i
	}
	n = 0
	o = *(*int32)(unsafe.Add(a, _consts[135]))
	if o == n {
		goto j
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[136]))
	D = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, _consts[137])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[135])) = p
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(p)
	f = n
k:
	g = *(*int32)(unsafe.Add(a, uint32(q+f)))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto c
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	t = f + 4
	if o<<2 != t {
		f = t
		goto k
	}
	if D == 0 {
		goto b
	}
	Fn12725(m, q)
	a = m.M
b:
	m.G0 = c + 16
f:
	u = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < u {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = u + 1
l:
	F = *(*int32)(unsafe.Add(a, uint32(h)))
	b = *(*int32)(unsafe.Add(a, uint32(F)))
	if b == 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[125]))
	if G < H {
		goto m
	}
	Fn8601(m, b)
	a = m.M
a:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 20158236
	return 1
d:
	Fn4781(m, i)
	a = m.M
	goto e
g:
	j = A
	goto h
j:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(E)
	goto b
i:
	Fn10203(m, c+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn10480(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, x, h, y, z, A, B, c, e, i, C, j, k, l, n, o int32
	var p, D, f, g, q, r, s, E, t, u, F, b, G, H, v, w int32
	var I int32
	_ = C
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	h = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if h != 0 {
		goto d
	}
	Fn4734(m, 16956018, 17037819)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	y = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = x
	z = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if z == y {
		goto f
	}
	A = 0
	B = m.G0
	c = B - 16
	m.G0 = c
	e = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if e == 1 {
		goto g
	}
	i = e
h:
	*(*uint8)(unsafe.Add(a, _consts[127])) = uint8(i)
	if e != 1 {
		goto b
	}
	C = 0
	j = int32(*(*uint8)(unsafe.Add(a, _consts[134])))
	k = 1
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(j)
	if j == k {
		goto i
	}
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[135]))
	if n == l {
		goto j
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[136]))
	D = *(*int32)(unsafe.Add(a, _consts[137]))
	*(*int64)(unsafe.Add(a, _consts[137])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[135])) = o
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(o)
	f = l
k:
	g = *(*int32)(unsafe.Add(a, uint32(p+f)))
	q = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < q {
		goto c
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = r
	if r != 0 {
		goto c
	}
	Fn2144(m, g)
	a = m.M
c:
	s = f + 4
	if n<<2 != s {
		f = s
		goto k
	}
	if D == 0 {
		goto b
	}
	Fn12725(m, p)
	a = m.M
b:
	m.G0 = c + 16
f:
	t = *(*int32)(unsafe.Add(a, _consts[104]))
	if 1073741823 < t {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[104])) = t + 1
l:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	b = *(*int32)(unsafe.Add(a, uint32(F)))
	if b == 0 {
		goto a
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[125]))
	if G < H {
		goto m
	}
	Fn8601(m, b)
	a = m.M
a:
	I = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(I))) = 20158236
	return 1
d:
	Fn4781(m, h)
	a = m.M
	goto e
g:
	i = A
	goto h
j:
	E = 0
	*(*uint8)(unsafe.Add(a, _consts[134])) = uint8(E)
	goto b
i:
	Fn10203(m, c+15, 17063712, 20103702, 20103736)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto a
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto a
	}
	Fn2144(m, b)
	a = m.M
	goto a
}
func Fn10549(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn10249(m, b+e, i+e, l2, l3)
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
	Fn10249(m, l0, p+8, l2, l3)
	a = m.M
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10249(m, l0, o+8, l2, l3)
	a = m.M
	goto b
c:
	d = g
	goto d
f:
	Fn9637(m, b+8)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((l+-1)&255) {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(n)
	goto a
}
func Fn10571(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var s, c, t, u, v, j, f, w, x, y, z, d, k, l, A, B int32
	var C, D, g, n, E, o, b, F, p, e, h, q, i int32
	var G, H, I, J, K, L, N, O, r int64
	s = m.G0
	c = s - 48
	m.G0 = c
	t = Fn2180(m, l1, l2, l3, 0)
	a = m.M
	if t != -1 {
		r = 0
		goto b
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[4]))
	j = v + 88
	f = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if f == 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(f)+4))
	x = *(*int32)(unsafe.Add(a, _consts[126]))
	if x == 2 {
		goto d
	}
	y = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = y
	l = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	A = *(*int32)(unsafe.Add(a, _consts[126]))
	if A != 2 {
		goto e
	}
	Fn4273(m, l)
	a = m.M
	B = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = k
	C = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if C == B {
		goto a
	}
	Fn8563(m)
	a = m.M
a:
	m.G0 = d + 16
d:
	D = *(*int32)(unsafe.Add(a, _consts[128]))
	if w == D {
		goto f
	}
	g = c + 8
	n = 0
	E = m.G0
	o = 48
	b = E - o
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(n)
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(F)
	Fn11411(m, b+36, b+47)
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
g:
	i = c + 8
	K = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = K
	L = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = L
	N = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
	r = 1
b:
	*(*int64)(unsafe.Add(a, uint32(l0))) = r
	m.G0 = c + 48
	return
f:
	Fn8570(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	p = 8
	e = c + p
	h = Fn12722(m, p)
	a = m.M
	if h != 0 {
		goto h
	}
	Fn8571(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Fn11406(m, d+4)
	a = m.M
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19765396
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19765444
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(q)
	goto g
}
func Fn10706(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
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
	Fn10592(m, b+e, i+e, l2, l3, l4)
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
	Fn10592(m, l0, p+8, l2, l3, l4)
	a = m.M
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10592(m, l0, o+8, l2, l3, l4)
	a = m.M
	goto b
c:
	d = g
	goto d
f:
	Fn9637(m, b+8)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	if 253 < uint32((l+-1)&255) {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(n)
	goto a
}
func Fn10723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, d, e int32
	var f, g, h, i, j int64
	b = Fn12723(m, 72)
	a = m.M
	if b == 0 {
		goto b
	}
	if l3 == 0 {
		d = 1
		goto a
	}
	c = Fn12723(m, l3)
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
	Fn8571(m, 1, l3)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Fn11121(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10780(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, d, k, e, l, f, c, n, g, h int32
	var o int64
	_ = k
	i = m.G0
	b = i - 32
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	k = base.B2i32(d == -1)
	if d == -1 {
		e = 10
	} else {
		e = j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e
	l = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if d == -1 {
		f = 19593734
	} else {
		f = l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	Fn8591(m, b+20, 16778371, b+8)
	a = m.M
	c = Fn12723(m, 12)
	a = m.M
	if c != 0 {
		n = *(*int32)(unsafe.Add(a, uint32(b)+28))
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+20))
		*(*int64)(unsafe.Add(a, uint32(c))) = o
		g = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+36)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0)+32)) = 19577000
		*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
		h = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+24)) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0))) = h
		m.G0 = b + 32
		return
	}
	Fn11121(m, 12, 4)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn10886(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	Fn10252(m, b+e, i+e, l2, l3)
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
	Fn10252(m, l0, p+8, l2, l3)
	a = m.M
	goto b
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	Fn10252(m, l0, o+8, l2, l3)
	a = m.M
	goto b
c:
	d = g
	goto d
f:
	Fn9637(m, b+8)
	a = m.M
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+38)))
	if 253 < uint32((l+-1)&255) {
		goto a
	}
	n = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+38)) = uint8(n)
	goto a
}
func Fn10923(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, e, f, n, o, g, p, q, r, d, s, c int32
	var h int64
	i = m.G0
	b = i - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(b))) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 19618064
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = 1610612768
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	k = Fn9377(m, j, b+12)
	a = m.M
	if k != 0 {
		s = m.G0
		c = s - 32
		m.G0 = c
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
		*(*int32)(unsafe.Add(a, uint32(c))) = 20089860
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19589428
		*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
		h = 32
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(h)%64) | base.I64_extend_i32_u(c+8)
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(h)%64) | base.I64_extend_i32_u(c)
		Fn8594(m, 16780435, c+16, 20089916)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(b)))
		e = *(*int32)(unsafe.Add(a, uint32(b)+4))
		f = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if -1 < f {
			if e == 0 {
				if f != 0 {
					q = 0
					r = *(*int32)(unsafe.Add(a, _consts[7]))
					Fn4116(m, r, 16907861)
					a = m.M
					d = q
				} else {
					d = 20275416
				}
			} else {
				g = 0
				p = Fn3050(m, e, f, 1, g, g)
				a = m.M
				d = p
			}
		} else {
			n = 0
			o = *(*int32)(unsafe.Add(a, _consts[7]))
			Fn4116(m, o, 16907809)
			a = m.M
			d = n
		}
		if d == 0 {
			Fn8544(m, 19763332)
			a = m.M
			base.Wasm_trap_unreachable()
			for {
			}
		} else {
			if l == 0 {
			} else {
				Fn12726(m, e)
				a = m.M
			}
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
			m.G0 = b + 32
			return
		}
	}
}
func Fn11037(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn11061(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ae, c, af, ag, ah, E, s, g, f, F, ai, n, aj, o, ak, p int32
	var t, i, u, G, v, H, I, J, K, L, N, O, P, Q, w, j int32
	var x, R, S, y, T, k, z, U, V, W, X, Y, Z, A, h, B int32
	var l, C, aa, D, d, e, al, q, am, b, an, ab int32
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
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = an - g + l4
	ab = 2
	goto h
c:
	q = 19623932
	am = m.G0
	b = am - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto i
	}
	if uint32(l3) < uint32(l5) {
		goto j
	}
	r = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, q)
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
	Fn8594(m, 16778798, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ad = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ad | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ad | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ac = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ac | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ac | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, q)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11062(m *base.Module, l0 int32) {
	a := m.M
	var b, h, i, j, k, d, z, A, l, B, C, D, n, c, o, p int32
	var q, r, e, E, F, s, G, H, I, t, u, v, f, w, J, K int32
	var x, L, g, y, N int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h + -1
	if h != 1 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if j == 0 {
		} else {
			k = j
			d = i
			for {
				z = *(*int32)(unsafe.Add(a, uint32(d)))
				if z == 0 {
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(d+4)))
					Fn12725(m, A)
					a = m.M
				}
				l = k + -1
				if l != 0 {
					k = l
					d = d + 12
					continue
				}
				break
				break
			}
		}
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if B == 0 {
		} else {
			Fn12725(m, i)
			a = m.M
		}
		C = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if C == 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(b)+24))
			Fn12725(m, D)
			a = m.M
		}
		if b == -1 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + -1
			if n != 1 {
			} else {
				Fn12725(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + -1
	if o != 1 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(c)+12))
		q = *(*int32)(unsafe.Add(a, uint32(c)+16))
		if q == 0 {
		} else {
			r = q
			e = p
			for {
				E = *(*int32)(unsafe.Add(a, uint32(e)))
				if E == 0 {
				} else {
					F = *(*int32)(unsafe.Add(a, uint32(e+4)))
					Fn12725(m, F)
					a = m.M
				}
				s = r + -1
				if s != 0 {
					r = s
					e = e + 12
					continue
				}
				break
				break
			}
		}
		G = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if G == 0 {
		} else {
			Fn12725(m, p)
			a = m.M
		}
		H = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if H == 0 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(c)+24))
			Fn12725(m, I)
			a = m.M
		}
		if c == -1 {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(c)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = t + -1
			if t != 1 {
			} else {
				Fn12725(m, c)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
	} else {
		f = u
		w = v
		for {
			J = *(*int32)(unsafe.Add(a, uint32(f)))
			if J == 0 {
			} else {
				K = *(*int32)(unsafe.Add(a, uint32(f+4)))
				Fn12726(m, K)
				a = m.M
			}
			x = w + -1
			if x != 0 {
				f = f + 12
				w = x
				continue
			}
			break
			break
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
	} else {
		Fn12726(m, u)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = y + -1
		if y != 1 {
		} else {
			N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			Fn9793(m, g, N)
			a = m.M
		}
	}
	return
}
func Fn11112(m *base.Module, l0 int32) {
	a := m.M
	var f, k, s, g, h, j, l, t, i, e, n, u, v, b, w, c int32
	var o, x, d int32
	var p, q, r int64
	f = *(*int32)(unsafe.Add(a, uint32(l0)+780))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if uint32(k) <= uint32(f) {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	g = *(*int32)(unsafe.Add(a, uint32(s+f*20)))
	if g == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if uint32(h) <= uint32(g) {
		o = g
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	l = j + g*9
	t = *(*int32)(unsafe.Add(a, uint32(l)+1))
	if t != 1 {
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
		o = e
		goto b
	}
	n = j + e*9
	u = *(*int32)(unsafe.Add(a, uint32(n)+1))
	if u != 1 {
		i = e
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+1)) = f
	i = e
	goto c
b:
	x = m.G0
	d = x - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	r = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = r | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = r | base.I64_extend_i32_u(d+12)
	Fn8594(m, 16778292, d+16, 19622296)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return
f:
	w = m.G0
	c = w - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	q = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = q | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = q | base.I64_extend_i32_u(c+12)
	Fn8594(m, 16778292, c+16, 19623144)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	v = m.G0
	b = v - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	p = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+12)
	Fn8594(m, 16778292, b+16, 19623128)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11346(m *base.Module, l0 int32) {
	h := m.M
	var V, W, O, P, Y, Z, af, X, ag, ah, aa, ai, Q, aj, ak, R int32
	var n, L, N, a, b, c, d, e, f, g, o, y, p, S, ab, q int64
	var z, ac, r, A, i, T, B, U, ad, s, C, ae, t, D, j, E int64
	var u, F, v, G, k, H, w, I, x, J, l, K int64
	V = Fn12723(m, 262144)
	h = m.M
	if V == 0 {
		Fn8571(m, 8, 262144)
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
		Z = *(*int32)(unsafe.Add(h, _consts[142]))
		if Z != 0 {
			X = Z
		} else {
			af = Fn8643(m)
			h = m.M
			X = af
		}
		ag = *(*int32)(unsafe.Add(h, uint32(X)+4))
		ah = *(*int32)(unsafe.Add(h, uint32(X)))
		aa = *(*int32)(unsafe.Add(h, _consts[143]))
		if aa != 0 {
			Q = aa
		} else {
			ai = Fn8644(m)
			h = m.M
			Q = ai
		}
		aj = *(*int32)(unsafe.Add(h, uint32(ag)+12))
		ak = m.T0[aj].(func(*base.Module, int32) int32)(m, ah)
		h = m.M
		n = *(*int64)(unsafe.Add(h, uint32(Q)))
		L = *(*int64)(unsafe.Add(h, uint32(Q+8)))
		R = Q + 32
		N = L ^ base.I64_extend_i32_u(ak)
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
func Fn11401(m *base.Module, l0 int32) {
	a := m.M
	var i, d, j, k, l, n, f, g, o, e, h, p, b, q, r, s int32
	var c, t int32
	i = m.G0
	d = i - 16
	m.G0 = d
	j = int32(*(*uint8)(unsafe.Add(a, _consts[131])))
	switch j {
	default:
	case 1:
		goto b
	case 2:
		goto c
	case 3:
		goto a
	}
	k = 0
	l = 2
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(l)
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(k)
	if n != 1 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, _consts[144]))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = f
	if f != 0 {
		goto e
	}
	g = 12
	o = m.G0
	e = o - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19781384
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d + g
	h = 20102864
	Fn9160(m, 1, e+8, h, e+g, h, 0, d, 19763756)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	s = m.G0
	c = s - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 85
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19763048
	t = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(t)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19763536
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11145(m, c+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	return
e:
	r = 3
	*(*uint8)(unsafe.Add(a, _consts[131])) = uint8(r)
	goto a
c:
	p = m.G0
	b = p - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 113
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19763090
	q = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 19763536
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 12
	Fn11145(m, b+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8672(m, 19631636, 43, 19763448)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11433(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, h, z, A, B, b, n, o, C, D, E, i, p, F, j, k int32
	var G, H, q, I, J, K, d, L, e, f, N, O, r, c, s, t int32
	var u, v, l, w, P, x, Q, g int32
	y = m.G0
	h = y - 16
	m.G0 = h
	z = *(*int32)(unsafe.Add(a, _consts[126]))
	if z == 2 {
		goto d
	}
	A = 0
	B = m.G0
	b = B - 16
	m.G0 = b
	n = *(*int32)(unsafe.Add(a, _consts[125]))
	*(*int32)(unsafe.Add(a, _consts[125])) = A
	o = Fn4272(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h + 15
	C = *(*int32)(unsafe.Add(a, _consts[126]))
	if C != 2 {
		goto e
	}
	Fn4273(m, o)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[125])) = n
	E = int32(*(*uint8)(unsafe.Add(a, _consts[127])))
	if E == D {
		goto b
	}
	Fn8563(m)
	a = m.M
b:
	m.G0 = b + 16
d:
	i = *(*int32)(unsafe.Add(a, _consts[128]))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < p {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = p + 1
f:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if -1 < k {
		goto g
	}
	G = 0
	H = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, H, 16907809)
	a = m.M
	d = G
a:
	if d == 0 {
		goto h
	}
	if F != 0 {
		Fn12726(m, j)
		a = m.M
	}
	L = 0
	e = *(*int32)(unsafe.Add(a, _consts[8]))
	f = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49])))
	if f == L {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[49]))) = N
	O = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[50]))) = O + -1
	Fn2197(m, f)
	a = m.M
	c = f
j:
	*(*int32)(unsafe.Add(a, uint32(c+12))) = -1
	base.MemoryFill(m, c+16, int32(0), int32(4))
	s = *(*int32)(unsafe.Add(a, _consts[8]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	l = c + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = l
	w = c + -4
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | P&3
	x = s + 3824
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = Q + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = l
	g = c
k:
	if g == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	m.G0 = h + 16
	return
e:
	Fn11406(m, b+4)
	a = m.M
	goto b
l:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8544(m, 19763332)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if j != 0 {
		q = 0
		I = Fn3050(m, j, k, 1, q, q)
		a = m.M
		d = I
		goto a
	}
	if k == 0 {
		d = 20275416
		goto a
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[7]))
	Fn4116(m, K, 16907861)
	a = m.M
	d = J
	goto a
c:
	g = 0
	goto k
i:
	r = Fn4222(m, 20216096, 1)
	a = m.M
	if r != 0 {
		c = r
		goto j
	}
	goto c
	goto c
}
func Fn11528(m *base.Module, l0 int32, l1 int32) {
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
func Fn11665(m *base.Module, l0 int32) {
	a := m.M
	var b, h, i, j, k, d, z, A, l, B, C, D, n, c, o, p int32
	var q, r, e, E, F, s, G, H, I, t, u, v, f, w, J, K int32
	var x, L, g, y, N int32
	b = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = h + -1
	if h != 1 {
	} else {
		i = *(*int32)(unsafe.Add(a, uint32(b)+12))
		j = *(*int32)(unsafe.Add(a, uint32(b)+16))
		if j == 0 {
		} else {
			k = j
			d = i
			for {
				z = *(*int32)(unsafe.Add(a, uint32(d)))
				if z == 0 {
				} else {
					A = *(*int32)(unsafe.Add(a, uint32(d+4)))
					Fn12725(m, A)
					a = m.M
				}
				l = k + -1
				if l != 0 {
					k = l
					d = d + 12
					continue
				}
				break
				break
			}
		}
		B = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if B == 0 {
		} else {
			Fn12725(m, i)
			a = m.M
		}
		C = *(*int32)(unsafe.Add(a, uint32(b)+20))
		if C == 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(b)+24))
			Fn12725(m, D)
			a = m.M
		}
		if b == -1 {
		} else {
			n = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = n + -1
			if n != 1 {
			} else {
				Fn12725(m, b)
				a = m.M
			}
		}
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o + -1
	if o != 1 {
	} else {
		p = *(*int32)(unsafe.Add(a, uint32(c)+12))
		q = *(*int32)(unsafe.Add(a, uint32(c)+16))
		if q == 0 {
		} else {
			r = q
			e = p
			for {
				E = *(*int32)(unsafe.Add(a, uint32(e)))
				if E == 0 {
				} else {
					F = *(*int32)(unsafe.Add(a, uint32(e+4)))
					Fn12725(m, F)
					a = m.M
				}
				s = r + -1
				if s != 0 {
					r = s
					e = e + 12
					continue
				}
				break
				break
			}
		}
		G = *(*int32)(unsafe.Add(a, uint32(c)+8))
		if G == 0 {
		} else {
			Fn12725(m, p)
			a = m.M
		}
		H = *(*int32)(unsafe.Add(a, uint32(c)+20))
		if H == 0 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(c)+24))
			Fn12725(m, I)
			a = m.M
		}
		if c == -1 {
		} else {
			t = *(*int32)(unsafe.Add(a, uint32(c)+4))
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = t + -1
			if t != 1 {
			} else {
				Fn12725(m, c)
				a = m.M
			}
		}
	}
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if v == 0 {
	} else {
		f = u
		w = v
		for {
			J = *(*int32)(unsafe.Add(a, uint32(f)))
			if J == 0 {
			} else {
				K = *(*int32)(unsafe.Add(a, uint32(f+4)))
				Fn12726(m, K)
				a = m.M
			}
			x = w + -1
			if x != 0 {
				f = f + 12
				w = x
				continue
			}
			break
			break
		}
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)))
	if L == 0 {
	} else {
		Fn12726(m, u)
		a = m.M
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if g == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = y + -1
		if y != 1 {
		} else {
			N = *(*int32)(unsafe.Add(a, uint32(l0)+32))
			Fn9793(m, g, N)
			a = m.M
		}
	}
	return
}
func Fn11676(m *base.Module, l0 int32) {
	a := m.M
	var d, e, f, b, j, k, l, n, o, g, p, q, r, c, h, i int32
	d = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	if e == 0 {
		goto d
	}
	f = e
	b = d
e:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	switch j + -1 {
	case 0:
		goto f
	case 1:
		goto g
	default:
	case 3:
		goto h
	}
a:
	g = f + -1
	if g != 0 {
		f = g
		b = b + 20
		goto e
	}
d:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	if p != 0 {
		Fn12726(m, d)
		a = m.M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+324))
	if q != 0 {
		r = *(*int32)(unsafe.Add(a, uint32(l0)+328))
		Fn12726(m, r)
		a = m.M
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+308))
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = h + -1
	if h != 1 {
		goto b
	}
	Fn11668(m, c+8)
	a = m.M
	if c == -1 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i + -1
	if i != 1 {
		goto b
	}
	Fn12725(m, c)
	a = m.M
b:
	return
c:
	o = *(*int32)(unsafe.Add(a, uint32(b+4)))
	Fn12726(m, o)
	a = m.M
	goto a
h:
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if n == 0 {
		goto a
	}
	goto c
g:
	l = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if l != 0 {
		goto c
	}
	goto a
f:
	k = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if k != 0 {
		goto c
	}
	goto a
	goto a
}
func Fn11683(m *base.Module, l0 int32) {
	a := m.M
	var e, p, H, f, q, I, g, r, d, s, t, h, u, J, i, v int32
	var K, w, j, x, L, k, y, N, l, z, O, P, Q, R, n, A int32
	var S, b, B, C, D, o, E, T, c, F, G int32
	var U, V int64
	e = *(*int32)(unsafe.Add(a, uint32(l0)+1696))
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = p + -1
	if p != 1 {
	} else {
		Fn9794(m, e)
		a = m.M
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1324)))
	if H == 2 {
	} else {
		f = *(*int32)(unsafe.Add(a, uint32(l0)+1312))
		q = *(*int32)(unsafe.Add(a, uint32(f)))
		*(*int32)(unsafe.Add(a, uint32(f))) = q + -1
		if q != 1 {
		} else {
			I = *(*int32)(unsafe.Add(a, uint32(l0)+1316))
			Fn11505(m, f, I)
			a = m.M
		}
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+1700))
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = r + -1
	if r != 1 {
	} else {
		Fn11635(m, g)
		a = m.M
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+1704))
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = s + -1
		if s != 1 {
		} else {
			Fn11635(m, d)
			a = m.M
		}
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1344)))
	if t == 255 {
	} else {
		if t == 2 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(l0)+1332))
			u = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = u + -1
			if u != 1 {
			} else {
				J = *(*int32)(unsafe.Add(a, uint32(l0)+1336))
				Fn11505(m, h, J)
				a = m.M
			}
		}
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+1328))
	v = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = v + -1
	if v != 1 {
	} else {
		Fn11635(m, i)
		a = m.M
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+1352))
	if K == 2 {
	} else {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1372)))
		if w == 255 {
		} else {
			if w == 2 {
			} else {
				j = *(*int32)(unsafe.Add(a, uint32(l0)+1360))
				x = *(*int32)(unsafe.Add(a, uint32(j)))
				*(*int32)(unsafe.Add(a, uint32(j))) = x + -1
				if x != 1 {
				} else {
					L = *(*int32)(unsafe.Add(a, uint32(l0)+1364))
					Fn11505(m, j, L)
					a = m.M
				}
			}
		}
		k = *(*int32)(unsafe.Add(a, uint32(l0)+1376))
		y = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = y + -1
		if y != 1 {
		} else {
			Fn11635(m, k)
			a = m.M
		}
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+1380))
	if N == -1 {
	} else {
		l = *(*int32)(unsafe.Add(a, uint32(l0)+1416))
		z = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = z + -1
		if z != 1 {
		} else {
			Fn11635(m, l)
			a = m.M
		}
		O = *(*int32)(unsafe.Add(a, uint32(l0)+1392))
		if O == 0 {
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+1396))
			Fn12725(m, P)
			a = m.M
		}
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+1404))
		if Q == 0 {
		} else {
			R = *(*int32)(unsafe.Add(a, uint32(l0)+1408))
			Fn12725(m, R)
			a = m.M
		}
	}
	Fn11761(m, l0)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(l0)+2368))
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A + -1
	if A != 1 {
	} else {
		S = *(*int32)(unsafe.Add(a, uint32(l0)+2372))
		Fn11505(m, n, S)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(b))) = B + -1
	if B != 1 {
	} else {
		Fn11676(m, b+16)
		a = m.M
		if b == -1 {
		} else {
			C = *(*int32)(unsafe.Add(a, uint32(b)+4))
			*(*int32)(unsafe.Add(a, uint32(b)+4)) = C + -1
			if C != 1 {
			} else {
				Fn12725(m, b)
				a = m.M
			}
		}
	}
	U = *(*int64)(unsafe.Add(a, uint32(l0)+1712))
	V = *(*int64)(unsafe.Add(a, uint32(l0)+1720))
	if U^2|V == 0 {
	} else {
		D = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1772)))
		if D == 255 {
		} else {
			if D == 2 {
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(l0)+1760))
				E = *(*int32)(unsafe.Add(a, uint32(o)))
				*(*int32)(unsafe.Add(a, uint32(o))) = E + -1
				if E != 1 {
				} else {
					T = *(*int32)(unsafe.Add(a, uint32(l0)+1764))
					Fn11505(m, o, T)
					a = m.M
				}
			}
		}
		c = *(*int32)(unsafe.Add(a, uint32(l0)+2352))
		F = *(*int32)(unsafe.Add(a, uint32(c)))
		*(*int32)(unsafe.Add(a, uint32(c))) = F + -1
		if F != 1 {
		} else {
			Fn11676(m, c+16)
			a = m.M
			if c == -1 {
			} else {
				G = *(*int32)(unsafe.Add(a, uint32(c)+4))
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = G + -1
				if G != 1 {
				} else {
					Fn12725(m, c)
					a = m.M
				}
			}
		}
	}
	return
}
func Fn11921(m *base.Module, l0 int32, l1 int32) {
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
func Fn11993(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, d, c, f, l, q, r, s, h, t, u, n, i, v, b, g int32
	var w, e, x int32
	var j, o, p int64
	k = 0
	d = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if uint32(d) < uint32(c) {
		g = k
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	l = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if q == 0 {
		goto b
	}
	if uint32(f) <= uint32(c) {
		g = k
		goto a
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l+c))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+r))))
	g = s
a:
	return g & 1
c:
	w = m.G0
	e = w - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	x = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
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
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l+c+h))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0+t))))
	if u != 0 {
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
	i = 19776836
	v = m.G0
	b = v - 32
	m.G0 = b
	if uint32(f) < uint32(c) {
		goto g
	}
	if uint32(f) < uint32(d) {
		goto h
	}
	j = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(c) <= uint32(d) {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778123, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	p = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = p | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = p | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = f
	o = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = o | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = o | base.I64_extend_i32_u(b+8)
	Fn8594(m, 16778741, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12043(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var n, W, g, b, c, X, Y, Z, aa, ab, A, u, B, C, f, j int32
	var h, o, D, p, ac, E, ad, v, F, G, H, q, ae, I, J, w int32
	var x, y, i, af, K, L, ag, N, O, z, P, r, ah, Q, k, s int32
	var ai, R, t, S, T, d, aj, ak, U, al, e, am, V, l int32
	n = 0
	W = m.G0
	g = W - 16
	m.G0 = g
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		l = n
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l3)))
	if X == 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(Y) <= uint32(b) {
		l = n
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	aa = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(aa+b))))
	if Z != ab {
		l = n
		goto b
	}
	V = b + 1
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = V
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
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if j == ac {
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
	aj = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aj == 0 {
		l = n
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(g)+8))
	U = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if uint32(ak) <= uint32(U) {
		V = U
		goto g
	}
	al = m.G0
	e = al - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 19767312
	am = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(am)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19767332
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 12
	Fn11145(m, e+20)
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
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if j == ai {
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
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if j == ah {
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
	Fn8618(m, b, c, C, 19776772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ad = *(*int32)(unsafe.Add(a, uint32(h)))
	v = j * 16843009
	F = ad ^ v
	G = -2139062144
	if (16843008-F|F)&G == G {
		goto m
	}
	H = o
	q = h
n:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if j == ae {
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
	af = *(*int32)(unsafe.Add(a, uint32(i)))
	K = af ^ v
	L = -2139062144
	if (16843008-K|K)&L != L {
		k = i
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(i+4)))
	N = ag ^ v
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
func Fn12091(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 64
	a = h - e
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 20090108
	d = 20090092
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
	f = 5
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + f
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = a + 60
	g = 6
	i = Fn9323(m, l1, 20090240, f, 20090192, g, a+12, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn12115(m *base.Module, l0 int32, l1 int32) {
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
func Fn12159(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var f, i, J, c, K, t, j, k, l, u, v, w, x, y, n, L int32
	var z, o, N, A, O, g, B, d, C, e, D, p, P, E, F, G int32
	var q, H, r, b, s, Q, R, I, h int32
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	c = *(*int32)(unsafe.Add(a, uint32(J)+80))
	if c == 0 {
		goto d
	}
	if uint32(c) < uint32(f) {
		goto h
	}
	if f == c {
		goto d
	}
i:
	Fn11158(m, i, f, c, f, 19779924)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	t = 0
	if uint32(f-c) < uint32(l2) {
		h = t
		goto a
	}
	j = 0
	if l2 == j {
		n = j
		goto e
	}
	k = l1
	l = i + c
	u = l2
j:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if v != w {
		goto k
	}
	x = 1
	y = u + -1
	if y != 0 {
		k = k + x
		l = l + x
		u = y
		goto j
	}
	n = j
e:
	if n != 0 {
		h = t
		goto a
	}
	L = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	z = base.B2i32(-65 < L)
	o = 1
	if l2 == o {
		g = z
		goto f
	}
	N = int32(*(*int8)(unsafe.Add(a, uint32(l1)+1)))
	A = z + base.B2i32(-65 < N)
	if l2 == 2 {
		g = A
		goto f
	}
	O = int32(*(*int8)(unsafe.Add(a, uint32(l1)+2)))
	g = A + base.B2i32(-65 < O)
f:
	if g == 0 {
		h = o
		goto a
	}
	B = g
l:
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(d)+80))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if C == e {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)+88))
	p = *(*int32)(unsafe.Add(a, uint32(d)+84))
	P = Fn11568(m, l0)
	a = m.M
	if P != 10 {
		goto m
	}
	if p == -1 {
		goto n
	}
	E = 1
	F = E
	G = p + E
o:
	q = Fn11568(m, l0)
	a = m.M
	if 128 <= uint32(q) {
		goto p
	}
	r = 1
g:
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = G
	b = r + C
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = b
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if b == 0 {
		goto c
	}
	if uint32(b) < uint32(e) {
		goto q
	}
	if b == e {
		goto c
	}
r:
	Fn8634(m, s, e, b, e, 19779876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	K = int32(*(*int8)(unsafe.Add(a, uint32(i+c))))
	if K < -64 {
		goto i
	}
	goto d
a:
	return h
k:
	n = v - w
	goto e
s:
	h = o
	goto a
t:
	I = B + -1
	if I != 0 {
		B = I
		goto l
	}
	goto s
b:
	goto t
n:
	Fn8624(m, 19779860)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	if D != -1 {
		F = D + 1
		G = p
		goto o
	}
	Fn8624(m, 19779892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if !(2048 <= uint32(q)) {
		r = 2
		goto g
	}
	if uint32(q) < 65536 {
		goto u
	}
	H = 4
v:
	r = H
	goto g
u:
	H = 3
	goto v
c:
	if b == e {
		goto b
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(s+b))))
	if -1 < R {
		goto b
	}
	goto b
q:
	Q = int32(*(*int8)(unsafe.Add(a, uint32(s+b))))
	if Q < -64 {
		goto r
	}
	goto c
	goto c
}
func Fn12289(m *base.Module, l0 int32, l1 int32, l2 int32) {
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
func Fn12387(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var j, b, e, c, f, k, d int32
	var g, h, i, l int64
	j = m.G0
	b = j - 96
	m.G0 = b
	if 7 < uint32(l2) {
		goto c
	}
	if l3 == 0 {
		goto d
	}
c:
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
a:
	d = -1
b:
	m.G0 = b + 96
	return d
d:
	e = Fn12362(m, l0, 1, l1, b+32)
	a = m.M
	if e != 0 {
		*(*int32)(unsafe.Add(a, _consts[21])) = e
		goto a
	}
	c = 0
	if l2 == c {
		d = c
		goto b
	}
	f = Fn12346(m, l0, b+8)
	a = m.M
	if f != 0 {
		*(*int32)(unsafe.Add(a, _consts[21])) = f
		goto a
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if k == 3 {
		goto e
	}
	g = 2
f:
	if uint32(l2) < 4 {
		goto g
	}
	h = g
h:
	i = h | base.I64_extend_i32_u(l2<<5&64)
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if i&l == i {
		d = c
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 2
	goto a
e:
	g = 16384
	goto f
g:
	h = 0
	goto h
}
func Fn12446(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var i, b, j, d, e, f, g, c, h int32
	i = m.G0
	b = i - 32
	m.G0 = b
	if l1 == 2147483647 {
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 50
a:
	h = -1
c:
	m.G0 = b + 32
	return h
b:
	if l2 != 3 {
		goto d
	}
	j = Fn12346(m, l0, b)
	a = m.M
	if j == 0 {
		goto e
	}
	e = 8
f:
	*(*int32)(unsafe.Add(a, _consts[21])) = e
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[21])) = 50
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d
	f = *(*int32)(unsafe.Add(a, uint32(l4)))
	g = 4
	if uint32(f) < uint32(g) {
		goto h
	}
	c = g
i:
	if c == 0 {
		goto j
	}
	base.MemoryCopy(m, l3, b+28, c)
j:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 4
	h = 0
	goto c
e:
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if 254 <= uint32((d+-7)&255) {
		goto g
	}
	e = 57
	goto f
h:
	c = f
	goto i
}
func Fn12457(m *base.Module, l0 int32) int32 {
	a := m.M
	var K, g, L, h, N, O, i, P, c, x, Q, y, R, S, T, z int32
	var A, U, B, V, n, W, b, o, p, am, an, C, q, X, j, d int32
	var D, Y, E, e, F, k, Z, aa, ab, ac, r, s, ad, ae, ao, af int32
	var ap, G, t, aq, f, l, ag, ah, u, ai, H, ar, as, aj, I, at int32
	var v, J, ak, al, w int32
	_ = at
	if l0&3 == 0 {
		c = l0
		goto b
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if K != 0 {
		goto l
	}
	o = l0
e:
	if o == l0 {
		goto m
	}
	p = o - l0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0+p))))
	if am == 0 {
		goto n
	}
m:
	*(*int32)(unsafe.Add(a, _consts[21])) = 28
	return -1
n:
	an = *(*int32)(unsafe.Add(a, _consts[120]))
	if an != -1 {
		goto o
	}
	Fn12409(m)
	a = m.M
o:
	C = 0
	q = *(*int32)(unsafe.Add(a, _consts[120]))
	if q == C {
		w = C
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(q)))
	if X == 0 {
		w = C
		goto c
	}
	j = q
	d = X
	D = q
p:
	if p != 0 {
		goto q
	}
	af = 0
r:
	if af != 0 {
		goto f
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(d+p))))
	if ap != 61 {
		goto f
	}
	G = 0
	t = *(*int32)(unsafe.Add(a, _consts[145]))
	if t == G {
		H = G
		goto g
	}
	aq = *(*int32)(unsafe.Add(a, _consts[146]))
	f = G
	l = aq
	ag = t
s:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	if ah != d {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	Fn12725(m, d)
	a = m.M
u:
	v = j
v:
	J = D + 4
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if ak != 0 {
		j = v
		d = ak
		D = J
		goto p
	}
	al = 0
	if J == v {
		w = al
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	w = al
c:
	return w
a:
	o = b
	goto e
b:
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = -2139062144
	if (16843008-x|x)&Q != Q {
		B = c
		goto h
	}
	y = c
	R = x
w:
	S = R ^ 1027423549
	T = -2139062144
	if (16843008-S|S)&T != T {
		B = y
		goto h
	}
	z = y + 4
	A = *(*int32)(unsafe.Add(a, uint32(z)))
	U = -2139062144
	if (16843008-A|A)&U == U {
		y = z
		R = A
		goto w
	}
	B = z
h:
	V = B + -1
x:
	n = V + 1
	W = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if W == 0 {
		b = n
		goto a
	}
	if W != 61 {
		V = n
		goto x
	}
	b = n
	goto a
y:
	g = l0 + 1
	if g&3 != 0 {
		goto z
	}
	c = g
	goto b
l:
	if K != 61 {
		goto y
	}
	o = l0
	goto e
z:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if L == 0 {
		b = g
		goto a
	}
	if L == 61 {
		b = g
		goto a
	}
	h = l0 + 2
	if h&3 == 0 {
		c = h
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if N == 0 {
		b = h
		goto a
	}
	if N == 61 {
		b = h
		goto a
	}
	O = 3
	i = l0 + O
	if i&O == 0 {
		c = i
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if P == 0 {
		b = i
		goto a
	}
	if P == 61 {
		b = i
		goto a
	}
	c = l0 + 4
	goto b
f:
	if D == j {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = d
A:
	v = j + 4
	goto v
q:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if Y != 0 {
		goto B
	}
	ad = d
	ae = 0
C:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	af = ae - ao
	goto r
B:
	E = l0 + 1
	e = d
	F = p + -1
	k = Y
D:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if k&255 != Z {
		r = e
		s = k
		goto d
	}
	if Z == 0 {
		r = e
		s = k
		goto d
	}
	if F == 0 {
		r = e
		s = k
		goto d
	}
	aa = 1
	ab = e + aa
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if ac != 0 {
		E = E + aa
		e = ab
		F = F + -1
		k = ac
		goto D
	}
	r = ab
	s = 0
d:
	ad = r
	ae = s & 255
	goto C
g:
	if H == 0 {
		goto i
	}
	ar = 0
	as = *(*int32)(unsafe.Add(a, _consts[146]))
	aj = t << 2
	I = Fn12728(m, as, aj+4)
	a = m.M
	if I == ar {
		goto i
	}
	at = 0
	*(*int32)(unsafe.Add(a, _consts[146])) = I
	*(*int32)(unsafe.Add(a, _consts[145])) = t + 1
	*(*int32)(unsafe.Add(a, uint32(I+aj))) = H
i:
	goto u
j:
	H = u
	goto g
t:
	if ah != 0 {
		u = f
		goto k
	}
	if f == 0 {
		u = f
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = f
	u = 0
k:
	ai = ag + -1
	if ai != 0 {
		f = u
		l = l + 4
		ag = ai
		goto s
	}
	goto j
	goto j
}
func Fn12483(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, r, s, t, u, h, i, b, j, v, w, k, l, x, y int32
	var n, c, e, o, f, g, p, z int32
	_ = u
	q = *(*int32)(unsafe.Add(a, _consts[55]))
	if q == 20541328 {
		goto b
	}
	d = 20541328
	*(*int32)(unsafe.Add(a, _consts[55])) = d
	r = 0
	*(*int32)(unsafe.Add(a, _consts[57])) = r
	*(*int32)(unsafe.Add(a, _consts[59])) = 16777216
	*(*int32)(unsafe.Add(a, _consts[58])) = 16777216
	s = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, _consts[148])) = s
	*(*int32)(unsafe.Add(a, _consts[149])) = 8388608
	*(*int32)(unsafe.Add(a, _consts[150])) = d
	*(*int32)(unsafe.Add(a, _consts[151])) = d
b:
	t = *(*int32)(unsafe.Add(a, _consts[152]))
	if t != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[152])) = 20540256
c:
	u = Fn12514(m, 20540768, 0)
	a = m.M
	if l1 != 0 {
		goto d
	}
	h = 5760
e:
	i = *(*int32)(unsafe.Add(a, _consts[153]))
	b = i
f:
	j = b << 2
	v = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154])))
	if v != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = b
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[154]))) = h
	w = 0
	*(*int32)(unsafe.Add(a, _consts[153])) = b
	l = w
h:
	x = 20540768
	y = *(*int32)(unsafe.Add(a, _consts[155]))
i:
	n = 0
	c = *(*int32)(unsafe.Add(a, _consts[156]))
	e = c & 2147483647
	if e == 1 {
		goto j
	}
	o = c + -1
k:
	if e == 2147483647 {
		goto l
	}
	f = o
m:
	g = *(*int32)(unsafe.Add(a, _consts[156]))
	if g == c {
		goto n
	}
	p = g
o:
	*(*int32)(unsafe.Add(a, _consts[156])) = p
	z = *(*int32)(unsafe.Add(a, _consts[157]))
	if g != c {
		goto i
	}
	if f != 0 {
		goto a
	}
	if z != 0 {
		goto p
	}
	if -1 < c {
		goto a
	}
p:
	Fn12491(m, x, e, y^128)
	a = m.M
a:
	return l
d:
	h = l1
	goto e
q:
	l = 6
	goto h
g:
	k = (b + 1) & 127
	if k != i {
		b = k
		goto f
	}
	goto q
j:
	o = n
	goto k
l:
	f = n
	goto m
n:
	p = f
	goto o
}
func Fn12590(m *base.Module, l0 float64, l1 int32) float64 {
	b := m.M
	var a, d, e int64
	var c, f int32
	var g float64
	a = base.I64_reinterpret_f64(l0)
	c = base.I32_wrap_i64(int64(uint64(a)>>52)) & 2047
	f = c + -1023
	if uint32(c) < 1075 {
		goto b
	}
	*(*float64)(unsafe.Add(b, uint32(l1))) = l0
	if a&4503599627370495 == 0 {
		goto c
	}
	if f == 1024 {
		g = l0
		goto a
	}
c:
	return base.F64_reinterpret_i64(a & int64(-9223372036854775807-1))
a:
	return g
b:
	if !(1022 < uint32(c)) {
		*(*int64)(unsafe.Add(b, uint32(l1))) = a & int64(-9223372036854775807-1)
		return l0
	}
	d = base.I64_extend_i32_u(f)
	if a<<(uint(d)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(b, uint32(l1))) = l0
		return base.F64_reinterpret_i64(a & int64(-9223372036854775807-1))
	}
	e = int64(-4503599627370496) >> (uint(d) % 64) & a
	*(*int64)(unsafe.Add(b, uint32(l1))) = e
	g = base.F64_sub(l0, base.F64_reinterpret_i64(e))
	goto a
}
func Fn12640(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, H, I, J, K, L, j, b, k, p, q, e, r, s, c, t int32
	var l, u, v, f, w, g, x, N, O, P, Q, y, z, A, B, C int32
	var D, R, n, d, E, F int32
	var G, h, i int64
	_ = L
	o = 1
	H = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if H < 0 {
		x = o
		goto d
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[55]))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	if J == 20541328 {
		goto e
	}
	L = Fn12480(m, 20541328)
	a = m.M
e:
	j = *(*int32)(unsafe.Add(a, _consts[88]))
	if K&-1073741825 == j {
		g = I
		goto a
	}
	b = l0 + 68
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k != 0 {
		goto f
	}
	p = j
g:
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	q = 1
	if k == 0 {
		g = q
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(b)))
	r = j | 1073741824
	if e != 0 {
		goto h
	}
	s = r
i:
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	if e == 0 {
		g = q
		goto a
	}
	c = e
j:
	if c&1073741824 != 0 {
		v = c
		goto k
	}
	t = c | 1073741824
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if l == c {
		goto l
	}
	u = l
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	if l != c {
		goto n
	}
	v = t
k:
	Fn12492(m, b, v, 1)
	a = m.M
n:
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	if f != 0 {
		goto o
	}
	w = r
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if f != 0 {
		c = f
		goto j
	}
	g = 1
a:
	x = base.B2i32(g == 0)
d:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if O&128 == 0 {
		z = o
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if P == Q {
		goto r
	}
	y = 2
s:
	z = y
q:
	G = 0
	h = m.T0[N].(func(*base.Module, int32, int64, int32) int64)(m, l0, G, z)
	a = m.M
	if h < G {
		i = h
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if A == 0 {
		goto t
	}
	C = A
	D = 4
u:
	R = *(*int32)(unsafe.Add(a, uint32(l0+D)))
	i = h + base.I64_extend_i32_s(R-C)
b:
	if x != 0 {
		goto c
	}
	n = l0 + 68
v:
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	if d == d {
		goto w
	}
	E = d
x:
	*(*int32)(unsafe.Add(a, uint32(n))) = E
	if d != d {
		goto v
	}
	if d&1073741824 == 0 {
		goto c
	}
	F = 1
	Fn12491(m, n, F, F)
	a = m.M
c:
	if i < 2147483648 {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[21])) = 61
	return -1
f:
	p = k
	goto g
h:
	s = e
	goto i
l:
	u = t
	goto m
o:
	w = f
	goto p
r:
	y = 1
	goto s
t:
	B = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if B == 0 {
		i = h
		goto b
	}
	C = B
	D = 20
	goto u
w:
	E = 0
	goto x
y:
	return base.I32_wrap_i64(i)
}
func Fn12672(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, a, e, d, f, c, g, l, h, n, o, p, q, r, s, i int32
	var j int32
	var t int64
	k = m.G0
	a = k - 192
	m.G0 = a
	e = 128
	base.MemoryFill(m, a, int32(0), e)
	d = a + e | 4
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = 60
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 5771
	f = l0 + -4
	for {
		c = f + 4
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		if g != 0 {
			l = Fn12697(m, 20149456, g)
			b = m.M
			h = base.B2i32(l != 0)
		} else {
			h = 0
		}
		if h != 0 {
			f = c
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	n = *(*int32)(unsafe.Add(b, uint32(a)+40))
	o = *(*int32)(unsafe.Add(b, uint32(a)+4))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(n - o)
	p = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = p
	t = Fn12667(m, a, l2, 1, 4294967295)
	b = m.M
	if l1 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(b, uint32(a)+4))
		r = *(*int32)(unsafe.Add(b, uint32(a)+40))
		s = *(*int32)(unsafe.Add(b, uint32(a)+104))
		i = q - r + s
		if i != 0 {
			j = c + i<<2
		} else {
			j = l0
		}
		*(*int32)(unsafe.Add(b, uint32(l1))) = j
	}
	m.G0 = a + 192
	return base.I32_wrap_i64(t)
}
func Fn12673(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.M
	var k, a, e, d, f, c, g, l, h, n, o, p, q, r, s, i int32
	var j int32
	var t int64
	k = m.G0
	a = k - 192
	m.G0 = a
	e = 128
	base.MemoryFill(m, a, int32(0), e)
	d = a + e | 4
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = 60
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = 5771
	f = l0 + -4
	for {
		c = f + 4
		g = *(*int32)(unsafe.Add(b, uint32(c)))
		if g != 0 {
			l = Fn12697(m, 20149456, g)
			b = m.M
			h = base.B2i32(l != 0)
		} else {
			h = 0
		}
		if h != 0 {
			f = c
			continue
		}
		break
		break
	}
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c
	*(*int64)(unsafe.Add(b, uint32(a)+96)) = 0
	n = *(*int32)(unsafe.Add(b, uint32(a)+40))
	o = *(*int32)(unsafe.Add(b, uint32(a)+4))
	*(*int64)(unsafe.Add(b, uint32(a)+104)) = base.I64_extend_i32_s(n - o)
	p = *(*int32)(unsafe.Add(b, uint32(a)+8))
	*(*int32)(unsafe.Add(b, uint32(a)+92)) = p
	t = Fn12667(m, a, l2, 1, 2147483648)
	b = m.M
	if l1 == 0 {
	} else {
		q = *(*int32)(unsafe.Add(b, uint32(a)+4))
		r = *(*int32)(unsafe.Add(b, uint32(a)+40))
		s = *(*int32)(unsafe.Add(b, uint32(a)+104))
		i = q - r + s
		if i != 0 {
			j = c + i<<2
		} else {
			j = l0
		}
		*(*int32)(unsafe.Add(b, uint32(l1))) = j
	}
	m.G0 = a + 192
	return base.I32_wrap_i64(t)
}
func Fn12682(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var R, b, n, S, e, y, z, T, f, A, g, B, C, h, D, d int32
	var o, E, p, F, G, H, q, r, I, s, J, i, K, c, j, t int32
	var u, L, U, N, O, P, v, w, V, x, Q, k int32
	var l int64
	R = m.G0
	b = R - 32
	m.G0 = b
	n = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if n == 0 {
		goto f
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1)))
	if S != 0 {
		goto g
	}
f:
	e = base.I32_extend8_s(n)
	y = e & 255
	if y == 0 {
		goto h
	}
	if l0&3 == 0 {
		d = l0
		goto b
	}
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if z != 0 {
		goto i
	}
	j = l0
c:
	k = j
d:
	m.G0 = b + 32
	return k - l0
g:
	l = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b))) = l
	t = l1 + 1
	u = n
j:
	L = b + int32(uint32(u)>>3)&28
	U = *(*int32)(unsafe.Add(a, uint32(L)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = int32(int64(U) | int64(N<<(uint(u)%32)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if O != 0 {
		t = t + N
		u = O
		goto j
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if P == 0 {
		k = l0
		goto d
	}
	v = l0
	w = P
k:
	V = *(*int32)(unsafe.Add(a, uint32(b+int32(uint32(w)>>3)&28)))
	if int32(uint32(V)>>(uint(w)%32))&1 != 0 {
		k = v
		goto d
	}
	x = v + 1
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if Q != 0 {
		v = x
		w = Q
		goto k
	}
	k = x
	goto d
a:
	j = c
	goto c
b:
	o = *(*int32)(unsafe.Add(a, uint32(d)))
	E = -2139062144
	if (16843008-o|o)&E != E {
		s = d
		goto e
	}
	p = d
	F = o
l:
	G = F ^ y*16843009
	H = -2139062144
	if (16843008-G|G)&H != H {
		s = p
		goto e
	}
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	I = -2139062144
	if (16843008-r|r)&I == I {
		p = q
		F = r
		goto l
	}
	s = q
e:
	J = s + -1
m:
	i = J + 1
	K = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if K == 0 {
		c = i
		goto a
	}
	if K != e&255 {
		J = i
		goto m
	}
	c = i
	goto a
n:
	f = l0 + 1
	if f&3 != 0 {
		goto o
	}
	d = f
	goto b
h:
	T = Fn12685(m, l0)
	a = m.M
	j = l0 + T
	goto c
i:
	if z != e&255 {
		goto n
	}
	j = l0
	goto c
o:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if A == 0 {
		c = f
		goto a
	}
	if A == e&255 {
		c = f
		goto a
	}
	g = l0 + 2
	if g&3 == 0 {
		d = g
		goto b
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if B == 0 {
		c = g
		goto a
	}
	if B == e&255 {
		c = g
		goto a
	}
	C = 3
	h = l0 + C
	if h&C == 0 {
		d = h
		goto b
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if D == 0 {
		c = h
		goto a
	}
	if D == e&255 {
		c = h
		goto a
	}
	d = l0 + 4
	goto b
}
func Fn12685(m *base.Module, l0 int32) int32 {
	b := m.M
	var u, d, v, e, w, j, f, x, g, a, k, l, n, o, h, p int32
	var q, r, i, s, t, y, c int32
	if l0&3 == 0 {
		a = l0
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(l0))))
	if u != 0 {
		goto c
	}
	return l0 - l0
b:
	return c - l0
a:
	k = a + -5
	l = a + -4
d:
	n = 4
	o = k + n
	h = l + n
	p = *(*int32)(unsafe.Add(b, uint32(h)))
	q = -2139062144
	if (16843008-p|p)&q == q {
		k = o
		l = h
		goto d
	}
	r = o
	i = h
e:
	s = 1
	t = r + s
	y = int32(*(*uint8)(unsafe.Add(b, uint32(i))))
	if y != 0 {
		r = t
		i = i + s
		goto e
	}
	c = t
	goto b
c:
	d = l0 + 1
	if d&3 == 0 {
		a = d
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(b, uint32(d))))
	if v == 0 {
		c = d
		goto b
	}
	e = l0 + 2
	if e&3 == 0 {
		a = e
		goto a
	}
	w = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if w == 0 {
		c = e
		goto b
	}
	j = 3
	f = l0 + j
	if f&j == 0 {
		a = f
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if x == 0 {
		c = f
		goto b
	}
	g = l0 + 4
	if g&3 != 0 {
		c = g
		goto b
	}
	a = g
	goto a
}
