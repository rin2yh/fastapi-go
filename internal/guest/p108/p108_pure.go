//go:build !arm64 && !amd64

package p108

import (
	base "github.com/rin2yh/fastapi-go/internal/guest/base"
	_ "github.com/rin2yh/fastapi-go/internal/guest/p107"
	"math"
	"unsafe"
)

func Fn107(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, h, E, i, d, F, c, n, o, p, q, e, r int32
	var f, s, g, G, H, t, u, I, J, v, K, L, N, O, j, w int32
	var x, k, l, y, P, Q, z, A int32
	_, _, _ = D, E, F
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto e
	}
	D = Fn4136(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	n = b & 3
	o = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	if uint32(b) < uint32(o) {
		w = 0
		goto f
	}
	q = 0
	e = q
	r = q
g:
	f = c + e
	s = 8
	g = p + e
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(f+s))) = H
	t = 12
	u = 4
	I = *(*int32)(unsafe.Add(a, uint32(g+u)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f+t))) = J
	v = 16
	K = *(*int32)(unsafe.Add(a, uint32(g+s)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = L
	N = *(*int32)(unsafe.Add(a, uint32(g+t)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = O
	j = r + u
	if b&2147483644 != j {
		e = e + v
		r = j
		goto g
	}
	if n == 0 {
		goto b
	}
	w = j
f:
	x = w << 2
	k = x + c + 8
	l = p + x
	y = n
h:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	z = 4
	A = y + -1
	if A != 0 {
		k = k + z
		l = l + z
		y = A
		goto h
	}
b:
	return c
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = B
	goto d
e:
	if b != 0 {
		goto i
	}
	h = 0
j:
	if !(uint32(h) < 4294967284) {
		E = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	i = h + 12
	d = Fn4697(m, C, i)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4136(m)
	a = m.M
	c = 0
	goto a
i:
	h = b<<2 + -4
	goto j
k:
	if i == 0 {
		goto l
	}
	base.MemoryFill(m, d, int32(0), i)
l:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	c = d
	goto a
}
func Fn111(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, h, E, i, d, F, c, n, o, p, q, e, r int32
	var f, s, g, G, H, t, u, I, J, v, K, L, N, O, j, w int32
	var x, k, l, y, P, Q, z, A int32
	_, _, _ = D, E, F
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto e
	}
	D = Fn4136(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	n = b & 3
	o = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	if uint32(b) < uint32(o) {
		w = 0
		goto f
	}
	q = 0
	e = q
	r = q
g:
	f = c + e
	s = 8
	g = p + e
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(f+s))) = H
	t = 12
	u = 4
	I = *(*int32)(unsafe.Add(a, uint32(g+u)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f+t))) = J
	v = 16
	K = *(*int32)(unsafe.Add(a, uint32(g+s)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = L
	N = *(*int32)(unsafe.Add(a, uint32(g+t)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = O
	j = r + u
	if b&2147483644 != j {
		e = e + v
		r = j
		goto g
	}
	if n == 0 {
		goto b
	}
	w = j
f:
	x = w << 2
	k = x + c + 8
	l = p + x
	y = n
h:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	z = 4
	A = y + -1
	if A != 0 {
		k = k + z
		l = l + z
		y = A
		goto h
	}
b:
	return c
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = B
	goto d
e:
	if b != 0 {
		goto i
	}
	h = 0
j:
	if !(uint32(h) < 4294967284) {
		E = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	i = h + 12
	d = Fn4697(m, C, i)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4136(m)
	a = m.M
	c = 0
	goto a
i:
	h = b<<2 + -4
	goto j
k:
	if i == 0 {
		goto l
	}
	base.MemoryFill(m, d, int32(0), i)
l:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	c = d
	goto a
}
func Fn114(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var B, b, C, D, h, E, i, d, F, c, n, o, p, q, e, r int32
	var f, s, g, G, H, t, u, I, J, v, K, L, N, O, j, w int32
	var x, k, l, y, P, Q, z, A int32
	_, _, _ = D, E, F
	if l1 != 0 {
		goto c
	}
	b = 0
d:
	C = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if uint32(b) < 1073741825 {
		goto e
	}
	D = Fn4136(m)
	a = m.M
	c = 0
a:
	if c == 0 {
		goto b
	}
	if b < 1 {
		goto b
	}
	n = b & 3
	o = 4
	p = *(*int32)(unsafe.Add(a, uint32(l1+o)))
	if uint32(b) < uint32(o) {
		w = 0
		goto f
	}
	q = 0
	e = q
	r = q
g:
	f = c + e
	s = 8
	g = p + e
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(f+s))) = H
	t = 12
	u = 4
	I = *(*int32)(unsafe.Add(a, uint32(g+u)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(f+t))) = J
	v = 16
	K = *(*int32)(unsafe.Add(a, uint32(g+s)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(f+v))) = L
	N = *(*int32)(unsafe.Add(a, uint32(g+t)))
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(f+20))) = O
	j = r + u
	if b&2147483644 != j {
		e = e + v
		r = j
		goto g
	}
	if n == 0 {
		goto b
	}
	w = j
f:
	x = w << 2
	k = x + c + 8
	l = p + x
	y = n
h:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Q
	z = 4
	A = y + -1
	if A != 0 {
		k = k + z
		l = l + z
		y = A
		goto h
	}
b:
	return c
c:
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = B
	goto d
e:
	if b != 0 {
		goto i
	}
	h = 0
j:
	if !(uint32(h) < 4294967284) {
		E = Fn4136(m)
		a = m.M
		c = 0
		goto a
	}
	i = h + 12
	d = Fn4697(m, C, i)
	a = m.M
	if d != 0 {
		goto k
	}
	F = Fn4136(m)
	a = m.M
	c = 0
	goto a
i:
	h = b<<2 + -4
	goto j
k:
	if i == 0 {
		goto l
	}
	base.MemoryFill(m, d, int32(0), i)
l:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	c = d
	goto a
}
func Fn132(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var d, s, V, W, t, X, u, e, Y, f, h, z, A, v, n, Z int32
	var b, aa, o, ab, p, ac, B, q, ad, w, g, C, D, E, F, x int32
	var G, H, I, y, J, K, ae, i, L, N, c, af, ag, O, P, Q int32
	var R, S, ah, ai, aj, ak, al, j, r, T, U, am, k, l int32
	_, _, _ = W, X, Y
	d = *(*int32)(unsafe.Add(a, uint32(l0+80)))
	if 1 <= d {
		goto g
	}
	U = 0
h:
	am = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	k = Fn4697(m, am, 12)
	a = m.M
	if k == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	*(*int32)(unsafe.Add(a, uint32(k+8))) = U
	*(*int32)(unsafe.Add(a, uint32(k+4))) = l1
i:
	l = k
c:
	return l
g:
	s = l0 + 20
	V = *(*int32)(unsafe.Add(a, uint32(s)))
	if uint32(d) < 1073741825 {
		goto j
	}
	W = Fn4136(m)
	a = m.M
	f = 0
d:
	if f == 0 {
		return 0
	}
	h = 0
	z = l0 + 72
	A = d
	v = f + 8
	n = h
k:
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	b = *(*int32)(unsafe.Add(a, uint32(Z+n+4)))
	if b&3 == 0 {
		g = b
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aa != 0 {
		goto l
	}
	L = b - b
m:
	N = 0
	c = Fn3049(m, b, L, 1, N, N)
	a = m.M
	if c == 0 {
		l = h
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(s)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+8)))
	O = Fn1566(m, ag, c)
	a = m.M
	if O < 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < P {
		goto e
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto e
	}
	Fn2143(m, c)
	a = m.M
e:
	if -1 < O {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		l = h
		goto c
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		l = h
		goto c
	}
	Fn2143(m, c)
	a = m.M
	return 0
j:
	if d != 0 {
		goto o
	}
	t = 0
p:
	if !(uint32(t) < 4294967284) {
		X = Fn4136(m)
		a = m.M
		f = 0
		goto d
	}
	u = t + 12
	e = Fn4697(m, V, u)
	a = m.M
	if e != 0 {
		goto q
	}
	Y = Fn4136(m)
	a = m.M
	f = 0
	goto d
o:
	t = d<<2 + -4
	goto p
q:
	if u == 0 {
		goto r
	}
	base.MemoryFill(m, e, int32(0), u)
r:
	*(*int32)(unsafe.Add(a, uint32(e+4))) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e))) = d
	f = e
	goto d
s:
	U = f
	goto h
b:
	L = i - b
	goto m
a:
	C = g + -5
	D = g + -4
t:
	E = 4
	F = C + E
	x = D + E
	G = *(*int32)(unsafe.Add(a, uint32(x)))
	H = -2139062144
	if (16843008-G|G)&H == H {
		C = F
		D = x
		goto t
	}
	I = F
	y = x
u:
	J = 1
	K = I + J
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if ae != 0 {
		I = K
		y = y + J
		goto u
	}
	i = K
	goto b
l:
	o = b + 1
	if o&3 == 0 {
		g = o
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if ab == 0 {
		i = o
		goto b
	}
	p = b + 2
	if p&3 == 0 {
		g = p
		goto a
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ac == 0 {
		i = p
		goto b
	}
	B = 3
	q = b + B
	if q&B == 0 {
		g = q
		goto a
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ad == 0 {
		i = q
		goto b
	}
	w = b + 4
	if w&3 != 0 {
		i = w
		goto b
	}
	g = w
	goto a
n:
	ah = *(*int32)(unsafe.Add(a, uint32(z)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+n)))
	aj = *(*int32)(unsafe.Add(a, uint32(s)))
	if c != 0 {
		goto v
	}
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, al, 16917324)
	a = m.M
	r = ak
f:
	if r == 0 {
		l = h
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = r
	T = A + -1
	if T != 0 {
		A = T
		v = v + 4
		n = n + 8
		goto k
	}
	goto s
v:
	j = Fn4697(m, aj, 12)
	a = m.M
	if j == 0 {
		r = 0
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = 1
	*(*int32)(unsafe.Add(a, uint32(j+8))) = c
	*(*int32)(unsafe.Add(a, uint32(j+4))) = ai
	r = j
	goto f
}
func Fn271(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, b, d, j, k, E, l, n, o, p, F, G, q, e, r int32
	var s, t, H, I, J, f, K, u, L, v, w, x, g, N, y, O int32
	var z, P, A, Q, B, R, C, c, D, S int32
	h = l0 + 88
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = i + 1
	if i == 4000 {
		goto d
	}
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if b != 0 {
		goto f
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	G = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if G != 0 {
		goto a
	}
	q = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(q)))
	r = Fn276(m, l0)
	a = m.M
	if r == 0 {
		goto c
	}
	s = 12
	t = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	H = *(*int32)(unsafe.Add(a, uint32(l0+s)))
	if t != H {
		f = t
		goto g
	}
	I = Fn63(m, l0)
	a = m.M
	if I < 0 {
		goto h
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	f = J
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(K+f<<2)))
	L = *(*int32)(unsafe.Add(a, uint32(u)))
	if L != s {
		v = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = f + 1
	v = u
i:
	w = v
j:
	if w == 0 {
		goto c
	}
	x = Fn277(m, l0)
	a = m.M
	if x == 0 {
		goto c
	}
	g = Fn120(m, l0, r, x)
	a = m.M
	if g == 0 {
		goto k
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if N == 0 {
		c = g
		goto b
	}
k:
	y = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	z = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if z == y {
		A = y
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(z+4)))
	A = P
l:
	if A == 0 {
		c = g
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
a:
	c = 0
b:
	D = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = S + -1
	return c
d:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	F = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, F, 16916446)
	a = m.M
	goto e
f:
	d = m.G0
	j = *(*int32)(unsafe.Add(a, uint32(b+788)))
	k = 8192
	if uint32(j+k) < uint32(d) {
		p = 0
		goto m
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+792)))
	if E != 0 {
		n = 1
		o = j
		goto n
	}
	Fn3721(m, b)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(b+788)))
	n = base.B2i32(uint32(d) <= uint32(l+k))
	o = l
n:
	p = n & base.B2i32(uint32(o+-16384) <= uint32(d))
m:
	m.G0 = d
	if p == 0 {
		goto e
	}
	goto d
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = e
	Q = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if Q != 0 {
		goto a
	}
	B = Fn276(m, l0)
	a = m.M
	if B != 0 {
		c = B
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	R = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if R != 0 {
		goto a
	}
	C = Fn277(m, l0)
	a = m.M
	if C != 0 {
		c = C
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = e
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	w = 0
	goto j
}
func Fn335(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, t, d, h, u, v, ab, w, x, y, z, ac, ad, A, B, C int32
	var D, ae, af, e, ag, i, ah, ai, aj, ak, E, al, am, F, j, an int32
	var k, G, ao, ap, aq, l, ar, as, b, H, at, I, J, au, av, aw int32
	var n, ax, K, ay, L, N, az, O, aA, P, aB, Q, aC, R, S, aD int32
	var aE, f, aF, o, aG, aH, aI, aJ, T, aK, aL, U, p, aM, q, V int32
	var aN, aO, aP, r, aQ, aR, c, W, aS, aT, aU, X, aV, Y, aW, Z int32
	var g, aa, aX int32
	s = l0 + 88
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = t + 1
	if t == 4000 {
		goto e
	}
	d = *(*int32)(unsafe.Add(a, _consts[2]))
	if d != 0 {
		goto k
	}
	Fn4733(m, 16797950, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ad = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ad != 0 {
		goto c
	}
	A = l0 + 8
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	C = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D + 1
	if D == 4000 {
		goto l
	}
	ae = Fn4804(m)
	a = m.M
	af = Fn3720(m, ae, 1)
	a = m.M
	if af == 0 {
		goto m
	}
l:
	Fn94(m, l0)
	a = m.M
m:
	e = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ag != 0 {
		b = e
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	ah = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if i != ah {
		goto g
	}
	ai = Fn63(m, l0)
	a = m.M
	if -1 < ai {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = e
a:
	H = l0 + 88
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = at + -1
	if b == 0 {
		goto h
	}
	I = 12
	J = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	au = *(*int32)(unsafe.Add(a, uint32(l0+I)))
	if J != au {
		n = J
		goto o
	}
	av = Fn63(m, l0)
	a = m.M
	if av < 0 {
		goto p
	}
	aw = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = aw
o:
	ax = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = *(*int32)(unsafe.Add(a, uint32(ax+n<<2)))
	ay = *(*int32)(unsafe.Add(a, uint32(K)))
	if ay != I {
		L = 0
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = n + 1
	L = K
q:
	N = L
r:
	if N == 0 {
		goto h
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if az == 0 {
		g = b
		goto d
	}
	O = 0
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	P = *(*int32)(unsafe.Add(a, uint32(aA+88)))
	if P == O {
		Q = O
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(P+4)))
	Q = aB
s:
	if Q == 0 {
		g = b
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
c:
	g = 0
d:
	aa = l0 + 88
	aX = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = aX + -1
	return g
e:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	ac = *(*int32)(unsafe.Add(a, _consts[1]))
	Fn4115(m, ac, 16916446)
	a = m.M
	goto f
k:
	h = m.G0
	u = *(*int32)(unsafe.Add(a, uint32(d+788)))
	v = 8192
	if uint32(u+v) < uint32(h) {
		z = 0
		goto t
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d+792)))
	if ab != 0 {
		x = 1
		y = u
		goto u
	}
	Fn3721(m, d)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d+788)))
	x = base.B2i32(uint32(h) <= uint32(w+v))
	y = w
u:
	z = x & base.B2i32(uint32(y+-16384) <= uint32(h))
t:
	m.G0 = h
	if z == 0 {
		goto f
	}
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	aC = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aC != 0 {
		goto c
	}
	R = l0 + 88
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R))) = S + 1
	if S == 4000 {
		goto v
	}
	aD = Fn4804(m)
	a = m.M
	aE = Fn3720(m, aD, 1)
	a = m.M
	if aE == 0 {
		goto w
	}
v:
	Fn94(m, l0)
	a = m.M
w:
	f = 0
	aF = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aF != 0 {
		c = f
		goto b
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if o != aG {
		goto i
	}
	aH = Fn63(m, l0)
	a = m.M
	if -1 < aH {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = f
b:
	W = l0 + 88
	aS = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = aS + -1
	if c == 0 {
		goto j
	}
	aT = Fn67(m, 1, 6, l0, 11)
	a = m.M
	if aT == 0 {
		goto j
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aU == 0 {
		g = c
		goto d
	}
	X = 0
	aV = *(*int32)(unsafe.Add(a, _consts[2]))
	Y = *(*int32)(unsafe.Add(a, uint32(aV+88)))
	if Y == X {
		Z = X
		goto y
	}
	aW = *(*int32)(unsafe.Add(a, uint32(Y+4)))
	Z = aW
y:
	if Z == 0 {
		g = c
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	goto c
g:
	ak = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	E = *(*int32)(unsafe.Add(a, uint32(ak+i<<2)))
	al = *(*int32)(unsafe.Add(a, uint32(E+16)))
	am = *(*int32)(unsafe.Add(a, uint32(E+12)))
	F = Fn73(m, l0)
	a = m.M
	if F == 0 {
		goto z
	}
	j = Fn75(m, l0)
	a = m.M
	if j == 0 {
		b = e
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(F+4)))
	k = 0
	G = 20
	ao = *(*int32)(unsafe.Add(a, uint32(j+G)))
	ap = *(*int32)(unsafe.Add(a, uint32(j+24)))
	aq = *(*int32)(unsafe.Add(a, uint32(l0+G)))
	l = Fn3516(m, an, k, k, am, al, ao, ap, aq)
	a = m.M
	if l == k {
		goto A
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if ar == 0 {
		b = l
		goto a
	}
A:
	as = Fn4116(m)
	a = m.M
	if as == 0 {
		b = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	b = 0
	goto a
n:
	aj = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aj != 0 {
		b = e
		goto a
	}
	goto g
z:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = i
	b = e
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	N = 0
	goto r
j:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = B
	goto c
i:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	T = *(*int32)(unsafe.Add(a, uint32(aJ+o<<2)))
	aK = *(*int32)(unsafe.Add(a, uint32(T+16)))
	aL = *(*int32)(unsafe.Add(a, uint32(T+12)))
	U = Fn73(m, l0)
	a = m.M
	if U == 0 {
		goto B
	}
	p = Fn75(m, l0)
	a = m.M
	if p == 0 {
		c = f
		goto b
	}
	aM = *(*int32)(unsafe.Add(a, uint32(U+4)))
	q = 0
	V = 20
	aN = *(*int32)(unsafe.Add(a, uint32(p+V)))
	aO = *(*int32)(unsafe.Add(a, uint32(p+24)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0+V)))
	r = Fn3516(m, aM, q, q, aL, aK, aN, aO, aP)
	a = m.M
	if r == q {
		goto C
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aQ == 0 {
		c = r
		goto b
	}
C:
	aR = Fn4116(m)
	a = m.M
	if aR == 0 {
		c = r
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0+60))) = 1
	c = 0
	goto b
x:
	aI = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	if aI != 0 {
		c = f
		goto b
	}
	goto i
B:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = o
	c = f
	goto b
}
func Fn490(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var G, c, H, I, d, l, J, K, b, e, L, N, O, i, n, o int32
	var P, Q, p, q, g, R, S, r, s, j, t, T, u, U, v, V int32
	var w, W, x, h, y, z, X, A, k, B, C, D, E, F, f int32
	_ = S
	G = m.G0
	c = G - 16
	m.G0 = c
	H = *(*int32)(unsafe.Add(a, uint32(l0+2752)))
	if H != 0 {
		goto f
	}
	f = 0
a:
	m.G0 = c + 16
	return f
f:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	I = m.G0
	d = I - 48
	m.G0 = d
	l = d + 12
	Fn2993(m, l)
	a = m.M
	J = Fn3064(m, l, l2, l3)
	a = m.M
	if -1 < J {
		goto g
	}
	Fn2997(m, d+12)
	a = m.M
	b = 0
h:
	m.G0 = d + 48
	if b == 0 {
		goto b
	}
	e = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0+2284)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+464)))
	O = *(*int32)(unsafe.Add(a, uint32(l0+2288)))
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	if i == e {
		goto i
	}
	n = i + 8
	o = *(*int32)(unsafe.Add(a, uint32(n)))
	if o != 0 {
		goto j
	}
i:
	P = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, P, 16867002)
	a = m.M
	j = -1
d:
	if -1 < j {
		goto k
	}
	t = 0
	T = *(*int32)(unsafe.Add(a, _consts[2]))
	u = *(*int32)(unsafe.Add(a, uint32(T+88)))
	if u == t {
		v = t
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(u+4)))
	v = U
l:
	V = Fn4117(m, v, l1)
	a = m.M
	if V == 0 {
		goto m
	}
	w = 0
	W = *(*int32)(unsafe.Add(a, _consts[2]))
	x = W + 88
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
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	X = m.G0
	A = 16
	k = X - A
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	B = -1
	Fn484(m, l0, 16972230, B, B, c)
	a = m.M
	m.G0 = k + A
m:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto b
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = 17
	f = -1
	goto a
k:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < E {
		f = e
		goto a
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = F
	if F != 0 {
		f = e
		goto a
	}
	Fn2143(m, b)
	a = m.M
	f = e
	goto a
g:
	K = Fn3010(m, d+12)
	a = m.M
	b = K
	goto h
j:
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	Fn4605(m, o+5576)
	a = m.M
	if l1 != 0 {
		goto n
	}
	p = Q
o:
	q = 0
	g = Fn3419(m, i, p, b, L, N, O, e, q, q)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	S = Fn4608(m, R+5576)
	a = m.M
	if g != 0 {
		goto p
	}
	j = -1
	goto d
n:
	p = l1
	goto o
p:
	r = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < r {
		goto e
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = s
	if s != 0 {
		goto e
	}
	Fn2143(m, g)
	a = m.M
e:
	j = 0
	goto d
}
func Fn564(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, o, f, g, p, q, r, c, h, i, d, j, k, s, l int32
	var t, u, v, w, x, y, z, e int32
	_, _ = w, z
	n = m.G0
	b = n - 32
	m.G0 = b
	if l0 != 0 {
		goto c
	}
	o = 0
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	g = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g == o {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if p != 0 {
		e = -1
		goto b
	}
d:
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	c = Fn3051(m, 16921545)
	a = m.M
	if c == q {
		goto a
	}
	Fn4106(m, f, r, c)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto a
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	e = -1
b:
	m.G0 = b + 32
	return e
c:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	j = *(*int32)(unsafe.Add(a, uint32(d+52)))
	if j == 0 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	if k != 0 {
		s = m.T0[k].(func(*base.Module, int32) int32)(m, l0)
		a = m.M
		e = s
		goto b
	}
e:
	l = *(*int32)(unsafe.Add(a, uint32(d+56)))
	if l == 0 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	if t != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(d+12)))
		*(*int32)(unsafe.Add(a, uint32(b)+16)) = u
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		w = Fn4102(m, v, 16936558, b+16)
		a = m.M
		goto a
	}
f:
	x = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	y = *(*int32)(unsafe.Add(a, _consts[5]))
	z = Fn4102(m, y, 17040639, b)
	a = m.M
	goto a
}
func Fn568(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, g, o, p, q, G, r, H, f, s, t, u, i, I, j, c int32
	var d, h, v, k, w, l, x, y, z, A, B, C, b, J, n, D int32
	var E, K, L, N, O, e int32
	_ = O
	F = m.G0
	g = F - 16
	m.G0 = g
	if l0 != 0 {
		goto g
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[2]))
	q = *(*int32)(unsafe.Add(a, uint32(p+88)))
	if q == o {
		goto h
	}
	G = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if G != 0 {
		e = o
		goto a
	}
h:
	r = 0
	H = *(*int32)(unsafe.Add(a, _consts[6]))
	f = Fn3051(m, 16921545)
	a = m.M
	if f == r {
		goto c
	}
	Fn4106(m, p, H, f)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	if t != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	e = r
a:
	m.G0 = g + 16
	return e
g:
	u = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(u+56)))
	if i == 0 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if I == 0 {
		goto d
	}
	j = 0
	c = Fn1669(m, l1)
	a = m.M
	if c == j {
		b = j
		goto b
	}
	d = Fn1669(m, l2)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if d != 0 {
		goto i
	}
	if 1073741823 < h {
		b = j
		goto b
	}
	v = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	k = 0
	if v == k {
		B = c
		C = k
		goto e
	}
	b = k
b:
	if b != 0 {
		goto j
	}
	e = 0
	goto a
d:
	K = *(*int32)(unsafe.Add(a, uint32(u+12)))
	*(*int32)(unsafe.Add(a, uint32(g))) = K
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[5]))
	O = Fn4102(m, N, 16929619, g)
	a = m.M
	e = L
	goto a
j:
	J = *(*int32)(unsafe.Add(a, uint32(i+4)))
	n = m.T0[J].(func(*base.Module, int32, int32) int32)(m, l0, b)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < D {
		e = n
		goto a
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	if E != 0 {
		e = n
		goto a
	}
	Fn2143(m, b)
	a = m.M
	e = n
	goto a
e:
	Fn2143(m, B)
	a = m.M
	b = C
	goto b
i:
	if 1073741823 < h {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
k:
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = w + 1
l:
	l = Fn2523(m, c, d, 20199788)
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
	Fn2143(m, c)
	a = m.M
f:
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < z {
		b = l
		goto b
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	if A != 0 {
		b = l
		goto b
	}
	B = d
	C = l
	goto e
}
func Fn595(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, b, f, g, h, o, p, q, r, c, s, i, j, e, t, u int32
	var k, l, d int32
	_, _ = r, u
	n = m.G0
	b = n - 32
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = *(*int32)(unsafe.Add(a, uint32(f+40)))
	if g == 0 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if h != 0 {
		goto d
	}
c:
	o = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*int32)(unsafe.Add(a, uint32(b))) = o
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn4102(m, q, 16928734, b)
	a = m.M
	d = p
a:
	m.G0 = b + 32
	return d
d:
	c = m.T0[h].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	if c == 0 {
		d = 0
		goto a
	}
	s = *(*int32)(unsafe.Add(a, uint32(c+4)))
	i = *(*int32)(unsafe.Add(a, uint32(s+40)))
	if i == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if j == 0 {
		goto b
	}
	if j != 50 {
		d = c
		goto a
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c
	e = 0
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = Fn4102(m, t, 16975684, b+16)
	a = m.M
	k = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < k {
		d = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = l
	if l != 0 {
		d = e
		goto a
	}
	Fn2143(m, c)
	a = m.M
	d = e
	goto a
}
func Fn618(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var u, v, e, j, k, b, c, l, d, w, x, n, y, z, o, A int32
	var B, f, C, D, g, p, q, h, r, i, E, F, s, t int32
	if l2 < 1 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(u)+uint32(_consts[7]))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(v)
	e = l2 + -1
	if e == 0 {
		goto a
	}
	j = 3
	k = e & j
	if uint32(l2+-2) < uint32(j) {
		p = 0
		goto b
	}
	b = 0
c:
	c = l0 + b
	l = 1
	d = l1 + b
	w = int32(*(*uint8)(unsafe.Add(a, uint32(d+l))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(c+l))) = uint8(x)
	n = 2
	y = int32(*(*uint8)(unsafe.Add(a, uint32(d+n))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(y)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(c+n))) = uint8(z)
	o = 3
	A = int32(*(*uint8)(unsafe.Add(a, uint32(d+o))))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(A)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(c+o))) = uint8(B)
	f = 4
	C = int32(*(*uint8)(unsafe.Add(a, uint32(d+f))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(C)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(c+f))) = uint8(D)
	g = b + f
	if e&-4 != g {
		b = g
		goto c
	}
	if k == 0 {
		goto a
	}
	p = g
b:
	q = p + 1
	h = l0 + q
	r = k
	i = l1 + q
d:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(E)+uint32(_consts[8]))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(F)
	s = 1
	t = r + -1
	if t != 0 {
		h = h + s
		r = t
		i = i + s
		goto d
	}
a:
	return
}
func Fn756(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var O, b, c, i, j, P, p, g, q, Q, t, u, k, v, w, e int32
	var x, y, l, z, A, B, C, D, R, r, h, s, S, E, F, n int32
	var G, H, f, I, J, o, K, L, N, d int32
	O = m.G0
	b = O - 32
	m.G0 = b
	c = Fn755(m, l0, l1, l2, b+28, b+24)
	a = m.M
	if c == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != -1 {
		goto h
	}
	d = c
a:
	m.G0 = b + 32
	return d
f:
	d = 0
	goto a
h:
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if i < 256 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	P = m.G0
	p = P - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	g = Fn3063(m, 17054208, b)
	a = m.M
	if g != 0 {
		goto j
	}
	l = -1
b:
	m.G0 = p + 16
	if l <= -1 {
		goto k
	}
	d = c
	goto a
g:
	Fn2143(m, c)
	a = m.M
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	C = 16
	D = b + C
	R = m.G0
	r = R - C
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	h = Fn3063(m, 17054297, D)
	a = m.M
	if h != 0 {
		goto l
	}
	o = -1
c:
	m.G0 = r + 16
	if o <= -1 {
		goto m
	}
	d = c
	goto a
k:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		d = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto g
	}
	d = z
	goto a
j:
	q = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 0 {
		goto n
	}
	t = Q
o:
	u = 0
	k = Fn3415(m, g, t, 1, u, u)
	a = m.M
	if k != 0 {
		goto p
	}
	e = -1
d:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		l = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		l = e
		goto b
	}
	Fn2143(m, g)
	a = m.M
	l = e
	goto b
p:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = q
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		e = q
		goto d
	}
	Fn2143(m, k)
	a = m.M
	e = q
	goto d
n:
	t = j
	goto o
m:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = K
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		d = K
		goto a
	}
	goto g
l:
	s = 0
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 0 {
		goto q
	}
	E = S
r:
	F = 0
	n = Fn3415(m, h, E, 1, F, F)
	a = m.M
	if n != 0 {
		goto s
	}
	f = -1
e:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		o = f
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		o = f
		goto c
	}
	Fn2143(m, h)
	a = m.M
	o = f
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = s
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		f = s
		goto e
	}
	Fn2143(m, n)
	a = m.M
	f = s
	goto e
q:
	E = j
	goto r
}
func Fn868(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, c, e, l, A, n, B, f, o, p, b, C, D, q, E int32
	var F, j, G, H, k, r, h, s, t, g, u, v, I, i, w, x int32
	var d int32
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if l0 == y {
		goto f
	}
	if l1 != 0 {
		goto g
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if l == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if A == 0 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
g:
	b = Fn2165(m, l0, l1)
	a = m.M
	if b != 0 {
		goto h
	}
	d = 0
	goto a
e:
	n = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	f = Fn3051(m, 16921545)
	a = m.M
	if f == n {
		goto b
	}
	Fn4106(m, e, B, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
b:
	d = n
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	if b != 0 {
		goto i
	}
	q = 0
j:
	if q != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	j = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = m.G0
	k = H - 16
	m.G0 = k
	r = e + 88
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	if h == j {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	g = Fn3063(m, 16928891, c)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4106(m, e, G, g)
	a = m.M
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
	m.G0 = k + 16
	i = j
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		d = i
		goto a
	}
	Fn2143(m, b)
	a = m.M
	d = i
	goto a
k:
	I = Fn867(m, e, b, l2, l3)
	a = m.M
	i = I
	goto l
i:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+64)))
	q = base.B2i32(D != 0)
	goto j
}
func Fn869(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var y, z, c, e, l, A, n, B, f, o, p, b, C, D, q, E int32
	var F, j, G, H, k, r, h, s, t, g, u, v, I, i, w, x int32
	var d int32
	y = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	if l0 == y {
		goto f
	}
	if l1 != 0 {
		goto g
	}
f:
	l = *(*int32)(unsafe.Add(a, uint32(e+88)))
	if l == 0 {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(l+4)))
	if A == 0 {
		goto e
	}
	d = 0
a:
	m.G0 = c + 16
	return d
g:
	b = Fn2166(m, l0, l1)
	a = m.M
	if b != 0 {
		goto h
	}
	d = 0
	goto a
e:
	n = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	f = Fn3051(m, 16921545)
	a = m.M
	if f == n {
		goto b
	}
	Fn4106(m, e, B, f)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		goto b
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	if p != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
b:
	d = n
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l3
	if b != 0 {
		goto i
	}
	q = 0
j:
	if q != 0 {
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	F = *(*int32)(unsafe.Add(a, uint32(E+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	j = 0
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	H = m.G0
	k = H - 16
	m.G0 = k
	r = e + 88
	h = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = c
	if h == j {
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < s {
		goto c
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = t
	if t != 0 {
		goto c
	}
	Fn2143(m, h)
	a = m.M
c:
	g = Fn3063(m, 16928891, c)
	a = m.M
	if g == 0 {
		goto d
	}
	Fn4106(m, e, G, g)
	a = m.M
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
	m.G0 = k + 16
	i = j
l:
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		d = i
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = x
	if x != 0 {
		d = i
		goto a
	}
	Fn2143(m, b)
	a = m.M
	d = i
	goto a
k:
	I = Fn867(m, e, b, l2, l3)
	a = m.M
	i = I
	goto l
i:
	C = *(*int32)(unsafe.Add(a, uint32(b+4)))
	D = *(*int32)(unsafe.Add(a, uint32(C+64)))
	q = base.B2i32(D != 0)
	goto j
}
func Fn893(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var n, W, b, X, h, v, Y, Z, aa, ab, ac, i, o, ad, p, w int32
	var ae, af, ag, ah, f, ai, j, x, y, d, e, aj, ak, z, al, am int32
	var an, ao, ap, aq, A, B, q, C, D, E, r, s, ar, as, F, G int32
	var g, k, H, I, t, J, K, at, au, L, N, c, O, av, P, Q int32
	var R, S, T, u, U, aw, V, ax, l int32
	_ = ac
	n = 0
	W = m.G0
	b = W - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = n
	if l2 == n {
		goto f
	}
	X = m.G0
	h = X - 16
	m.G0 = h
	v = 1
	if l2 == 0 {
		i = v
		goto b
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if Y == 20191392 {
		goto g
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	i = 0
b:
	m.G0 = h + 16
	if i == 0 {
		l = n
		goto c
	}
f:
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	o = 0
	ad = m.G0
	p = ad - 16
	m.G0 = p
	w = 4
	ae = *(*int32)(unsafe.Add(a, uint32(l1+w)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&w != 0 {
		goto h
	}
	ag = 0
	ah = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ah, 16925457)
	a = m.M
	g = ag
a:
	m.G0 = p + 16
	if g == 0 {
		l = o
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+12))
	H = 20156808
	I = 0
	t = *(*int32)(unsafe.Add(a, _consts[10]))
	J = *(*int32)(unsafe.Add(a, _consts[11]))
	if t&4 == I {
		N = J
		goto i
	}
	K = *(*int32)(unsafe.Add(a, _consts[12]))
	at = *(*int32)(unsafe.Add(a, uint32(K+16)))
	au = *(*int32)(unsafe.Add(a, uint32(K+12)))
	L = at + au
	N = J + L<<2 + (L+3)&-4 + 4
i:
	c = Fn4220(m, N, (int32(uint32(t)>>14)&1+base.B2i32(t&24 != I))<<3)
	a = m.M
	if c == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c+4))) = H
	O = *(*int32)(unsafe.Add(a, _consts[13]))
	if 1073741823 < O {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[13])) = O + 1
j:
	Fn2196(m, c)
	a = m.M
	av = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if av&4 == 0 {
		goto d
	}
	Fn1892(m, c, H)
	a = m.M
d:
	if c == 0 {
		l = o
		goto c
	}
	if k == 0 {
		goto e
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < P {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = P + 1
e:
	Q = *(*int32)(unsafe.Add(a, _consts[14]))
	R = *(*int32)(unsafe.Add(a, uint32(Q+3836)))
	S = R + 4
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	u = c + -8
	*(*int32)(unsafe.Add(a, uint32(T))) = u
	U = c + -4
	aw = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = T | aw&3
	*(*int32)(unsafe.Add(a, uint32(c+8))) = k
	V = Q + 3824
	ax = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ax + 1
	*(*int32)(unsafe.Add(a, uint32(u))) = R
	*(*int32)(unsafe.Add(a, uint32(S))) = u
	l = c
c:
	m.G0 = b + 16
	return l
g:
	Z = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if Z == 0 {
		i = v
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 16894129
	aa = 0
	ab = *(*int32)(unsafe.Add(a, _consts[5]))
	ac = Fn4102(m, ab, 16806929, h)
	a = m.M
	i = aa
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ai = Fn4244(m, 16894129, f, o, 1)
	a = m.M
	if ai == 0 {
		g = 0
		goto a
	}
	j = 1
	if f < j {
		g = j
		goto a
	}
	x = f & 3
	if uint32(f) < 4 {
		C = 0
		D = b
		goto k
	}
	y = 0
	d = l1 + 28
	e = b
l:
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	ak = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	z = 4
	al = *(*int32)(unsafe.Add(a, uint32(e+z)))
	am = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	an = *(*int32)(unsafe.Add(a, uint32(e+8)))
	ao = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	A = 16
	B = e + A
	q = y + z
	if f&2147483644 != q {
		y = q
		d = d + A
		e = B
		goto l
	}
	if x == 0 {
		g = j
		goto a
	}
	C = q
	D = B
k:
	E = x
	r = C<<2 + l1 + 16
	s = D
m:
	ar = *(*int32)(unsafe.Add(a, uint32(s)))
	as = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	F = 4
	G = E + -1
	if G != 0 {
		E = G
		r = r + F
		s = s + F
		goto m
	}
	g = j
	goto a
}
func Fn998(m *base.Module, l0 int32) {
	a := m.M
	var g, h, e, C, i, j, k, l, D, E, n, F, G, b, o, p int32
	var c, q, r, d, s, t, H, u, v, f, w, I, x, J, y, K int32
	var L, z, N, O, A, B int32
	g = 0
	h = -4
	e = l0 + h
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	i = C & h
	j = l0 + -8
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i))) = k
	l = k + 4
	D = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = D&3 | i
	*(*int32)(unsafe.Add(a, uint32(j))) = g
	E = *(*int32)(unsafe.Add(a, _consts[14]))
	n = E + 3824
	F = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = F + -1
	G = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = G & 1
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == g {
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
	c = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if d == 0 {
	} else {
		s = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < s {
		} else {
			t = s + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = t
			if t != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = *(*int32)(unsafe.Add(a, uint32(H+84)))
	v = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(v)))
	if f == 0 {
	} else {
		w = -4
		I = *(*int32)(unsafe.Add(a, uint32(l0+w)))
		x = I & w
		*(*int32)(unsafe.Add(a, uint32(x))) = f
		J = 0
		*(*int32)(unsafe.Add(a, uint32(v))) = J
		y = f + 4
		K = *(*int32)(unsafe.Add(a, uint32(y)))
		*(*int32)(unsafe.Add(a, uint32(y))) = K&3 | x
		L = *(*int32)(unsafe.Add(a, _consts[14]))
		z = L + 3824
		N = *(*int32)(unsafe.Add(a, uint32(z)))
		*(*int32)(unsafe.Add(a, uint32(z))) = N + -1
	}
	O = *(*int32)(unsafe.Add(a, _consts[14]))
	A = O + 3752
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	if B < 1 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(A))) = B + -1
	}
	Fn2374(m, l0+(u<<17>>31-base.B2i32(u&24 != 0))<<3)
	a = m.M
	return
}
func Fn1017(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var k, O, f, g, n, P, c, t, h, Q, R, u, o, v, w, x int32
	var y, S, z, T, p, U, V, A, W, B, X, Y, Z, aa, q, ab int32
	var C, i, ac, ad, D, r, E, d, j, s, ae, af, F, G, H, I int32
	var ag, b, ah, l, ai, aj, ak, al, am, J, an, K, ao, ap, L, aq int32
	var ar, N, as, at, e int32
	_, _, _, _, _, _ = R, aa, ad, af, am, aq
	k = 0
	O = m.G0
	f = O - 16
	m.G0 = f
	g = *(*int32)(unsafe.Add(a, _consts[2]))
	n = l2 & 2147483647
	P = m.G0
	c = P - 48
	m.G0 = c
	if n != 0 {
		goto e
	}
	t = -1
	h = Fn2156(m, l0)
	a = m.M
	if h == 0 {
		d = t
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h
	Q = *(*int32)(unsafe.Add(a, _consts[5]))
	R = Fn4102(m, Q, 16791827, c)
	a = m.M
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		d = t
		goto a
	}
	o = -1
	v = u + o
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		d = o
		goto a
	}
	Fn2143(m, h)
	a = m.M
	d = o
a:
	m.G0 = c + 48
	if d != 0 {
		e = k
		goto b
	}
	if n == 1 {
		goto f
	}
	j = Fn2156(m, l0)
	a = m.M
	if j == 0 {
		e = k
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = n + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = j
	s = 0
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	af = Fn4102(m, ae, 17030953, f)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		e = s
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		e = s
		goto b
	}
	Fn2143(m, j)
	a = m.M
	e = s
b:
	m.G0 = f + 16
	return e
e:
	w = *(*int32)(unsafe.Add(a, uint32(l1)))
	x = *(*int32)(unsafe.Add(a, uint32(w+4)))
	y = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if x == y {
		goto c
	}
	S = Fn2626(m, x, y)
	a = m.M
	if S != 0 {
		goto c
	}
	z = 0
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	p = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if p == z {
		A = z
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(p+4)))
	V = *(*int32)(unsafe.Add(a, uint32(U+84)))
	A = V << 3 >> 31 & p
g:
	W = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	B = 12
	X = *(*int32)(unsafe.Add(a, uint32(W+B)))
	Y = *(*int32)(unsafe.Add(a, uint32(w+4)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+B)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 16998186
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = A
	aa = Fn4102(m, T, 16801503, c+32)
	a = m.M
	d = -1
	goto a
c:
	q = 0
	if l3 == q {
		d = q
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	if ab == 0 {
		d = q
		goto a
	}
	C = -1
	i = Fn2156(m, l0)
	a = m.M
	if i == 0 {
		d = C
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	ad = Fn4102(m, ac, 16806899, c+16)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < D {
		d = C
		goto a
	}
	r = -1
	E = D + r
	*(*int32)(unsafe.Add(a, uint32(i))) = E
	if E != 0 {
		d = r
		goto a
	}
	Fn2143(m, i)
	a = m.M
	d = r
	goto a
f:
	H = *(*int32)(unsafe.Add(a, uint32(g+788)))
	if uint32(H) <= uint32(f) {
		goto d
	}
	if uint32(f) < uint32(H+-16384) {
		goto d
	}
	I = 16799795
	ag = m.G0
	b = ag - 112
	m.G0 = b
	ah = *(*int32)(unsafe.Add(a, uint32(g+792)))
	if uint32(b) < uint32(ah) {
		goto h
	}
	l = g + 44
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if ai != 0 {
		K = 0
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	aj = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = I
	ak = base.I32_div_s(aj-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = ak
	al = *(*int32)(unsafe.Add(a, _consts[15]))
	am = Fn4107(m, g, al, 16858369, b+16)
	a = m.M
	J = -1
	an = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = an + J
	K = J
i:
	m.G0 = b + 112
	if K != 0 {
		e = k
		goto b
	}
d:
	ar = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	N = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if N == 0 {
		e = k
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.T0[N].(func(*base.Module, int32, int32) int32)(m, as, 0)
	a = m.M
	e = at
	goto b
h:
	ao = *(*int32)(unsafe.Add(a, uint32(g+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = I
	ap = base.I32_div_s(ao-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = ap
	L = b + 32
	aq = Fn12656(m, L, 80, 16858325, b)
	a = m.M
	Fn4733(m, 16894494, L)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1027(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, z, c, A, i, B, e, j, C, D, E, F, G, k, l, f int32
	var n, o, H, I, p, q, b, r, J, s, t, u, v, w, g, x int32
	var K, y, L, h int32
	_ = G
	d = 0
	z = m.G0
	c = z - 16
	m.G0 = c
	if l0 == d {
		e = d
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	i = *(*int32)(unsafe.Add(a, uint32(A+56)))
	if i == 0 {
		e = d
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(i+4)))
	e = base.B2i32(B != 0)
a:
	j = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 0 {
		goto d
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(j+87))))
	if C&6 == 0 {
		goto e
	}
d:
	D = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = D
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[5]))
	G = Fn4102(m, F, 16859001, c)
	a = m.M
	h = E
b:
	m.G0 = c + 16
	return h
e:
	k = 20161888
	l = 0
	f = *(*int32)(unsafe.Add(a, _consts[16]))
	n = *(*int32)(unsafe.Add(a, _consts[17]))
	if f&4 == l {
		q = n
		goto f
	}
	o = *(*int32)(unsafe.Add(a, _consts[18]))
	H = *(*int32)(unsafe.Add(a, uint32(o+16)))
	I = *(*int32)(unsafe.Add(a, uint32(o+12)))
	p = H + I
	q = n + p<<2 + (p+3)&-4 + 4
f:
	b = Fn4220(m, q, (int32(uint32(f)>>14)&1+base.B2i32(f&24 != l))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = k
	r = *(*int32)(unsafe.Add(a, _consts[19]))
	if 1073741823 < r {
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[19])) = r + 1
g:
	Fn2196(m, b)
	a = m.M
	J = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	if J&4 == 0 {
		goto c
	}
	Fn1892(m, b, k)
	a = m.M
c:
	if b == 0 {
		h = 0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = s + 1
h:
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = *(*int32)(unsafe.Add(a, uint32(t+3836)))
	v = u + 4
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	g = b + -8
	*(*int32)(unsafe.Add(a, uint32(w))) = g
	x = b + -4
	K = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = w | K&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = l0
	y = t + 3824
	L = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = L + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	*(*int32)(unsafe.Add(a, uint32(v))) = g
	h = b
	goto b
}
func Fn1099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, g, c, h, d, i, j, k, e, f, l, n, q, b int32
	if l1 != 0 {
		goto b
	}
	o = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, o, 16950903)
	a = m.M
c:
	b = -1
a:
	return b
b:
	p = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if p != 20430332 {
		goto d
	}
	g = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < h {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = h + 1
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = l1
	d = 0
	if c == d {
		b = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		b = d
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j != 0 {
		b = d
		goto a
	}
	Fn2143(m, c)
	a = m.M
	return 0
d:
	if l1 != 20199788 {
		goto f
	}
	k = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(k)))
	if e != 0 {
		goto g
	}
	return 0
f:
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, q, 16920573)
	a = m.M
	goto c
g:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = f
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < l {
		b = f
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = n
	if n != 0 {
		b = f
		goto a
	}
	Fn2143(m, e)
	a = m.M
	return 0
}
func Fn1141(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, L, ap, aq, b, p, ar, u, as, e, N, at, v, au, av, aw int32
	var w, O, P, ax, i, x, Q, R, q, S, ay, T, y, z, U, V int32
	var j, W, X, Y, az, k, aA, f, Z, aB, A, aC, aD, aE, B, aa int32
	var ab, aF, l, C, ac, ad, r, D, aG, g, ae, aH, E, aI, aJ, aK int32
	var F, af, ag, aL, n, G, ah, ai, s, aM, H, aN, h, aj, aO, I int32
	var aP, aQ, aR, J, ak, al, aS, o, K, am, an, t, ao, c int32
	_ = ay
	d = -1
	L = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if L == 20199196 {
		goto f
	}
	ap = Fn2626(m, L, 20199196)
	a = m.M
	if ap != 0 {
		goto f
	}
	Fn4146(m, 16962032, 833)
	a = m.M
	b = 0
k:
	if b == 0 {
		c = d
		goto a
	}
	p = -552
l:
	ar = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[20])))
	u = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[21])))
	as = m.G0
	e = as - 16
	m.G0 = e
	N = Fn3051(m, ar)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = N
	if N != 0 {
		goto m
	}
	q = -1
b:
	m.G0 = e + 16
	if q != 0 {
		c = d
		goto a
	}
	S = p + 8
	if S != 0 {
		p = S
		goto l
	}
	ay = 0
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	y = *(*int32)(unsafe.Add(a, _consts[22]))
	z = *(*int32)(unsafe.Add(a, _consts[23]))
	U = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < U {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = U + 1
n:
	V = *(*int32)(unsafe.Add(a, uint32(z)))
	if 1073741823 < V {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(z))) = V + 1
o:
	j = Fn2573(m, y, z)
	a = m.M
	if j == 0 {
		c = d
		goto a
	}
	W = Fn4148(m, 16874812, j, 0)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24]))) = W
	X = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < X {
		k = W
		goto p
	}
	Y = X + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = Y
	if Y != 0 {
		goto q
	}
	Fn2143(m, j)
	a = m.M
q:
	az = *(*int32)(unsafe.Add(a, uint32(T)+uint32(_consts[24])))
	k = az
p:
	if k == 0 {
		c = d
		goto a
	}
	aA = m.G0
	f = aA - 16
	m.G0 = f
	Z = Fn3051(m, 16874869)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = Z
	if Z != 0 {
		goto r
	}
	r = -1
c:
	m.G0 = f + 16
	if r != 0 {
		c = d
		goto a
	}
	D = *(*int32)(unsafe.Add(a, _consts[25]))
	aG = m.G0
	g = aG - 16
	m.G0 = g
	ae = Fn3051(m, 16864258)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ae
	if ae != 0 {
		goto s
	}
	s = -1
d:
	m.G0 = g + 16
	if s != 0 {
		c = d
		goto a
	}
	aM = 0
	H = *(*int32)(unsafe.Add(a, _consts[25]))
	aN = m.G0
	h = aN - 16
	m.G0 = h
	aj = Fn3051(m, 16865287)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = aj
	if aj != 0 {
		goto t
	}
	t = -1
e:
	m.G0 = h + 16
	if t != 0 {
		goto u
	}
	ao = aM
v:
	c = ao
a:
	return c
f:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = aq
	goto k
m:
	at = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn3053(m, at, e+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b+4)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if au&32 != 0 {
		goto w
	}
	if v == 20194384 {
		goto x
	}
	av = Fn2626(m, v, 20194384)
	a = m.M
	if av == 0 {
		goto y
	}
x:
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aw, 16792923)
	a = m.M
	i = -1
g:
	x = *(*int32)(unsafe.Add(a, uint32(e)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Q {
		q = i
		goto b
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = R
	if R != 0 {
		q = i
		goto b
	}
	Fn2143(m, x)
	a = m.M
	q = i
	goto b
w:
	w = *(*int32)(unsafe.Add(a, uint32(e)+12))
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < O {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
z:
	P = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < P {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(u))) = P + 1
A:
	ax = Fn1791(m, b, w, u)
	a = m.M
	i = ax
	goto g
y:
	Fn4146(m, 16961811, 2799)
	a = m.M
	i = -1
	goto g
r:
	aB = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn3053(m, aB, f+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(A+87))))
	if aC&32 != 0 {
		goto B
	}
	if A == 20194384 {
		goto C
	}
	aD = Fn2626(m, A, 20194384)
	a = m.M
	if aD == 0 {
		goto D
	}
C:
	aE = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aE, 16792923)
	a = m.M
	l = -1
h:
	C = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < ac {
		r = l
		goto c
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = ad
	if ad != 0 {
		r = l
		goto c
	}
	Fn2143(m, C)
	a = m.M
	r = l
	goto c
B:
	B = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(B)))
	if 1073741823 < aa {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(B))) = aa + 1
E:
	ab = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < ab {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = ab + 1
F:
	aF = Fn1791(m, b, B, k)
	a = m.M
	l = aF
	goto h
D:
	Fn4146(m, 16961811, 2799)
	a = m.M
	l = -1
	goto h
s:
	aH = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn3053(m, aH, g+12)
	a = m.M
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(E+87))))
	if aI&32 != 0 {
		goto G
	}
	if E == 20194384 {
		goto H
	}
	aJ = Fn2626(m, E, 20194384)
	a = m.M
	if aJ == 0 {
		goto I
	}
H:
	aK = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aK, 16792923)
	a = m.M
	n = -1
i:
	G = *(*int32)(unsafe.Add(a, uint32(g)+12))
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if 1073741823 < ah {
		s = n
		goto d
	}
	ai = ah + -1
	*(*int32)(unsafe.Add(a, uint32(G))) = ai
	if ai != 0 {
		s = n
		goto d
	}
	Fn2143(m, G)
	a = m.M
	s = n
	goto d
G:
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	af = *(*int32)(unsafe.Add(a, uint32(F)))
	if 1073741823 < af {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = af + 1
J:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	if 1073741823 < ag {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = ag + 1
K:
	aL = Fn1791(m, b, F, D)
	a = m.M
	n = aL
	goto i
I:
	Fn4146(m, 16961811, 2799)
	a = m.M
	n = -1
	goto i
t:
	aO = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn3053(m, aO, h+12)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if aP&32 != 0 {
		goto L
	}
	if I == 20194384 {
		goto M
	}
	aQ = Fn2626(m, I, 20194384)
	a = m.M
	if aQ == 0 {
		goto N
	}
M:
	aR = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aR, 16792923)
	a = m.M
	o = -1
j:
	K = *(*int32)(unsafe.Add(a, uint32(h)+12))
	am = *(*int32)(unsafe.Add(a, uint32(K)))
	if 1073741823 < am {
		t = o
		goto e
	}
	an = am + -1
	*(*int32)(unsafe.Add(a, uint32(K))) = an
	if an != 0 {
		t = o
		goto e
	}
	Fn2143(m, K)
	a = m.M
	t = o
	goto e
L:
	J = *(*int32)(unsafe.Add(a, uint32(h)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(J)))
	if 1073741823 < ak {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = ak + 1
O:
	al = *(*int32)(unsafe.Add(a, uint32(H)))
	if 1073741823 < al {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = al + 1
P:
	aS = Fn1791(m, b, J, H)
	a = m.M
	o = aS
	goto j
N:
	Fn4146(m, 16961811, 2799)
	a = m.M
	o = -1
	goto j
u:
	ao = -1
	goto v
}
func Fn1161(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1163(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, b, g, u, v, w, x, y, c, h, d, i, j int32
	var k, l, e, n, o, z, f, p int32
	_ = y
	q = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	s = *(*int32)(unsafe.Add(a, uint32(r+12)))
	t = m.G0
	b = t - 16
	m.G0 = b
	g = 1
	if l2 == 0 {
		c = g
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if u == 20191392 {
		goto e
	}
	Fn4146(m, 16962332, 2949)
	a = m.M
	c = 0
a:
	m.G0 = b + 16
	if c == 0 {
		return -1
	}
d:
	h = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(h)))
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < i {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = i + 1
f:
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	if d == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	l = l0 + 36
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto c
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto c
	}
	Fn2143(m, e)
	a = m.M
c:
	if 1 <= q {
		goto g
	}
	f = 20199788
h:
	p = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < p {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = p + 1
i:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = f
	return 0
e:
	v = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	if v == 0 {
		c = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = s
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[5]))
	y = Fn4102(m, x, 16806929, b)
	a = m.M
	c = w
	goto a
g:
	z = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	f = z
	goto h
}
func Fn1165(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1180(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, p, c, q, r, s, d, t, u, v, e, w, x int32
	var y, f, z, A, B, g, C, D, E, h, F, G, H, i, I, J int32
	var K, j, L, N, O, k, P, Q int32
	l = l0 + 36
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
	p = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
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
	s = l0 + 44
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = u
			if u != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	v = l0 + 48
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = x
			if x != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	y = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = A
			if A != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	B = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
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
	E = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		F = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = G
			if G != 0 {
			} else {
				Fn2143(m, h)
				a = m.M
			}
		}
	}
	H = l0 + 20
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = J
			if J != 0 {
			} else {
				Fn2143(m, i)
				a = m.M
			}
		}
	}
	K = l0 + 28
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(K))) = 0
		L = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = N
			if N != 0 {
			} else {
				Fn2143(m, j)
				a = m.M
			}
		}
	}
	O = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(O)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
		P = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = Q
			if Q != 0 {
			} else {
				Fn2143(m, k)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1187(m *base.Module, l0 int32) int32 {
	a := m.M
	var l, b, n, o, p, c, q, r, s, d, t, u, v, e, w, x int32
	var y, f, z, A, B, g, C, D, E, h, F, G, H, i, I, J int32
	var K, j, L, N, O, k, P, Q int32
	l = l0 + 36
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
	p = l0 + 40
	c = *(*int32)(unsafe.Add(a, uint32(p)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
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
	s = l0 + 44
	d = *(*int32)(unsafe.Add(a, uint32(s)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(s))) = 0
		t = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < t {
		} else {
			u = t + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = u
			if u != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	v = l0 + 48
	e = *(*int32)(unsafe.Add(a, uint32(v)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(v))) = 0
		w = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < w {
		} else {
			x = w + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = x
			if x != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	y = l0 + 8
	f = *(*int32)(unsafe.Add(a, uint32(y)))
	if f == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(y))) = 0
		z = *(*int32)(unsafe.Add(a, uint32(f)))
		if 1073741823 < z {
		} else {
			A = z + -1
			*(*int32)(unsafe.Add(a, uint32(f))) = A
			if A != 0 {
			} else {
				Fn2143(m, f)
				a = m.M
			}
		}
	}
	B = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(B)))
	if g == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(B))) = 0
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
	E = l0 + 16
	h = *(*int32)(unsafe.Add(a, uint32(E)))
	if h == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(E))) = 0
		F = *(*int32)(unsafe.Add(a, uint32(h)))
		if 1073741823 < F {
		} else {
			G = F + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = G
			if G != 0 {
			} else {
				Fn2143(m, h)
				a = m.M
			}
		}
	}
	H = l0 + 20
	i = *(*int32)(unsafe.Add(a, uint32(H)))
	if i == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(H))) = 0
		I = *(*int32)(unsafe.Add(a, uint32(i)))
		if 1073741823 < I {
		} else {
			J = I + -1
			*(*int32)(unsafe.Add(a, uint32(i))) = J
			if J != 0 {
			} else {
				Fn2143(m, i)
				a = m.M
			}
		}
	}
	K = l0 + 28
	j = *(*int32)(unsafe.Add(a, uint32(K)))
	if j == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(K))) = 0
		L = *(*int32)(unsafe.Add(a, uint32(j)))
		if 1073741823 < L {
		} else {
			N = L + -1
			*(*int32)(unsafe.Add(a, uint32(j))) = N
			if N != 0 {
			} else {
				Fn2143(m, j)
				a = m.M
			}
		}
	}
	O = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(O)))
	if k == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(O))) = 0
		P = *(*int32)(unsafe.Add(a, uint32(k)))
		if 1073741823 < P {
		} else {
			Q = P + -1
			*(*int32)(unsafe.Add(a, uint32(k))) = Q
			if Q != 0 {
			} else {
				Fn2143(m, k)
				a = m.M
			}
		}
	}
	return 0
}
func Fn1197(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+36)))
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	b = 0
a:
	return b
}
func Fn1393(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var k, b, h, l, n, o, c, p, q, r, s, e, t, u, v, i int32
	var w, x, f, y, g, j, d int32
	_, _ = o, s
	k = m.G0
	b = k - 32
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if h == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[5]))
	o = Fn4102(m, n, 16938638, b+16)
	a = m.M
	d = l
a:
	m.G0 = b + 32
	return d
c:
	c = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	p = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if p != 20185276 {
		*(*int32)(unsafe.Add(a, uint32(b))) = c
		q = 0
		r = *(*int32)(unsafe.Add(a, _consts[5]))
		s = Fn4102(m, r, 16977172, b)
		a = m.M
		d = q
		goto a
	}
	if l2 == 0 {
		goto d
	}
	if l2 == 0 {
		goto e
	}
	e = *(*int32)(unsafe.Add(a, uint32(l2+4)))
	if e == 20194384 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(e+84)))
	if t&536870912 != 0 {
		goto b
	}
	u = Fn2626(m, e, 20194384)
	a = m.M
	if u != 0 {
		goto b
	}
e:
	Fn4146(m, 16961811, 4611)
	a = m.M
	i = -1
f:
	if i != 0 {
		w = 0
		x = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, x, 16806819)
		a = m.M
		d = w
		goto a
	}
d:
	f = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0+152)))
	g = m.T0[y].(func(*base.Module, int32, int32) int32)(m, l0, f)
	a = m.M
	if g == f {
		d = f
		goto a
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = j + 1
g:
	*(*int32)(unsafe.Add(a, uint32(g+8))) = c
	d = g
	goto a
b:
	v = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	i = v
	goto f
}
func Fn1514(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, F, p, d, q, G, c, g, H, I, J, b, K, L, N, r int32
	var k, s, t, O, u, P, Q, h, v, w, R, e, x, S, l, T int32
	var U, V, n, y, z, W, f, o, A, B, i, C, D int32
	var E int64
	j = 0
	F = m.G0
	p = 16
	d = F - p
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 16961107
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16888618
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 16888402
	*(*int32)(unsafe.Add(a, uint32(d))) = 16913317
	q = 17026037
	G = m.G0
	c = G - p
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = q
	g = Fn4647(m, q, j)
	a = m.M
	if g < j {
		b = j
		goto b
	}
	if g != 0 {
		goto f
	}
	b = 20199788
b:
	m.G0 = c + 16
	if b == 0 {
		goto a
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if K&2 == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, _consts[14]))
	N = *(*int32)(unsafe.Add(a, _consts[28]))
	r = N + -1
	k = L + r*28
	s = k + 91548
	if 10 < uint32(r) {
		goto h
	}
	t = k + 97240
i:
	O = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[29])))
	if O == 20187108 {
		goto j
	}
	u = t
k:
	P = *(*int32)(unsafe.Add(a, uint32(u+16)))
	h = P
l:
	if h != 0 {
		goto m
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
	Fn2143(m, b)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16844672
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16844902
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
n:
	m.G0 = d + 16
	return
f:
	H = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	if g == 1 {
		I = Fn4648(m, c+8, c+4)
		a = m.M
		b = I
		goto b
	}
	J = Fn4649(m, c+8, c+4, 0, g)
	a = m.M
	b = J
	goto b
m:
	R = m.G0
	e = R - 16
	m.G0 = e
	x = Fn3051(m, 16966146)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = x
	if x != 0 {
		goto o
	}
	i = -1
c:
	m.G0 = e + 16
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto d
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto d
	}
	Fn2143(m, b)
	a = m.M
d:
	if i < 0 {
		goto a
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = E
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
	goto n
g:
	Q = *(*int32)(unsafe.Add(a, _consts[27]))
	h = Q
	goto l
h:
	t = s
	goto i
j:
	u = s
	goto k
o:
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	Fn3053(m, S, e+12)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(h+4)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l+87))))
	if T&32 != 0 {
		goto p
	}
	if l == 20194384 {
		goto q
	}
	U = Fn2626(m, l, 20194384)
	a = m.M
	if U == 0 {
		goto r
	}
q:
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, V, 16792923)
	a = m.M
	f = -1
e:
	o = *(*int32)(unsafe.Add(a, uint32(e)+12))
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < A {
		i = f
		goto c
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if B != 0 {
		i = f
		goto c
	}
	Fn2143(m, o)
	a = m.M
	i = f
	goto c
p:
	n = *(*int32)(unsafe.Add(a, uint32(e)+12))
	y = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < y {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = y + 1
s:
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = z + 1
t:
	W = Fn1791(m, h, n, b)
	a = m.M
	f = W
	goto e
r:
	Fn4146(m, 16961811, 2799)
	a = m.M
	f = -1
	goto e
}
func Fn1635(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var t, J, l, h, n, u, K, c, o, v, p, q, w, x, y, z int32
	var A, d, B, L, b, N, i, j, O, P, f, Q, C, k, D, E int32
	var e, R, F, G, r, s, H, g, I int32
	_, _ = Q, R
	t = l0 + 8
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	if J != 0 {
		goto d
	}
	b = 0
e:
	if 1029 < uint32(b+5) {
		goto f
	}
	g = b<<4 + 20253584
a:
	I = g
g:
	return I
d:
	l = 0
	h = l
	n = l
	u = l
h:
	K = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	c = *(*int32)(unsafe.Add(a, uint32(K+n)))
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < o {
		p = o
		goto i
	}
	v = o + 1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	p = v
i:
	if c != l1 {
		goto j
	}
	q = h + 1
	if 1073741823 < p {
		d = q
		goto b
	}
	w = p + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		d = q
		goto b
	}
	Fn2143(m, c)
	a = m.M
	d = q
b:
	B = u + 1
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(B) < uint32(L) {
		h = d
		n = n + 4
		u = B
		goto h
	}
	b = d
	goto e
j:
	x = Fn2161(m, c, l1, 2)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < y {
		goto c
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = z
	if z != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	if !(x < 1) {
		d = h + 1
		goto b
	}
	A = 0
	if x < A {
		I = A
		goto g
	}
	d = h
	goto b
f:
	if 2147483646 < uint32(b+1073741823) {
		goto k
	}
	N = 0
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	j = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if j == N {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = O
	P = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[31]))) = P + -1
	Fn2196(m, j)
	a = m.M
	k = j
m:
	D = b >> 31
	*(*int32)(unsafe.Add(a, uint32(k+12))) = b ^ D - D
	E = 8
	*(*int32)(unsafe.Add(a, uint32(k+E))) = int32(uint32(b)>>30)&2 | E
	g = k
	goto a
k:
	e = Fn2371(m, 20)
	a = m.M
	if e != 0 {
		goto n
	}
	R = Fn4136(m)
	a = m.M
	g = 0
	goto a
l:
	f = Fn2371(m, 16)
	a = m.M
	if f == 0 {
		Q = Fn4136(m)
		a = m.M
		g = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	C = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < C {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = C + 1
o:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = 1
	k = f
	goto m
n:
	F = b >> 31
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	G = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < G {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = G + 1
p:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = int32(uint32(b)>>30)&2 | 16
	r = e + 12
	s = b ^ F - F
q:
	*(*int32)(unsafe.Add(a, uint32(r))) = s & 1073741823
	H = int32(uint32(s) >> 30)
	if H != 0 {
		r = r + 4
		s = H
		goto q
	}
	g = e
	goto a
}
func Fn1655(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, r, g, b, s, t, u, v, w, x, c, y, h, i, j, k int32
	var z, e, f, l, A, d, n, o, B, p int32
	_, _ = q, u
	if l0 != 0 {
		goto c
	}
	q = 0
	r = m.G0
	g = 16
	b = r - g
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961948
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 714
	s = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, _consts[6]))
	u = Fn4107(m, s, t, 16881121, b)
	a = m.M
	m.G0 = b + g
b:
	p = -1
d:
	return p
c:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+87))))
	if w&1 == 0 {
		x = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, x, 16952475)
		a = m.M
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if !(15 < uint32(c)) {
		y = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		return y * (1 - c&3)
	}
	h = 3
	i = int32(uint32(c) >> (uint(h) % 32))
	j = c & h
	k = i<<2 + l0
	z = *(*int32)(unsafe.Add(a, uint32(k+8)))
	e = z
	f = k + 4
	l = i + -1
e:
	if 3 < uint32(e) {
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	d = A | e<<30
	n = l + -1
	if 0 < n {
		e = d
		f = f + -4
		l = n
		goto e
	}
	if d < 0 {
		goto f
	}
	return d * (1 - j)
a:
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, B, 16803312)
	a = m.M
	goto b
f:
	if uint32(j) < 2 {
		goto a
	}
	o = -2147483648
	if d == o {
		p = o
		goto d
	}
	goto a
	goto a
}
func Fn1656(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, h, b, q, r, s, t, u, v, i, c, w, x, d, j int32
	var e, k, f, y, l, n, z, g int32
	_, _ = o, s
	if l0 != 0 {
		goto c
	}
	o = 0
	p = m.G0
	h = 16
	b = p - h
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = 16961948
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 763
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, _consts[6]))
	s = Fn4107(m, q, r, 16881121, b)
	a = m.M
	m.G0 = b + h
a:
	g = -1
b:
	return g
c:
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 == 0 {
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, v, 16952475)
		a = m.M
		goto a
	}
	i = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+i)))
	if !(uint32(i) < uint32(c&-5)) {
		w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		return w * (1 - c&3)
	}
	if c&3 == 2 {
		x = *(*int32)(unsafe.Add(a, _consts[33]))
		Fn4115(m, x, 16791257)
		a = m.M
		goto a
	}
	d = int32(uint32(c) >> 3)
	j = *(*int32)(unsafe.Add(a, uint32(l0+d<<2+8)))
	if uint32(c) < 16 {
		g = j
		goto b
	}
	e = d<<2 + l0 + 4
	k = d + -1
	f = j
d:
	if 3 < uint32(f) {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	l = y | f<<30
	n = k + -1
	if 0 < n {
		e = e + -4
		k = n
		f = l
		goto d
	}
	g = l
	goto b
e:
	z = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, z, 16901973)
	a = m.M
	goto a
}
func Fn1657(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, p, g, b, q, r, s, t, u, v, h, c, w, x, d, i int32
	var e, j, f, y, z, k, l, n int32
	_, _ = o, s
	if l0 == 0 {
		o = 0
		p = m.G0
		g = 16
		b = p - g
		m.G0 = b
		*(*int32)(unsafe.Add(a, uint32(b))) = 16961948
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 816
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		r = *(*int32)(unsafe.Add(a, _consts[6]))
		s = Fn4107(m, q, r, 16881121, b)
		a = m.M
		m.G0 = b + g
		return -1
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t+87))))
	if u&1 == 0 {
		v = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, v, 16952475)
		a = m.M
		return -1
	}
	h = 8
	c = *(*int32)(unsafe.Add(a, uint32(l0+h)))
	if !(uint32(h) < uint32(c&-5)) {
		w = *(*int32)(unsafe.Add(a, uint32(l0+12)))
		return w * (1 - c&3)
	}
	if c&3 == 2 {
		x = *(*int32)(unsafe.Add(a, _consts[33]))
		Fn4115(m, x, 16803357)
		a = m.M
		return -1
	}
	d = int32(uint32(c) >> 3)
	i = *(*int32)(unsafe.Add(a, uint32(l0+d<<2+8)))
	if uint32(c) < 16 {
		n = i
		goto a
	}
	e = d<<2 + l0 + 4
	j = d + -1
	f = i
c:
	if uint32(f) < 4 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, y, 16803430)
	a = m.M
	return -1
a:
	return n
b:
	n = k
	goto a
d:
	z = *(*int32)(unsafe.Add(a, uint32(e)))
	k = z | f<<30
	l = j + -1
	if 0 < l {
		e = e + -4
		j = l
		f = k
		goto c
	}
	goto b
	goto b
}
func Fn1661(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, s, h, i, j, k, t, u, v, d, w, l, e, n, f, x int32
	var o, p, y, z, A, q, B, C, D, b, r, E, g int32
	_ = u
	if l0 == 0 {
		return 0
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if 15 < uint32(c) {
		g = l0
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	h = s * (1 - c&3)
	if 1029 < uint32(h+5) {
		g = l0
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = j
	if j != 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, _consts[34]))
	if k == 0 {
		d = c
		goto d
	}
	t = *(*int32)(unsafe.Add(a, _consts[35]))
	u = m.T0[k].(func(*base.Module, int32, int32, int32) int32)(m, l0, 1, t)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	d = v
d:
	if d&4 == 0 {
		goto e
	}
	w = Fn4216(m, l0)
	a = m.M
	if w == 0 {
		goto c
	}
	l = l0 + -8
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto c
	}
	n = -4
	f = l0 + n
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	o = x & n
	*(*int32)(unsafe.Add(a, uint32(o))) = e
	p = e + 4
	y = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = y&3 | o
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	A = *(*int32)(unsafe.Add(a, _consts[14]))
	q = A + 3824
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = B + -1
	C = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = C & 1
c:
	D = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < D {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1342177280
a:
	g = h<<4 + 20253584
b:
	return g
e:
	if 15 < uint32(d) {
		goto f
	}
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	r = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31])))
	if !(99 < uint32(r)) {
		E = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30])))
		*(*int32)(unsafe.Add(a, uint32(l0))) = E
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[31]))) = r + 1
		*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[30]))) = l0
		goto a
	}
f:
	Fn2374(m, l0)
	a = m.M
	goto a
}
func Fn1792(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ae, h, i, af, D, p, q, E, F, G, r, H, ag, I, s, t int32
	var ah, J, K, j, ai, L, u, N, aj, v, O, ak, al, P, d, w int32
	var c, am, Q, x, y, an, k, ao, R, ap, e, S, T, f, l, U int32
	var V, W, z, X, aq, ar, Y, Z, as, g, at, au, av, aw, ax, b int32
	var n, A, ay, aa, B, ab, o, ac, ad, az, C int32
	_ = al
	ae = m.G0
	h = ae - 16
	m.G0 = h
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20194384 {
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(i+84)))
	if af&536870912 != 0 {
		goto c
	}
	D = 20194384
	p = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if p != 0 {
		goto l
	}
	q = i
m:
	if q != D {
		goto n
	}
	t = 1
h:
	if t != 0 {
		goto c
	}
	C = 0
i:
	m.G0 = h + 16
	return C
c:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ah != 20226624 {
		goto o
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if J != -1 {
		N = J
		goto j
	}
o:
	K = Fn2164(m, l1)
	a = m.M
	if K != -1 {
		N = K
		goto j
	}
	j = 0
	ai = m.G0
	L = 16
	u = ai - L
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = j
	Fn4119(m, l2, j, j)
	a = m.M
	m.G0 = u + L
	C = j
	goto i
d:
	t = s
	goto h
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if G < 1 {
		s = F
		goto d
	}
	r = p + 16
	H = G
p:
	ag = *(*int32)(unsafe.Add(a, uint32(r)))
	if ag == D {
		goto q
	}
	I = H + -1
	if I == 0 {
		s = F
		goto d
	}
	r = r + 4
	H = I
	goto p
r:
	s = 0
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if E != 0 {
		q = E
		goto m
	}
	goto r
q:
	t = 1
	goto h
j:
	aj = 0
	v = *(*int32)(unsafe.Add(a, _consts[2]))
	O = v + 88
	ak = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = aj
	al = Fn1780(m, l0, l1, N, h+12)
	a = m.M
	P = *(*int32)(unsafe.Add(a, uint32(v+88)))
	if P == 0 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(P+4)))
	if d == 0 {
		goto k
	}
	w = 0
	c = *(*int32)(unsafe.Add(a, _consts[36]))
	if d == w {
		b = w
		goto a
	}
	if c == 0 {
		b = w
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(c+4)))
	Q = *(*int32)(unsafe.Add(a, uint32(am+84)))
	if Q&67108864 == 0 {
		goto s
	}
	x = 0
	y = *(*int32)(unsafe.Add(a, _consts[2]))
	an = Fn3720(m, y, 2)
	a = m.M
	if an == x {
		goto t
	}
	k = y + 88
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	R = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	ap = *(*int32)(unsafe.Add(a, _consts[15]))
	e = Fn3051(m, 16925332)
	a = m.M
	if e == R {
		goto e
	}
	Fn4106(m, y, ap, e)
	a = m.M
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		goto e
	}
	T = S + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T != 0 {
		goto e
	}
	Fn2143(m, e)
	a = m.M
e:
	f = 0
	Fn4118(m, 16925283, f)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = ao
	if l == f {
		b = f
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < U {
		b = f
		goto a
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = V
	if V != 0 {
		b = f
		goto a
	}
	Fn2143(m, l)
	a = m.M
	n = 0
f:
	if n == 0 {
		A = 0
		ay = m.G0
		aa = 16
		B = ay - aa
		m.G0 = B
		*(*int32)(unsafe.Add(a, uint32(B)+12)) = A
		Fn4119(m, l2, A, A)
		a = m.M
		m.G0 = B + aa
	}
k:
	ab = v + 88
	o = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ak
	if o == 0 {
		goto g
	}
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < ac {
		goto g
	}
	ad = ac + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = ad
	if ad != 0 {
		goto g
	}
	Fn2143(m, o)
	a = m.M
g:
	az = *(*int32)(unsafe.Add(a, uint32(h)+12))
	C = az
	goto i
a:
	n = b
	goto f
s:
	Z = *(*int32)(unsafe.Add(a, uint32(d+4)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(Z+87))))
	if as&64 != 0 {
		goto u
	}
	g = d
v:
	at = *(*int32)(unsafe.Add(a, uint32(g+4)))
	au = *(*int32)(unsafe.Add(a, uint32(at+84)))
	if -1 < au {
		goto b
	}
	if -1 < Q {
		goto b
	}
	av = *(*int32)(unsafe.Add(a, uint32(g+84)))
	if av&1073741824 == 0 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(c+87))))
	if aw&64 == 0 {
		goto b
	}
	ax = Fn2626(m, g, c)
	a = m.M
	n = ax
	goto f
t:
	W = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if W < 1 {
		b = x
		goto a
	}
	z = c + 16
	X = W
w:
	aq = *(*int32)(unsafe.Add(a, uint32(z)))
	ar = Fn4117(m, d, aq)
	a = m.M
	if ar != 0 {
		goto x
	}
	Y = X + -1
	if Y == 0 {
		b = x
		goto a
	}
	z = z + 4
	X = Y
	goto w
x:
	n = 1
	goto f
b:
	b = base.B2i32(g == c)
	goto a
u:
	g = Z
	goto v
}
func Fn1954(m *base.Module, l0 int32) int32 {
	a := m.M
	var h, i, d, j, k, y, z, l, n, b, o, A, e, p, c, q int32
	var f, B, C, r, s, t, u, v, g, w, D, x, E int32
	h = 0
	i = 20195312
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	if d&4 == h {
		n = j
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[39]))
		y = *(*int32)(unsafe.Add(a, uint32(k+16)))
		z = *(*int32)(unsafe.Add(a, uint32(k+12)))
		l = y + z
		n = j + l<<2 + (l+3)&-4 + 4
	}
	b = Fn4220(m, n, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = i
		o = *(*int32)(unsafe.Add(a, _consts[40]))
		if 1073741823 < o {
		} else {
			*(*int32)(unsafe.Add(a, _consts[40])) = o + 1
		}
		Fn2196(m, b)
		a = m.M
		A = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
		if A&4 == 0 {
		} else {
			Fn1892(m, b, i)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = 2
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b+28))) = e
		p = *(*int32)(unsafe.Add(a, uint32(l0+32)))
		if p == e {
			f = e
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				f = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
				f = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b+24))) = f
		B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b+16))) = B
		C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
		*(*int32)(unsafe.Add(a, uint32(b+20))) = C
		r = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < r {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
		}
		s = *(*int32)(unsafe.Add(a, _consts[14]))
		t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
		u = t + 4
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		g = b + -8
		*(*int32)(unsafe.Add(a, uint32(v))) = g
		w = b + -4
		D = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = v | D&3
		*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
		x = s + 3824
		E = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
		*(*int32)(unsafe.Add(a, uint32(g))) = t
		*(*int32)(unsafe.Add(a, uint32(u))) = g
	}
	return b
}
func Fn1978(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var q, am, h, an, ao, g, ap, l, D, aq, E, F, r, n, i, ar int32
	var G, H, I, J, j, as, at, au, s, av, t, K, L, aw, N, O int32
	var u, ax, k, ay, v, o, az, w, aA, P, Q, R, b, S, aB, aC int32
	var T, U, aD, V, aE, aF, W, X, aG, Y, aH, x, Z, aa, y, ab int32
	var d, aI, p, aJ, z, A, ac, e, B, ad, ae, C, af, ag, c, aK int32
	var ah, ai, aL, aj, aM, ak, al, aN, aO, aP, f int32
	_ = ar
	q = 0
	am = m.G0
	h = am - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = q
	an = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if an == q {
		goto c
	}
	ao = m.G0
	g = ao - 16
	m.G0 = g
	ap = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	l = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ap == l {
		goto k
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	r = D
	n = int32(1) << (uint(D) % 32)
l:
	if 28 < uint32(r) {
		goto m
	}
	i = Fn2361(m, int32(4)<<(uint(r)%32))
	a = m.M
	if i != 0 {
		goto n
	}
m:
	ar = Fn4136(m)
	a = m.M
	k = -1
d:
	m.G0 = g + 16
	if k < 0 {
		goto c
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	v = *(*int32)(unsafe.Add(a, uint32(ay+k<<2)))
	if v == 0 {
		goto c
	}
	o = 0
	az = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if az == o {
		y = o
		goto e
	}
	w = Fn1959(m, l0, l1, l3)
	a = m.M
	if -1 < w {
		goto o
	}
	aA = Fn4116(m)
	a = m.M
	if aA != 0 {
		goto p
	}
	P = 0
q:
	ab = P
r:
	if ab < 0 {
		f = o
		goto b
	}
	d = h + 12
	aI = m.G0
	p = aI - 16
	m.G0 = p
	aJ = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if aJ != 0 {
		goto s
	}
	z = 0
	if d == z {
		c = z
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = z
a:
	m.G0 = p + 16
	if c == 0 {
		goto t
	}
	aK = *(*int32)(unsafe.Add(a, uint32(h)+12))
	f = aK
b:
	m.G0 = h + 16
	return f
c:
	ai = 0
	aL = *(*int32)(unsafe.Add(a, _consts[2]))
	aj = *(*int32)(unsafe.Add(a, uint32(aL+88)))
	if aj == ai {
		ak = ai
		goto u
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aj+4)))
	ak = aM
u:
	if ak != 0 {
		f = q
		goto b
	}
	if l2 == 0 {
		goto v
	}
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	if al <= 1073741823 {
		goto w
	}
	f = l2
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	u = Fn1780(m, l0, l1, l3, g+12)
	a = m.M
	if u != -1 {
		goto x
	}
	ax = *(*int32)(unsafe.Add(a, uint32(O+16)))
	k = ax
	goto d
k:
	aq = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l+4))))
	F = int32(1) << (uint(E) % 32)
	if aq == F {
		O = l
		goto f
	}
	r = E
	n = F
	goto l
n:
	G = 1
	if G < n {
		goto y
	}
	H = G
z:
	I = H << 2
	if I == 0 {
		goto A
	}
	base.MemoryFill(m, i, int32(0), I)
A:
	J = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if J == 0 {
		goto g
	}
	j = J
B:
	as = *(*int32)(unsafe.Add(a, uint32(j+4)))
	at = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	au = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	s = Fn1780(m, l0, at, as, g+8)
	a = m.M
	if s != -1 {
		goto C
	}
	av = *(*int32)(unsafe.Add(a, uint32(au+16)))
	t = av
D:
	if -1 < t {
		goto E
	}
	Fn2364(m, i)
	a = m.M
	k = -1
	goto d
y:
	H = n
	goto z
g:
	L = l0 + 40
	aw = *(*int32)(unsafe.Add(a, uint32(L)))
	Fn2364(m, aw)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(l0+44))) = n
	*(*int32)(unsafe.Add(a, uint32(L))) = i
	N = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = N
	O = N
	goto f
C:
	t = s | s>>31
	goto D
E:
	*(*int32)(unsafe.Add(a, uint32(i+t<<2))) = j
	K = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if K != 0 {
		j = K
		goto B
	}
	goto g
x:
	k = u | u>>31
	goto d
e:
	ab = y
	goto r
o:
	Q = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	if v != 0 {
		b = v
		goto F
	}
	R = *(*int32)(unsafe.Add(a, uint32(Q+w<<2)))
	if R == 0 {
		y = o
		goto e
	}
	b = R
F:
	*(*int32)(unsafe.Add(a, uint32(Q+w<<2))) = 0
	S = l0 + 32
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	if aB != b {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aC
h:
	V = l0 + 36
	aE = *(*int32)(unsafe.Add(a, uint32(V)))
	if aE != b {
		goto H
	}
	aF = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(V))) = aF
i:
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	Y = l0 + 52
	aH = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = aH + 1
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	Z = *(*int32)(unsafe.Add(a, uint32(x)))
	if 1073741823 < Z {
		goto j
	}
	aa = Z + -1
	*(*int32)(unsafe.Add(a, uint32(x))) = aa
	if aa != 0 {
		goto j
	}
	Fn2143(m, x)
	a = m.M
j:
	Fn2364(m, b)
	a = m.M
	y = 0
	goto e
p:
	P = -1
	goto q
G:
	T = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if T == 0 {
		goto h
	}
	U = 8
	aD = *(*int32)(unsafe.Add(a, uint32(b+U)))
	*(*int32)(unsafe.Add(a, uint32(T+U))) = aD
	goto h
H:
	W = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if W == 0 {
		goto i
	}
	X = 12
	aG = *(*int32)(unsafe.Add(a, uint32(b+X)))
	*(*int32)(unsafe.Add(a, uint32(W+X))) = aG
	goto i
t:
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ah <= 1073741823 {
		goto I
	}
	f = l2
	goto b
s:
	A = Fn1780(m, l0, l1, l3, p+12)
	a = m.M
	if A != -3 {
		goto J
	}
	ac = -1
	if d == 0 {
		c = ac
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = ac
	goto a
J:
	if A == -1 {
		goto K
	}
	e = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if e != 0 {
		goto L
	}
K:
	B = 0
	if d == B {
		c = B
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	c = B
	goto a
L:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	if ad == 0 {
		goto M
	}
	Fn1788(m, ad, 2, l0, l1, 0)
	a = m.M
M:
	ae = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < ae {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = ae + 1
N:
	Fn1814(m, l0, l3, A, e)
	a = m.M
	if d != 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = e
		c = 1
		goto a
	}
	C = 1
	af = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < af {
		c = C
		goto a
	}
	ag = af + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = ag
	if ag != 0 {
		c = C
		goto a
	}
	Fn2143(m, e)
	a = m.M
	c = C
	goto a
I:
	*(*int32)(unsafe.Add(a, uint32(l2))) = ah + 1
	f = l2
	goto b
v:
	aN = 0
	aO = *(*int32)(unsafe.Add(a, _consts[36]))
	aP = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4106(m, aP, aO, l1)
	a = m.M
	f = aN
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = al + 1
	f = l2
	goto b
}
func Fn1985(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, d, j, k, y, z, l, n, b, o, A, e, p, c, q int32
	var f, B, C, r, s, t, u, v, g, w, D, x, E int32
	h = 0
	i = 20195312
	d = *(*int32)(unsafe.Add(a, _consts[37]))
	j = *(*int32)(unsafe.Add(a, _consts[38]))
	if d&4 == h {
		n = j
	} else {
		k = *(*int32)(unsafe.Add(a, _consts[39]))
		y = *(*int32)(unsafe.Add(a, uint32(k+16)))
		z = *(*int32)(unsafe.Add(a, uint32(k+12)))
		l = y + z
		n = j + l<<2 + (l+3)&-4 + 4
	}
	b = Fn4220(m, n, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
	a = m.M
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+4))) = i
		o = *(*int32)(unsafe.Add(a, _consts[40]))
		if 1073741823 < o {
		} else {
			*(*int32)(unsafe.Add(a, _consts[40])) = o + 1
		}
		Fn2196(m, b)
		a = m.M
		A = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
		if A&4 == 0 {
		} else {
			Fn1892(m, b, i)
			a = m.M
		}
	}
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b+8))) = 3
		e = 0
		*(*int32)(unsafe.Add(a, uint32(b+28))) = e
		p = *(*int32)(unsafe.Add(a, uint32(l0+36)))
		if p == e {
			f = e
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(p)))
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			if 1073741823 < q {
				f = c
			} else {
				*(*int32)(unsafe.Add(a, uint32(c))) = q + 1
				f = c
			}
		}
		*(*int32)(unsafe.Add(a, uint32(b+24))) = f
		B = *(*int32)(unsafe.Add(a, uint32(l0+8)))
		*(*int32)(unsafe.Add(a, uint32(b+16))) = B
		C = *(*int32)(unsafe.Add(a, uint32(l0+52)))
		*(*int32)(unsafe.Add(a, uint32(b+20))) = C
		r = *(*int32)(unsafe.Add(a, uint32(l0)))
		if 1073741823 < r {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l0))) = r + 1
		}
		s = *(*int32)(unsafe.Add(a, _consts[14]))
		t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
		u = t + 4
		v = *(*int32)(unsafe.Add(a, uint32(u)))
		g = b + -8
		*(*int32)(unsafe.Add(a, uint32(v))) = g
		w = b + -4
		D = *(*int32)(unsafe.Add(a, uint32(w)))
		*(*int32)(unsafe.Add(a, uint32(w))) = v | D&3
		*(*int32)(unsafe.Add(a, uint32(b+12))) = l0
		x = s + 3824
		E = *(*int32)(unsafe.Add(a, uint32(x)))
		*(*int32)(unsafe.Add(a, uint32(x))) = E + 1
		*(*int32)(unsafe.Add(a, uint32(g))) = t
		*(*int32)(unsafe.Add(a, uint32(u))) = g
	}
	return b
}
func Fn1998(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var h, i, d, j, k, C, D, l, n, b, o, E, p, q, r, s int32
	var t, e, u, F, v, w, G, H, x, y, f, g, z, A, B, c int32
	h = 0
	i = 20196668
	d = *(*int32)(unsafe.Add(a, _consts[41]))
	j = *(*int32)(unsafe.Add(a, _consts[42]))
	if d&4 == h {
		n = j
		goto d
	}
	k = *(*int32)(unsafe.Add(a, _consts[43]))
	C = *(*int32)(unsafe.Add(a, uint32(k+16)))
	D = *(*int32)(unsafe.Add(a, uint32(k+12)))
	l = C + D
	n = j + l<<2 + (l+3)&-4 + 4
d:
	b = Fn4220(m, n, (int32(uint32(d)>>14)&1+base.B2i32(d&24 != h))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = i
	o = *(*int32)(unsafe.Add(a, _consts[44]))
	if 1073741823 < o {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[44])) = o + 1
e:
	Fn2196(m, b)
	a = m.M
	E = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if E&4 == 0 {
		goto b
	}
	Fn1892(m, b, i)
	a = m.M
b:
	if b == 0 {
		return 0
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[14]))
	r = *(*int32)(unsafe.Add(a, uint32(q+3836)))
	s = r + 4
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	e = b + -8
	*(*int32)(unsafe.Add(a, uint32(t))) = e
	u = b + -4
	F = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = t | F&3
	v = b + 20
	*(*int32)(unsafe.Add(a, uint32(v))) = p
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	w = q + 3824
	G = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = G + 1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	*(*int32)(unsafe.Add(a, uint32(s))) = e
	H = m.T0[l2].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+16, l1)
	a = m.M
	if -1 < H {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		c = p
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	f = 0
	if y == f {
		B = f
		goto c
	}
	c = f
a:
	return c
c:
	Fn2143(m, b)
	a = m.M
	c = B
	goto a
f:
	g = Fn1995(m, b, 0)
	a = m.M
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < z {
		c = g
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = A
	if A != 0 {
		c = g
		goto a
	}
	B = g
	goto c
}
func Fn2007(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, n, o, p, q, r, s, t, u, v, h, i, j, w int32
	var d, x, y, e, k, l, c int32
	f = 0
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == f {
		c = f
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	n = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if n <= g {
		goto c
	}
	o = int32(*(*uint8)(unsafe.Add(a, uint32(b+20))))
	if o&1 != 0 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(b+12)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(p+8))))
	if q&1 == 0 {
		goto e
	}
d:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, s, 16798968)
	a = m.M
	return r
a:
	return c
c:
	e = 0
	*(*int32)(unsafe.Add(a, uint32(l0+12))) = e
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		c = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		c = e
		goto a
	}
	Fn2143(m, b)
	a = m.M
	c = e
	goto a
e:
	t = *(*int32)(unsafe.Add(a, uint32(b+60)))
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = g + 1
	v = *(*int32)(unsafe.Add(a, uint32(b+28)))
	h = v + u*g
	i = *(*int32)(unsafe.Add(a, uint32(b+64)))
	if i == 0 {
		d = h
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j < 0 {
		d = h
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(h)))
	d = w + j
b:
	if d == 0 {
		c = f
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	y = Fn2008(m, b, d, x)
	a = m.M
	return y
}
func Fn2014(m *base.Module, l0 int32) int32 {
	a := m.M
	var w, e, f, g, b, h, x, i, j, k, l, d, y, n, o, p int32
	var q, z, r, A, B, s, C, D, t, c, u, v int32
	w = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if w != 0 {
	} else {
		e = l0 + 20
		f = *(*int32)(unsafe.Add(a, uint32(e)))
		if f&1 != 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(e))) = f | 1
			g = 12
			b = *(*int32)(unsafe.Add(a, uint32(l0+g)))
			h = b + g
			x = *(*int32)(unsafe.Add(a, uint32(h)))
			i = x + -1
			*(*int32)(unsafe.Add(a, uint32(h))) = i
			if i != 0 {
			} else {
				j = b + 8
				k = *(*int32)(unsafe.Add(a, uint32(j)))
				if k&1 != 0 {
				} else {
					l = -4
					d = b + l
					y = *(*int32)(unsafe.Add(a, uint32(d)))
					n = y & l
					o = b + -8
					p = *(*int32)(unsafe.Add(a, uint32(o)))
					*(*int32)(unsafe.Add(a, uint32(n))) = p
					q = p + 4
					z = *(*int32)(unsafe.Add(a, uint32(q)))
					*(*int32)(unsafe.Add(a, uint32(q))) = z&3 | n
					r = 1
					*(*int32)(unsafe.Add(a, uint32(j))) = k | r
					A = 0
					*(*int32)(unsafe.Add(a, uint32(o))) = A
					B = *(*int32)(unsafe.Add(a, _consts[14]))
					s = B + 3824
					C = *(*int32)(unsafe.Add(a, uint32(s)))
					*(*int32)(unsafe.Add(a, uint32(s))) = C + -1
					D = *(*int32)(unsafe.Add(a, uint32(d)))
					*(*int32)(unsafe.Add(a, uint32(d))) = D & r
					Fn514(m, b+16)
					a = m.M
				}
			}
		}
		t = l0 + 12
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
					Fn2143(m, c)
					a = m.M
				}
			}
		}
	}
	return 0
}
func Fn2115(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, J, K, W, L, b, X, o, Y, N, d, w, p, x, y, z int32
	var q, O, h, i, P, Z, r, aa, Q, A, R, S, B, ab, e, ac int32
	var ad, C, ae, c, af, j, ag, s, ah, ai, k, T, D, E, t, U int32
	var F, G, H, u, V, l, n, f, g, I int32
	_, _ = ad, ai
	v = 0
	if l0 == v {
		I = v
		goto c
	}
	J = *(*int32)(unsafe.Add(a, _consts[2]))
	if J != 0 {
		goto h
	}
	Fn4733(m, 16906430, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	return I
i:
	W = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[45])))
	if W != 0 {
		I = v
		goto c
	}
	L = 0
	b = Fn3073(m, l0, L)
	a = m.M
	if b != 0 {
		goto j
	}
	return -1
h:
	K = *(*int32)(unsafe.Add(a, uint32(J+8)))
	goto i
j:
	X = Fn12699(m, b)
	a = m.M
	o = b + X<<2
k:
	Y = *(*int32)(unsafe.Add(a, uint32(o)))
	if Y == 47 {
		d = o
		goto l
	}
	N = o + -4
	if uint32(b) <= uint32(N) {
		o = N
		goto k
	}
	d = 0
l:
	if d != 0 {
		goto m
	}
	f = L
	g = 0
a:
	Fn2364(m, b)
	a = m.M
	Fn2364(m, g)
	a = m.M
	I = f
	goto c
m:
	w = *(*int32)(unsafe.Add(a, _consts[46]))
	p = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if p == 0 {
		h = w
		i = p
		goto d
	}
	if p != w {
		h = w
		i = p
		goto d
	}
	x = d + 8
	y = 17114016
n:
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	q = *(*int32)(unsafe.Add(a, uint32(x)))
	if q == 0 {
		h = z
		i = q
		goto d
	}
	O = 4
	if q == z {
		x = x + O
		y = y + O
		goto n
	}
	h = z
	i = q
d:
	if base.B2i32(h < i)-base.B2i32(i < h) != 0 {
		R = d
		goto f
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = P
	Z = Fn12699(m, b)
	a = m.M
	r = b + Z<<2
o:
	aa = *(*int32)(unsafe.Add(a, uint32(r)))
	if aa == 47 {
		A = r
		goto p
	}
	Q = r + -4
	if uint32(b) <= uint32(Q) {
		r = Q
		goto o
	}
	A = 0
p:
	if A != 0 {
		R = A
		goto f
	}
	f = P
	g = 0
	goto a
f:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = S
	B = *(*int32)(unsafe.Add(a, uint32(K)+uint32(_consts[47])))
	if B == 0 {
		f = S
		g = 0
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(B)))
	if ab != 0 {
		T = 0
		D = B
		goto g
	}
	e = Fn2361(m, 16384)
	a = m.M
	if e != 0 {
		goto q
	}
	ac = *(*int32)(unsafe.Add(a, _consts[2]))
	ad = Fn1131(m, ac)
	a = m.M
	f = -1
	g = 0
	goto a
r:
	f = 0
	g = e
	goto a
g:
	E = *(*int32)(unsafe.Add(a, uint32(b)))
	t = *(*int32)(unsafe.Add(a, uint32(D)))
	if t == 0 {
		l = E
		n = t
		goto e
	}
	if t != E {
		l = E
		n = t
		goto e
	}
	U = 4
	F = D + U
	G = b + U
s:
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	u = *(*int32)(unsafe.Add(a, uint32(F)))
	if u == 0 {
		l = H
		n = u
		goto e
	}
	V = 4
	if u == H {
		F = F + V
		G = G + V
		goto s
	}
	l = H
	n = u
e:
	f = base.B2i32(base.B2i32(l < n)-base.B2i32(n < l) == 0)
	g = T
	goto a
q:
	C = 4096
	ae = m.G0
	c = ae - 4128
	m.G0 = c
	af = Fn12410(m, c+16, C)
	a = m.M
	if af != 0 {
		goto t
	}
	k = 0
b:
	m.G0 = c + 4128
	if k == 0 {
		goto r
	}
	T = e
	D = e
	goto g
t:
	j = 0
	ag = Fn5223(m, c+16, c+4124, c+12, j, j, 2)
	a = m.M
	if ag != 0 {
		k = j
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[48])))
	if s == 0 {
		k = j
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if !(uint32(ah) < uint32(C)) {
		Fn2360(m, s)
		a = m.M
		k = j
		goto b
	}
	ai = Fn12701(m, e, s, C)
	a = m.M
	Fn2360(m, s)
	a = m.M
	k = e
	goto b
}
func Fn2123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, i, e, y, h, j, k, l, q, n, r, b, z, A, B, c int32
	var C, D, E, s, F, G, o, f, g, H, t, I, J, K, L, u int32
	var N, v, O, w, d, p int32
	_ = F
	x = m.G0
	i = x - 16
	m.G0 = i
	e = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if l2 == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(l2+8)))
	j = l1 + 16
	k = y + e
b:
	l = 0
	q = Fn4243(m, j, e, l2, l, 20199440, 1, 2, l, l, i+8)
	a = m.M
	if q != 0 {
		n = q
		r = k
		goto c
	}
	p = -1
d:
	m.G0 = i + 16
	return p
c:
	b = *(*int32)(unsafe.Add(a, uint32(n)))
	z = *(*int32)(unsafe.Add(a, uint32(b+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(z+87))))
	if A&16 != 0 {
		goto f
	}
	B = m.G0
	c = B - 16
	m.G0 = c
	C = *(*int32)(unsafe.Add(a, _consts[5]))
	if b != 20199788 {
		goto g
	}
	s = 16921210
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 17049513
	*(*int32)(unsafe.Add(a, uint32(c))) = 16924765
	F = Fn4102(m, C, 16849158, c)
	a = m.M
	m.G0 = c + 16
	p = -1
	goto d
e:
	h = l1 + 16
	if h == 0 {
		j = h
		k = e
		goto b
	}
	if 2 <= uint32(e+-1) {
		j = h
		k = e
		goto b
	}
	n = h
	r = e
	goto c
f:
	if r == 1 {
		o = 20199788
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(n+4)))
	o = G
i:
	f = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	g = -1
	H = Fn1806(m, f, 20281184, b)
	a = m.M
	if H != 0 {
		d = g
		goto a
	}
	if o != 0 {
		goto j
	}
	t = 20199788
k:
	I = Fn1806(m, f, 20279184, t)
	a = m.M
	if I != 0 {
		d = g
		goto a
	}
	J = Fn1806(m, f, 20281528, 20199788)
	a = m.M
	if J != 0 {
		d = g
		goto a
	}
	K = Fn1806(m, f, 20280836, 20199788)
	a = m.M
	if K != 0 {
		d = g
		goto a
	}
	L = Fn1806(m, f, 20282708, 20199788)
	a = m.M
	if L != 0 {
		d = g
		goto a
	}
	u = 0
	N = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if N != 20226624 {
		d = u
		goto a
	}
	v = l0 + 20
	O = *(*int32)(unsafe.Add(a, uint32(v)))
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = w + 1
l:
	*(*int32)(unsafe.Add(a, uint32(v))) = b
	Fn2092(m, O)
	a = m.M
	d = u
a:
	p = d
	goto d
g:
	D = *(*int32)(unsafe.Add(a, uint32(b+4)))
	E = *(*int32)(unsafe.Add(a, uint32(D+12)))
	s = E
	goto h
j:
	t = o
	goto k
}
func Fn2166(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, c, g, n, o, p, q, r, d, h, s, t, i, u, v, e int32
	var w, x, y, z, A, B, C, b, D, E, F, G, H, I, j, k int32
	var f int32
	_, _ = r, y
	l = m.G0
	c = l - 32
	m.G0 = c
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if n&16 != 0 {
		goto e
	}
	o = *(*int32)(unsafe.Add(a, uint32(g+12)))
	*(*int32)(unsafe.Add(a, uint32(c))) = o
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[5]))
	r = Fn4102(m, q, 17045246, c)
	a = m.M
	f = p
c:
	m.G0 = c + 32
	return f
e:
	d = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = *(*int32)(unsafe.Add(a, uint32(d+72)))
	if h == 0 {
		goto f
	}
	s = m.T0[h].(func(*base.Module, int32, int32) int32)(m, l0, l1)
	a = m.M
	e = s
g:
	if e != 0 {
		f = e
		goto c
	}
h:
	z = 0
	A = *(*int32)(unsafe.Add(a, _consts[49]))
	B = Fn4121(m, A)
	a = m.M
	if B == z {
		goto a
	}
	C = 0
	b = Fn4124(m)
	a = m.M
	D = *(*int32)(unsafe.Add(a, _consts[49]))
	E = Fn4117(m, b, D)
	a = m.M
	if E == C {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+40)))
	if F != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if G != 0 {
		goto b
	}
	H = Fn2170(m, b, 20296084, l1)
	a = m.M
	if H != 0 {
		goto i
	}
	I = Fn2170(m, b, 20296680, l0)
	a = m.M
	if I == 0 {
		goto b
	}
i:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
d:
	f = 0
	goto c
j:
	w = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l1
	x = *(*int32)(unsafe.Add(a, _consts[49]))
	y = Fn4102(m, x, 17050787, c+16)
	a = m.M
	goto h
f:
	t = *(*int32)(unsafe.Add(a, uint32(d+32)))
	if t == 0 {
		goto j
	}
	i = Fn3113(m, l1, 0)
	a = m.M
	if i == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(d+32)))
	v = m.T0[u].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	e = v
	goto g
a:
	goto d
b:
	Fn4104(m, b)
	a = m.M
	goto a
}
func Fn2220(m *base.Module, l0 int32) {
	a := m.M
	var y, aV, V, i, W, aW, X, aX, Y, aY, aZ, Z, aa, a0, k, z int32
	var ab, ac, ad, ae, af, v, a1, ag, a2, ah, a3, a4, l, j, f, A int32
	var ai, a5, a6, a7, n, aj, a8, b, g, ak, al, am, an, w, a9, o int32
	var p, ao, ap, aq, ar, as, B, C, q, at, D, au, E, av, F, aw int32
	var c, ax, ay, G, H, ba, e, az, bb, aA, I, aB, h, aC, aD, aE int32
	var aF, x, bc, r, s, aG, aH, aI, aJ, aK, J, K, t, aL, L, N int32
	var aM, aN, O, d, aO, aP, u, P, Q, aQ, aR, R, bd, aS, be, bf int32
	var aT, aU, bg, bh, S, T, U, bi int32
	y = l0 + 14
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if aV&1 == 0 {
		goto g
	}
	V = l0 + 44
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	W = i + 176
	aW = *(*int32)(unsafe.Add(a, uint32(W)))
	X = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(l0+12))))
	Y = X * aX
	*(*int32)(unsafe.Add(a, uint32(W))) = aW - Y
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	aZ = aY & 254
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(aZ)
	Z = i + 1600
	aa = 73
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+8))))
	if a0&4 != 0 {
		v = aa
		goto c
	}
	k = X + 3
	z = int32(uint32(k) >> 2)
	if 19 < uint32(k) {
		goto h
	}
	ab = 1
	if 7 < uint32(k) {
		goto i
	}
	ac = ab
j:
	v = ac
c:
	a1 = *(*int32)(unsafe.Add(a, uint32(V)))
	ag = a1 + 176
	a2 = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = a2 + Y
	ah = l0 + 14
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	a4 = a3 | 1
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(a4)
	l = i + v*12
	j = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	f = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	A = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if A == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(A+48))) = j
k:
	if j == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(j+52))) = A
l:
	ai = i + 1604
	a5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if l0 != a5 {
		goto m
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = a6
m:
	a7 = *(*int32)(unsafe.Add(a, uint32(Z)))
	if l0 != a7 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = j
	n = *(*int32)(unsafe.Add(a, uint32(i+1608)))
	if 512 < uint32(n) {
		goto a
	}
	aj = n + 3
	a8 = *(*int32)(unsafe.Add(a, uint32(f+aj&-4+196)))
	if j != 0 {
		goto n
	}
	b = 17115008
o:
	if a8 == b {
		goto a
	}
	g = int32(uint32(aj) >> 2)
	if uint32(n) < 5 {
		q = 0
		goto p
	}
	if 16 < uint32(n) {
		goto q
	}
	an = (g + 1) & 14
r:
	w = i + 1588
s:
	a9 = *(*int32)(unsafe.Add(a, uint32(w+8)))
	o = a9 + 3
	p = int32(uint32(o) >> 2)
	if 19 < uint32(o) {
		goto t
	}
	ao = 1
	if 7 < uint32(o) {
		goto u
	}
	ap = ao
v:
	B = ap
d:
	if uint32(w) <= uint32(f+712) {
		goto w
	}
	if an == B {
		w = w + -12
		goto s
	}
w:
	if uint32(p) < uint32(g) {
		goto x
	}
	C = g
y:
	if uint32(g) < uint32(C) {
		goto a
	}
	q = C
p:
	at = g - q
	D = (at + 1) & 7
	if D == 0 {
		F = q
		goto z
	}
	au = D
	E = q<<2 + f + 196
A:
	*(*int32)(unsafe.Add(a, uint32(E))) = b
	av = au + -1
	if av != 0 {
		au = av
		E = E + 4
		goto A
	}
	F = q + D
z:
	if uint32(at) < 7 {
		goto a
	}
	aw = g - F + 1
	c = f + F<<2
B:
	*(*int32)(unsafe.Add(a, uint32(c+224))) = b
	*(*int32)(unsafe.Add(a, uint32(c+220))) = b
	*(*int32)(unsafe.Add(a, uint32(c+216))) = b
	*(*int32)(unsafe.Add(a, uint32(c+212))) = b
	*(*int32)(unsafe.Add(a, uint32(c+208))) = b
	*(*int32)(unsafe.Add(a, uint32(c+204))) = b
	*(*int32)(unsafe.Add(a, uint32(c+200))) = b
	*(*int32)(unsafe.Add(a, uint32(c+196))) = b
	ax = aw + -8
	if ax != 0 {
		aw = ax
		c = c + 32
		goto B
	}
a:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(l0+48))) = ay
	G = l + 716
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = H
	if H == ay {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(G))) = l0
	*(*int32)(unsafe.Add(a, uint32(H+48))) = l0
	ba = *(*int32)(unsafe.Add(a, uint32(l+720)))
	u = ba
b:
	P = base.B2i32(u == 32776)
	Q = l0 + 14
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	if P == aQ&1 {
		S = Q
		T = P
		U = aQ
		goto e
	}
	aR = Q
	R = P
D:
	bd = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	aS = bd + 176
	be = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(l0+12))))
	aT = be * bf
	if R != 0 {
		goto E
	}
	aU = 0 - aT
F:
	bg = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aU + bg
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	S = aR
	T = R
	U = bh
e:
	bi = U&254 | T
	*(*uint8)(unsafe.Add(a, uint32(S))) = uint8(bi)
g:
	return
h:
	if 32771 < uint32(k) {
		v = aa
		goto c
	}
	if uint32(k) < 68 {
		goto G
	}
	ad = z
H:
	ae = ad + -1
	af = base.I32_clz(ae)
	v = int32(uint32(ae)>>(uint(29-af)%32))&3 - af<<2 + 121
	goto c
i:
	ac = (z + ab) & 14
	goto j
G:
	ad = (z + 3) & 60
	goto H
n:
	b = j
	goto o
q:
	if uint32(n) < 65 {
		goto I
	}
	ak = g
J:
	al = ak + -1
	am = base.I32_clz(al)
	an = int32(uint32(al)>>(uint(29-am)%32))&3 - am<<2 + 121
	goto r
I:
	ak = (g + 3) & 60
	goto J
t:
	if uint32(o) <= 32771 {
		goto K
	}
	B = 73
	goto d
u:
	ap = (p + ao) & 14
	goto v
K:
	if uint32(o) < 68 {
		goto L
	}
	aq = p
M:
	ar = aq + -1
	as = base.I32_clz(ar)
	B = int32(uint32(ar)>>(uint(29-as)%32))&3 - as<<2 + 121
	goto d
L:
	aq = (p + 3) & 60
	goto M
x:
	C = p + 1
	goto y
C:
	*(*int32)(unsafe.Add(a, uint32(l+712))) = l0
	*(*int32)(unsafe.Add(a, uint32(G))) = l0
	e = *(*int32)(unsafe.Add(a, uint32(l+720)))
	if 512 < uint32(e) {
		u = e
		goto b
	}
	az = e + 3
	bb = *(*int32)(unsafe.Add(a, uint32(f+az&-4+196)))
	if bb != l0 {
		goto N
	}
	aA = 0
	I = l0 + 14
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if aB&1 != 0 {
		aR = I
		R = aA
		goto D
	}
	S = I
	T = aA
	U = aB
	goto e
N:
	h = int32(uint32(az) >> 2)
	if uint32(e) < 5 {
		t = 0
		goto O
	}
	if 16 < uint32(e) {
		goto P
	}
	aF = (h + 1) & 14
Q:
	x = l + 700
R:
	bc = *(*int32)(unsafe.Add(a, uint32(x+8)))
	r = bc + 3
	s = int32(uint32(r) >> 2)
	if 19 < uint32(r) {
		goto S
	}
	aG = 1
	if 7 < uint32(r) {
		goto T
	}
	aH = aG
U:
	J = aH
f:
	if uint32(x) <= uint32(f+712) {
		goto V
	}
	if aF == J {
		x = x + -12
		goto R
	}
V:
	if uint32(s) < uint32(h) {
		goto W
	}
	K = h
X:
	if uint32(h) < uint32(K) {
		u = e
		goto b
	}
	t = K
O:
	aL = h - t
	L = (aL + 1) & 7
	if L == 0 {
		O = t
		goto Y
	}
	N = t<<2 + f + 196
	aM = L
Z:
	*(*int32)(unsafe.Add(a, uint32(N))) = l0
	aN = aM + -1
	if aN != 0 {
		N = N + 4
		aM = aN
		goto Z
	}
	O = t + L
Y:
	if uint32(aL) < 7 {
		u = e
		goto b
	}
	d = f + O<<2
	aO = h - O + 1
aa:
	*(*int32)(unsafe.Add(a, uint32(d+224))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+220))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+216))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+212))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+208))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+204))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+200))) = l0
	*(*int32)(unsafe.Add(a, uint32(d+196))) = l0
	aP = aO + -8
	if aP != 0 {
		d = d + 32
		aO = aP
		goto aa
	}
	u = e
	goto b
P:
	if uint32(e) < 65 {
		goto ab
	}
	aC = h
ac:
	aD = aC + -1
	aE = base.I32_clz(aD)
	aF = int32(uint32(aD)>>(uint(29-aE)%32))&3 - aE<<2 + 121
	goto Q
ab:
	aC = (h + 3) & 60
	goto ac
S:
	if uint32(r) <= 32771 {
		goto ad
	}
	J = 73
	goto f
T:
	aH = (s + aG) & 14
	goto U
ad:
	if uint32(r) < 68 {
		goto ae
	}
	aI = s
af:
	aJ = aI + -1
	aK = base.I32_clz(aJ)
	J = int32(uint32(aJ)>>(uint(29-aK)%32))&3 - aK<<2 + 121
	goto f
ae:
	aI = (s + 3) & 60
	goto af
W:
	K = s + 1
	goto X
E:
	aU = aT
	goto F
}
func Fn2226(m *base.Module) int32 {
	a := m.M
	var L, N, O, d, n, o, p, q, r, P, e, f, s, t, u, v int32
	var w, Q, g, h, x, y, z, A, B, R, C, S, D, T, E, i int32
	var j, F, G, U, V, H, I, W, k, J, X, Y, Z, aa, ab, ac int32
	var ad, ae int32
	var af, l, ag, b, c, K, ah int64
	_, _, _, _, _, _, _, _, _ = N, S, T, U, V, W, aa, ab, ac
	L = *(*int32)(unsafe.Add(a, _consts[50]))
	if L != 0 {
		goto b
	}
	N = 0
	*(*int32)(unsafe.Add(a, _consts[50])) = 1
	*(*int32)(unsafe.Add(a, _consts[51])) = 20204800
	Fn2283(m, 20204892)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[52]))
	d = O
c:
	if 0 < d {
		o = d
		goto d
	}
	Fn2235(m, 20204892)
	a = m.M
	n = 16
	*(*int32)(unsafe.Add(a, _consts[52])) = n
	o = n
d:
	p = (16 - o) << 2
	q = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53])))
	r = 0
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[53]))) = r
	P = *(*int32)(unsafe.Add(a, _consts[52]))
	e = P + -1
	*(*int32)(unsafe.Add(a, _consts[52])) = e
	if q == r {
		d = e
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[50])) = q
	f = e
e:
	if 0 < f {
		t = f
		goto f
	}
	Fn2235(m, 20204892)
	a = m.M
	s = 16
	*(*int32)(unsafe.Add(a, _consts[52])) = s
	t = s
f:
	u = (16 - t) << 2
	v = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53])))
	w = 0
	*(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[53]))) = w
	Q = *(*int32)(unsafe.Add(a, _consts[52]))
	g = Q + -1
	*(*int32)(unsafe.Add(a, _consts[52])) = g
	if v == w {
		f = g
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[54])) = v
	h = g
g:
	if 0 < h {
		y = h
		goto h
	}
	Fn2235(m, 20204892)
	a = m.M
	x = 16
	*(*int32)(unsafe.Add(a, _consts[52])) = x
	y = x
h:
	z = (16 - y) << 2
	A = *(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53])))
	B = 0
	*(*int32)(unsafe.Add(a, uint32(z)+uint32(_consts[53]))) = B
	R = *(*int32)(unsafe.Add(a, _consts[52]))
	C = R + -1
	*(*int32)(unsafe.Add(a, _consts[52])) = C
	if A == B {
		h = C
		goto g
	}
	S = 0
	*(*int64)(unsafe.Add(a, _consts[55])) = 0
	*(*int32)(unsafe.Add(a, _consts[56])) = A
b:
	D = *(*int32)(unsafe.Add(a, _consts[57]))
	if D == 1 {
		goto a
	}
	if D == 20204800 {
		goto a
	}
	T = 20518264
	E = 10000
	i = 0
i:
	j = *(*int32)(unsafe.Add(a, _consts[58]))
	if j != 0 {
		goto j
	}
	F = 1
k:
	*(*int32)(unsafe.Add(a, _consts[58])) = F
	if j == 0 {
		goto l
	}
	G = i + -1
	if uint32(i) < 2 {
		goto m
	}
	U = Fn12313(m)
	a = m.M
n:
	if uint32(G) < 100 {
		goto o
	}
	H = 100
p:
	I = E + -1
	if I != 0 {
		E = I
		i = H
		goto i
	}
	Fn2214(m, 21, 17059238, 0)
	a = m.M
l:
	W = 0
	k = *(*int32)(unsafe.Add(a, _consts[57]))
	if k != 0 {
		goto q
	}
	J = 20204800
r:
	*(*int32)(unsafe.Add(a, _consts[57])) = J
	if k != 0 {
		goto s
	}
	Fn2280(m)
	a = m.M
	X = *(*int32)(unsafe.Add(a, _consts[57]))
	if uint32(X) < 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[57])) = 1
s:
	Y = 0
	*(*int32)(unsafe.Add(a, _consts[58])) = Y
a:
	Z = Fn2281(m)
	a = m.M
	if Z != 0 {
		goto t
	}
	aa = 0
	af = *(*int64)(unsafe.Add(a, _consts[59]))
	l = af + 1
	*(*int64)(unsafe.Add(a, _consts[59])) = l
	ag = *(*int64)(unsafe.Add(a, _consts[60]))
	b = ag
u:
	if l <= b {
		goto v
	}
	ab = 0
	c = *(*int64)(unsafe.Add(a, _consts[60]))
	if c == b {
		goto w
	}
	K = c
x:
	*(*int64)(unsafe.Add(a, _consts[60])) = K
	if c != b {
		b = c
		goto u
	}
v:
	ac = 0
	ah = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, _consts[61])) = ah + 1
	ad = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, _consts[62])) = ad + 1
t:
	ae = *(*int32)(unsafe.Add(a, _consts[63]))
	return ae
j:
	F = j
	goto k
m:
	V = Fn12333(m, 0)
	a = m.M
	goto n
o:
	H = G
	goto p
q:
	J = k
	goto r
w:
	K = l
	goto x
}
func Fn2233(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, g, e, h, c, d, n, f, o, i, j, p, k, q, l int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	if l1 == 0 {
		goto c
	}
	g = b + 8
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e != 0 {
		goto d
	}
	h = 1
e:
	*(*int32)(unsafe.Add(a, uint32(g))) = h
	if e != 0 {
		return 0
	}
c:
	c = *(*int32)(unsafe.Add(a, uint32(l0+96)))
	d = *(*int32)(unsafe.Add(a, uint32(l0+100)))
	if c|d != 0 {
		goto f
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if n != l0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b+16))) = c
i:
	if c == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c+100))) = d
k:
	*(*int64)(unsafe.Add(a, uint32(l0+96))) = 0
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	i = -1
	*(*int32)(unsafe.Add(a, uint32(b))) = o + i
	j = b + 4
	p = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = p + i
	if l1 != 0 {
		goto l
	}
	return 1
d:
	h = e
	goto e
a:
	return l
b:
	q = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	*(*int32)(unsafe.Add(a, uint32(q+8))) = 0
	l = k
	goto a
g:
	f = 0
	if l1 == f {
		l = f
		goto a
	}
	k = f
	goto b
f:
	if d == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d+96))) = c
	goto i
j:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = d
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0+120))) = 20204800
	k = 1
	goto b
}
func Fn2396(m *base.Module, l0 int32) {
	a := m.M
	var c, g, h, d, i, j, e, k, l, f, n, o, b, p, q int32
	c = *(*int32)(unsafe.Add(a, uint32(l0+8)))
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
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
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
	e = *(*int32)(unsafe.Add(a, uint32(l0+16)))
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
	f = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	n = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < n {
	} else {
		o = n + -1
		*(*int32)(unsafe.Add(a, uint32(f))) = o
		if o != 0 {
		} else {
			Fn2143(m, f)
			a = m.M
		}
	}
	b = *(*int32)(unsafe.Add(a, _consts[14]))
	p = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64])))
	if 5 < uint32(p) {
		Fn2374(m, l0)
		a = m.M
		return
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[64]))) = p + 1
	*(*int32)(unsafe.Add(a, uint32(b)+uint32(_consts[65]))) = l0
	return
}
func Fn2468(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, y, j, k, z, A, B, l, C, ag, D, n, o, ah, d, ai int32
	var E, F, b, aj, G, ak, H, p, I, J, K, al, e, q, L, r int32
	var s, N, O, P, t, Q, am, R, u, v, an, ao, ap, aq, S, T int32
	var U, V, w, W, ar, X, as, at, f, au, Y, Z, c, av, aa, aw int32
	var ab, x, ac, ad, ae, ax, g, ay, az, af, h, aA, aB, aC int32
	_, _, _, _ = ak, aw, ay, aC
	i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if i == 20214736 {
		goto k
	}
	y = 20214736
	j = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if j != 0 {
		goto l
	}
	k = i
m:
	if k != y {
		goto n
	}
	o = 1
f:
	if o == 0 {
		goto o
	}
k:
	ah = m.G0
	d = ah - 16
	m.G0 = d
	ai = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if ai != 20226624 {
		goto p
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if E != -1 {
		J = E
		goto g
	}
p:
	F = Fn2164(m, l1)
	a = m.M
	if F != -1 {
		J = F
		goto g
	}
	b = Fn4124(m)
	a = m.M
	aj = *(*int32)(unsafe.Add(a, uint32(b+4)))
	G = *(*int32)(unsafe.Add(a, _consts[5]))
	if aj == G {
		goto q
	}
	Fn4104(m, b)
	a = m.M
	e = -1
a:
	m.G0 = d + 16
	return e
o:
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 20215312 {
		goto r
	}
	L = 20215312
	r = *(*int32)(unsafe.Add(a, uint32(q+172)))
	if r != 0 {
		goto s
	}
	s = q
t:
	if s != L {
		goto u
	}
	v = 1
h:
	if v == 0 {
		goto i
	}
r:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	if an != 1 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if ao != 20215312 {
		goto c
	}
	ap = Fn4224(m, l0)
	a = m.M
	if ap != 0 {
		goto c
	}
	aq = Fn4224(m, l1)
	a = m.M
	if aq == 0 {
		goto c
	}
	S = *(*int32)(unsafe.Add(a, _consts[14]))
	T = *(*int32)(unsafe.Add(a, uint32(S+3836)))
	U = T + 4
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	w = l0 + -8
	*(*int32)(unsafe.Add(a, uint32(V))) = w
	W = l0 + -4
	ar = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = V | ar&3
	X = S + 3824
	as = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = as + 1
	*(*int32)(unsafe.Add(a, uint32(w))) = T
	*(*int32)(unsafe.Add(a, uint32(U))) = w
c:
	at = m.G0
	f = at - 16
	m.G0 = f
	au = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if au != 20226624 {
		goto v
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if Y != -1 {
		ad = Y
		goto j
	}
v:
	Z = Fn2164(m, l1)
	a = m.M
	if Z != -1 {
		ad = Z
		goto j
	}
	c = Fn4124(m)
	a = m.M
	av = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	if av == aa {
		goto w
	}
	Fn4104(m, c)
	a = m.M
	g = -1
b:
	m.G0 = f + 16
	return g
d:
	o = n
	goto f
l:
	A = 0
	B = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if B < 1 {
		n = A
		goto d
	}
	l = j + 16
	C = B
x:
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if ag == y {
		goto y
	}
	D = C + -1
	if D == 0 {
		n = A
		goto d
	}
	l = l + 4
	C = D
	goto x
z:
	n = 0
	goto d
n:
	z = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if z != 0 {
		k = z
		goto m
	}
	goto z
y:
	o = 1
	goto f
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < K {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = K + 1
A:
	al = Fn2435(m, l0, l1, J)
	a = m.M
	e = al
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(d))) = l1
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = b
	ak = Fn4102(m, G, 17038208, d)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		e = -1
		goto a
	}
	p = -1
	I = H + p
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I != 0 {
		e = p
		goto a
	}
	Fn2143(m, b)
	a = m.M
	e = p
	goto a
i:
	ay = 0
	az = m.G0
	af = 16
	h = az - af
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h))) = 16961785
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 3121
	aA = *(*int32)(unsafe.Add(a, _consts[2]))
	aB = *(*int32)(unsafe.Add(a, _consts[6]))
	aC = Fn4107(m, aA, aB, 16881121, h)
	a = m.M
	m.G0 = h + af
	return -1
e:
	v = u
	goto h
s:
	O = 0
	P = *(*int32)(unsafe.Add(a, uint32(r+8)))
	if P < 1 {
		u = O
		goto e
	}
	t = r + 16
	Q = P
B:
	am = *(*int32)(unsafe.Add(a, uint32(t)))
	if am == L {
		goto C
	}
	R = Q + -1
	if R == 0 {
		u = O
		goto e
	}
	t = t + 4
	Q = R
	goto B
D:
	u = 0
	goto e
u:
	N = *(*int32)(unsafe.Add(a, uint32(s+128)))
	if N != 0 {
		s = N
		goto t
	}
	goto D
C:
	v = 1
	goto h
j:
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < ae {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae + 1
E:
	ax = Fn2435(m, l0, l1, ad)
	a = m.M
	g = ax
	goto b
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = c
	aw = Fn4102(m, aa, 17038208, f)
	a = m.M
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ab {
		g = -1
		goto b
	}
	x = -1
	ac = ab + x
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
	if ac != 0 {
		g = x
		goto b
	}
	Fn2143(m, c)
	a = m.M
	g = x
	goto b
}
func Fn2480(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, A, e, f, B, C, D, g, E, ah, F, h, i, G, H, j int32
	var k, I, J, K, l, L, ai, N, n, o, c, O, p, q, P, Q int32
	var R, r, S, aj, T, s, t, U, V, u, v, W, X, Y, w, Z int32
	var ak, aa, x, y, d, ab, ac, ad, ae, z, af, al, ag, am int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if b == 20214736 {
		goto b
	}
	if b == 20215312 {
		goto b
	}
	A = 20214736
	e = *(*int32)(unsafe.Add(a, uint32(b+172)))
	if e != 0 {
		goto k
	}
	f = b
l:
	if f != A {
		goto m
	}
	i = 1
g:
	if i != 0 {
		goto b
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	H = 20215312
	j = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if j != 0 {
		goto n
	}
	k = G
o:
	if k != H {
		goto p
	}
	o = 1
h:
	if o == 0 {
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
	O = 20214736
	p = *(*int32)(unsafe.Add(a, uint32(c+172)))
	if p != 0 {
		goto q
	}
	q = c
r:
	if q != O {
		goto s
	}
	t = 1
i:
	if t != 0 {
		goto a
	}
	U = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	V = 20215312
	u = *(*int32)(unsafe.Add(a, uint32(U+172)))
	if u != 0 {
		goto t
	}
	v = U
u:
	if v != V {
		goto v
	}
	y = 1
j:
	if y != 0 {
		goto a
	}
	return 20200580
c:
	i = h
	goto g
k:
	C = 0
	D = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if D < 1 {
		h = C
		goto c
	}
	g = e + 16
	E = D
w:
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if ah == A {
		goto x
	}
	F = E + -1
	if F == 0 {
		h = C
		goto c
	}
	g = g + 4
	E = F
	goto w
y:
	h = 0
	goto c
m:
	B = *(*int32)(unsafe.Add(a, uint32(f+128)))
	if B != 0 {
		f = B
		goto l
	}
	goto y
x:
	i = 1
	goto g
d:
	o = n
	goto h
n:
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if K < 1 {
		n = J
		goto d
	}
	l = j + 16
	L = K
z:
	ai = *(*int32)(unsafe.Add(a, uint32(l)))
	if ai == H {
		goto A
	}
	N = L + -1
	if N == 0 {
		n = J
		goto d
	}
	l = l + 4
	L = N
	goto z
B:
	n = 0
	goto d
p:
	I = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if I != 0 {
		k = I
		goto o
	}
	goto B
A:
	o = 1
	goto h
a:
	d = Fn2481(m, l0, l1)
	a = m.M
	if d != 0 {
		goto C
	}
	return 0
e:
	t = s
	goto i
q:
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(p+8)))
	if R < 1 {
		s = Q
		goto e
	}
	r = p + 16
	S = R
D:
	aj = *(*int32)(unsafe.Add(a, uint32(r)))
	if aj == O {
		goto E
	}
	T = S + -1
	if T == 0 {
		s = Q
		goto e
	}
	r = r + 4
	S = T
	goto D
F:
	s = 0
	goto e
s:
	P = *(*int32)(unsafe.Add(a, uint32(q+128)))
	if P != 0 {
		q = P
		goto r
	}
	goto F
E:
	t = 1
	goto i
f:
	y = x
	goto j
t:
	X = 0
	Y = *(*int32)(unsafe.Add(a, uint32(u+8)))
	if Y < 1 {
		x = X
		goto f
	}
	w = u + 16
	Z = Y
G:
	ak = *(*int32)(unsafe.Add(a, uint32(w)))
	if ak == V {
		goto H
	}
	aa = Z + -1
	if aa == 0 {
		x = X
		goto f
	}
	w = w + 4
	Z = aa
	goto G
I:
	x = 0
	goto f
v:
	W = *(*int32)(unsafe.Add(a, uint32(v+128)))
	if W != 0 {
		v = W
		goto u
	}
	goto I
H:
	y = 1
	goto j
C:
	ab = *(*int32)(unsafe.Add(a, _consts[14]))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+3836)))
	ad = ac + 4
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	z = d + -8
	*(*int32)(unsafe.Add(a, uint32(ae))) = z
	af = d + -4
	al = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int32)(unsafe.Add(a, uint32(af))) = ae | al&3
	ag = ab + 3824
	am = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(ag))) = am + 1
	*(*int32)(unsafe.Add(a, uint32(z))) = ac
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	return d
}
func Fn2495(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var e, i, j, k, t, u, v, l, w, N, x, n, o, y, c, g int32
	var p, z, A, B, C, O, P, D, E, Q, R, F, q, r, S, d int32
	var T, G, h, U, V, b, s, W, H, I, X, J, K, L, f int32
	e = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if e == 20214736 {
		c = e
		goto d
	}
	if e == 20215312 {
		c = e
		goto d
	}
	i = 20214736
	j = *(*int32)(unsafe.Add(a, uint32(e+172)))
	if j != 0 {
		goto f
	}
	k = e
g:
	if k != i {
		goto h
	}
	o = 1
e:
	if o != 0 {
		goto i
	}
	y = 20215312
j:
	c = y
d:
	g = 0
	p = *(*int32)(unsafe.Add(a, uint32(c+84)))
	z = 1
	A = int32(uint32(p)>>14)&z + base.B2i32(p&24 != g)
	B = 3
	C = A << (uint(B) % 32)
	O = *(*int32)(unsafe.Add(a, uint32(c+16)))
	P = *(*int32)(unsafe.Add(a, uint32(c+20)))
	D = (O + P*z + B) & -4
	if p&4 == g {
		q = D
		goto k
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+444)))
	Q = *(*int32)(unsafe.Add(a, uint32(E+16)))
	R = *(*int32)(unsafe.Add(a, uint32(E+12)))
	F = Q + R
	q = D + F<<2 + (F+3)&-4 + 4
k:
	r = Fn2371(m, q+C)
	a = m.M
	if r != 0 {
		goto l
	}
	S = Fn4136(m)
	a = m.M
	b = S
m:
	if b == 0 {
		f = g
		goto a
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(b+96))) = s
	*(*int64)(unsafe.Add(a, uint32(b+24))) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(b+20))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b+16))) = 7
	*(*int64)(unsafe.Add(a, uint32(b+8))) = 0
	W = Fn2475(m, b, l0)
	a = m.M
	if -1 < W {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < H {
		f = s
		goto a
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = I
	if I == 0 {
		goto b
	}
	f = s
a:
	return f
c:
	o = n
	goto e
f:
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if v < 1 {
		n = u
		goto c
	}
	l = j + 16
	w = v
o:
	N = *(*int32)(unsafe.Add(a, uint32(l)))
	if N == i {
		goto p
	}
	x = w + -1
	if x == 0 {
		n = u
		goto c
	}
	l = l + 4
	w = x
	goto o
q:
	n = 0
	goto c
h:
	t = *(*int32)(unsafe.Add(a, uint32(k+128)))
	if t != 0 {
		k = t
		goto g
	}
	goto q
p:
	o = 1
	goto e
i:
	y = i
	goto j
l:
	if A == 0 {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = 0
r:
	d = r + C
	T = int32(*(*uint8)(unsafe.Add(a, uint32(c+85))))
	if T&64 == 0 {
		goto s
	}
	Fn4217(m, d)
	a = m.M
s:
	G = q + -8
	if G == 0 {
		goto t
	}
	base.MemoryFill(m, d+8, int32(0), G)
t:
	*(*int32)(unsafe.Add(a, uint32(d+4))) = c
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	U = *(*int32)(unsafe.Add(a, uint32(c+20)))
	if U != 0 {
		goto u
	}
	if 1073741823 < h {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
v:
	Fn2196(m, d)
	a = m.M
w:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(c+84))))
	if V&4 == 0 {
		goto x
	}
	Fn1892(m, d, c)
	a = m.M
x:
	b = d
	goto m
u:
	if 1073741823 < h {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = h + 1
y:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = g
	goto w
b:
	Fn2143(m, b)
	a = m.M
	f = 0
	goto a
n:
	X = Fn2489(m, b, l1)
	a = m.M
	if X == 0 {
		return b
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		f = J
		goto a
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = L
	if L != 0 {
		f = J
		goto a
	}
	goto b
	goto b
}
func Fn2580(m *base.Module, l0 int32) {
	a := m.M
	var h, v, i, d, j, e, w, k, l, x, y, z, n, A, B, f int32
	var g, o, b, p, q, r, s, C, t, D, c, u, E, F int32
	h = l0 + 8
	v = *(*int32)(unsafe.Add(a, uint32(h)))
	if v != 0 {
		goto d
	}
	if l0 == 20310604 {
		goto c
	}
d:
	i = l0 + -8
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto e
	}
	j = -4
	e = l0 + j
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	k = w & j
	*(*int32)(unsafe.Add(a, uint32(k))) = d
	l = d + 4
	x = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = x&3 | k
	y = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = y
	z = *(*int32)(unsafe.Add(a, _consts[14]))
	n = z + 3824
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A + -1
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = B & 1
e:
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f+-1 < 0 {
		goto f
	}
	g = f<<2 + l0 + 12
	o = f
g:
	b = *(*int32)(unsafe.Add(a, uint32(g)))
	if b == 0 {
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
	Fn2143(m, b)
	a = m.M
a:
	r = o + -1
	if 0 < r {
		g = g + -4
		o = r
		goto g
	}
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if s != 20217248 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	t = C + -1
	if 19 < t {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, _consts[14]))
	c = D + t<<3
	u = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66])))
	if 1999 < uint32(u) {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67])))
	*(*int32)(unsafe.Add(a, uint32(l0))) = E
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[66]))) = u + 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[67]))) = l0
	return
c:
	return
b:
	F = *(*int32)(unsafe.Add(a, uint32(s+160)))
	m.T0[F].(func(*base.Module, int32))(m, l0)
	a = m.M
	goto c
}
func Fn2612(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var ar, F, b, as, j, at, k, au, G, l, av, v, c, H, I, J int32
	var K, w, L, N, O, x, P, Q, aw, f, n, R, y, d, z, g int32
	var S, T, U, V, o, p, W, X, ax, Y, Z, q, ay, r, aa, h int32
	var ab, ac, ad, A, e, B, i, ae, af, ag, ah, s, t, ai, aj, az int32
	var aA, ak, aB, C, aC, aD, al, aE, aF, aG, u, am, D, an, ao, aH int32
	var aI, ap, aJ, aq, E int32
	if l1 == 0 {
		goto a
	}
	ar = Fn12684(m, l0)
	a = m.M
	F = Fn12675(m, l0, 46, ar+1)
	a = m.M
	if F != 0 {
		goto i
	}
	b = l0
j:
	if b&3 == 0 {
		c = b
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if as != 0 {
		goto k
	}
	n = b - b
l:
	if n != 0 {
		goto m
	}
	Y = 0
n:
	if Y != 0 {
		goto a
	}
	Z = 40
	q = l1 + n
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if ay != Z {
		goto a
	}
	r = 0
	aa = Z
o:
	h = q + r
	ab = aa & 255
	switch ab {
	case 0:
		goto a
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto d
	case 10:
		goto p
	default:
	}
	if ab != 41 {
		goto d
	}
	ac = 17064466
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if ad != 0 {
		goto q
	}
	ai = ac
	aj = 0
r:
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if aj-az != 0 {
		goto d
	}
	if h != -6 {
		goto s
	}
a:
	am = 20199788
	D = l2&-65 + -4
	if 36 < uint32(D) {
		E = am
		goto e
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(73015558161))>>(uint(base.I64_extend_i32_u(D))%64)))&1 == 0 {
		E = am
		goto e
	}
	an = *(*int32)(unsafe.Add(a, uint32(D<<2)+uint32(_consts[68])))
	ao = Fn12684(m, an)
	a = m.M
	if -1 < ao {
		goto t
	}
	aH = 0
	aI = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, aI, 16901505)
	a = m.M
	aq = aH
u:
	return aq
e:
	return E
i:
	b = F + 1
	goto j
c:
	n = f - b
	goto l
b:
	H = c + -5
	I = c + -4
v:
	J = 4
	K = H + J
	w = I + J
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	N = -2139062144
	if (16843008-L|L)&N == N {
		H = K
		I = w
		goto v
	}
	O = K
	x = w
w:
	P = 1
	Q = O + P
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if aw != 0 {
		O = Q
		x = x + P
		goto w
	}
	f = Q
	goto c
k:
	j = b + 1
	if j&3 == 0 {
		c = j
		goto b
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if at == 0 {
		f = j
		goto c
	}
	k = b + 2
	if k&3 == 0 {
		c = k
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if au == 0 {
		f = k
		goto c
	}
	G = 3
	l = b + G
	if l&G == 0 {
		c = l
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if av == 0 {
		f = l
		goto c
	}
	v = b + 4
	if v&3 != 0 {
		f = v
		goto c
	}
	c = v
	goto b
m:
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	if R != 0 {
		goto x
	}
	W = b
	X = 0
y:
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	Y = X - ax
	goto n
x:
	y = l1 + 1
	d = b
	z = n + -1
	g = R
z:
	S = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if g&255 != S {
		o = d
		p = g
		goto f
	}
	if S == 0 {
		o = d
		p = g
		goto f
	}
	if z == 0 {
		o = d
		p = g
		goto f
	}
	T = 1
	U = d + T
	V = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if V != 0 {
		y = y + T
		d = U
		z = z + -1
		g = V
		goto z
	}
	o = U
	p = 0
f:
	W = o
	X = p & 255
	goto y
s:
	C = r + 1
	if -1 < C {
		goto A
	}
	aC = 0
	aD = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aD, 16908986)
	a = m.M
	u = aC
g:
	E = u
	goto e
d:
	ak = 1
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(h+ak))))
	r = r + ak
	aa = aB
	goto o
p:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h+1))))
	if aA == 10 {
		goto a
	}
	goto d
q:
	A = h + 1
	e = ac
	B = 5
	i = ad
B:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if i&255 != ae {
		s = e
		t = i
		goto h
	}
	if ae == 0 {
		s = e
		t = i
		goto h
	}
	if B == 0 {
		s = e
		t = i
		goto h
	}
	af = 1
	ag = e + af
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if ah != 0 {
		A = A + af
		e = ag
		B = B + -1
		i = ah
		goto B
	}
	s = ag
	t = 0
h:
	ai = s
	aj = t & 255
	goto r
A:
	if q != 0 {
		al = 0
		aE = Fn3049(m, q, C, 1, al, al)
		a = m.M
		u = aE
		goto g
	}
	if C == 0 {
		u = 20276568
		goto g
	}
	aF = 0
	aG = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aG, 16909038)
	a = m.M
	u = aF
	goto g
t:
	ap = 0
	aJ = Fn3049(m, an, ao, 1, ap, ap)
	a = m.M
	aq = aJ
	goto u
}
func Fn2637(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var q, d, i, r, s, t, u, v, w, x, h, e, y, z, j, k int32
	var l, f, A, n, g, c, o, p, b int32
	_ = u
	q = m.G0
	d = q - 16
	m.G0 = d
	if l1 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
	if r&32 != 0 {
		goto b
	}
	s = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(d))) = s
	t = *(*int32)(unsafe.Add(a, _consts[5]))
	u = Fn4102(m, t, 17046161, d)
	a = m.M
	b = -1
a:
	m.G0 = d + 16
	return b
b:
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(v+84))))
	if w&16 != 0 {
		x = Fn1904(m, l0, l1)
		a = m.M
		b = x
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	e = *(*int32)(unsafe.Add(a, uint32(h+144)))
	if e != 0 {
		goto c
	}
	f = 0
d:
	if f == 0 {
		A = *(*int32)(unsafe.Add(a, _consts[49]))
		Fn4115(m, A, 16965532)
		a = m.M
		b = -1
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < n {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = n + 1
e:
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f))) = l1
	c = 0
	if g == c {
		b = c
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < o {
		b = c
		goto a
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	if p != 0 {
		b = c
		goto a
	}
	Fn2143(m, g)
	a = m.M
	b = c
	goto a
c:
	if -1 < e {
		l = e
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+16)))
	z = *(*int32)(unsafe.Add(a, uint32(h+20)))
	j = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	k = j >> 31
	l = (y+z*(j^k-k)+3)&-4 + e
f:
	f = l0 + l
	goto d
}
func Fn2689(m *base.Module, l0 int32) int32 {
	a := m.M
	var r, s, t, u, e, d, f, g, v, h, i, j, k, b, l, n int32
	var o, c, p, q int32
	r = *(*int32)(unsafe.Add(a, uint32(l0+192)))
	if r == 0 {
	} else {
		Fn2617(m, l0)
		a = m.M
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if s&2 == 0 {
		i = l0 + 132
	} else {
		t = *(*int32)(unsafe.Add(a, _consts[14]))
		u = *(*int32)(unsafe.Add(a, uint32(l0+180)))
		e = u + -1
		d = t + e*28
		f = d + 91548
		if 10 < uint32(e) {
			g = f
		} else {
			g = d + 97240
		}
		v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[29])))
		if v == l0 {
			h = f
		} else {
			h = g
		}
		i = h + 16
	}
	j = *(*int32)(unsafe.Add(a, uint32(i)))
	if j == 0 {
	} else {
		Fn1818(m, j)
		a = m.M
	}
	k = l0 + 448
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
				Fn2143(m, b)
				a = m.M
			}
		}
	}
	o = l0 + 172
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
				Fn2143(m, c)
				a = m.M
			}
		}
	}
	return 0
}
func Fn2719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, B, e, f, C, r, j, s, t, k, D, c, u, E, F, v int32
	var G, l, g, H, b, h, I, n, w, J, K, L, x, y, o, z int32
	var N, O, d, p, i, P, A int32
	_, _, _, _ = J, K, N, O
	q = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	f = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	j = Fn2634(m, C, l0, e+12, r)
	a = m.M
	if j < q {
		p = q
		goto b
	}
	if j != 0 {
		goto e
	}
	s = 4
f:
	t = l1 + s
	if j != 0 {
		goto g
	}
	k = l2 + 2147483647
h:
	D = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = D & -2
	u = *(*int32)(unsafe.Add(a, uint32(c+4)))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(u+85))))
	if E&8 == 0 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(u+28)))
	v = *(*int32)(unsafe.Add(a, uint32(c+F)))
	if v != 0 {
		goto j
	}
i:
	G = Fn849(m, f, c, t, k&2147483647, 0)
	a = m.M
	p = G
b:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i&1 != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(i)))
	A = P + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = A
	if A != 0 {
		goto c
	}
	Fn2143(m, i)
	a = m.M
c:
	m.G0 = e + 16
	return p
e:
	s = 0
	goto f
g:
	k = l2
	goto h
j:
	l = 0
	g = m.T0[v].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, t, k, l)
	a = m.M
	H = m.G0
	b = H - 64
	m.G0 = b
	h = *(*int32)(unsafe.Add(a, uint32(f+88)))
	if g != 0 {
		goto k
	}
	if h == 0 {
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if I != 0 {
		d = 0
		goto a
	}
l:
	n = 0
	w = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == n {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	J = Fn4107(m, f, w, 16879879, b+16)
	a = m.M
	d = n
a:
	m.G0 = b + 64
	p = d
	goto b
k:
	if h == 0 {
		d = g
		goto a
	}
	L = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if L == 0 {
		d = g
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		goto d
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		goto d
	}
	Fn2143(m, g)
	a = m.M
d:
	o = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == o {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	N = Fn4132(m, f, z, 16797469, b+48)
	a = m.M
	d = o
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	K = Fn4107(m, f, w, 16879833, b)
	a = m.M
	d = n
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l
	O = Fn4132(m, f, z, 16797426, b+32)
	a = m.M
	d = o
	goto a
}
func Fn2827(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var D, e, E, q, F, c, k, G, r, H, s, t, u, v, l, w int32
	var I, J, x, K, n, f, L, b, g, N, o, y, O, P, Q, z int32
	var A, p, B, R, S, d, h, i, T, C, j int32
	_, _, _, _ = O, P, R, S
	D = m.G0
	e = D - 16
	m.G0 = e
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 1
	q = Fn2634(m, E, l1, e+12, 0)
	a = m.M
	F = *(*int32)(unsafe.Add(a, uint32(e)+12))
	c = F & -2
	if c != 0 {
		goto d
	}
	k = 0
	G = *(*int32)(unsafe.Add(a, _consts[2]))
	r = *(*int32)(unsafe.Add(a, uint32(G+88)))
	if r == k {
		s = k
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(r+4)))
	s = H
e:
	if s != 0 {
		goto f
	}
	t = 20200580
g:
	j = t
b:
	m.G0 = e + 16
	return j
d:
	if q != 0 {
		goto h
	}
	u = 4
i:
	v = l2 + u
	if q != 0 {
		goto j
	}
	l = l3 + 2147483647
k:
	w = *(*int32)(unsafe.Add(a, uint32(c+4)))
	I = int32(*(*uint8)(unsafe.Add(a, uint32(w+85))))
	if I&8 == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(w+28)))
	x = *(*int32)(unsafe.Add(a, uint32(c+J)))
	if x != 0 {
		goto m
	}
l:
	K = Fn849(m, l0, c, v, l&3, 0)
	a = m.M
	h = K
n:
	i = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if i&1 != 0 {
		j = h
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	C = T + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = C
	if C != 0 {
		j = h
		goto b
	}
	Fn2143(m, i)
	a = m.M
	j = h
	goto b
f:
	t = k
	goto g
h:
	u = 0
	goto i
j:
	l = l3
	goto k
m:
	n = 0
	f = m.T0[x].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, v, l, n)
	a = m.M
	L = m.G0
	b = L - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0+88)))
	if f != 0 {
		goto o
	}
	if g == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if N != 0 {
		d = 0
		goto a
	}
p:
	o = 0
	y = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == o {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	O = Fn4107(m, l0, y, 16879879, b+16)
	a = m.M
	d = o
a:
	m.G0 = b + 64
	h = d
	goto n
o:
	if g == 0 {
		d = f
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if Q == 0 {
		d = f
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	p = 0
	B = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == p {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	R = Fn4132(m, l0, B, 16797469, b+48)
	a = m.M
	d = p
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	P = Fn4107(m, l0, y, 16879833, b)
	a = m.M
	d = o
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = n
	S = Fn4132(m, l0, B, 16797426, b+32)
	a = m.M
	d = p
	goto a
}
func Fn2867(m *base.Module, l0 int32) int32 {
	a := m.M
	var z, h, j, f, b, l, n, A, o, p, B, q, C, i, c, r int32
	var D, k, s, t, E, F, G, H, u, I, J, K, g, v, w, d int32
	var x, y, e int32
	_ = K
	z = m.G0
	h = z - 16
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l0
	j = -1
	f = Fn2719(m, 20280740, h+12, 1)
	a = m.M
	if f == 0 {
		e = j
		goto a
	}
	b = Fn506(m, f)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < l {
		goto d
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = n
	if n != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	if b == 0 {
		e = j
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if A&3 != 2 {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, B, 17004554)
	a = m.M
	e = j
a:
	m.G0 = h + 16
	return e
g:
	q = *(*int32)(unsafe.Add(a, _consts[33]))
	C = m.G0
	i = C - 16
	m.G0 = i
	c = Fn506(m, b)
	a = m.M
	if c != 0 {
		goto h
	}
	d = -1
c:
	m.G0 = i + 16
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		e = d
		goto a
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		e = d
		goto a
	}
	Fn2143(m, b)
	a = m.M
	e = d
	goto a
h:
	r = Fn1655(m, c)
	a = m.M
	if r != -1 {
		g = r
		goto f
	}
	D = 0
	k = *(*int32)(unsafe.Add(a, _consts[2]))
	s = *(*int32)(unsafe.Add(a, uint32(k+88)))
	if s == D {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(s+4)))
	if t == 0 {
		goto b
	}
	E = 0
	F = *(*int32)(unsafe.Add(a, _consts[33]))
	G = Fn4117(m, t, F)
	a = m.M
	if G == E {
		goto b
	}
	Fn4108(m, k)
	a = m.M
	if q != 0 {
		goto i
	}
	H = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if H&3 == 2 {
		goto j
	}
	u = 2147483647
k:
	g = u
f:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		d = g
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		d = g
		goto c
	}
	Fn2143(m, c)
	a = m.M
	d = g
	goto c
b:
	g = -1
	goto f
i:
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	J = *(*int32)(unsafe.Add(a, uint32(I+12)))
	*(*int32)(unsafe.Add(a, uint32(i))) = J
	K = Fn4107(m, k, q, 16872193, i)
	a = m.M
	goto b
j:
	u = -2147483648
	goto k
}
func Fn2938(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, o, p, e, q, r int32
	f = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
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
	}
	i = l0 + 12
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
	l = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = o
			if o != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	p = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	Fn1906(m, l0)
	a = m.M
	return 0
}
func Fn2948(m *base.Module, l0 int32) int32 {
	a := m.M
	var f, b, g, h, i, c, j, k, l, d, n, o, p, e, q, r int32
	f = l0 + 8
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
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
	}
	i = l0 + 12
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
	l = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = o
			if o != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	p = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	Fn1906(m, l0)
	a = m.M
	return 0
}
func Fn2958(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, j, d, k, e, c, l, n, o, f, p, g, q, r, D, E int32
	var s, t, b, u, F, v, w, x, y, z, h, A, G, B, H, i int32
	C = m.G0
	j = 16
	d = C - j
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	e = l1 + j
	if e == 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	if k == 1 {
		o = e
		goto d
	}
a:
	c = 0
	l = 1
	n = Fn4243(m, e, k, l2, c, 20225284, l, l, c, c, d+12)
	a = m.M
	if n == c {
		i = c
		goto b
	}
	o = n
d:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g&4 == p {
		t = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	D = *(*int32)(unsafe.Add(a, uint32(r+16)))
	E = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = D + E
	t = q + s<<2 + (s+3)&-4 + 4
e:
	b = Fn4220(m, t, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != p))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
f:
	Fn2196(m, b)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if F&4 == 0 {
		goto c
	}
	Fn1892(m, b, l0)
	a = m.M
c:
	if b != 0 {
		goto g
	}
	i = 0
b:
	m.G0 = d + 16
	return i
g:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
h:
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	A = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | G&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	B = w + 3824
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	i = b
	goto b
}
func Fn2965(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var C, j, d, k, e, c, l, n, o, f, p, g, q, r, D, E int32
	var s, t, b, u, F, v, w, x, y, z, h, A, G, B, H, i int32
	C = m.G0
	j = 16
	d = C - j
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	e = l1 + j
	if e == 0 {
		goto a
	}
	if l2 != 0 {
		goto a
	}
	if k == 1 {
		o = e
		goto d
	}
a:
	c = 0
	l = 1
	n = Fn4243(m, e, k, l2, c, 20225484, l, l, c, c, d+12)
	a = m.M
	if n == c {
		i = c
		goto b
	}
	o = n
d:
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	p = 0
	g = *(*int32)(unsafe.Add(a, uint32(l0+84)))
	q = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if g&4 == p {
		t = q
		goto e
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+444)))
	D = *(*int32)(unsafe.Add(a, uint32(r+16)))
	E = *(*int32)(unsafe.Add(a, uint32(r+12)))
	s = D + E
	t = q + s<<2 + (s+3)&-4 + 4
e:
	b = Fn4220(m, t, (int32(uint32(g)>>14)&1+base.B2i32(g&24 != p))<<3)
	a = m.M
	if b == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = l0
	u = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < u {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u + 1
f:
	Fn2196(m, b)
	a = m.M
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l0+84))))
	if F&4 == 0 {
		goto c
	}
	Fn1892(m, b, l0)
	a = m.M
c:
	if b != 0 {
		goto g
	}
	i = 0
b:
	m.G0 = d + 16
	return i
g:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = v + 1
h:
	w = *(*int32)(unsafe.Add(a, _consts[14]))
	x = *(*int32)(unsafe.Add(a, uint32(w+3836)))
	y = x + 4
	z = *(*int32)(unsafe.Add(a, uint32(y)))
	h = b + -8
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	A = b + -4
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A))) = z | G&3
	*(*int32)(unsafe.Add(a, uint32(b+8))) = f
	B = w + 3824
	H = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = H + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = x
	*(*int32)(unsafe.Add(a, uint32(y))) = h
	i = b
	goto b
}
func Fn3059(m *base.Module, l0 int32) int32 {
	a := m.M
	var I, J, K, L, q, g, N, O, P, d, r, s, t, u, v, e int32
	var w, l, x, y, z, n, h, i, j, k, f, Q, R, S, b, T int32
	var A, B, U, V, o, W, X, Y, Z, c, C, D, aa, E, p, F int32
	var ab, G, H int32
	_, _ = K, P
	I = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(I+87))))
	if J&16 == 0 {
		K = 0
		L = m.G0
		q = 16
		g = L - q
		m.G0 = g
		*(*int32)(unsafe.Add(a, uint32(g))) = 16962116
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = 2441
		N = *(*int32)(unsafe.Add(a, _consts[2]))
		O = *(*int32)(unsafe.Add(a, _consts[6]))
		P = Fn4107(m, N, O, 16881121, g)
		a = m.M
		m.G0 = g + q
		return 0
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if r&64 != 0 {
		e = 127
		goto c
	}
	s = 2
	t = int32(uint32(r)>>(uint(s)%32)) & 7
	if t == s {
		goto d
	}
	u = 1114111
e:
	if t == 1 {
		goto f
	}
	v = u
g:
	e = v
c:
	if d != 0 {
		goto h
	}
	c = 20276568
a:
	if c != 0 {
		goto i
	}
	return 0
d:
	u = 65535
	goto e
f:
	v = 255
	goto g
i:
	C = *(*int32)(unsafe.Add(a, uint32(c+16)))
	if C&32 == 0 {
		goto j
	}
	if C&64 != 0 {
		goto k
	}
	D = 28
l:
	E = c + D
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if p&32 == 0 {
		goto n
	}
	if p&64 != 0 {
		goto o
	}
	F = 28
p:
	G = l0 + F
q:
	H = int32(uint32(p)>>2) & 7 * d
	if H == 0 {
		goto r
	}
	base.MemoryCopy(m, E, G, H)
r:
	return c
h:
	if 128 <= uint32(e) {
		goto s
	}
	w = 1
	h = 20
	i = w
	j = 0
	k = 64
	f = w
b:
	if -1 < d {
		goto t
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, R, 16786371)
	a = m.M
	c = Q
	goto a
u:
	Y = 0
	Z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, Z, 16786321)
	a = m.M
	c = Y
	goto a
s:
	l = 28
	if !(256 <= uint32(e)) {
		x = 1
		y = 0
		h = l
		i = x
		j = y
		k = y
		f = x
		goto b
	}
	if !(65536 <= uint32(e)) {
		z = 0
		h = l
		i = z
		j = 1
		k = z
		f = 2
		goto b
	}
	if 1114112 <= uint32(e) {
		goto u
	}
	n = 0
	h = l
	i = n
	j = n
	k = n
	f = 4
	goto b
t:
	if !(uint32(d) < uint32(int32(uint32(h^2147483647)>>(uint(base.I32_ctz(f))%32)))) {
		S = Fn4136(m)
		a = m.M
		c = S
		goto a
	}
	b = Fn2371(m, h+f*(d+1))
	a = m.M
	if b == 0 {
		T = Fn4136(m)
		a = m.M
		c = T
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20226624
	A = *(*int32)(unsafe.Add(a, _consts[69]))
	if 1073741823 < A {
		goto v
	}
	*(*int32)(unsafe.Add(a, _consts[69])) = A + 1
v:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(b+8))) = d
	B = b + 16
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = U&-256 | f<<2 | k | 32
	if !(127 < uint32(e)) {
		V = 0
		*(*uint8)(unsafe.Add(a, uint32(b+20+d))) = uint8(V)
		c = b
		goto a
	}
	o = b + 28
	if i != 0 {
		W = 0
		*(*uint8)(unsafe.Add(a, uint32(o+d))) = uint8(W)
		*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
		c = b
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b+20))) = 0
	if j != 0 {
		X = 0
		*(*uint16)(unsafe.Add(a, uint32(o+d<<1))) = uint16(X)
		c = b
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(o+d<<2))) = 0
	c = b
	goto a
j:
	aa = *(*int32)(unsafe.Add(a, uint32(c+28)))
	E = aa
	goto m
k:
	D = 20
	goto l
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	G = ab
	goto q
o:
	F = 20
	goto p
}
func Fn3132(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var O, b, c, i, j, P, p, g, q, Q, t, u, k, v, w, e int32
	var x, y, l, z, A, B, C, D, R, r, h, s, S, E, F, n int32
	var G, H, f, I, J, o, K, L, N, d int32
	O = m.G0
	b = O - 32
	m.G0 = b
	c = Fn3131(m, l0, l1, l2, l3, b+28, b+24)
	a = m.M
	if c == 0 {
		goto f
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if i != -1 {
		goto h
	}
	d = c
a:
	m.G0 = b + 32
	return d
f:
	d = 0
	goto a
h:
	j = *(*int32)(unsafe.Add(a, _consts[9]))
	if i < 256 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = i
	P = m.G0
	p = P - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = b
	g = Fn3063(m, 17054209, b)
	a = m.M
	if g != 0 {
		goto j
	}
	l = -1
b:
	m.G0 = p + 16
	if l <= -1 {
		goto k
	}
	d = c
	goto a
g:
	Fn2143(m, c)
	a = m.M
	goto f
i:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = i
	C = 16
	D = b + C
	R = m.G0
	r = R - C
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = D
	h = Fn3063(m, 17054298, D)
	a = m.M
	if h != 0 {
		goto l
	}
	o = -1
c:
	m.G0 = r + 16
	if o <= -1 {
		goto m
	}
	d = c
	goto a
k:
	z = 0
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		d = z
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B == 0 {
		goto g
	}
	d = z
	goto a
j:
	q = 0
	Q = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 0 {
		goto n
	}
	t = Q
o:
	u = 0
	k = Fn3415(m, g, t, 1, u, u)
	a = m.M
	if k != 0 {
		goto p
	}
	e = -1
d:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < x {
		l = e
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	if y != 0 {
		l = e
		goto b
	}
	Fn2143(m, g)
	a = m.M
	l = e
	goto b
p:
	v = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < v {
		e = q
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if w != 0 {
		e = q
		goto d
	}
	Fn2143(m, k)
	a = m.M
	e = q
	goto d
n:
	t = j
	goto o
m:
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < L {
		d = K
		goto a
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = N
	if N != 0 {
		d = K
		goto a
	}
	goto g
l:
	s = 0
	S = *(*int32)(unsafe.Add(a, _consts[4]))
	if j != 0 {
		goto q
	}
	E = S
r:
	F = 0
	n = Fn3415(m, h, E, 1, F, F)
	a = m.M
	if n != 0 {
		goto s
	}
	f = -1
e:
	I = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < I {
		o = f
		goto c
	}
	J = I + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	if J != 0 {
		o = f
		goto c
	}
	Fn2143(m, h)
	a = m.M
	o = f
	goto c
s:
	G = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < G {
		f = s
		goto e
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = H
	if H != 0 {
		f = s
		goto e
	}
	Fn2143(m, n)
	a = m.M
	f = s
	goto e
q:
	E = j
	goto r
}
func Fn3262(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ab, c, ac, l, ad, ae, af, d, ag, ah, ai, y, aj, z, h int32
	var A, B, C, D, ak, E, F, al, G, H, am, q, an, ao, r, I int32
	var i, J, K, L, N, ap, O, P, aq, Q, R, ar, s, as, at, t int32
	var au, u, av, v, S, aw, T, ax, U, b, ay, n, o, az, aA, j int32
	var aB, V, p, W, X, f, aC, Y, Z, w, x, aa, k, g int32
	_, _, _ = aj, aB, aC
	e = 0
	ab = m.G0
	c = ab - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2147483647
	if uint32(l2+-1) < 3 {
		goto n
	}
	ac = Fn4244(m, 16945976, l2, 1, 3)
	a = m.M
	if ac == 0 {
		g = e
		goto a
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&16 != 0 {
		goto o
	}
	af = m.G0
	d = af - 16
	m.G0 = d
	ag = *(*int32)(unsafe.Add(a, _consts[5]))
	if l != 20199788 {
		goto p
	}
	y = 16921210
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(d))) = 16945976
	aj = Fn4102(m, ag, 16849158, d)
	a = m.M
	m.G0 = d + 16
	g = e
a:
	m.G0 = c + 16
	return g
o:
	z = 2147483647
	if l2 < 2 {
		u = z
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = c + 12
	if h == 20199788 {
		q = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if C != 20190420 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(D) {
		goto f
	}
	ak = *(*int32)(unsafe.Add(a, uint32(h+12)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = ak * (E - D&3)
	r = E
g:
	if r == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		u = z
		goto e
	}
	I = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	J = c + I
	if i == 20199788 {
		s = 1
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if L != 20190420 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 15 < uint32(N) {
		goto h
	}
	ap = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = ap * (O - N&3)
	t = O
i:
	if t == 0 {
		g = e
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = au
e:
	av = *(*int32)(unsafe.Add(a, uint32(c)+12))
	v = Fn3156(m, l0, l, av, u, 1)
	a = m.M
	if -1 < v {
		goto r
	}
	S = 0
	aw = *(*int32)(unsafe.Add(a, _consts[2]))
	T = *(*int32)(unsafe.Add(a, uint32(aw+88)))
	if T == S {
		U = S
		goto s
	}
	ax = *(*int32)(unsafe.Add(a, uint32(T+4)))
	U = ax
s:
	if U != 0 {
		g = e
		goto a
	}
r:
	b = v | v>>31
	if 1029 < uint32(b+5) {
		goto t
	}
	k = b<<4 + 20253584
b:
	g = k
	goto a
p:
	ah = *(*int32)(unsafe.Add(a, uint32(l+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+12)))
	y = ai
	goto q
j:
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4114(m, B, ao, 16944509)
	a = m.M
	r = an
	goto g
c:
	r = q
	goto g
f:
	F = *(*int32)(unsafe.Add(a, uint32(C+48)))
	if F == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(F+132)))
	if al == 0 {
		goto j
	}
	G = Fn504(m, h, 0)
	a = m.M
	if G != -1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if H == 0 {
		goto k
	}
	am = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if am != 0 {
		q = 0
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = G
	q = 1
	goto c
l:
	as = 0
	at = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4114(m, K, at, 16944509)
	a = m.M
	t = as
	goto i
d:
	t = s
	goto i
h:
	P = *(*int32)(unsafe.Add(a, uint32(L+48)))
	if P == 0 {
		goto l
	}
	aq = *(*int32)(unsafe.Add(a, uint32(P+132)))
	if aq == 0 {
		goto l
	}
	Q = Fn504(m, i, 0)
	a = m.M
	if Q != -1 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if R == 0 {
		goto m
	}
	ar = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if ar != 0 {
		s = 0
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(J))) = Q
	s = 1
	goto d
t:
	if 2147483646 < uint32(b+1073741823) {
		goto u
	}
	ay = 0
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	if o == ay {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))) = az
	aA = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31]))) = aA + -1
	Fn2196(m, o)
	a = m.M
	p = o
w:
	W = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = b ^ W - W
	X = 8
	*(*int32)(unsafe.Add(a, uint32(p+X))) = int32(uint32(b)>>30)&2 | X
	k = p
	goto b
u:
	f = Fn2371(m, 20)
	a = m.M
	if f != 0 {
		goto x
	}
	aC = Fn4136(m)
	a = m.M
	k = 0
	goto b
v:
	j = Fn2371(m, 16)
	a = m.M
	if j == 0 {
		aB = Fn4136(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20190420
	V = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < V {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = V + 1
y:
	Fn2196(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto w
x:
	Y = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	Z = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < Z {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = Z + 1
z:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	w = f + 12
	x = b ^ Y - Y
A:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	aa = int32(uint32(x) >> 30)
	if aa != 0 {
		w = w + 4
		x = aa
		goto A
	}
	k = f
	goto b
}
func Fn3265(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, d, ag, ah, b, ai, aj, ak, j, al, u, v, w, x, am, o int32
	var p, y, an, k, z, A, ao, B, l, C, D, E, ap, F, aq, G int32
	var q, H, c, ar, I, n, J, as, at, au, av, aw, ax, ay, az, e int32
	var r, K, aA, aB, aC, L, aD, aE, aF, N, aG, O, aH, f, s, P int32
	var Q, R, aI, S, T, U, V, W, X, Y, g, Z, aa, aJ, ab, t int32
	var ac, aK, ad, ae, h, aL, aM, i int32
	_ = aw
	af = m.G0
	d = af - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
	if uint32(l2+-1) < 2 {
		goto e
	}
	ag = Fn4244(m, 16787869, l2, 1, 2)
	a = m.M
	if ag != 0 {
		goto e
	}
	i = 0
a:
	m.G0 = d + 16
	return i
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn506(m, ah)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4146(m, 16961948, 714)
	a = m.M
f:
	B = -1
n:
	l = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	Fn2143(m, b)
	a = m.M
h:
	if l != -1 {
		q = l
		goto i
	}
l:
	E = 0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if F == E {
		G = E
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = aq
o:
	if G == 0 {
		goto p
	}
	i = 0
	goto a
i:
	if l2 < 2 {
		goto j
	}
	H = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	ar = m.G0
	I = 16
	n = ar - I
	m.G0 = n
	J = *(*int32)(unsafe.Add(a, uint32(c+H)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if as&I != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = Fn4102(m, av, 16856627, n)
	a = m.M
	s = au
k:
	m.G0 = n + 16
	if s != 0 {
		goto j
	}
	i = 0
	goto a
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&1 == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, ak, 16952475)
		a = m.M
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(j)) {
		al = *(*int32)(unsafe.Add(a, uint32(b+12)))
		l = al * (1 - j&3)
		goto g
	}
	u = 3
	v = int32(uint32(j) >> (uint(u) % 32))
	w = j & u
	x = v<<2 + b
	am = *(*int32)(unsafe.Add(a, uint32(x+8)))
	o = am
	p = x + 4
	y = v + -1
r:
	if 3 < uint32(o) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	k = an | o<<30
	z = y + -1
	if 0 < z {
		o = k
		p = p + -4
		y = z
		goto r
	}
	if k < 0 {
		goto s
	}
	l = k * (1 - w)
	goto g
d:
	ao = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, ao, 16803312)
	a = m.M
	goto f
s:
	if uint32(w) < 2 {
		goto d
	}
	A = -2147483648
	if k == A {
		B = A
		goto n
	}
	goto d
p:
	q = -1
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P < q {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q != 20226624 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R <= 1073741823 {
		goto v
	}
	h = l0
b:
	i = h
	goto a
q:
	ax = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ax != 1 {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, az, 16901444)
		a = m.M
		s = ay
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = e & 32
	switch int32(uint32(e)>>2)&7 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if r == 0 {
		goto y
	}
	if e&64 != 0 {
		goto z
	}
	N = 28
A:
	O = c + N
B:
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	f = aH
c:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = f
	s = 1
	goto k
x:
	if r == 0 {
		goto C
	}
	if e&64 != 0 {
		goto D
	}
	L = 28
E:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+L))))
	f = aD
	goto c
w:
	if r == 0 {
		goto F
	}
	if e&64 != 0 {
		goto G
	}
	K = 28
H:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	f = aA
	goto c
F:
	aB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	f = aC
	goto c
G:
	K = 20
	goto H
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	f = aF
	goto c
D:
	L = 20
	goto E
y:
	aG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = aG
	goto B
z:
	N = 20
	goto A
t:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = Fn3259(m, l0, 0, q-P, aL)
	a = m.M
	i = aM
	goto a
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if aI&16 != 0 {
		goto I
	}
	Fn4146(m, 16962116, 2441)
	a = m.M
	h = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	h = l0
	goto b
I:
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if T&64 != 0 {
		Y = 127
		goto J
	}
	U = 2
	V = int32(uint32(T)>>(uint(U)%32)) & 7
	if V == U {
		goto K
	}
	W = 1114111
L:
	if V == 1 {
		goto M
	}
	X = W
N:
	Y = X
J:
	g = Fn3041(m, S, Y)
	a = m.M
	if g != 0 {
		goto O
	}
	h = 0
	goto b
K:
	W = 65535
	goto L
M:
	X = 255
	goto N
O:
	Z = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Z&32 == 0 {
		goto P
	}
	if Z&64 != 0 {
		goto Q
	}
	aa = 28
R:
	ab = g + aa
S:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t&32 == 0 {
		goto T
	}
	if t&64 != 0 {
		goto U
	}
	ac = 28
V:
	ad = l0 + ac
W:
	ae = int32(uint32(t)>>2) & 7 * S
	if ae == 0 {
		goto X
	}
	base.MemoryCopy(m, ab, ad, ae)
X:
	h = g
	goto b
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ab = aJ
	goto S
Q:
	aa = 20
	goto R
T:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ad = aK
	goto W
U:
	ac = 20
	goto V
}
func Fn3270(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, ac, c, ad, l, ae, af, ag, d, ah, ai, aj, y, ak, z, h int32
	var A, B, C, D, al, E, F, am, G, H, an, q, ao, ap, r, I int32
	var i, J, K, L, N, aq, O, P, ar, Q, R, as, s, at, au, t int32
	var av, u, aw, S, v, T, ax, U, ay, V, b, az, n, o, aA, aB int32
	var j, aC, W, p, X, Y, f, aD, Z, aa, w, x, ab, k, g int32
	_, _, _ = ak, aC, aD
	e = 0
	ac = m.G0
	c = ac - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2147483647
	if uint32(l2+-1) < 3 {
		goto n
	}
	ad = Fn4244(m, 16945975, l2, 1, 3)
	a = m.M
	if ad == 0 {
		g = e
		goto a
	}
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	ae = *(*int32)(unsafe.Add(a, uint32(l+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae+87))))
	if af&16 != 0 {
		goto o
	}
	ag = m.G0
	d = ag - 16
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	if l != 20199788 {
		goto p
	}
	y = 16921210
q:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17003500
	*(*int32)(unsafe.Add(a, uint32(d))) = 16945975
	ak = Fn4102(m, ah, 16849158, d)
	a = m.M
	m.G0 = d + 16
	g = e
a:
	m.G0 = c + 16
	return g
o:
	z = 2147483647
	if l2 < 2 {
		u = z
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	A = c + 12
	if h == 20199788 {
		q = 1
		goto c
	}
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	C = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if C != 20190420 {
		goto f
	}
	D = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if 15 < uint32(D) {
		goto f
	}
	al = *(*int32)(unsafe.Add(a, uint32(h+12)))
	E = 1
	*(*int32)(unsafe.Add(a, uint32(A))) = al * (E - D&3)
	r = E
g:
	if r == 0 {
		g = e
		goto a
	}
	if l2 == 2 {
		u = z
		goto e
	}
	I = 8
	i = *(*int32)(unsafe.Add(a, uint32(l1+I)))
	J = c + I
	if i == 20199788 {
		s = 1
		goto d
	}
	K = *(*int32)(unsafe.Add(a, _consts[2]))
	L = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if L != 20190420 {
		goto h
	}
	N = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if 15 < uint32(N) {
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(i+12)))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = aq * (O - N&3)
	t = O
i:
	if t == 0 {
		g = e
		goto a
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+8))
	u = av
e:
	aw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	S = -1
	v = Fn3156(m, l0, l, aw, u, S)
	a = m.M
	if S < v {
		goto r
	}
	T = 0
	ax = *(*int32)(unsafe.Add(a, _consts[2]))
	U = *(*int32)(unsafe.Add(a, uint32(ax+88)))
	if U == T {
		V = T
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(U+4)))
	V = ay
s:
	if V != 0 {
		g = e
		goto a
	}
r:
	b = v | v>>31
	if 1029 < uint32(b+5) {
		goto t
	}
	k = b<<4 + 20253584
b:
	g = k
	goto a
p:
	ai = *(*int32)(unsafe.Add(a, uint32(l+4)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai+12)))
	y = aj
	goto q
j:
	ao = 0
	ap = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4114(m, B, ap, 16944509)
	a = m.M
	r = ao
	goto g
c:
	r = q
	goto g
f:
	F = *(*int32)(unsafe.Add(a, uint32(C+48)))
	if F == 0 {
		goto j
	}
	am = *(*int32)(unsafe.Add(a, uint32(F+132)))
	if am == 0 {
		goto j
	}
	G = Fn504(m, h, 0)
	a = m.M
	if G != -1 {
		goto k
	}
	H = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if H == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(H+4)))
	if an != 0 {
		q = 0
		goto c
	}
k:
	*(*int32)(unsafe.Add(a, uint32(A))) = G
	q = 1
	goto c
l:
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4114(m, K, au, 16944509)
	a = m.M
	t = at
	goto i
d:
	t = s
	goto i
h:
	P = *(*int32)(unsafe.Add(a, uint32(L+48)))
	if P == 0 {
		goto l
	}
	ar = *(*int32)(unsafe.Add(a, uint32(P+132)))
	if ar == 0 {
		goto l
	}
	Q = Fn504(m, i, 0)
	a = m.M
	if Q != -1 {
		goto m
	}
	R = *(*int32)(unsafe.Add(a, uint32(K+88)))
	if R == 0 {
		goto m
	}
	as = *(*int32)(unsafe.Add(a, uint32(R+4)))
	if as != 0 {
		s = 0
		goto d
	}
m:
	*(*int32)(unsafe.Add(a, uint32(J))) = Q
	s = 1
	goto d
t:
	if 2147483646 < uint32(b+1073741823) {
		goto u
	}
	az = 0
	n = *(*int32)(unsafe.Add(a, _consts[14]))
	o = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30])))
	if o == az {
		goto v
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[30]))) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[31]))) = aB + -1
	Fn2196(m, o)
	a = m.M
	p = o
w:
	X = b >> 31
	*(*int32)(unsafe.Add(a, uint32(p+12))) = b ^ X - X
	Y = 8
	*(*int32)(unsafe.Add(a, uint32(p+Y))) = int32(uint32(b)>>30)&2 | Y
	k = p
	goto b
u:
	f = Fn2371(m, 20)
	a = m.M
	if f != 0 {
		goto x
	}
	aD = Fn4136(m)
	a = m.M
	k = 0
	goto b
v:
	j = Fn2371(m, 16)
	a = m.M
	if j == 0 {
		aC = Fn4136(m)
		a = m.M
		k = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(j+4))) = 20190420
	W = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < W {
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = W + 1
y:
	Fn2196(m, j)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j+8))) = 1
	p = j
	goto w
x:
	Z = b >> 31
	*(*int32)(unsafe.Add(a, uint32(f+4))) = 20190420
	aa = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < aa {
		goto z
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = aa + 1
z:
	Fn2196(m, f)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(f+8))) = int32(uint32(b)>>30)&2 | 16
	w = f + 12
	x = b ^ Z - Z
A:
	*(*int32)(unsafe.Add(a, uint32(w))) = x & 1073741823
	ab = int32(uint32(x) >> 30)
	if ab != 0 {
		w = w + 4
		x = ab
		goto A
	}
	k = f
	goto b
}
func Fn3272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var af, d, ag, ah, b, ai, aj, ak, j, al, u, v, w, x, am, o int32
	var p, y, an, k, z, A, ao, B, l, C, D, E, ap, F, aq, G int32
	var q, H, c, ar, I, n, J, as, at, au, av, aw, ax, ay, az, e int32
	var r, K, aA, aB, aC, L, aD, aE, aF, N, aG, O, aH, f, s, P int32
	var Q, R, aI, S, T, U, V, W, X, Y, g, Z, aa, aJ, ab, t int32
	var ac, aK, ad, ae, h, aL, aM, i int32
	_ = aw
	af = m.G0
	d = af - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 32
	if uint32(l2+-1) < 2 {
		goto e
	}
	ag = Fn4244(m, 16787863, l2, 1, 2)
	a = m.M
	if ag != 0 {
		goto e
	}
	i = 0
a:
	m.G0 = d + 16
	return i
e:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	b = Fn506(m, ah)
	a = m.M
	if b == 0 {
		goto l
	}
	if b != 0 {
		goto m
	}
	Fn4146(m, 16961948, 714)
	a = m.M
f:
	B = -1
n:
	l = B
g:
	C = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < C {
		goto h
	}
	D = C + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = D
	if D != 0 {
		goto h
	}
	Fn2143(m, b)
	a = m.M
h:
	if l != -1 {
		q = l
		goto i
	}
l:
	E = 0
	ap = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(ap+88)))
	if F == E {
		G = E
		goto o
	}
	aq = *(*int32)(unsafe.Add(a, uint32(F+4)))
	G = aq
o:
	if G == 0 {
		goto p
	}
	i = 0
	goto a
i:
	if l2 < 2 {
		goto j
	}
	H = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+H)))
	ar = m.G0
	I = 16
	n = ar - I
	m.G0 = n
	J = *(*int32)(unsafe.Add(a, uint32(c+H)))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(J+87))))
	if as&I != 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(J+12)))
	*(*int32)(unsafe.Add(a, uint32(n))) = at
	au = 0
	av = *(*int32)(unsafe.Add(a, _consts[5]))
	aw = Fn4102(m, av, 16856627, n)
	a = m.M
	s = au
k:
	m.G0 = n + 16
	if s != 0 {
		goto j
	}
	i = 0
	goto a
m:
	ai = *(*int32)(unsafe.Add(a, uint32(b+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&1 == 0 {
		ak = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, ak, 16952475)
		a = m.M
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if !(15 < uint32(j)) {
		al = *(*int32)(unsafe.Add(a, uint32(b+12)))
		l = al * (1 - j&3)
		goto g
	}
	u = 3
	v = int32(uint32(j) >> (uint(u) % 32))
	w = j & u
	x = v<<2 + b
	am = *(*int32)(unsafe.Add(a, uint32(x+8)))
	o = am
	p = x + 4
	y = v + -1
r:
	if 3 < uint32(o) {
		goto d
	}
	an = *(*int32)(unsafe.Add(a, uint32(p)))
	k = an | o<<30
	z = y + -1
	if 0 < z {
		o = k
		p = p + -4
		y = z
		goto r
	}
	if k < 0 {
		goto s
	}
	l = k * (1 - w)
	goto g
d:
	ao = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, ao, 16803312)
	a = m.M
	goto f
s:
	if uint32(w) < 2 {
		goto d
	}
	A = -2147483648
	if k == A {
		B = A
		goto n
	}
	goto d
p:
	q = -1
	goto i
j:
	P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if P < q {
		goto t
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Q != 20226624 {
		goto u
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	if R <= 1073741823 {
		goto v
	}
	h = l0
b:
	i = h
	goto a
q:
	ax = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if ax != 1 {
		ay = 0
		az = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, az, 16901444)
		a = m.M
		s = ay
		goto k
	}
	e = *(*int32)(unsafe.Add(a, uint32(c+16)))
	r = e & 32
	switch int32(uint32(e)>>2)&7 + -1 {
	case 0:
		goto w
	case 1:
		goto x
	default:
	}
	if r == 0 {
		goto y
	}
	if e&64 != 0 {
		goto z
	}
	N = 28
A:
	O = c + N
B:
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	f = aH
c:
	*(*int32)(unsafe.Add(a, uint32(d+12))) = f
	s = 1
	goto k
x:
	if r == 0 {
		goto C
	}
	if e&64 != 0 {
		goto D
	}
	L = 28
E:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(c+L))))
	f = aD
	goto c
w:
	if r == 0 {
		goto F
	}
	if e&64 != 0 {
		goto G
	}
	K = 28
H:
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(c+K))))
	f = aA
	goto c
F:
	aB = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	f = aC
	goto c
G:
	K = 20
	goto H
C:
	aE = *(*int32)(unsafe.Add(a, uint32(c+28)))
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	f = aF
	goto c
D:
	L = 20
	goto E
y:
	aG = *(*int32)(unsafe.Add(a, uint32(c+28)))
	O = aG
	goto B
z:
	N = 20
	goto A
t:
	aL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aM = Fn3259(m, l0, q-P, 0, aL)
	a = m.M
	i = aM
	goto a
u:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if aI&16 != 0 {
		goto I
	}
	Fn4146(m, 16962116, 2441)
	a = m.M
	h = 0
	goto b
v:
	*(*int32)(unsafe.Add(a, uint32(l0))) = R + 1
	h = l0
	goto b
I:
	S = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	T = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if T&64 != 0 {
		Y = 127
		goto J
	}
	U = 2
	V = int32(uint32(T)>>(uint(U)%32)) & 7
	if V == U {
		goto K
	}
	W = 1114111
L:
	if V == 1 {
		goto M
	}
	X = W
N:
	Y = X
J:
	g = Fn3041(m, S, Y)
	a = m.M
	if g != 0 {
		goto O
	}
	h = 0
	goto b
K:
	W = 65535
	goto L
M:
	X = 255
	goto N
O:
	Z = *(*int32)(unsafe.Add(a, uint32(g+16)))
	if Z&32 == 0 {
		goto P
	}
	if Z&64 != 0 {
		goto Q
	}
	aa = 28
R:
	ab = g + aa
S:
	t = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if t&32 == 0 {
		goto T
	}
	if t&64 != 0 {
		goto U
	}
	ac = 28
V:
	ad = l0 + ac
W:
	ae = int32(uint32(t)>>2) & 7 * S
	if ae == 0 {
		goto X
	}
	base.MemoryCopy(m, ab, ad, ae)
X:
	h = g
	goto b
P:
	aJ = *(*int32)(unsafe.Add(a, uint32(g+28)))
	ab = aJ
	goto S
Q:
	aa = 20
	goto R
T:
	aK = *(*int32)(unsafe.Add(a, uint32(l0+28)))
	ad = aK
	goto W
U:
	ac = 20
	goto V
}
func Fn3348(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, h, r, s, t, u, i, e, j, k, v, l, w, f, c, x int32
	var g, n, d, o, p, q int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 20199788 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+4)))
	r = *(*int32)(unsafe.Add(a, uint32(h+84)))
	if -1 < r {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+84))))
	if s&2 == 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, _consts[14]))
	u = *(*int32)(unsafe.Add(a, uint32(b+180)))
	i = u + -1
	e = t + i*28
	j = e + 91548
	if 10 < uint32(i) {
		goto d
	}
	k = e + 97240
e:
	v = *(*int32)(unsafe.Add(a, uint32(e)+uint32(_consts[29])))
	if v == b {
		goto f
	}
	l = k
g:
	f = l + 24
h:
	c = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	x = *(*int32)(unsafe.Add(a, uint32(f)))
	if x != l0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = c
i:
	*(*int32)(unsafe.Add(a, uint32(l0+8))) = 20199788
	g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	if g == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(g+24))) = c
j:
	if c == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c+20))) = g
k:
	*(*int64)(unsafe.Add(a, uint32(l0+20))) = 0
c:
	n = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(n)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = o
	if d == o {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < p {
		goto a
	}
	q = p + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = q
	if q != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
a:
	return 0
b:
	w = *(*int32)(unsafe.Add(a, uint32(h+104)))
	f = b + w
	goto h
d:
	k = j
	goto e
f:
	l = j
	goto g
}
func Fn3707(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var w, f, x, h, y, e, i, j, k, z, A, B, C, b, c, l int32
	var n, o, p, q, r, g, s, D, t, E, u, v, d int32
	_ = C
	w = m.G0
	f = w - 16
	m.G0 = f
	if uint32(l2+-1) < 2 {
		goto b
	}
	x = Fn4244(m, 16787491, l2, 1, 2)
	a = m.M
	if x != 0 {
		goto b
	}
	d = 0
a:
	m.G0 = f + 16
	return d
b:
	h = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l2 < 2 {
		e = 0
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	e = y
c:
	i = *(*int32)(unsafe.Add(a, uint32(h+4)))
	j = *(*int32)(unsafe.Add(a, uint32(i+40)))
	if j == 0 {
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(j+8)))
	if k != 0 {
		goto e
	}
d:
	z = *(*int32)(unsafe.Add(a, uint32(i+12)))
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[5]))
	C = Fn4102(m, B, 16862708, f)
	a = m.M
	d = A
	goto a
e:
	b = m.T0[k].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	if b == 0 {
		d = 0
		goto a
	}
	if e == 0 {
		d = b
		goto a
	}
	c = Fn4219(m, 20188032)
	a = m.M
	if c == 0 {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = l + 1
g:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = b
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = n + 1
h:
	o = *(*int32)(unsafe.Add(a, _consts[14]))
	p = *(*int32)(unsafe.Add(a, uint32(o+3836)))
	q = p + 4
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	g = c + -8
	*(*int32)(unsafe.Add(a, uint32(r))) = g
	s = c + -4
	D = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = r | D&3
	*(*int32)(unsafe.Add(a, uint32(c+12))) = e
	t = o + 3824
	E = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = E + 1
	*(*int32)(unsafe.Add(a, uint32(g))) = p
	*(*int32)(unsafe.Add(a, uint32(q))) = g
f:
	u = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < u {
		d = c
		goto a
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = v
	if v != 0 {
		d = c
		goto a
	}
	Fn2143(m, b)
	a = m.M
	d = c
	goto a
}
func Fn3717(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, L, q, b, N, k, r, O, P, Q, R, f, S, h, s, t int32
	var d, e, T, U, u, V, W, X, Y, Z, aa, v, w, l, x, y int32
	var z, n, o, ab, ac, A, B, g, C, ad, ae, D, c, E, af, ag int32
	var F, ah, G, p, ai, H, i, I, aj, ak, J, al, am, an, K int32
	j = 0
	L = m.G0
	q = 16
	b = L - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	N = m.G0
	k = N - q
	m.G0 = k
	r = 4
	O = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O+87))))
	if P&r != 0 {
		goto f
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, R, 16925457)
	a = m.M
	g = Q
b:
	m.G0 = k + 16
	if g == 0 {
		K = j
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if C != 0 {
		goto h
	}
	ad = 0
	ae = *(*int32)(unsafe.Add(a, _consts[2]))
	D = *(*int32)(unsafe.Add(a, uint32(ae+56)))
	if D == ad {
		goto c
	}
	c = D
i:
	E = int32(*(*int8)(unsafe.Add(a, uint32(c+38))))
	if 2 < E {
		goto d
	}
	if E != 1 {
		goto j
	}
	p = c
e:
	if p == 0 {
		goto k
	}
	ai = Fn3777(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ai
a:
	an = *(*int32)(unsafe.Add(a, uint32(b)+8))
	K = an
g:
	m.G0 = b + 16
	return K
f:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = b
	f = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	S = Fn4244(m, 16811968, f, j, 1)
	a = m.M
	if S == 0 {
		g = 0
		goto b
	}
	h = 1
	if f < h {
		g = h
		goto b
	}
	s = f & 3
	if uint32(f) < 4 {
		x = 0
		y = b
		goto l
	}
	t = 0
	d = l1 + 28
	e = b
m:
	T = *(*int32)(unsafe.Add(a, uint32(e)))
	U = *(*int32)(unsafe.Add(a, uint32(d+-12)))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	u = 4
	V = *(*int32)(unsafe.Add(a, uint32(e+u)))
	W = *(*int32)(unsafe.Add(a, uint32(d+-8)))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(e+8)))
	Y = *(*int32)(unsafe.Add(a, uint32(d+-4)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	Z = *(*int32)(unsafe.Add(a, uint32(e+12)))
	aa = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	v = 16
	w = e + v
	l = t + u
	if f&2147483644 != l {
		t = l
		d = d + v
		e = w
		goto m
	}
	if s == 0 {
		g = h
		goto b
	}
	x = l
	y = w
l:
	z = s
	n = x<<2 + l1 + 16
	o = y
n:
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	ac = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	A = 4
	B = z + -1
	if B != 0 {
		z = B
		n = n + A
		o = o + A
		goto n
	}
	g = h
	goto b
h:
	al = Fn2157(m, C, 20279056, b+8)
	a = m.M
	if al != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, am, 16914129)
	a = m.M
	goto a
k:
	H = *(*int32)(unsafe.Add(a, _consts[2]))
	i = Fn3779(m, H)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	if i != 0 {
		goto o
	}
	I = *(*int32)(unsafe.Add(a, uint32(H+88)))
	if I == 0 {
		goto p
	}
	aj = *(*int32)(unsafe.Add(a, uint32(I+4)))
	if aj != 0 {
		goto a
	}
p:
	ak = Fn3777(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ak
	goto a
c:
	p = 0
	goto e
d:
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if G != 0 {
		c = G
		goto i
	}
	goto c
j:
	af = *(*int32)(unsafe.Add(a, uint32(c+28)))
	ag = *(*int32)(unsafe.Add(a, uint32(c)))
	F = ag & -2
	ah = *(*int32)(unsafe.Add(a, uint32(F+120)))
	if uint32(af) < uint32(F+ah<<1+128) {
		goto d
	}
	p = c
	goto e
o:
	J = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < J {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = J + 1
	goto a
}
func Fn3735(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var h, t, u, i, v, w, c, j, x, k, l, d, b, n, y, z int32
	var o, f, A, B, g, p, C, q, e, r, s int32
	h = l0 + 64
	t = *(*int32)(unsafe.Add(a, uint32(h)))
	if t != l1 {
	} else {
		u = *(*int32)(unsafe.Add(a, uint32(l0+56)))
		*(*int32)(unsafe.Add(a, uint32(h))) = u
		i = l0 + 68
		v = *(*int32)(unsafe.Add(a, uint32(i)))
		*(*int32)(unsafe.Add(a, uint32(i))) = v + 1
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(l1+38))))
	if w != 0 {
		B = 5
		*(*uint8)(unsafe.Add(a, uint32(l1+-1))) = uint8(B)
		g = 0
		*(*int32)(unsafe.Add(a, uint32(l1+4))) = g
		p = l1 + -12
		C = *(*int32)(unsafe.Add(a, uint32(p)))
		*(*int32)(unsafe.Add(a, uint32(p))) = g
		*(*int32)(unsafe.Add(a, uint32(l0+92))) = C
		Fn4187(m, l1)
		a = m.M
		q = l1 + -16
		e = *(*int32)(unsafe.Add(a, uint32(q)))
		if e == g {
		} else {
			*(*int32)(unsafe.Add(a, uint32(q))) = 0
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
		*(*int32)(unsafe.Add(a, uint32(l0+812))) = 0
		return
	}
	Fn4187(m, l1)
	a = m.M
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = 1
	*(*int32)(unsafe.Add(a, uint32(l1))) = j
	if c&j != 0 {
	} else {
		x = *(*int32)(unsafe.Add(a, uint32(c)))
		k = x + -1
		*(*int32)(unsafe.Add(a, uint32(c))) = k
		if k != 0 {
		} else {
			Fn2143(m, c)
			a = m.M
		}
	}
	l = l0 + 160
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if l1 != d+12 {
		*(*int32)(unsafe.Add(a, uint32(l0+164))) = l1
	} else {
		b = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(l))) = b
		n = 0
		*(*int32)(unsafe.Add(a, uint32(d))) = n
		y = *(*int32)(unsafe.Add(a, uint32(b+4)))
		*(*int32)(unsafe.Add(a, uint32(l0+168))) = b + y
		z = *(*int32)(unsafe.Add(a, uint32(b+8)))
		*(*int32)(unsafe.Add(a, uint32(l0+164))) = b + z<<2 + 12
		o = l0 + 172
		f = *(*int32)(unsafe.Add(a, uint32(o)))
		if f == n {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(f+4)))
			Fn2356(m, f, A)
			a = m.M
		}
		*(*int32)(unsafe.Add(a, uint32(o))) = d
	}
	return
}
func Fn3787(m *base.Module, l0 int32) int32 {
	a := m.M
	var j, w, b, c, k, x, e, l, y, z, n, A, o, p, B, g int32
	var q, f, r, s, d, t, u, C, h, D, E, F, v, i, G, H int32
	var I int32
	_ = G
	j = 0
	w = m.G0
	b = w - 112
	m.G0 = b
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	k = *(*int32)(unsafe.Add(a, uint32(c+788)))
	if uint32(k) <= uint32(b) {
		h = j
		goto c
	}
	if uint32(b) < uint32(k+-16384) {
		h = j
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(c+792)))
	if uint32(b) < uint32(x) {
		goto d
	}
	e = c + 44
	l = *(*int32)(unsafe.Add(a, uint32(e)))
	if l != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 1
	y = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0
	z = base.I32_div_s(y-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = z
	n = 0
	A = *(*int32)(unsafe.Add(a, _consts[15]))
	o = 16
	p = b + o
	B = m.G0
	g = B - o
	m.G0 = g
	q = c + 88
	f = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = n
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = p
	if f == n {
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
	d = Fn3063(m, 16858369, p)
	a = m.M
	if d == 0 {
		goto b
	}
	Fn4106(m, c, A, d)
	a = m.M
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < t {
		goto b
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = u
	if u != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
b:
	m.G0 = g + 16
	C = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = C + -1
e:
	h = base.B2i32(l == 0)
c:
	m.G0 = b + 112
	return h
d:
	D = *(*int32)(unsafe.Add(a, uint32(c+784)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	E = base.I32_div_s(D-b, int32(1024))
	*(*int32)(unsafe.Add(a, uint32(b))) = E
	F = m.G0
	v = 16
	i = F - v
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = b
	G = Fn12660(m, b+32, 80, 16858325, b)
	a = m.M
	m.G0 = i + v
	H = *(*int32)(unsafe.Add(a, _consts[70]))
	I = Fn12624(m, H)
	a = m.M
	Fn4722(m, I, 1, 16894494, b+32, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn3849(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var ac, f, y, z, ad, ae, g, af, d, A, ag, B, C, n, D, ah int32
	var o, E, p, F, ai, j, q, G, H, I, J, c, K, L, aj, r int32
	var s, t, N, b, ak, i, al, h, am, O, k, P, Q, an, R, S int32
	var T, U, V, ao, W, e, X, u, v, ap, aq, Y, ar, Z, aa, l int32
	var w, ab, x int32
	var as, at, au, av, aw int64
	_, _, _, _ = ak, al, am, an
	ac = m.G0
	f = ac - 16
	m.G0 = f
	y = -1
	z = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	ad = *(*int32)(unsafe.Add(a, uint32(z+8)))
	ae = *(*int32)(unsafe.Add(a, uint32(z)))
	g = Fn4996(m, ad, ae, l4)
	a = m.M
	if g == 0 {
		x = y
		goto b
	}
	af = m.G0
	d = af - 16
	m.G0 = d
	A = -1
	ag = Fn1798(m, l3, g, d+12)
	a = m.M
	if ag < 0 {
		c = A
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if B != 0 {
		goto g
	}
	C = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	n = Fn1669(m, C)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	if n == 0 {
		c = A
		goto a
	}
	D = -1
	ah = Fn1806(m, l3, g, n)
	a = m.M
	if D < ah {
		j = C
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(d)+12))
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < E {
		c = D
		goto a
	}
	p = -1
	F = E + p
	*(*int32)(unsafe.Add(a, uint32(o))) = F
	if F == 0 {
		I = o
		J = p
		goto d
	}
	c = p
a:
	m.G0 = d + 16
	K = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < K {
		goto e
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = L
	if L != 0 {
		goto e
	}
	Fn2143(m, g)
	a = m.M
e:
	if c < 0 {
		x = y
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	r = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	as = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(f))) = at
	s = -1
	t = 95
	N = base.B2i32(l2 == s)
	if l2 == s {
		goto h
	}
	b = l2
i:
	ak = base.B2i32(b == -2)
	if b == -2 {
		goto j
	}
	i = b
k:
	al = base.B2i32(i == -3)
	if i == -3 {
		goto l
	}
	h = i
m:
	am = base.B2i32(h == -4)
	if h == -4 {
		goto n
	}
	O = h
o:
	k = 2
	if h == -4 {
		goto p
	}
	P = N | base.B2i32(l2 == 79)
q:
	if i == -3 {
		goto r
	}
	Q = P
s:
	an = base.B2i32(b == 95)
	if b == 95 {
		goto t
	}
	R = Q
u:
	if b == -2 {
		goto v
	}
	S = R
w:
	if b == 95 {
		goto x
	}
	T = N
y:
	if b == -2 {
		goto z
	}
	U = T
A:
	if h == -4 {
		goto B
	}
	V = U
C:
	ao = m.G0
	W = 16
	e = ao - W
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 429496729644
	X = r + 8
	au = *(*int64)(unsafe.Add(a, uint32(X)))
	*(*int64)(unsafe.Add(a, uint32(e))) = au
	u = -1
	v = r + W
	ap = *(*int32)(unsafe.Add(a, uint32(v)))
	aq = Fn3827(m, e, ap+1)
	a = m.M
	if aq == u {
		w = u
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	ar = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(r+12))) = ar
	Z = *(*int32)(unsafe.Add(a, uint32(v)))
	aa = Z + 1
	*(*int32)(unsafe.Add(a, uint32(v))) = aa
	if aa == 0 {
		w = u
		goto f
	}
	l = Y + Z*44
	*(*int32)(unsafe.Add(a, uint32(l))) = O
	*(*int32)(unsafe.Add(a, uint32(l+4))) = int32(int64(c<<(uint(S)%32)) | int64(V))
	av = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(l+8))) = av
	aw = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(l+16))) = aw
	w = 0
f:
	m.G0 = e + 16
	if w == -1 {
		goto D
	}
	ab = 0
E:
	x = ab
b:
	m.G0 = f + 16
	return x
d:
	Fn2143(m, I)
	a = m.M
	c = J
	goto a
c:
	q = *(*int32)(unsafe.Add(a, uint32(d)+12))
	G = *(*int32)(unsafe.Add(a, uint32(q)))
	if G <= 1073741823 {
		goto F
	}
	c = j
	goto a
g:
	ai = Fn1653(m, B)
	a = m.M
	j = ai
	goto c
F:
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = H
	if H != 0 {
		c = j
		goto a
	}
	I = q
	J = j
	goto d
h:
	b = 79
	goto i
j:
	i = t
	goto k
l:
	h = t
	goto m
n:
	O = t
	goto o
p:
	P = k
	goto q
r:
	Q = k
	goto s
t:
	R = k
	goto u
v:
	S = k
	goto w
x:
	T = 2
	goto y
z:
	U = 3
	goto A
B:
	V = 1
	goto C
D:
	ab = s
	goto E
}
func Fn4014(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var F, d, e, k, b, r, G, h, H, i, I, s, j, J, l, c int32
	var t, u, v, w, n, x, y, z, o, A, B, K, f, C, L, N int32
	var p, O, P, Q, g, D, E, q int32
	_, _ = P, Q
	F = m.G0
	d = F - 16
	m.G0 = d
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	if l2 == 0 {
		goto d
	}
	e = Fn2151(m, l2)
	a = m.M
	if e != 0 {
		goto g
	}
	q = -1
e:
	m.G0 = d + 16
	return q
d:
	q = 0
	goto e
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	k = 0
	b = Fn3113(m, e, d+12)
	a = m.M
	if b == k {
		g = k
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if b&3 == 0 {
		c = b
		goto a
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if G != 0 {
		goto h
	}
	C = b - b
i:
	if r == C {
		goto j
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, N, 16868386)
	a = m.M
	g = L
c:
	D = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < D {
		goto f
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = E
	if E != 0 {
		goto f
	}
	Fn2143(m, e)
	a = m.M
f:
	if g != 0 {
		goto k
	}
	q = -1
	goto e
j:
	p = Fn2357(m, r+1)
	a = m.M
	if p != 0 {
		goto l
	}
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	P = Fn1131(m, O)
	a = m.M
	g = k
	goto c
b:
	C = f - b
	goto i
a:
	t = c + -5
	u = c + -4
m:
	v = 4
	w = t + v
	n = u + v
	x = *(*int32)(unsafe.Add(a, uint32(n)))
	y = -2139062144
	if (16843008-x|x)&y == y {
		t = w
		u = n
		goto m
	}
	z = w
	o = n
n:
	A = 1
	B = z + A
	K = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if K != 0 {
		z = B
		o = o + A
		goto n
	}
	f = B
	goto b
h:
	h = b + 1
	if h&3 == 0 {
		c = h
		goto a
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if H == 0 {
		f = h
		goto b
	}
	i = b + 2
	if i&3 == 0 {
		c = i
		goto a
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if I == 0 {
		f = i
		goto b
	}
	s = 3
	j = b + s
	if j&s == 0 {
		c = j
		goto a
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if J == 0 {
		f = j
		goto b
	}
	l = b + 4
	if l&3 != 0 {
		f = l
		goto b
	}
	c = l
	goto a
l:
	Q = Fn12679(m, p, b)
	a = m.M
	g = p
	goto c
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
	goto d
}
func Fn4026(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Z, h, aa, x, ab, u, i, y, z, A, ac, d, o, ad, ae, af int32
	var ag, p, ah, ai, aj, ak, B, al, am, C, an, ao, D, ap, aq, ar int32
	var as, e, E, b, F, G, at, au, H, av, f, q, I, j, aw, ax int32
	var r, J, K, L, N, O, v, P, ay, az, s, c, t, k, Q, R int32
	var S, w, T, aA, aB, aC, aD, aE, aF, U, l, V, W, X, Y, n int32
	var g int32
	_, _, _ = ag, ak, aD
	Z = m.G0
	h = Z - 16
	m.G0 = h
	aa = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if aa == 20185808 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = l1
	x = 0
	ab = m.G0
	u = ab - 16
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = h
	i = Fn3063(m, 16982187, h)
	a = m.M
	if i == x {
		goto d
	}
	Fn4023(m, l0, x, 0, i)
	a = m.M
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < y {
		goto d
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = z
	if z != 0 {
		goto d
	}
	Fn2143(m, i)
	a = m.M
d:
	m.G0 = u + 16
	g = -1
a:
	m.G0 = h + 16
	return g
k:
	A = -1
	ac = m.G0
	d = ac - 32
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if o == 0 {
		goto h
	}
	ad = *(*int32)(unsafe.Add(a, uint32(o+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&32 != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = o
	af = *(*int32)(unsafe.Add(a, _consts[5]))
	ag = Fn4107(m, l0, af, 16982713, d+16)
	a = m.M
	e = -1
b:
	m.G0 = d + 32
	if -1 < e {
		goto l
	}
	E = l0 + 88
	b = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = 0
	F = 16929580
	G = Fn12684(m, F)
	a = m.M
	if -1 < G {
		goto m
	}
	at = 0
	au = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, au, 16901505)
	a = m.M
	f = at
n:
	if f == 0 {
		goto e
	}
	q = Fn4109(m, l0)
	a = m.M
	I = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if I != -5524 {
		goto o
	}
	Fn4126(m)
	a = m.M
p:
	ax = *(*int32)(unsafe.Add(a, _consts[5]))
	r = ax
f:
	Fn4106(m, l0, r, f)
	a = m.M
	Fn4129(m, l0, q)
	a = m.M
	if b == 0 {
		goto q
	}
	J = Fn4109(m, l0)
	a = m.M
	K = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < K {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = K + 1
r:
	Fn1101(m, J, b)
	a = m.M
	Fn4099(m, l0, J)
	a = m.M
q:
	L = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < L {
		goto e
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = N
	if N != 0 {
		goto e
	}
	Fn2143(m, f)
	a = m.M
e:
	O = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < O {
		g = A
		goto a
	}
	v = -1
	P = O + v
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	if P != 0 {
		g = v
		goto a
	}
	Fn2143(m, b)
	a = m.M
	g = v
	goto a
l:
	ay = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	az = m.G0
	s = az - 16
	m.G0 = s
	c = Fn4623(m, ay, 6)
	a = m.M
	if c != 0 {
		goto s
	}
	t = Fn4109(m, l0)
	a = m.M
	k = Fn3051(m, 16953505)
	a = m.M
	if k == 0 {
		goto g
	}
	Fn4023(m, l0, t, 0, k)
	a = m.M
	Q = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = R
	if R != 0 {
		goto g
	}
	Fn2143(m, k)
	a = m.M
g:
	S = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1073741823 < S {
		n = -1
		goto c
	}
	w = -1
	T = S + w
	*(*int32)(unsafe.Add(a, uint32(t))) = T
	if T == 0 {
		X = w
		Y = t
		goto i
	}
	n = w
c:
	m.G0 = s + 16
	if n < 0 {
		g = A
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2+16))) = 1757
	g = 0
	goto a
h:
	p = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if p == 0 {
		goto t
	}
	ah = *(*int32)(unsafe.Add(a, uint32(p+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(ah+87))))
	if ai&32 == 0 {
		*(*int32)(unsafe.Add(a, uint32(d))) = p
		aj = *(*int32)(unsafe.Add(a, _consts[5]))
		ak = Fn4107(m, l0, aj, 16982689, d)
		a = m.M
		e = -1
		goto b
	}
t:
	B = *(*int32)(unsafe.Add(a, uint32(l1+28)))
	if B == 0 {
		goto u
	}
	al = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if !(al < 1) {
		am = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4114(m, l0, am, 16949165)
		a = m.M
		e = -1
		goto b
	}
u:
	C = *(*int32)(unsafe.Add(a, uint32(l1+32)))
	if C == 0 {
		goto v
	}
	an = Fn1847(m, C)
	a = m.M
	if !(an < 1) {
		ao = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4114(m, l0, ao, 16949157)
		a = m.M
		e = -1
		goto b
	}
v:
	D = *(*int32)(unsafe.Add(a, uint32(l1+36)))
	if D == 0 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(D+8)))
	if !(ap < 1) {
		aq = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4114(m, l0, aq, 16949458)
		a = m.M
		e = -1
		goto b
	}
w:
	ar = *(*int32)(unsafe.Add(a, uint32(l1+24)))
	as = Fn940(m, l0, ar, 0, o, p)
	a = m.M
	e = as >> 31
	goto b
m:
	H = 0
	av = Fn3049(m, F, G, 1, H, H)
	a = m.M
	f = av
	goto n
o:
	j = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[71])))
	if j == 0 {
		goto p
	}
	if q == 0 {
		r = j
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if aw != j {
		r = j
		goto f
	}
	Fn4099(m, l0, q)
	a = m.M
	r = j
	goto f
i:
	Fn2143(m, Y)
	a = m.M
	n = X
	goto c
s:
	aA = *(*int32)(unsafe.Add(a, uint32(c+4)))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+87))))
	if aB&8 != 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(s))) = c
	aC = *(*int32)(unsafe.Add(a, _consts[5]))
	aD = Fn4102(m, aC, 16982137, s)
	a = m.M
	l = -1
j:
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < V {
		n = l
		goto c
	}
	W = V + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = W
	if W != 0 {
		n = l
		goto c
	}
	X = l
	Y = c
	goto i
x:
	aE = Fn4020(m, l0, c, 8, 1756, l2)
	a = m.M
	if !(0 <= aE) {
		l = -1
		goto j
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aF != 0 {
		goto y
	}
	U = -1
z:
	l = U
	goto j
y:
	U = 0
	goto z
}
func Fn4063(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var A, e, i, j, k, B, C, l, D, b, n, E, c, o, f, p int32
	var g, F, G, H, q, r, I, d, s, t, u, v, w, x, h, y int32
	var J, z int32
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	if !(1 <= A) {
		return 0
	}
	e = l0 + 16
	i = 0
f:
	j = *(*int32)(unsafe.Add(a, uint32(e+-4)))
	k = Fn12684(m, j)
	a = m.M
	if -1 < k {
		goto g
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, C, 16901505)
	a = m.M
	b = B
h:
	if b == 0 {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	E = *(*int32)(unsafe.Add(a, uint32(n+16)))
	c = m.T0[E].(func(*base.Module, int32) int32)(m, n)
	a = m.M
	if c != 0 {
		goto i
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto a
	}
	f = -1
	p = o + f
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p == 0 {
		w = b
		x = f
		goto c
	}
	z = f
j:
	return z
a:
	z = -1
	goto j
k:
	return 0
g:
	l = 0
	D = Fn3049(m, j, k, 1, l, l)
	a = m.M
	b = D
	goto h
b:
	if h != 0 {
		goto a
	}
	y = i + 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y < J {
		e = e + 8
		i = y
		goto f
	}
	goto k
c:
	Fn2143(m, w)
	a = m.M
	h = x
	goto b
i:
	g = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(g+87))))
	if F&32 != 0 {
		goto l
	}
	if g == 20194384 {
		goto m
	}
	G = Fn2626(m, g, 20194384)
	a = m.M
	if G == 0 {
		goto n
	}
m:
	H = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, H, 16792923)
	a = m.M
	d = -1
d:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		goto e
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		h = d
		goto b
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v != 0 {
		h = d
		goto b
	}
	w = c
	x = d
	goto c
l:
	q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < q {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = q + 1
o:
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < r {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = r + 1
p:
	I = Fn1791(m, l1, b, c)
	a = m.M
	d = I
	goto d
n:
	Fn4146(m, 16961811, 2799)
	a = m.M
	d = -1
	goto d
}
func Fn4065(m *base.Module, l0 int32) {
	a := m.M
	var b, i, d, j, k, l, e, n, o, p, w, x, q, y, z, r int32
	var s, c, A, t, B, f, C, D, g, E, u, v int32
	var h int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	i = l0 + 24
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = k
	if k != 0 {
		goto a
	}
	Fn2143(m, d)
	a = m.M
a:
	l = l0 + 28
	e = *(*int32)(unsafe.Add(a, uint32(l)))
	if e == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	n = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < n {
		goto b
	}
	o = n + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = o
	if o != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
b:
	p = l0 + 20
	w = *(*int32)(unsafe.Add(a, uint32(p)))
	if w == 0 {
		goto c
	}
	x = *(*int32)(unsafe.Add(a, uint32(b+8)))
	*(*int32)(unsafe.Add(a, uint32(x+3704))) = 0
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
c:
	q = l0 + 8
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if y == z {
		goto d
	}
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = r
	Fn4759(m, b)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(q)))
	c = *(*int32)(unsafe.Add(a, _consts[2]))
	if c == r {
		goto e
	}
	A = *(*int32)(unsafe.Add(a, uint32(c+120)))
	if A == 0 {
		goto f
	}
	Fn4008(m, c)
	a = m.M
f:
	t = c + 16
	B = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = B & -17
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c+32))) = f
	*(*int32)(unsafe.Add(a, _consts[14])) = f
	*(*int32)(unsafe.Add(a, _consts[2])) = f
	C = *(*int32)(unsafe.Add(a, uint32(c+8)))
	Fn4268(m, C, c, f)
	a = m.M
e:
	if s == 0 {
		goto g
	}
	Fn4780(m, s)
	a = m.M
g:
	D = m.G0
	g = D - 16
	m.G0 = g
	if b == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	if b == E {
		goto i
	}
	u = 0
	Fn4762(m, b, u, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if b != v+114856 {
		goto j
	}
	base.MemoryCopy(m, b, int32(17485152), int32(840))
	*(*int32)(unsafe.Add(a, uint32(v+3700))) = b
k:
	m.G0 = g + 16
d:
	h = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = h
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	*(*int64)(unsafe.Add(a, uint32(l0))) = h
	return
i:
	*(*int32)(unsafe.Add(a, uint32(g))) = b
	Fn4737(m, 16915126, 16791537, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn4733(m, 16915126, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn2360(m, b)
	a = m.M
	goto k
}
func Fn4246(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var w, f, x, d, k, b, l, c, y, z, g, A, B, n, C, D int32
	var o, E, F, p, q, h, r, s, i, t, j, G, H, u, v, e int32
	w = m.G0
	f = w - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l5
	x = Fn4244(m, l2, l1, l3, l4)
	a = m.M
	if x != 0 {
		goto b
	}
	e = 0
a:
	m.G0 = f + 16
	return e
b:
	d = 1
	if l1 < d {
		e = d
		goto a
	}
	k = l1 & 3
	if uint32(l1) < 4 {
		r = 0
		s = l5
		goto c
	}
	b = l0
	l = 0
	c = l5
d:
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	z = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	g = 4
	A = *(*int32)(unsafe.Add(a, uint32(c+g)))
	B = *(*int32)(unsafe.Add(a, uint32(b+g)))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	n = 8
	C = *(*int32)(unsafe.Add(a, uint32(c+n)))
	D = *(*int32)(unsafe.Add(a, uint32(b+n)))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	o = 12
	E = *(*int32)(unsafe.Add(a, uint32(c+o)))
	F = *(*int32)(unsafe.Add(a, uint32(b+o)))
	*(*int32)(unsafe.Add(a, uint32(E))) = F
	p = 16
	q = c + p
	h = l + g
	if l1&2147483644 != h {
		b = b + p
		l = h
		c = q
		goto d
	}
	if k == 0 {
		e = d
		goto a
	}
	r = h
	s = q
c:
	i = l0 + r<<2
	t = k
	j = s
e:
	G = *(*int32)(unsafe.Add(a, uint32(j)))
	H = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	u = 4
	v = t + -1
	if v != 0 {
		i = i + u
		t = v
		j = j + u
		goto e
	}
	e = d
	goto a
}
func Fn4379(m *base.Module) int32 {
	a := m.M
	var d, p, g, h, K, L, q, e, r, s, t, u, j, v, N, w int32
	var O, b, x, y, k, l, z, P, Q, A, R, c, B, C, S, T int32
	var D, U, E, n, V, W, o, i, F, G, H, I, J, f int32
	d = 0
	p = 0
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72])))
	if h == p {
		goto h
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[72]))) = K
	L = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[73]))) = L + -1
	Fn2196(m, h)
	a = m.M
	e = h
i:
	*(*int32)(unsafe.Add(a, uint32(e+12))) = 0
	r = *(*int32)(unsafe.Add(a, _consts[14]))
	s = *(*int32)(unsafe.Add(a, uint32(r+3836)))
	t = s + 4
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	j = e + -8
	*(*int32)(unsafe.Add(a, uint32(u))) = j
	v = e + -4
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = u | N&3
	*(*int32)(unsafe.Add(a, uint32(e+16))) = d
	*(*int32)(unsafe.Add(a, uint32(e+8))) = d
	w = r + 3824
	O = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = O + 1
	*(*int32)(unsafe.Add(a, uint32(j))) = s
	*(*int32)(unsafe.Add(a, uint32(t))) = j
	b = e
j:
	if b == 0 {
		f = d
		goto a
	}
	x = *(*int32)(unsafe.Add(a, _consts[74]))
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if y == 0 {
		goto b
	}
	k = y
	l = x + 8
k:
	z = Fn12684(m, k)
	a = m.M
	if -1 < z {
		goto l
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, Q, 16901505)
	a = m.M
	c = P
m:
	if c != 0 {
		goto n
	}
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < B {
		f = d
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = C
	if C == 0 {
		goto c
	}
	f = d
a:
	return f
o:
	b = p
	goto j
h:
	q = Fn4219(m, 20188816)
	a = m.M
	if q == 0 {
		goto o
	}
	e = q
	goto i
b:
	f = b
	goto a
p:
	if 1073741823 < i {
		goto d
	}
	I = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = I
	if I != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
d:
	J = *(*int32)(unsafe.Add(a, uint32(l)))
	if J != 0 {
		k = J
		l = l + 8
		goto k
	}
	goto b
c:
	Fn2143(m, b)
	a = m.M
	return 0
n:
	if c == 0 {
		goto e
	}
	S = *(*int32)(unsafe.Add(a, uint32(b+4)))
	T = *(*int32)(unsafe.Add(a, uint32(S+84)))
	if T&33554432 == 0 {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = D + 1
q:
	U = *(*int32)(unsafe.Add(a, uint32(b+16)))
	E = b + 8
	n = *(*int32)(unsafe.Add(a, uint32(E)))
	if U <= n {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(E))) = n + 1
	V = *(*int32)(unsafe.Add(a, uint32(b+12)))
	*(*int32)(unsafe.Add(a, uint32(V+n<<2))) = c
	o = 0
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if -1 < o {
		goto p
	}
	if 1073741823 < i {
		goto g
	}
	F = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = F
	if F != 0 {
		goto g
	}
	Fn2143(m, c)
	a = m.M
g:
	G = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < G {
		f = d
		goto a
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = H
	if H != 0 {
		f = d
		goto a
	}
	goto c
l:
	A = 0
	R = Fn3049(m, k, z, 1, A, A)
	a = m.M
	c = R
	goto m
e:
	Fn4146(m, 16961758, 569)
	a = m.M
	o = -1
	goto f
r:
	W = Fn1565(m, b, c)
	a = m.M
	o = W
	goto f
}
func Fn4500(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	a := m.M
	var c, k, y, l, z, n, A, B, o, C, h, e, D, b, g, E int32
	var i, p, F, G, H, q, r, j, s, I, J, d, f, t, u, K int32
	var v, w, x int32
	_, _, _, _ = F, G, I, J
	c = *(*int32)(unsafe.Add(a, uint32(l0+l4*76+l5<<2)+uint32(_consts[75])))
	if c == 0 {
		goto b
	}
	k = l1 + 52
	y = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = l5
	l = l1 + 48
	z = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = z + 1
	n = *(*int32)(unsafe.Add(a, uint32(c+4)))
	A = int32(*(*uint8)(unsafe.Add(a, uint32(n+85))))
	if A&8 == 0 {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(n+28)))
	o = *(*int32)(unsafe.Add(a, uint32(c+B)))
	if o != 0 {
		goto f
	}
e:
	C = Fn849(m, l1, c, l2, l3&7, 0)
	a = m.M
	f = C
g:
	*(*int32)(unsafe.Add(a, uint32(l1+52))) = y
	t = -1
	u = l1 + 48
	K = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = K + t
	if f == 0 {
		x = t
		goto c
	}
	if f != 20238104 {
		goto h
	}
	return 1
c:
	return x
b:
	x = 0
	goto c
f:
	h = 0
	e = m.T0[o].(func(*base.Module, int32, int32, int32, int32) int32)(m, c, l2, l3, h)
	a = m.M
	D = m.G0
	b = D - 64
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l1+88)))
	if e != 0 {
		goto i
	}
	if g == 0 {
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if E != 0 {
		d = 0
		goto a
	}
j:
	i = 0
	p = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == i {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c
	F = Fn4107(m, l1, p, 16879879, b+16)
	a = m.M
	d = i
a:
	m.G0 = b + 64
	f = d
	goto g
i:
	if g == 0 {
		d = e
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if H == 0 {
		d = e
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto d
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto d
	}
	Fn2143(m, e)
	a = m.M
d:
	j = 0
	s = *(*int32)(unsafe.Add(a, _consts[6]))
	if c == j {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = c
	I = Fn4132(m, l1, s, 16797469, b+48)
	a = m.M
	d = j
	goto a
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = h
	G = Fn4107(m, l1, p, 16879833, b)
	a = m.M
	d = i
	goto a
l:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = h
	J = Fn4132(m, l1, s, 16797426, b+32)
	a = m.M
	d = j
	goto a
h:
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
	goto b
}
func Fn4505(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var l, c, g, n, h, o, p, q, b, r, d, e, C, D, s, E int32
	var F, i, t, u, v, w, x, j, y, k, z, G, A, B, f, H int32
	l = 2
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	g = l1 + l2*c
	n = g + l
	h = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if uint32(c) < 3 {
		f = h
		goto a
	}
	o = c + -2
	p = 3
	q = o & p
	if uint32((c+-3)&255) < uint32(p) {
		v = n
		w = h
		x = l
		goto b
	}
	b = 32
	r = h
	d = 0
c:
	e = g + d
	C = int32(*(*uint8)(unsafe.Add(a, uint32(e+6))))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(e+5))))
	s = 4
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(e+3))))
	i = int32(int64(C<<(uint(b)%32)) | int64(int32(int64(D<<(uint(b+-8)%32))|int64(int32(int64(E<<(uint(b+-16)%32))|int64(int32(int64(F<<(uint(b+-24)%32))|int64(r))))))))
	t = d + s
	if o&-4 != t {
		b = b + 32
		r = i
		d = t
		goto c
	}
	if q == 0 {
		f = i
		goto a
	}
	u = d + 6
	v = u + g
	w = i
	x = u
b:
	j = v + 1
	y = w
	k = x<<3 + -8
	z = q
d:
	G = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	A = int32(int64(G<<(uint(k)%32)) | int64(y))
	B = z + -1
	if B != 0 {
		j = j + 1
		y = A
		k = k + 8
		z = B
		goto d
	}
	f = A
a:
	if f == 0 {
		return -1
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0+44)))
	return f + H + -2
}
func Fn4603(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, g, Q, e, n, h, s, o, R, S, t, T, U, b, V, c int32
	var u, p, v, w, x, y, d, i, W, z, q, A, B, C, X, Y int32
	var j, Z, D, E, f, k, F, G, H, I, J, aa, K, ab, ac, ad int32
	var L, l, N, O, ae, af, r int32
	_, _, _, _, _ = Z, aa, ac, ad, ae
	P = m.G0
	g = P - 16
	m.G0 = g
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = Q
a:
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(e)
	n = e & 255
	switch n {
	case 0:
		goto d
	default:
	case 4:
		goto e
	}
	if e&2 != 0 {
		goto f
	}
	L = e | 2
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if l == n {
		goto g
	}
	N = l
h:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(N)
	if l != n {
		e = l
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(g)+15)) = uint8(L)
f:
	O = 1
	ae = Fn4672(m, l0, g+15, O, -1, 0, O)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	e = af
	goto a
b:
	m.G0 = g + 16
	return r
e:
	r = 0
	goto b
d:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if h != 0 {
		goto i
	}
	s = 1
j:
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(s)
	if h != 0 {
		e = h
		goto a
	}
	o = m.T0[l1].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	switch o + 1 {
	case 0:
		t = 0
		goto c
	case 1:
		goto k
	default:
	}
	R = *(*int32)(unsafe.Add(a, _consts[70]))
	S = Fn12624(m, R)
	a = m.M
	Fn4722(m, S, 1, 16936043, 16937611, -1)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	s = h
	goto j
c:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(t)
	if T&2 == 0 {
		r = o
		goto b
	}
	U = m.G0
	b = U - 16
	m.G0 = b
	V = base.I32_rem_u_s(l0, int32(257))
	c = V << 4
	u = c + 20240064
	p = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	if p != 0 {
		goto l
	}
	v = 1
m:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = v
	w = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	if p == 0 {
		goto n
	}
	Fn4597(m, u)
	a = m.M
n:
	x = c + 20240068
	y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[77])))
	if y == x {
		goto o
	}
	d = y
p:
	i = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(d+-80)))
	if W != l0 {
		goto q
	}
	z = 4
	q = d + z
	A = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(i+z))) = A
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(A))) = i
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = B
	C = 8
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(d+C))) = uint8(X)
	Y = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78])))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[78]))) = Y + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = b + C
	*(*int32)(unsafe.Add(a, uint32(B))) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
q:
	if i != x {
		d = i
		goto p
	}
o:
	j = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76])))
	Z = base.B2i32(j == 1)
	if j == 1 {
		goto r
	}
	D = j
s:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[76]))) = D
	if j == 1 {
		goto t
	}
	Fn4598(m, u)
	a = m.M
t:
	E = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if E == b+8 {
		goto u
	}
	f = E
v:
	k = *(*int32)(unsafe.Add(a, uint32(f)))
	F = 4
	G = f + F
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(k+F))) = H
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	I = 0
	*(*int32)(unsafe.Add(a, uint32(G))) = I
	*(*int32)(unsafe.Add(a, uint32(f))) = I
	J = f + -76
	aa = Fn12503(m, J)
	a = m.M
	K = f + -4
	ab = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = ab + 1
	ac = Fn12494(m, f+-52)
	a = m.M
	ad = Fn12507(m, J)
	a = m.M
	if k != b+8 {
		f = k
		goto v
	}
u:
	m.G0 = b + 16
	r = o
	goto b
k:
	t = 4
	goto c
l:
	v = p
	goto m
r:
	D = 0
	goto s
g:
	N = L
	goto h
}
func Fn4614(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, j, k, l, n, w, o, x, c, y, b, d, e, p, q int32
	var f, r, s, t, z, u, g, v int32
	_ = w
	h = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if i == h {
		v = h
		goto b
	}
	j = l0 + 24
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	l = i - k
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	if n == 0 {
		goto c
	}
	w = Fn12645(m, k, 1, l, n)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = o
	x = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	return base.B2i32(l1 <= x-o)
b:
	return v
c:
	c = l0 + 12
	y = *(*int32)(unsafe.Add(a, uint32(c)))
	b = *(*int32)(unsafe.Add(a, uint32(y+8)))
	if 16777216 < b {
		goto d
	}
	d = b + 1024
e:
	if l1 < d {
		goto f
	}
	e = l1
g:
	if !(e <= b^2147483647) {
		*(*int32)(unsafe.Add(a, uint32(l0+4))) = 3
		return 0
	}
	p = e + b
	q = Fn778(m, c, p)
	a = m.M
	if -1 < q {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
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
	if q == 0 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l0+16))) = 0
	t = 0
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = t
	return t
d:
	d = int32(uint32(b) >> 3)
	goto e
f:
	e = d
	goto g
h:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	u = 16
	g = z + u
	*(*int32)(unsafe.Add(a, uint32(l0+24))) = g
	*(*int32)(unsafe.Add(a, uint32(l0+20))) = g + p
	*(*int32)(unsafe.Add(a, uint32(l0+u))) = g + l
	v = 1
	goto b
}
func Fn4642(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var u, f, v, k, b, l, c, n, w, o, x, y, d, z, A, B int32
	var g, h, C, p, D, q, i, j, r, E, s, t, F, e int32
	u = m.G0
	f = u - 16
	m.G0 = f
	if l3 != 0 {
		goto d
	}
	k = 0
e:
	if l3 != 0 {
		goto b
	}
	if l1 == 0 {
		goto b
	}
	if uint32(l2+-1) < 2 {
		c = l1
		goto f
	}
b:
	b = 0
	l = Fn4243(m, l1, l2, b, l3, 20239924, 1, 2, b, b, f+4)
	a = m.M
	if l == b {
		e = b
		goto a
	}
	c = l
f:
	n = k + l2
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if 2 <= l2 {
		goto g
	}
	i = n + -1
	j = 6
c:
	if i != 0 {
		goto h
	}
	t = 1
i:
	F = Fn4624(m, w, j, t)
	a = m.M
	e = F
a:
	m.G0 = f + 16
	return e
d:
	v = *(*int32)(unsafe.Add(a, uint32(l3+8)))
	k = v
	goto e
g:
	o = n + -2
	x = *(*int32)(unsafe.Add(a, uint32(c+4)))
	y = m.G0
	d = y - 16
	m.G0 = d
	z = Fn1652(m, x, d+12)
	a = m.M
	A = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if A == 0 {
		g = z
		goto j
	}
	B = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, B, 16791302)
	a = m.M
	g = -1
j:
	m.G0 = d + 16
	if g != -1 {
		i = o
		j = g
		goto c
	}
	h = 0
	C = *(*int32)(unsafe.Add(a, _consts[2]))
	p = *(*int32)(unsafe.Add(a, uint32(C+88)))
	if p == h {
		q = h
		goto k
	}
	D = *(*int32)(unsafe.Add(a, uint32(p+4)))
	q = D
k:
	if q != 0 {
		e = h
		goto a
	}
	i = o
	j = -1
	goto c
h:
	r = 0
	E = *(*int32)(unsafe.Add(a, uint32(c+8)))
	s = Fn2162(m, E)
	a = m.M
	if s < r {
		e = r
		goto a
	}
	t = s
	goto i
}
func Fn4717(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var Q, R, e, S, T, U, g, V, W, f, X, Y, Z, aa, ab, ac int32
	var ad, ae, af, h, ag, i, j, k, l, n, o, ah, p, ai, b, aj int32
	var ak, al, am, q, an, ao, ap, r, aq, ar, s, as, at, t, au, av int32
	var aw, u, ax, c, ay, az, aA, aB, v, aC, aD, aE, w, aF, aG, x int32
	var aH, aI, y, aJ, z, aK, d, aL, aM, aN, aO, A, aP, aQ, aR, B int32
	var aS, aT, C, aU, aV, D, aW int32
	var E, aX, aY, F, aZ, a0, G, H, I, a1, a2, J, a3, a4, a5, a6 int64
	var a7, a8, K, a9, ba, L, bb, bc, bd, be, bf, bg, N, bh, bi, O int64
	var bj, bk, bl, bm, bn, bo, P int64
	Q = 0
	R = m.G0
	e = R - 80
	m.G0 = e
	S = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if S == Q {
		goto f
	}
	E = 0
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = E
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = E
g:
	af = *(*int32)(unsafe.Add(a, _consts[87]))
	if af == 0 {
		goto h
	}
	G = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = G
	*(*int64)(unsafe.Add(a, uint32(l0))) = G
d:
	m.G0 = e + 80
	return
f:
	T = 0
	U = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(U)
	g = e + 64
	V = 20244192
	W = m.G0
	f = W - 16
	m.G0 = f
	X = *(*int32)(unsafe.Add(a, _consts[80]))
	Y = *(*int32)(unsafe.Add(a, _consts[81]))
	Z = *(*int32)(unsafe.Add(a, _consts[82]))
	aa = *(*int32)(unsafe.Add(a, _consts[83]))
	ab = *(*int32)(unsafe.Add(a, _consts[84]))
	if ab == T {
		goto i
	}
	base.MemoryCopy(m, V, int32(17303824), int32(182168))
	*(*int64)(unsafe.Add(a, _consts[85])) = 8750607829840520312
i:
	Fn4886(m, f, 20253496)
	a = m.M
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if ac == 0 {
		goto j
	}
	aX = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aX
	aY = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(g))) = aY
k:
	m.G0 = f + 16
	ae = *(*int32)(unsafe.Add(a, uint32(e)+64))
	if ae == 0 {
		goto g
	}
	aZ = *(*int64)(unsafe.Add(a, uint32(e)+72))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = aZ
	a0 = *(*int64)(unsafe.Add(a, uint32(e)+64))
	*(*int64)(unsafe.Add(a, uint32(l0))) = a0
	goto d
j:
	*(*int32)(unsafe.Add(a, _consts[81])) = Y
	*(*int32)(unsafe.Add(a, _consts[82])) = Z
	*(*int32)(unsafe.Add(a, _consts[83])) = aa
	Fn4687(m, 20250008)
	a = m.M
	ad = Fn5114(m)
	a = m.M
	*(*int32)(unsafe.Add(a, _consts[80])) = X
	*(*int32)(unsafe.Add(a, _consts[86])) = ad
	*(*int32)(unsafe.Add(a, _consts[84])) = 1
	F = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = F
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = F
	goto k
h:
	h = e + 24
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch ag + -2 {
	case 0:
		goto l
	case 1:
		goto m
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 1
	j = 1
	*(*int32)(unsafe.Add(a, uint32(e+52))) = j
	*(*int32)(unsafe.Add(a, uint32(e+40))) = j
	*(*int64)(unsafe.Add(a, uint32(e+32))) = -1
	*(*int64)(unsafe.Add(a, uint32(e+56))) = 4294967295
	*(*int64)(unsafe.Add(a, uint32(e+44))) = 0
e:
	k = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if k == -1 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e+28))) = k
n:
	l = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if l == -1 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+32))) = l
o:
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if n == -1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e+36))) = n
p:
	o = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	if o == -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(e+56))) = o
q:
	ah = *(*int32)(unsafe.Add(a, uint32(l1+84)))
	if ah != 0 {
		goto r
	}
	p = e + 24
	ai = m.G0
	b = ai - 80
	m.G0 = b
	if p != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16987535
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786662
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
a:
	m.G0 = b + 80
	goto d
m:
	*(*int32)(unsafe.Add(a, uint32(h))) = 3
	*(*int32)(unsafe.Add(a, uint32(e+60))) = 0
	I = 0
	*(*int64)(unsafe.Add(a, uint32(e+44))) = I
	*(*int64)(unsafe.Add(a, uint32(e+28))) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(e+52))) = 1
	*(*int64)(unsafe.Add(a, uint32(e+36))) = I
	goto e
l:
	*(*int64)(unsafe.Add(a, uint32(h))) = 4294967298
	i = 0
	*(*int32)(unsafe.Add(a, uint32(e+60))) = i
	*(*int64)(unsafe.Add(a, uint32(e+36))) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(e+32))) = i
	H = -1
	*(*int64)(unsafe.Add(a, uint32(e+52))) = H
	*(*int64)(unsafe.Add(a, uint32(e+44))) = H
	goto e
r:
	if l2 != 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	av = *(*int32)(unsafe.Add(a, uint32(l1+96)))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l1+100)))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aw
	u = e + 24
	ax = m.G0
	c = ax - 80
	m.G0 = c
	if u != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16987535
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786662
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
b:
	m.G0 = c + 80
	goto d
s:
	aj = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if aj != 0 {
		goto v
	}
	ak = 0
	al = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(al)
	Fn4753(m, b+24, 20244192)
	a = m.M
	a1 = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a1
	am = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = am
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if q != ak {
		*(*int32)(unsafe.Add(a, uint32(l0))) = q
		a2 = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a2
		an = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = an
		goto a
	}
v:
	ao = *(*int32)(unsafe.Add(a, _consts[87]))
	if ao != 0 {
		J = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = J
		*(*int64)(unsafe.Add(a, uint32(l0))) = J
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = 1
	Fn4688(m, b+8, b+24, p)
	a = m.M
	a3 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a3
	ap = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ap
	r = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if r != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = r
		a4 = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a4
		aq = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aq
		goto a
	}
	Fn4693(m, b+8, b+24, 0)
	a = m.M
	a5 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ar
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = s
		a6 = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a6
		as = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = as
		goto a
	}
	Fn4694(m, b+8, b+24)
	a = m.M
	a7 = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a7
	at = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = at
	t = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if t != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = t
		a8 = *(*int64)(unsafe.Add(a, uint32(b)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = a8
		au = *(*int32)(unsafe.Add(a, uint32(b)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = au
		goto a
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = K
	*(*int64)(unsafe.Add(a, _consts[88])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = K
	goto a
t:
	z = e + 24
	aK = m.G0
	d = aK - 80
	m.G0 = d
	if z != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 16987535
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 16786662
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
c:
	m.G0 = d + 80
	goto d
u:
	ay = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if ay != 0 {
		goto x
	}
	az = 0
	aA = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(aA)
	Fn4753(m, c+24, 20244192)
	a = m.M
	a9 = *(*int64)(unsafe.Add(a, uint32(c)+28))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = a9
	aB = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aB
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v != az {
		*(*int32)(unsafe.Add(a, uint32(l0))) = v
		ba = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = ba
		aC = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aC
		goto b
	}
x:
	aD = *(*int32)(unsafe.Add(a, _consts[87]))
	if aD != 0 {
		L = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = L
		*(*int64)(unsafe.Add(a, uint32(l0))) = L
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = 1
	Fn4688(m, c+8, c+24, u)
	a = m.M
	bb = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bb
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aE
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if w != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = w
		bc = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bc
		aF = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aF
		goto b
	}
	Fn4693(m, c+8, c+24, e+8)
	a = m.M
	bd = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bd
	aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aG
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if x != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = x
		be = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = be
		aH = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aH
		goto b
	}
	Fn4694(m, c+8, c+24)
	a = m.M
	bf = *(*int64)(unsafe.Add(a, uint32(c)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bf
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = aI
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if y != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = y
		bg = *(*int64)(unsafe.Add(a, uint32(c)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bg
		aJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aJ
		goto b
	}
	N = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = N
	*(*int64)(unsafe.Add(a, _consts[88])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = N
	goto b
w:
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	if aL != 0 {
		goto y
	}
	aM = 0
	aN = 1
	*(*uint8)(unsafe.Add(a, _consts[79])) = uint8(aN)
	Fn4753(m, d+24, 20244192)
	a = m.M
	bh = *(*int64)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bh
	aO = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aO
	A = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if A != aM {
		*(*int32)(unsafe.Add(a, uint32(l0))) = A
		bi = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bi
		aP = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aP
		goto c
	}
y:
	aQ = *(*int32)(unsafe.Add(a, _consts[87]))
	if aQ != 0 {
		O = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = O
		*(*int64)(unsafe.Add(a, uint32(l0))) = O
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[88])) = 1
	Fn4688(m, d+8, d+24, z)
	a = m.M
	bj = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bj
	aR = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if B != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = B
		bk = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bk
		aS = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aS
		goto c
	}
	Fn4693(m, d+8, d+24, l2)
	a = m.M
	bl = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bl
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aT
	C = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if C != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = C
		bm = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bm
		aU = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aU
		goto c
	}
	Fn4694(m, d+8, d+24)
	a = m.M
	bn = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = bn
	aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aV
	D = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if D != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0))) = D
		bo = *(*int64)(unsafe.Add(a, uint32(d)+64))
		*(*int64)(unsafe.Add(a, uint32(l0)+4)) = bo
		aW = *(*int32)(unsafe.Add(a, uint32(d)+72))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aW
		goto c
	}
	P = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = P
	*(*int64)(unsafe.Add(a, _consts[88])) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = P
	goto c
}
func Fn4753(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var i, b, j, k, l, n, o, p, e, q, c, r, s, t, d, u int32
	var v, f int32
	var w, x, g, h int64
	_ = u
	i = m.G0
	b = i - 16
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89])))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[90])))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91])))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92])))
	o = *(*int32)(unsafe.Add(a, uint32(l1+888)))
	if o == 0 {
	} else {
		base.MemoryCopy(m, l1, int32(17303824), int32(182168))
		*(*int64)(unsafe.Add(a, uint32(l1))) = 8750607829840520312
	}
	Fn4454(m, b)
	a = m.M
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if p == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[90]))) = k
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[91]))) = l
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[92]))) = n
		*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[67]))) = 4294967298
		e = 0
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[93]))) = e
		*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[94]))) = 4294967297
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[95]))) = e
		g = -1
		*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[96]))) = g
		*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[97]))) = g
		q = m.G0
		c = q - 16
		m.G0 = c
		r = *(*int32)(unsafe.Add(a, _consts[98]))
		if r != 0 {
		} else {
			*(*int32)(unsafe.Add(a, _consts[98])) = 1
			s = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
			if s != 0 {
			} else {
				t = 1
				*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(t)
			}
			d = 20245360
			u = Fn12476(m, d)
			a = m.M
			v = Fn12477(m, d, 20131424)
			a = m.M
			if v != 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[100])) = d
			}
		}
		f = Fn12487(m)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
		m.G0 = c + 16
		*(*int32)(unsafe.Add(a, uint32(l1)+uint32(_consts[89]))) = j
		*(*int32)(unsafe.Add(a, uint32(l1+944))) = f
		*(*int32)(unsafe.Add(a, uint32(l1+888))) = 1
		h = 0
		*(*int64)(unsafe.Add(a, uint32(l0))) = h
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = h
	} else {
		w = *(*int64)(unsafe.Add(a, uint32(b)+8))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = w
		x = *(*int64)(unsafe.Add(a, uint32(b)))
		*(*int64)(unsafe.Add(a, uint32(l0))) = x
	}
	m.G0 = b + 16
	return
}
func Fn4784(m *base.Module, l0 int64) int32 {
	a := m.M
	var v, d, w, h, k, x, l, n, e, o, f, y, g, z, p, q int32
	var r, c, b, A, s, i, B, t, C, u, D, E, F, j int32
	var G int64
	_, _, _, _, _, _ = w, x, y, z, A, F
	v = m.G0
	d = v - 16
	m.G0 = d
	if l0 < 0 {
		goto e
	}
	w = 920
	h = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if h != 0 {
		goto f
	}
	k = 1
g:
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(k)
	if h == 0 {
		goto h
	}
	x = Fn4594(m, 20245112, -1, 0)
	a = m.M
h:
	l = 0
	n = *(*int32)(unsafe.Add(a, _consts[102]))
	if n == l {
		f = l
		goto a
	}
	e = n
i:
	G = *(*int64)(unsafe.Add(a, uint32(e+3648)))
	if l0 != G {
		goto j
	}
	f = e
a:
	y = 920
	g = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	z = base.B2i32(g == 1)
	if g == 1 {
		goto k
	}
	p = g
l:
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(p)
	if g == 1 {
		goto b
	}
	q = 20245112
	r = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if r&1 == 0 {
		goto c
	}
	c = r
m:
	if c&2 == 0 {
		goto n
	}
	Fn4673(m, q, 1904, q)
	a = m.M
b:
	if f != 0 {
		j = f
		goto d
	}
e:
	i = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(B+88)))
	if t == i {
		u = i
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = C
o:
	if u != 0 {
		j = i
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = l0
	D = 0
	E = *(*int32)(unsafe.Add(a, _consts[103]))
	F = Fn4102(m, E, 16946547, d)
	a = m.M
	j = D
d:
	m.G0 = d + 16
	return j
f:
	k = h
	goto g
p:
	f = 0
	goto a
j:
	o = *(*int32)(unsafe.Add(a, uint32(e+3644)))
	if o != 0 {
		e = o
		goto i
	}
	goto p
k:
	p = 0
	goto l
c:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
q:
	goto c
n:
	b = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	A = base.B2i32(b == c&255)
	if b == c&255 {
		goto r
	}
	s = b
s:
	*(*uint8)(unsafe.Add(a, _consts[101])) = uint8(s)
	if b == c&255 {
		goto b
	}
	if b&1 != 0 {
		c = b
		goto m
	}
	goto q
r:
	s = 0
	goto s
}
func Fn4820(m *base.Module, l0 int32) {
	a := m.M
	var o, p, c, b, q, d, i, j, r, g, k, s, t, u, l, v int32
	var n, w, x, y, e, f, z, A, B, C, D, E, F, h int32
	_, _, _, _, _, _, _ = x, z, B, C, D, E, F
	o = 0
	p = m.G0
	c = p - 16
	m.G0 = c
	b = *(*int32)(unsafe.Add(a, _consts[104]))
	if b == o {
		t = *(*int32)(unsafe.Add(a, _consts[70]))
		u = Fn12624(m, t)
		a = m.M
		Fn4722(m, u, 1, 16916806, 16957049, -1)
		a = m.M
		base.Wasm_trap_unreachable()
		for {
		}
	} else {
		q = *(*int32)(unsafe.Add(a, _consts[2]))
		if b != q {
			*(*int32)(unsafe.Add(a, uint32(c))) = b
			l = 16916806
			v = m.G0
			n = v - 16
			m.G0 = n
			w = int32(*(*uint8)(unsafe.Add(a, _consts[105])))
			if w != 0 {
				Fn12379(m)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			} else {
				x = 0
				y = 1
				*(*uint8)(unsafe.Add(a, _consts[105])) = uint8(y)
				e = *(*int32)(unsafe.Add(a, _consts[70]))
				f = Fn12624(m, e)
				a = m.M
				z = Fn5241(m, f, 17053971, 20)
				a = m.M
				A = Fn12684(m, l)
				a = m.M
				B = Fn5241(m, f, l, A)
				a = m.M
				C = Fn5241(m, f, 17054196, 2)
				a = m.M
				*(*int32)(unsafe.Add(a, uint32(n)+12)) = c
				D = Fn12716(m, e, 16902545, c)
				a = m.M
				E = Fn12636(m, 10, e)
				a = m.M
				F = Fn12619(m, e)
				a = m.M
				h = 0
				Fn4722(m, f, h, h, h, -1)
				a = m.M
				base.Wasm_trap_unreachable()
				for {
				}
			}
		} else {
			d = b + 100
			i = *(*int32)(unsafe.Add(a, uint32(d)))
			j = i + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = j
			if j != 0 {
				if l0 != 1 {
				} else {
					s = *(*int32)(unsafe.Add(a, _consts[2]))
					Fn4763(m, s)
					a = m.M
				}
			} else {
				*(*int32)(unsafe.Add(a, uint32(d))) = i
				Fn4759(m, b)
				a = m.M
				r = *(*int32)(unsafe.Add(a, uint32(d)))
				*(*int32)(unsafe.Add(a, uint32(d))) = r + -1
				g = 0
				*(*int32)(unsafe.Add(a, _consts[2])) = g
				*(*int32)(unsafe.Add(a, _consts[14])) = g
				Fn4762(m, b, 1, g)
				a = m.M
				k = *(*int32)(unsafe.Add(a, uint32(b+8)))
				if b != k+114856 {
					Fn2360(m, b)
					a = m.M
				} else {
					base.MemoryCopy(m, b, int32(17485152), int32(840))
					*(*int32)(unsafe.Add(a, uint32(k+3700))) = b
				}
			}
			m.G0 = c + 16
			return
		}
	}
}
func Fn4876(m *base.Module, l0 int64, l1 int32) int64 {
	var e, a, f, g, h, i, v, w, j, x, y, b, k, l, n, o int64
	var p, q, c, r, s, t, u, d int64
	switch l1 {
	case 0:
		goto b
	case 1:
		goto c
	case 2:
		goto d
	default:
	}
	if l0 < 0 {
		goto e
	}
	p = 1000000
	q = base.I64_div_u_s(l0, p)
	return q + base.I64_extend_i32_u(base.B2i32(l0-q*p != 0))
a:
	return d
b:
	if l0 < 0 {
		goto f
	}
	y = base.I64_div_u_s(l0, int64(1000000))
	return y
c:
	if l0 < 0 {
		goto g
	}
	i = 1000000
	v = base.I64_div_u_s(l0, i)
	w = base.I64_rem_u_s(l0, i)
	return v + base.I64_extend_i32_u(base.B2i32(w != 0))
d:
	e = 1000000
	a = base.I64_div_s(l0, e)
	f = l0 - a*e
	g = f >> 63
	h = f ^ g - g
	if 500000 < uint64(h) {
		goto h
	}
	if a&1 == 0 {
		d = a
		goto a
	}
	if h != 500000 {
		d = a
		goto a
	}
h:
	if !(l0 < 0) {
		return a + 1
	}
	return a + -1
g:
	j = 0
	x = base.I64_div_u_s(j-l0, int64(1000000))
	return j - x
f:
	b = 0
	k = b - l0
	l = 1000000
	n = base.I64_div_u_s(k, l)
	if k-n*l != b {
		goto i
	}
	o = b
j:
	return o - n
i:
	o = -1
	goto j
e:
	c = 0
	r = c - l0
	s = 1000000
	t = base.I64_div_u_s(r, s)
	if r-t*s != c {
		goto k
	}
	u = c
l:
	d = u - t
	goto a
k:
	u = -1
	goto l
}
func Fn4918(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, f, g, c, h, i, d, j, k, l, n, o, p, q, r, s int32
	var t, u, e, v, w int32
	b = *(*int32)(unsafe.Add(a, uint32(l0&-2+4)))
	if l1 != 1 {
		goto c
	}
	if b != 20212864 {
		goto d
	}
	f = 176
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(f)
	g = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(g)
	return
a:
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[106]))))
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(u)
	e = l2 + 2
	v = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	w = int32(*(*uint16)(unsafe.Add(a, uint32(v&7<<1)+uint32(_consts[107]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(w)
	return
c:
	l = *(*int32)(unsafe.Add(a, uint32(b+208)))
	if l == 0 {
		goto b
	}
	if b != 20188816 {
		goto e
	}
	n = 175
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(n)
	o = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(o)
	return
d:
	if 32767 < l3 {
		goto a
	}
	if b != 20180756 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, _consts[14]))
	h = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[108])))
	if h != 0 {
		goto f
	}
	d = 1
g:
	if d == 0 {
		goto a
	}
	j = 174
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(j)
	k = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(k)
	return
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[109])))
	d = base.B2i32(i != 0)
	goto g
b:
	r = 178
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(r)
	s = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(s)
	return
e:
	if b != 20217248 {
		goto b
	}
	p = 177
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(p)
	q = 416
	*(*uint16)(unsafe.Add(a, uint32(l2+2))) = uint16(q)
	return
}
func Fn5039(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var aa, n, d, w, x, y, e, h, i, ab, z, o, ac, A, B, ad int32
	var ae, af, C, D, E, j, F, G, p, H, q, I, k, l, ag, ah int32
	var J, b, K, L, N, O, r, P, ai, Q, aj, f, R, s, S, t int32
	var ak, T, U, al, am, an, V, ao, ap, aq, c, W, ar, as, X, at int32
	var Y, u, au, av, v, Z, g int32
	aa = m.G0
	n = aa - 16
	m.G0 = n
	if l1 == 0 {
		goto c
	}
	if l2 != 1 {
		goto c
	}
	if l3 == 0 {
		y = l1
		goto f
	}
c:
	d = 0
	w = 1
	x = Fn4243(m, l1, l2, d, l3, 20428988, w, w, d, d, n+12)
	a = m.M
	if x == d {
		g = d
		goto a
	}
	y = x
f:
	e = *(*int32)(unsafe.Add(a, uint32(y)))
	h = 0
	i = *(*int32)(unsafe.Add(a, _consts[2]))
	ab = m.G0
	z = 16
	o = ab - z
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = h
	ac = Fn5017(m, i, 16896817, h, h)
	a = m.M
	m.G0 = o + z
	if -1 < ac {
		goto g
	}
	A = *(*int32)(unsafe.Add(a, _consts[23]))
	B = *(*int32)(unsafe.Add(a, uint32(i+88)))
	if B != 0 {
		goto h
	}
	ad = Fn4117(m, 0, A)
	a = m.M
	C = ad
i:
	if C == 0 {
		g = h
		goto a
	}
	D = 0
	E = i + 88
	j = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = D
	if j == D {
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < F {
		goto b
	}
	G = F + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = G
	if G != 0 {
		goto b
	}
	Fn2143(m, j)
	a = m.M
b:
	g = 20199788
a:
	m.G0 = n + 16
	return g
g:
	p = *(*int32)(unsafe.Add(a, uint32(i+8)))
	H = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	if H != 0 {
		c = H
		goto j
	}
	q = 0
	I = 0
	k = *(*int32)(unsafe.Add(a, _consts[14]))
	l = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72])))
	if l == I {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[72]))) = ag
	ah = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73])))
	*(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[73]))) = ah + -1
	Fn2196(m, l)
	a = m.M
	b = l
l:
	*(*int32)(unsafe.Add(a, uint32(b+12))) = 0
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	L = *(*int32)(unsafe.Add(a, uint32(K+3836)))
	N = L + 4
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	r = b + -8
	*(*int32)(unsafe.Add(a, uint32(O))) = r
	P = b + -4
	ai = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = O | ai&3
	*(*int32)(unsafe.Add(a, uint32(b+16))) = q
	*(*int32)(unsafe.Add(a, uint32(b+8))) = q
	Q = K + 3824
	aj = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q))) = aj + 1
	*(*int32)(unsafe.Add(a, uint32(r))) = L
	*(*int32)(unsafe.Add(a, uint32(N))) = r
	f = b
m:
	*(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110]))) = f
	if f == 0 {
		g = q
		goto a
	}
	R = f + -8
	s = *(*int32)(unsafe.Add(a, uint32(R)))
	if s == 0 {
		goto n
	}
	S = -4
	t = f + S
	ak = *(*int32)(unsafe.Add(a, uint32(t)))
	T = ak & S
	*(*int32)(unsafe.Add(a, uint32(T))) = s
	U = s + 4
	al = *(*int32)(unsafe.Add(a, uint32(U)))
	*(*int32)(unsafe.Add(a, uint32(U))) = al&3 | T
	am = 0
	*(*int32)(unsafe.Add(a, uint32(R))) = am
	an = *(*int32)(unsafe.Add(a, _consts[14]))
	V = an + 3824
	ao = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = ao + -1
	ap = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = ap & 1
n:
	aq = *(*int32)(unsafe.Add(a, uint32(p)+uint32(_consts[110])))
	c = aq
j:
	W = 0
	if e == W {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c+4)))
	as = *(*int32)(unsafe.Add(a, uint32(ar+84)))
	if as&33554432 == 0 {
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < X {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = X + 1
o:
	at = *(*int32)(unsafe.Add(a, uint32(c+16)))
	Y = c + 8
	u = *(*int32)(unsafe.Add(a, uint32(Y)))
	if at <= u {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(Y))) = u + 1
	au = *(*int32)(unsafe.Add(a, uint32(c+12)))
	*(*int32)(unsafe.Add(a, uint32(au+u<<2))) = e
	v = 0
e:
	if v < 0 {
		goto q
	}
	Z = 20199788
r:
	g = Z
	goto a
h:
	ae = *(*int32)(unsafe.Add(a, uint32(B+4)))
	af = Fn4117(m, ae, A)
	a = m.M
	C = af
	goto i
s:
	f = I
	goto m
k:
	J = Fn4219(m, 20188816)
	a = m.M
	if J == 0 {
		goto s
	}
	b = J
	goto l
d:
	Fn4146(m, 16961758, 569)
	a = m.M
	v = -1
	goto e
p:
	av = Fn1565(m, c, e)
	a = m.M
	v = av
	goto e
q:
	Z = W
	goto r
}
func Fn5070(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var I, d, b, r, J, s, K, L, t, N, n, f, O, c, j, P int32
	var o, u, Q, R, S, v, w, p, x, T, U, e, g, h, V, W int32
	var i, X, y, Y, z, Z, A, k, B, C, aa, ab, D, ac, E, F int32
	var q, G, H, l int32
	_, _, _, _, _ = Q, R, T, U, ac
	I = m.G0
	d = I - 16
	m.G0 = d
	b = *(*int32)(unsafe.Add(a, _consts[2]))
	if l3 != 0 {
		goto e
	}
	r = 20199788
f:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1
	J = *(*int32)(unsafe.Add(a, uint32(l2<<2)+uint32(_consts[111])))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	s = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(s+85))))
	if K&8 == 0 {
		goto g
	}
	L = *(*int32)(unsafe.Add(a, uint32(s+28)))
	t = *(*int32)(unsafe.Add(a, uint32(l0+L)))
	if t != 0 {
		goto h
	}
g:
	N = Fn849(m, b, l0, d+4, 3, 0)
	a = m.M
	g = N
i:
	if g != 0 {
		goto j
	}
	h = 0
	V = *(*int32)(unsafe.Add(a, _consts[2]))
	W = Fn5016(m, V, 16926705, h, h)
	a = m.M
	if W < h {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+8)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(i)+uint32(_consts[112]))))
	if X == 4 {
		goto k
	}
	y = 0
	Y = Fn4603(m, i+114052, 1888, y)
	a = m.M
	if Y < y {
		goto b
	}
k:
	Fn4802(m, i)
	a = m.M
	z = b + 72
	Z = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z))) = h
	A = b + 80
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	B = *(*int32)(unsafe.Add(a, uint32(b+8)))
	C = 0
	aa = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[113]))) = 0 - base.B2i32(Z != C) + aa
	*(*int32)(unsafe.Add(a, uint32(A))) = h
	ab = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[113])))
	if ab != 0 {
		goto l
	}
	D = C
m:
	ac = Fn4510(m, 6, D)
	a = m.M
	Fn4803(m, i)
	a = m.M
	if k == 0 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < E {
		goto b
	}
	F = E + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = F
	if F != 0 {
		goto b
	}
	Fn2143(m, k)
	a = m.M
b:
	l = -1
c:
	m.G0 = d + 16
	return l
e:
	r = l3
	goto f
h:
	n = 0
	f = m.T0[t].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, d+4, 3, n)
	a = m.M
	O = m.G0
	c = O - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(b+88)))
	if f != 0 {
		goto n
	}
	if j == 0 {
		goto o
	}
	P = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if P != 0 {
		e = 0
		goto a
	}
o:
	o = 0
	u = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == o {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0
	Q = Fn4107(m, b, u, 16879879, c+16)
	a = m.M
	e = o
a:
	m.G0 = c + 64
	g = e
	goto i
n:
	if j == 0 {
		e = f
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(j+4)))
	if S == 0 {
		e = f
		goto a
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = w
	if w != 0 {
		goto d
	}
	Fn2143(m, f)
	a = m.M
d:
	p = 0
	x = *(*int32)(unsafe.Add(a, _consts[6]))
	if l0 == p {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	T = Fn4132(m, b, x, 16797469, c+48)
	a = m.M
	e = p
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(c))) = n
	R = Fn4107(m, b, u, 16879833, c)
	a = m.M
	e = o
	goto a
q:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	U = Fn4132(m, b, x, 16797426, c+32)
	a = m.M
	e = p
	goto a
j:
	q = 0
	G = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < G {
		l = q
		goto c
	}
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = H
	if H != 0 {
		l = q
		goto c
	}
	Fn2143(m, g)
	a = m.M
	l = q
	goto c
l:
	D = 24607
	goto m
}
func Fn5570(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+32)))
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
	b = 0
a:
	return b
}
func Fn5581(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, d, e, f, g, h, i, j, k, l, n, o, p, q, b int32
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
	n = *(*int32)(unsafe.Add(a, uint32(l0+24)))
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
	p = *(*int32)(unsafe.Add(a, uint32(l0+28)))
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
	b = 0
a:
	return b
}
func Fn5740(m *base.Module, l0 int32) {
	a := m.M
	var b, g, c, h, d, y, i, j, z, A, B, k, C, D, E, F int32
	var l, n, o, p, e, q, f, r, s, t, G, u, H, I, v, w int32
	var x int64
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	g = l0 + -8
	c = *(*int32)(unsafe.Add(a, uint32(g)))
	if c == 0 {
	} else {
		h = -4
		d = l0 + h
		y = *(*int32)(unsafe.Add(a, uint32(d)))
		i = y & h
		*(*int32)(unsafe.Add(a, uint32(i))) = c
		j = c + 4
		z = *(*int32)(unsafe.Add(a, uint32(j)))
		*(*int32)(unsafe.Add(a, uint32(j))) = z&3 | i
		A = 0
		*(*int32)(unsafe.Add(a, uint32(g))) = A
		B = *(*int32)(unsafe.Add(a, _consts[14]))
		k = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(d)))
		*(*int32)(unsafe.Add(a, uint32(d))) = D & 1
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	x = 0
	*(*int64)(unsafe.Add(a, uint32(l0+12))) = x
	F = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	l = l0 + 20
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(l))) = x
	o = l0 + 28
	p = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if p < 1 {
	} else {
		e = E
		q = p + 1
		for {
			f = *(*int32)(unsafe.Add(a, uint32(n+e<<2)))
			r = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < r {
			} else {
				s = r + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = s
				if s != 0 {
				} else {
					Fn2143(m, f)
					a = m.M
				}
			}
			t = 1
			G = base.I32_rem_s(e+t, F)
			u = q + -1
			if t < u {
				e = G
				q = u
				continue
			}
			break
			break
		}
	}
	Fn2364(m, n)
	a = m.M
	H = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if H == 0 {
	} else {
		Fn3366(m, l0)
		a = m.M
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[I].(func(*base.Module, int32))(m, l0)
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
func Fn5769(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, c, g, h, i, d, j, k, l, e, n, o, p, f, q, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(b)))
		if c == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(b))) = 0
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
		i = b + 4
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
		l = b + 8
		e = *(*int32)(unsafe.Add(a, uint32(l)))
		if e == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l))) = 0
			n = *(*int32)(unsafe.Add(a, uint32(e)))
			if 1073741823 < n {
			} else {
				o = n + -1
				*(*int32)(unsafe.Add(a, uint32(e))) = o
				if o != 0 {
				} else {
					Fn2143(m, e)
					a = m.M
				}
			}
		}
		p = b + 12
		f = *(*int32)(unsafe.Add(a, uint32(p)))
		if f == 0 {
		} else {
			*(*int32)(unsafe.Add(a, uint32(p))) = 0
			q = *(*int32)(unsafe.Add(a, uint32(f)))
			if 1073741823 < q {
			} else {
				r = q + -1
				*(*int32)(unsafe.Add(a, uint32(f))) = r
				if r != 0 {
				} else {
					Fn2143(m, f)
					a = m.M
				}
			}
		}
	}
	return 0
}
func Fn5977(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, b, N, s, O, x, P, y, z, t, Q, c, i, R, S, T int32
	var j, U, k, u, A, B, C, v, V, d, l, W, X, Y, n, D int32
	var E, F, w, Z, e, o, aa, ab, ac, p, q int32
	var ad, G, H, f, g, I, r float64
	var h, J, K int64
	L = m.G0
	b = L - 48
	m.G0 = b
	N = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if N != 20184012 {
		goto h
	}
	ad = *(*float64)(unsafe.Add(a, uint32(l1+8)))
	f = ad
i:
	if base.F64_ne(base.F64_abs(f), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = f
	*(*float64)(unsafe.Add(a, uint32(b))) = base.F64_copysign(float64(0), f)
	z = 17036311
	t = 0
	Q = m.G0
	c = Q - 16
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	i = Fn4647(m, z, t)
	a = m.M
	if i < t {
		j = t
		goto a
	}
	if i != 0 {
		goto k
	}
	j = 20199788
a:
	m.G0 = c + 16
	q = j
b:
	m.G0 = b + 48
	return q
l:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = f
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = f
	D = 17036311
	E = 16
	F = b + E
	w = 0
	Z = m.G0
	e = Z - E
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e))) = F
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = D
	o = Fn4647(m, D, w)
	a = m.M
	if o < w {
		p = w
		goto c
	}
	if o != 0 {
		goto m
	}
	p = 20199788
c:
	m.G0 = e + 16
	q = p
	goto b
f:
	U = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = U
	k = b + 32 | 8
	h = base.I64_reinterpret_f64(g)
	u = base.I32_wrap_i64(int64(uint64(h)>>52)) & 2047
	A = u + -1023
	if uint32(u) < 1075 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(k))) = g
	if h&4503599627370495 == 0 {
		goto o
	}
	if A == 1024 {
		I = g
		goto g
	}
o:
	r = base.F64_reinterpret_i64(h & int64(-9223372036854775807-1))
d:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = r
	B = 17036311
	C = b + 32
	v = 0
	V = m.G0
	d = V - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = B
	l = Fn4647(m, B, v)
	a = m.M
	if l < v {
		n = v
		goto e
	}
	if l != 0 {
		goto p
	}
	n = 20199788
e:
	m.G0 = d + 16
	q = n
	goto b
h:
	G = float64(-1)
	H = Fn1340(m, l1)
	a = m.M
	if base.F64_ne(H, G) != 0 {
		f = H
		goto i
	}
	s = 0
	O = *(*int32)(unsafe.Add(a, _consts[2]))
	x = *(*int32)(unsafe.Add(a, uint32(O+88)))
	if x == s {
		y = s
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(x+4)))
	y = P
q:
	if y == 0 {
		g = G
		goto f
	}
	q = s
	goto b
j:
	if base.F64_ne(f, f) != 0 {
		goto l
	}
	g = f
	goto f
k:
	R = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = R
	if i == 1 {
		S = Fn4648(m, c+8, c+4)
		a = m.M
		j = S
		goto a
	}
	T = Fn4649(m, c+8, c+4, 0, i)
	a = m.M
	j = T
	goto a
g:
	r = I
	goto d
n:
	if !(1022 < uint32(u)) {
		*(*int64)(unsafe.Add(a, uint32(k))) = h & int64(-9223372036854775807-1)
		r = g
		goto d
	}
	J = base.I64_extend_i32_u(A)
	if h<<(uint(J)%64)&4503599627370495 == 0 {
		*(*float64)(unsafe.Add(a, uint32(k))) = g
		r = base.F64_reinterpret_i64(h & int64(-9223372036854775807-1))
		goto d
	}
	K = int64(-4503599627370496) >> (uint(J) % 64) & h
	*(*int64)(unsafe.Add(a, uint32(k))) = K
	I = base.F64_sub(g, base.F64_reinterpret_i64(K))
	goto g
p:
	W = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = W
	if l == 1 {
		X = Fn4648(m, d+8, d+4)
		a = m.M
		n = X
		goto e
	}
	Y = Fn4649(m, d+8, d+4, 0, l)
	a = m.M
	n = Y
	goto e
m:
	aa = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aa
	if o == 1 {
		ab = Fn4648(m, e+8, e+4)
		a = m.M
		p = ab
		goto c
	}
	ac = Fn4649(m, e+8, e+4, 0, o)
	a = m.M
	p = ac
	goto c
}
func Fn6036(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, c, i, j, d, k, l, n, e, f, o, g, p, q, r, s int32
	var t, b int32
	_ = t
	h = m.G0
	c = h - 16
	m.G0 = c
	if l0 != 0 {
		i = *(*int32)(unsafe.Add(a, uint32(l0+4)))
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i+87))))
		if j&16 == 0 {
			g = 0
			p = Fn515(m, l0, l1, g)
			a = m.M
			if p != 0 {
				q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
				r = *(*int32)(unsafe.Add(a, uint32(q+12)))
				*(*int32)(unsafe.Add(a, uint32(c))) = r
				s = *(*int32)(unsafe.Add(a, _consts[5]))
				t = Fn4102(m, s, 17046521, c)
				a = m.M
				b = g
			} else {
				b = 131072
			}
		} else {
			d = *(*int32)(unsafe.Add(a, uint32(l0+16)))
			if d&64 != 0 {
				if d&32 == 0 {
					n = *(*int32)(unsafe.Add(a, uint32(l0+28)))
					e = n
				} else {
					e = l0 + 20
				}
				*(*int32)(unsafe.Add(a, uint32(l1))) = e
				*(*int32)(unsafe.Add(a, uint32(l1+4))) = 0
				f = 8
				o = *(*int32)(unsafe.Add(a, uint32(l0+f)))
				*(*int32)(unsafe.Add(a, uint32(l1+f))) = o
				b = 1
			} else {
				k = 0
				l = *(*int32)(unsafe.Add(a, _consts[0]))
				Fn4115(m, l, 16810890)
				a = m.M
				b = k
			}
		}
	} else {
		Fn514(m, l1)
		a = m.M
		b = 1
	}
	m.G0 = c + 16
	return b
}
func Fn6065(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var T, U, V, W, k, X, s, t, Y, Z, aa, ab, ac, u, e, v int32
	var o, w, x, ad, ae, y, z, b, A, af, B, p, l, ag, C, D int32
	var E, F, G, ah, H, ai, d, q, I, aj, r, f, J, c, K, h int32
	var i, L, n, ak, N, O, j, g, al, P, am, Q, R, an, ao, S int32
	var ap, aq, ar, as, at, au, av, aw, ax, ay, az int64
	_, _, _, _ = ab, aj, ak, al
	if l3 != 0 {
		goto h
	}
	if l4 == 0 {
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if T == 0 {
		goto a
	}
h:
	U = 0
	V = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, V, 16805622)
	a = m.M
	return U
a:
	W = m.G0
	k = W - 16
	m.G0 = k
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l1+85))))
	if X&2 != 0 {
		goto i
	}
	t = 16918435
j:
	Y = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	*(*int32)(unsafe.Add(a, uint32(k))) = Y
	Z = 0
	aa = *(*int32)(unsafe.Add(a, _consts[5]))
	ab = Fn4102(m, aa, t, k)
	a = m.M
	u = Z
k:
	m.G0 = k + 16
	e = *(*int32)(unsafe.Add(a, uint32(u)))
	v = 0
	o = *(*int32)(unsafe.Add(a, uint32(e+84)))
	w = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if o&4 == v {
		z = w
		goto l
	}
	x = *(*int32)(unsafe.Add(a, uint32(e+444)))
	ad = *(*int32)(unsafe.Add(a, uint32(x+16)))
	ae = *(*int32)(unsafe.Add(a, uint32(x+12)))
	y = ad + ae
	z = w + y<<2 + (y+3)&-4 + 4
l:
	b = Fn4220(m, z, (int32(uint32(o)>>14)&1+base.B2i32(o&24 != v))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	A = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < A {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = A + 1
m:
	Fn2196(m, b)
	a = m.M
	af = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if af&4 == 0 {
		goto b
	}
	Fn1892(m, b, e)
	a = m.M
b:
	if b == 0 {
		return 0
	}
	B = b + 12
	p = 0
	*(*int32)(unsafe.Add(a, uint32(B))) = p
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(p)
	l = b + -8
	ag = *(*int32)(unsafe.Add(a, uint32(l)))
	if ag == p {
		goto n
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	ac = *(*int32)(unsafe.Add(a, uint32(s+12)))
	u = ac
	goto k
i:
	s = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	if s != 0 {
		goto o
	}
	t = 16924610
	goto j
p:
	d = l0 + 8
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if q != 0 {
		goto q
	}
	I = 1
r:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	if q != 0 {
		aj = Fn4594(m, d, -1, 1)
		a = m.M
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	ap = *(*int64)(unsafe.Add(a, uint32(r)+8))
	f = *(*int32)(unsafe.Add(a, uint32(r)+4))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	c = Fn12726(m, 64, 1)
	a = m.M
	if c == 0 {
		goto c
	}
	aq = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = as
	at = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = at
	au = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = au
	av = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ax
	K = 4
	h = Fn12726(m, K, K)
	a = m.M
	if h == 0 {
		goto d
	}
	ay = *(*int64)(unsafe.Add(a, uint32(J)+8))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(h))) = az
	i = Fn12721(m, 16)
	a = m.M
	if i == 0 {
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ap
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = h
	L = i
t:
	*(*int32)(unsafe.Add(a, uint32(B))) = L
	n = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ak = base.B2i32(n == 1)
	if n == 1 {
		goto u
	}
	N = n
v:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(N)
	if n == 1 {
		goto e
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if O&1 == 0 {
		goto f
	}
	j = O
w:
	if j&2 == 0 {
		goto x
	}
	Fn4673(m, d, 1904, d)
	a = m.M
e:
	am = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if am != 0 {
		S = b
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < Q {
		goto g
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = R
	if R != 0 {
		goto g
	}
	Fn2143(m, b)
	a = m.M
g:
	an = *(*int32)(unsafe.Add(a, _consts[2]))
	ao = Fn1131(m, an)
	a = m.M
	S = ao
y:
	return S
n:
	C = *(*int32)(unsafe.Add(a, _consts[14]))
	D = *(*int32)(unsafe.Add(a, uint32(C+3836)))
	E = D + 4
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(F))) = l
	G = b + -4
	ah = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = F | ah&3
	H = C + 3824
	ai = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l))) = D
	*(*int32)(unsafe.Add(a, uint32(E))) = l
	goto p
q:
	I = q
	goto r
c:
	L = 0
	goto t
d:
	Fn12724(m, c)
	a = m.M
	goto c
s:
	Fn12724(m, h)
	a = m.M
	goto d
u:
	N = 0
	goto v
f:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	goto f
x:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	al = base.B2i32(g == j&255)
	if g == j&255 {
		goto A
	}
	P = g
B:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(P)
	if g == j&255 {
		goto e
	}
	if g&1 != 0 {
		j = g
		goto w
	}
	goto z
A:
	P = 0
	goto B
}
func Fn6079(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var P, Q, R, S, T, e, s, n, t, u, U, V, v, w, b, x int32
	var W, o, k, X, y, z, A, B, C, Y, D, Z, d, p, E, aa int32
	var F, G, q, f, r, c, g, ab, i, H, l, ac, I, J, j, h int32
	var ad, K, ae, L, N, af, ag, O int32
	var ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int64
	_, _, _ = aa, ac, ad
	if l3 != 0 {
		goto h
	}
	if l4 == 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l4+8)))
	if P == 0 {
		goto a
	}
h:
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, R, 16805622)
	a = m.M
	return Q
a:
	S = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	T = *(*int32)(unsafe.Add(a, uint32(S+12)))
	e = *(*int32)(unsafe.Add(a, uint32(T)))
	s = 0
	n = *(*int32)(unsafe.Add(a, uint32(e+84)))
	t = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if n&4 == s {
		w = t
		goto i
	}
	u = *(*int32)(unsafe.Add(a, uint32(e+444)))
	U = *(*int32)(unsafe.Add(a, uint32(u+16)))
	V = *(*int32)(unsafe.Add(a, uint32(u+12)))
	v = U + V
	w = t + v<<2 + (v+3)&-4 + 4
i:
	b = Fn4220(m, w, (int32(uint32(n)>>14)&1+base.B2i32(n&24 != s))<<3)
	a = m.M
	if b == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+4))) = e
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = x + 1
j:
	Fn2196(m, b)
	a = m.M
	W = int32(*(*uint8)(unsafe.Add(a, uint32(e+84))))
	if W&4 == 0 {
		goto b
	}
	Fn1892(m, b, e)
	a = m.M
b:
	if b == 0 {
		return 0
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b+12))) = o
	*(*uint8)(unsafe.Add(a, uint32(b+8))) = uint8(o)
	k = b + -8
	X = *(*int32)(unsafe.Add(a, uint32(k)))
	if X == o {
		goto k
	}
	Fn2140(m, b, 0, 16861974, 16962569, 1941, 16898090)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	d = l0 + 8
	p = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if p != 0 {
		goto m
	}
	E = 1
n:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(E)
	if p != 0 {
		aa = Fn4594(m, d, -1, 1)
		a = m.M
	}
	F = 12
	G = b + F
	q = *(*int32)(unsafe.Add(a, uint32(l0+F)))
	ah = *(*int64)(unsafe.Add(a, uint32(q)+8))
	f = *(*int32)(unsafe.Add(a, uint32(q)+4))
	r = *(*int32)(unsafe.Add(a, uint32(q)))
	c = Fn12726(m, 64, 1)
	a = m.M
	if c == 0 {
		goto c
	}
	ai = *(*int64)(unsafe.Add(a, uint32(f)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = ai
	aj = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aj
	ak = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = ak
	al = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = al
	am = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = am
	an = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = an
	ao = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ao
	ap = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ap
	g = Fn12726(m, 5, 4)
	a = m.M
	if g == 0 {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ab
	aq = *(*int64)(unsafe.Add(a, uint32(r)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(g))) = ar
	i = Fn12721(m, 16)
	a = m.M
	if i == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = ah
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(i))) = g
	H = i
p:
	*(*int32)(unsafe.Add(a, uint32(G))) = H
	l = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ac = base.B2i32(l == 1)
	if l == 1 {
		goto q
	}
	I = l
r:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(I)
	if l == 1 {
		goto e
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if J&1 == 0 {
		goto f
	}
	j = J
s:
	if j&2 == 0 {
		goto t
	}
	Fn4673(m, d, 1904, d)
	a = m.M
e:
	ae = *(*int32)(unsafe.Add(a, uint32(G)))
	if ae != 0 {
		O = b
		goto u
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < L {
		goto g
	}
	N = L + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = N
	if N != 0 {
		goto g
	}
	Fn2143(m, b)
	a = m.M
g:
	af = *(*int32)(unsafe.Add(a, _consts[2]))
	ag = Fn1131(m, af)
	a = m.M
	O = ag
u:
	return O
k:
	y = *(*int32)(unsafe.Add(a, _consts[14]))
	z = *(*int32)(unsafe.Add(a, uint32(y+3836)))
	A = z + 4
	B = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(B))) = k
	C = b + -4
	Y = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = B | Y&3
	D = y + 3824
	Z = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(D))) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(k))) = z
	*(*int32)(unsafe.Add(a, uint32(A))) = k
	goto l
m:
	E = p
	goto n
c:
	H = 0
	goto p
d:
	Fn12724(m, c)
	a = m.M
	goto c
o:
	Fn12724(m, g)
	a = m.M
	goto d
q:
	I = 0
	goto r
f:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	goto f
t:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	ad = base.B2i32(h == j&255)
	if h == j&255 {
		goto w
	}
	K = h
x:
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
	if h == j&255 {
		goto e
	}
	if h&1 != 0 {
		j = h
		goto s
	}
	goto v
w:
	K = 0
	goto x
}
func Fn6191(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, e, b, g, i, p, q, r, h, f, s, j, k, d, c, t int32
	var l, u, v, w, x, y, z, A, n int32
	_, _, _, _, _ = p, s, t, y, A
	o = m.G0
	e = o - 16
	m.G0 = e
	b = l0 + 8
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if g != 0 {
		goto d
	}
	i = 1
e:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(i)
	if g != 0 {
		p = Fn4594(m, b, -1, 1)
		a = m.M
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	h = Fn8231(m, q, l1, r)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	s = base.B2i32(f == 1)
	if f == 1 {
		goto f
	}
	j = f
g:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(j)
	if f == 1 {
		goto b
	}
	k = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if k&1 == 0 {
		goto c
	}
	d = k
h:
	if d&2 == 0 {
		goto i
	}
	Fn4673(m, b, 1904, b)
	a = m.M
b:
	switch h {
	case 0:
		n = h
		goto j
	case 1:
		goto k
	case 2:
		goto l
	case 3:
		goto m
	case 4:
		goto n
	default:
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = h
	z = *(*int32)(unsafe.Add(a, _consts[3]))
	A = Fn4102(m, z, 16787032, e)
	a = m.M
a:
	n = -1
j:
	m.G0 = e + 16
	return n
d:
	i = g
	goto e
f:
	j = 0
	goto g
c:
	Fn4733(m, 16897054, 16955051)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto c
i:
	c = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	t = base.B2i32(c == d&255)
	if c == d&255 {
		goto p
	}
	l = c
q:
	*(*uint8)(unsafe.Add(a, uint32(b))) = uint8(l)
	if c == d&255 {
		goto b
	}
	if c&1 != 0 {
		d = c
		goto h
	}
	goto o
p:
	l = 0
	goto q
n:
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	y = Fn1131(m, x)
	a = m.M
	goto a
m:
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, w, 16956102)
	a = m.M
	goto a
l:
	v = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, v, 16900127)
	a = m.M
	goto a
k:
	u = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, u, 16892836)
	a = m.M
	goto a
}
func Fn6262(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var y, z, e, f, A, g, h, b, i, B, C, j, D, c, k, l int32
	var E, F, n, G, o, p, q, r, s, t, u, H, v, w, x, d int32
	y = Fn12684(m, l1)
	a = m.M
	z = Fn12675(m, l1, 46, y+1)
	a = m.M
	e = 0
	f = Fn3051(m, l1)
	a = m.M
	if f != 0 {
		goto f
	}
	b = 0
g:
	if b == 0 {
		d = e
		goto a
	}
	i = Fn12684(m, l1)
	a = m.M
	if -1 < i {
		goto h
	}
	B = 0
	C = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, C, 16901505)
	a = m.M
	c = B
i:
	if c != 0 {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < k {
		d = e
		goto a
	}
	l = k + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	if l != 0 {
		d = e
		goto a
	}
	Fn2143(m, b)
	a = m.M
	return 0
a:
	return d
f:
	A = Fn2090(m, f)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < g {
		goto c
	}
	h = g + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	if h != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	b = A
	goto g
j:
	E = *(*int32)(unsafe.Add(a, _consts[2]))
	F = *(*int32)(unsafe.Add(a, uint32(E+8)))
	n = *(*int32)(unsafe.Add(a, uint32(F+3848)))
	if n != 0 {
		goto k
	}
	Fn4733(m, 16798323, 16782772)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	j = 0
	D = Fn3049(m, l1, i, 1, j, j)
	a = m.M
	c = D
	goto i
l:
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
	u = 0
	H = Fn4653(m, l0, z+1, b)
	a = m.M
	if b == u {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < v {
		goto b
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w != 0 {
		goto b
	}
	Fn2143(m, b)
	a = m.M
b:
	if H < 0 {
		goto m
	}
	x = b
n:
	d = x
	goto a
o:
	if -1 < G {
		goto l
	}
	o = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < o {
		goto e
	}
	p = o + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = p
	if p != 0 {
		goto e
	}
	Fn2143(m, b)
	a = m.M
e:
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < q {
		d = e
		goto a
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = r
	if r != 0 {
		d = e
		goto a
	}
	Fn2143(m, c)
	a = m.M
	return 0
k:
	G = Fn509(m, n, c, b)
	a = m.M
	goto o
m:
	x = u
	goto n
}
func Fn6290(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var q, r, s, t, d, u, b, c, v, w, g, x, h, y, i, z int32
	var A, j, e, k, l, n, B, C, o, p, D, E, f int32
	_ = E
	if l1 == 0 {
		q = *(*int32)(unsafe.Add(a, _consts[3]))
		Fn4115(m, q, 16914062)
		a = m.M
		return -1
	}
	r = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(r+87))))
	if s&1 == 0 {
		t = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, t, 16871559)
		a = m.M
		return -1
	}
	d = 0
	u = m.G0
	b = u - 16
	m.G0 = b
	c = Fn1652(m, l1, b+12)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if v == d {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, w, 16902024)
	a = m.M
d:
	m.G0 = b + 16
	if 0 < c {
		goto e
	}
	g = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	h = *(*int32)(unsafe.Add(a, uint32(x+88)))
	if h == g {
		i = g
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = y
f:
	if i != 0 {
		f = -1
		goto a
	}
	z = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, z, 16876983)
	a = m.M
	return -1
a:
	return f
e:
	A = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if c == A {
		f = d
		goto a
	}
	j = l0 + 32
	e = *(*int32)(unsafe.Add(a, uint32(j)))
	if e == 0 {
		goto b
	}
	k = l0 + 40
	l = *(*int32)(unsafe.Add(a, uint32(k)))
	if l == 0 {
		o = e
		goto c
	}
	n = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = n
	B = Fn6205(m, l0, e, l)
	a = m.M
	if n <= B {
		goto g
	}
	return -1
b:
	p = Fn2361(m, c)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(j))) = p
	if p != 0 {
		goto h
	}
	D = *(*int32)(unsafe.Add(a, _consts[2]))
	E = Fn1131(m, D)
	a = m.M
	return -1
c:
	Fn2364(m, o)
	a = m.M
	goto b
g:
	C = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	o = C
	goto c
h:
	*(*int32)(unsafe.Add(a, uint32(l0+36))) = c
	f = d
	goto a
}
func Fn6442(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var p, e, D, q, r, c, b, s, f, E, F, j, G, g, t, H int32
	var u, k, v, w, l, I, n, o, J, h, K, L, i, N, O, x int32
	var y, z, A, B, C, d int32
	p = -1
	e = Fn3051(m, l0)
	a = m.M
	if e != 0 {
		goto i
	}
	c = 0
j:
	if c == 0 {
		d = p
		goto a
	}
	b = Fn2165(m, c, l1)
	a = m.M
	if b == 0 {
		goto k
	}
	s = 16876023
	f = 0
	if b == f {
		g = f
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if E != 20156548 {
		g = f
		goto b
	}
	F = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if F == 0 {
		g = f
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if j != 0 {
		goto l
	}
	t = base.B2i32(j == s)
m:
	if t != 0 {
		goto n
	}
	H = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, H, 17016250)
	a = m.M
k:
	u = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < u {
		d = p
		goto a
	}
	k = -1
	v = u + k
	*(*int32)(unsafe.Add(a, uint32(c))) = v
	if v == 0 {
		C = k
		goto e
	}
	d = k
a:
	return d
i:
	D = Fn4395(m, e)
	a = m.M
	q = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < q {
		goto f
	}
	r = q + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = r
	if r != 0 {
		goto f
	}
	Fn2143(m, e)
	a = m.M
f:
	c = D
	goto j
e:
	Fn2143(m, c)
	a = m.M
	d = C
	goto a
n:
	w = 16876023
	l = 16800297
	if b == 0 {
		h = l
		goto c
	}
	I = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if I != 20156548 {
		h = l
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(b+8)))
	if n == 0 {
		h = l
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+12)))
	if o == 0 {
		goto o
	}
	J = Fn12678(m, w, o)
	a = m.M
	if J != 0 {
		goto d
	}
	i = n
g:
	if l2 == 0 {
		goto p
	}
	N = *(*int32)(unsafe.Add(a, uint32(i+4)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = N
p:
	if l3 == 0 {
		goto q
	}
	O = *(*int32)(unsafe.Add(a, uint32(i+8)))
	*(*int32)(unsafe.Add(a, uint32(l3))) = O
q:
	x = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < x {
		goto h
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	if y != 0 {
		goto h
	}
	Fn2143(m, b)
	a = m.M
h:
	z = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < z {
		d = 0
		goto a
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = A
	B = 0
	if A != 0 {
		d = B
		goto a
	}
	C = B
	goto e
b:
	t = g
	goto m
l:
	G = Fn12678(m, j, s)
	a = m.M
	g = base.B2i32(G == 0)
	goto b
c:
	K = 0
	L = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, L, h)
	a = m.M
	i = K
	goto g
d:
	h = 16923073
	goto c
o:
	if w == o {
		i = n
		goto g
	}
	goto d
	goto d
}
func Fn6458(m *base.Module, l0 int32) int32 {
	a := m.M
	var b, d, R, e, o, bt, bu, S, G, T, bv, bw, U, V, W, X int32
	var Y, Z, p, aa, ab, f, q, bx, by, ac, H, ad, bz, bA, ae, af int32
	var ag, ah, ai, aj, r, ak, al, g, s, bB, bC, am, I, an, bD, bE int32
	var ao, ap, aq, ar, as, at, t, au, av, h, u, bF, bG, aw, J, ax int32
	var bH, bI, ay, az, aA, aB, aC, aD, v, aE, aF, i, w, bJ, bK, aG int32
	var K, aH, bL, bM, aI, aJ, aK, aL, aM, aN, x, aO, aP, j, y, bN int32
	var bO, aQ, L, aR, bP, bQ, aS, aT, aU, aV, aW, aX, z, aY, aZ, k int32
	var A, bR, bS, a0, N, a1, bT, bU, a2, a3, a4, a5, a6, a7, B, a8 int32
	var a9, l, C, bV, bW, ba, O, bb, bX, bY, bc, bd, be, bf, bg, bh int32
	var D, P, bi, n, E, bZ, b0, bj, Q, bk, bl, b1, b2, bm, bn, bo int32
	var bp, bq, br, F, bs, c int32
	b = -1
	d = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	R = d + 24
	e = Fn4394(m, 16875784)
	a = m.M
	if e == 0 {
		p = b
		goto b
	}
	o = Fn2165(m, e, 16879096)
	a = m.M
	if o == 0 {
		goto C
	}
	bt = Fn878(m, o, 16876023)
	a = m.M
	if bt != 0 {
		goto D
	}
	bu = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, bu, 17016250)
	a = m.M
C:
	S = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < S {
		p = b
		goto b
	}
	G = -1
	T = S + G
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	if T == 0 {
		Z = G
		goto k
	}
	p = G
b:
	if p != 0 {
		c = b
		goto a
	}
	aa = d + 28
	ab = -1
	f = Fn4394(m, 16875784)
	a = m.M
	if f == 0 {
		r = ab
		goto c
	}
	q = Fn2165(m, f, 17000729)
	a = m.M
	if q == 0 {
		goto E
	}
	bx = Fn878(m, q, 16876023)
	a = m.M
	if bx != 0 {
		goto F
	}
	by = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, by, 17016250)
	a = m.M
E:
	ac = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ac {
		r = ab
		goto c
	}
	H = -1
	ad = ac + H
	*(*int32)(unsafe.Add(a, uint32(f))) = ad
	if ad == 0 {
		aj = H
		goto l
	}
	r = H
c:
	if r != 0 {
		c = b
		goto a
	}
	ak = d + 36
	al = -1
	g = Fn4394(m, 16875784)
	a = m.M
	if g == 0 {
		t = al
		goto d
	}
	s = Fn2165(m, g, 16875684)
	a = m.M
	if s == 0 {
		goto G
	}
	bB = Fn878(m, s, 16876023)
	a = m.M
	if bB != 0 {
		goto H
	}
	bC = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, bC, 17016250)
	a = m.M
G:
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < am {
		t = al
		goto d
	}
	I = -1
	an = am + I
	*(*int32)(unsafe.Add(a, uint32(g))) = an
	if an == 0 {
		at = I
		goto m
	}
	t = I
d:
	if t != 0 {
		c = b
		goto a
	}
	au = d + 40
	av = -1
	h = Fn4394(m, 16875784)
	a = m.M
	if h == 0 {
		v = av
		goto e
	}
	u = Fn2165(m, h, 16875724)
	a = m.M
	if u == 0 {
		goto I
	}
	bF = Fn878(m, u, 16876023)
	a = m.M
	if bF != 0 {
		goto J
	}
	bG = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, bG, 17016250)
	a = m.M
I:
	aw = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aw {
		v = av
		goto e
	}
	J = -1
	ax = aw + J
	*(*int32)(unsafe.Add(a, uint32(h))) = ax
	if ax == 0 {
		aD = J
		goto n
	}
	v = J
e:
	if v != 0 {
		c = b
		goto a
	}
	aE = d + 44
	aF = -1
	i = Fn4394(m, 16875784)
	a = m.M
	if i == 0 {
		x = aF
		goto f
	}
	w = Fn2165(m, i, 16875703)
	a = m.M
	if w == 0 {
		goto K
	}
	bJ = Fn878(m, w, 16876023)
	a = m.M
	if bJ != 0 {
		goto L
	}
	bK = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, bK, 17016250)
	a = m.M
K:
	aG = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aG {
		x = aF
		goto f
	}
	K = -1
	aH = aG + K
	*(*int32)(unsafe.Add(a, uint32(i))) = aH
	if aH == 0 {
		aN = K
		goto o
	}
	x = K
f:
	if x != 0 {
		c = b
		goto a
	}
	aO = d + 48
	aP = -1
	j = Fn4394(m, 16875784)
	a = m.M
	if j == 0 {
		z = aP
		goto g
	}
	y = Fn2165(m, j, 16875578)
	a = m.M
	if y == 0 {
		goto M
	}
	bN = Fn878(m, y, 16876023)
	a = m.M
	if bN != 0 {
		goto N
	}
	bO = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, bO, 17016250)
	a = m.M
M:
	aQ = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aQ {
		z = aP
		goto g
	}
	L = -1
	aR = aQ + L
	*(*int32)(unsafe.Add(a, uint32(j))) = aR
	if aR == 0 {
		aX = L
		goto p
	}
	z = L
g:
	if z != 0 {
		c = b
		goto a
	}
	aY = d + 52
	aZ = -1
	k = Fn4394(m, 16875784)
	a = m.M
	if k == 0 {
		B = aZ
		goto h
	}
	A = Fn2165(m, k, 16875618)
	a = m.M
	if A == 0 {
		goto O
	}
	bR = Fn878(m, A, 16876023)
	a = m.M
	if bR != 0 {
		goto P
	}
	bS = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, bS, 17016250)
	a = m.M
O:
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a0 {
		B = aZ
		goto h
	}
	N = -1
	a1 = a0 + N
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	if a1 == 0 {
		a7 = N
		goto q
	}
	B = N
h:
	if B != 0 {
		c = b
		goto a
	}
	a8 = d + 56
	a9 = -1
	l = Fn4394(m, 16875784)
	a = m.M
	if l == 0 {
		D = a9
		goto i
	}
	C = Fn2165(m, l, 16875597)
	a = m.M
	if C == 0 {
		goto Q
	}
	bV = Fn878(m, C, 16876023)
	a = m.M
	if bV != 0 {
		goto R
	}
	bW = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, bW, 17016250)
	a = m.M
Q:
	ba = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < ba {
		D = a9
		goto i
	}
	O = -1
	bb = ba + O
	*(*int32)(unsafe.Add(a, uint32(l))) = bb
	if bb == 0 {
		bh = O
		goto r
	}
	D = O
i:
	if D != 0 {
		c = b
		goto a
	}
	P = -1
	bi = 0
	n = Fn4394(m, 16875784)
	a = m.M
	if n == bi {
		F = P
		goto j
	}
	E = Fn2165(m, n, 16865898)
	a = m.M
	if E == 0 {
		goto S
	}
	bZ = Fn878(m, E, 16876023)
	a = m.M
	if bZ != 0 {
		goto T
	}
	b0 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, b0, 17016250)
	a = m.M
S:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bj {
		F = P
		goto j
	}
	Q = -1
	bk = bj + Q
	*(*int32)(unsafe.Add(a, uint32(n))) = bk
	if bk == 0 {
		br = Q
		goto s
	}
	F = Q
j:
	if F != 0 {
		goto U
	}
	bs = bi
V:
	c = bs
a:
	return c
k:
	Fn2143(m, e)
	a = m.M
	p = Z
	goto b
D:
	bv = Fn879(m, o, 16876023)
	a = m.M
	if R == 0 {
		goto W
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv+4)))
	*(*int32)(unsafe.Add(a, uint32(R))) = bw
W:
	U = *(*int32)(unsafe.Add(a, uint32(o)))
	if 1073741823 < U {
		goto t
	}
	V = U + -1
	*(*int32)(unsafe.Add(a, uint32(o))) = V
	if V != 0 {
		goto t
	}
	Fn2143(m, o)
	a = m.M
t:
	W = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < W {
		p = 0
		goto b
	}
	X = W + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	Y = 0
	if X != 0 {
		p = Y
		goto b
	}
	Z = Y
	goto k
l:
	Fn2143(m, f)
	a = m.M
	r = aj
	goto c
F:
	bz = Fn879(m, q, 16876023)
	a = m.M
	if aa == 0 {
		goto X
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz+8)))
	*(*int32)(unsafe.Add(a, uint32(aa))) = bA
X:
	ae = *(*int32)(unsafe.Add(a, uint32(q)))
	if 1073741823 < ae {
		goto u
	}
	af = ae + -1
	*(*int32)(unsafe.Add(a, uint32(q))) = af
	if af != 0 {
		goto u
	}
	Fn2143(m, q)
	a = m.M
u:
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < ag {
		r = 0
		goto c
	}
	ah = ag + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = ah
	ai = 0
	if ah != 0 {
		r = ai
		goto c
	}
	aj = ai
	goto l
m:
	Fn2143(m, g)
	a = m.M
	t = at
	goto d
H:
	bD = Fn879(m, s, 16876023)
	a = m.M
	if ak == 0 {
		goto Y
	}
	bE = *(*int32)(unsafe.Add(a, uint32(bD+4)))
	*(*int32)(unsafe.Add(a, uint32(ak))) = bE
Y:
	ao = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1073741823 < ao {
		goto v
	}
	ap = ao + -1
	*(*int32)(unsafe.Add(a, uint32(s))) = ap
	if ap != 0 {
		goto v
	}
	Fn2143(m, s)
	a = m.M
v:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < aq {
		t = 0
		goto d
	}
	ar = aq + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = ar
	as = 0
	if ar != 0 {
		t = as
		goto d
	}
	at = as
	goto m
n:
	Fn2143(m, h)
	a = m.M
	v = aD
	goto e
J:
	bH = Fn879(m, u, 16876023)
	a = m.M
	if au == 0 {
		goto Z
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH+8)))
	*(*int32)(unsafe.Add(a, uint32(au))) = bI
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(u)))
	if 1073741823 < ay {
		goto w
	}
	az = ay + -1
	*(*int32)(unsafe.Add(a, uint32(u))) = az
	if az != 0 {
		goto w
	}
	Fn2143(m, u)
	a = m.M
w:
	aA = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < aA {
		v = 0
		goto e
	}
	aB = aA + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = aB
	aC = 0
	if aB != 0 {
		v = aC
		goto e
	}
	aD = aC
	goto n
o:
	Fn2143(m, i)
	a = m.M
	x = aN
	goto f
L:
	bL = Fn879(m, w, 16876023)
	a = m.M
	if aE == 0 {
		goto aa
	}
	bM = *(*int32)(unsafe.Add(a, uint32(bL+8)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = bM
aa:
	aI = *(*int32)(unsafe.Add(a, uint32(w)))
	if 1073741823 < aI {
		goto x
	}
	aJ = aI + -1
	*(*int32)(unsafe.Add(a, uint32(w))) = aJ
	if aJ != 0 {
		goto x
	}
	Fn2143(m, w)
	a = m.M
x:
	aK = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aK {
		x = 0
		goto f
	}
	aL = aK + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = aL
	aM = 0
	if aL != 0 {
		x = aM
		goto f
	}
	aN = aM
	goto o
p:
	Fn2143(m, j)
	a = m.M
	z = aX
	goto g
N:
	bP = Fn879(m, y, 16876023)
	a = m.M
	if aO == 0 {
		goto ab
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(bP+4)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = bQ
ab:
	aS = *(*int32)(unsafe.Add(a, uint32(y)))
	if 1073741823 < aS {
		goto y
	}
	aT = aS + -1
	*(*int32)(unsafe.Add(a, uint32(y))) = aT
	if aT != 0 {
		goto y
	}
	Fn2143(m, y)
	a = m.M
y:
	aU = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < aU {
		z = 0
		goto g
	}
	aV = aU + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = aV
	aW = 0
	if aV != 0 {
		z = aW
		goto g
	}
	aX = aW
	goto p
q:
	Fn2143(m, k)
	a = m.M
	B = a7
	goto h
P:
	bT = Fn879(m, A, 16876023)
	a = m.M
	if aY == 0 {
		goto ac
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT+8)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = bU
ac:
	a2 = *(*int32)(unsafe.Add(a, uint32(A)))
	if 1073741823 < a2 {
		goto z
	}
	a3 = a2 + -1
	*(*int32)(unsafe.Add(a, uint32(A))) = a3
	if a3 != 0 {
		goto z
	}
	Fn2143(m, A)
	a = m.M
z:
	a4 = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < a4 {
		B = 0
		goto h
	}
	a5 = a4 + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = a5
	a6 = 0
	if a5 != 0 {
		B = a6
		goto h
	}
	a7 = a6
	goto q
r:
	Fn2143(m, l)
	a = m.M
	D = bh
	goto i
R:
	bX = Fn879(m, C, 16876023)
	a = m.M
	if a8 == 0 {
		goto ad
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX+8)))
	*(*int32)(unsafe.Add(a, uint32(a8))) = bY
ad:
	bc = *(*int32)(unsafe.Add(a, uint32(C)))
	if 1073741823 < bc {
		goto A
	}
	bd = bc + -1
	*(*int32)(unsafe.Add(a, uint32(C))) = bd
	if bd != 0 {
		goto A
	}
	Fn2143(m, C)
	a = m.M
A:
	be = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < be {
		D = 0
		goto i
	}
	bf = be + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = bf
	bg = 0
	if bf != 0 {
		D = bg
		goto i
	}
	bh = bg
	goto r
s:
	Fn2143(m, n)
	a = m.M
	F = br
	goto j
T:
	bl = Fn879(m, E, 16876023)
	a = m.M
	b1 = *(*int32)(unsafe.Add(a, uint32(bl+4)))
	*(*int32)(unsafe.Add(a, _consts[115])) = b1
	b2 = *(*int32)(unsafe.Add(a, uint32(bl+8)))
	*(*int32)(unsafe.Add(a, _consts[116])) = b2
	bm = *(*int32)(unsafe.Add(a, uint32(E)))
	if 1073741823 < bm {
		goto B
	}
	bn = bm + -1
	*(*int32)(unsafe.Add(a, uint32(E))) = bn
	if bn != 0 {
		goto B
	}
	Fn2143(m, E)
	a = m.M
B:
	bo = *(*int32)(unsafe.Add(a, uint32(n)))
	if 1073741823 < bo {
		F = 0
		goto j
	}
	bp = bo + -1
	*(*int32)(unsafe.Add(a, uint32(n))) = bp
	bq = 0
	if bp != 0 {
		F = bq
		goto j
	}
	br = bq
	goto s
U:
	bs = P
	goto V
}
func Fn6513(m *base.Module, l0 int32) int32 {
	a := m.M
	var q, E, F, G, b, r, s, H, I, e, t, J, K, L, u, j int32
	var d, k, v, l, w, n, x, o, y, p, z, f, N, O, P, Q int32
	var A, g, R, S, T, U, B, h, V, W, X, Y, C, i, Z, aa int32
	var ab, ac, D, c int32
	_ = F
	q = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if q == 20199196 {
		goto b
	}
	E = Fn2626(m, q, 20199196)
	a = m.M
	if E != 0 {
		goto b
	}
	F = Fn4135(m)
	a = m.M
	b = 0
g:
	r = 16914812
	s = Fn12684(m, r)
	a = m.M
	if -1 < s {
		goto h
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, I, 16901505)
	a = m.M
	j = H
i:
	*(*int32)(unsafe.Add(a, uint32(b+20))) = j
	d = -1
	if j == 0 {
		c = d
		goto a
	}
	k = 0
	v = Fn2641(m, k, 20461396, k, l0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+16))) = v
	if v == 0 {
		c = d
		goto a
	}
	l = 0
	w = Fn2641(m, l, 20461416, l, l0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b))) = w
	if w == 0 {
		c = d
		goto a
	}
	n = 0
	x = Fn2641(m, n, 20461436, n, l0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+4))) = x
	if x == 0 {
		c = d
		goto a
	}
	o = 0
	y = Fn2641(m, o, 20461456, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = y
	if y == 0 {
		c = d
		goto a
	}
	p = 0
	z = Fn2641(m, p, 20461476, p, l0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+12))) = z
	if z == 0 {
		c = d
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)))
	N = Fn2607(m, f)
	a = m.M
	if N != 0 {
		goto c
	}
	O = Fn2677(m, f)
	a = m.M
	if 0 <= O {
		goto c
	}
	A = -1
j:
	if A < 0 {
		c = d
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(b+4)))
	R = Fn2607(m, g)
	a = m.M
	if R != 0 {
		goto d
	}
	S = Fn2677(m, g)
	a = m.M
	if 0 <= S {
		goto d
	}
	B = -1
k:
	if B < 0 {
		c = d
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+8)))
	V = Fn2607(m, h)
	a = m.M
	if V != 0 {
		goto e
	}
	W = Fn2677(m, h)
	a = m.M
	if 0 <= W {
		goto e
	}
	C = -1
l:
	if C < 0 {
		c = d
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(b+12)))
	Z = Fn2607(m, i)
	a = m.M
	if Z != 0 {
		goto f
	}
	aa = Fn2677(m, i)
	a = m.M
	if 0 <= aa {
		goto f
	}
	D = -1
m:
	c = D >> 31
a:
	return c
b:
	G = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	b = G
	goto g
h:
	e = 0
	t = Fn3049(m, r, s, 1, e, e)
	a = m.M
	if t == e {
		u = e
		goto n
	}
	J = 0
	K = *(*int32)(unsafe.Add(a, _consts[14]))
	L = Fn3052(m, K, t, J)
	a = m.M
	u = L
n:
	j = u
	goto i
c:
	P = Fn2618(m, f)
	a = m.M
	Q = Fn4653(m, l0, P, f)
	a = m.M
	A = Q
	goto j
d:
	T = Fn2618(m, g)
	a = m.M
	U = Fn4653(m, l0, T, g)
	a = m.M
	B = U
	goto k
e:
	X = Fn2618(m, h)
	a = m.M
	Y = Fn4653(m, l0, X, h)
	a = m.M
	C = Y
	goto l
f:
	ab = Fn2618(m, i)
	a = m.M
	ac = Fn4653(m, l0, ab, i)
	a = m.M
	D = ac
	goto m
}
func Fn6530(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, c, q, r, s, b, t, u, v, g, w, e, h, x, i, y int32
	var z, j, k, l, f, n, o, A, d int32
	var B int64
	_ = w
	p = m.G0
	c = p - 32
	m.G0 = c
	q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&1 != 0 {
		e = 0
		h = 1
		x = Fn1663(m, l1, c, 17, h, e, h)
		a = m.M
		if x < e {
			d = e
		} else {
			i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
			if uint32(i) < 9 {
				j = c | 1
				k = Fn3049(m, j, i, 0, 16798100, 0)
				a = m.M
				if k == 0 {
					d = e
				} else {
					l = l0 + 24
					f = *(*int32)(unsafe.Add(a, uint32(l)))
					*(*int32)(unsafe.Add(a, uint32(l))) = k
					if f == 0 {
					} else {
						n = *(*int32)(unsafe.Add(a, uint32(f)))
						if 1073741823 < n {
						} else {
							o = n + -1
							*(*int32)(unsafe.Add(a, uint32(f))) = o
							if o != 0 {
							} else {
								Fn2143(m, f)
								a = m.M
							}
						}
					}
					A = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
					B = *(*int64)(unsafe.Add(a, uint32(j+A)))
					*(*int64)(unsafe.Add(a, uint32(l0+12))) = B
					d = 20199788
				}
			} else {
				y = 0
				z = *(*int32)(unsafe.Add(a, _consts[117]))
				Fn4115(m, z, 16930250)
				a = m.M
				d = y
			}
		}
	} else {
		s = m.G0
		b = s - 16
		m.G0 = b
		t = *(*int32)(unsafe.Add(a, _consts[5]))
		if l1 != 20199788 {
			u = *(*int32)(unsafe.Add(a, uint32(l1+4)))
			v = *(*int32)(unsafe.Add(a, uint32(u+12)))
			g = v
		} else {
			g = 16921210
		}
		*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = 16791339
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = 16792816
		*(*int32)(unsafe.Add(a, uint32(b))) = 16915147
		w = Fn4102(m, t, 16849158, b)
		a = m.M
		m.G0 = b + 16
		d = 0
	}
	m.G0 = c + 32
	return d
}
func Fn6533(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var P, Q, R, S, F, b, r, d, s, t, u, e, G, f, g, v int32
	var h, w, x, y, i, H, j, k, z, l, A, B, C, n, I, o int32
	var p, J, T, U, K, V, D, q, L, c, N, O, E int32
	if l1 == 0 {
		P = *(*int32)(unsafe.Add(a, _consts[49]))
		Fn4115(m, P, 16914038)
		a = m.M
		return -1
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q+87))))
	if R&16 == 0 {
		S = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, S, 16903830)
		a = m.M
		return -1
	}
	F = -1
	b = Fn3113(m, l1, 0)
	a = m.M
	if b == 0 {
		E = F
		goto f
	}
	r = int32(*(*uint8)(unsafe.Add(a, _consts[118])))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if d == 0 {
		f = r
		g = d
		goto b
	}
	if d != r&255 {
		f = r
		g = d
		goto b
	}
	s = b + 1
	t = 16798101
g:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if e == 0 {
		f = u
		g = e
		goto b
	}
	G = 1
	if e == u&255 {
		s = s + G
		t = t + G
		goto g
	}
	f = u
	g = e
b:
	if g-f&255 != 0 {
		goto h
	}
	q = 1
c:
	L = l0 + 20
	c = *(*int32)(unsafe.Add(a, uint32(L)))
	if c == 0 {
		goto a
	}
	if c == 0 {
		goto i
	}
	if uint32(c) < 4 {
		goto a
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		goto a
	}
	Fn2143(m, c)
	a = m.M
a:
	*(*int32)(unsafe.Add(a, uint32(L))) = q
	E = 0
f:
	return E
h:
	v = int32(*(*uint8)(unsafe.Add(a, _consts[119])))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if h == 0 {
		j = v
		k = h
		goto d
	}
	if h != v&255 {
		j = v
		k = h
		goto d
	}
	w = b + 1
	x = 16917318
j:
	y = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if i == 0 {
		j = y
		k = i
		goto d
	}
	H = 1
	if i == y&255 {
		w = w + H
		x = x + H
		goto j
	}
	j = y
	k = i
d:
	if k-j&255 == 0 {
		q = 2
		goto c
	}
	z = int32(*(*uint8)(unsafe.Add(a, _consts[120])))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if l == 0 {
		o = z
		p = l
		goto e
	}
	if l != z&255 {
		o = z
		p = l
		goto e
	}
	A = b + 1
	B = 16938036
k:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	n = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if n == 0 {
		o = C
		p = n
		goto e
	}
	I = 1
	if n == C&255 {
		A = A + I
		B = B + I
		goto k
	}
	o = C
	p = n
e:
	if p-o&255 == 0 {
		q = 3
		goto c
	}
	J = Fn12684(m, b)
	a = m.M
	if -1 < J {
		goto l
	}
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, U, 16901505)
	a = m.M
	D = T
m:
	if D == 0 {
		E = F
		goto f
	}
	q = D
	goto c
l:
	K = 0
	V = Fn3049(m, b, J, 1, K, K)
	a = m.M
	D = V
	goto m
}
func Fn6629(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, b, g, p, d, h, q, r, s, t, u, v, i, j, w, x int32
	var y, z, A, B, C, e, f, D, E, k, F, G, l, H, n, c int32
	_, _ = B, E
	o = m.G0
	b = o - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 92
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = b + 48
	g = 16
	p = m.G0
	d = p - g
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + g
	h = 4
	q = *(*int32)(unsafe.Add(a, uint32(l1+h)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(q+87))))
	if r&h != 0 {
		u = *(*int32)(unsafe.Add(a, uint32(l1+8)))
		v = Fn4229(m, l1, l1+16, u, 16874989, d+12, 0)
		a = m.M
		i = v
	} else {
		s = 0
		t = *(*int32)(unsafe.Add(a, _consts[6]))
		Fn4115(m, t, 16925506)
		a = m.M
		i = s
	}
	m.G0 = d + 16
	if i != 0 {
		j = *(*int32)(unsafe.Add(a, uint32(b)+92))
		if j != 1 {
			*(*int32)(unsafe.Add(a, uint32(b))) = j
			z = 0
			A = *(*int32)(unsafe.Add(a, _consts[0]))
			B = Fn4102(m, A, 16957944, b)
			a = m.M
			Fn514(m, b+48)
			a = m.M
			c = z
		} else {
			w = *(*int32)(unsafe.Add(a, uint32(b)+56))
			if w == 4 {
				C = *(*int32)(unsafe.Add(a, uint32(b)+48))
				e = Fn12467(m, 1, C, b+32, 16)
				a = m.M
				if e != 0 {
					Fn514(m, b+48)
					a = m.M
					k = Fn12684(m, e)
					a = m.M
					if -1 < k {
						l = 0
						H = Fn3049(m, e, k, 1, l, l)
						a = m.M
						n = H
					} else {
						F = 0
						G = *(*int32)(unsafe.Add(a, _consts[33]))
						Fn4115(m, G, 16901505)
						a = m.M
						n = F
					}
					c = n
				} else {
					f = 0
					D = *(*int32)(unsafe.Add(a, _consts[25]))
					E = Fn4138(m, D, f, f)
					a = m.M
					Fn514(m, b+48)
					a = m.M
					c = f
				}
			} else {
				x = 0
				y = *(*int32)(unsafe.Add(a, _consts[0]))
				Fn4115(m, y, 16903192)
				a = m.M
				Fn514(m, b+48)
				a = m.M
				c = x
			}
		}
	} else {
		c = 0
	}
	m.G0 = b + 96
	return c
}
func Fn6651(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, u, b, v, e, j, w, x, y, z, A, B, k, l, C, D int32
	var c, i, E, F, n, o, p, G, H, q, f, r, s, g, I, J int32
	var t, K, d int32
	var L int64
	h = 0
	u = m.G0
	b = u - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 8
	v = m.G0
	e = v - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	j = 4
	w = *(*int32)(unsafe.Add(a, uint32(l1+j)))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(w+87))))
	if x&j != 0 {
		goto e
	}
	y = 0
	z = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, z, 16925506)
	a = m.M
	k = y
f:
	m.G0 = e + 16
	if k == 0 {
		d = h
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if -1 < l {
		goto g
	}
	C = 0
	D = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, D, 16786730)
	a = m.M
	d = C
a:
	m.G0 = b + 32
	return d
e:
	A = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	B = Fn4229(m, l1, l1+16, A, 16786721, e+12, 0)
	a = m.M
	k = B
	goto f
g:
	c = Fn742(m, l, 0)
	a = m.M
	if c == 0 {
		d = h
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if i == 0 {
		n = c
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(c+264)))
	if E == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(i+20)))
	o = F
i:
	p = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if p != 0 {
		goto j
	}
	t = 0
k:
	K = Fn743(m, c, t)
	a = m.M
	d = K
	goto a
c:
	o = n
	goto i
h:
	n = i + 16
	goto c
j:
	G = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = o
	L = *(*int64)(unsafe.Add(a, uint32(l0+32)))
	H = Fn6646(m, l0, 0, 3252, b+16, L)
	a = m.M
	if H <= -1 {
		goto l
	}
	q = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if -1 < q {
		t = q
		goto k
	}
l:
	if c == 0 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+256)))
	if f == 0 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < r {
		goto b
	}
	s = r + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = s
	if s != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
b:
	g = *(*int32)(unsafe.Add(a, _consts[14]))
	I = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121])))
	if I != 0 {
		goto m
	}
	J = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(c))) = J
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[121]))) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[122]))) = c
n:
	d = 0
	goto a
d:
	goto n
m:
	Fn2364(m, c)
	a = m.M
	goto d
}
func Fn6682(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var Q, ay, R, c, d, i, S, e, p, j, q, r, T, U, V, s int32
	var W, az, X, t, u, f, v, w, x, Y, Z, aa, y, ab, aA, ac int32
	var z, A, aB, h, k, l, B, C, ad, ae, af, D, ag, aC, ah, E int32
	var F, G, n, H, I, ai, aj, ak, J, al, aD, am, K, L, an, ao int32
	var aE, aF, N, ap, b, aG, aq, ar, as, O, aH, aI, at, au, av, P int32
	var aw, ax, aJ, g, o int32
	if l2 == 2 {
		goto o
	}
	Q = 2
	ay = Fn4244(m, 16784275, l2, Q, Q)
	a = m.M
	if ay == 0 {
		return 0
	}
o:
	R = 4
	c = *(*int32)(unsafe.Add(a, uint32(l1+R)))
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(d+R)))
	S = 12
	e = *(*int32)(unsafe.Add(a, uint32(l0+S)))
	p = *(*int32)(unsafe.Add(a, uint32(e+S)))
	if i == p {
		h = p
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if i == j {
		h = p
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(i+172)))
	if q != 0 {
		goto p
	}
	r = i
q:
	if r != j {
		goto r
	}
	u = 1
i:
	f = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if u != 0 {
		h = f
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(d+4)))
	if v == f {
		h = f
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(v+172)))
	if w != 0 {
		goto s
	}
	x = v
t:
	if x != f {
		goto u
	}
	A = 1
j:
	if A == 0 {
		goto k
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e+12)))
	h = aB
b:
	k = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if k == h {
		goto c
	}
	l = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if k == l {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(k+172)))
	if B != 0 {
		goto v
	}
	C = k
w:
	if C != l {
		goto x
	}
	F = 1
l:
	if F != 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(c+4)))
	n = *(*int32)(unsafe.Add(a, uint32(e+12)))
	if G == n {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(G+172)))
	if H != 0 {
		goto y
	}
	I = G
z:
	if I != n {
		goto A
	}
	L = 1
m:
	if L == 0 {
		goto k
	}
c:
	an = *(*int32)(unsafe.Add(a, uint32(d+48)))
	if an != 0 {
		goto B
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < ao {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = ao + 1
C:
	*(*int32)(unsafe.Add(a, uint32(d+48))) = c
D:
	g = 0
a:
	o = g
d:
	if o != 0 {
		return 0
	}
k:
	return 20199788
e:
	u = t
	goto i
p:
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(q+8)))
	if V < 1 {
		t = U
		goto e
	}
	s = q + 16
	W = V
E:
	az = *(*int32)(unsafe.Add(a, uint32(s)))
	if az == j {
		goto F
	}
	X = W + -1
	if X == 0 {
		t = U
		goto e
	}
	s = s + 4
	W = X
	goto E
G:
	t = base.B2i32(j == 20218840)
	goto e
r:
	T = *(*int32)(unsafe.Add(a, uint32(r+128)))
	if T != 0 {
		r = T
		goto q
	}
	goto G
F:
	u = 1
	goto i
f:
	A = z
	goto j
s:
	Z = 0
	aa = *(*int32)(unsafe.Add(a, uint32(w+8)))
	if aa < 1 {
		z = Z
		goto f
	}
	y = w + 16
	ab = aa
H:
	aA = *(*int32)(unsafe.Add(a, uint32(y)))
	if aA == f {
		goto I
	}
	ac = ab + -1
	if ac == 0 {
		z = Z
		goto f
	}
	y = y + 4
	ab = ac
	goto H
J:
	z = base.B2i32(f == 20218840)
	goto f
u:
	Y = *(*int32)(unsafe.Add(a, uint32(x+128)))
	if Y != 0 {
		x = Y
		goto t
	}
	goto J
I:
	A = 1
	goto j
g:
	F = E
	goto l
v:
	ae = 0
	af = *(*int32)(unsafe.Add(a, uint32(B+8)))
	if af < 1 {
		E = ae
		goto g
	}
	D = B + 16
	ag = af
K:
	aC = *(*int32)(unsafe.Add(a, uint32(D)))
	if aC == l {
		goto L
	}
	ah = ag + -1
	if ah == 0 {
		E = ae
		goto g
	}
	D = D + 4
	ag = ah
	goto K
M:
	E = base.B2i32(l == 20218840)
	goto g
x:
	ad = *(*int32)(unsafe.Add(a, uint32(C+128)))
	if ad != 0 {
		C = ad
		goto w
	}
	goto M
L:
	F = 1
	goto l
h:
	L = K
	goto m
y:
	aj = 0
	ak = *(*int32)(unsafe.Add(a, uint32(H+8)))
	if ak < 1 {
		K = aj
		goto h
	}
	J = H + 16
	al = ak
N:
	aD = *(*int32)(unsafe.Add(a, uint32(J)))
	if aD == n {
		goto O
	}
	am = al + -1
	if am == 0 {
		K = aj
		goto h
	}
	J = J + 4
	al = am
	goto N
P:
	K = base.B2i32(n == 20218840)
	goto h
A:
	ai = *(*int32)(unsafe.Add(a, uint32(I+128)))
	if ai != 0 {
		I = ai
		goto z
	}
	goto P
O:
	L = 1
	goto m
B:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(d+57))))
	if aE != 0 {
		aF = Fn2468(m, an, c)
		a = m.M
		o = aF
		goto d
	}
	N = -1
	ap = 0
	b = Fn2459(m, ap)
	a = m.M
	if b == ap {
		g = N
		goto a
	}
	aG = Fn2468(m, b, c)
	a = m.M
	if aG == 0 {
		goto Q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < aq {
		g = N
		goto a
	}
	ar = -1
	as = aq + ar
	*(*int32)(unsafe.Add(a, uint32(b))) = as
	if as != 0 {
		g = ar
		goto a
	}
	Fn2143(m, b)
	a = m.M
	o = -1
	goto d
Q:
	O = d + 48
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	aI = Fn2468(m, b, aH)
	a = m.M
	if aI == 0 {
		goto R
	}
	at = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < at {
		g = N
		goto a
	}
	au = -1
	av = at + au
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	if av != 0 {
		g = au
		goto a
	}
	Fn2143(m, b)
	a = m.M
	o = -1
	goto d
R:
	P = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = b
	aw = *(*int32)(unsafe.Add(a, uint32(P)))
	if 1073741823 < aw {
		goto n
	}
	ax = aw + -1
	*(*int32)(unsafe.Add(a, uint32(P))) = ax
	if ax != 0 {
		goto n
	}
	Fn2143(m, P)
	a = m.M
n:
	aJ = 1
	*(*uint8)(unsafe.Add(a, uint32(d+57))) = uint8(aJ)
	goto D
}
func Fn6705(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, h, r, i, j, s, k, t, u, d, v, w, l, x, y, f int32
	var z, A, e, B, n, o, c, g, p, q, C, D, E int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b == 0 {
		C = 0
		D = *(*int32)(unsafe.Add(a, _consts[123]))
		E = *(*int32)(unsafe.Add(a, _consts[2]))
		Fn4106(m, E, D, C)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l2))) = 0
		return -1
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < h {
	} else {
		*(*int32)(unsafe.Add(a, uint32(b))) = h + 1
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	r = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if r != 0 {
		u = m.G0
		d = u - 16
		m.G0 = d
		v = *(*int32)(unsafe.Add(a, uint32(b+4)))
		w = Fn2662(m, v, 20465120)
		a = m.M
		l = *(*int32)(unsafe.Add(a, uint32(w+12)))
		x = *(*int32)(unsafe.Add(a, uint32(b+8)))
		if x != 0 {
			f = 0
			z = Fn6700(m, l, b, d+12)
			a = m.M
			switch z + 1 {
			case 0:
				c = f
			case 1:
				A = *(*int32)(unsafe.Add(a, uint32(d)+12))
				c = A
			default:
				e = *(*int32)(unsafe.Add(a, uint32(d)+12))
				B = *(*int32)(unsafe.Add(a, uint32(e+4)))
				Fn4110(m, B, e)
				a = m.M
				n = *(*int32)(unsafe.Add(a, uint32(e)))
				if 1073741823 < n {
					c = f
				} else {
					o = n + -1
					*(*int32)(unsafe.Add(a, uint32(e))) = o
					if o != 0 {
						c = f
					} else {
						Fn2143(m, e)
						a = m.M
						c = f
					}
				}
			}
		} else {
			y = *(*int32)(unsafe.Add(a, uint32(l+48)))
			Fn4115(m, y, 17017778)
			a = m.M
			c = 0
		}
		m.G0 = d + 16
		if c != 0 {
			*(*int32)(unsafe.Add(a, uint32(l2))) = c
			g = 0
		} else {
			g = -1
		}
	} else {
		i = b + 58
		j = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
		if j&2 != 0 {
			t = *(*int32)(unsafe.Add(a, _consts[3]))
			Fn4115(m, t, 16917078)
			a = m.M
			g = -1
		} else {
			s = j | 2
			*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(s)
			k = *(*int32)(unsafe.Add(a, uint32(b)))
			if 1073741823 < k {
			} else {
				*(*int32)(unsafe.Add(a, uint32(b))) = k + 1
			}
			*(*int32)(unsafe.Add(a, uint32(l2))) = b
			g = 1
		}
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
	} else {
		q = p + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = q
		if q != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return g
}
func Fn6720(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var l, d, b, f, g, h, n, o, p, q, i, r, s, e, j, t int32
	var k, c int32
	l = m.G0
	d = l - 16
	m.G0 = d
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
	g = Fn4243(m, l2, l3, b, l4, 20467052, f, f, b, b, d+12)
	a = m.M
	if g == b {
		c = b
		goto a
	}
	h = g
c:
	n = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if n != 0 {
		goto d
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, p, 17017778)
	a = m.M
	c = o
a:
	m.G0 = d + 16
	return c
d:
	q = *(*int32)(unsafe.Add(a, uint32(l1+448)))
	i = *(*int32)(unsafe.Add(a, uint32(q+12)))
	r = *(*int32)(unsafe.Add(a, uint32(l0+52)))
	if r != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(i+48)))
		Fn4115(m, s, 16915584)
		a = m.M
		c = 0
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(h)))
	j = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < j {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = j + 1
e:
	*(*int32)(unsafe.Add(a, uint32(l0+52))) = 2
	*(*int32)(unsafe.Add(a, uint32(l0+32))) = e
	t = Fn6694(m, i, l0)
	a = m.M
	if t == -1 {
		goto f
	}
	k = 20199788
g:
	c = k
	goto a
f:
	k = 0
	goto g
}
func Fn6743(m *base.Module, l0 int32) int32 {
	a := m.M
	var s, f, b, g, h, i, c, j, k, l, d, n, o, p, e, q int32
	var r int32
	_ = s
	s = Fn6711(m, l0)
	a = m.M
	f = l0 + 68
	b = *(*int32)(unsafe.Add(a, uint32(f)))
	if b == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(f))) = 0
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
	}
	i = l0 + 76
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
	l = l0 + 72
	d = *(*int32)(unsafe.Add(a, uint32(l)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(l))) = 0
		n = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < n {
		} else {
			o = n + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = o
			if o != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	p = l0 + 64
	e = *(*int32)(unsafe.Add(a, uint32(p)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(p))) = 0
		q = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < q {
		} else {
			r = q + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = r
			if r != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	return 0
}
func Fn6849(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var r, T, U, V, e, W, X, Y, j, s, Z, t, aa, u, ab, c int32
	var ac, ad, ae, f, af, v, w, x, y, ag, k, l, z, ah, g, A int32
	var B, ai, C, d, D, E, F, aj, G, ak, H, n, al, am, I, b int32
	var o, an, ao, J, K, L, N, ap, aq, p, O, ar, as, at, P, q int32
	var h, Q, R, i, au, av, aw, S int32
	_, _ = am, at
	if l2 == 2 {
		goto l
	}
	r = 2
	T = Fn4244(m, 16957340, l2, r, r)
	a = m.M
	if T == 0 {
		return 0
	}
l:
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = m.G0
	e = V - 16
	m.G0 = e
	W = Fn1652(m, U, e+12)
	a = m.M
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if X == 0 {
		j = W
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, Y, 16791302)
	a = m.M
	j = -1
m:
	m.G0 = e + 16
	if j != -1 {
		goto n
	}
	s = 0
	Z = *(*int32)(unsafe.Add(a, _consts[2]))
	t = *(*int32)(unsafe.Add(a, uint32(Z+88)))
	if t == s {
		u = s
		goto o
	}
	aa = *(*int32)(unsafe.Add(a, uint32(t+4)))
	u = aa
o:
	if u != 0 {
		return 0
	}
n:
	ab = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	c = Fn506(m, ab)
	a = m.M
	if c == 0 {
		goto p
	}
	if c != 0 {
		goto q
	}
	Fn4146(m, 16961948, 714)
	a = m.M
c:
	C = -1
r:
	d = C
d:
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto e
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto e
	}
	Fn2143(m, c)
	a = m.M
e:
	if d != -1 {
		goto s
	}
p:
	F = 0
	aj = *(*int32)(unsafe.Add(a, _consts[2]))
	G = *(*int32)(unsafe.Add(a, uint32(aj+88)))
	if G == F {
		H = F
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(G+4)))
	H = ak
t:
	if H == 0 {
		goto f
	}
	return 0
u:
	I = 0
	b = Fn742(m, d, I)
	a = m.M
	if b == 0 {
		S = I
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if o == 0 {
		J = b
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(b+264)))
	if an == 0 {
		goto v
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o+20)))
	K = ao
w:
	L = 2147483647
	if uint32(d) < uint32(L) {
		goto x
	}
	N = L
i:
	ap = Fn4271(m)
	a = m.M
	aq = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = aq
	p = Fn12332(m, j, K, N)
	a = m.M
	O = *(*int32)(unsafe.Add(a, _consts[114]))
	Fn4272(m, ap)
	a = m.M
	if -1 < p {
		goto j
	}
	if O != 27 {
		goto j
	}
	ar = Fn6922(m)
	a = m.M
	if ar == 0 {
		goto i
	}
	P = 27
y:
	*(*int32)(unsafe.Add(a, _consts[114])) = P
	q = -1
z:
	if q != -1 {
		goto A
	}
	if b == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(b+256)))
	if h == 0 {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < Q {
		goto a
	}
	R = Q + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = R
	if R != 0 {
		goto a
	}
	Fn2143(m, h)
	a = m.M
a:
	i = *(*int32)(unsafe.Add(a, _consts[14]))
	au = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121])))
	if au != 0 {
		goto B
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(b))) = av
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[121]))) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[122]))) = b
C:
	return 0
f:
	n = 0
	*(*int32)(unsafe.Add(a, _consts[114])) = 28
	al = *(*int32)(unsafe.Add(a, _consts[25]))
	am = Fn4138(m, al, n, n)
	a = m.M
	return n
s:
	if -1 < d {
		goto u
	}
	goto f
q:
	ac = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(ac+87))))
	if ad&1 == 0 {
		ae = *(*int32)(unsafe.Add(a, _consts[5]))
		Fn4115(m, ae, 16952475)
		a = m.M
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if !(15 < uint32(f)) {
		af = *(*int32)(unsafe.Add(a, uint32(c+12)))
		d = af * (1 - f&3)
		goto d
	}
	v = 3
	w = int32(uint32(f) >> (uint(v) % 32))
	x = f & v
	y = w<<2 + c
	ag = *(*int32)(unsafe.Add(a, uint32(y+8)))
	k = ag
	l = y + 4
	z = w + -1
D:
	if 3 < uint32(k) {
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	g = ah | k<<30
	A = z + -1
	if 0 < A {
		k = g
		l = l + -4
		z = A
		goto D
	}
	if g < 0 {
		goto E
	}
	d = g * (1 - x)
	goto d
b:
	ai = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, ai, 16803312)
	a = m.M
	goto c
E:
	if uint32(x) < 2 {
		goto b
	}
	B = -2147483648
	if g == B {
		C = B
		goto r
	}
	goto b
g:
	return S
A:
	aw = Fn743(m, b, q)
	a = m.M
	S = aw
	goto g
h:
	K = J
	goto w
v:
	J = o + 16
	goto h
x:
	N = d
	goto i
j:
	if -1 < p {
		q = p
		goto z
	}
	as = *(*int32)(unsafe.Add(a, _consts[25]))
	at = Fn4140(m, as)
	a = m.M
	P = O
	goto y
k:
	goto C
B:
	Fn2364(m, b)
	a = m.M
	goto k
}
func Fn6950(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var u, S, v, h, T, U, V, d, W, X, Y, w, Z, e, aa, ab int32
	var ac, ad, ae, af, k, ag, x, l, ah, ai, aj, y, ak, al, am, f int32
	var n, z, i, A, an, B, o, j, C, g, ao, p, ap, D, E, F int32
	var G, H, I, q, r, J, K, L, c, s, N, O, b, P, aq, Q int32
	var ar, R, t int32
	_ = Z
	if l2 == 2 {
		goto d
	}
	u = 2
	S = Fn4244(m, 16836024, l2, u, u)
	a = m.M
	if S == 0 {
		return 0
	}
d:
	v = 4
	h = *(*int32)(unsafe.Add(a, uint32(l1+v)))
	T = *(*int32)(unsafe.Add(a, uint32(h+v)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(T+87))))
	if U&16 != 0 {
		goto e
	}
	V = m.G0
	d = V - 16
	m.G0 = d
	W = *(*int32)(unsafe.Add(a, _consts[5]))
	if h != 20199788 {
		goto f
	}
	w = 16921210
g:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 16861008
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 17003081
	*(*int32)(unsafe.Add(a, uint32(d))) = 16836024
	Z = Fn4102(m, W, 16849158, d)
	a = m.M
	m.G0 = d + 16
	return 0
e:
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	aa = *(*int32)(unsafe.Add(a, uint32(e+4)))
	if aa == 20188816 {
		goto h
	}
	ab = 0
	ac = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, ac, 16788531)
	a = m.M
	return ab
f:
	X = *(*int32)(unsafe.Add(a, uint32(h+4)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+12)))
	w = Y
	goto g
h:
	ad = *(*int32)(unsafe.Add(a, uint32(e+4)))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad+87))))
	if ae&2 != 0 {
		goto i
	}
	Fn4146(m, 16961758, 333)
	a = m.M
	k = -1
j:
	if k < 1 {
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, uint32(e+12)))
	x = k
	l = ag
l:
	ah = *(*int32)(unsafe.Add(a, uint32(l)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah+4)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(ai+87))))
	if aj&16 == 0 {
		goto m
	}
	y = x + -1
	if y != 0 {
		x = y
		l = l + 4
		goto l
	}
k:
	am = m.G0
	f = am - 16
	m.G0 = f
	n = *(*int32)(unsafe.Add(a, uint32(e+8)))
	if 749 < n {
		b = 0
		goto a
	}
	z = Fn3113(m, h, f+12)
	a = m.M
	if z != 0 {
		goto n
	}
	b = 0
a:
	m.G0 = f + 16
	if b != 0 {
		t = b
		goto b
	}
	P = 0
	aq = *(*int32)(unsafe.Add(a, _consts[2]))
	Q = *(*int32)(unsafe.Add(a, uint32(aq+88)))
	if Q == P {
		R = P
		goto o
	}
	ar = *(*int32)(unsafe.Add(a, uint32(Q+4)))
	R = ar
o:
	if R != 0 {
		t = b
		goto b
	}
	t = 20199788
b:
	return t
i:
	af = *(*int32)(unsafe.Add(a, uint32(e+8)))
	k = af
	goto j
m:
	ak = 0
	al = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, al, 16840464)
	a = m.M
	return ak
n:
	i = Fn2361(m, 160)
	a = m.M
	if i == 0 {
		goto p
	}
	A = 0
	if !(A < n) {
		Fn2364(m, i)
		a = m.M
		b = A
		goto a
	}
	B = 0
	o = B
	j = B
	C = n
	g = 2147483647
q:
	ao = *(*int32)(unsafe.Add(a, uint32(e+12)))
	p = *(*int32)(unsafe.Add(a, uint32(ao+o)))
	ap = Fn3165(m, h, p)
	a = m.M
	if ap != 0 {
		c = j
		s = g
		goto c
	}
	D = Fn3113(m, p, f+8)
	a = m.M
	if D == 0 {
		goto r
	}
	E = *(*int32)(unsafe.Add(a, uint32(f)+12))
	F = *(*int32)(unsafe.Add(a, uint32(f)+8))
	G = 6
	H = base.I32_div_s((F+E)<<1+G, G)
	I = g + -1
	if H < I {
		goto s
	}
	q = I
t:
	r = Fn5260(m, z, E, D, F, q, i)
	a = m.M
	if q < r {
		c = j
		s = g
		goto c
	}
	J = base.B2i32(j == 0) | base.B2i32(r < g)
	if J != 0 {
		goto u
	}
	K = g
v:
	if J != 0 {
		goto w
	}
	L = j
x:
	c = L
	s = K
c:
	N = C + -1
	if N != 0 {
		o = o + 4
		j = c
		C = N
		g = s
		goto q
	}
	Fn2364(m, i)
	a = m.M
	if c != 0 {
		goto y
	}
	b = 0
	goto a
p:
	an = Fn4136(m)
	a = m.M
	b = an
	goto a
r:
	Fn2364(m, i)
	a = m.M
	b = 0
	goto a
s:
	q = H
	goto t
u:
	K = r
	goto v
w:
	L = p
	goto x
y:
	O = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < O {
		b = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = O + 1
	b = c
	goto a
}
func Fn6993(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var U, h, c, p, q, r, V, b, s, t, W, j, X, k, u, v int32
	var Y, Z, w, x, l, y, z, A, B, C, f, aa, D, E, n, g int32
	var F, G, H, o, I, ab, d, J, ac, K, L, N, ad, O, ae, af int32
	var ag, ah, ai, i, P, Q, R, S, T, e int32
	_ = ai
	U = m.G0
	h = U - 16
	m.G0 = h
	c = Fn6982(m, l0)
	a = m.M
	if c != 0 {
		goto j
	}
	e = 0
a:
	m.G0 = h + 16
	return e
j:
	p = *(*int32)(unsafe.Add(a, _consts[14]))
	if p != 0 {
		goto k
	}
	Fn4733(m, 16797927, 16867061)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn2143(m, c)
	a = m.M
	e = T
	goto a
l:
	I = *(*int32)(unsafe.Add(a, uint32(F+8)))
	ab = m.G0
	d = ab - 16
	m.G0 = d
	J = Fn523(m, c, I, 120)
	a = m.M
	if J != 20200580 {
		i = J
		goto m
	}
	ac = 0
	K = *(*int32)(unsafe.Add(a, _consts[124]))
	if 1073741823 < K {
		goto g
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, _consts[124])) = L
	if L != 0 {
		goto g
	}
	Fn2143(m, 20200580)
	a = m.M
g:
	N = 4
	ad = *(*int32)(unsafe.Add(a, uint32(I+N)))
	O = 12
	ae = *(*int32)(unsafe.Add(a, uint32(ad+O)))
	af = *(*int32)(unsafe.Add(a, uint32(c+N)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+O)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 17004884
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ag
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	ah = *(*int32)(unsafe.Add(a, _consts[5]))
	ai = Fn4102(m, ah, 17046922, d)
	a = m.M
	i = ac
m:
	m.G0 = d + 16
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < P {
		goto h
	}
	Q = P + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	if Q != 0 {
		goto h
	}
	Fn2143(m, g)
	a = m.M
h:
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < R {
		e = i
		goto a
	}
	S = R + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = S
	if S != 0 {
		e = i
		goto a
	}
	T = i
	goto f
d:
	G = *(*int32)(unsafe.Add(a, uint32(c)))
	if G <= 1073741823 {
		goto n
	}
	e = 0
	goto a
k:
	q = h + 12
	r = 0
	V = m.G0
	b = V - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = r
	s = Fn4774(m, p)
	a = m.M
	if s == r {
		goto c
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = t
	W = Fn1798(m, s, 20286676, b+8)
	a = m.M
	if W < t {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if j == 0 {
		goto b
	}
	if j == 20199788 {
		goto b
	}
	X = Fn3365(m, j, b+12)
	a = m.M
	if -1 < X {
		goto o
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < u {
		goto c
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(k))) = v
	if v != 0 {
		goto c
	}
	Fn2143(m, k)
	a = m.M
c:
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	B = -1
p:
	m.G0 = b + 16
	if B < 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if C != 0 {
		g = C
		goto q
	}
	f = Fn3051(m, 16922022)
	a = m.M
	if f != 0 {
		goto r
	}
	n = 0
s:
	if n == 0 {
		goto d
	}
	g = n
q:
	F = *(*int32)(unsafe.Add(a, uint32(g+12)))
	if F != 0 {
		goto l
	}
	goto d
b:
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(q))) = A
	B = base.B2i32(A != 0)
	goto p
o:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if Y != 20199788 {
		goto e
	}
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Z
	w = *(*int32)(unsafe.Add(a, _consts[125]))
	if 1073741823 < w {
		goto e
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, _consts[125])) = x
	if x != 0 {
		goto e
	}
	Fn2143(m, 20199788)
	a = m.M
e:
	l = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1073741823 < y {
		goto b
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(l))) = z
	if z != 0 {
		goto b
	}
	Fn2143(m, l)
	a = m.M
	goto b
r:
	aa = Fn4395(m, f)
	a = m.M
	D = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < D {
		goto i
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = E
	if E != 0 {
		goto i
	}
	Fn2143(m, f)
	a = m.M
i:
	n = aa
	goto s
n:
	H = G + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = H
	o = 0
	if H == o {
		T = o
		goto f
	}
	e = o
	goto a
}
func Fn7001(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var x, I, b, J, K, L, y, N, c, d, g, e, z, f, O, A int32
	var P, Q, l, h, n, o, R, B, S, T, q, C, U, D, V, i int32
	var W, X, j, r, Y, Z, aa, E, ab, ac, F, G, s, t, u, v int32
	var ad, k, ae, af, H, w, ag, ah, p int32
	x = 0
	I = m.G0
	b = I - 32
	m.G0 = b
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J<<8 | K
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = L
	if l2 != 0 {
		goto h
	}
	y = l1
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = y + N
	c = b + 28
	d = b + 24
	g = b + 20
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	z = e & 3
	f = *(*int32)(unsafe.Add(a, uint32(d)))
	if f != 2 {
		goto d
	}
	if z != 0 {
		goto d
	}
	O = base.I32_rem_u_s(e, int32(400))
	A = 29
	P = base.I32_rem_u_s(e, int32(100))
	if P != 0 {
		l = A
		goto e
	}
	if O == 0 {
		l = A
		goto e
	}
d:
	Q = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[126])))
	l = Q
e:
	h = *(*int32)(unsafe.Add(a, uint32(g)))
	if h < 1 {
		goto j
	}
	if h <= l {
		goto a
	}
j:
	if h != 0 {
		goto k
	}
	n = f + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = n
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	if n < 1 {
		goto l
	}
	if n != 2 {
		goto f
	}
	if o&3 != 0 {
		goto f
	}
	R = base.I32_rem_u_s(o, int32(400))
	B = 29
	S = base.I32_rem_u_s(o, int32(100))
	if S != 0 {
		q = B
		goto g
	}
	if R == 0 {
		q = B
		goto g
	}
f:
	T = *(*int32)(unsafe.Add(a, uint32(n<<2)+uint32(_consts[126])))
	q = T
g:
	*(*int32)(unsafe.Add(a, uint32(g))) = q
a:
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(ab+-1) < 9999 {
		F = 0
		goto m
	}
n:
	ac = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, ac, 16931089)
	a = m.M
	F = -1
m:
	G = F
o:
	if G < 0 {
		p = x
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(b)+20))
	t = *(*int32)(unsafe.Add(a, uint32(b)+24))
	u = *(*int32)(unsafe.Add(a, uint32(b)+28))
	v = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if v != 20476976 {
		goto p
	}
	ad = Fn6952(m, u, t, s, 20476976)
	a = m.M
	p = ad
c:
	m.G0 = b + 32
	return p
h:
	y = x - l1
	goto i
l:
	*(*int32)(unsafe.Add(a, uint32(c))) = o + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = 12
	*(*int32)(unsafe.Add(a, uint32(g))) = 31
	goto a
k:
	if h != l+1 {
		goto q
	}
	C = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = f + C
	*(*int32)(unsafe.Add(a, uint32(g))) = C
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if U < 13 {
		goto a
	}
	D = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	V = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(c))) = V + D
	goto a
q:
	i = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[127])))
	if f < 3 {
		j = i
		goto b
	}
	if z != 0 {
		j = i
		goto b
	}
	W = base.I32_rem_u_s(e, int32(100))
	if W == 0 {
		goto r
	}
	j = i + 1
b:
	r = e + -1
	Y = base.I32_div_s(r, int32(4))
	Z = base.I32_div_s(r, int32(-100))
	aa = base.I32_div_s(r, int32(400))
	E = e*365 + Y + Z + aa + h + j
	if uint32(E+-3652425) < 4291315237 {
		goto n
	}
	Fn6971(m, E+-365, c, d, g)
	a = m.M
	G = 0
	goto o
r:
	X = base.I32_rem_u_s(e, int32(400))
	if X != 0 {
		j = i
		goto b
	}
	j = i + 1
	goto b
p:
	if v == 20479068 {
		k = 0
		ae = Fn6953(m, u, t, s, k, k, k, k, 20199788, k, 20479068)
		a = m.M
		p = ae
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = s
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b))) = u
	af = m.G0
	H = 16
	w = af - H
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = b
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	ah = Fn867(m, ag, v, 16899128, b)
	a = m.M
	m.G0 = w + H
	p = ah
	goto c
}
func Fn7014(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var p, b, q, h, d, i, j, k, e, r, s, f, t, l, g, u int32
	var v, w, x, y, z, c, n, A, B, o int32
	p = m.G0
	b = p - 32
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0+13))))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l0+14))))
	d = q<<8 | h
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0+16))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l0+15))))
	k = j << 2
	e = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[127])))
	if uint32(j) < 3 {
		f = e
	} else {
		if h&3 != 0 {
			f = e
		} else {
			r = base.I32_rem_u_s(d, int32(100))
			if r == 0 {
				s = base.I32_rem_u_s(d, int32(400))
				if s != 0 {
					f = e
				} else {
					f = e + 1
				}
			} else {
				f = e + 1
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(b+24))) = d
	*(*int32)(unsafe.Add(a, uint32(b+20))) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	t = *(*int32)(unsafe.Add(a, uint32(k)+uint32(_consts[128])))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i
	l = -1
	g = d + l
	u = base.I32_div_s(g, int32(4))
	v = base.I32_div_s(g, int32(-100))
	w = base.I32_div_s(g, int32(400))
	x = base.I32_rem_s(d*365+(i+u)+v+w+f+-359, int32(7))
	y = *(*int32)(unsafe.Add(a, uint32(x<<2)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(b))) = y
	z = m.G0
	c = z - 48
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b
	n = c + 12
	Fn2993(m, n)
	a = m.M
	A = Fn3064(m, n, 16957504, b)
	a = m.M
	if l < A {
		B = Fn3010(m, c+12)
		a = m.M
		o = B
	} else {
		Fn2997(m, c+12)
		a = m.M
		o = 0
	}
	m.G0 = c + 48
	m.G0 = b + 32
	return o
}
func Fn7050(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, f, g, b, h, n, o, e, p, q, i, j, c int32
	_ = q
	k = m.G0
	d = k - 16
	m.G0 = d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if l != 0 {
		f = 20199788
		g = *(*int32)(unsafe.Add(a, uint32(l0+20)))
		if g == f {
			c = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = 20199788
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
			b = Fn872(m, 20302536, d+8, -2147483646, 0)
			a = m.M
			if b != 0 {
				if b != 20199788 {
					h = *(*int32)(unsafe.Add(a, uint32(b+4)))
					n = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
					if n&16 == 0 {
						o = *(*int32)(unsafe.Add(a, uint32(h+12)))
						*(*int32)(unsafe.Add(a, uint32(d))) = o
						e = 0
						p = *(*int32)(unsafe.Add(a, _consts[5]))
						q = Fn4102(m, p, 17047312, d)
						a = m.M
						i = *(*int32)(unsafe.Add(a, uint32(b)))
						if 1073741823 < i {
							c = e
						} else {
							j = i + -1
							*(*int32)(unsafe.Add(a, uint32(b))) = j
							if j != 0 {
								c = e
							} else {
								Fn2143(m, b)
								a = m.M
								c = e
							}
						}
					} else {
						c = b
					}
				} else {
					c = b
				}
			} else {
				c = b
			}
		}
	} else {
		c = 20199788
	}
	m.G0 = d + 16
	return c
}
func Fn7094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, d, l, f, g, b, h, n, o, e, p, q, i, j, c int32
	_ = q
	k = m.G0
	d = k - 16
	m.G0 = d
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0+12))))
	if l != 0 {
		f = 20199788
		g = *(*int32)(unsafe.Add(a, uint32(l0+24)))
		if g == f {
			c = f
		} else {
			*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0
			*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
			b = Fn872(m, 20302536, d+8, -2147483646, 0)
			a = m.M
			if b != 0 {
				if b != 20199788 {
					h = *(*int32)(unsafe.Add(a, uint32(b+4)))
					n = int32(*(*uint8)(unsafe.Add(a, uint32(h+87))))
					if n&16 == 0 {
						o = *(*int32)(unsafe.Add(a, uint32(h+12)))
						*(*int32)(unsafe.Add(a, uint32(d))) = o
						e = 0
						p = *(*int32)(unsafe.Add(a, _consts[5]))
						q = Fn4102(m, p, 17047312, d)
						a = m.M
						i = *(*int32)(unsafe.Add(a, uint32(b)))
						if 1073741823 < i {
							c = e
						} else {
							j = i + -1
							*(*int32)(unsafe.Add(a, uint32(b))) = j
							if j != 0 {
								c = e
							} else {
								Fn2143(m, b)
								a = m.M
								c = e
							}
						}
					} else {
						c = b
					}
				} else {
					c = b
				}
			} else {
				c = b
			}
		}
	} else {
		c = 20199788
	}
	m.G0 = d + 16
	return c
}
func Fn7184(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, i, d, c, w, x, y, z, p, q, e, A, B, C, D, r int32
	var l, f, E, F, G, H, s, n, g, I, J, K, L, t, o, h int32
	var N, O, P, Q, u, j, R, S, T, U, v, b int32
	k = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	d = Fn2641(m, k, 20481812, k, l0, k)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = d
	c = -1
	if d == 0 {
		b = c
		goto a
	}
	w = Fn2607(m, d)
	a = m.M
	if w != 0 {
		goto b
	}
	x = Fn2677(m, d)
	a = m.M
	if 0 <= x {
		goto b
	}
	p = -1
h:
	if p < 0 {
		b = c
		goto a
	}
	q = 0
	e = Fn2641(m, q, 20481832, q, l0, 20191392)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+4))) = e
	if e == 0 {
		b = c
		goto a
	}
	A = Fn2607(m, e)
	a = m.M
	if A != 0 {
		goto c
	}
	B = Fn2677(m, e)
	a = m.M
	if 0 <= B {
		goto c
	}
	r = -1
i:
	if r < 0 {
		b = c
		goto a
	}
	l = 0
	f = Fn2641(m, l, 20481852, l, l0, l)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = f
	if f == 0 {
		b = c
		goto a
	}
	E = Fn2607(m, f)
	a = m.M
	if E != 0 {
		goto d
	}
	F = Fn2677(m, f)
	a = m.M
	if 0 <= F {
		goto d
	}
	s = -1
j:
	if s < 0 {
		b = c
		goto a
	}
	n = 0
	g = Fn2641(m, n, 20481872, n, l0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = g
	if g == 0 {
		b = c
		goto a
	}
	I = Fn2607(m, g)
	a = m.M
	if I != 0 {
		goto e
	}
	J = Fn2677(m, g)
	a = m.M
	if 0 <= J {
		goto e
	}
	t = -1
k:
	if t < 0 {
		b = c
		goto a
	}
	o = 0
	h = Fn2641(m, o, 20481892, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+16))) = h
	if h == 0 {
		b = c
		goto a
	}
	N = Fn2607(m, h)
	a = m.M
	if N != 0 {
		goto f
	}
	O = Fn2677(m, h)
	a = m.M
	if 0 <= O {
		goto f
	}
	u = -1
l:
	if u < 0 {
		b = c
		goto a
	}
	j = 20195064
	R = Fn2607(m, j)
	a = m.M
	if R != 0 {
		goto g
	}
	S = Fn2677(m, j)
	a = m.M
	if 0 <= S {
		goto g
	}
	v = -1
m:
	b = v >> 31
a:
	return b
b:
	y = Fn2618(m, d)
	a = m.M
	z = Fn4653(m, l0, y, d)
	a = m.M
	p = z
	goto h
c:
	C = Fn2618(m, e)
	a = m.M
	D = Fn4653(m, l0, C, e)
	a = m.M
	r = D
	goto i
d:
	G = Fn2618(m, f)
	a = m.M
	H = Fn4653(m, l0, G, f)
	a = m.M
	s = H
	goto j
e:
	K = Fn2618(m, g)
	a = m.M
	L = Fn4653(m, l0, K, g)
	a = m.M
	t = L
	goto k
f:
	P = Fn2618(m, h)
	a = m.M
	Q = Fn4653(m, l0, P, h)
	a = m.M
	u = Q
	goto l
g:
	T = Fn2618(m, j)
	a = m.M
	U = Fn4653(m, l0, T, j)
	a = m.M
	v = U
	goto m
}
func Fn7215(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var o, p, q, K, L, N, r, s, g, k, c, t, u, v, w, x int32
	var O, P, Q, y, R, z, A, B, C, b, S, h, i, T, U, e int32
	var V, D, j, E, F, d, W, G, H, l, n, I, f, J int32
	_, _ = V, W
	o = 0
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if p+-1 < o {
		b = o
		goto b
	}
	q = l0 + 28
	K = *(*int32)(unsafe.Add(a, uint32(q)))
	L = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	N = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	r = 0
	s = p
	g = L
	k = N
e:
	c = *(*int32)(unsafe.Add(a, uint32(g+k<<2+4)))
	t = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < t {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = t + 1
f:
	u = Fn2161(m, c, l1, 2)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < v {
		goto c
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = w
	if w != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
c:
	x = 0
	if u < x {
		J = x
		goto d
	}
	O = *(*int32)(unsafe.Add(a, uint32(q)))
	if K == O {
		goto g
	}
	P = 0
	Q = *(*int32)(unsafe.Add(a, _consts[3]))
	Fn4115(m, Q, 16886624)
	a = m.M
	return P
d:
	return J
b:
	if 1029 < uint32(b+5) {
		goto h
	}
	f = b<<4 + 20253584
a:
	J = f
	goto d
i:
	b = B
	goto b
g:
	y = k + 1
	if y != 64 {
		z = g
		A = y
		goto j
	}
	R = *(*int32)(unsafe.Add(a, uint32(g+260)))
	z = R
	A = 0
j:
	B = u + r
	C = s + -1
	if 0 < C {
		r = B
		s = C
		g = z
		k = A
		goto e
	}
	goto i
h:
	if 2147483646 < uint32(b+1073741823) {
		goto k
	}
	S = 0
	h = *(*int32)(unsafe.Add(a, _consts[14]))
	i = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30])))
	if i == S {
		goto l
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[30]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[31]))) = U + -1
	Fn2196(m, i)
	a = m.M
	j = i
m:
	E = b >> 31
	*(*int32)(unsafe.Add(a, uint32(j+12))) = b ^ E - E
	F = 8
	*(*int32)(unsafe.Add(a, uint32(j+F))) = int32(uint32(b)>>30)&2 | F
	f = j
	goto a
k:
	d = Fn2371(m, 20)
	a = m.M
	if d != 0 {
		goto n
	}
	W = Fn4136(m)
	a = m.M
	f = 0
	goto a
l:
	e = Fn2371(m, 16)
	a = m.M
	if e == 0 {
		V = Fn4136(m)
		a = m.M
		f = 0
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20190420
	D = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < D {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = D + 1
o:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+8))) = 1
	j = e
	goto m
n:
	G = b >> 31
	*(*int32)(unsafe.Add(a, uint32(d+4))) = 20190420
	H = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < H {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = H + 1
p:
	Fn2196(m, d)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d+8))) = int32(uint32(b)>>30)&2 | 16
	l = d + 12
	n = b ^ G - G
q:
	*(*int32)(unsafe.Add(a, uint32(l))) = n & 1073741823
	I = int32(uint32(n) >> 30)
	if I != 0 {
		l = l + 4
		n = I
		goto q
	}
	f = d
	goto a
}
func Fn7232(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, x, d, f, k, Q, i, R, S, T, U, g, V, W, l, X int32
	var Y, y, n, z, A, Z, aa, B, b, C, j, ab, D, o, p, E int32
	var F, G, q, H, ac, I, r, s, t, ad, J, h, K, ae, af, L int32
	var u, ag, c, v, ah, ai, aj, ak, w, N, O, e int32
	_ = U
	P = m.G0
	x = 16
	d = P - x
	m.G0 = d
	f = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	k = 20481832
	Q = m.G0
	i = Q - x
	m.G0 = i
	R = *(*int32)(unsafe.Add(a, uint32(f+4)))
	S = *(*int32)(unsafe.Add(a, uint32(R+84)))
	if S < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = f
	T = *(*int32)(unsafe.Add(a, _consts[5]))
	U = Fn4102(m, T, 16801792, i)
	a = m.M
	b = -1
b:
	m.G0 = i + 16
	if b < 0 {
		e = 0
		goto a
	}
	if b != 0 {
		goto j
	}
	C = l0
k:
	j = *(*int32)(unsafe.Add(a, uint32(C+4)))
	if j == 20194384 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if ab&536870912 != 0 {
		goto c
	}
	D = 20194384
	o = *(*int32)(unsafe.Add(a, uint32(j+172)))
	if o != 0 {
		goto l
	}
	p = j
m:
	if p != D {
		goto n
	}
	s = 1
e:
	if s != 0 {
		goto c
	}
	e = 20200580
a:
	m.G0 = d + 16
	return e
i:
	g = 0
	V = int32(*(*uint8)(unsafe.Add(a, uint32(f+85))))
	if V&2 == g {
		b = g
		goto b
	}
	W = *(*int32)(unsafe.Add(a, uint32(f+456)))
	if W == k {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(f+172)))
	if l != 0 {
		goto o
	}
	X = *(*int32)(unsafe.Add(a, uint32(f+168)))
	Y = Fn2663(m, X, k)
	a = m.M
	if Y == 0 {
		b = g
		goto b
	}
f:
	b = 1
	goto b
o:
	y = *(*int32)(unsafe.Add(a, uint32(l+8)))
	if y < 2 {
		b = g
		goto b
	}
	n = l + 20
	z = y + -1
p:
	A = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(A+85))))
	if Z&2 == 0 {
		goto q
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A+456)))
	if aa == k {
		goto f
	}
q:
	B = z + -1
	if B != 0 {
		n = n + 4
		z = B
		goto p
	}
	b = g
	goto b
c:
	if b != 0 {
		goto r
	}
	t = l1
s:
	ad = *(*int32)(unsafe.Add(a, uint32(t+4)))
	J = *(*int32)(unsafe.Add(a, uint32(t+32)))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0
	if J != 0 {
		goto t
	}
	K = 20199788
u:
	*(*int32)(unsafe.Add(a, uint32(d))) = K
	ae = 0
	af = m.G0
	L = 16
	u = af - L
	m.G0 = u
	ag = *(*int32)(unsafe.Add(a, _consts[2]))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = d
	c = Fn874(m, ag, ae, ad, d)
	a = m.M
	m.G0 = u + L
	if c == 0 {
		e = h
		goto a
	}
	if c == 0 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if l1 == 0 {
		goto v
	}
	ah = *(*int32)(unsafe.Add(a, uint32(v+84)))
	if ah&536870912 != 0 {
		goto w
	}
v:
	if v == 20194384 {
		goto x
	}
	ai = Fn2626(m, v, 20194384)
	a = m.M
	if ai == 0 {
		goto g
	}
x:
	aj = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aj, 16792923)
	a = m.M
	w = -1
h:
	if w != 0 {
		goto y
	}
	e = c
	goto a
j:
	C = l1
	goto k
d:
	s = r
	goto e
l:
	F = 0
	G = *(*int32)(unsafe.Add(a, uint32(o+8)))
	if G < 1 {
		r = F
		goto d
	}
	q = o + 16
	H = G
z:
	ac = *(*int32)(unsafe.Add(a, uint32(q)))
	if ac == D {
		goto A
	}
	I = H + -1
	if I == 0 {
		r = F
		goto d
	}
	q = q + 4
	H = I
	goto z
B:
	r = 0
	goto d
n:
	E = *(*int32)(unsafe.Add(a, uint32(p+128)))
	if E != 0 {
		p = E
		goto m
	}
	goto B
A:
	s = 1
	goto e
r:
	t = l0
	goto s
t:
	K = J
	goto u
y:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < N {
		e = h
		goto a
	}
	O = N + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = O
	if O != 0 {
		e = h
		goto a
	}
	Fn2143(m, c)
	a = m.M
	e = h
	goto a
w:
	ak = Fn1824(m, c, l1, 1, 0)
	a = m.M
	w = ak
	goto h
g:
	Fn4146(m, 16961811, 4369)
	a = m.M
	w = -1
	goto h
}
func Fn7382(m *base.Module, l0 int32) int32 {
	a := m.M
	var k, B, l, n, C, o, p, D, E, q, r, F, G, H, i, I int32
	var J, d, K, L, N, s, e, t, u, O, b, P, c, Q, v, w int32
	var R, S, T, x, U, y, f, z, A int32
	var g, j, h int64
	_, _, _ = E, I, T
	k = *(*int32)(unsafe.Add(a, uint32(l0+104)))
	if 0 < k {
		l = l0 + 48
		n = *(*int32)(unsafe.Add(a, uint32(l)))
		if n == 0 {
			o = k
		} else {
			Fn2364(m, n)
			a = m.M
			C = *(*int32)(unsafe.Add(a, uint32(l0+104)))
			o = C
		}
		p = Fn2361(m, o)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = p
		if p != 0 {
			q = l0 + 96
			r = *(*int32)(unsafe.Add(a, uint32(q)))
			if r == 0 {
			} else {
				Fn2360(m, r)
				a = m.M
			}
			F = *(*int32)(unsafe.Add(a, _consts[98]))
			if F != 0 {
			} else {
				*(*int32)(unsafe.Add(a, _consts[98])) = 1
				G = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
				if G != 0 {
				} else {
					H = 1
					*(*uint8)(unsafe.Add(a, _consts[99])) = uint8(H)
				}
				i = 20245360
				I = Fn12476(m, i)
				a = m.M
				J = Fn12477(m, i, 20131424)
				a = m.M
				if J != 0 {
				} else {
					*(*int32)(unsafe.Add(a, _consts[100])) = i
				}
			}
			d = Fn2357(m, 1)
			a = m.M
			if d == 0 {
			} else {
				K = 0
				*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(K)
			}
			*(*int32)(unsafe.Add(a, uint32(q))) = d
			if d != 0 {
				*(*int32)(unsafe.Add(a, uint32(l0+100))) = 0
				N = *(*int32)(unsafe.Add(a, uint32(l0+104)))
				s = N + -1
				e = s
				for {
					t = 1
					if e&t != 0 {
						e = e >> (uint(t) % 32)
						continue
					}
					break
					break
				}
				if e != 0 {
					u = 0
				} else {
					u = s
				}
				*(*int32)(unsafe.Add(a, uint32(l0+108))) = u
				O = m.G0
				b = O - 16
				m.G0 = b
				P = *(*int32)(unsafe.Add(a, uint32(l0+8)))
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = P
				c = Fn872(m, 20301684, b+12, -2147483647, 0)
				a = m.M
				if c != 0 {
					Q = *(*int32)(unsafe.Add(a, _consts[0]))
					g = Fn7259(m, c, Q)
					a = m.M
					v = *(*int32)(unsafe.Add(a, uint32(c)))
					if 1073741823 < v {
					} else {
						w = v + -1
						*(*int32)(unsafe.Add(a, uint32(c))) = w
						if w != 0 {
						} else {
							Fn2143(m, c)
							a = m.M
						}
					}
					j = -1
					if j < g {
						*(*int64)(unsafe.Add(a, uint32(l0+40))) = g
						h = g
					} else {
						R = Fn4116(m)
						a = m.M
						if R != 0 {
							h = j
						} else {
							*(*int64)(unsafe.Add(a, uint32(b))) = g
							S = *(*int32)(unsafe.Add(a, _consts[25]))
							T = Fn4102(m, S, 16946447, b)
							a = m.M
							h = j
						}
					}
				} else {
					h = -1
				}
				m.G0 = b + 16
				if h != -1 {
				} else {
					x = 0
					U = *(*int32)(unsafe.Add(a, _consts[2]))
					y = U + 88
					f = *(*int32)(unsafe.Add(a, uint32(y)))
					*(*int32)(unsafe.Add(a, uint32(y))) = x
					if f == x {
					} else {
						z = *(*int32)(unsafe.Add(a, uint32(f)))
						if 1073741823 < z {
						} else {
							A = z + -1
							*(*int32)(unsafe.Add(a, uint32(f))) = A
							if A != 0 {
							} else {
								Fn2143(m, f)
								a = m.M
							}
						}
					}
				}
				return 0
			}
			L = *(*int32)(unsafe.Add(a, _consts[3]))
			Fn4115(m, L, 16897783)
			a = m.M
			return -1
		}
		D = *(*int32)(unsafe.Add(a, _consts[2]))
		E = Fn1131(m, D)
		a = m.M
		return -1
	}
	B = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, B, 16909240)
	a = m.M
	return -1
}
func Fn7576(m *base.Module, l0 int32) int32 {
	a := m.M
	var o, F, b, d, G, H, p, I, q, i, J, K, j, r, s, t int32
	var u, L, v, N, w, k, x, e, f, y, z, c, A, g, O, P int32
	var Q, R, S, T, U, h, B, V, W, C, l, D, X, Y, E, n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if -1 < o {
		c = o
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	b = Fn571(m, F)
	a = m.M
	if b == 0 {
		goto g
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if b == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(d+4)))
	H = *(*int32)(unsafe.Add(a, uint32(G+84)))
	if H&33554432 == 0 {
		goto c
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = p + 1
h:
	I = *(*int32)(unsafe.Add(a, uint32(d+16)))
	q = d + 8
	i = *(*int32)(unsafe.Add(a, uint32(q)))
	if I <= i {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = i + 1
	J = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*int32)(unsafe.Add(a, uint32(J+i<<2))) = b
	j = 0
d:
	if j != 0 {
		goto j
	}
	return b
b:
	return n
a:
	A = l0 + 12
	g = *(*int32)(unsafe.Add(a, uint32(A)))
	O = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if O != 0 {
		goto k
	}
	return 0
g:
	u = 0
	L = *(*int32)(unsafe.Add(a, _consts[2]))
	v = *(*int32)(unsafe.Add(a, uint32(L+88)))
	if v == u {
		w = u
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(v+4)))
	w = N
l:
	if w == 0 {
		goto m
	}
	return 0
j:
	r = 0
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < s {
		n = r
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = t
	if t != 0 {
		n = r
		goto b
	}
	Fn2143(m, b)
	a = m.M
	return 0
c:
	Fn4146(m, 16961758, 569)
	a = m.M
	j = -1
	goto d
i:
	K = Fn1565(m, d, b)
	a = m.M
	j = K
	goto d
m:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = k
	x = l0 + 8
	e = *(*int32)(unsafe.Add(a, uint32(x)))
	if e == k {
		c = k
		goto a
	}
	f = 0
	*(*int32)(unsafe.Add(a, uint32(x))) = f
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		c = f
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		c = f
		goto a
	}
	Fn2143(m, e)
	a = m.M
	c = f
	goto a
k:
	P = *(*int32)(unsafe.Add(a, uint32(g+4)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(P+87))))
	if Q&2 != 0 {
		goto n
	}
	R = 0
	S = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, S, 16788557)
	a = m.M
	l = R
e:
	D = c + 1
	X = *(*int32)(unsafe.Add(a, uint32(A)))
	Y = *(*int32)(unsafe.Add(a, uint32(X+8)))
	if D < Y {
		goto o
	}
	E = 0
p:
	*(*int32)(unsafe.Add(a, uint32(l0+16))) = E
	n = l
	goto b
n:
	T = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if uint32(T) <= uint32(c) {
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(g+12)))
	h = *(*int32)(unsafe.Add(a, uint32(U+c<<2)))
	B = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < B {
		C = h
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = B + 1
	l = h
	goto e
f:
	l = C
	goto e
q:
	V = 0
	W = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4110(m, W, 20276752)
	a = m.M
	C = V
	goto f
o:
	E = D
	goto p
}
func Fn7580(m *base.Module, l0 int32) int32 {
	a := m.M
	var d, l, n, b, o, p, c, e, f, g, h, i, j, k int32
	d = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, uint32(d+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l+112)))
d:
	b = m.T0[n].(func(*base.Module, int32) int32)(m, d)
	a = m.M
	if b == 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if o != 1 {
		goto e
	}
	return b
a:
	return 0
e:
	p = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	c = Fn861(m, p, b)
	a = m.M
	if c != 0 {
		goto f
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
	return 0
f:
	g = Fn2162(m, c)
	a = m.M
	h = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = i
	if i != 0 {
		goto b
	}
	Fn2143(m, c)
	a = m.M
b:
	if g == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0+16))) = 1
		return b
	}
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto c
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	if -1 < g {
		goto d
	}
	goto a
	goto a
}
func Fn7584(m *base.Module, l0 int32) int32 {
	a := m.M
	var g, o, p, b, e, q, c, h, i, f, j, k, d, l, n int32
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	o = *(*int32)(unsafe.Add(a, uint32(g+4)))
	p = *(*int32)(unsafe.Add(a, uint32(o+112)))
d:
	b = m.T0[p].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	if b == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if e == 20199788 {
		goto e
	}
	if e != 20151944 {
		goto f
	}
e:
	q = Fn2162(m, b)
	a = m.M
	d = q
b:
	if d != 0 {
		goto g
	}
	return b
a:
	return 0
f:
	c = Fn861(m, e, b)
	a = m.M
	if c != 0 {
		goto h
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
	Fn2143(m, b)
	a = m.M
	return 0
h:
	f = Fn2162(m, c)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < j {
		d = f
		goto b
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = k
	if k != 0 {
		d = f
		goto b
	}
	Fn2143(m, c)
	a = m.M
	d = f
	goto b
g:
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto c
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto c
	}
	Fn2143(m, b)
	a = m.M
c:
	if -1 < d {
		goto d
	}
	goto a
	goto a
}
func Fn7653(m *base.Module, l0 int32) int32 {
	a := m.M
	var n, i, t, o, u, p, v, q, w, e, O, x, y, f, P, z int32
	var A, b, Q, B, r, s, C, c, R, D, E, S, j, k, T, U int32
	var g, V, F, l, G, d, W, H, I, J, h, X, K, L, N int32
	_, _ = Q, V
	n = 0
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	t = Fn2641(m, n, 20494592, n, l0, n)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t == 0 {
		goto a
	}
	o = 0
	u = Fn2641(m, o, 20494612, o, l0, o)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+4))) = u
	if u == 0 {
		goto a
	}
	p = 0
	v = Fn2641(m, p, 20494632, p, l0, p)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+8))) = v
	if v == 0 {
		goto a
	}
	q = 0
	w = Fn2641(m, q, 20494652, q, l0, q)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(i+12))) = w
	if w == 0 {
		goto a
	}
	e = Fn1647(m, 20230612)
	a = m.M
	O = Fn4653(m, l0, 16994521, e)
	a = m.M
	if e == 0 {
		goto b
	}
	x = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < x {
		goto b
	}
	y = x + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	if y != 0 {
		goto b
	}
	Fn2143(m, e)
	a = m.M
b:
	if O < 0 {
		goto a
	}
	f = Fn1647(m, 4)
	a = m.M
	P = Fn4653(m, l0, 16991070, f)
	a = m.M
	if f == 0 {
		goto c
	}
	z = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < z {
		goto c
	}
	A = z + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	if A != 0 {
		goto c
	}
	Fn2143(m, f)
	a = m.M
c:
	if P < 0 {
		goto a
	}
	b = Fn2371(m, 20)
	a = m.M
	if b != 0 {
		goto g
	}
	Q = Fn4136(m)
	a = m.M
	c = 0
h:
	R = Fn4653(m, l0, 16973961, c)
	a = m.M
	if c == 0 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < D {
		goto d
	}
	E = D + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = E
	if E != 0 {
		goto d
	}
	Fn2143(m, c)
	a = m.M
d:
	if R < 0 {
		goto a
	}
	S = 0
	j = *(*int32)(unsafe.Add(a, _consts[14]))
	k = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30])))
	if k == S {
		goto i
	}
	T = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[30]))) = T
	U = *(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(j)+uint32(_consts[31]))) = U + -1
	Fn2196(m, k)
	a = m.M
	l = k
j:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = 268435455
	G = 8
	*(*int32)(unsafe.Add(a, uint32(l+G))) = G
	d = l
k:
	W = Fn4653(m, l0, 16979098, d)
	a = m.M
	if d == 0 {
		goto e
	}
	H = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < H {
		goto e
	}
	I = H + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = I
	if I != 0 {
		goto e
	}
	Fn2143(m, d)
	a = m.M
e:
	if W < 0 {
		goto a
	}
	J = 0
	h = Fn3051(m, 19042176)
	a = m.M
	X = Fn4653(m, l0, 16796444, h)
	a = m.M
	if h == J {
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < K {
		goto f
	}
	L = K + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = L
	if L != 0 {
		goto f
	}
	Fn2143(m, h)
	a = m.M
f:
	if -1 < X {
		N = J
		goto l
	}
a:
	N = -1
l:
	return N
g:
	*(*int32)(unsafe.Add(a, uint32(b+4))) = 20190420
	B = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < B {
		goto m
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = B + 1
m:
	Fn2196(m, b)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+8))) = 16
	r = 2147483647
	s = b + 12
n:
	*(*int32)(unsafe.Add(a, uint32(s))) = r & 1073741823
	C = int32(uint32(r) >> 30)
	if C != 0 {
		r = C
		s = s + 4
		goto n
	}
	c = b
	goto h
i:
	g = Fn2371(m, 16)
	a = m.M
	if g == 0 {
		V = Fn4136(m)
		a = m.M
		d = 0
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(g+4))) = 20190420
	F = *(*int32)(unsafe.Add(a, _consts[32]))
	if 1073741823 < F {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = F + 1
o:
	Fn2196(m, g)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(g+8))) = 1
	l = g
	goto j
}
func Fn7694(m *base.Module, l0 int32) {
	a := m.M
	var b, h, f, i, g, y, j, k, z, A, B, l, C, D, n, c int32
	var o, p, q, d, r, s, t, e, u, v, E, w, x int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	h = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
	} else {
		i = -4
		g = l0 + i
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		j = y & i
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		k = f + 4
		z = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = z&3 | j
		A = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = A
		B = *(*int32)(unsafe.Add(a, _consts[14]))
		l = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = D & 1
	}
	n = l0 + 12
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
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
	q = l0 + 16
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	t = l0 + 20
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
	} else {
		x = w + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = x
		if x != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn7700(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, K, aQ, aR, aS, Y, L, aT, aU, aV, s, aW, Z, aX, aY, t int32
	var N, aZ, c, aa, ab, ac, a0, ad, ae, af, u, v, ag, n, g, a1 int32
	var a2, a3, ah, a4, a5, w, a6, k, x, a7, a8, a9, ai, O, ba, bb int32
	var bc, y, bd, aj, be, bf, P, Q, R, bg, d, ak, al, am, bh, an int32
	var ao, ap, z, A, aq, o, h, bi, bj, bk, ar, bl, bm, B, bn, l int32
	var bo, bp, C, D, bq, br, as, at, S, p, au, av, aw, ax, ay, T int32
	var az, bs, aA, bt, f, aB, E, F, bu, bv, bw, aC, U, bx, by, bz int32
	var G, bA, aD, bB, bC, V, W, X, bD, e, aE, aF, aG, bE, aH, aI int32
	var aJ, H, I, aK, q, i, bF, bG, bH, aL, bI, bJ, J, bK, j, aM int32
	var aN, aO, aP, r int32
	b = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	switch b {
	case 0:
		goto u
	case 1:
		goto v
	default:
	}
	if b != 0 {
		goto w
	}
	f = 20310604
h:
	if f != 0 {
		goto x
	}
	return 0
a:
	return r
v:
	x = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	if x != 0 {
		goto y
	}
	Q = 0
z:
	if Q < 0 {
		r = 0
		goto a
	}
	R = 20199788
	bg = m.G0
	d = bg - 64
	m.G0 = d
	ak = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if ak == R {
		goto A
	}
	al = l0 + Q<<3
	am = al + 40
	bh = *(*int32)(unsafe.Add(a, uint32(am)))
	if -1 < bh {
		goto B
	}
A:
	an = *(*int32)(unsafe.Add(a, _consts[125]))
	if 1073741823 < an {
		l = R
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = an + 1
	l = R
b:
	m.G0 = d + 64
	return l
u:
	K = 20253584
	aQ = Fn558(m, K)
	a = m.M
	if aQ == 0 {
		goto C
	}
	aR = Fn504(m, K, 0)
	a = m.M
	s = aR
D:
	if s < 0 {
		goto e
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if s < aW {
		t = s
		goto l
	}
e:
	Z = -1
	aX = Fn4116(m)
	a = m.M
	if aX != 0 {
		t = Z
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4115(m, aY, 16874696)
	a = m.M
	t = Z
l:
	if t < 0 {
		r = 0
		goto a
	}
	N = 20199788
	aZ = m.G0
	c = aZ - 64
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aa == N {
		goto E
	}
	ab = l0 + t<<3
	ac = ab + 40
	a0 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if -1 < a0 {
		goto F
	}
E:
	ad = *(*int32)(unsafe.Add(a, _consts[125]))
	if 1073741823 < ad {
		k = N
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = ad + 1
	k = N
c:
	m.G0 = c + 64
	return k
C:
	aS = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	Y = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	if Y == 0 {
		goto e
	}
	L = Fn1800(m, Y, K)
	a = m.M
	if L == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(L+4)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(aT+87))))
	if aU&1 == 0 {
		goto e
	}
	aV = Fn1655(m, L)
	a = m.M
	s = aV
	goto D
F:
	ae = Fn7644(m, aa, c+60, c+56, c+52, c+8)
	a = m.M
	if ae == 0 {
		k = 0
		goto c
	}
	af = *(*int32)(unsafe.Add(a, uint32(ab+44)))
	u = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if af < u {
		goto G
	}
	v = u
H:
	ag = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ag < u {
		goto I
	}
	n = u
J:
	g = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if a1 == 0 {
		goto K
	}
	if n != 0 {
		goto i
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(g+4)))
	if a2 != 20155376 {
		goto i
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g+8)))
	if v != a3 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < ah {
		w = g
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = ah + 1
	w = g
m:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a6 == 0 {
		k = w
		goto c
	}
	Fn514(m, c+8)
	a = m.M
	k = w
	goto c
G:
	v = af
	goto H
I:
	n = ag
	goto J
i:
	a5 = Fn739(m, ae+n, v-n)
	a = m.M
	w = a5
	goto m
K:
	a4 = Fn3180(m, g, n, v)
	a = m.M
	k = a4
	goto c
y:
	a7 = Fn558(m, x)
	a = m.M
	if a7 == 0 {
		goto L
	}
	a8 = Fn504(m, x, 0)
	a = m.M
	y = a8
M:
	if y < 0 {
		goto f
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if y < bd {
		P = y
		goto n
	}
f:
	aj = -1
	be = Fn4116(m)
	a = m.M
	if be != 0 {
		P = aj
		goto n
	}
	bf = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4115(m, bf, 16874696)
	a = m.M
	P = aj
n:
	Q = P
	goto z
L:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	ai = *(*int32)(unsafe.Add(a, uint32(a9+16)))
	if ai == 0 {
		goto f
	}
	O = Fn1800(m, ai, x)
	a = m.M
	if O == 0 {
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(O+4)))
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(ba+87))))
	if bb&1 == 0 {
		goto f
	}
	bc = Fn1655(m, O)
	a = m.M
	y = bc
	goto M
B:
	ao = Fn7644(m, ak, d+60, d+56, d+52, d+8)
	a = m.M
	if ao == 0 {
		l = 0
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(al+44)))
	z = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if ap < z {
		goto N
	}
	A = z
O:
	aq = *(*int32)(unsafe.Add(a, uint32(am)))
	if aq < z {
		goto P
	}
	o = z
Q:
	h = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bi = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if bi == 0 {
		goto R
	}
	if o != 0 {
		goto j
	}
	bj = *(*int32)(unsafe.Add(a, uint32(h+4)))
	if bj != 20155376 {
		goto j
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h+8)))
	if A != bk {
		goto j
	}
	ar = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < ar {
		B = h
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ar + 1
	B = h
o:
	bn = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bn == 0 {
		l = B
		goto b
	}
	Fn514(m, d+8)
	a = m.M
	l = B
	goto b
N:
	A = ap
	goto O
P:
	o = aq
	goto Q
j:
	bm = Fn739(m, ao+o, A-o)
	a = m.M
	B = bm
	goto o
R:
	bl = Fn3180(m, h, o, A)
	a = m.M
	l = bl
	goto b
x:
	if b < 1 {
		goto p
	}
	aB = b
	E = 16
S:
	F = *(*int32)(unsafe.Add(a, uint32(l1+E)))
	if F != 0 {
		goto T
	}
	W = 0
U:
	if W < 0 {
		goto V
	}
	X = 20199788
	bD = m.G0
	e = bD - 64
	m.G0 = e
	aE = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	if aE == X {
		goto W
	}
	aF = l0 + W<<3
	aG = aF + 40
	bE = *(*int32)(unsafe.Add(a, uint32(aG)))
	if -1 < bE {
		goto X
	}
W:
	aH = *(*int32)(unsafe.Add(a, _consts[125]))
	if 1073741823 < aH {
		j = X
		goto d
	}
	*(*int32)(unsafe.Add(a, _consts[125])) = aH + 1
	j = X
d:
	m.G0 = e + 64
	if j != 0 {
		goto Y
	}
V:
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < aN {
		r = aM
		goto a
	}
	aO = aN + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = aO
	if aO != 0 {
		r = aM
		goto a
	}
	Fn2143(m, f)
	a = m.M
	return 0
w:
	if !(-1 < b) {
		Fn4146(m, 16962061, 40)
		a = m.M
		f = 0
		goto h
	}
	if 20 < uint32(b) {
		goto Z
	}
	bo = 0
	bp = *(*int32)(unsafe.Add(a, _consts[14]))
	C = bp + b<<3
	D = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30])))
	if D == bo {
		goto q
	}
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[30]))) = bq
	br = *(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(C)+uint32(_consts[31]))) = br + -1
	Fn2196(m, D)
	a = m.M
	S = D
aa:
	*(*int32)(unsafe.Add(a, uint32(S+12))) = -1
	p = S
ab:
	au = b << 2
	if au == 0 {
		goto ac
	}
	base.MemoryFill(m, p+16, int32(0), au)
ac:
	av = *(*int32)(unsafe.Add(a, _consts[14]))
	aw = *(*int32)(unsafe.Add(a, uint32(av+3836)))
	ax = aw + 4
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	T = p + -8
	*(*int32)(unsafe.Add(a, uint32(ay))) = T
	az = p + -4
	bs = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay | bs&3
	aA = av + 3824
	bt = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = bt + 1
	*(*int32)(unsafe.Add(a, uint32(T))) = aw
	*(*int32)(unsafe.Add(a, uint32(ax))) = T
	f = p
	goto h
r:
	f = 0
	goto h
ad:
	at = Fn4136(m)
	a = m.M
	if at != 0 {
		p = at
		goto ab
	}
	goto r
q:
	as = Fn4221(m, 20217248, b)
	a = m.M
	if as != 0 {
		S = as
		goto aa
	}
	goto r
Z:
	if 536870907 < uint32(b) {
		goto ad
	}
	goto q
p:
	r = f
	goto a
Y:
	*(*int32)(unsafe.Add(a, uint32(f+E))) = j
	aP = aB + -1
	if aP != 0 {
		aB = aP
		E = E + 4
		goto S
	}
	goto p
T:
	bu = Fn558(m, F)
	a = m.M
	if bu == 0 {
		goto ae
	}
	bv = Fn504(m, F, 0)
	a = m.M
	G = bv
af:
	if G < 0 {
		goto g
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0+36)))
	if G < bA {
		V = G
		goto s
	}
g:
	aD = -1
	bB = Fn4116(m)
	a = m.M
	if bB != 0 {
		V = aD
		goto s
	}
	bC = *(*int32)(unsafe.Add(a, _consts[130]))
	Fn4115(m, bC, 16874696)
	a = m.M
	V = aD
s:
	W = V
	goto U
ae:
	bw = *(*int32)(unsafe.Add(a, uint32(l0+20)))
	aC = *(*int32)(unsafe.Add(a, uint32(bw+16)))
	if aC == 0 {
		goto g
	}
	U = Fn1800(m, aC, F)
	a = m.M
	if U == 0 {
		goto g
	}
	bx = *(*int32)(unsafe.Add(a, uint32(U+4)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(bx+87))))
	if by&1 == 0 {
		goto g
	}
	bz = Fn1655(m, U)
	a = m.M
	G = bz
	goto af
X:
	aI = Fn7644(m, aE, e+60, e+56, e+52, e+8)
	a = m.M
	if aI == 0 {
		j = 0
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aF+44)))
	H = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if aJ < H {
		goto ag
	}
	I = H
ah:
	aK = *(*int32)(unsafe.Add(a, uint32(aG)))
	if aK < H {
		goto ai
	}
	q = H
aj:
	i = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	bF = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if bF == 0 {
		goto ak
	}
	if q != 0 {
		goto k
	}
	bG = *(*int32)(unsafe.Add(a, uint32(i+4)))
	if bG != 20155376 {
		goto k
	}
	bH = *(*int32)(unsafe.Add(a, uint32(i+8)))
	if I != bH {
		goto k
	}
	aL = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < aL {
		J = i
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = aL + 1
	J = i
t:
	bK = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if bK == 0 {
		j = J
		goto d
	}
	Fn514(m, e+8)
	a = m.M
	j = J
	goto d
ag:
	I = aJ
	goto ah
ai:
	q = aK
	goto aj
k:
	bJ = Fn739(m, aI+q, I-q)
	a = m.M
	J = bJ
	goto t
ak:
	bI = Fn3180(m, i, q, I)
	a = m.M
	j = bI
	goto d
}
func Fn7807(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var l, aj, b, u, ak, v, z, al, am, an, ao, n, ap, r, A, B int32
	var f, g, aq, ar, C, as, at, au, av, aw, ax, D, E, w, F, G int32
	var H, x, y, ay, az, I, J, o, h, K, aA, p, aB, L, aC, s int32
	var aD, aE, aF, aG, N, aH, e, aI, c, O, aJ, aK, aL, aM, t, aN int32
	var P, aO, aP, Q, aQ, R, S, aR, T, aS, aT, aU, aV, U, V, W int32
	var aW, aX, i, X, Y, aY, aZ, Z, aa, a0, a1, a2, a3, a4, a5, a6 int32
	var a7, a8, a9, ba, bb, bc, bd, ab, ac, be, bf, ad, d, bg, bh, ae int32
	var bi, bj, j, af, bk, bl, ag, q int32
	var ah, bm, bn, k, bo, ai, bp int64
	_, _ = aB, aG
	l = 0
	aj = m.G0
	b = aj - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = l
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	u = b + 32
	ak = m.G0
	v = ak - 16
	m.G0 = v
	z = 4
	al = *(*int32)(unsafe.Add(a, uint32(l1+z)))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al+87))))
	if am&z != 0 {
		goto g
	}
	an = 0
	ao = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ao, 16925457)
	a = m.M
	o = an
c:
	m.G0 = v + 16
	if o == 0 {
		q = l
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if h != 0 {
		goto h
	}
	K = 0
	aA = m.G0
	p = aA - 16
	m.G0 = p
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = 0
	ah = 1000000000
	aB = Fn12341(m, K, ah, p+8)
	a = m.M
	bm = *(*int64)(unsafe.Add(a, uint32(p)+8))
	bn = base.I64_div_u_s(bm, ah)
	m.G0 = p + 16
	L = 0
	aC = m.G0
	s = aC - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, _consts[114])) = L
	*(*int64)(unsafe.Add(a, uint32(s)+8)) = bn
	aD = Fn12522(m, s+8, b+44)
	a = m.M
	if aD != 0 {
		N = L
		goto i
	}
	aE = *(*int32)(unsafe.Add(a, _consts[114]))
	if aE != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = 28
j:
	aF = *(*int32)(unsafe.Add(a, _consts[25]))
	aG = Fn4140(m, aF)
	a = m.M
	N = -1
i:
	m.G0 = s + 16
	if N == 0 {
		goto e
	}
	q = K
d:
	m.G0 = b + 96
	return q
g:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = u
	n = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	ap = Fn4244(m, 16922098, n, l, 1)
	a = m.M
	if ap == 0 {
		o = 0
		goto c
	}
	r = 1
	if n < r {
		o = r
		goto c
	}
	A = n & 3
	if uint32(n) < 4 {
		F = 0
		G = u
		goto k
	}
	B = 0
	f = l1 + 28
	g = u
l:
	aq = *(*int32)(unsafe.Add(a, uint32(g)))
	ar = *(*int32)(unsafe.Add(a, uint32(f+-12)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = ar
	C = 4
	as = *(*int32)(unsafe.Add(a, uint32(g+C)))
	at = *(*int32)(unsafe.Add(a, uint32(f+-8)))
	*(*int32)(unsafe.Add(a, uint32(as))) = at
	au = *(*int32)(unsafe.Add(a, uint32(g+8)))
	av = *(*int32)(unsafe.Add(a, uint32(f+-4)))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(g+12)))
	ax = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	D = 16
	E = g + D
	w = B + C
	if n&2147483644 != w {
		B = w
		f = f + D
		g = E
		goto l
	}
	if A == 0 {
		o = r
		goto c
	}
	F = w
	G = E
k:
	H = A
	x = F<<2 + l1 + 16
	y = G
m:
	ay = *(*int32)(unsafe.Add(a, uint32(y)))
	az = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	I = 4
	J = H + -1
	if J != 0 {
		H = J
		x = x + I
		y = y + I
		goto m
	}
	o = r
	goto c
e:
	bo = *(*int64)(unsafe.Add(a, uint32(b)+44))
	ai = 32
	*(*int64)(unsafe.Add(a, uint32(b+16))) = base.I64_rotl(bo, ai)
	bg = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = bg + 1900
	bp = *(*int64)(unsafe.Add(a, uint32(b)+52))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(bp, ai)
	bh = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ae = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = bh<<(uint(ae)%32) + 19058896
	bi = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = bi<<(uint(ae)%32) + 19058928
	bj = m.G0
	j = bj - 48
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = b
	af = j + 12
	Fn2993(m, af)
	a = m.M
	bk = Fn3064(m, af, 16959559, b)
	a = m.M
	if -1 < bk {
		goto n
	}
	Fn2997(m, j+12)
	a = m.M
	ag = 0
o:
	m.G0 = j + 48
	q = ag
	goto d
h:
	aH = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	e = b + 44
	aI = m.G0
	c = aI - 48
	m.G0 = c
	k = 0
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(e))) = k
	O = 4
	aJ = *(*int32)(unsafe.Add(a, uint32(h+O)))
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ+87))))
	if aK&O != 0 {
		goto p
	}
	aL = 0
	aM = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aM, 16952318)
	a = m.M
	i = aL
b:
	m.G0 = c + 48
	if i == 0 {
		q = l
		goto d
	}
	X = b + 60
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	if Y != -1 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(X))) = 0
r:
	Z = b + 56
	aa = *(*int32)(unsafe.Add(a, uint32(Z)))
	if aa != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(b+52)))
	if uint32(a2) < 24 {
		goto u
	}
	a3 = 0
	a4 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, a4, 16930840)
	a = m.M
	d = a3
a:
	if d == 0 {
		q = l
		goto d
	}
	goto e
p:
	*(*int32)(unsafe.Add(a, uint32(c+32))) = b + 76
	*(*int32)(unsafe.Add(a, uint32(c+28))) = b + 72
	*(*int32)(unsafe.Add(a, uint32(c+24))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	*(*int32)(unsafe.Add(a, uint32(c+16))) = b + 48
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(c))) = c + 44
	t = 0
	aN = Fn4230(m, h, 16792376, c)
	a = m.M
	if aN == t {
		i = t
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if !(-2147481749 < P) {
		aO = 0
		aP = *(*int32)(unsafe.Add(a, _consts[33]))
		Fn4115(m, aP, 16930915)
		a = m.M
		i = aO
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b+64))) = P + -1900
	Q = b + 60
	aQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	R = -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = aQ + R
	S = b + 72
	aR = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S))) = aR + R
	T = b + 68
	aS = *(*int32)(unsafe.Add(a, uint32(T)))
	aT = base.I32_rem_s(aS+1, int32(7))
	*(*int32)(unsafe.Add(a, uint32(T))) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(h+4)))
	aV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aU != aV {
		goto f
	}
	U = Fn2540(m, h, 9)
	a = m.M
	if U == 20199788 {
		goto v
	}
	V = Fn3114(m, U)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+84))) = V
	if V == 0 {
		i = t
		goto b
	}
v:
	W = Fn2540(m, h, 10)
	a = m.M
	if W == 20199788 {
		goto f
	}
	aW = Fn1653(m, W)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(b+80))) = aW
	aX = Fn4116(m)
	a = m.M
	if aX != 0 {
		i = t
		goto b
	}
f:
	i = 1
	goto b
q:
	if uint32(Y) < 12 {
		goto r
	}
	aY = 0
	aZ = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, aZ, 16931016)
	a = m.M
	d = aY
	goto a
s:
	if uint32(aa) < 32 {
		goto t
	}
	a0 = 0
	a1 = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, a1, 16931009)
	a = m.M
	d = a0
	goto a
u:
	a5 = *(*int32)(unsafe.Add(a, uint32(b+48)))
	if !(uint32(a5) < 60) {
		a6 = 0
		a7 = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, a7, 16931152)
		a = m.M
		d = a6
		goto a
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(b+44)))
	if !(uint32(a8) < 62) {
		a9 = 0
		ba = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, ba, 16930819)
		a = m.M
		d = a9
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b+68)))
	if !(-1 < bb) {
		bc = 0
		bd = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, bd, 16930984)
		a = m.M
		d = bc
		goto a
	}
	ab = b + 72
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	if ac == -1 {
		*(*int32)(unsafe.Add(a, uint32(ab))) = 0
		d = 1
		goto a
	}
	if uint32(ac) < 366 {
		ad = 1
		goto w
	}
	be = 0
	bf = *(*int32)(unsafe.Add(a, _consts[0]))
	Fn4115(m, bf, 16930908)
	a = m.M
	ad = be
w:
	d = ad
	goto a
n:
	bl = Fn3010(m, j+12)
	a = m.M
	ag = bl
	goto o
}
func Fn7810(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var n, I, b, J, j, r, K, L, N, O, P, Q, s, g, R, h int32
	var S, o, t, T, c, U, V, W, X, Y, Z, aa, ab, ac, ad, i int32
	var p, ae, k, af, ag, ah, ai, u, aj, ak, v, al, am, f, w, an int32
	var ao, x, l int32
	var y, ap, aq, z, ar, A, as, B, at int64
	var C, D, d, E, F, G, H, e, au, q float64
	_, _, _ = S, ai, au
	n = 0
	I = m.G0
	b = I - 96
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = n
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = b + 92
	J = m.G0
	j = J - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = b + 32
	r = 4
	K = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(K+87))))
	if L&r != 0 {
		goto f
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, O, 16925506)
	a = m.M
	s = N
g:
	m.G0 = j + 16
	if s == 0 {
		l = n
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+92))
	if g == 0 {
		goto h
	}
	if g != 20199788 {
		goto i
	}
h:
	R = m.G0
	h = R - 16
	m.G0 = h
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	y = 1000000000
	S = Fn12341(m, 0, y, h+8)
	a = m.M
	ap = *(*int64)(unsafe.Add(a, uint32(h)+8))
	aq = base.I64_div_u_s(ap, y)
	m.G0 = h + 16
	A = aq
j:
	p = 0
	ae = m.G0
	k = ae - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, _consts[114])) = p
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = A
	af = Fn12522(m, k+8, b+40)
	a = m.M
	if af != 0 {
		u = p
		goto k
	}
	ag = *(*int32)(unsafe.Add(a, _consts[114]))
	if ag != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = 28
l:
	ah = *(*int32)(unsafe.Add(a, _consts[25]))
	ai = Fn4140(m, ah)
	a = m.M
	u = -1
k:
	m.G0 = k + 16
	if u != 0 {
		l = p
		goto c
	}
	as = *(*int64)(unsafe.Add(a, uint32(b)+40))
	B = 32
	*(*int64)(unsafe.Add(a, uint32(b+16))) = base.I64_rotl(as, B)
	aj = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(b+24))) = aj + 1900
	at = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(at, B)
	ak = *(*int32)(unsafe.Add(a, uint32(b)+64))
	v = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = ak<<(uint(v)%32) + 19058896
	al = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al<<(uint(v)%32) + 19058928
	am = m.G0
	f = am - 48
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = b
	w = f + 12
	Fn2993(m, w)
	a = m.M
	an = Fn3064(m, w, 16959559, b)
	a = m.M
	if -1 < an {
		goto m
	}
	Fn2997(m, f+12)
	a = m.M
	x = 0
n:
	m.G0 = f + 48
	l = x
c:
	m.G0 = b + 96
	return l
f:
	P = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	Q = Fn4229(m, l1, l1+16, P, 16922115, j+12, 0)
	a = m.M
	s = Q
	goto g
i:
	o = b + 40
	t = 0
	T = m.G0
	c = T - 32
	m.G0 = c
	U = Fn558(m, g)
	a = m.M
	if U == t {
		goto o
	}
	z = Fn1670(m, g)
	a = m.M
	if z != -1 {
		goto p
	}
	V = Fn4116(m)
	a = m.M
	if V == 0 {
		goto e
	}
	W = 0
	X = *(*int32)(unsafe.Add(a, _consts[33]))
	Y = Fn4121(m, X)
	a = m.M
	if Y == W {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, Z, 16803474)
	a = m.M
e:
	*(*int64)(unsafe.Add(a, uint32(o))) = -1
	aa = Fn4116(m)
	a = m.M
	if aa == 0 {
		goto d
	}
	i = -1
a:
	m.G0 = c + 32
	if i == -1 {
		l = n
		goto c
	}
	ar = *(*int64)(unsafe.Add(a, uint32(b)+40))
	A = ar
	goto j
d:
	i = 0
	goto a
p:
	*(*int64)(unsafe.Add(a, uint32(o))) = z
	goto d
o:
	C = Fn1340(m, g)
	a = m.M
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = C
	if base.F64_ne(C, float64(-1)) != 0 {
		goto q
	}
	ab = Fn4116(m)
	a = m.M
	if ab != 0 {
		i = -1
		goto a
	}
q:
	D = *(*float64)(unsafe.Add(a, uint32(c)+16))
	if base.F64_eq(D, D) == 0 {
		ac = *(*int32)(unsafe.Add(a, _consts[0]))
		Fn4115(m, ac, 17028996)
		a = m.M
		i = -1
		goto a
	}
	d = *(*float64)(unsafe.Add(a, uint32(c)+16))
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = d
	switch t {
	case 0:
		goto r
	case 1:
		goto s
	case 2:
		goto t
	default:
	}
	G = *(*float64)(unsafe.Add(a, uint32(c)+24))
	if base.F64_ge(d, float64(0)) != 0 {
		goto u
	}
	H = base.F64_floor(G)
v:
	e = H
b:
	*(*float64)(unsafe.Add(a, uint32(c)+24)) = e
	*(*float64)(unsafe.Add(a, uint32(c)+16)) = e
	au = Fn12589(m, e, c+8)
	a = m.M
	q = *(*float64)(unsafe.Add(a, uint32(c)+8))
	if base.F64_ge(q, float64(-9.223372036854776e+18)) == 0 {
		goto w
	}
	if base.F64_lt(q, float64(9.223372036854776e+18)) != 0 {
		goto x
	}
w:
	ad = *(*int32)(unsafe.Add(a, _consts[33]))
	Fn4115(m, ad, 16803474)
	a = m.M
	i = -1
	goto a
r:
	e = base.F64_floor(d)
	goto b
s:
	e = base.F64_ceil(d)
	goto b
t:
	E = Fn12594(m, d)
	a = m.M
	if base.F64_ne(base.F64_abs(base.F64_sub(d, E)), float64(0.5)) != 0 {
		e = E
		goto b
	}
	F = Fn12594(m, base.F64_mul(d, float64(0.5)))
	a = m.M
	e = base.F64_add(F, F)
	goto b
u:
	H = base.F64_ceil(G)
	goto v
x:
	*(*int64)(unsafe.Add(a, uint32(o))) = base.I64_trunc_sat_f64_s(q)
	goto d
m:
	ao = Fn3010(m, f+12)
	a = m.M
	x = ao
	goto n
}
func Fn7826(m *base.Module, l0 int32) int32 {
	a := m.M
	var c, d, x, ac, k, y, ad, ae, z, af, ag, A, ah, ai, aj, ak int32
	var e, B, al, l, C, am, an, D, ao, ap, E, aq, ar, as, at, f int32
	var F, au, n, G, av, aw, H, ax, ay, I, az, aA, aB, aC, g, J int32
	var aD, o, K, aE, aF, L, aG, aH, N, aI, aJ, aK, aL, h, O, aM int32
	var p, P, aN, aO, Q, aP, aQ, R, aR, aS, aT, aU, i, S, aV, q int32
	var T, aW, aX, U, aY, aZ, V, a0, a1, a2, a3, j, a4, r, W, a5 int32
	var a6, X, a7, a8, a9, ba, u, bb, s, Y, bc, bd, Z, be, bf, bg int32
	var bh, v, bi, t, aa, bj, bk, ab, bl, bm, bn, bo, w, b int32
	_, _, _, _, _, _, _, _, _ = aj, as, aB, aK, aT, a2, a9, bg, bn
	c = -1
	d = *(*int32)(unsafe.Add(a, _consts[14]))
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[131])))
	ac = m.G0
	k = ac - 16
	m.G0 = k
	y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if y == 20199196 {
		goto h
	}
	ad = Fn2626(m, y, 20199196)
	a = m.M
	if ad != 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, ae, 16924663)
	a = m.M
	e = -1
b:
	m.G0 = k + 16
	if e < 0 {
		b = c
		goto a
	}
	B = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[132])))
	al = m.G0
	l = al - 16
	m.G0 = l
	C = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if C == 20199196 {
		goto i
	}
	am = Fn2626(m, C, 20199196)
	a = m.M
	if am != 0 {
		goto i
	}
	an = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, an, 16924663)
	a = m.M
	f = -1
c:
	m.G0 = l + 16
	if f < 0 {
		b = c
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[133])))
	au = m.G0
	n = au - 16
	m.G0 = n
	G = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if G == 20199196 {
		goto j
	}
	av = Fn2626(m, G, 20199196)
	a = m.M
	if av != 0 {
		goto j
	}
	aw = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aw, 16924663)
	a = m.M
	g = -1
d:
	m.G0 = n + 16
	if g < 0 {
		b = c
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[134])))
	aD = m.G0
	o = aD - 16
	m.G0 = o
	K = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if K == 20199196 {
		goto k
	}
	aE = Fn2626(m, K, 20199196)
	a = m.M
	if aE != 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aF, 16924663)
	a = m.M
	h = -1
e:
	m.G0 = o + 16
	if h < 0 {
		b = c
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[135])))
	aM = m.G0
	p = aM - 16
	m.G0 = p
	P = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if P == 20199196 {
		goto l
	}
	aN = Fn2626(m, P, 20199196)
	a = m.M
	if aN != 0 {
		goto l
	}
	aO = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aO, 16924663)
	a = m.M
	i = -1
f:
	m.G0 = p + 16
	if i < 0 {
		b = c
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[136])))
	aV = m.G0
	q = aV - 16
	m.G0 = q
	T = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if T == 20199196 {
		goto m
	}
	aW = Fn2626(m, T, 20199196)
	a = m.M
	if aW != 0 {
		goto m
	}
	aX = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, aX, 16924663)
	a = m.M
	j = -1
g:
	m.G0 = q + 16
	if j < 0 {
		b = c
		goto a
	}
	a4 = m.G0
	r = a4 - 16
	m.G0 = r
	W = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if W == 20199196 {
		goto n
	}
	a5 = Fn2626(m, W, 20199196)
	a = m.M
	if a5 != 0 {
		goto n
	}
	a6 = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, a6, 16924663)
	a = m.M
	u = -1
o:
	m.G0 = r + 16
	if u < 0 {
		b = c
		goto a
	}
	bb = m.G0
	s = bb - 16
	m.G0 = s
	Y = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if Y == 20199196 {
		goto p
	}
	bc = Fn2626(m, Y, 20199196)
	a = m.M
	if bc != 0 {
		goto p
	}
	bd = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, bd, 16924663)
	a = m.M
	v = -1
q:
	m.G0 = s + 16
	if v < 0 {
		b = c
		goto a
	}
	bi = m.G0
	t = bi - 16
	m.G0 = t
	aa = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	if aa == 20199196 {
		goto r
	}
	bj = Fn2626(m, aa, 20199196)
	a = m.M
	if bj != 0 {
		goto r
	}
	bk = *(*int32)(unsafe.Add(a, _consts[5]))
	Fn4115(m, bk, 16924663)
	a = m.M
	w = -1
s:
	m.G0 = t + 16
	b = w >> 31
a:
	return b
h:
	if x != 0 {
		goto t
	}
	z = -1
	af = Fn4116(m)
	a = m.M
	if af != 0 {
		e = z
		goto b
	}
	ag = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ag, 16987568)
	a = m.M
	e = z
	goto b
t:
	A = Fn2104(m, l0)
	a = m.M
	if A == 0 {
		ah = *(*int32)(unsafe.Add(a, _consts[6]))
		ai = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(k))) = ai
		aj = Fn4102(m, ah, 16965560, k)
		a = m.M
		e = -1
		goto b
	}
	ak = Fn1869(m, A, 16874199, x)
	a = m.M
	e = ak
	goto b
i:
	if B != 0 {
		goto u
	}
	D = -1
	ao = Fn4116(m)
	a = m.M
	if ao != 0 {
		f = D
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ap, 16987568)
	a = m.M
	f = D
	goto c
u:
	E = Fn2104(m, l0)
	a = m.M
	if E == 0 {
		aq = *(*int32)(unsafe.Add(a, _consts[6]))
		ar = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(l))) = ar
		as = Fn4102(m, aq, 16965560, l)
		a = m.M
		f = -1
		goto c
	}
	at = Fn1869(m, E, 16926354, B)
	a = m.M
	f = at
	goto c
j:
	if F != 0 {
		goto v
	}
	H = -1
	ax = Fn4116(m)
	a = m.M
	if ax != 0 {
		g = H
		goto d
	}
	ay = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, ay, 16987568)
	a = m.M
	g = H
	goto d
v:
	I = Fn2104(m, l0)
	a = m.M
	if I == 0 {
		az = *(*int32)(unsafe.Add(a, _consts[6]))
		aA = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(n))) = aA
		aB = Fn4102(m, az, 16965560, n)
		a = m.M
		g = -1
		goto d
	}
	aC = Fn1869(m, I, 16961350, F)
	a = m.M
	g = aC
	goto d
k:
	if J != 0 {
		goto w
	}
	L = -1
	aG = Fn4116(m)
	a = m.M
	if aG != 0 {
		h = L
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aH, 16987568)
	a = m.M
	h = L
	goto e
w:
	N = Fn2104(m, l0)
	a = m.M
	if N == 0 {
		aI = *(*int32)(unsafe.Add(a, _consts[6]))
		aJ = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(o))) = aJ
		aK = Fn4102(m, aI, 16965560, o)
		a = m.M
		h = -1
		goto e
	}
	aL = Fn1869(m, N, 16840177, J)
	a = m.M
	h = aL
	goto e
l:
	if O != 0 {
		goto x
	}
	Q = -1
	aP = Fn4116(m)
	a = m.M
	if aP != 0 {
		i = Q
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aQ, 16987568)
	a = m.M
	i = Q
	goto f
x:
	R = Fn2104(m, l0)
	a = m.M
	if R == 0 {
		aR = *(*int32)(unsafe.Add(a, _consts[6]))
		aS = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(p))) = aS
		aT = Fn4102(m, aR, 16965560, p)
		a = m.M
		i = -1
		goto f
	}
	aU = Fn1869(m, R, 16839939, O)
	a = m.M
	i = aU
	goto f
m:
	if S != 0 {
		goto y
	}
	U = -1
	aY = Fn4116(m)
	a = m.M
	if aY != 0 {
		j = U
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, aZ, 16987568)
	a = m.M
	j = U
	goto g
y:
	V = Fn2104(m, l0)
	a = m.M
	if V == 0 {
		a0 = *(*int32)(unsafe.Add(a, _consts[6]))
		a1 = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(q))) = a1
		a2 = Fn4102(m, a0, 16965560, q)
		a = m.M
		j = -1
		goto g
	}
	a3 = Fn1869(m, V, 16960823, S)
	a = m.M
	j = a3
	goto g
n:
	X = Fn2104(m, l0)
	a = m.M
	if X == 0 {
		a7 = *(*int32)(unsafe.Add(a, _consts[6]))
		a8 = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(r))) = a8
		a9 = Fn4102(m, a7, 16965560, r)
		a = m.M
		u = -1
		goto o
	}
	ba = Fn1869(m, X, 16919183, 20222952)
	a = m.M
	u = ba
	goto o
p:
	Z = Fn2104(m, l0)
	a = m.M
	if Z == 0 {
		be = *(*int32)(unsafe.Add(a, _consts[6]))
		bf = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(s))) = bf
		bg = Fn4102(m, be, 16965560, s)
		a = m.M
		v = -1
		goto q
	}
	bh = Fn1869(m, Z, 16889381, 20229044)
	a = m.M
	v = bh
	goto q
r:
	ab = Fn2104(m, l0)
	a = m.M
	if ab == 0 {
		bl = *(*int32)(unsafe.Add(a, _consts[6]))
		bm = Fn2105(m, l0)
		a = m.M
		*(*int32)(unsafe.Add(a, uint32(t))) = bm
		bn = Fn4102(m, bl, 16965560, t)
		a = m.M
		w = -1
		goto s
	}
	bo = Fn1869(m, ab, 16795252, 20222564)
	a = m.M
	w = bo
	goto s
}
func Fn7852(m *base.Module, l0 int32) {
	a := m.M
	var h, f, i, g, y, j, k, z, A, B, l, C, D, b, n, c int32
	var o, p, q, d, r, s, t, e, u, v, E, w, x int32
	h = l0 + -8
	f = *(*int32)(unsafe.Add(a, uint32(h)))
	if f == 0 {
	} else {
		i = -4
		g = l0 + i
		y = *(*int32)(unsafe.Add(a, uint32(g)))
		j = y & i
		*(*int32)(unsafe.Add(a, uint32(j))) = f
		k = f + 4
		z = *(*int32)(unsafe.Add(a, uint32(k)))
		*(*int32)(unsafe.Add(a, uint32(k))) = z&3 | j
		A = 0
		*(*int32)(unsafe.Add(a, uint32(h))) = A
		B = *(*int32)(unsafe.Add(a, _consts[14]))
		l = B + 3824
		C = *(*int32)(unsafe.Add(a, uint32(l)))
		*(*int32)(unsafe.Add(a, uint32(l))) = C + -1
		D = *(*int32)(unsafe.Add(a, uint32(g)))
		*(*int32)(unsafe.Add(a, uint32(g))) = D & 1
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	n = l0 + 8
	c = *(*int32)(unsafe.Add(a, uint32(n)))
	if c == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(n))) = 0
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
	q = l0 + 12
	d = *(*int32)(unsafe.Add(a, uint32(q)))
	if d == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(q))) = 0
		r = *(*int32)(unsafe.Add(a, uint32(d)))
		if 1073741823 < r {
		} else {
			s = r + -1
			*(*int32)(unsafe.Add(a, uint32(d))) = s
			if s != 0 {
			} else {
				Fn2143(m, d)
				a = m.M
			}
		}
	}
	t = l0 + 16
	e = *(*int32)(unsafe.Add(a, uint32(t)))
	if e == 0 {
	} else {
		*(*int32)(unsafe.Add(a, uint32(t))) = 0
		u = *(*int32)(unsafe.Add(a, uint32(e)))
		if 1073741823 < u {
		} else {
			v = u + -1
			*(*int32)(unsafe.Add(a, uint32(e))) = v
			if v != 0 {
			} else {
				Fn2143(m, e)
				a = m.M
			}
		}
	}
	E = *(*int32)(unsafe.Add(a, uint32(b+160)))
	m.T0[E].(func(*base.Module, int32))(m, l0)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < w {
	} else {
		x = w + -1
		*(*int32)(unsafe.Add(a, uint32(b))) = x
		if x != 0 {
		} else {
			Fn2143(m, b)
			a = m.M
		}
	}
	return
}
func Fn8002(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, j, D, E, f, o, F, G, k, H, I, g, h, J, K, p int32
	var q, l, d, r, s, t, u, v, n, w, L, x, N, c, y, i int32
	var O, P, z, A, B, C, e int32
	b = *(*int32)(unsafe.Add(a, uint32(l0+8)))
	if b != 1 {
		goto g
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	if j < 0 {
		goto b
	}
	D = *(*int32)(unsafe.Add(a, uint32(l1+4)))
	if D != 20217248 {
		goto b
	}
	E = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	if E <= j {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1+j<<2+16)))
	o = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < o {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = o + 1
	return f
a:
	return e
g:
	k = 0
	if b != 0 {
		goto h
	}
	c = 20310604
c:
	if c == 0 {
		e = k
		goto a
	}
	if b < 1 {
		goto d
	}
	y = b
	i = 16
i:
	O = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	P = *(*int32)(unsafe.Add(a, uint32(O+i)))
	z = Fn503(m, l1, P)
	a = m.M
	if z != 0 {
		goto j
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < A {
		e = k
		goto a
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = B
	if B != 0 {
		e = k
		goto a
	}
	Fn2143(m, c)
	a = m.M
	return 0
b:
	F = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	G = Fn503(m, l1, F)
	a = m.M
	return G
h:
	if !(-1 < b) {
		Fn4146(m, 16962061, 40)
		a = m.M
		c = 0
		goto c
	}
	if 20 < uint32(b) {
		goto k
	}
	H = 0
	I = *(*int32)(unsafe.Add(a, _consts[14]))
	g = I + b<<3
	h = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30])))
	if h == H {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = J
	K = *(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31])))
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = K + -1
	Fn2196(m, h)
	a = m.M
	l = h
l:
	*(*int32)(unsafe.Add(a, uint32(l+12))) = -1
	d = l
m:
	r = b << 2
	if r == 0 {
		goto n
	}
	base.MemoryFill(m, d+16, int32(0), r)
n:
	s = *(*int32)(unsafe.Add(a, _consts[14]))
	t = *(*int32)(unsafe.Add(a, uint32(s+3836)))
	u = t + 4
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	n = d + -8
	*(*int32)(unsafe.Add(a, uint32(v))) = n
	w = d + -4
	L = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = v | L&3
	x = s + 3824
	N = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = N + 1
	*(*int32)(unsafe.Add(a, uint32(n))) = t
	*(*int32)(unsafe.Add(a, uint32(u))) = n
	c = d
	goto c
f:
	c = 0
	goto c
o:
	q = Fn4136(m)
	a = m.M
	if q != 0 {
		d = q
		goto m
	}
	goto f
e:
	p = Fn4221(m, 20217248, b)
	a = m.M
	if p != 0 {
		l = p
		goto l
	}
	goto f
k:
	if 536870907 < uint32(b) {
		goto o
	}
	goto e
d:
	e = c
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(c+i))) = z
	C = y + -1
	if C != 0 {
		y = C
		i = i + 4
		goto i
	}
	goto d
	goto d
}
func Fn8045(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var E, b, F, e, r, G, H, I, J, K, L, s, N, i, O, f int32
	var t, u, v, j, g, w, k, l, n, h, x, c, d, y, z, A int32
	var B, o, C, p, D, q int32
	E = m.G0
	b = E - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b))) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = b + 24
	F = m.G0
	e = F - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = b
	r = 4
	G = *(*int32)(unsafe.Add(a, uint32(l1+r)))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G+87))))
	if H&r != 0 {
		goto e
	}
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, J, 16925506)
	a = m.M
	s = I
f:
	m.G0 = e + 16
	if s != 0 {
		goto g
	}
	q = 0
b:
	m.G0 = b + 32
	return q
g:
	N = *(*int32)(unsafe.Add(a, uint32(b)+28))
	i = Fn3073(m, N, b+20)
	a = m.M
	if i != 0 {
		goto h
	}
	q = 0
	goto b
e:
	K = *(*int32)(unsafe.Add(a, uint32(l1+8)))
	L = Fn4229(m, l1, l1+16, K, 16971342, e+12, 0)
	a = m.M
	s = L
	goto f
h:
	O = *(*int32)(unsafe.Add(a, uint32(b)+24))
	f = Fn3073(m, O, b+16)
	a = m.M
	if f != 0 {
		goto i
	}
	D = 0
j:
	Fn2364(m, i)
	a = m.M
	q = D
	goto b
i:
	t = *(*int32)(unsafe.Add(a, uint32(b)+20))
	u = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if t < u {
		goto k
	}
	v = i + (t-u)<<2
	j = *(*int32)(unsafe.Add(a, uint32(f)))
	g = *(*int32)(unsafe.Add(a, uint32(v)))
	if g == 0 {
		c = j
		d = g
		goto a
	}
	if g != j {
		c = j
		d = g
		goto a
	}
	w = 4
	k = v + w
	l = f + w
l:
	n = *(*int32)(unsafe.Add(a, uint32(l)))
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	if h == 0 {
		c = n
		d = h
		goto a
	}
	x = 4
	if h == n {
		k = k + x
		l = l + x
		goto l
	}
	c = n
	d = h
a:
	if base.B2i32(c < d)-base.B2i32(d < c) == 0 {
		goto m
	}
k:
	y = 20151784
	z = *(*int32)(unsafe.Add(a, _consts[137]))
	if z < 1073741824 {
		o = y
		C = z
		goto c
	}
	p = y
d:
	Fn2364(m, f)
	a = m.M
	D = p
	goto j
c:
	*(*int32)(unsafe.Add(a, uint32(o))) = C + 1
	p = o
	goto d
m:
	A = 20151768
	B = *(*int32)(unsafe.Add(a, _consts[138]))
	if 1073741823 < B {
		p = A
		goto d
	}
	o = A
	C = B
	goto c
}
func Fn8115(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var c0, e4, b, et, cu, e5, en, i, e6, j, e7, p, e8, e9, c, eu int32
	var cv, aZ, s, eo, fa, c1, v, cw, c2, fb, cx, w, c3, fc, c4, x int32
	var c5, fd, c6, y, cy, c7, fe, z, cz, c8, ff, A, c9, fg, B, da int32
	var fh, C, db, fi, D, dc, fj, E, dd, fk, F, de, fl, a0, df, fm int32
	var a1, dg, fn, G, dh, fo, f, ev, H, di, fp, ew, a2, fq, dj, I int32
	var fr, dk, J, fs, dl, K, ft, L, fu, N, fv, O, fw, P, fx, Q int32
	var fy, R, fz, S, fA, T, fB, U, fC, V, fD, W, fE, cA, fF, cB int32
	var fG, ex, cC, fH, dm, cD, fI, ey, a3, fJ, dn, a4, fK, a5, fL, a6 int32
	var fM, a7, fN, a8, fO, a9, fP, ba, fQ, bb, fR, bc, fS, bd, fT, be int32
	var fU, bf, fV, bg, fW, do, bh, fX, dp, bi, fY, dq, bj, fZ, dr, bk int32
	var f0, bl, f1, bm, f2, bn, f3, bo, f4, bp, f5, bq, f6, br, f7, bs int32
	var f8, bt, f9, cE, ga, ds, gb, ez, eA, eB, eC, eD, eE, ep, eF, eq int32
	var eG, k, gc, l, gd, q, ge, gf, d, eH, cF, bu, t, er, gg, dt int32
	var X, cG, du, gh, cH, Y, dv, gi, dw, Z, dx, gj, dy, aa, cI, dz int32
	var gk, ab, cJ, dA, gl, ac, dB, gm, ad, dC, gn, ae, dD, gp, af, dE int32
	var gq, ag, dF, gr, ah, dG, gs, bv, dH, gt, bw, dI, gu, ai, dJ, gv int32
	var g, eI, aj, dK, gw, eJ, bx, gx, dL, ak, gy, dM, al, gz, dN, am int32
	var gA, an, gB, ao, gC, ap, gD, aq, gE, ar, gF, as, gG, at, gH, au int32
	var gI, av, gJ, aw, gK, ax, gL, cK, gM, cL, gN, eK, cM, gO, dO, cN int32
	var gP, eL, by, gQ, dP, bz, gR, bA, gS, bB, gT, bC, gU, bD, gV, bE int32
	var gW, bF, gX, bG, gY, bH, gZ, bI, g0, bJ, g1, bK, g2, bL, g3, dQ int32
	var bM, g4, dR, bN, g5, dS, bO, g6, dT, bP, g7, bQ, g8, bR, g9, bS int32
	var ha, bT, hb, bU, hc, bV, hd, bW, he, bX, hf, bY, hg, cO, hh, dU int32
	var hi, eM, eN, eO, eP, eQ, eR, hj, eS, cP, eT, n, hk, o, hl, r int32
	var hm, hn, e, eU, cQ, bZ, u, es, ho, dV, ay, cR, dW, hp, cS, az int32
	var dX, hq, dY, aA, dZ, hr, d0, aB, cT, d1, hs, aC, cU, d2, ht, aD int32
	var d3, hu, aE, d4, hv, aF, d5, hw, aG, d6, hx, aH, d7, hy, aI, d8 int32
	var hz, b0, d9, hA, b1, ea, hB, aJ, eb, hC, h, eV, aK, ec, hD, eW int32
	var b2, hE, ed, aL, hF, ee, aM, hG, ef, aN, hH, aO, hI, aP, hJ, aQ int32
	var hK, aR, hL, aS, hM, aT, hN, aU, hO, aV, hP, aW, hQ, aX, hR, aY int32
	var hS, cV, hT, cW, hU, eX, cX, hV, eg, cY, hW, eY, b3, hX, eh, b4 int32
	var hY, b5, hZ, b6, h0, b7, h1, b8, h2, b9, h3, ca, h4, cb, h5, cc int32
	var h6, cd, h7, ce, h8, cf, h9, cg, ia, ei, ch, ib, ej, ci, ic, ek int32
	var cj, id, el, ck, ie, cl, ig, cm, ih, cn, ii, co, ij, cp, ik, cq int32
	var il, cr, im, cs, in, ct, io, cZ, ip, em, iq, eZ, e0, e1, e2, e3 int32
	var ir, is, it, iu int64
	c0 = 0
	e4 = m.G0
	b = e4 - 144
	m.G0 = b
	ir = *(*int64)(unsafe.Add(a, _consts[139]))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ir
	is = *(*int64)(unsafe.Add(a, _consts[140]))
	*(*int64)(unsafe.Add(a, uint32(b))) = is
	et = int32(uint32(l2) >> 6)
	cu = l2 & 63
	e5 = base.B2i32(cu == c0)
	en = et - e5&base.B2i32(et != c0)
	if en == c0 {
	} else {
		i = b + 12
		e6 = *(*int32)(unsafe.Add(a, uint32(i)))
		j = b + 8
		e7 = *(*int32)(unsafe.Add(a, uint32(j)))
		p = b + 4
		e8 = *(*int32)(unsafe.Add(a, uint32(p)))
		e9 = *(*int32)(unsafe.Add(a, uint32(b)))
		c = l1
		eu = en
		cv = e6
		aZ = e7
		s = e8
		eo = e9
		for {
			fa = *(*int32)(unsafe.Add(a, uint32(c)))
			c1 = 7
			v = base.I32_rotl(eo+fa+((aZ^cv)&s^cv)+-680876936, c1) + s
			*(*int32)(unsafe.Add(a, uint32(b))) = v
			cw = 4
			c2 = c + cw
			fb = *(*int32)(unsafe.Add(a, uint32(c2)))
			cx = 12
			w = base.I32_rotl(cv+fb+((s^aZ)&v^aZ)+-389564586, cx) + v
			*(*int32)(unsafe.Add(a, uint32(i))) = w
			c3 = c + 8
			fc = *(*int32)(unsafe.Add(a, uint32(c3)))
			c4 = 17
			x = base.I32_rotl(aZ+fc+((v^s)&w^s)+606105819, c4) + w
			*(*int32)(unsafe.Add(a, uint32(j))) = x
			c5 = c + cx
			fd = *(*int32)(unsafe.Add(a, uint32(c5)))
			c6 = 22
			y = base.I32_rotl(s+fd+((w^v)&x^v)+-1044525330, c6) + x
			*(*int32)(unsafe.Add(a, uint32(p))) = y
			cy = 16
			c7 = c + cy
			fe = *(*int32)(unsafe.Add(a, uint32(c7)))
			z = base.I32_rotl(v+fe+((x^w)&y^w)+-176418897, c1) + y
			*(*int32)(unsafe.Add(a, uint32(b))) = z
			cz = 20
			c8 = c + cz
			ff = *(*int32)(unsafe.Add(a, uint32(c8)))
			A = base.I32_rotl(w+ff+((y^x)&z^x)+1200080426, cx) + z
			*(*int32)(unsafe.Add(a, uint32(i))) = A
			c9 = c + 24
			fg = *(*int32)(unsafe.Add(a, uint32(c9)))
			B = base.I32_rotl(fg+x+((z^y)&A^y)+-1473231341, c4) + A
			*(*int32)(unsafe.Add(a, uint32(j))) = B
			da = c + 28
			fh = *(*int32)(unsafe.Add(a, uint32(da)))
			C = base.I32_rotl(fh+y+((A^z)&B^z)+-45705983, c6) + B
			*(*int32)(unsafe.Add(a, uint32(p))) = C
			db = c + 32
			fi = *(*int32)(unsafe.Add(a, uint32(db)))
			D = base.I32_rotl(fi+z+((B^A)&C^A)+1770035416, c1) + C
			*(*int32)(unsafe.Add(a, uint32(b))) = D
			dc = c + 36
			fj = *(*int32)(unsafe.Add(a, uint32(dc)))
			E = base.I32_rotl(fj+A+((C^B)&D^B)+-1958414417, cx) + D
			*(*int32)(unsafe.Add(a, uint32(i))) = E
			dd = c + 40
			fk = *(*int32)(unsafe.Add(a, uint32(dd)))
			F = base.I32_rotl(fk+B+((D^C)&E^C)+-42063, c4) + E
			*(*int32)(unsafe.Add(a, uint32(j))) = F
			de = c + 44
			fl = *(*int32)(unsafe.Add(a, uint32(de)))
			a0 = base.I32_rotl(fl+C+((E^D)&F^D)+-1990404162, c6) + F
			*(*int32)(unsafe.Add(a, uint32(p))) = a0
			df = c + 48
			fm = *(*int32)(unsafe.Add(a, uint32(df)))
			a1 = base.I32_rotl(fm+D+((F^E)&a0^E)+1804603682, c1) + a0
			*(*int32)(unsafe.Add(a, uint32(b))) = a1
			dg = c + 52
			fn = *(*int32)(unsafe.Add(a, uint32(dg)))
			G = base.I32_rotl(fn+E+((a0^F)&a1^F)+-40341101, cx) + a1
			*(*int32)(unsafe.Add(a, uint32(i))) = G
			dh = c + 56
			fo = *(*int32)(unsafe.Add(a, uint32(dh)))
			f = -1
			ev = G ^ f
			H = base.I32_rotl(fo+F+(G&a1|a0&ev)+-1502002290, c4) + G
			*(*int32)(unsafe.Add(a, uint32(j))) = H
			di = c + 60
			fp = *(*int32)(unsafe.Add(a, uint32(di)))
			ew = H ^ f
			a2 = base.I32_rotl(fp+a0+(H&G|a1&ew)+1236535329, c6) + H
			*(*int32)(unsafe.Add(a, uint32(p))) = a2
			fq = *(*int32)(unsafe.Add(a, uint32(c2)))
			dj = 5
			I = base.I32_rotl(fq+a1+(a2&G|H&ev)+-165796510, dj) + a2
			*(*int32)(unsafe.Add(a, uint32(b))) = I
			fr = *(*int32)(unsafe.Add(a, uint32(c9)))
			dk = 9
			J = base.I32_rotl(fr+G+(I&H|a2&ew)+-1069501632, dk) + I
			*(*int32)(unsafe.Add(a, uint32(i))) = J
			fs = *(*int32)(unsafe.Add(a, uint32(de)))
			dl = 14
			K = base.I32_rotl(fs+H+((J^I)&a2^I)+643717713, dl) + J
			*(*int32)(unsafe.Add(a, uint32(j))) = K
			ft = *(*int32)(unsafe.Add(a, uint32(c)))
			L = base.I32_rotl(ft+a2+((K^J)&I^J)+-373897302, cz) + K
			*(*int32)(unsafe.Add(a, uint32(p))) = L
			fu = *(*int32)(unsafe.Add(a, uint32(c8)))
			N = base.I32_rotl(fu+I+((L^K)&J^K)+-701558691, dj) + L
			*(*int32)(unsafe.Add(a, uint32(b))) = N
			fv = *(*int32)(unsafe.Add(a, uint32(dd)))
			O = base.I32_rotl(fv+J+((N^L)&K^L)+38016083, dk) + N
			*(*int32)(unsafe.Add(a, uint32(i))) = O
			fw = *(*int32)(unsafe.Add(a, uint32(di)))
			P = base.I32_rotl(fw+K+((O^N)&L^N)+-660478335, dl) + O
			*(*int32)(unsafe.Add(a, uint32(j))) = P
			fx = *(*int32)(unsafe.Add(a, uint32(c7)))
			Q = base.I32_rotl(fx+L+((P^O)&N^O)+-405537848, cz) + P
			*(*int32)(unsafe.Add(a, uint32(p))) = Q
			fy = *(*int32)(unsafe.Add(a, uint32(dc)))
			R = base.I32_rotl(fy+N+((Q^P)&O^P)+568446438, dj) + Q
			*(*int32)(unsafe.Add(a, uint32(b))) = R
			fz = *(*int32)(unsafe.Add(a, uint32(dh)))
			S = base.I32_rotl(fz+O+((R^Q)&P^Q)+-1019803690, dk) + R
			*(*int32)(unsafe.Add(a, uint32(i))) = S
			fA = *(*int32)(unsafe.Add(a, uint32(c5)))
			T = base.I32_rotl(fA+P+((S^R)&Q^R)+-187363961, dl) + S
			*(*int32)(unsafe.Add(a, uint32(j))) = T
			fB = *(*int32)(unsafe.Add(a, uint32(db)))
			U = base.I32_rotl(fB+Q+((T^S)&R^S)+1163531501, cz) + T
			*(*int32)(unsafe.Add(a, uint32(p))) = U
			fC = *(*int32)(unsafe.Add(a, uint32(dg)))
			V = base.I32_rotl(fC+R+((U^T)&S^T)+-1444681467, dj) + U
			*(*int32)(unsafe.Add(a, uint32(b))) = V
			fD = *(*int32)(unsafe.Add(a, uint32(c3)))
			W = base.I32_rotl(fD+S+((V^U)&T^U)+-51403784, dk) + V
			*(*int32)(unsafe.Add(a, uint32(i))) = W
			fE = *(*int32)(unsafe.Add(a, uint32(da)))
			cA = base.I32_rotl(fE+T+((W^V)&U^V)+1735328473, dl) + W
			*(*int32)(unsafe.Add(a, uint32(j))) = cA
			fF = *(*int32)(unsafe.Add(a, uint32(df)))
			cB = base.I32_rotl(fF+U+((cA^W)&V^W)+-1926607734, cz) + cA
			*(*int32)(unsafe.Add(a, uint32(p))) = cB
			fG = *(*int32)(unsafe.Add(a, uint32(c8)))
			ex = cB ^ cA
			cC = base.I32_rotl(fG+V+(ex^W)+-378558, cw) + cB
			*(*int32)(unsafe.Add(a, uint32(b))) = cC
			fH = *(*int32)(unsafe.Add(a, uint32(db)))
			dm = 11
			cD = base.I32_rotl(fH+W+(cC^ex)+-2022574463, dm) + cC
			*(*int32)(unsafe.Add(a, uint32(i))) = cD
			fI = *(*int32)(unsafe.Add(a, uint32(de)))
			ey = cD ^ cC
			a3 = base.I32_rotl(fI+cA+(ey^cB)+1839030562, cy) + cD
			*(*int32)(unsafe.Add(a, uint32(j))) = a3
			fJ = *(*int32)(unsafe.Add(a, uint32(dh)))
			dn = 23
			a4 = base.I32_rotl(fJ+cB+(ey^a3)+-35309556, dn) + a3
			*(*int32)(unsafe.Add(a, uint32(p))) = a4
			fK = *(*int32)(unsafe.Add(a, uint32(c2)))
			a5 = base.I32_rotl(fK+cC+(a3^cD^a4)+-1530992060, cw) + a4
			*(*int32)(unsafe.Add(a, uint32(b))) = a5
			fL = *(*int32)(unsafe.Add(a, uint32(c7)))
			a6 = base.I32_rotl(fL+cD+(a4^a3^a5)+1272893353, dm) + a5
			*(*int32)(unsafe.Add(a, uint32(i))) = a6
			fM = *(*int32)(unsafe.Add(a, uint32(da)))
			a7 = base.I32_rotl(fM+a3+(a5^a4^a6)+-155497632, cy) + a6
			*(*int32)(unsafe.Add(a, uint32(j))) = a7
			fN = *(*int32)(unsafe.Add(a, uint32(dd)))
			a8 = base.I32_rotl(fN+a4+(a6^a5^a7)+-1094730640, dn) + a7
			*(*int32)(unsafe.Add(a, uint32(p))) = a8
			fO = *(*int32)(unsafe.Add(a, uint32(dg)))
			a9 = base.I32_rotl(fO+a5+(a7^a6^a8)+681279174, cw) + a8
			*(*int32)(unsafe.Add(a, uint32(b))) = a9
			fP = *(*int32)(unsafe.Add(a, uint32(c)))
			ba = base.I32_rotl(fP+a6+(a8^a7^a9)+-358537222, dm) + a9
			*(*int32)(unsafe.Add(a, uint32(i))) = ba
			fQ = *(*int32)(unsafe.Add(a, uint32(c5)))
			bb = base.I32_rotl(fQ+a7+(a9^a8^ba)+-722521979, cy) + ba
			*(*int32)(unsafe.Add(a, uint32(j))) = bb
			fR = *(*int32)(unsafe.Add(a, uint32(c9)))
			bc = base.I32_rotl(fR+a8+(ba^a9^bb)+76029189, dn) + bb
			*(*int32)(unsafe.Add(a, uint32(p))) = bc
			fS = *(*int32)(unsafe.Add(a, uint32(dc)))
			bd = base.I32_rotl(fS+a9+(bb^ba^bc)+-640364487, cw) + bc
			*(*int32)(unsafe.Add(a, uint32(b))) = bd
			fT = *(*int32)(unsafe.Add(a, uint32(df)))
			be = base.I32_rotl(fT+ba+(bc^bb^bd)+-421815835, dm) + bd
			*(*int32)(unsafe.Add(a, uint32(i))) = be
			fU = *(*int32)(unsafe.Add(a, uint32(di)))
			bf = base.I32_rotl(fU+bb+(bd^bc^be)+530742520, cy) + be
			*(*int32)(unsafe.Add(a, uint32(j))) = bf
			fV = *(*int32)(unsafe.Add(a, uint32(c3)))
			bg = base.I32_rotl(fV+bc+(be^bd^bf)+-995338651, dn) + bf
			*(*int32)(unsafe.Add(a, uint32(p))) = bg
			fW = *(*int32)(unsafe.Add(a, uint32(c)))
			do = 6
			bh = base.I32_rotl(fW+bd+(bg|(be^f)^bf)+-198630844, do) + bg
			*(*int32)(unsafe.Add(a, uint32(b))) = bh
			fX = *(*int32)(unsafe.Add(a, uint32(da)))
			dp = 10
			bi = base.I32_rotl(fX+be+(bh|(bf^f)^bg)+1126891415, dp) + bh
			*(*int32)(unsafe.Add(a, uint32(i))) = bi
			fY = *(*int32)(unsafe.Add(a, uint32(dh)))
			dq = 15
			bj = base.I32_rotl(fY+bf+(bi|(bg^f)^bh)+-1416354905, dq) + bi
			*(*int32)(unsafe.Add(a, uint32(j))) = bj
			fZ = *(*int32)(unsafe.Add(a, uint32(c8)))
			dr = 21
			bk = base.I32_rotl(fZ+bg+(bj|(bh^f)^bi)+-57434055, dr) + bj
			*(*int32)(unsafe.Add(a, uint32(p))) = bk
			f0 = *(*int32)(unsafe.Add(a, uint32(df)))
			bl = base.I32_rotl(f0+bh+(bk|(bi^f)^bj)+1700485571, do) + bk
			*(*int32)(unsafe.Add(a, uint32(b))) = bl
			f1 = *(*int32)(unsafe.Add(a, uint32(c5)))
			bm = base.I32_rotl(f1+bi+(bl|(bj^f)^bk)+-1894986606, dp) + bl
			*(*int32)(unsafe.Add(a, uint32(i))) = bm
			f2 = *(*int32)(unsafe.Add(a, uint32(dd)))
			bn = base.I32_rotl(f2+bj+(bm|(bk^f)^bl)+-1051523, dq) + bm
			*(*int32)(unsafe.Add(a, uint32(j))) = bn
			f3 = *(*int32)(unsafe.Add(a, uint32(c2)))
			bo = base.I32_rotl(f3+bk+(bn|(bl^f)^bm)+-2054922799, dr) + bn
			*(*int32)(unsafe.Add(a, uint32(p))) = bo
			f4 = *(*int32)(unsafe.Add(a, uint32(db)))
			bp = base.I32_rotl(f4+bl+(bo|(bm^f)^bn)+1873313359, do) + bo
			*(*int32)(unsafe.Add(a, uint32(b))) = bp
			f5 = *(*int32)(unsafe.Add(a, uint32(di)))
			bq = base.I32_rotl(f5+bm+(bp|(bn^f)^bo)+-30611744, dp) + bp
			*(*int32)(unsafe.Add(a, uint32(i))) = bq
			f6 = *(*int32)(unsafe.Add(a, uint32(c9)))
			br = base.I32_rotl(f6+bn+(bq|(bo^f)^bp)+-1560198380, dq) + bq
			*(*int32)(unsafe.Add(a, uint32(j))) = br
			f7 = *(*int32)(unsafe.Add(a, uint32(dg)))
			bs = base.I32_rotl(f7+bo+(br|(bp^f)^bq)+1309151649, dr) + br
			*(*int32)(unsafe.Add(a, uint32(p))) = bs
			f8 = *(*int32)(unsafe.Add(a, uint32(c7)))
			bt = base.I32_rotl(f8+bp+(bs|(bq^f)^br)+-145523070, do) + bs
			*(*int32)(unsafe.Add(a, uint32(b))) = bt
			f9 = *(*int32)(unsafe.Add(a, uint32(de)))
			cE = base.I32_rotl(f9+bq+(bt|(br^f)^bs)+-1120210379, dp) + bt
			*(*int32)(unsafe.Add(a, uint32(i))) = cE
			ga = *(*int32)(unsafe.Add(a, uint32(c3)))
			ds = base.I32_rotl(ga+br+(cE|(bs^f)^bt)+718787259, dq) + cE
			*(*int32)(unsafe.Add(a, uint32(j))) = ds
			gb = *(*int32)(unsafe.Add(a, uint32(dc)))
			ez = cE + cv
			*(*int32)(unsafe.Add(a, uint32(i))) = ez
			eA = ds + aZ
			*(*int32)(unsafe.Add(a, uint32(j))) = eA
			eB = bt + eo
			*(*int32)(unsafe.Add(a, uint32(b))) = eB
			eC = ds + s + base.I32_rotl(gb+bs+(ds|(bt^f)^cE)+-343485551, dr)
			*(*int32)(unsafe.Add(a, uint32(p))) = eC
			eD = eu + f
			if eD != 0 {
				c = c + 64
				eu = eD
				cv = ez
				aZ = eA
				s = eC
				eo = eB
				continue
			}
			break
			break
		}
	}
	eE = 6
	ep = en << (uint(eE) % 32)
	eF = l1 + ep
	eq = l2 - ep
	eG = int32(uint32(eq) >> (uint(eE) % 32))
	if eG == 0 {
	} else {
		k = b + 12
		gc = *(*int32)(unsafe.Add(a, uint32(k)))
		l = b + 8
		gd = *(*int32)(unsafe.Add(a, uint32(l)))
		q = b + 4
		ge = *(*int32)(unsafe.Add(a, uint32(q)))
		gf = *(*int32)(unsafe.Add(a, uint32(b)))
		d = eF
		eH = eG
		cF = gc
		bu = gd
		t = ge
		er = gf
		for {
			gg = *(*int32)(unsafe.Add(a, uint32(d)))
			dt = 7
			X = base.I32_rotl(er+gg+((bu^cF)&t^cF)+-680876936, dt) + t
			*(*int32)(unsafe.Add(a, uint32(b))) = X
			cG = 4
			du = d + cG
			gh = *(*int32)(unsafe.Add(a, uint32(du)))
			cH = 12
			Y = base.I32_rotl(cF+gh+((t^bu)&X^bu)+-389564586, cH) + X
			*(*int32)(unsafe.Add(a, uint32(k))) = Y
			dv = d + 8
			gi = *(*int32)(unsafe.Add(a, uint32(dv)))
			dw = 17
			Z = base.I32_rotl(bu+gi+((X^t)&Y^t)+606105819, dw) + Y
			*(*int32)(unsafe.Add(a, uint32(l))) = Z
			dx = d + cH
			gj = *(*int32)(unsafe.Add(a, uint32(dx)))
			dy = 22
			aa = base.I32_rotl(t+gj+((Y^X)&Z^X)+-1044525330, dy) + Z
			*(*int32)(unsafe.Add(a, uint32(q))) = aa
			cI = 16
			dz = d + cI
			gk = *(*int32)(unsafe.Add(a, uint32(dz)))
			ab = base.I32_rotl(X+gk+((Z^Y)&aa^Y)+-176418897, dt) + aa
			*(*int32)(unsafe.Add(a, uint32(b))) = ab
			cJ = 20
			dA = d + cJ
			gl = *(*int32)(unsafe.Add(a, uint32(dA)))
			ac = base.I32_rotl(Y+gl+((aa^Z)&ab^Z)+1200080426, cH) + ab
			*(*int32)(unsafe.Add(a, uint32(k))) = ac
			dB = d + 24
			gm = *(*int32)(unsafe.Add(a, uint32(dB)))
			ad = base.I32_rotl(gm+Z+((ab^aa)&ac^aa)+-1473231341, dw) + ac
			*(*int32)(unsafe.Add(a, uint32(l))) = ad
			dC = d + 28
			gn = *(*int32)(unsafe.Add(a, uint32(dC)))
			ae = base.I32_rotl(gn+aa+((ac^ab)&ad^ab)+-45705983, dy) + ad
			*(*int32)(unsafe.Add(a, uint32(q))) = ae
			dD = d + 32
			gp = *(*int32)(unsafe.Add(a, uint32(dD)))
			af = base.I32_rotl(gp+ab+((ad^ac)&ae^ac)+1770035416, dt) + ae
			*(*int32)(unsafe.Add(a, uint32(b))) = af
			dE = d + 36
			gq = *(*int32)(unsafe.Add(a, uint32(dE)))
			ag = base.I32_rotl(gq+ac+((ae^ad)&af^ad)+-1958414417, cH) + af
			*(*int32)(unsafe.Add(a, uint32(k))) = ag
			dF = d + 40
			gr = *(*int32)(unsafe.Add(a, uint32(dF)))
			ah = base.I32_rotl(gr+ad+((af^ae)&ag^ae)+-42063, dw) + ag
			*(*int32)(unsafe.Add(a, uint32(l))) = ah
			dG = d + 44
			gs = *(*int32)(unsafe.Add(a, uint32(dG)))
			bv = base.I32_rotl(gs+ae+((ag^af)&ah^af)+-1990404162, dy) + ah
			*(*int32)(unsafe.Add(a, uint32(q))) = bv
			dH = d + 48
			gt = *(*int32)(unsafe.Add(a, uint32(dH)))
			bw = base.I32_rotl(gt+af+((ah^ag)&bv^ag)+1804603682, dt) + bv
			*(*int32)(unsafe.Add(a, uint32(b))) = bw
			dI = d + 52
			gu = *(*int32)(unsafe.Add(a, uint32(dI)))
			ai = base.I32_rotl(gu+ag+((bv^ah)&bw^ah)+-40341101, cH) + bw
			*(*int32)(unsafe.Add(a, uint32(k))) = ai
			dJ = d + 56
			gv = *(*int32)(unsafe.Add(a, uint32(dJ)))
			g = -1
			eI = ai ^ g
			aj = base.I32_rotl(gv+ah+(ai&bw|bv&eI)+-1502002290, dw) + ai
			*(*int32)(unsafe.Add(a, uint32(l))) = aj
			dK = d + 60
			gw = *(*int32)(unsafe.Add(a, uint32(dK)))
			eJ = aj ^ g
			bx = base.I32_rotl(gw+bv+(aj&ai|bw&eJ)+1236535329, dy) + aj
			*(*int32)(unsafe.Add(a, uint32(q))) = bx
			gx = *(*int32)(unsafe.Add(a, uint32(du)))
			dL = 5
			ak = base.I32_rotl(gx+bw+(bx&ai|aj&eI)+-165796510, dL) + bx
			*(*int32)(unsafe.Add(a, uint32(b))) = ak
			gy = *(*int32)(unsafe.Add(a, uint32(dB)))
			dM = 9
			al = base.I32_rotl(gy+ai+(ak&aj|bx&eJ)+-1069501632, dM) + ak
			*(*int32)(unsafe.Add(a, uint32(k))) = al
			gz = *(*int32)(unsafe.Add(a, uint32(dG)))
			dN = 14
			am = base.I32_rotl(gz+aj+((al^ak)&bx^ak)+643717713, dN) + al
			*(*int32)(unsafe.Add(a, uint32(l))) = am
			gA = *(*int32)(unsafe.Add(a, uint32(d)))
			an = base.I32_rotl(gA+bx+((am^al)&ak^al)+-373897302, cJ) + am
			*(*int32)(unsafe.Add(a, uint32(q))) = an
			gB = *(*int32)(unsafe.Add(a, uint32(dA)))
			ao = base.I32_rotl(gB+ak+((an^am)&al^am)+-701558691, dL) + an
			*(*int32)(unsafe.Add(a, uint32(b))) = ao
			gC = *(*int32)(unsafe.Add(a, uint32(dF)))
			ap = base.I32_rotl(gC+al+((ao^an)&am^an)+38016083, dM) + ao
			*(*int32)(unsafe.Add(a, uint32(k))) = ap
			gD = *(*int32)(unsafe.Add(a, uint32(dK)))
			aq = base.I32_rotl(gD+am+((ap^ao)&an^ao)+-660478335, dN) + ap
			*(*int32)(unsafe.Add(a, uint32(l))) = aq
			gE = *(*int32)(unsafe.Add(a, uint32(dz)))
			ar = base.I32_rotl(gE+an+((aq^ap)&ao^ap)+-405537848, cJ) + aq
			*(*int32)(unsafe.Add(a, uint32(q))) = ar
			gF = *(*int32)(unsafe.Add(a, uint32(dE)))
			as = base.I32_rotl(gF+ao+((ar^aq)&ap^aq)+568446438, dL) + ar
			*(*int32)(unsafe.Add(a, uint32(b))) = as
			gG = *(*int32)(unsafe.Add(a, uint32(dJ)))
			at = base.I32_rotl(gG+ap+((as^ar)&aq^ar)+-1019803690, dM) + as
			*(*int32)(unsafe.Add(a, uint32(k))) = at
			gH = *(*int32)(unsafe.Add(a, uint32(dx)))
			au = base.I32_rotl(gH+aq+((at^as)&ar^as)+-187363961, dN) + at
			*(*int32)(unsafe.Add(a, uint32(l))) = au
			gI = *(*int32)(unsafe.Add(a, uint32(dD)))
			av = base.I32_rotl(gI+ar+((au^at)&as^at)+1163531501, cJ) + au
			*(*int32)(unsafe.Add(a, uint32(q))) = av
			gJ = *(*int32)(unsafe.Add(a, uint32(dI)))
			aw = base.I32_rotl(gJ+as+((av^au)&at^au)+-1444681467, dL) + av
			*(*int32)(unsafe.Add(a, uint32(b))) = aw
			gK = *(*int32)(unsafe.Add(a, uint32(dv)))
			ax = base.I32_rotl(gK+at+((aw^av)&au^av)+-51403784, dM) + aw
			*(*int32)(unsafe.Add(a, uint32(k))) = ax
			gL = *(*int32)(unsafe.Add(a, uint32(dC)))
			cK = base.I32_rotl(gL+au+((ax^aw)&av^aw)+1735328473, dN) + ax
			*(*int32)(unsafe.Add(a, uint32(l))) = cK
			gM = *(*int32)(unsafe.Add(a, uint32(dH)))
			cL = base.I32_rotl(gM+av+((cK^ax)&aw^ax)+-1926607734, cJ) + cK
			*(*int32)(unsafe.Add(a, uint32(q))) = cL
			gN = *(*int32)(unsafe.Add(a, uint32(dA)))
			eK = cL ^ cK
			cM = base.I32_rotl(gN+aw+(eK^ax)+-378558, cG) + cL
			*(*int32)(unsafe.Add(a, uint32(b))) = cM
			gO = *(*int32)(unsafe.Add(a, uint32(dD)))
			dO = 11
			cN = base.I32_rotl(gO+ax+(cM^eK)+-2022574463, dO) + cM
			*(*int32)(unsafe.Add(a, uint32(k))) = cN
			gP = *(*int32)(unsafe.Add(a, uint32(dG)))
			eL = cN ^ cM
			by = base.I32_rotl(gP+cK+(eL^cL)+1839030562, cI) + cN
			*(*int32)(unsafe.Add(a, uint32(l))) = by
			gQ = *(*int32)(unsafe.Add(a, uint32(dJ)))
			dP = 23
			bz = base.I32_rotl(gQ+cL+(eL^by)+-35309556, dP) + by
			*(*int32)(unsafe.Add(a, uint32(q))) = bz
			gR = *(*int32)(unsafe.Add(a, uint32(du)))
			bA = base.I32_rotl(gR+cM+(by^cN^bz)+-1530992060, cG) + bz
			*(*int32)(unsafe.Add(a, uint32(b))) = bA
			gS = *(*int32)(unsafe.Add(a, uint32(dz)))
			bB = base.I32_rotl(gS+cN+(bz^by^bA)+1272893353, dO) + bA
			*(*int32)(unsafe.Add(a, uint32(k))) = bB
			gT = *(*int32)(unsafe.Add(a, uint32(dC)))
			bC = base.I32_rotl(gT+by+(bA^bz^bB)+-155497632, cI) + bB
			*(*int32)(unsafe.Add(a, uint32(l))) = bC
			gU = *(*int32)(unsafe.Add(a, uint32(dF)))
			bD = base.I32_rotl(gU+bz+(bB^bA^bC)+-1094730640, dP) + bC
			*(*int32)(unsafe.Add(a, uint32(q))) = bD
			gV = *(*int32)(unsafe.Add(a, uint32(dI)))
			bE = base.I32_rotl(gV+bA+(bC^bB^bD)+681279174, cG) + bD
			*(*int32)(unsafe.Add(a, uint32(b))) = bE
			gW = *(*int32)(unsafe.Add(a, uint32(d)))
			bF = base.I32_rotl(gW+bB+(bD^bC^bE)+-358537222, dO) + bE
			*(*int32)(unsafe.Add(a, uint32(k))) = bF
			gX = *(*int32)(unsafe.Add(a, uint32(dx)))
			bG = base.I32_rotl(gX+bC+(bE^bD^bF)+-722521979, cI) + bF
			*(*int32)(unsafe.Add(a, uint32(l))) = bG
			gY = *(*int32)(unsafe.Add(a, uint32(dB)))
			bH = base.I32_rotl(gY+bD+(bF^bE^bG)+76029189, dP) + bG
			*(*int32)(unsafe.Add(a, uint32(q))) = bH
			gZ = *(*int32)(unsafe.Add(a, uint32(dE)))
			bI = base.I32_rotl(gZ+bE+(bG^bF^bH)+-640364487, cG) + bH
			*(*int32)(unsafe.Add(a, uint32(b))) = bI
			g0 = *(*int32)(unsafe.Add(a, uint32(dH)))
			bJ = base.I32_rotl(g0+bF+(bH^bG^bI)+-421815835, dO) + bI
			*(*int32)(unsafe.Add(a, uint32(k))) = bJ
			g1 = *(*int32)(unsafe.Add(a, uint32(dK)))
			bK = base.I32_rotl(g1+bG+(bI^bH^bJ)+530742520, cI) + bJ
			*(*int32)(unsafe.Add(a, uint32(l))) = bK
			g2 = *(*int32)(unsafe.Add(a, uint32(dv)))
			bL = base.I32_rotl(g2+bH+(bJ^bI^bK)+-995338651, dP) + bK
			*(*int32)(unsafe.Add(a, uint32(q))) = bL
			g3 = *(*int32)(unsafe.Add(a, uint32(d)))
			dQ = 6
			bM = base.I32_rotl(g3+bI+(bL|(bJ^g)^bK)+-198630844, dQ) + bL
			*(*int32)(unsafe.Add(a, uint32(b))) = bM
			g4 = *(*int32)(unsafe.Add(a, uint32(dC)))
			dR = 10
			bN = base.I32_rotl(g4+bJ+(bM|(bK^g)^bL)+1126891415, dR) + bM
			*(*int32)(unsafe.Add(a, uint32(k))) = bN
			g5 = *(*int32)(unsafe.Add(a, uint32(dJ)))
			dS = 15
			bO = base.I32_rotl(g5+bK+(bN|(bL^g)^bM)+-1416354905, dS) + bN
			*(*int32)(unsafe.Add(a, uint32(l))) = bO
			g6 = *(*int32)(unsafe.Add(a, uint32(dA)))
			dT = 21
			bP = base.I32_rotl(g6+bL+(bO|(bM^g)^bN)+-57434055, dT) + bO
			*(*int32)(unsafe.Add(a, uint32(q))) = bP
			g7 = *(*int32)(unsafe.Add(a, uint32(dH)))
			bQ = base.I32_rotl(g7+bM+(bP|(bN^g)^bO)+1700485571, dQ) + bP
			*(*int32)(unsafe.Add(a, uint32(b))) = bQ
			g8 = *(*int32)(unsafe.Add(a, uint32(dx)))
			bR = base.I32_rotl(g8+bN+(bQ|(bO^g)^bP)+-1894986606, dR) + bQ
			*(*int32)(unsafe.Add(a, uint32(k))) = bR
			g9 = *(*int32)(unsafe.Add(a, uint32(dF)))
			bS = base.I32_rotl(g9+bO+(bR|(bP^g)^bQ)+-1051523, dS) + bR
			*(*int32)(unsafe.Add(a, uint32(l))) = bS
			ha = *(*int32)(unsafe.Add(a, uint32(du)))
			bT = base.I32_rotl(ha+bP+(bS|(bQ^g)^bR)+-2054922799, dT) + bS
			*(*int32)(unsafe.Add(a, uint32(q))) = bT
			hb = *(*int32)(unsafe.Add(a, uint32(dD)))
			bU = base.I32_rotl(hb+bQ+(bT|(bR^g)^bS)+1873313359, dQ) + bT
			*(*int32)(unsafe.Add(a, uint32(b))) = bU
			hc = *(*int32)(unsafe.Add(a, uint32(dK)))
			bV = base.I32_rotl(hc+bR+(bU|(bS^g)^bT)+-30611744, dR) + bU
			*(*int32)(unsafe.Add(a, uint32(k))) = bV
			hd = *(*int32)(unsafe.Add(a, uint32(dB)))
			bW = base.I32_rotl(hd+bS+(bV|(bT^g)^bU)+-1560198380, dS) + bV
			*(*int32)(unsafe.Add(a, uint32(l))) = bW
			he = *(*int32)(unsafe.Add(a, uint32(dI)))
			bX = base.I32_rotl(he+bT+(bW|(bU^g)^bV)+1309151649, dT) + bW
			*(*int32)(unsafe.Add(a, uint32(q))) = bX
			hf = *(*int32)(unsafe.Add(a, uint32(dz)))
			bY = base.I32_rotl(hf+bU+(bX|(bV^g)^bW)+-145523070, dQ) + bX
			*(*int32)(unsafe.Add(a, uint32(b))) = bY
			hg = *(*int32)(unsafe.Add(a, uint32(dG)))
			cO = base.I32_rotl(hg+bV+(bY|(bW^g)^bX)+-1120210379, dR) + bY
			*(*int32)(unsafe.Add(a, uint32(k))) = cO
			hh = *(*int32)(unsafe.Add(a, uint32(dv)))
			dU = base.I32_rotl(hh+bW+(cO|(bX^g)^bY)+718787259, dS) + cO
			*(*int32)(unsafe.Add(a, uint32(l))) = dU
			hi = *(*int32)(unsafe.Add(a, uint32(dE)))
			eM = cO + cF
			*(*int32)(unsafe.Add(a, uint32(k))) = eM
			eN = dU + bu
			*(*int32)(unsafe.Add(a, uint32(l))) = eN
			eO = bY + er
			*(*int32)(unsafe.Add(a, uint32(b))) = eO
			eP = dU + t + base.I32_rotl(hi+bX+(dU|(bY^g)^cO)+-343485551, dT)
			*(*int32)(unsafe.Add(a, uint32(q))) = eP
			eQ = eH + g
			if eQ != 0 {
				d = d + 64
				eH = eQ
				cF = eM
				bu = eN
				t = eP
				er = eO
				continue
			}
			break
			break
		}
	}
	base.MemoryFill(m, b+16, int32(0), int32(128))
	if cu == c0 {
	} else {
		base.MemoryCopy(m, b+16, eF+eq&-64, cu)
	}
	eR = b + 16 + cu
	hj = 128
	*(*uint8)(unsafe.Add(a, uint32(eR))) = uint8(hj)
	eS = eR + 1
	cP = (55 - l2) & 63
	if cP == 0 {
	} else {
		if cP == 0 {
		} else {
			base.MemoryFill(m, eS, int32(0), cP)
		}
	}
	*(*int64)(unsafe.Add(a, uint32(eS+cP))) = (base.I64_extend_i32_u(eq) + base.I64_extend_i32_u(ep)) << 3
	eT = int32(uint32(cu+cP+9) >> 6)
	if eT == 0 {
	} else {
		n = b + 12
		hk = *(*int32)(unsafe.Add(a, uint32(n)))
		o = b + 8
		hl = *(*int32)(unsafe.Add(a, uint32(o)))
		r = b + 4
		hm = *(*int32)(unsafe.Add(a, uint32(r)))
		hn = *(*int32)(unsafe.Add(a, uint32(b)))
		e = b + 16
		eU = eT
		cQ = hk
		bZ = hl
		u = hm
		es = hn
		for {
			ho = *(*int32)(unsafe.Add(a, uint32(e)))
			dV = 7
			ay = base.I32_rotl(es+ho+((bZ^cQ)&u^cQ)+-680876936, dV) + u
			*(*int32)(unsafe.Add(a, uint32(b))) = ay
			cR = 4
			dW = e + cR
			hp = *(*int32)(unsafe.Add(a, uint32(dW)))
			cS = 12
			az = base.I32_rotl(cQ+hp+((u^bZ)&ay^bZ)+-389564586, cS) + ay
			*(*int32)(unsafe.Add(a, uint32(n))) = az
			dX = e + 8
			hq = *(*int32)(unsafe.Add(a, uint32(dX)))
			dY = 17
			aA = base.I32_rotl(bZ+hq+((ay^u)&az^u)+606105819, dY) + az
			*(*int32)(unsafe.Add(a, uint32(o))) = aA
			dZ = e + cS
			hr = *(*int32)(unsafe.Add(a, uint32(dZ)))
			d0 = 22
			aB = base.I32_rotl(u+hr+((az^ay)&aA^ay)+-1044525330, d0) + aA
			*(*int32)(unsafe.Add(a, uint32(r))) = aB
			cT = 16
			d1 = e + cT
			hs = *(*int32)(unsafe.Add(a, uint32(d1)))
			aC = base.I32_rotl(ay+hs+((aA^az)&aB^az)+-176418897, dV) + aB
			*(*int32)(unsafe.Add(a, uint32(b))) = aC
			cU = 20
			d2 = e + cU
			ht = *(*int32)(unsafe.Add(a, uint32(d2)))
			aD = base.I32_rotl(az+ht+((aB^aA)&aC^aA)+1200080426, cS) + aC
			*(*int32)(unsafe.Add(a, uint32(n))) = aD
			d3 = e + 24
			hu = *(*int32)(unsafe.Add(a, uint32(d3)))
			aE = base.I32_rotl(hu+aA+((aC^aB)&aD^aB)+-1473231341, dY) + aD
			*(*int32)(unsafe.Add(a, uint32(o))) = aE
			d4 = e + 28
			hv = *(*int32)(unsafe.Add(a, uint32(d4)))
			aF = base.I32_rotl(hv+aB+((aD^aC)&aE^aC)+-45705983, d0) + aE
			*(*int32)(unsafe.Add(a, uint32(r))) = aF
			d5 = e + 32
			hw = *(*int32)(unsafe.Add(a, uint32(d5)))
			aG = base.I32_rotl(hw+aC+((aE^aD)&aF^aD)+1770035416, dV) + aF
			*(*int32)(unsafe.Add(a, uint32(b))) = aG
			d6 = e + 36
			hx = *(*int32)(unsafe.Add(a, uint32(d6)))
			aH = base.I32_rotl(hx+aD+((aF^aE)&aG^aE)+-1958414417, cS) + aG
			*(*int32)(unsafe.Add(a, uint32(n))) = aH
			d7 = e + 40
			hy = *(*int32)(unsafe.Add(a, uint32(d7)))
			aI = base.I32_rotl(hy+aE+((aG^aF)&aH^aF)+-42063, dY) + aH
			*(*int32)(unsafe.Add(a, uint32(o))) = aI
			d8 = e + 44
			hz = *(*int32)(unsafe.Add(a, uint32(d8)))
			b0 = base.I32_rotl(hz+aF+((aH^aG)&aI^aG)+-1990404162, d0) + aI
			*(*int32)(unsafe.Add(a, uint32(r))) = b0
			d9 = e + 48
			hA = *(*int32)(unsafe.Add(a, uint32(d9)))
			b1 = base.I32_rotl(hA+aG+((aI^aH)&b0^aH)+1804603682, dV) + b0
			*(*int32)(unsafe.Add(a, uint32(b))) = b1
			ea = e + 52
			hB = *(*int32)(unsafe.Add(a, uint32(ea)))
			aJ = base.I32_rotl(hB+aH+((b0^aI)&b1^aI)+-40341101, cS) + b1
			*(*int32)(unsafe.Add(a, uint32(n))) = aJ
			eb = e + 56
			hC = *(*int32)(unsafe.Add(a, uint32(eb)))
			h = -1
			eV = aJ ^ h
			aK = base.I32_rotl(hC+aI+(aJ&b1|b0&eV)+-1502002290, dY) + aJ
			*(*int32)(unsafe.Add(a, uint32(o))) = aK
			ec = e + 60
			hD = *(*int32)(unsafe.Add(a, uint32(ec)))
			eW = aK ^ h
			b2 = base.I32_rotl(hD+b0+(aK&aJ|b1&eW)+1236535329, d0) + aK
			*(*int32)(unsafe.Add(a, uint32(r))) = b2
			hE = *(*int32)(unsafe.Add(a, uint32(dW)))
			ed = 5
			aL = base.I32_rotl(hE+b1+(b2&aJ|aK&eV)+-165796510, ed) + b2
			*(*int32)(unsafe.Add(a, uint32(b))) = aL
			hF = *(*int32)(unsafe.Add(a, uint32(d3)))
			ee = 9
			aM = base.I32_rotl(hF+aJ+(aL&aK|b2&eW)+-1069501632, ee) + aL
			*(*int32)(unsafe.Add(a, uint32(n))) = aM
			hG = *(*int32)(unsafe.Add(a, uint32(d8)))
			ef = 14
			aN = base.I32_rotl(hG+aK+((aM^aL)&b2^aL)+643717713, ef) + aM
			*(*int32)(unsafe.Add(a, uint32(o))) = aN
			hH = *(*int32)(unsafe.Add(a, uint32(e)))
			aO = base.I32_rotl(hH+b2+((aN^aM)&aL^aM)+-373897302, cU) + aN
			*(*int32)(unsafe.Add(a, uint32(r))) = aO
			hI = *(*int32)(unsafe.Add(a, uint32(d2)))
			aP = base.I32_rotl(hI+aL+((aO^aN)&aM^aN)+-701558691, ed) + aO
			*(*int32)(unsafe.Add(a, uint32(b))) = aP
			hJ = *(*int32)(unsafe.Add(a, uint32(d7)))
			aQ = base.I32_rotl(hJ+aM+((aP^aO)&aN^aO)+38016083, ee) + aP
			*(*int32)(unsafe.Add(a, uint32(n))) = aQ
			hK = *(*int32)(unsafe.Add(a, uint32(ec)))
			aR = base.I32_rotl(hK+aN+((aQ^aP)&aO^aP)+-660478335, ef) + aQ
			*(*int32)(unsafe.Add(a, uint32(o))) = aR
			hL = *(*int32)(unsafe.Add(a, uint32(d1)))
			aS = base.I32_rotl(hL+aO+((aR^aQ)&aP^aQ)+-405537848, cU) + aR
			*(*int32)(unsafe.Add(a, uint32(r))) = aS
			hM = *(*int32)(unsafe.Add(a, uint32(d6)))
			aT = base.I32_rotl(hM+aP+((aS^aR)&aQ^aR)+568446438, ed) + aS
			*(*int32)(unsafe.Add(a, uint32(b))) = aT
			hN = *(*int32)(unsafe.Add(a, uint32(eb)))
			aU = base.I32_rotl(hN+aQ+((aT^aS)&aR^aS)+-1019803690, ee) + aT
			*(*int32)(unsafe.Add(a, uint32(n))) = aU
			hO = *(*int32)(unsafe.Add(a, uint32(dZ)))
			aV = base.I32_rotl(hO+aR+((aU^aT)&aS^aT)+-187363961, ef) + aU
			*(*int32)(unsafe.Add(a, uint32(o))) = aV
			hP = *(*int32)(unsafe.Add(a, uint32(d5)))
			aW = base.I32_rotl(hP+aS+((aV^aU)&aT^aU)+1163531501, cU) + aV
			*(*int32)(unsafe.Add(a, uint32(r))) = aW
			hQ = *(*int32)(unsafe.Add(a, uint32(ea)))
			aX = base.I32_rotl(hQ+aT+((aW^aV)&aU^aV)+-1444681467, ed) + aW
			*(*int32)(unsafe.Add(a, uint32(b))) = aX
			hR = *(*int32)(unsafe.Add(a, uint32(dX)))
			aY = base.I32_rotl(hR+aU+((aX^aW)&aV^aW)+-51403784, ee) + aX
			*(*int32)(unsafe.Add(a, uint32(n))) = aY
			hS = *(*int32)(unsafe.Add(a, uint32(d4)))
			cV = base.I32_rotl(hS+aV+((aY^aX)&aW^aX)+1735328473, ef) + aY
			*(*int32)(unsafe.Add(a, uint32(o))) = cV
			hT = *(*int32)(unsafe.Add(a, uint32(d9)))
			cW = base.I32_rotl(hT+aW+((cV^aY)&aX^aY)+-1926607734, cU) + cV
			*(*int32)(unsafe.Add(a, uint32(r))) = cW
			hU = *(*int32)(unsafe.Add(a, uint32(d2)))
			eX = cW ^ cV
			cX = base.I32_rotl(hU+aX+(eX^aY)+-378558, cR) + cW
			*(*int32)(unsafe.Add(a, uint32(b))) = cX
			hV = *(*int32)(unsafe.Add(a, uint32(d5)))
			eg = 11
			cY = base.I32_rotl(hV+aY+(cX^eX)+-2022574463, eg) + cX
			*(*int32)(unsafe.Add(a, uint32(n))) = cY
			hW = *(*int32)(unsafe.Add(a, uint32(d8)))
			eY = cY ^ cX
			b3 = base.I32_rotl(hW+cV+(eY^cW)+1839030562, cT) + cY
			*(*int32)(unsafe.Add(a, uint32(o))) = b3
			hX = *(*int32)(unsafe.Add(a, uint32(eb)))
			eh = 23
			b4 = base.I32_rotl(hX+cW+(eY^b3)+-35309556, eh) + b3
			*(*int32)(unsafe.Add(a, uint32(r))) = b4
			hY = *(*int32)(unsafe.Add(a, uint32(dW)))
			b5 = base.I32_rotl(hY+cX+(b3^cY^b4)+-1530992060, cR) + b4
			*(*int32)(unsafe.Add(a, uint32(b))) = b5
			hZ = *(*int32)(unsafe.Add(a, uint32(d1)))
			b6 = base.I32_rotl(hZ+cY+(b4^b3^b5)+1272893353, eg) + b5
			*(*int32)(unsafe.Add(a, uint32(n))) = b6
			h0 = *(*int32)(unsafe.Add(a, uint32(d4)))
			b7 = base.I32_rotl(h0+b3+(b5^b4^b6)+-155497632, cT) + b6
			*(*int32)(unsafe.Add(a, uint32(o))) = b7
			h1 = *(*int32)(unsafe.Add(a, uint32(d7)))
			b8 = base.I32_rotl(h1+b4+(b6^b5^b7)+-1094730640, eh) + b7
			*(*int32)(unsafe.Add(a, uint32(r))) = b8
			h2 = *(*int32)(unsafe.Add(a, uint32(ea)))
			b9 = base.I32_rotl(h2+b5+(b7^b6^b8)+681279174, cR) + b8
			*(*int32)(unsafe.Add(a, uint32(b))) = b9
			h3 = *(*int32)(unsafe.Add(a, uint32(e)))
			ca = base.I32_rotl(h3+b6+(b8^b7^b9)+-358537222, eg) + b9
			*(*int32)(unsafe.Add(a, uint32(n))) = ca
			h4 = *(*int32)(unsafe.Add(a, uint32(dZ)))
			cb = base.I32_rotl(h4+b7+(b9^b8^ca)+-722521979, cT) + ca
			*(*int32)(unsafe.Add(a, uint32(o))) = cb
			h5 = *(*int32)(unsafe.Add(a, uint32(d3)))
			cc = base.I32_rotl(h5+b8+(ca^b9^cb)+76029189, eh) + cb
			*(*int32)(unsafe.Add(a, uint32(r))) = cc
			h6 = *(*int32)(unsafe.Add(a, uint32(d6)))
			cd = base.I32_rotl(h6+b9+(cb^ca^cc)+-640364487, cR) + cc
			*(*int32)(unsafe.Add(a, uint32(b))) = cd
			h7 = *(*int32)(unsafe.Add(a, uint32(d9)))
			ce = base.I32_rotl(h7+ca+(cc^cb^cd)+-421815835, eg) + cd
			*(*int32)(unsafe.Add(a, uint32(n))) = ce
			h8 = *(*int32)(unsafe.Add(a, uint32(ec)))
			cf = base.I32_rotl(h8+cb+(cd^cc^ce)+530742520, cT) + ce
			*(*int32)(unsafe.Add(a, uint32(o))) = cf
			h9 = *(*int32)(unsafe.Add(a, uint32(dX)))
			cg = base.I32_rotl(h9+cc+(ce^cd^cf)+-995338651, eh) + cf
			*(*int32)(unsafe.Add(a, uint32(r))) = cg
			ia = *(*int32)(unsafe.Add(a, uint32(e)))
			ei = 6
			ch = base.I32_rotl(ia+cd+(cg|(ce^h)^cf)+-198630844, ei) + cg
			*(*int32)(unsafe.Add(a, uint32(b))) = ch
			ib = *(*int32)(unsafe.Add(a, uint32(d4)))
			ej = 10
			ci = base.I32_rotl(ib+ce+(ch|(cf^h)^cg)+1126891415, ej) + ch
			*(*int32)(unsafe.Add(a, uint32(n))) = ci
			ic = *(*int32)(unsafe.Add(a, uint32(eb)))
			ek = 15
			cj = base.I32_rotl(ic+cf+(ci|(cg^h)^ch)+-1416354905, ek) + ci
			*(*int32)(unsafe.Add(a, uint32(o))) = cj
			id = *(*int32)(unsafe.Add(a, uint32(d2)))
			el = 21
			ck = base.I32_rotl(id+cg+(cj|(ch^h)^ci)+-57434055, el) + cj
			*(*int32)(unsafe.Add(a, uint32(r))) = ck
			ie = *(*int32)(unsafe.Add(a, uint32(d9)))
			cl = base.I32_rotl(ie+ch+(ck|(ci^h)^cj)+1700485571, ei) + ck
			*(*int32)(unsafe.Add(a, uint32(b))) = cl
			ig = *(*int32)(unsafe.Add(a, uint32(dZ)))
			cm = base.I32_rotl(ig+ci+(cl|(cj^h)^ck)+-1894986606, ej) + cl
			*(*int32)(unsafe.Add(a, uint32(n))) = cm
			ih = *(*int32)(unsafe.Add(a, uint32(d7)))
			cn = base.I32_rotl(ih+cj+(cm|(ck^h)^cl)+-1051523, ek) + cm
			*(*int32)(unsafe.Add(a, uint32(o))) = cn
			ii = *(*int32)(unsafe.Add(a, uint32(dW)))
			co = base.I32_rotl(ii+ck+(cn|(cl^h)^cm)+-2054922799, el) + cn
			*(*int32)(unsafe.Add(a, uint32(r))) = co
			ij = *(*int32)(unsafe.Add(a, uint32(d5)))
			cp = base.I32_rotl(ij+cl+(co|(cm^h)^cn)+1873313359, ei) + co
			*(*int32)(unsafe.Add(a, uint32(b))) = cp
			ik = *(*int32)(unsafe.Add(a, uint32(ec)))
			cq = base.I32_rotl(ik+cm+(cp|(cn^h)^co)+-30611744, ej) + cp
			*(*int32)(unsafe.Add(a, uint32(n))) = cq
			il = *(*int32)(unsafe.Add(a, uint32(d3)))
			cr = base.I32_rotl(il+cn+(cq|(co^h)^cp)+-1560198380, ek) + cq
			*(*int32)(unsafe.Add(a, uint32(o))) = cr
			im = *(*int32)(unsafe.Add(a, uint32(ea)))
			cs = base.I32_rotl(im+co+(cr|(cp^h)^cq)+1309151649, el) + cr
			*(*int32)(unsafe.Add(a, uint32(r))) = cs
			in = *(*int32)(unsafe.Add(a, uint32(d1)))
			ct = base.I32_rotl(in+cp+(cs|(cq^h)^cr)+-145523070, ei) + cs
			*(*int32)(unsafe.Add(a, uint32(b))) = ct
			io = *(*int32)(unsafe.Add(a, uint32(d8)))
			cZ = base.I32_rotl(io+cq+(ct|(cr^h)^cs)+-1120210379, ej) + ct
			*(*int32)(unsafe.Add(a, uint32(n))) = cZ
			ip = *(*int32)(unsafe.Add(a, uint32(dX)))
			em = base.I32_rotl(ip+cr+(cZ|(cs^h)^ct)+718787259, ek) + cZ
			*(*int32)(unsafe.Add(a, uint32(o))) = em
			iq = *(*int32)(unsafe.Add(a, uint32(d6)))
			eZ = cZ + cQ
			*(*int32)(unsafe.Add(a, uint32(n))) = eZ
			e0 = em + bZ
			*(*int32)(unsafe.Add(a, uint32(o))) = e0
			e1 = ct + es
			*(*int32)(unsafe.Add(a, uint32(b))) = e1
			e2 = em + u + base.I32_rotl(iq+cs+(em|(ct^h)^cZ)+-343485551, el)
			*(*int32)(unsafe.Add(a, uint32(r))) = e2
			e3 = eU + h
			if e3 != 0 {
				e = e + 64
				eU = e3
				cQ = eZ
				bZ = e0
				u = e2
				es = e1
				continue
			}
			break
			break
		}
	}
	it = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = it
	iu = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0+8))) = iu
	m.G0 = b + 144
	return
}
func Fn8242(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var i, b, k, e, l, g, v, w, n, c, x, y, z, j, o, A int32
	var f, B, p, q, r, C, s, d, D, E, h int32
	var F, G, t, u int64
	var H float32
	_, _ = y, E
	i = 0
	if 4294967287 < uint32(l1) {
		h = i
		goto a
	}
	b = l0
c:
	k = *(*int32)(unsafe.Add(a, uint32(b+516)))
	if k != 0 {
		b = k
		goto c
	}
	e = l1 + 8
	l = *(*int32)(unsafe.Add(a, uint32(b+592)))
	if uint32(l^-1) < uint32(e) {
		h = i
		goto a
	}
	F = *(*int64)(unsafe.Add(a, uint32(b+608)))
	g = l + e
	if uint64(base.I64_extend_i32_u(g)) < uint64(F) {
		goto b
	}
	G = *(*int64)(unsafe.Add(a, uint32(b+560)))
	H = *(*float32)(unsafe.Add(a, uint32(b+604)))
	if base.F32_gt(base.F32_div(base.F32_convert_i32_u(g), base.F32_convert_i64_u(G)), H) == 0 {
		goto b
	}
	v = *(*int32)(unsafe.Add(a, uint32(b+600)))
	if v == 0 {
		h = i
		goto a
	}
	w = m.G0
	n = 48
	c = w - n
	m.G0 = c
	t = *(*int64)(unsafe.Add(a, uint32(b+560)))
	*(*int32)(unsafe.Add(a, uint32(c+40))) = l2
	*(*int32)(unsafe.Add(a, uint32(c+28))) = g
	*(*int32)(unsafe.Add(a, uint32(c+24))) = g
	*(*int32)(unsafe.Add(a, uint32(c+20))) = e
	*(*int32)(unsafe.Add(a, uint32(c+16))) = 43
	*(*float64)(unsafe.Add(a, uint32(c+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(g), base.F32_convert_i64_u(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = b
	x = *(*int32)(unsafe.Add(a, _consts[70]))
	y = Fn12633(m, x, 17059766, c)
	a = m.M
	m.G0 = c + n
	return 0
a:
	return h
b:
	z = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	j = m.T0[z].(func(*base.Module, int32) int32)(m, e)
	a = m.M
	if j == 0 {
		h = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(j))) = l1
	o = b + 592
	A = *(*int32)(unsafe.Add(a, uint32(o)))
	f = A + e
	*(*int32)(unsafe.Add(a, uint32(o))) = f
	B = *(*int32)(unsafe.Add(a, uint32(b+600)))
	if uint32(B) < 2 {
		goto d
	}
	p = b + 596
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(f) <= uint32(q) {
		r = q
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	r = f
e:
	C = m.G0
	s = 48
	d = C - s
	m.G0 = d
	u = *(*int64)(unsafe.Add(a, uint32(b+560)))
	*(*int32)(unsafe.Add(a, uint32(d+40))) = l2
	*(*int32)(unsafe.Add(a, uint32(d+28))) = r
	*(*int32)(unsafe.Add(a, uint32(d+24))) = f
	*(*int32)(unsafe.Add(a, uint32(d+20))) = e
	*(*int32)(unsafe.Add(a, uint32(d+16))) = 43
	*(*float64)(unsafe.Add(a, uint32(d+32))) = base.F64_promote_f32(base.F32_div(base.F32_convert_i32_u(f), base.F32_convert_i64_u(u)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(d))) = b
	D = *(*int32)(unsafe.Add(a, _consts[70]))
	E = Fn12633(m, D, 17059766, d)
	a = m.M
	m.G0 = d + s
d:
	h = j + 8
	goto a
}
func Fn8429(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var b, c, h, i, f, e, j, k, g, d int32
	var l, n, o, p, q, r int64
	if l2-l1 < 1 {
		goto b
	}
	b = l3 + 8
	c = l1
c:
	h = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(h)+uint32(_consts[141]))))
	switch i + -5 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = r + 1
i:
	d = c + 1
a:
	if 0 < l2-d {
		c = d
		goto c
	}
b:
	return
g:
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = q + 1
	f = 1
	e = c + f
	if f <= l2-e {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = e
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	p = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = p + 1
	goto i
f:
	o = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o + 1
	d = c + 4
	goto a
e:
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n + 1
	d = c + 3
	goto a
d:
	l = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = l + 1
	d = c + 2
	goto a
j:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(j)+uint32(_consts[141]))))
	if k == 10 {
		goto k
	}
	g = e
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = g
	goto a
k:
	g = c + 2
	goto l
}
func Fn8444(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.M
	var g, e, o, p, q, h, i, j, b, f, r, d, s, k, l, n int32
	var c int32
	g = -1
	if l2-l1 < 1 {
		c = g
		goto a
	}
	e = l0 + 72
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(e+o))))
	switch p + -20 {
	case 0:
		goto d
	default:
	case 2, 4:
		goto e
	case 7:
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1
g:
	c = 0
a:
	return c
e:
	h = 1
	i = l1 + h
	j = l2 - i
	if j < h {
		c = g
		goto a
	}
	b = i
	f = j
h:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	d = int32(*(*uint8)(unsafe.Add(a, uint32(e+r))))
	if 30 < uint32(d) {
		goto b
	}
	if int32(1)<<(uint(d)%32)&20971520 != 0 {
		goto i
	}
	if int32(1)<<(uint(d)%32)&2098688 != 0 {
		goto c
	}
	if d != 30 {
		goto b
	}
	if f == 1 {
		c = -1
		goto a
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b+1))))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e+s))))
	if 30 < uint32(k) {
		goto c
	}
	if int32(1)<<(uint(k)%32)&1075840512 != 0 {
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	return 16
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l1 + 1
	return 33
f:
	q = Fn8449(m, l0, l1+1, l2, l3)
	a = m.M
	return q
b:
	*(*int32)(unsafe.Add(a, uint32(l3))) = b
	goto g
i:
	l = -1
	n = f + l
	if 0 < n {
		b = b + 1
		f = n
		goto h
	}
	c = l
	goto a
}
func Fn8463(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var f, b, c, i, j, g, e, k, l, h, d int32
	var n, o, p, q, r, s int64
	if l2-l1 < 1 {
		goto b
	}
	f = l0 + 72
	b = l3 + 8
	c = l1
c:
	i = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	j = int32(*(*uint8)(unsafe.Add(a, uint32(f+i))))
	switch j + -5 {
	case 0:
		goto d
	case 1:
		goto e
	case 2:
		goto f
	default:
	case 4:
		goto g
	case 5:
		goto h
	}
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = s + 1
i:
	d = c + 1
a:
	if 0 < l2-d {
		c = d
		goto c
	}
b:
	return
g:
	r = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = r + 1
	g = 1
	e = c + g
	if g <= l2-e {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = e
	goto a
h:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	q = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(l3))) = q + 1
	goto i
f:
	p = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = p + 1
	d = c + 4
	goto a
e:
	o = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = o + 1
	d = c + 3
	goto a
d:
	n = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = n + 1
	d = c + 2
	goto a
j:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	l = int32(*(*uint8)(unsafe.Add(a, uint32(f+k))))
	if l == 10 {
		goto k
	}
	h = e
l:
	*(*int64)(unsafe.Add(a, uint32(b))) = 0
	d = h
	goto a
k:
	h = c + 2
	goto l
}
func Fn8673(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, f, l, n, o, p, e, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19762200, 6)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 4
	q = Fn8674(m, b+8, 19762206, e, f+e, 4637)
	a = m.M
	r = Fn8674(m, q, 19762210, 5, b+e, 4638)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn8677(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, k, c, g, l, E, n, F, G, H, I, f, h, o, J int32
	var p, q, r, s, t, u, K, i, j, v, w, x, L, N, O, y int32
	var P, Q, R, d, z, S, T, U, V, A, W, e, X, Y, B, C int32
	var Z int32
	_ = J
	D = m.G0
	b = D - 16
	m.G0 = b
	k = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	g = *(*int32)(unsafe.Add(a, uint32(c)+8))
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	E = *(*int32)(unsafe.Add(a, uint32(c)+12))
	n = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if n != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	F = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = E
	G = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if G == F {
		goto h
	}
	H = 0
	I = m.G0
	f = I - 16
	m.G0 = f
	h = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if h == 1 {
		goto i
	}
	o = h
j:
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(o)
	if h != 1 {
		goto b
	}
	J = 0
	p = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	q = 1
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(p)
	if p == q {
		goto k
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[145]))
	if s == r {
		goto l
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[146]))
	K = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, _consts[147])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[145])) = t
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(t)
	i = r
m:
	j = *(*int32)(unsafe.Add(a, uint32(u+i)))
	v = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < v {
		goto d
	}
	w = v + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = w
	if w != 0 {
		goto d
	}
	Fn2143(m, j)
	a = m.M
d:
	x = i + 4
	if s<<2 != x {
		i = x
		goto m
	}
	if K == 0 {
		goto b
	}
	Fn12724(m, u)
	a = m.M
b:
	m.G0 = f + 16
h:
	if -1 < g {
		goto n
	}
	N = 0
	O = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, O, 16908986)
	a = m.M
	d = N
c:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	if d == 0 {
		goto e
	}
	z = b + 12
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[14]))
	U = *(*int32)(unsafe.Add(a, uint32(z)))
	V = Fn3052(m, T, U, S)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(z))) = V
	A = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if A == 0 {
		goto e
	}
	W = *(*int32)(unsafe.Add(a, uint32(k)))
	e = *(*int32)(unsafe.Add(a, uint32(W)))
	if e == 0 {
		goto a
	}
	X = 0
	Y = *(*int32)(unsafe.Add(a, _consts[142]))
	if X < Y {
		goto o
	}
	Fn8596(m, e)
	a = m.M
a:
	Z = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = A
	m.G0 = b + 16
	return 1
f:
	Fn4780(m, n)
	a = m.M
	goto g
i:
	o = H
	goto j
l:
	L = 0
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(L)
	goto b
k:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if l != 0 {
		y = 0
		P = Fn3049(m, l, g, 1, y, y)
		a = m.M
		d = P
		goto c
	}
	if g == 0 {
		d = 20276568
		goto c
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, R, 16909038)
	a = m.M
	d = Q
	goto c
e:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	B = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < B {
		goto a
	}
	C = B + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = C
	if C != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
	goto a
}
func Fn8733(m *base.Module, l0 int32) int32 {
	a := m.M
	var v, c, k, w, x, l, g, y, z, A, B, e, n, o, C, D int32
	var E, F, h, p, G, q, b, H, f, i, r, j, I, d, s, t int32
	var J, K, L, N, O, P, Q, R, u int64
	v = m.G0
	c = v - 80
	m.G0 = c
	k = Fn570(m, l0)
	a = m.M
	if k != 0 {
		goto c
	}
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	l = x + 88
	g = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = w
	if g == 0 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+4))
	z = *(*int32)(unsafe.Add(a, _consts[148]))
	if z == 2 {
		goto e
	}
	A = 0
	B = m.G0
	e = B - 16
	m.G0 = e
	n = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = A
	o = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = n
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = c + 79
	C = *(*int32)(unsafe.Add(a, _consts[148]))
	if C != 2 {
		goto f
	}
	Fn4272(m, o)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = n
	E = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if E == D {
		goto a
	}
	Fn8558(m)
	a = m.M
a:
	m.G0 = e + 16
e:
	F = *(*int32)(unsafe.Add(a, _consts[149]))
	if y == F {
		goto g
	}
	h = c + 40
	p = 0
	G = m.G0
	q = 48
	b = G - q
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(p)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(p)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn11410(m, b+36, b+47)
	a = m.M
	J = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = L
	N = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(h))) = N
	m.G0 = b + q
h:
	j = c + 40
	O = *(*int64)(unsafe.Add(a, uint32(j)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(j)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(j)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = Q
	R = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	I = m.G0
	d = I - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 29
	*(*int32)(unsafe.Add(a, uint32(d))) = 19765800
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19764528
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c
	u = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(u)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(u)%64) | base.I64_extend_i32_u(d)
	Fn8589(m, 16780435, d+16, 19765832)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8565(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < s {
		goto b
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(l0))) = t
	if t != 0 {
		goto b
	}
	Fn2143(m, l0)
	a = m.M
b:
	m.G0 = c + 80
	return k
d:
	f = c + 40
	i = Fn12721(m, 8)
	a = m.M
	if i != 0 {
		goto i
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11405(m, e+4)
	a = m.M
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19766508
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(r)
	goto h
}
func Fn8772(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var v, c, j, w, x, k, f, y, z, A, B, d, l, n, C, D int32
	var E, F, g, o, G, p, b, H, q, e, h, r, i, s, t, u int32
	var I, J, K, L, N, O, P, Q int64
	v = m.G0
	c = v - 48
	m.G0 = c
	j = Fn861(m, l2, l1)
	a = m.M
	if j == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = j
	s = 0
d:
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	t = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 1073741823 < t {
		goto a
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(l1))) = u
	if u != 0 {
		goto a
	}
	Fn2143(m, l1)
	a = m.M
a:
	m.G0 = c + 48
	return
c:
	w = 0
	x = *(*int32)(unsafe.Add(a, _consts[2]))
	k = x + 88
	f = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = w
	if f == 0 {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(f)+4))
	z = *(*int32)(unsafe.Add(a, _consts[148]))
	if z == 2 {
		goto f
	}
	A = 0
	B = m.G0
	d = B - 16
	m.G0 = d
	l = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = A
	n = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	C = *(*int32)(unsafe.Add(a, _consts[148]))
	if C != 2 {
		goto g
	}
	Fn4272(m, n)
	a = m.M
	D = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = l
	E = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if E == D {
		goto b
	}
	Fn8558(m)
	a = m.M
b:
	m.G0 = d + 16
f:
	F = *(*int32)(unsafe.Add(a, _consts[149]))
	if y == F {
		goto h
	}
	g = c + 8
	o = 0
	G = m.G0
	p = 48
	b = G - p
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(o)
	H = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(H)
	Fn11410(m, b+36, b+47)
	a = m.M
	I = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = I
	J = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = J
	K = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = K
	L = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(g))) = L
	m.G0 = b + p
i:
	i = c + 8
	N = *(*int64)(unsafe.Add(a, uint32(i)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = N
	O = *(*int64)(unsafe.Add(a, uint32(i)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = O
	P = *(*int64)(unsafe.Add(a, uint32(i)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = P
	Q = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Q
	s = 1
	goto d
h:
	Fn8565(m, f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	q = 8
	e = c + q
	h = Fn12721(m, q)
	a = m.M
	if h != 0 {
		goto j
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn11405(m, d+4)
	a = m.M
	goto b
j:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(h))) = 19766508
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = h
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(r)
	goto i
}
func Fn8818(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, A, c, k, e, B, g, C, D, E, F, G, f, h, l, H int32
	var n, o, p, q, r, s, I, i, j, t, u, v, J, w, d, K int32
	var b, L, N, O, P, Q, R, x, S, y int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	_ = H
	z = 0
	A = m.G0
	c = A - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = z
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4763(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	g = l1 + 4
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C != 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	if e != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 64
	return
e:
	w = 24
	d = c + w
	K = m.G0
	b = K - 80
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn8591(m, l1, b+68, 19578164)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = aa
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4272(m, P)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = O
	R = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if R == Q {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 80
	ab = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if ab != 1 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = k
	E = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if E == D {
		goto a
	}
	F = 0
	G = m.G0
	f = G - 16
	m.G0 = f
	h = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if h == 1 {
		goto i
	}
	l = h
j:
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(l)
	if h != 1 {
		goto b
	}
	H = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(n)
	if n == o {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	if q == p {
		goto l
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[146]))
	I = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, _consts[147])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[145])) = r
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(r)
	i = p
m:
	j = *(*int32)(unsafe.Add(a, uint32(s+i)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto d
	}
	Fn2143(m, j)
	a = m.M
d:
	v = i + 4
	if q<<2 != v {
		i = v
		goto m
	}
	if I == 0 {
		goto b
	}
	Fn12724(m, s)
	a = m.M
b:
	m.G0 = f + 16
	goto a
f:
	Fn4780(m, e)
	a = m.M
	goto h
i:
	l = F
	goto j
l:
	J = 0
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(J)
	goto b
k:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S != 0 {
		goto n
	}
	y = x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	goto a
n:
	y = g
	goto o
}
func Fn8822(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, A, c, k, e, B, g, C, D, E, F, G, f, h, l, H int32
	var n, o, p, q, r, s, I, i, j, t, u, v, J, w, d, K int32
	var b, L, N, O, P, Q, R, x, S, y int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	_ = H
	z = 0
	A = m.G0
	c = A - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = z
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4763(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	g = l1 + 4
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C != 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	if e != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 64
	return
e:
	w = 24
	d = c + w
	K = m.G0
	b = K - 80
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn8591(m, l1, b+68, 19578184)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = aa
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4272(m, P)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = O
	R = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if R == Q {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 80
	ab = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if ab != 1 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = k
	E = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if E == D {
		goto a
	}
	F = 0
	G = m.G0
	f = G - 16
	m.G0 = f
	h = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if h == 1 {
		goto i
	}
	l = h
j:
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(l)
	if h != 1 {
		goto b
	}
	H = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(n)
	if n == o {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	if q == p {
		goto l
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[146]))
	I = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, _consts[147])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[145])) = r
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(r)
	i = p
m:
	j = *(*int32)(unsafe.Add(a, uint32(s+i)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto d
	}
	Fn2143(m, j)
	a = m.M
d:
	v = i + 4
	if q<<2 != v {
		i = v
		goto m
	}
	if I == 0 {
		goto b
	}
	Fn12724(m, s)
	a = m.M
b:
	m.G0 = f + 16
	goto a
f:
	Fn4780(m, e)
	a = m.M
	goto h
i:
	l = F
	goto j
l:
	J = 0
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(J)
	goto b
k:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S != 0 {
		goto n
	}
	y = x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	goto a
n:
	y = g
	goto o
}
func Fn8839(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var z, c, l, A, B, n, g, C, D, E, F, d, o, p, G, H int32
	var I, J, h, q, K, r, b, L, s, e, i, t, N, k, u, O int32
	var P, v, j, w, x, Q, f, R, S, y int32
	var T, U, V, W int64
	z = m.G0
	c = z - 48
	m.G0 = c
	l = Fn502(m, l1, 0)
	a = m.M
	if -1 < l {
		y = l
		goto c
	}
	A = 0
	B = *(*int32)(unsafe.Add(a, _consts[2]))
	n = B + 88
	g = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = A
	if g == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	D = *(*int32)(unsafe.Add(a, _consts[148]))
	if D == 2 {
		goto e
	}
	E = 0
	F = m.G0
	d = F - 16
	m.G0 = d
	o = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = E
	p = Fn4271(m)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = c + 47
	G = *(*int32)(unsafe.Add(a, _consts[148]))
	if G != 2 {
		goto f
	}
	Fn4272(m, p)
	a = m.M
	H = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = o
	I = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if I == H {
		goto b
	}
	Fn8558(m)
	a = m.M
b:
	m.G0 = d + 16
e:
	J = *(*int32)(unsafe.Add(a, _consts[149]))
	if C == J {
		goto g
	}
	h = c + 8
	q = 0
	K = m.G0
	r = 48
	b = K - r
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+8)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(b)+36)) = uint8(q)
	L = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(L)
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
	m.G0 = b + r
h:
	N = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if N != 1 {
		goto i
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	u = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if u != 0 {
		goto j
	}
	O = 0
	P = *(*int32)(unsafe.Add(a, _consts[2]))
	v = P + 88
	j = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = k
	if j == O {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < w {
		goto a
	}
	x = w + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = x
	if x != 0 {
		goto a
	}
	Fn2143(m, j)
	a = m.M
a:
	Fn4155(m, l1, l1, 0)
	a = m.M
	y = 0
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = y
	m.G0 = c + 48
	return
g:
	Fn8565(m, g)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	s = 8
	e = c + s
	i = Fn12721(m, s)
	a = m.M
	if i != 0 {
		goto k
	}
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	Fn11405(m, d+4)
	a = m.M
	goto b
k:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(i))) = 19766508
	t = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(t)
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = 19766556
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(t)
	goto h
j:
	R = *(*int32)(unsafe.Add(a, uint32(k+4)))
	S = *(*int32)(unsafe.Add(a, uint32(k+12)))
	Fn8562(m, u, R, S)
	a = m.M
	goto a
i:
	Q = m.G0
	f = Q - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 60
	*(*int32)(unsafe.Add(a, uint32(f))) = 19765564
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8589(m, 16780778, f+8, 19765624)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn8907(m *base.Module, l0 int32) {
	a := m.M
	var o, c, e, f, g, h, i, j, p, b, d, k, q, r, s, l int32
	var n int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o != 0 {
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if 1 < uint32(e) {
		goto c
	}
	f = 0
d:
	switch f {
	case 0:
		goto a
	case 1:
		goto e
	default:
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
f:
	Fn2143(m, c)
	a = m.M
	return
a:
	return
b:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == 0 {
		goto a
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(b)))
	if k == 0 {
		goto h
	}
	m.T0[k].(func(*base.Module, int32))(m, d)
	a = m.M
h:
	q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if q == 0 {
		goto a
	}
	Fn12725(m, d)
	a = m.M
	return
e:
	i = *(*int32)(unsafe.Add(a, uint32(c)))
	if 1073741823 < i {
		goto a
	}
	j = i + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = j
	if j == 0 {
		goto f
	}
	goto a
c:
	f = e + -1
	goto d
g:
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[142]))
	if !(r < s) {
		Fn8596(m, b)
		a = m.M
		return
	}
	l = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < l {
		goto a
	}
	n = l + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = n
	if n != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn8926(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, b, j, p, F, c, q, G, H, r, s, k, t, h, I, J int32
	var u, v, w, K, x, e, L, N, y, z, O, P, f, Q, R, A int32
	var B, l, S, i, T, d, n, C, U, D, o, V, W, X, Y, Z int32
	var g, aa int32
	var ab, ac, ad, ae int64
	E = m.G0
	b = E - 48
	m.G0 = b
	j = Fn12722(m, 114)
	a = m.M
	if j == 0 {
		goto g
	}
	base.MemoryCopy(m, j, int32(19600752), int32(114))
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 1073741823 < p {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = p + 1
h:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 489626271744
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967182
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+156)))
	if F != 0 {
		goto i
	}
	c = b + 12
	q = *(*int32)(unsafe.Add(a, uint32(c)))
	if q == 2 {
		goto c
	}
	if q != 0 {
		goto j
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if G == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = H
k:
	Fn12724(m, x)
	a = m.M
c:
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if e == 0 {
		goto a
	}
	L = 0
	N = *(*int32)(unsafe.Add(a, _consts[142]))
	if L < N {
		goto l
	}
	Fn8596(m, e)
	a = m.M
a:
	O = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if O < 1 {
		goto m
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Fn12724(m, P)
	a = m.M
m:
	f = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if f == 0 {
		goto b
	}
	Q = 0
	R = *(*int32)(unsafe.Add(a, _consts[142]))
	if Q < R {
		goto n
	}
	Fn8596(m, f)
	a = m.M
e:
	m.G0 = b + 48
	return
g:
	Fn8566(m, 1, 114)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	l = *(*int32)(unsafe.Add(a, uint32(l1)+152))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+144))
	if l != S {
		goto f
	}
	i = l1 + 144
	T = m.G0
	d = T - 16
	m.G0 = d
	n = 4
	C = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(i)+4))
	D = C << 1
	if uint32(n) < uint32(D) {
		goto o
	}
	o = n
p:
	Fn8631(m, d+n, C, U, o, 4, 36)
	a = m.M
	V = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if V != 1 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(d)+8))
	X = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8629(m, W, X)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	s = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if s == 0 {
		goto r
	}
	k = r
	t = s
s:
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	I = 0
	J = *(*int32)(unsafe.Add(a, _consts[142]))
	if I < J {
		goto t
	}
	Fn8596(m, h)
	a = m.M
d:
	w = t + -1
	if w != 0 {
		k = k + 4
		t = w
		goto s
	}
r:
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if K == 0 {
		goto c
	}
	x = r
	goto k
t:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	if 1073741823 < u {
		goto d
	}
	v = u + -1
	*(*int32)(unsafe.Add(a, uint32(h))) = v
	if v != 0 {
		goto d
	}
	Fn2143(m, h)
	a = m.M
	goto d
l:
	y = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1073741823 < y {
		goto a
	}
	z = y + -1
	*(*int32)(unsafe.Add(a, uint32(e))) = z
	if z != 0 {
		goto a
	}
	Fn2143(m, e)
	a = m.M
	goto a
b:
	goto e
n:
	A = *(*int32)(unsafe.Add(a, uint32(f)))
	if 1073741823 < A {
		goto b
	}
	B = A + -1
	*(*int32)(unsafe.Add(a, uint32(f))) = B
	if B != 0 {
		goto b
	}
	Fn2143(m, f)
	a = m.M
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(l1)+152)) = l + 1
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+148))
	g = Z + l*36
	ab = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(g))) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(b)+36))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ae
	aa = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = aa
	goto e
o:
	o = D
	goto p
q:
	Y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = Y
	m.G0 = d + 16
	goto f
}
func Fn9123(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var p, b, q, r, g, c, s, t, h, u, v, i, j, k, e, l int32
	var f, n, o, w, d int32
	var x, y, z, A int64
	p = m.G0
	b = p - 48
	m.G0 = b
	q = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if q == 3 {
		h = 20515808
		goto b
	}
	r = m.G0
	g = 16
	c = r - g
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19606716
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8568(m, b+8, 20515768, 4732, 19579975, 21, c+4)
	a = m.M
	m.G0 = c + g
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+12))
	h = t
b:
	u = *(*int32)(unsafe.Add(a, uint32(h)))
	Fn8594(m, b+8, 20218840, u)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if v != 1 {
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
	i = 1
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	j = *(*int32)(unsafe.Add(a, uint32(l1)+216))
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = k + -1
	if k != i {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l1+216)))
	Fn8861(m, e+8)
	a = m.M
	if e == -1 {
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l + -1
	if l != 1 {
		goto a
	}
	Fn12724(m, e)
	a = m.M
a:
	Fn8859(m, l1)
	a = m.M
e:
	m.G0 = b + 48
	return
c:
	o = 16
	w = m.G0
	d = w - o
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 21
	*(*int32)(unsafe.Add(a, uint32(d))) = 19579975
	Fn11407(m, b+o)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(d)
	Fn8589(m, 16964439, d+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+12))
	base.MemoryCopy(m, f+8, l1, int32(224))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = f
	n = 0
	*(*int32)(unsafe.Add(a, uint32(f)+232)) = n
	*(*int32)(unsafe.Add(a, uint32(l0))) = n
	goto e
}
func Fn9193(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 20090056, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 5
	p = Fn8674(m, b+8, 20090069, e, l0, 4672)
	a = m.M
	q = Fn8674(m, p, 20090074, e, b+4, 4673)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9195(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, f, n, g, o, p, q, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 9
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 20103626, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	r = Fn8674(m, b+8, 20103635, 11, e, 4637)
	a = m.M
	s = Fn8674(m, r, 20103646, g, b+f, 4674)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19776083, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19631645, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9245(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19613941, 19)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8674(m, b+8, 19613114, 15, l0, 4680)
	a = m.M
	q = Fn8674(m, p, 19612998, 6, b+e, 4689)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9260(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19613275, 14)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8674(m, b+8, 19592615, 5, l0, 4686)
	a = m.M
	q = Fn8674(m, p, 19612806, 10, b+e, 4683)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9267(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19615804, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 7
	q = Fn8674(m, b+8, 19594054, f, l0, 4707)
	a = m.M
	r = Fn8674(m, q, 19594061, f, b+e, 4708)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9269(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32, l13 int32, l14 int32, l15 int32, l16 int32, l17 int32, l18 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, q, r, e, f, g, c, s int32
	var t, u, v, w, x, y, z, A, d int32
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
	q = Fn8674(m, p, l11, l12, l13, l14)
	a = m.M
	r = Fn8674(m, q, l15, l16, l17, l18)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9273(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, g, v, P, c, e, h, f, w, x, y, i, z, A, B int32
	var C, D, Q, R, E, j, d, F, G, H, I, S, k, l, J, T int32
	var n, K, U, V, o, p, W, q, L, X, Y, r, s, Z, t, N int32
	var aa, u int32
	O = m.G0
	b = O - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < 1000 {
		j = 10
		d = e
		goto d
	}
	h = 10
	f = e
e:
	w = c + 6 + h
	x = -4
	y = 10000
	i = base.I32_div_u_s(f, y)
	z = f - i*y
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(D)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32((z-C*B)&A<<(uint(D)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(R)
	E = h + x
	if 9999999 < uint32(f) {
		h = E
		f = i
		goto e
	}
	j = E
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	J = l + -1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+J))) = uint8(T)
	n = J
i:
	K = 1
	U = Fn9158(m, l1, K, K, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = U
a:
	m.G0 = b + 16
	return u
c:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 9
	s = Y
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[152]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+-2))) = uint8(Z)
	t = r + -1
	N = int32(uint32(s) >> 4)
	if N != 0 {
		r = t
		s = N
		goto j
	}
	aa = Fn9158(m, l1, 1, 20107708, 2, b+8+t+-1, 9-t)
	a = m.M
	u = aa
	goto a
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 9
	p = V
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(W)
	q = o + -1
	L = int32(uint32(p) >> 4)
	if L != 0 {
		o = q
		p = L
		goto k
	}
	X = Fn9158(m, l1, 1, 20107708, 2, b+8+q+-1, 9-q)
	a = m.M
	u = X
	goto a
f:
	F = j + -2
	G = 65535
	H = 100
	I = base.I32_div_u_s(d&G, H)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((d-I*H)&G<<1)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+F))) = uint16(S)
	k = I
	l = F
	goto g
}
func Fn9281(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var Q, b, v, w, R, c, g, x, y, z, A, B, C, D, S, T int32
	var E, h, F, G, H, I, J, U, i, K, V, j, W, k, X, l int32
	var Y, n, Z, o, aa, p int32
	var d, L, q, e, N, r, f, s, ab, t, O, u, P int64
	Q = m.G0
	b = Q - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w&33554432 != 0 {
		goto b
	}
	d = *(*int64)(unsafe.Add(a, uint32(v)))
	if w&67108864 != 0 {
		goto c
	}
	R = m.G0
	c = R - 32
	m.G0 = c
	L = d >> 63
	q = d ^ L - L
	if uint64(q) < 1000 {
		h = 20
		f = q
		goto d
	}
	g = 20
	e = q
e:
	x = c + 12 + g
	y = -4
	N = 10000
	r = base.I64_div_u_s(e, N)
	z = base.I32_wrap_i64(e - r*N)
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	S = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(D)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(x+y))) = uint16(S)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((z-C*B)&A<<(uint(D)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(x+-2))) = uint16(T)
	E = g + y
	if 9999999 < uint64(e) {
		g = E
		e = r
		goto e
	}
	h = E
	f = r
d:
	if uint64(f) <= 9 {
		i = h
		s = f
		goto f
	}
	F = h + -2
	G = base.I32_wrap_i64(f)
	H = 65535
	I = 100
	J = base.I32_div_u_s(G&H, I)
	U = int32(*(*uint16)(unsafe.Add(a, uint32((G-J*I)&H<<1)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+F))) = uint16(U)
	i = F
	s = base.I64_extend_i32_u(J)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		j = i
		goto h
	}
g:
	K = i + -1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)<<1)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c+12+K))) = uint8(V)
	j = K
h:
	W = Fn9158(m, l1, base.B2i32(-1 < d), 1, 0, c+12+j, 20-j)
	a = m.M
	m.G0 = c + 32
	p = W
a:
	m.G0 = b + 16
	return p
c:
	n = 17
	u = d
i:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&15)+uint32(_consts[152]))))
	*(*uint8)(unsafe.Add(a, uint32(b+n+-2))) = uint8(Z)
	o = n + -1
	P = int64(uint64(u) >> 4)
	if P != 0 {
		n = o
		u = P
		goto i
	}
	aa = Fn9158(m, l1, 1, 20107708, 2, b+o+-1, 17-o)
	a = m.M
	p = aa
	goto a
b:
	ab = *(*int64)(unsafe.Add(a, uint32(v)))
	k = 17
	t = ab
j:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(b+k+-2))) = uint8(X)
	l = k + -1
	O = int64(uint64(t) >> 4)
	if O != 0 {
		k = l
		t = O
		goto j
	}
	Y = Fn9158(m, l1, 1, 20107708, 2, b+l+-1, 17-l)
	a = m.M
	p = Y
	goto a
}
func Fn9295(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, o, p, q, f, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 10
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19620384, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8674(m, b+8, 19620394, e, l0+12, 4711)
	a = m.M
	f = 4
	r = Fn8674(m, q, 19620404, f, b+f, 4712)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9296(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, b, i, d, f, e, k, l, g, n, o, p, q, r, h, s int32
	var t, u, v, w, c int32
	j = m.G0
	b = j - 16
	m.G0 = b
	i = 1
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	e = *(*int32)(unsafe.Add(a, uint32(f)+12))
	k = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19620646, 14)
	a = m.M
	if k != 0 {
		c = i
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if l&128 != 0 {
		goto c
	}
	g = 1
	n = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631423, g)
	a = m.M
	if n != 0 {
		c = g
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	q = Fn9155(m, o, p, d, f)
	a = m.M
	if q == 0 {
		goto b
	}
	c = g
a:
	m.G0 = b + 16
	return c
b:
	w = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19777040, 1)
	a = m.M
	c = w
	goto a
c:
	r = m.T0[e].(func(*base.Module, int32, int32, int32) int32)(m, d, 19631424, 2)
	a = m.M
	if r != 0 {
		c = i
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = f
	*(*int32)(unsafe.Add(a, uint32(b))) = d
	h = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(h)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = b + 15
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = Fn9155(m, s, t, b, 19631696)
	a = m.M
	if u != 0 {
		c = h
		goto a
	}
	v = Fn9209(m, b, 19631421, 2)
	a = m.M
	if v != 0 {
		c = h
		goto a
	}
	goto b
	goto b
}
func Fn9308(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19615804, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 7
	q = Fn8674(m, b+8, 19594054, f, l0, 4713)
	a = m.M
	r = Fn8674(m, q, 19594061, f, b+e, 4714)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9314(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, f, n, o, p, q, g, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 19615804, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	g = 7
	r = Fn8674(m, b+8, 19594054, g, e, 4707)
	a = m.M
	s = Fn8674(m, r, 19594061, g, b+f, 4708)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19776083, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19631645, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9324(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var h, i, b, j, k, l, n, o, p, e, f, g, c, q, r, s int32
	var t, u, v, w, x, y, d int32
	h = 0
	i = m.G0
	b = i - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l1)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	l = *(*int32)(unsafe.Add(a, uint32(k)+12))
	n = m.T0[l].(func(*base.Module, int32, int32, int32) int32)(m, j, 19618237, 9)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(h)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	o = Fn8674(m, b+8, 19601660, 6, l0+48, 4719)
	a = m.M
	p = Fn8674(m, o, 19596984, 7, b+4, 4720)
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
func Fn9475(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var f, b, g, c, h, d, e, i, j int32
	var k, l, n, o, p, q, r, s int64
	f = m.G0
	b = f - 48
	m.G0 = b
	Fn9528(m, b+8, l1)
	a = m.M
	g = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if g != 1 {
		c = *(*int32)(unsafe.Add(a, uint32(b)+12))
		Fn9528(m, b+8, l2)
		a = m.M
		h = *(*int32)(unsafe.Add(a, uint32(b)+8))
		if h != 1 {
			j = *(*int32)(unsafe.Add(a, uint32(b)+12))
			*(*int32)(unsafe.Add(a, uint32(l0)+8)) = j
			*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c
			*(*int32)(unsafe.Add(a, uint32(l0))) = 0
		} else {
			p = *(*int64)(unsafe.Add(a, uint32(b)+40))
			*(*int64)(unsafe.Add(a, uint32(l0)+32)) = p
			q = *(*int64)(unsafe.Add(a, uint32(b)+32))
			*(*int64)(unsafe.Add(a, uint32(l0)+24)) = q
			r = *(*int64)(unsafe.Add(a, uint32(b)+24))
			*(*int64)(unsafe.Add(a, uint32(l0)+16)) = r
			s = *(*int64)(unsafe.Add(a, uint32(b)+16))
			*(*int64)(unsafe.Add(a, uint32(l0)+8)) = s
			*(*int32)(unsafe.Add(a, uint32(l0))) = 1
			if c == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(c+4)))
				if d == 0 {
				} else {
					e = d << 2 & -8
					if e+d == -17 {
					} else {
						i = *(*int32)(unsafe.Add(a, uint32(c)))
						Fn12725(m, i-e+-8)
						a = m.M
					}
				}
				Fn12725(m, c)
				a = m.M
			}
		}
	} else {
		k = *(*int64)(unsafe.Add(a, uint32(b)+40))
		*(*int64)(unsafe.Add(a, uint32(l0)+32)) = k
		l = *(*int64)(unsafe.Add(a, uint32(b)+32))
		*(*int64)(unsafe.Add(a, uint32(l0)+24)) = l
		n = *(*int64)(unsafe.Add(a, uint32(b)+24))
		*(*int64)(unsafe.Add(a, uint32(l0)+16)) = n
		o = *(*int64)(unsafe.Add(a, uint32(b)+16))
		*(*int64)(unsafe.Add(a, uint32(l0)+8)) = o
		*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	}
	m.G0 = b + 48
	return
}
func Fn9692(m *base.Module, l0 int32) {
	b := m.M
	var g, p, a, q, c, h, r, s, t, u, v, w, i, j, d, k int32
	var x, l, y, n, z, o, A, e, f int32
	g = 0
	p = m.G0
	a = p - 96
	m.G0 = a
	Fn8625(m, a, 19582656, 21, 19582677, 2)
	b = m.M
	q = 1
	*(*uint16)(unsafe.Add(b, uint32(a)+72)) = uint16(q)
	*(*int64)(unsafe.Add(b, uint32(a)+64)) = 90194313216
	c = g
	h = g
c:
	r = *(*int32)(unsafe.Add(b, uint32(a)+48))
	Fn8626(m, a+84, a)
	b = m.M
	s = *(*int32)(unsafe.Add(b, uint32(a)+84))
	if s != 0 {
		goto d
	}
	t = int32(*(*uint8)(unsafe.Add(b, uint32(a)+73)))
	if t != 0 {
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(b, uint32(a)+72)))
	if u != 1 {
		goto e
	}
	v = *(*int32)(unsafe.Add(b, uint32(a)+68))
	w = *(*int32)(unsafe.Add(b, uint32(a)+64))
	d = w
	k = v
f:
	x = *(*int32)(unsafe.Add(b, uint32(a)+48))
	e = x + d
	f = k - d
b:
	*(*int32)(unsafe.Add(b, uint32(l0)+4)) = f
	*(*int32)(unsafe.Add(b, uint32(l0))) = e
	m.G0 = a + 96
	return
a:
	if c != 0 {
		e = c
		f = h
		goto b
	}
	Fn8668(m, 19632748, 43, 19582680)
	b = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	l = *(*int32)(unsafe.Add(b, uint32(a)+64))
	y = *(*int32)(unsafe.Add(b, uint32(a)+92))
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = y
	n = r + l
	z = *(*int32)(unsafe.Add(b, uint32(a)+88))
	o = z - l
	A = int32(*(*uint8)(unsafe.Add(b, uint32(a)+73)))
	if A != 1 {
		c = n
		h = o
		goto c
	}
	e = n
	f = o
	goto b
e:
	i = *(*int32)(unsafe.Add(b, uint32(a)+68))
	j = *(*int32)(unsafe.Add(b, uint32(a)+64))
	if i == j {
		goto a
	}
	d = j
	k = i
	goto f
}
func Fn9764(m *base.Module, l0 int32) {
	a := m.M
	var l, c, n, e, o, f, g, p, q, d, h, i, r, s, b, t int32
	var u, j, k int32
	l = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = *(*int32)(unsafe.Add(a, _consts[142]))
	if l < n {
		goto e
	}
	Fn8596(m, c)
	a = m.M
c:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[142]))
	if p < q {
		d = g
		goto d
	}
	Fn8596(m, g)
	a = m.M
b:
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12725(m, s)
		a = m.M
	}
	b = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if b == 0 {
		goto a
	}
	t = 0
	u = *(*int32)(unsafe.Add(a, _consts[142]))
	if t < u {
		goto f
	}
	Fn8596(m, b)
	a = m.M
	return
d:
	h = *(*int32)(unsafe.Add(a, uint32(d)))
	if 1073741823 < h {
		goto b
	}
	i = h + -1
	*(*int32)(unsafe.Add(a, uint32(d))) = i
	if i != 0 {
		goto b
	}
	Fn2143(m, d)
	a = m.M
	goto b
e:
	e = *(*int32)(unsafe.Add(a, uint32(c)))
	if !(e < 1073741824) {
		o = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		d = o
		goto d
	}
	f = e + -1
	*(*int32)(unsafe.Add(a, uint32(c))) = f
	if f != 0 {
		goto c
	}
	Fn2143(m, c)
	a = m.M
	goto c
a:
	return
f:
	j = *(*int32)(unsafe.Add(a, uint32(b)))
	if 1073741823 < j {
		goto a
	}
	k = j + -1
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	if k != 0 {
		goto a
	}
	Fn2143(m, b)
	a = m.M
	goto a
}
func Fn9812(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, e, a, c, d, f, g, i int32
	h = m.G0
	e = 80
	a = h - e
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19612076
	d = 19611692
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 48
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 47
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 46
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 45
	f = 19612228
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19616888
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = d
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 44
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + 49
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	g = 9
	i = Fn9316(m, l1, 19616976, 23, 19616904, g, a+4, g)
	b = m.M
	m.G0 = a + e
	return i
}
func Fn9852(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 80
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19615012
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 19614000
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 27
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19613984
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 26
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19611692
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 25
	e = 19612024
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 20
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19616360
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 24
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 16
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19615604
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 12
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19616344
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + 28
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	f = 9
	h = Fn9316(m, l1, 19616520, 18, 19616448, f, a+4, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn9860(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, a, i, c, e, f, g, j int32
	h = m.G0
	d = 80
	a = h - d
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19612076
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 19611772
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 72
	e = 19617912
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 96
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19617928
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 108
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 84
	f = 19611692
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 113
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19617896
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19612228
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 112
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + 114
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	g = 9
	j = Fn9316(m, l1, 19618016, 12, 19617944, g, a+4, g)
	b = m.M
	m.G0 = a + d
	return j
}
func Fn9861(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var h, d, a, i, c, e, f, g, j int32
	h = m.G0
	d = 80
	a = h - d
	m.G0 = a
	i = *(*int32)(unsafe.Add(b, uint32(l0)))
	c = *(*int32)(unsafe.Add(b, uint32(i)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19612076
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 19611772
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c + 72
	e = 19617912
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 96
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19617928
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 108
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = e
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 84
	f = 19611692
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 113
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19617896
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 8
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19612228
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = f
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 112
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + 114
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	g = 9
	j = Fn9316(m, l1, 19620175, 21, 19617944, g, a+4, g)
	b = m.M
	m.G0 = a + d
	return j
}
func Fn9871(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, d, q, E, c, b, g, r, s, t, u, v, w, F, G, x int32
	var y, H, e, f, z, I, h, A, J, K, i, j, L, k, B, N int32
	var O, l, n, P, o, C, Q, p int32
	D = m.G0
	d = D - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q&33554432 != 0 {
		goto c
	}
	if q&67108864 != 0 {
		goto d
	}
	E = m.G0
	c = E - 16
	m.G0 = c
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 1000 {
		goto e
	}
	g = 1
	r = 10000
	s = base.I32_div_u_s(b, r)
	t = b - s*r
	u = 65535
	v = 100
	w = base.I32_div_u_s(t&u, v)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(g)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32((t-w*v)&u<<(uint(g)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(G)
	e = g
	f = s
a:
	if b == 0 {
		goto f
	}
	if f == 0 {
		h = e
		goto g
	}
f:
	z = e + -1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+z))) = uint8(I)
	h = z
g:
	A = 1
	J = Fn9158(m, l1, A, A, 0, c+11+h, 5-h)
	a = m.M
	m.G0 = c + 16
	p = J
b:
	m.G0 = d + 16
	return p
d:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	l = 5
	n = O
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[152]))))
	*(*uint8)(unsafe.Add(a, uint32(d+12+l+-2))) = uint8(P)
	o = l + -1
	C = int32(uint32(n)>>4) & 4095
	if C != 0 {
		l = o
		n = C
		goto h
	}
	Q = Fn9158(m, l1, 1, 20107708, 2, d+12+o+-1, 5-o)
	a = m.M
	p = Q
	goto b
c:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	i = 5
	j = K
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+i+-2))) = uint8(L)
	k = i + -1
	B = int32(uint32(j)>>4) & 4095
	if B != 0 {
		i = k
		j = B
		goto i
	}
	N = Fn9158(m, l1, 1, 20107708, 2, d+8+k+-1, 5-k)
	a = m.M
	p = N
	goto b
e:
	if uint32(b) < 10 {
		e = 5
		f = b
		goto a
	}
	x = 100
	y = base.I32_div_u_s(b, x)
	H = int32(*(*uint16)(unsafe.Add(a, uint32((b-y*x)&65535<<1)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(H)
	e = 3
	f = y
	goto a
}
func Fn9875(m *base.Module, l0 int32) {
	a := m.M
	var j, c, k, d, l, e, f, n, g, o, p, h, q, r, s, x int32
	var y, t, u, z, A int32
	var B, i, C, v, w, b int64
	j = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if j == -1 {
	} else {
		c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		if c == 0 {
		} else {
			k = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if k == 0 {
			} else {
				d = *(*int32)(unsafe.Add(a, uint32(l0)))
				B = *(*int64)(unsafe.Add(a, uint32(d)))
				l = k
				e = d
				f = d + 8
				i = (B ^ -1) & -9187201950435737472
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
							C = *(*int64)(unsafe.Add(a, uint32(g)))
							v = -9187201950435737472
							w = C & v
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
						Fn12725(m, y)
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
				z = *(*int32)(unsafe.Add(a, uint32(l0)))
				Fn12725(m, z-u+-16)
				a = m.M
			}
		}
		if j == 0 {
		} else {
			A = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			Fn12725(m, A)
			a = m.M
		}
	}
	return
}
func Fn9890(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, g, w, Q, c, e, x, h, i, f, y, z, A, j, B int32
	var C, D, E, F, R, S, G, k, d, H, I, J, K, T, l, n int32
	var L, U, o, V, W, p, q, X, r, N, Y, Z, s, t, aa, u int32
	var O, ab, v int32
	P = m.G0
	b = P - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w&33554432 != 0 {
		goto b
	}
	if w&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	x = e >> 31
	h = e ^ x - x
	if uint32(h) < 1000 {
		k = 10
		d = h
		goto d
	}
	i = 10
	f = h
e:
	y = c + 6 + i
	z = -4
	A = 10000
	j = base.I32_div_u_s(f, A)
	B = f - j*A
	C = 65535
	D = 100
	E = base.I32_div_u_s(B&C, D)
	F = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(F)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((B-E*D)&C<<(uint(F)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(y+-2))) = uint16(S)
	G = i + z
	if 9999999 < uint32(f) {
		i = G
		f = j
		goto e
	}
	k = G
	d = j
d:
	if 9 < uint32(d) {
		goto f
	}
	l = d
	n = k
g:
	if e == 0 {
		goto h
	}
	if l == 0 {
		o = n
		goto i
	}
h:
	L = n + -1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+L))) = uint8(U)
	o = L
i:
	V = Fn9158(m, l1, int32(uint32(e^-1)>>31), 1, 0, c+6+o, 10-o)
	a = m.M
	m.G0 = c + 16
	v = V
a:
	m.G0 = b + 16
	return v
c:
	Z = *(*int32)(unsafe.Add(a, uint32(g)))
	s = 9
	t = Z
j:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(t&15)+uint32(_consts[152]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(aa)
	u = s + -1
	O = int32(uint32(t) >> 4)
	if O != 0 {
		s = u
		t = O
		goto j
	}
	ab = Fn9158(m, l1, 1, 20107708, 2, b+8+u+-1, 9-u)
	a = m.M
	v = ab
	goto a
b:
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	p = 9
	q = W
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+p+-2))) = uint8(X)
	r = p + -1
	N = int32(uint32(q) >> 4)
	if N != 0 {
		p = r
		q = N
		goto k
	}
	Y = Fn9158(m, l1, 1, 20107708, 2, b+8+r+-1, 9-r)
	a = m.M
	v = Y
	goto a
f:
	H = k + -2
	I = 65535
	J = 100
	K = base.I32_div_u_s(d&I, J)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((d-K*J)&I<<1)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+H))) = uint16(T)
	l = K
	n = H
	goto g
}
func Fn9891(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, g, v, Q, c, h, w, x, y, z, A, B, C, R, S int32
	var D, i, E, F, G, H, I, T, j, J, U, k, K, V, l, W int32
	var n, X, o, Y, p, Z, q int32
	var d, e, L, r, f, s, aa, t, N, ab, u, O int64
	P = m.G0
	b = P - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(d) < 1000 {
		i = 20
		f = d
		goto d
	}
	h = 20
	e = d
e:
	w = c + 12 + h
	x = -4
	L = 10000
	r = base.I64_div_u_s(e, L)
	y = base.I32_wrap_i64(e - r*L)
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(C)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(S)
	D = h + x
	if 9999999 < uint64(e) {
		h = D
		e = r
		goto e
	}
	i = D
	f = r
d:
	if uint64(f) <= 9 {
		j = i
		s = f
		goto f
	}
	E = i + -2
	F = base.I32_wrap_i64(f)
	G = 65535
	H = 100
	I = base.I32_div_u_s(F&G, H)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((F-I*H)&G<<1)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+E))) = uint16(T)
	j = E
	s = base.I64_extend_i32_u(I)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		k = j
		goto h
	}
g:
	J = j + -1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)<<1)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c+12+J))) = uint8(U)
	k = J
h:
	K = 1
	V = Fn9158(m, l1, K, K, 0, c+12+k, 20-k)
	a = m.M
	m.G0 = c + 32
	q = V
a:
	m.G0 = b + 16
	return q
c:
	ab = *(*int64)(unsafe.Add(a, uint32(g)))
	o = 17
	u = ab
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&15)+uint32(_consts[152]))))
	*(*uint8)(unsafe.Add(a, uint32(b+o+-2))) = uint8(Y)
	p = o + -1
	O = int64(uint64(u) >> 4)
	if O != 0 {
		o = p
		u = O
		goto i
	}
	Z = Fn9158(m, l1, 1, 20107708, 2, b+p+-1, 17-p)
	a = m.M
	q = Z
	goto a
b:
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	l = 17
	t = aa
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(b+l+-2))) = uint8(W)
	n = l + -1
	N = int64(uint64(t) >> 4)
	if N != 0 {
		l = n
		t = N
		goto j
	}
	X = Fn9158(m, l1, 1, 20107708, 2, b+n+-1, 17-n)
	a = m.M
	q = X
	goto a
}
func Fn9898(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19620850, 20)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 8
	p = Fn8674(m, b+e, 19596984, 7, l0+32, 4859)
	a = m.M
	q = Fn8674(m, p, 19594068, e, b+4, 4860)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9900(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, o, p, q, f, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 10
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19620384, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8674(m, b+8, 19620394, e, l0+12, 4711)
	a = m.M
	f = 4
	r = Fn8674(m, q, 19620404, f, b+f, 4712)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9905(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19620850, 20)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 8
	p = Fn8674(m, b+e, 19596984, 7, l0+32, 4859)
	a = m.M
	q = Fn8674(m, p, 19594068, e, b+4, 4860)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9918(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, f, b, n, g, o, p, q, e, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	k = 0
	l = m.G0
	f = 16
	b = l - f
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 8
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 19613960, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 4
	r = Fn8674(m, b+g, 19594684, e, l0+f, 4865)
	a = m.M
	s = Fn8674(m, r, 19591972, e, b+e, 4866)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19776083, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19631645, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9922(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var D, d, q, E, c, b, g, r, s, t, u, v, w, F, G, x int32
	var y, H, e, f, z, I, h, A, J, K, i, j, L, k, B, N int32
	var O, l, n, P, o, C, Q, p int32
	D = m.G0
	d = D - 16
	m.G0 = d
	q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if q&33554432 != 0 {
		goto c
	}
	if q&67108864 != 0 {
		goto d
	}
	E = m.G0
	c = E - 16
	m.G0 = c
	b = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	if uint32(b) < 1000 {
		goto e
	}
	g = 1
	r = 10000
	s = base.I32_div_u_s(b, r)
	t = b - s*r
	u = 65535
	v = 100
	w = base.I32_div_u_s(t&u, v)
	F = int32(*(*uint16)(unsafe.Add(a, uint32(w<<(uint(g)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(F)
	G = int32(*(*uint16)(unsafe.Add(a, uint32((t-w*v)&u<<(uint(g)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(G)
	e = g
	f = s
a:
	if b == 0 {
		goto f
	}
	if f == 0 {
		h = e
		goto g
	}
f:
	z = e + -1
	I = int32(*(*uint8)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c+11+z))) = uint8(I)
	h = z
g:
	A = 1
	J = Fn9158(m, l1, A, A, 0, c+11+h, 5-h)
	a = m.M
	m.G0 = c + 16
	p = J
b:
	m.G0 = d + 16
	return p
d:
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	l = 5
	n = O
h:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n&15)+uint32(_consts[152]))))
	*(*uint8)(unsafe.Add(a, uint32(d+12+l+-2))) = uint8(P)
	o = l + -1
	C = int32(uint32(n)>>4) & 4095
	if C != 0 {
		l = o
		n = C
		goto h
	}
	Q = Fn9158(m, l1, 1, 20107708, 2, d+12+o+-1, 5-o)
	a = m.M
	p = Q
	goto b
c:
	K = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	i = 5
	j = K
i:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(j&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(d+8+i+-2))) = uint8(L)
	k = i + -1
	B = int32(uint32(j)>>4) & 4095
	if B != 0 {
		i = k
		j = B
		goto i
	}
	N = Fn9158(m, l1, 1, 20107708, 2, d+8+k+-1, 5-k)
	a = m.M
	p = N
	goto b
e:
	if uint32(b) < 10 {
		e = 5
		f = b
		goto a
	}
	x = 100
	y = base.I32_div_u_s(b, x)
	H = int32(*(*uint16)(unsafe.Add(a, uint32((b-y*x)&65535<<1)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+14)) = uint16(H)
	e = 3
	f = y
	goto a
}
func Fn9944(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	e = 8
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19614186, 11)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8674(m, b+e, 19614197, 7, l0, 4706)
	a = m.M
	q = Fn8674(m, p, 19614204, e, b+4, 4841)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn9973(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, f, n, o, p, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 15
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19620463, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8674(m, b+8, 19620478, 11, l0, 4637)
	a = m.M
	r = Fn8674(m, q, 19620489, f, b+e, 4882)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn10075(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var n, b, o, p, q, r, s, t, h, c, i, g, u, d, e, f int32
	var v, j, k, l, w, x int32
	var y, z, A, B int64
	n = m.G0
	b = n - 16
	m.G0 = b
	if l1 == 0 {
		goto c
	}
	switch l2 + -5 {
	case 0:
		goto d
	case 1:
		goto e
	default:
	case 13:
		goto f
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b))) = l1
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(b)
	h = 8
	c = l0 + h
	i = 16779815
	g = b + h
	u = m.G0
	d = u - 16
	m.G0 = d
	if g&1 == 0 {
		goto g
	}
	e = Fn12721(m, 8)
	a = m.M
	if e == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = i
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = int32(uint32(g) >> 1)
	j = 19579128
	k = e
i:
	l = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(l)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(l)
	m.G0 = d + 16
	w = 1
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(w)
b:
	m.G0 = b + 16
	return
j:
	x = 512
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(x)
	goto b
f:
	y = *(*int64)(unsafe.Add(a, uint32(l1)))
	z = *(*int64)(unsafe.Add(a, uint32(l1+8)))
	A = int64(*(*uint16)(unsafe.Add(a, uint32(l1+16))))
	if y^8319100054835197299|(z^7164771209973754157)|(A^29541) == 0 {
		goto j
	}
	goto a
c:
	t = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(t)
	goto b
d:
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1+4))))
	if r^1702258030|(s^114) != 0 {
		goto a
	}
	goto c
e:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	p = int32(*(*uint16)(unsafe.Add(a, uint32(l1+4))))
	if o^1635216481|(p^29561) != 0 {
		goto a
	}
	q = 0
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(q)
	goto b
k:
	Fn8566(m, 4, 12)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	Fn8566(m, 4, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8586(m, d+4, i, g)
	a = m.M
	f = Fn12721(m, 12)
	a = m.M
	if f == 0 {
		goto k
	}
	v = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	B = *(*int64)(unsafe.Add(a, uint32(d)+4))
	*(*int64)(unsafe.Add(a, uint32(f))) = B
	j = 19579144
	k = f
	goto i
}
func Fn10300(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	a := m.M
	var r, b, j, k, s, l, n, t, o, f, c, u, v, w, x, y int32
	var e, p, z, q, g, h, d, i int32
	var A, B, C, D, E int64
	r = m.G0
	b = r - 48
	m.G0 = b
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+14)))
	if j == 2 {
		goto f
	}
	k = j
g:
	Fn9629(m, b+8, l3, k&1, l2)
	a = m.M
	s = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if s == -1 {
		goto h
	}
	A = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = A
	B = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = B
	C = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = C
	D = *(*int64)(unsafe.Add(a, uint32(b)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = D
	E = *(*int64)(unsafe.Add(a, uint32(b)+8))
	*(*int64)(unsafe.Add(a, uint32(l0))) = E
i:
	m.G0 = b + 48
	return
f:
	k = l1
	goto g
h:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	n = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+38)))
	switch t {
	default:
	case 1:
		goto j
	case 2:
		o = l
		goto c
	}
d:
	f = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if n != -2 {
		goto k
	}
	i = f
e:
	*(*int32)(unsafe.Add(a, uint32(l0))) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = i
	goto i
c:
	*(*uint8)(unsafe.Add(a, uint32(l4)+38)) = uint8(o)
	goto d
j:
	if l&255 != 0 {
		goto d
	}
	o = 0
	goto c
l:
	Fn8539(m, 19764444)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	c = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if -1 < c {
		goto m
	}
	u = 0
	v = *(*int32)(unsafe.Add(a, _consts[6]))
	Fn4115(m, v, 16908936)
	a = m.M
	d = u
a:
	if d == 0 {
		goto l
	}
	if n < 1 {
		i = d
		goto e
	}
	Fn12725(m, f)
	a = m.M
	i = d
	goto e
m:
	if f == 0 {
		goto n
	}
	if c == 1 {
		w = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
		d = w*24 + 20270004
		goto a
	}
n:
	if c == 0 {
		d = 20269984
		goto a
	}
	if !(uint32(c) < 2147483631) {
		x = 0
		y = *(*int32)(unsafe.Add(a, _consts[33]))
		Fn4115(m, y, 16930143)
		a = m.M
		d = x
		goto a
	}
	e = Fn2371(m, c+17)
	a = m.M
	if e == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(e+4))) = 20155376
	p = *(*int32)(unsafe.Add(a, _consts[155]))
	if 1073741823 < p {
		goto p
	}
	*(*int32)(unsafe.Add(a, _consts[155])) = p + 1
p:
	Fn2196(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(e+12))) = -1
	*(*int32)(unsafe.Add(a, uint32(e+8))) = c
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(e+c+16))) = uint8(z)
	g = e
q:
	if f == 0 {
		h = g
		goto b
	}
	if c == 0 {
		h = g
		goto b
	}
	base.MemoryCopy(m, g+16, f, c)
	d = g
	goto a
b:
	d = h
	goto a
o:
	q = Fn4136(m)
	a = m.M
	if q != 0 {
		g = q
		goto q
	}
	h = 0
	goto b
}
func Fn10384(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var j, x, b, y, e, k, z, A, o, B, C, D, p, E, F, G int32
	var H, f, q, r, I, l, h, J, K, L, s, N, O, P, i, c int32
	var Q, g, t, u, R, n, v, S, T, U, V, d, W int32
	var X, Y, Z, aa, w, ab int64
	_ = S
	j = 0
	x = m.G0
	b = x - 112
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 4294967296
	y = m.G0
	e = y - 16
	m.G0 = e
	k = *(*int32)(unsafe.Add(a, _consts[142]))
	if j < k {
		goto c
	}
	if k == -1 {
		goto d
	}
	z = Fn4711(m)
	a = m.M
	A = 0
	o = int32(*(*uint8)(unsafe.Add(a, _consts[156])))
	if z == A {
		goto e
	}
	if o&255 == 3 {
		goto f
	}
	B = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+14)) = uint8(B)
	Fn11400(m, e+14)
	a = m.M
f:
	C = Fn4709(m)
	a = m.M
	if C != 0 {
		goto g
	}
h:
	H = Fn11402(m)
	a = m.M
	f = H
a:
	m.G0 = e + 16
	q = Fn2151(m, l1)
	a = m.M
	if q != 0 {
		goto i
	}
	r = b + 72
	I = m.G0
	l = I - 16
	m.G0 = l
	h = Fn4124(m)
	a = m.M
	if h == 0 {
		goto j
	}
	J = *(*int32)(unsafe.Add(a, uint32(h)+4))
	K = *(*int32)(unsafe.Add(a, _consts[148]))
	if K == 2 {
		goto k
	}
	Fn8559(m, l+15)
	a = m.M
k:
	L = *(*int32)(unsafe.Add(a, _consts[149]))
	if J == L {
		goto l
	}
	Fn8560(m, r, h)
	a = m.M
m:
	m.G0 = l + 16
	X = *(*int64)(unsafe.Add(a, uint32(b)+96))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = aa
	s = 1
n:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = s
	N = Fn8794(m, l1, b+24, b+12, 19619176)
	a = m.M
	if f == 2 {
		goto o
	}
	O = 0
	P = m.G0
	i = P - 16
	m.G0 = i
	c = *(*int32)(unsafe.Add(a, _consts[104]))
	if c == O {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, _consts[2]))
	if c != Q {
		goto q
	}
	g = c + 100
	t = *(*int32)(unsafe.Add(a, uint32(g)))
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(g))) = u
	if u != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = t
	Fn4759(m, c)
	a = m.M
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = R + -1
	n = 0
	*(*int32)(unsafe.Add(a, _consts[2])) = n
	*(*int32)(unsafe.Add(a, _consts[14])) = n
	Fn4762(m, c, 1, n)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c+8)))
	if c != v+114856 {
		goto s
	}
	base.MemoryCopy(m, c, int32(17485152), int32(840))
	*(*int32)(unsafe.Add(a, uint32(v+3700))) = c
b:
	m.G0 = i + 16
o:
	T = 0
	U = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = U + -1
	if N == T {
		goto t
	}
	V = m.G0
	d = V - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(d))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b + 111
	w = 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(w)%64) | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(w)%64) | base.I64_extend_i32_u(d)
	Fn8589(m, 16780435, d+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	Fn8589(m, 19765372, 127, 19765436)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	if o&255 == 3 {
		goto h
	}
	F = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+15)) = uint8(F)
	Fn11401(m, e+15)
	a = m.M
	G = Fn11402(m)
	a = m.M
	f = G
	goto a
d:
	*(*int64)(unsafe.Add(a, uint32(e))) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(int32(19765348))
	Fn8589(m, 16780778, e, 19765356)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = k + 1
	p = 2
	E = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if E == D {
		f = p
		goto a
	}
	Fn8558(m)
	a = m.M
	f = p
	goto a
i:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = q
	s = j
	goto n
l:
	Fn8565(m, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	Fn8561(m, r)
	a = m.M
	goto m
q:
	*(*int32)(unsafe.Add(a, uint32(i))) = c
	Fn4737(m, 16916806, 16902545, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
p:
	Fn4733(m, 16916806, 16957049)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	if f != 1 {
		goto b
	}
	S = Fn4271(m)
	a = m.M
	goto b
s:
	Fn2360(m, c)
	a = m.M
	goto b
t:
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	ab = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0))) = ab
	m.G0 = b + 112
	return
}
func Fn10402(m *base.Module, l0 int32) {
	a := m.M
	var c, b, k, l, n, d, e, f, g, o, h, p, q, r, s, t int32
	var i, u, j, v, w, x, y int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	b = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if b == 0 {
	} else {
		k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		l = *(*int32)(unsafe.Add(a, uint32(l0)+8))
		if uint32(l) < uint32(c) {
			n = 0
		} else {
			n = c
		}
		d = l - n
		e = c - d
		if uint32(e) < uint32(b) {
			f = c
		} else {
			f = d + b
		}
		if f == d {
		} else {
			g = k + d<<2
			o = f - d
			for {
				h = *(*int32)(unsafe.Add(a, uint32(g)))
				p = *(*int32)(unsafe.Add(a, uint32(h)))
				if 1073741823 < p {
				} else {
					q = p + -1
					*(*int32)(unsafe.Add(a, uint32(h))) = q
					if q != 0 {
					} else {
						Fn2143(m, h)
						a = m.M
					}
				}
				r = o + -1
				if r != 0 {
					g = g + 4
					o = r
					continue
				}
				break
				break
			}
		}
		if uint32(b) <= uint32(e) {
		} else {
			s = b - e
			if uint32(b) < uint32(s) {
				t = 0
			} else {
				t = s
			}
			i = k
			u = t
			for {
				j = *(*int32)(unsafe.Add(a, uint32(i)))
				v = *(*int32)(unsafe.Add(a, uint32(j)))
				if 1073741823 < v {
				} else {
					w = v + -1
					*(*int32)(unsafe.Add(a, uint32(j))) = w
					if w != 0 {
					} else {
						Fn2143(m, j)
						a = m.M
					}
				}
				x = u + -1
				if x != 0 {
					i = i + 4
					u = x
					continue
				}
				break
				break
			}
		}
	}
	if c == 0 {
	} else {
		y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
		Fn12725(m, y)
		a = m.M
	}
	return
}
func Fn10432(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var s, b, l, t, u, g, e, f, v, d, h, n, o, w, p, q int32
	var i, j, x, y, z, A, B, k, C, D, E, F, c, G int32
	var r, H int64
	s = m.G0
	b = s - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 4294967296
	l = 16
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4646))<<32 | base.I64_extend_i32_u(l1+l)
	t = Fn8793(m, b+4, 19619176, 16780778, b+l)
	a = m.M
	if t != 0 {
		goto a
	}
	u = *(*int32)(unsafe.Add(a, uint32(b)+4))
	g = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if u != g {
		k = g
		goto b
	}
	e = b + 4
	f = 1
	v = m.G0
	d = v - 16
	m.G0 = d
	h = f + g
	if uint32(f) <= uint32(h) {
		goto c
	}
	n = 0
	Fn8629(m, n, n)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	G = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = G
	H = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = H
	m.G0 = b + 32
	return
a:
	F = m.G0
	c = F - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 55
	*(*int32)(unsafe.Add(a, uint32(c))) = 20090972
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19590532
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + 31
	r = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(r)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(r)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+16, 20091028)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	C = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D = 84
	*(*uint8)(unsafe.Add(a, uint32(C+k))) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = k + 1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4647))<<32 | base.I64_extend_i32_u(l1)
	E = Fn8793(m, b+4, 19619176, 16780778, b+16)
	a = m.M
	if E == 0 {
		goto d
	}
	goto a
e:
	B = *(*int32)(unsafe.Add(a, uint32(b)+12))
	k = B
	goto b
c:
	o = *(*int32)(unsafe.Add(a, uint32(e)))
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	p = 8
	q = o << 1
	if uint32(h) < uint32(q) {
		goto f
	}
	i = h
g:
	if uint32(i) < uint32(p) {
		goto h
	}
	j = i
i:
	Fn8631(m, d+4, o, w, j, f, f)
	a = m.M
	x = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if x != 1 {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	z = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8629(m, y, z)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	i = q
	goto g
h:
	j = p
	goto i
j:
	A = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = j
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = A
	m.G0 = d + 16
	goto e
}
func Fn10444(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var r, b, d, c, e, i, j, k, f, s, g, l, h, n, t, o int32
	var p, q int32
	var u, v, w, x int64
	r = m.G0
	b = r - 80
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	e = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(c) < uint32(i) {
		goto b
	}
	j = i
c:
	if uint32(j) <= uint32(d) {
		goto a
	}
	k = d
	f = d << 2
d:
	s = *(*int32)(unsafe.Add(a, uint32(e)+12))
	g = *(*int32)(unsafe.Add(a, uint32(s+f)))
	l = *(*int32)(unsafe.Add(a, uint32(g)))
	if 1073741823 < l {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = l + 1
e:
	h = k + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 0
	Fn10757(m, b, l2, b+40)
	a = m.M
	n = *(*int32)(unsafe.Add(a, uint32(b)))
	if n == -1 {
		goto f
	}
	t = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = t
	u = *(*int64)(unsafe.Add(a, uint32(b)+28))
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = u
	v = *(*int64)(unsafe.Add(a, uint32(b)+20))
	*(*int64)(unsafe.Add(a, uint32(l0)+20)) = v
	w = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+12)) = w
	x = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+4)) = x
	q = n
g:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	m.G0 = b + 80
	return
a:
	q = -1
	goto g
b:
	j = c
	goto c
f:
	o = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if uint32(c) < uint32(o) {
		goto h
	}
	p = o
i:
	if uint32(h) < uint32(p) {
		k = h
		f = f + 4
		goto d
	}
	goto a
h:
	p = c
	goto i
}
func Fn10454(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, E, F, G, s, c, H, I, t, l, i, n, o, u, v int32
	var w, p, x, J, y, q, r, j, K, L, z, d, N, O, A, k int32
	var h, e, B, P, f, C, Q, g int32
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if F == 3 {
		t = 20515504
		goto d
	}
	G = m.G0
	s = 16
	c = G - s
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19606176
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8568(m, b+8, 20515464, 4602, 19579719, 3, c+4)
	a = m.M
	m.G0 = c + s
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = I
d:
	l = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if l == i {
		e = l0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+172)))
	if n != 0 {
		goto f
	}
	o = l
g:
	if o != i {
		goto h
	}
	r = 1
c:
	if r != 0 {
		e = l0
		goto a
	}
	j = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[157])))
	if K == 3 {
		A = 20515504
		goto i
	}
	L = m.G0
	z = 16
	d = L - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19606176
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Fn8568(m, b+8, 20515464, 4602, 19579719, 3, d+4)
	a = m.M
	m.G0 = d + z
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = O
i:
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = h + 1
	if h == 1073741823 {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	if h != 0 {
		e = j
		goto a
	}
	Fn2143(m, k)
	a = m.M
	e = j
a:
	m.G0 = b + 48
	return e
j:
	C = 16
	Q = m.G0
	g = Q - C
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(g))) = 19579719
	Fn11407(m, b+C)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8589(m, 16964439, g+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = 16
	P = m.G0
	f = P - B
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(f))) = 19579719
	Fn11407(m, b+B)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8589(m, 16964439, f+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = q
	goto c
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if w < 1 {
		q = v
		goto b
	}
	p = n + 16
	x = w
k:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if J == i {
		goto l
	}
	y = x + -1
	if y == 0 {
		q = v
		goto b
	}
	p = p + 4
	x = y
	goto k
m:
	q = base.B2i32(i == 20218840)
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if u != 0 {
		o = u
		goto g
	}
	goto m
l:
	r = 1
	goto c
}
func Fn10455(m *base.Module, l0 int32) int32 {
	a := m.M
	var D, b, E, F, G, s, c, H, I, t, l, i, n, o, u, v int32
	var w, p, x, J, y, q, r, j, K, L, z, d, N, O, A, k int32
	var h, e, B, P, f, C, Q, g int32
	D = m.G0
	b = D - 48
	m.G0 = b
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	F = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if F == 3 {
		t = 20515920
		goto d
	}
	G = m.G0
	s = 16
	c = G - s
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 19607328
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	Fn8568(m, b+8, 20515880, 4600, 19579707, 12, c+4)
	a = m.M
	m.G0 = c + s
	H = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if H != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(b)+12))
	t = I
d:
	l = *(*int32)(unsafe.Add(a, uint32(E)+4))
	i = *(*int32)(unsafe.Add(a, uint32(t)))
	if l == i {
		e = l0
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l+172)))
	if n != 0 {
		goto f
	}
	o = l
g:
	if o != i {
		goto h
	}
	r = 1
c:
	if r != 0 {
		e = l0
		goto a
	}
	j = 0
	K = int32(*(*uint8)(unsafe.Add(a, _consts[158])))
	if K == 3 {
		A = 20515920
		goto i
	}
	L = m.G0
	z = 16
	d = L - z
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 19607328
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 19620828
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	Fn8568(m, b+8, 20515880, 4600, 19579707, 12, d+4)
	a = m.M
	m.G0 = d + z
	N = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if N != 0 {
		goto j
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	A = O
i:
	k = *(*int32)(unsafe.Add(a, uint32(A)))
	h = *(*int32)(unsafe.Add(a, uint32(k)))
	if 1073741823 < h {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = h + 1
	if h == 1073741823 {
		e = j
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = h
	if h != 0 {
		e = j
		goto a
	}
	Fn2143(m, k)
	a = m.M
	e = j
a:
	m.G0 = b + 48
	return e
j:
	C = 16
	Q = m.G0
	g = Q - C
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(g))) = 19579707
	Fn11407(m, b+C)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(g)
	Fn8589(m, 16964439, g+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = 16
	P = m.G0
	f = P - B
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 12
	*(*int32)(unsafe.Add(a, uint32(f))) = 19579707
	Fn11407(m, b+B)
	a = m.M
	Fn4154(m, 0)
	a = m.M
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = base.I64_extend_i32_u(int32(4606))<<32 | base.I64_extend_i32_u(f)
	Fn8589(m, 16964439, f+8, 19766844)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	r = q
	goto c
f:
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(n+8)))
	if w < 1 {
		q = v
		goto b
	}
	p = n + 16
	x = w
k:
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if J == i {
		goto l
	}
	y = x + -1
	if y == 0 {
		q = v
		goto b
	}
	p = p + 4
	x = y
	goto k
m:
	q = base.B2i32(i == 20218840)
	goto b
h:
	u = *(*int32)(unsafe.Add(a, uint32(o+128)))
	if u != 0 {
		o = u
		goto g
	}
	goto m
l:
	r = 1
	goto c
}
func Fn10559(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, c, A, d, B, f, j, k, b, s, t, C, D, g, E, h int32
	var i, l, u, e, v, F, n, o, p, q, w, r, x, y int32
	var G int64
	var H float64
	z = m.G0
	c = z - 96
	m.G0 = c
	A = *(*int32)(unsafe.Add(a, uint32(l1)))
	if A == -2 {
		goto f
	}
	Fn10600(m, l0, l1, l2)
	a = m.M
g:
	m.G0 = c + 96
	return
h:
	Fn11116(m, 72, 8)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	Fn8566(m, 1, d)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	if d != 0 {
		goto j
	}
	j = 1
b:
	k = Fn12722(m, 72)
	a = m.M
	if k == 0 {
		goto h
	}
	b = c + 80
	s = *(*int32)(unsafe.Add(a, uint32(l2)))
	if s < 0 {
		goto k
	}
	t = 3
l:
	switch t {
	default:
	case 1:
		goto m
	case 2:
		goto n
	case 3:
		goto o
	case 4:
		goto p
	case 5:
		goto q
	case 6:
		goto r
	case 7:
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483648
a:
	y = c + 8
	Fn10553(m, y, c+80)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = -2147483560
	base.MemoryCopy(m, k, y, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = k
	*(*int64)(unsafe.Add(a, uint32(l0))) = 4294967296
	goto g
j:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	f = Fn12722(m, d)
	a = m.M
	if f == 0 {
		goto i
	}
	if d == 0 {
		j = f
		goto b
	}
	base.MemoryCopy(m, f, B, d)
	j = f
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483642
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	goto a
c:
	base.Wasm_trap_unreachable()
	for {
	}
u:
	Fn8629(m, 1, e)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	Fn8629(m, 4, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	r = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	x = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = x + 1
	if x < 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483641
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = r
	goto a
r:
	q = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	w = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = w + 1
	if 0 <= w {
		goto t
	}
	goto c
q:
	u = -1
	e = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	F = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if F != u {
		goto w
	}
	o = v
	p = u
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = p
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483643
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483644
	H = *(*float64)(unsafe.Add(a, uint32(l2)+8))
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = H
	goto a
o:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+12)))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if g != 0 {
		goto x
	}
	l = 4
e:
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(D)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l
	*(*int32)(unsafe.Add(a, uint32(b))) = g
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483646
	G = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = G
	goto a
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = -2147483647
	C = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(b)+4)) = uint8(C)
	goto a
k:
	t = s ^ -2147483648
	goto l
x:
	E = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	h = g << 2
	i = Fn12721(m, h)
	a = m.M
	if i == 0 {
		goto v
	}
	if h == 0 {
		l = i
		goto e
	}
	base.MemoryCopy(m, i, E, h)
	l = i
	goto e
w:
	if e == 0 {
		o = 1
		p = 0
		goto d
	}
	n = Fn12721(m, e)
	a = m.M
	if n == 0 {
		goto u
	}
	if e == 0 {
		goto y
	}
	base.MemoryCopy(m, n, v, e)
y:
	o = n
	p = e
	goto d
}
func Fn10624(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, f, n, o, p, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 9
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19617871, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8674(m, b+8, 19617880, e, l0, 4888)
	a = m.M
	r = Fn8674(m, q, 19617884, f, b+e, 4903)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn10844(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, e, f, d, g int32
	var o, h, i, j, k, l int64
	n = m.G0
	c = n - 48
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
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		f = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		o = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
		d = 0
		h = *(*int64)(unsafe.Add(a, _consts[159]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		i = *(*int64)(unsafe.Add(a, _consts[160]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		j = *(*int64)(unsafe.Add(a, _consts[161]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
		k = *(*int64)(unsafe.Add(a, _consts[162]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
		l = *(*int64)(unsafe.Add(a, _consts[163]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
		*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(d)
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(d)
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = c + 48
		return
	}
}
func Fn10846(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, e, f, d, g int32
	var o, h, i, j, k, l int64
	n = m.G0
	c = n - 48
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
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		f = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		o = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
		d = 0
		h = *(*int64)(unsafe.Add(a, _consts[164]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		i = *(*int64)(unsafe.Add(a, _consts[165]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		j = *(*int64)(unsafe.Add(a, _consts[166]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
		k = *(*int64)(unsafe.Add(a, _consts[167]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
		l = *(*int64)(unsafe.Add(a, _consts[168]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
		*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(d)
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(d)
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = c + 48
		return
	}
}
func Fn10870(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var n, c, b, e, f, d, g int32
	var o, h, i, j, k, l int64
	n = m.G0
	c = n - 48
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
		e = *(*int32)(unsafe.Add(a, uint32(l1)))
		if 1073741823 < e {
		} else {
			*(*int32)(unsafe.Add(a, uint32(l1))) = e + 1
		}
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = l1
		f = -1
		*(*int32)(unsafe.Add(a, uint32(b))) = f
		o = *(*int64)(unsafe.Add(a, uint32(c)))
		*(*int64)(unsafe.Add(a, uint32(b)+8)) = o
		d = 0
		h = *(*int64)(unsafe.Add(a, _consts[169]))
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = h
		i = *(*int64)(unsafe.Add(a, _consts[170]))
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = i
		j = *(*int64)(unsafe.Add(a, _consts[171]))
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = j
		k = *(*int64)(unsafe.Add(a, _consts[172]))
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = k
		l = *(*int64)(unsafe.Add(a, _consts[173]))
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+40)) = l
		*(*int64)(unsafe.Add(a, uint32(c)+32)) = k
		*(*int64)(unsafe.Add(a, uint32(c)+24)) = j
		*(*int64)(unsafe.Add(a, uint32(c)+16)) = i
		*(*int64)(unsafe.Add(a, uint32(c)+8)) = h
		*(*int32)(unsafe.Add(a, uint32(b)+56)) = f
		*(*uint8)(unsafe.Add(a, uint32(l0+7))) = uint8(d)
		*(*uint16)(unsafe.Add(a, uint32(l0)+5)) = uint16(d)
		g = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b
		*(*uint8)(unsafe.Add(a, uint32(l0)+4)) = uint8(g)
		*(*int32)(unsafe.Add(a, uint32(l0))) = d
		m.G0 = c + 48
		return
	}
}
func Fn11011(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	a := m.M
	var b, t, n, u, o, j, v, w, aN, aO, aP, x, y, z, A, aQ int32
	var ai, f, B, C, D, E, aj, ak, al, am, an, ao, p, q, k, F int32
	var G, aR, aS, aT, H, I, J, K, aU, ap, g, L, N, O, P, aq int32
	var ar, as, at, au, av, r, s, l, Q, R, aV, aW, aX, S, T, U int32
	var V, aY, aw, h, W, X, Y, Z, ax, ay, az, aA, aB, aC, aa, ab int32
	var ac, ad, aZ, aD, i, ae, af, ag, ah, aE, aF, aG, aH, aI, aJ, a0 int32
	var c, a1, d, a2, e int32
	var aK, aL, aM int64
	if uint32(l3) < 8 {
		aa = l0
		ab = l1
		ac = l2
		goto a
	}
	b = int32(uint32(l3) >> 3)
	t = b << 4
	n = l0 + t
	u = b * 28
	o = l0 + u
	if uint32(b) < 8 {
		x = l0
		y = n
		z = o
		goto b
	}
	j = int32(uint32(b) >> 3)
	v = j << 4
	w = j * 28
	aN = Fn11011(m, l0, l0+v, l0+w, j, l4)
	a = m.M
	aO = Fn11011(m, n, n+v, n+w, j, l4)
	a = m.M
	aP = Fn11011(m, o, o+v, o+w, j, l4)
	a = m.M
	x = aN
	y = aO
	z = aP
b:
	A = *(*int32)(unsafe.Add(a, uint32(x)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l4)))
	ai = *(*int32)(unsafe.Add(a, uint32(aQ)))
	f = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if uint32(f) <= uint32(A) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(y)))
	if uint32(f) <= uint32(B) {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(f) <= uint32(C) {
		goto e
	}
	D = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	E = 12
	aj = *(*int32)(unsafe.Add(a, uint32(D+B*E)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(D+A*E)+8))
	al = base.B2i32(uint32(aj) < uint32(ak))
	am = *(*int32)(unsafe.Add(a, uint32(D+C*E)+8))
	if al^base.B2i32(uint32(am) < uint32(aj)) != 0 {
		goto f
	}
	an = y
g:
	if al^base.B2i32(uint32(am) < uint32(ak)) != 0 {
		goto h
	}
	ao = an
i:
	p = l1 + t
	q = l1 + u
	if uint32(b) < 8 {
		H = l1
		I = p
		J = q
		goto j
	}
	k = int32(uint32(b) >> 3)
	F = k << 4
	G = k * 28
	aR = Fn11011(m, l1, l1+F, l1+G, k, l4)
	a = m.M
	aS = Fn11011(m, p, p+F, p+G, k, l4)
	a = m.M
	aT = Fn11011(m, q, q+F, q+G, k, l4)
	a = m.M
	H = aR
	I = aS
	J = aT
j:
	K = *(*int32)(unsafe.Add(a, uint32(H)))
	aU = *(*int32)(unsafe.Add(a, uint32(l4)))
	ap = *(*int32)(unsafe.Add(a, uint32(aU)))
	g = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if uint32(g) <= uint32(K) {
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(I)))
	if uint32(g) <= uint32(L) {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(g) <= uint32(N) {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	P = 12
	aq = *(*int32)(unsafe.Add(a, uint32(O+L*P)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(O+K*P)+8))
	as = base.B2i32(uint32(aq) < uint32(ar))
	at = *(*int32)(unsafe.Add(a, uint32(O+N*P)+8))
	if as^base.B2i32(uint32(at) < uint32(aq)) != 0 {
		goto n
	}
	au = I
o:
	if as^base.B2i32(uint32(at) < uint32(ar)) != 0 {
		goto p
	}
	av = au
q:
	r = l2 + t
	s = l2 + u
	if uint32(b) < 8 {
		S = l2
		T = r
		U = s
		goto r
	}
	l = int32(uint32(b) >> 3)
	Q = l << 4
	R = l * 28
	aV = Fn11011(m, l2, l2+Q, l2+R, l, l4)
	a = m.M
	aW = Fn11011(m, r, r+Q, r+R, l, l4)
	a = m.M
	aX = Fn11011(m, s, s+Q, s+R, l, l4)
	a = m.M
	S = aV
	T = aW
	U = aX
r:
	V = *(*int32)(unsafe.Add(a, uint32(S)))
	aY = *(*int32)(unsafe.Add(a, uint32(l4)))
	aw = *(*int32)(unsafe.Add(a, uint32(aY)))
	h = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if uint32(h) <= uint32(V) {
		goto s
	}
	W = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(h) <= uint32(W) {
		goto t
	}
	X = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(h) <= uint32(X) {
		goto u
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	Z = 12
	ax = *(*int32)(unsafe.Add(a, uint32(Y+W*Z)+8))
	ay = *(*int32)(unsafe.Add(a, uint32(Y+V*Z)+8))
	az = base.B2i32(uint32(ax) < uint32(ay))
	aA = *(*int32)(unsafe.Add(a, uint32(Y+X*Z)+8))
	if az^base.B2i32(uint32(aA) < uint32(ax)) != 0 {
		goto v
	}
	aB = T
w:
	if az^base.B2i32(uint32(aA) < uint32(ay)) != 0 {
		goto x
	}
	aC = aB
y:
	aa = ao
	ab = av
	ac = aC
a:
	ad = *(*int32)(unsafe.Add(a, uint32(aa)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l4)))
	aD = *(*int32)(unsafe.Add(a, uint32(aZ)))
	i = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if uint32(i) <= uint32(ad) {
		goto z
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(i) <= uint32(ae) {
		goto A
	}
	af = *(*int32)(unsafe.Add(a, uint32(ac)))
	if uint32(i) <= uint32(af) {
		goto B
	}
	ag = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	ah = 12
	aE = *(*int32)(unsafe.Add(a, uint32(ag+ae*ah)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(ag+ad*ah)+8))
	aG = base.B2i32(uint32(aE) < uint32(aF))
	aH = *(*int32)(unsafe.Add(a, uint32(ag+af*ah)+8))
	if aG^base.B2i32(uint32(aH) < uint32(aE)) != 0 {
		goto C
	}
	aI = ab
D:
	if aG^base.B2i32(uint32(aH) < uint32(aF)) != 0 {
		goto E
	}
	aJ = aI
F:
	return aJ
e:
	Fn8606(m, C, f, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	Fn8606(m, B, f, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8606(m, A, f, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	an = z
	goto g
h:
	ao = x
	goto i
m:
	Fn8606(m, N, g, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
l:
	Fn8606(m, L, g, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	Fn8606(m, K, g, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	au = J
	goto o
p:
	av = H
	goto q
u:
	Fn8606(m, X, h, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
t:
	Fn8606(m, W, h, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
s:
	Fn8606(m, V, h, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aB = U
	goto w
x:
	aC = S
	goto y
B:
	a2 = m.G0
	e = a2 - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = af
	aM = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aM | base.I64_extend_i32_u(e+8)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aM | base.I64_extend_i32_u(e+12)
	Fn8589(m, 16778292, e+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
A:
	a1 = m.G0
	d = a1 - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ae
	aL = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aL | base.I64_extend_i32_u(d+8)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aL | base.I64_extend_i32_u(d+12)
	Fn8589(m, 16778292, d+16, 19621892)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
z:
	a0 = m.G0
	c = a0 - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ad
	aK = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aK | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aK | base.I64_extend_i32_u(c+12)
	Fn8589(m, 16778292, c+16, 19621876)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aI = ac
	goto D
E:
	aJ = aa
	goto F
}
func Fn11041(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ak, c, al, am, an, H, u, g, f, I, ao, p, ap, q, aq, r int32
	var v, j, w, J, x, K, L, N, O, P, Q, R, S, T, y, k int32
	var z, U, V, A, W, l, B, X, Y, Z, aa, ab, ac, C, i, D int32
	var n, E, ad, F, d, e, ar, as, o, at, au, ae, G, af, ag, s int32
	var av, b, aw, h int32
	var t, ah, ai, aj int64
	ak = m.G0
	c = ak - 32
	m.G0 = c
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+256)))
	*(*uint8)(unsafe.Add(a, uint32(c)+17)) = uint8(al)
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+257)))
	*(*uint8)(unsafe.Add(a, uint32(c)+18)) = uint8(am)
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+258)))
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(an)
	if uint32(l5) < uint32(l4) {
		goto c
	}
	if uint32(l3) < uint32(l5) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 19
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 18
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 17
	H = c + 8
	u = c + 20
	g = l2 + l4
	f = l2 + l5
	I = 0
	if uint32(g) < uint32(f) {
		goto f
	}
	d = g
	e = I
a:
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(H))) = e
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar&1 == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+12))
	o = as - g + l4
	if uint32(l3) <= uint32(o) {
		goto h
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l2+o))))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l1+at))))
	ae = o - au
	if uint32(o) < uint32(ae) {
		goto i
	}
	G = ae
j:
	if uint32(G) < uint32(l4) {
		goto k
	}
	af = G
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = af
	ag = 2
m:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ag
	m.G0 = c + 32
	return
h:
	aw = m.G0
	h = aw - 32
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = o
	aj = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = aj | base.I64_extend_i32_u(h+8)
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = aj | base.I64_extend_i32_u(h+12)
	Fn8589(m, 16778292, h+16, 19622068)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	s = 19624996
	av = m.G0
	b = av - 32
	m.G0 = b
	if uint32(l3) < uint32(l4) {
		goto n
	}
	if uint32(l3) < uint32(l5) {
		goto o
	}
	t = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(l4) <= uint32(l5) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l5
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ao = *(*int32)(unsafe.Add(a, uint32(u)+8))
	p = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	ap = *(*int32)(unsafe.Add(a, uint32(u)+4))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	aq = *(*int32)(unsafe.Add(a, uint32(u)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if 3 < uint32(f-g) {
		goto q
	}
	v = 1
	j = g
r:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if p == w {
		d = j
		e = v
		goto a
	}
	if r == w {
		d = j
		e = v
		goto a
	}
	if q == w {
		d = j
		e = v
		goto a
	}
	J = j + 1
	if J != f {
		j = J
		goto r
	}
	F = f + -1
d:
	d = F
	e = 0
	goto a
q:
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	K = r * 16843009
	L = x ^ K
	N = -2139062144
	if (16843008-L|L)&N != N {
		goto e
	}
	O = q * 16843009
	P = x ^ O
	Q = -2139062144
	if (16843008-P|P)&Q != Q {
		goto e
	}
	R = p * 16843009
	S = x ^ R
	T = -2139062144
	if (16843008-S|S)&T == T {
		goto s
	}
e:
	y = 1
	k = g
t:
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if p == z {
		d = k
		e = y
		goto a
	}
	if r == z {
		d = k
		e = y
		goto a
	}
	if q == z {
		d = k
		e = y
		goto a
	}
	U = k + 1
	if U != f {
		k = U
		goto t
	}
	F = f + -1
	goto d
s:
	V = -4
	A = g&V + 4
	W = f + V
	if uint32(W) < uint32(A) {
		i = A
		goto b
	}
	l = A
u:
	B = *(*int32)(unsafe.Add(a, uint32(l)))
	X = B ^ K
	Y = -2139062144
	if (16843008-X|X)&Y != Y {
		i = l
		goto b
	}
	Z = B ^ O
	aa = -2139062144
	if (16843008-Z|Z)&aa != aa {
		i = l
		goto b
	}
	ab = B ^ R
	ac = -2139062144
	if (16843008-ab|ab)&ac != ac {
		i = l
		goto b
	}
	C = l + 4
	if uint32(C) <= uint32(W) {
		l = C
		goto u
	}
	i = C
b:
	if !(uint32(i) < uint32(f)) {
		d = i
		e = I
		goto a
	}
	D = 1
	n = i
v:
	E = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if p == E {
		d = n
		e = D
		goto a
	}
	if r == E {
		d = n
		e = D
		goto a
	}
	if q == E {
		d = n
		e = D
		goto a
	}
	ad = n + 1
	if ad != f {
		n = ad
		goto v
	}
	F = f + -1
	goto d
g:
	ag = 0
	goto m
i:
	G = 0
	goto j
k:
	af = l4
	goto l
p:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = t | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = t | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ai = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ai | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ai | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	ah = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ah | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ah | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, s)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11046(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19624813, 12)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8674(m, b+8, 19624825, 5, l0, 4868)
	a = m.M
	q = Fn8674(m, p, 19776890, 6, b+4, 4923)
	a = m.M
	f = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	h = f | g
	if f != e {
		d = h
	} else {
		if g&1 != 0 {
			d = h
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11049(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19624886, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 5
	q = Fn8674(m, b+8, 19624825, f, l0, 4868)
	a = m.M
	r = Fn8674(m, q, 19624849, f, b+4, 4869)
	a = m.M
	g = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	i = g | h
	if g != e {
		d = i
	} else {
		if h&1 != 0 {
			d = i
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11094(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, f, n, o, p, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 9
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 20103626, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8674(m, b+8, 20103635, 11, l0, 4637)
	a = m.M
	r = Fn8674(m, q, 20103646, f, b+e, 4674)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11130(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, t, u, d, g, l, n, v, o, h, p, i, w int32
	var x, y, z, A, c, j, q, B, r, s, C, D, E int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(t-f) {
		goto c
	}
	u = m.G0
	d = u - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	l = 0
	Fn8629(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = A + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	q = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	B = q | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n << 1
	if uint32(g) < uint32(o) {
		goto j
	}
	h = g
k:
	p = 8
	if uint32(p) < uint32(h) {
		goto l
	}
	i = p
m:
	Fn11118(m, d+4, n, v, i)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 1 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8629(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = o
	goto k
l:
	i = h
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	r = int32(uint32(b) >> 12)
	s = q&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
		C = r | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(s)
	D = r&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(D)
	E = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	goto a
}
func Fn11143(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var O, b, g, v, P, c, e, h, f, w, x, y, i, z, A, B int32
	var C, D, Q, R, E, j, d, F, G, H, I, S, k, l, J, T int32
	var n, K, U, V, o, p, W, q, L, X, Y, r, s, Z, t, N int32
	var aa, u int32
	O = m.G0
	b = O - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	P = m.G0
	c = P - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(e) < 1000 {
		j = 10
		d = e
		goto d
	}
	h = 10
	f = e
e:
	w = c + 6 + h
	x = -4
	y = 10000
	i = base.I32_div_u_s(f, y)
	z = f - i*y
	A = 65535
	B = 100
	C = base.I32_div_u_s(z&A, B)
	D = 1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(C<<(uint(D)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(Q)
	R = int32(*(*uint16)(unsafe.Add(a, uint32((z-C*B)&A<<(uint(D)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(R)
	E = h + x
	if 9999999 < uint32(f) {
		h = E
		f = i
		goto e
	}
	j = E
	d = i
d:
	if 9 < uint32(d) {
		goto f
	}
	k = d
	l = j
g:
	if e == 0 {
		goto h
	}
	if k == 0 {
		n = l
		goto i
	}
h:
	J = l + -1
	T = int32(*(*uint8)(unsafe.Add(a, uint32(k<<1)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+J))) = uint8(T)
	n = J
i:
	K = 1
	U = Fn9158(m, l1, K, K, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = U
a:
	m.G0 = b + 16
	return u
c:
	Y = *(*int32)(unsafe.Add(a, uint32(g)))
	r = 9
	s = Y
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(s&15)+uint32(_consts[152]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+r+-2))) = uint8(Z)
	t = r + -1
	N = int32(uint32(s) >> 4)
	if N != 0 {
		r = t
		s = N
		goto j
	}
	aa = Fn9158(m, l1, 1, 20107708, 2, b+8+t+-1, 9-t)
	a = m.M
	u = aa
	goto a
b:
	V = *(*int32)(unsafe.Add(a, uint32(g)))
	o = 9
	p = V
k:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(W)
	q = o + -1
	L = int32(uint32(p) >> 4)
	if L != 0 {
		o = q
		p = L
		goto k
	}
	X = Fn9158(m, l1, 1, 20107708, 2, b+8+q+-1, 9-q)
	a = m.M
	u = X
	goto a
f:
	F = j + -2
	G = 65535
	H = 100
	I = base.I32_div_u_s(d&G, H)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((d-I*H)&G<<1)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+F))) = uint16(S)
	k = I
	l = F
	goto g
}
func Fn11148(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, g, v, Q, c, h, w, x, y, z, A, B, C, R, S int32
	var D, i, E, F, G, H, I, T, j, J, U, k, K, V, l, W int32
	var n, X, o, Y, p, Z, q int32
	var d, e, L, r, f, s, aa, t, N, ab, u, O int64
	P = m.G0
	b = P - 16
	m.G0 = b
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(g)))
	if uint64(d) < 1000 {
		i = 20
		f = d
		goto d
	}
	h = 20
	e = d
e:
	w = c + 12 + h
	x = -4
	L = 10000
	r = base.I64_div_u_s(e, L)
	y = base.I32_wrap_i64(e - r*L)
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(C)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(S)
	D = h + x
	if 9999999 < uint64(e) {
		h = D
		e = r
		goto e
	}
	i = D
	f = r
d:
	if uint64(f) <= 9 {
		j = i
		s = f
		goto f
	}
	E = i + -2
	F = base.I32_wrap_i64(f)
	G = 65535
	H = 100
	I = base.I32_div_u_s(F&G, H)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((F-I*H)&G<<1)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+E))) = uint16(T)
	j = E
	s = base.I64_extend_i32_u(I)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		k = j
		goto h
	}
g:
	J = j + -1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)<<1)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c+12+J))) = uint8(U)
	k = J
h:
	K = 1
	V = Fn9158(m, l1, K, K, 0, c+12+k, 20-k)
	a = m.M
	m.G0 = c + 32
	q = V
a:
	m.G0 = b + 16
	return q
c:
	ab = *(*int64)(unsafe.Add(a, uint32(g)))
	o = 17
	u = ab
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&15)+uint32(_consts[152]))))
	*(*uint8)(unsafe.Add(a, uint32(b+o+-2))) = uint8(Y)
	p = o + -1
	O = int64(uint64(u) >> 4)
	if O != 0 {
		o = p
		u = O
		goto i
	}
	Z = Fn9158(m, l1, 1, 20107708, 2, b+p+-1, 17-p)
	a = m.M
	q = Z
	goto a
b:
	aa = *(*int64)(unsafe.Add(a, uint32(g)))
	l = 17
	t = aa
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(b+l+-2))) = uint8(W)
	n = l + -1
	N = int64(uint64(t) >> 4)
	if N != 0 {
		l = n
		t = N
		goto j
	}
	X = Fn9158(m, l1, 1, 20107708, 2, b+n+-1, 17-n)
	a = m.M
	q = X
	goto a
}
func Fn11186(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var c, l, b, e, h, n, i, j, o, p, q, d, f, g, r, k int32
	var s int32
	c = l1
	l = m.G0
	b = l - 16
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 0
	if uint32(c) < 128 {
		*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(c)
		d = 1
	} else {
		e = c&63 | -128
		h = int32(uint32(c) >> 6)
		if 2048 <= uint32(c) {
			i = int32(uint32(c) >> 12)
			j = h&63 | -128
			if 65535 < uint32(c) {
				*(*uint8)(unsafe.Add(a, uint32(b)+15)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(j)
				p = i&63 | -128
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(p)
				q = int32(uint32(c)>>18) | -16
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
				d = 4
			} else {
				*(*uint8)(unsafe.Add(a, uint32(b)+14)) = uint8(e)
				*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
				o = i | 224
				*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
				d = 3
			}
		} else {
			*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(e)
			n = h | 192
			*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(n)
			d = 2
		}
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	g = f + d
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = base.B2i32(uint32(g) < uint32(f)) | base.B2i32(uint32(r) < uint32(g))
	if k != 0 {
	} else {
		if d == 0 {
		} else {
			s = *(*int32)(unsafe.Add(a, uint32(l0)))
			base.MemoryCopy(m, s+f, b+12, d)
		}
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	}
	return k
}
func Fn11244(m *base.Module, l0 int32, l1 int32, l2 int32) {
	a := m.M
	var z, A, c, k, e, B, g, C, D, E, F, G, f, h, l, H int32
	var n, o, p, q, r, s, I, i, j, t, u, v, J, w, d, K int32
	var b, L, N, O, P, Q, R, x, S, y int32
	var T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af int64
	_ = H
	z = 0
	A = m.G0
	c = A - 64
	m.G0 = c
	k = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = z
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4763(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	T = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	B = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	g = l1 + 4
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	if C != 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g
	if e != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 64
	return
e:
	w = 24
	d = c + w
	K = m.G0
	b = K - 80
	m.G0 = b
	L = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = L
	U = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = U
	V = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = V
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = l1 + 4
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + w
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn8591(m, l1, b+68, 19760200)
	a = m.M
	W = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Z
	aa = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = aa
	N = *(*int32)(unsafe.Add(a, uint32(b)))
	if N == 0 {
		goto c
	}
	O = *(*int32)(unsafe.Add(a, uint32(b)+12))
	P = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4272(m, P)
	a = m.M
	Q = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = O
	R = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if R == Q {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 80
	ab = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if ab != 1 {
		goto g
	}
	ac = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ae
	af = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	D = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = k
	E = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if E == D {
		goto a
	}
	F = 0
	G = m.G0
	f = G - 16
	m.G0 = f
	h = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if h == 1 {
		goto i
	}
	l = h
j:
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(l)
	if h != 1 {
		goto b
	}
	H = 0
	n = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	o = 1
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(n)
	if n == o {
		goto k
	}
	p = 0
	q = *(*int32)(unsafe.Add(a, _consts[145]))
	if q == p {
		goto l
	}
	r = 0
	s = *(*int32)(unsafe.Add(a, _consts[146]))
	I = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, _consts[147])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[145])) = r
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(r)
	i = p
m:
	j = *(*int32)(unsafe.Add(a, uint32(s+i)))
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	if 1073741823 < t {
		goto d
	}
	u = t + -1
	*(*int32)(unsafe.Add(a, uint32(j))) = u
	if u != 0 {
		goto d
	}
	Fn2143(m, j)
	a = m.M
d:
	v = i + 4
	if q<<2 != v {
		i = v
		goto m
	}
	if I == 0 {
		goto b
	}
	Fn12724(m, s)
	a = m.M
b:
	m.G0 = f + 16
	goto a
f:
	Fn4780(m, e)
	a = m.M
	goto h
i:
	l = F
	goto j
l:
	J = 0
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(J)
	goto b
k:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	x = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = x
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S != 0 {
		goto n
	}
	y = x
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = y
	goto a
n:
	y = g
	goto o
}
func Fn11360(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, e, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19777971, 6)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8674(m, b+8, 19762600, e, l0, 4946)
	a = m.M
	q = Fn8674(m, p, 19776356, 9, b+e, 4710)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11417(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, v, Q, c, g, w, x, y, z, A, B, C, R, S, D int32
	var h, E, F, G, H, I, T, i, J, U, j, K, V, k, W, l int32
	var X, n, Y, o, Z, p int32
	var q, d, e, L, r, f, s, t, N, u, O int64
	P = m.G0
	b = P - 32
	m.G0 = b
	q = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = q
	v = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if v&33554432 != 0 {
		goto b
	}
	if v&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 32
	m.G0 = c
	d = *(*int64)(unsafe.Add(a, uint32(b+8)))
	if uint64(d) < 1000 {
		h = 20
		f = d
		goto d
	}
	g = 20
	e = d
e:
	w = c + 12 + g
	x = -4
	L = 10000
	r = base.I64_div_u_s(e, L)
	y = base.I32_wrap_i64(e - r*L)
	z = 65535
	A = 100
	B = base.I32_div_u_s(y&z, A)
	C = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(B<<(uint(C)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(w+x))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((y-B*A)&z<<(uint(C)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(w+-2))) = uint16(S)
	D = g + x
	if 9999999 < uint64(e) {
		g = D
		e = r
		goto e
	}
	h = D
	f = r
d:
	if uint64(f) <= 9 {
		i = h
		s = f
		goto f
	}
	E = h + -2
	F = base.I32_wrap_i64(f)
	G = 65535
	H = 100
	I = base.I32_div_u_s(F&G, H)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((F-I*H)&G<<1)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c+12+E))) = uint16(T)
	i = E
	s = base.I64_extend_i32_u(I)
f:
	if d == 0 {
		goto g
	}
	if s == 0 {
		j = i
		goto h
	}
g:
	J = i + -1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)<<1)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c+12+J))) = uint8(U)
	j = J
h:
	K = 1
	V = Fn9158(m, l1, K, K, 0, c+12+j, 20-j)
	a = m.M
	m.G0 = c + 32
	p = V
a:
	m.G0 = b + 32
	return p
c:
	n = 17
	u = q
i:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(u)&15)+uint32(_consts[152]))))
	*(*uint8)(unsafe.Add(a, uint32(b+16+n+-2))) = uint8(Y)
	o = n + -1
	O = int64(uint64(u) >> 4)
	if O != 0 {
		n = o
		u = O
		goto i
	}
	Z = Fn9158(m, l1, 1, 20107708, 2, b+16+o+-1, 17-o)
	a = m.M
	p = Z
	goto a
b:
	k = 17
	t = q
j:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(t)&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(b+16+k+-2))) = uint8(W)
	l = k + -1
	N = int64(uint64(t) >> 4)
	if N != 0 {
		k = l
		t = N
		goto j
	}
	X = Fn9158(m, l1, 1, 20107708, 2, b+16+l+-1, 17-l)
	a = m.M
	p = X
	goto a
}
func Fn11456(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, c, j, e, A, B, C, D, E, F, f, g, k, G, l int32
	var n, o, p, q, r, H, h, i, s, t, u, I, v, d, J, b int32
	var K, L, N, O, P, Q, w, R, x int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	_ = G
	y = 0
	z = m.G0
	c = z - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = y
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4763(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int32)(unsafe.Add(a, _consts[174]))
	if B != 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20540848
	if e != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 64
	return
e:
	v = 24
	d = c + v
	J = m.G0
	b = J - 80
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 20540848
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn8591(m, 20540844, b+68, 19764296)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = Z
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4272(m, O)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = N
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if Q == P {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 80
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aa != 1 {
		goto g
	}
	ab = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = j
	D = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if D == C {
		goto a
	}
	E = 0
	F = m.G0
	f = F - 16
	m.G0 = f
	g = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if g == 1 {
		goto i
	}
	k = g
j:
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(k)
	if g != 1 {
		goto b
	}
	G = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(l)
	if l == n {
		goto k
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[145]))
	if p == o {
		goto l
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[146]))
	H = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, _consts[147])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[145])) = q
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(q)
	h = o
m:
	i = *(*int32)(unsafe.Add(a, uint32(r+h)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		goto d
	}
	Fn2143(m, i)
	a = m.M
d:
	u = h + 4
	if p<<2 != u {
		h = u
		goto m
	}
	if H == 0 {
		goto b
	}
	Fn12724(m, r)
	a = m.M
b:
	m.G0 = f + 16
	goto a
f:
	Fn4780(m, e)
	a = m.M
	goto h
i:
	k = E
	goto j
l:
	I = 0
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(I)
	goto b
k:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	R = *(*int32)(unsafe.Add(a, _consts[175]))
	if R != 0 {
		goto n
	}
	x = w
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto a
n:
	x = 20540848
	goto o
}
func Fn11458(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var y, z, c, j, e, A, B, C, D, E, F, f, g, k, G, l int32
	var n, o, p, q, r, H, h, i, s, t, u, I, v, d, J, b int32
	var K, L, N, O, P, Q, w, R, x int32
	var S, T, U, V, W, X, Y, Z, aa, ab, ac, ad, ae int64
	_ = G
	y = 0
	z = m.G0
	c = z - 64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, _consts[142]))
	*(*int32)(unsafe.Add(a, _consts[142])) = y
	e = *(*int32)(unsafe.Add(a, _consts[2]))
	Fn4763(m, e)
	a = m.M
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	S = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = S
	A = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	B = *(*int32)(unsafe.Add(a, _consts[176]))
	if B != 2 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 20505612
	if e != 0 {
		goto f
	}
	Fn4733(m, 16957195, 17038996)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 64
	return
e:
	v = 24
	d = c + v
	J = m.G0
	b = J - 80
	m.G0 = b
	K = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	T = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = T
	U = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(b))) = U
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 20505612
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = b + v
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = b + 64
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = b
	Fn8591(m, 20505608, b+68, 19764316)
	a = m.M
	V = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = V
	W = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = W
	X = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = X
	Y = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = Y
	Z = *(*int64)(unsafe.Add(a, uint32(b)+24))
	*(*int64)(unsafe.Add(a, uint32(d))) = Z
	L = *(*int32)(unsafe.Add(a, uint32(b)))
	if L == 0 {
		goto c
	}
	N = *(*int32)(unsafe.Add(a, uint32(b)+12))
	O = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fn4272(m, O)
	a = m.M
	P = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = N
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if Q == P {
		goto c
	}
	Fn8558(m)
	a = m.M
c:
	m.G0 = b + 80
	aa = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if aa != 1 {
		goto g
	}
	ab = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = ab
	ac = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = ac
	ad = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = ad
	ae = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
h:
	C = 0
	*(*int32)(unsafe.Add(a, _consts[142])) = j
	D = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if D == C {
		goto a
	}
	E = 0
	F = m.G0
	f = F - 16
	m.G0 = f
	g = int32(*(*uint8)(unsafe.Add(a, _consts[143])))
	if g == 1 {
		goto i
	}
	k = g
j:
	*(*uint8)(unsafe.Add(a, _consts[143])) = uint8(k)
	if g != 1 {
		goto b
	}
	G = 0
	l = int32(*(*uint8)(unsafe.Add(a, _consts[144])))
	n = 1
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(n)
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(l)
	if l == n {
		goto k
	}
	o = 0
	p = *(*int32)(unsafe.Add(a, _consts[145]))
	if p == o {
		goto l
	}
	q = 0
	r = *(*int32)(unsafe.Add(a, _consts[146]))
	H = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int64)(unsafe.Add(a, _consts[147])) = 17179869184
	*(*int32)(unsafe.Add(a, _consts[145])) = q
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(q)
	h = o
m:
	i = *(*int32)(unsafe.Add(a, uint32(r+h)))
	s = *(*int32)(unsafe.Add(a, uint32(i)))
	if 1073741823 < s {
		goto d
	}
	t = s + -1
	*(*int32)(unsafe.Add(a, uint32(i))) = t
	if t != 0 {
		goto d
	}
	Fn2143(m, i)
	a = m.M
d:
	u = h + 4
	if p<<2 != u {
		h = u
		goto m
	}
	if H == 0 {
		goto b
	}
	Fn12724(m, r)
	a = m.M
b:
	m.G0 = f + 16
	goto a
f:
	Fn4780(m, e)
	a = m.M
	goto h
i:
	k = E
	goto j
l:
	I = 0
	*(*uint8)(unsafe.Add(a, _consts[144])) = uint8(I)
	goto b
k:
	Fn10196(m, f+15, 17064835, 20104814, 20104848)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
g:
	w = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = w
	R = *(*int32)(unsafe.Add(a, _consts[177]))
	if R != 0 {
		goto n
	}
	x = w
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = x
	goto a
n:
	x = 20505612
	goto o
}
func Fn11645(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var b, B, c, h, C, D, k, d, E, ab, ac, F, l, e, n, G int32
	var ad, ae, f, H, af, o, ag, I, p, J, K, L, N, i, q, ah int32
	var ai, aj, r, s, O, ak, P, t, Q, R, u, g, S, al, v, am int32
	var T, w, U, V, W, X, j, x, an, ao, ap, y, z, Y, aq, Z int32
	var A, aa, ar int32
	b = l0
i:
	B = *(*int32)(unsafe.Add(a, uint32(b)))
	if B == 5 {
		goto j
	}
	if B != 6 {
		goto a
	}
	c = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(c) < 2 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(b)+8))
	C = c * 28
	D = 0
	k = D
	d = D
k:
	E = *(*int32)(unsafe.Add(a, uint32(h+k+24)))
	ab = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if ab != 1 {
		goto d
	}
	ac = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if ac != 0 {
		goto d
	}
	F = k + 28
	if C != F {
		k = F
		d = d + 1
		goto k
	}
a:
	return 0
j:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b = ar
	goto i
d:
	l = h + C
	e = c + -1
	n = c * -28
l:
	if n == 0 {
		goto m
	}
	G = *(*int32)(unsafe.Add(a, uint32(l+-4)))
	ad = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if ad != 1 {
		goto n
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if ae == 0 {
		l = l + -28
		e = e + -1
		n = n + 28
		goto l
	}
n:
	if uint32(c) <= uint32(e) {
		goto o
	}
	f = h + e*28
p:
	H = *(*int32)(unsafe.Add(a, uint32(f)))
	if H == 5 {
		goto q
	}
	switch H + -2 {
	case 0:
		K = f
		goto e
	default:
	case 2:
		goto r
	}
f:
	Q = 0
s:
	if Q != 0 {
		return 1
	}
	if d == e {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(u) <= uint32(d) {
		goto t
	}
	g = R + d*28
u:
	S = *(*int32)(unsafe.Add(a, uint32(g)))
	if S == 5 {
		goto v
	}
	switch S + -2 {
	case 0:
		V = g
		goto g
	default:
	case 2:
		goto w
	}
h:
	aa = 0
x:
	return aa
m:
	Fn8668(m, 19632748, 43, 19775072)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	Q = t
	goto s
e:
	L = 4
	N = K + L
	i = l1
	q = l2 << (uint(L) % 32)
y:
	if q == 0 {
		goto z
	}
	ah = *(*int32)(unsafe.Add(a, uint32(i+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(i+8)))
	aj = Fn11823(m, N, ah, ai)
	a = m.M
	if aj != 0 {
		i = i + 16
		q = q + -16
		goto y
	}
	goto f
o:
	Fn8606(m, e, c, 19775088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
r:
	o = 0
	ag = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if ag == o {
		t = o
		goto b
	}
	I = f + 12
A:
	p = *(*int32)(unsafe.Add(a, uint32(I)))
	J = *(*int32)(unsafe.Add(a, uint32(p)))
	if J == 5 {
		goto B
	}
	if J != 2 {
		t = o
		goto b
	}
	K = p
	goto e
q:
	af = *(*int32)(unsafe.Add(a, uint32(f)+4))
	f = af
	goto p
B:
	I = p + 4
	goto A
z:
	r = h
	s = e
	O = c * 28
C:
	if s == 0 {
		goto D
	}
	ak = Fn11824(m, r, N)
	a = m.M
	if ak == 0 {
		goto f
	}
D:
	P = O + -28
	if P != 0 {
		r = r + 28
		s = s + -1
		O = P
		goto C
	}
	t = 1
	goto b
c:
	aa = A
	goto x
g:
	W = 4
	X = V + W
	j = l1
	x = l2 << (uint(W) % 32)
E:
	if x == 0 {
		goto F
	}
	an = *(*int32)(unsafe.Add(a, uint32(j+4)))
	ao = *(*int32)(unsafe.Add(a, uint32(j+8)))
	ap = Fn11823(m, X, an, ao)
	a = m.M
	if ap != 0 {
		j = j + 16
		x = x + -16
		goto E
	}
	goto h
t:
	Fn8606(m, d, u, 19775088)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
w:
	v = 0
	am = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if am == v {
		A = v
		goto c
	}
	T = g + 12
G:
	w = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(w)))
	if U == 5 {
		goto H
	}
	if U != 2 {
		A = v
		goto c
	}
	V = w
	goto g
v:
	al = *(*int32)(unsafe.Add(a, uint32(g)+4))
	g = al
	goto u
H:
	T = w + 4
	goto G
F:
	y = R
	z = d
	Y = u * 28
I:
	if z == 0 {
		goto J
	}
	aq = Fn11824(m, y, X)
	a = m.M
	if aq == 0 {
		goto h
	}
J:
	Z = Y + -28
	if Z != 0 {
		y = y + 28
		z = z + -1
		Y = Z
		goto I
	}
	A = 1
	goto c
}
func Fn11685(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var f, c, a, d, e, g int32
	f = m.G0
	c = 80
	a = f - c
	m.G0 = a
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19778336
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 19778320
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19778304
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19778288
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19778272
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19778256
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19778012
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19778240
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19778224
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = l0
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = l0 + 1380
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = l0 + 1352
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = l0 + 1328
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = l0 + 1704
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = l0 + 1700
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = l0 + 1312
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = l0 + 1696
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = l0 + 1708
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	d = 4
	e = 9
	g = Fn9316(m, l1, 19778468, d, 19778396, e, a+d, e)
	b = m.M
	m.G0 = a + c
	return g
}
func Fn11722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var h, b, d, i, j, k, l, e, n, o, p, f, q, c, r int32
	var g, s int64
	h = m.G0
	b = h - 32
	m.G0 = b
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(d)+354)))
	if i != 0 {
		goto c
	}
	Fn11516(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	if j == 0 {
		goto b
	}
a:
	m.G0 = b + 32
	return
d:
	if k&1 == 0 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = l5
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l1
	Fn11515(m, b+4, l3, n, e, e, b+16)
	a = m.M
	o = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if o != 2 {
		goto e
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = p
	f = 16
	q = m.G0
	c = q - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 43
	*(*int32)(unsafe.Add(a, uint32(c))) = 20106412
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 19770508
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = b + f
	g = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(g)%64) | base.I64_extend_i32_u(c+8)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(g)%64) | base.I64_extend_i32_u(c)
	Fn8589(m, 16780435, c+f, 19771256)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto a
c:
	k = int32(*(*uint8)(unsafe.Add(a, uint32(d)+355)))
	Fn11516(m, l0, l1, l2, l3, l4, l5)
	a = m.M
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l != 0 {
		goto d
	}
	goto b
e:
	r = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = r
	s = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(l0))) = s
	goto a
}
func Fn11782(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, e, b, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	e = 16
	b = k - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19777648, 6)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 8
	q = Fn8674(m, b+f, 19777075, 3, l0+f, 4984)
	a = m.M
	r = Fn8674(m, q, 19777654, e, b+4, 4841)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11787(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, e, b, k, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	e = 16
	b = j - e
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19777648, 6)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8674(m, b+8, 19778208, 10, l0+e, 4986)
	a = m.M
	q = Fn8674(m, p, 19777075, 3, b+4, 4987)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11805(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var g, b, h, i, e, d, j, k, f, l, c, n int32
	var o, p, q int64
	g = m.G0
	b = g - 32
	m.G0 = b
	h = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1708)))
	if h == 1 {
		goto a
	}
	o = *(*int64)(unsafe.Add(a, uint32(l1)))
	p = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if o^2|p == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(l2)+584))
	if i == 2 {
		goto c
	}
	Fn11703(m, b+4, l1, l2+216, l3)
	a = m.M
	e = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if e != 2 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d
	j = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if 2 <= uint32(j) {
		goto e
	}
	Fn12725(m, d)
	a = m.M
b:
	Fn11705(m, l0, l1, l2, l3)
	a = m.M
f:
	m.G0 = b + 32
	return
e:
	f = 20
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4967))<<32 | base.I64_extend_i32_u(b+f)
	l = m.G0
	c = l - 32
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 16779917
	n = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 19778472
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 12
	Fn11141(m, c+f)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
c:
	Fn8668(m, 19632748, 43, 19773840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	Fn8589(m, 19780656, 81, 19770348)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	k = *(*int32)(unsafe.Add(a, uint32(b)+8))
	q = *(*int64)(unsafe.Add(a, uint32(b)+12))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	goto f
}
func Fn11882(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var g, d, a, c, e, f, h int32
	g = m.G0
	d = 80
	a = g - d
	m.G0 = a
	c = *(*int32)(unsafe.Add(b, uint32(l0)))
	*(*int32)(unsafe.Add(b, uint32(a)+72)) = 19778336
	*(*int32)(unsafe.Add(b, uint32(a)+64)) = 19778320
	*(*int32)(unsafe.Add(b, uint32(a)+60)) = c
	*(*int32)(unsafe.Add(b, uint32(a)+56)) = 19778304
	*(*int32)(unsafe.Add(b, uint32(a)+52)) = c + 1380
	*(*int32)(unsafe.Add(b, uint32(a)+48)) = 19778288
	*(*int32)(unsafe.Add(b, uint32(a)+44)) = c + 1352
	*(*int32)(unsafe.Add(b, uint32(a)+40)) = 19778272
	*(*int32)(unsafe.Add(b, uint32(a)+36)) = c + 1328
	*(*int32)(unsafe.Add(b, uint32(a)+32)) = 19778256
	*(*int32)(unsafe.Add(b, uint32(a)+28)) = c + 1704
	*(*int32)(unsafe.Add(b, uint32(a)+24)) = 19778012
	*(*int32)(unsafe.Add(b, uint32(a)+20)) = c + 1700
	*(*int32)(unsafe.Add(b, uint32(a)+16)) = 19778240
	*(*int32)(unsafe.Add(b, uint32(a)+12)) = c + 1312
	*(*int32)(unsafe.Add(b, uint32(a)+8)) = 19778224
	*(*int32)(unsafe.Add(b, uint32(a)+4)) = c + 1696
	*(*int32)(unsafe.Add(b, uint32(a)+76)) = c + 1708
	*(*int32)(unsafe.Add(b, uint32(a)+68)) = a + 76
	e = 4
	f = 9
	h = Fn9316(m, l1, 19778468, e, 19778396, f, a+e, f)
	b = m.M
	m.G0 = a + d
	return h
}
func Fn11975(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19777773, 21)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 8
	q = Fn8674(m, b+f, 19777726, 9, l0, 5002)
	a = m.M
	r = Fn8674(m, q, 19777794, f, b+e, 4710)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11986(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 256
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 3
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19777983, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8674(m, b+8, 19777075, e, l0, 5010)
	a = m.M
	q = Fn8674(m, p, 19777986, 10, b+4, 5004)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn11993(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var d, c, g, n, t, u, v, h, w, x, o, i, y, b, p, k int32
	var l, q, e, z, f, A int32
	var j, r, s int64
	d = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	if uint32(d) < uint32(c) {
		e = 0
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	n = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l3)))
	if t == 0 {
		goto c
	}
	if uint32(g) <= uint32(c) {
		e = 0
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(n+c))))
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l1+u))))
	if v != 0 {
		k = c
		goto b
	}
	e = 0
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	return
d:
	z = m.G0
	f = z - 32
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 19768424
	A = 1
	*(*uint16)(unsafe.Add(a, uint32(f)+28)) = uint16(A)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 12
	Fn11141(m, f+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	l = 1
	if l5 == 0 {
		e = l
		goto a
	}
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = k + q
	if l5 == q {
		e = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = k + 2
	e = l
	goto a
c:
	if uint32(g) < uint32(d) {
		goto e
	}
	if d == c {
		e = 0
		goto a
	}
	h = 0
f:
	w = int32(*(*uint8)(unsafe.Add(a, uint32(n+c+h))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l1+w))))
	if x != 0 {
		goto g
	}
	o = h + 1
	if d-c != o {
		h = o
		goto f
	}
	e = 0
	goto a
g:
	p = h + c
	if p == -1 {
		goto d
	}
	k = p
	goto b
e:
	i = 19777948
	y = m.G0
	b = y - 32
	m.G0 = b
	if uint32(g) < uint32(c) {
		goto h
	}
	if uint32(g) < uint32(d) {
		goto i
	}
	j = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(c) <= uint32(d) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = j | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = j | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	s = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = g
	r = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, i)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn11996(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, e, l, n, o, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 400
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 3
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 19777983, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	p = Fn8674(m, b+8, 19777075, e, l0, 5011)
	a = m.M
	q = Fn8674(m, p, 19777986, 10, b+4, 5004)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12020(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 3
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19777983, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 4
	q = Fn8674(m, b+8, 19777075, e, l0+f, 5012)
	a = m.M
	r = Fn8674(m, q, 19777986, 10, b+f, 5004)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12026(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var l, c, e, g, n, o, p, q, f, r, s, h, t, u, v, w int32
	var x, y, i, z, j, A, B, d, C, D, b int32
	var k int64
	l = m.G0
	c = l - 16
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	g = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if uint32(g) < uint32(e) {
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l2)))
	if n == 0 {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	if uint32(o) <= uint32(e) {
		goto a
	}
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	q = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	f = int32(*(*uint8)(unsafe.Add(a, uint32(q+e))))
	if p == f {
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if r&255 == f {
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if s&255 == f {
		goto b
	}
a:
	m.G0 = c + 16
	return
d:
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	D = m.G0
	b = D - 32
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 42
	*(*int32)(unsafe.Add(a, uint32(b))) = 19774948
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 19774932
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c + 4
	k = 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_extend_i32_u(int32(4626))<<(uint(k)%64) | base.I64_extend_i32_u(b+8)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(int32(4606))<<(uint(k)%64) | base.I64_extend_i32_u(b)
	Fn8589(m, 16780435, b+16, 19774992)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
e:
	B = m.G0
	d = B - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19768424
	C = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(C)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
b:
	y = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if y == 0 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(l3)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if z != 0 {
		goto a
	}
	j = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(j)
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = A + j
	goto a
c:
	h = 4
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	u = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	Fn11866(m, c+h, l0+h, t, u, e, g)
	a = m.M
	v = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if v == 0 {
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(x) < uint32(w) {
		goto e
	}
	goto b
	goto b
}
func Fn12032(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.M
	var ag, f, b, c, ah, ai, aj, ak, x, al, y, s, z, A, B, j int32
	var q, r, g, t, C, k, D, E, F, G, H, I, J, K, L, u int32
	var N, O, l, P, Q, R, S, T, v, n, o, U, V, W, p, X int32
	var Y, h, Z, aa, i, am, ab, ac, an, d, ao, ad, ae, w, af, e int32
	ag = m.G0
	f = ag - 16
	m.G0 = f
	b = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	c = *(*int32)(unsafe.Add(a, uint32(l3)+20))
	if uint32(c) < uint32(b) {
		e = 0
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ah == 0 {
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(ai) <= uint32(b) {
		e = 0
		goto a
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	ak = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ak+b))))
	if aj == x {
		goto h
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if al&255 != x {
		e = 0
		goto a
	}
h:
	ad = b + 1
	ae = b
i:
	if l5 != 0 {
		goto j
	}
	e = 1
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	m.G0 = f + 16
	return
g:
	y = 4
	s = f + y
	z = l1 + y
	A = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	B = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if uint32(c) < uint32(b) {
		goto e
	}
	if uint32(B) < uint32(c) {
		goto e
	}
	j = 0
	if uint32(c) <= uint32(b) {
		i = j
		goto c
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1)))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	g = A + b
	t = c - b
	if 3 < uint32(t) {
		goto k
	}
	C = t
	k = g
l:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if r == D {
		h = k
		goto b
	}
	if q == D {
		h = k
		goto b
	}
	E = C + -1
	if E != 0 {
		C = E
		k = k + 1
		goto l
	}
	i = j
c:
	*(*int32)(unsafe.Add(a, uint32(s))) = i
	am = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if am != 0 {
		goto m
	}
	e = 0
	goto a
b:
	Z = h - g + b
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = Z
	aa = 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = Z + aa
	i = aa
	goto c
f:
	W = t
	p = g
n:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if r == X {
		h = p
		goto b
	}
	if q == X {
		h = p
		goto b
	}
	Y = W + -1
	if Y != 0 {
		W = Y
		p = p + 1
		goto n
	}
	i = j
	goto c
d:
	if uint32(u) <= uint32(n) {
		i = j
		goto c
	}
	o = n
o:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if r == U {
		h = o
		goto b
	}
	if q == U {
		h = o
		goto b
	}
	V = o + 1
	if V != u {
		o = V
		goto o
	}
	i = j
	goto c
e:
	Fn8613(m, b, c, B, 19776840)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
k:
	F = *(*int32)(unsafe.Add(a, uint32(g)))
	G = r * 16843009
	H = F ^ G
	I = -2139062144
	if (16843008-H|H)&I != I {
		goto f
	}
	J = q * 16843009
	K = F ^ J
	L = -2139062144
	if (16843008-K|K)&L != L {
		goto f
	}
	u = A + c
	N = 4 - g&3
	O = g + N
	if c+-4 < N+b {
		n = O
		goto d
	}
	l = O
p:
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	Q = P ^ G
	R = -2139062144
	if (16843008-Q|Q)&R != R {
		n = l
		goto d
	}
	S = P ^ J
	T = -2139062144
	if (16843008-S|S)&T != T {
		n = l
		goto d
	}
	v = l + 4
	if uint32(v) <= uint32(u+-4) {
		l = v
		goto p
	}
	n = v
	goto d
m:
	ab = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ac = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if uint32(ab) <= uint32(ac) {
		ad = ac
		ae = ab
		goto i
	}
	an = m.G0
	d = an - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 37
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 19768424
	ao = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+28)) = uint16(ao)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 19768444
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 12
	Fn11141(m, d+20)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l4))) = ae + w
	if l5 == w {
		e = w
		goto a
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = ad + af
	e = af
	goto a
}
func Fn12035(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, l, e, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	e = 3
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 19777983, e)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 4
	q = Fn8674(m, b+8, 19777075, e, l0+f, 5013)
	a = m.M
	r = Fn8674(m, q, 19777986, 10, b+f, 5004)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12093(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 12
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 20090892, 11)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 6
	q = Fn8674(m, b+8, 20090903, f, e, 5016)
	a = m.M
	r = Fn8674(m, q, 20090909, f, b+4, 4687)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12099(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, n, o, p, f, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + 12
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 20090892, 11)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	f = 6
	q = Fn8674(m, b+8, 20090903, f, e, 5018)
	a = m.M
	r = Fn8674(m, q, 20090909, f, b+4, 4687)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12134(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var i, j, b, k, l, n, o, e, p, q, f, g, h, c, r, s int32
	var t, u, v, w, x, y, z, d int32
	i = 0
	j = m.G0
	b = j - 16
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 12
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	n = *(*int32)(unsafe.Add(a, uint32(l)+12))
	o = m.T0[n].(func(*base.Module, int32, int32, int32) int32)(m, k, 20090056, 13)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(i)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	e = 5
	p = Fn8674(m, b+8, 20090069, e, l0, 5023)
	a = m.M
	q = Fn8674(m, p, 20090074, e, b+4, 5024)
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
			c = *(*int32)(unsafe.Add(a, uint32(q)))
			r = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if r&128 != 0 {
				w = *(*int32)(unsafe.Add(a, uint32(c)))
				x = *(*int32)(unsafe.Add(a, uint32(c)+4))
				y = *(*int32)(unsafe.Add(a, uint32(x)+12))
				z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, w, 19776083, 1)
				a = m.M
				d = z
			} else {
				s = *(*int32)(unsafe.Add(a, uint32(c)))
				t = *(*int32)(unsafe.Add(a, uint32(c)+4))
				u = *(*int32)(unsafe.Add(a, uint32(t)+12))
				v = m.T0[u].(func(*base.Module, int32, int32, int32) int32)(m, s, 19631645, 2)
				a = m.M
				d = v
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12136(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var k, l, b, e, f, n, g, o, p, q, r, s, h, i, j, c int32
	var t, u, v, w, x, y, z, A, B, d int32
	k = 0
	l = m.G0
	b = l - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e + f
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = 9
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(o)+12))
	q = m.T0[p].(func(*base.Module, int32, int32, int32) int32)(m, n, 20103626, g)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(k)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	r = Fn8674(m, b+8, 20103635, 11, e, 4637)
	a = m.M
	s = Fn8674(m, r, 20103646, g, b+f, 5025)
	a = m.M
	h = int32(*(*uint8)(unsafe.Add(a, uint32(b)+13)))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	j = h | i
	if h != 1 {
		d = j
	} else {
		if i&1 != 0 {
			d = j
		} else {
			c = *(*int32)(unsafe.Add(a, uint32(s)))
			t = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if t&128 != 0 {
				y = *(*int32)(unsafe.Add(a, uint32(c)))
				z = *(*int32)(unsafe.Add(a, uint32(c)+4))
				A = *(*int32)(unsafe.Add(a, uint32(z)+12))
				B = m.T0[A].(func(*base.Module, int32, int32, int32) int32)(m, y, 19776083, 1)
				a = m.M
				d = B
			} else {
				u = *(*int32)(unsafe.Add(a, uint32(c)))
				v = *(*int32)(unsafe.Add(a, uint32(c)+4))
				w = *(*int32)(unsafe.Add(a, uint32(v)+12))
				x = m.T0[w].(func(*base.Module, int32, int32, int32) int32)(m, u, 19631645, 2)
				a = m.M
				d = x
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12205(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var j, k, b, e, l, f, n, o, p, q, r, g, h, i, c, s int32
	var t, u, v, w, x, y, z, A, d int32
	j = 0
	k = m.G0
	b = k - 16
	m.G0 = b
	e = 4
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + e
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = 9
	n = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	o = *(*int32)(unsafe.Add(a, uint32(n)+12))
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l, 20103626, f)
	a = m.M
	*(*uint8)(unsafe.Add(a, uint32(b)+13)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(p)
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l1
	q = Fn8674(m, b+8, 20103635, 11, l0, 4637)
	a = m.M
	r = Fn8674(m, q, 20103646, f, b+e, 5025)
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
			c = *(*int32)(unsafe.Add(a, uint32(r)))
			s = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
			if s&128 != 0 {
				x = *(*int32)(unsafe.Add(a, uint32(c)))
				y = *(*int32)(unsafe.Add(a, uint32(c)+4))
				z = *(*int32)(unsafe.Add(a, uint32(y)+12))
				A = m.T0[z].(func(*base.Module, int32, int32, int32) int32)(m, x, 19776083, 1)
				a = m.M
				d = A
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(c)))
				u = *(*int32)(unsafe.Add(a, uint32(c)+4))
				v = *(*int32)(unsafe.Add(a, uint32(u)+12))
				w = m.T0[v].(func(*base.Module, int32, int32, int32) int32)(m, t, 19631645, 2)
				a = m.M
				d = w
			}
		}
	}
	m.G0 = b + 16
	return d & 1
}
func Fn12237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	a := m.M
	var t, e, g, c, u, f, j, n, v, d, w, k, o, x, y, z int32
	var A, p, q, l, B, h, C, b int32
	var D, i, r, s int64
	t = m.G0
	e = t - 16
	m.G0 = e
	if l3 == 0 {
		goto a
	}
	g = l2
	c = l3
c:
	u = m.G0
	f = u - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	j = Fn12359(m, 2, f+8, 1, f+4)
	a = m.M
	if j == 0 {
		goto d
	}
	if j == 76 {
		goto e
	}
	n = j
f:
	*(*int32)(unsafe.Add(a, _consts[114])) = n
	d = -1
g:
	m.G0 = f + 16
	if d != -1 {
		goto h
	}
	w = *(*int32)(unsafe.Add(a, _consts[178]))
	if w == 20104424 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[178])) = 20104424
i:
	k = 0
	o = *(*int32)(unsafe.Add(a, _consts[114]))
	*(*uint8)(unsafe.Add(a, uint32(e)+11)) = uint8(k)
	*(*uint16)(unsafe.Add(a, uint32(e)+9)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = o
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(k)
	x = *(*int32)(unsafe.Add(a, _consts[178]))
	y = *(*int32)(unsafe.Add(a, uint32(x)+8))
	z = m.T0[y].(func(*base.Module, int32) int32)(m, o)
	a = m.M
	if z != 0 {
		q = g
		l = c
		goto b
	}
	p = e + 8
j:
	D = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = D
k:
	m.G0 = e + 16
	return
l:
	h = 20106152
	C = m.G0
	b = C - 32
	m.G0 = b
	if uint32(c) < uint32(d) {
		goto m
	}
	if uint32(c) < uint32(c) {
		goto n
	}
	i = base.I64_extend_i32_u(int32(4630)) << 32
	if uint32(d) <= uint32(c) {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778123, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
a:
	B = 255
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(B)
	goto k
b:
	if l != 0 {
		g = q
		c = l
		goto c
	}
	goto a
p:
	if uint32(c) < uint32(d) {
		goto l
	}
	q = g + d
	l = c - d
	goto b
h:
	A = 255
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = d
	if d != 0 {
		goto p
	}
	p = 20105664
	goto j
d:
	v = *(*int32)(unsafe.Add(a, uint32(f)+4))
	d = v
	goto g
e:
	n = 8
	goto f
o:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = i | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = i | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	s = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = s | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = s | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778798, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c
	r = base.I64_extend_i32_u(int32(4630)) << 32
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = r | base.I64_extend_i32_u(b+12)
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = r | base.I64_extend_i32_u(b+8)
	Fn8589(m, 16778741, b+16, h)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn12247(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var P, b, v, w, d, Q, c, x, g, h, f, y, z, A, i, B int32
	var C, D, E, F, R, S, G, j, e, H, I, J, K, T, k, l int32
	var L, U, n, V, W, o, p, X, q, N, Y, r, s, Z, t, O int32
	var aa, u int32
	P = m.G0
	b = P - 16
	m.G0 = b
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	w = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if w&33554432 != 0 {
		goto b
	}
	d = *(*int32)(unsafe.Add(a, uint32(v)))
	if w&67108864 != 0 {
		goto c
	}
	Q = m.G0
	c = Q - 16
	m.G0 = c
	x = d >> 31
	g = d ^ x - x
	if uint32(g) < 1000 {
		j = 10
		e = g
		goto d
	}
	h = 10
	f = g
e:
	y = c + 6 + h
	z = -4
	A = 10000
	i = base.I32_div_u_s(f, A)
	B = f - i*A
	C = 65535
	D = 100
	E = base.I32_div_u_s(B&C, D)
	F = 1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(E<<(uint(F)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(y+z))) = uint16(R)
	S = int32(*(*uint16)(unsafe.Add(a, uint32((B-E*D)&C<<(uint(F)%32))+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(y+-2))) = uint16(S)
	G = h + z
	if 9999999 < uint32(f) {
		h = G
		f = i
		goto e
	}
	j = G
	e = i
d:
	if 9 < uint32(e) {
		goto f
	}
	k = j
	l = e
g:
	if d == 0 {
		goto h
	}
	if l == 0 {
		n = k
		goto i
	}
h:
	L = k + -1
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l<<1)+uint32(_consts[154]))))
	*(*uint8)(unsafe.Add(a, uint32(c+6+L))) = uint8(U)
	n = L
i:
	V = Fn9158(m, l1, int32(uint32(d^-1)>>31), 1, 0, c+6+n, 10-n)
	a = m.M
	m.G0 = c + 16
	u = V
a:
	m.G0 = b + 16
	return u
c:
	r = d
	s = 9
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(r&15)+uint32(_consts[152]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+s+-2))) = uint8(Z)
	t = s + -1
	O = int32(uint32(r) >> 4)
	if O != 0 {
		r = O
		s = t
		goto j
	}
	aa = Fn9158(m, l1, 1, 20107708, 2, b+8+t+-1, 9-t)
	a = m.M
	u = aa
	goto a
b:
	W = *(*int32)(unsafe.Add(a, uint32(v)))
	o = 9
	p = W
k:
	X = int32(*(*uint8)(unsafe.Add(a, uint32(p&15)+uint32(_consts[151]))))
	*(*uint8)(unsafe.Add(a, uint32(b+8+o+-2))) = uint8(X)
	q = o + -1
	N = int32(uint32(p) >> 4)
	if N != 0 {
		o = q
		p = N
		goto k
	}
	Y = Fn9158(m, l1, 1, 20107708, 2, b+8+q+-1, 9-q)
	a = m.M
	u = Y
	goto a
f:
	H = j + -2
	I = 65535
	J = 100
	K = base.I32_div_u_s(e&I, J)
	T = int32(*(*uint16)(unsafe.Add(a, uint32((e-K*J)&I<<1)+uint32(_consts[153]))))
	*(*uint16)(unsafe.Add(a, uint32(c+6+H))) = uint16(T)
	k = H
	l = K
	goto g
}
func Fn12259(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var b, f, k, e, t, u, d, g, l, n, v, o, h, p, i, w int32
	var x, y, z, A, c, j, q, B, r, s, C, D, E int32
	b = l1
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 128 <= uint32(b) {
		goto d
	}
	e = 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uint32(e) <= uint32(t-f) {
		goto c
	}
	u = m.G0
	d = u - 16
	m.G0 = d
	g = e + f
	if uint32(e) <= uint32(g) {
		goto e
	}
	l = 0
	Fn8629(m, l, l)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if !(2048 <= uint32(b)) {
		e = 2
		goto b
	}
	if uint32(b) < 65536 {
		goto f
	}
	k = 4
g:
	e = k
	goto b
f:
	k = 3
	goto g
c:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c = A + f
	if uint32(b) < 128 {
		goto h
	}
	j = b&63 | -128
	q = int32(uint32(b) >> 6)
	if 2048 <= uint32(b) {
		goto i
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(j)
	B = q | 192
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(B)
a:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + f
	return 0
e:
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o = n << 1
	if uint32(g) < uint32(o) {
		goto j
	}
	h = g
k:
	p = 8
	if uint32(p) < uint32(h) {
		goto l
	}
	i = p
m:
	Fn12223(m, d+4, n, v, i)
	a = m.M
	w = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if w != 1 {
		goto n
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+8))
	y = *(*int32)(unsafe.Add(a, uint32(d)+12))
	Fn8629(m, x, y)
	a = m.M
	base.Wasm_trap_unreachable()
	for {
	}
j:
	h = o
	goto k
l:
	i = h
	goto m
n:
	z = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(l0))) = i
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = z
	m.G0 = d + 16
	goto c
h:
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b)
	goto a
i:
	r = int32(uint32(b) >> 12)
	s = q&63 | -128
	if !(65535 < uint32(b)) {
		*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(j)
		*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(s)
		C = r | 224
		*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(C)
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(j)
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(s)
	D = r&63 | -128
	*(*uint8)(unsafe.Add(a, uint32(c)+1)) = uint8(D)
	E = int32(uint32(b)>>18) | -16
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(E)
	goto a
}
func Fn12380(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var o, b, e, f, g, h, i, j, p, c int32
	var d, k, l, n int64
	o = m.G0
	b = o - 32
	m.G0 = b
	e = int32(uint32(l2)>>25) & 15
	if 10 < uint32(e) {
		goto c
	}
	f = int32(1) << (uint(e) % 32)
	if f&1284 != 0 {
		goto d
	}
	if f&18 != 0 {
		l = -4211012
		goto b
	}
c:
	*(*int32)(unsafe.Add(a, _consts[114])) = 28
	c = -1
a:
	m.G0 = b + 32
	return c
b:
	g = Fn12345(m, l0, b+8)
	a = m.M
	if g == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[114])) = g
	c = -1
	goto a
d:
	if l2&67108864 != 0 {
		goto f
	}
	d = -4211012
g:
	if l2&268435456 != 0 {
		goto h
	}
	k = d
i:
	l = k
	goto b
f:
	d = -4194626
	goto g
h:
	k = d | 4194625
	goto i
e:
	h = -1
	i = 4095
	n = *(*int64)(unsafe.Add(a, uint32(b)+24))
	j = Fn12364(m, l0, int32(uint32(l2^h)>>24)&1, l1, int32(uint32(l2)>>12)&i, n&l, n, l2&i, b+4)
	a = m.M
	if j != 0 {
		*(*int32)(unsafe.Add(a, _consts[114])) = j
		c = h
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	c = p
	goto a
}
func Fn12543(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.M
	var L, s, f, t, d, u, v, h, w, i, a, x, N, j, O, k int32
	var P, y, l, Q, o, e, z, A, B, C, p, D, E, F, q, G int32
	var H, R, g, I, J, K, r, n, S, T, U, c int32
	if l0 != 14 {
		goto g
	}
	L = *(*int32)(unsafe.Add(b, uint32(l1)))
	if L != 0 {
		goto h
	}
	s = 16988939
i:
	return s
g:
	f = l0 >> 16
	t = 65535
	d = l0 & t
	if d != t {
		goto e
	}
	if 5 < f {
		goto e
	}
	u = *(*int32)(unsafe.Add(b, uint32(l1+f<<2)))
	if u != 0 {
		goto j
	}
	v = 16994792
k:
	return v
h:
	s = 17000760
	goto i
e:
	h = 17064835
	switch f + -1 {
	case 0:
		goto l
	case 1:
		goto m
	default:
		c = h
	case 3:
		goto n
	case 4:
		goto o
	}
a:
	return c
j:
	v = u + 8
	goto k
f:
	S = int32(*(*uint8)(unsafe.Add(b, uint32(n))))
	if S == 0 {
		c = n
		goto a
	}
	T = *(*int32)(unsafe.Add(b, uint32(l1+f<<2)))
	U = Fn12547(m, n, T)
	b = m.M
	c = U
	goto a
d:
	if d == 0 {
		r = i
		goto p
	}
	a = i
	x = d
q:
	if a&3 == 0 {
		e = a
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(b, uint32(a))))
	if N != 0 {
		goto r
	}
	I = a - a
s:
	J = a + I + 1
	K = x + -1
	if K != 0 {
		a = J
		x = K
		goto q
	}
	r = J
p:
	if f == 1 {
		c = r
		goto a
	}
	n = r
	goto f
o:
	if 3 < uint32(d) {
		c = h
		goto a
	}
	i = 20134112
	goto d
n:
	w = 17064835
	if d == 0 {
		n = w
		goto f
	}
	c = w
	goto a
m:
	if 49 < uint32(d) {
		c = h
		goto a
	}
	i = 20133792
	goto d
l:
	if 1 < uint32(d) {
		c = h
		goto a
	}
	i = 20133782
	goto d
c:
	I = g - a
	goto s
b:
	z = e + -5
	A = e + -4
t:
	B = 4
	C = z + B
	p = A + B
	D = *(*int32)(unsafe.Add(b, uint32(p)))
	E = -2139062144
	if (16843008-D|D)&E == E {
		z = C
		A = p
		goto t
	}
	F = C
	q = p
u:
	G = 1
	H = F + G
	R = int32(*(*uint8)(unsafe.Add(b, uint32(q))))
	if R != 0 {
		F = H
		q = q + G
		goto u
	}
	g = H
	goto c
r:
	j = a + 1
	if j&3 == 0 {
		e = j
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(b, uint32(j))))
	if O == 0 {
		g = j
		goto c
	}
	k = a + 2
	if k&3 == 0 {
		e = k
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(b, uint32(k))))
	if P == 0 {
		g = k
		goto c
	}
	y = 3
	l = a + y
	if l&y == 0 {
		e = l
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(b, uint32(l))))
	if Q == 0 {
		g = l
		goto c
	}
	o = a + 4
	if o&3 != 0 {
		g = o
		goto c
	}
	e = o
	goto b
}
func Fn12631(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var c, i, j, k, v, d, w, l, b, e, n, x, y, f, g, o int32
	var z, h, p, q, r, s, t, u, A int32
	c = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		goto c
	}
	s = 32
	t = 0
d:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	A = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = A | s
	return t
c:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = l2 - base.B2i32(j != 0)
	if k != 0 {
		goto e
	}
	l = l2
	b = 0
	e = j
f:
	if 1 < uint32(l) {
		h = b
		goto a
	}
	if e == 0 {
		h = b
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, x, n, e)
	a = m.M
	if f < 1 {
		p = b
		q = f
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g + f
	o = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = g + o
	z = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	*(*uint8)(unsafe.Add(a, uint32(l1+b))) = uint8(z)
	h = b + o
a:
	return h
b:
	if q != 0 {
		goto g
	}
	r = 16
h:
	s = r
	t = p
	goto d
e:
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	d = m.T0[i].(func(*base.Module, int32, int32, int32) int32)(m, v, l1, k)
	a = m.M
	if !(1 <= d) {
		p = 0
		q = d
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	l = l2 - d
	b = d
	e = w
	goto f
g:
	r = 32
	goto h
}
